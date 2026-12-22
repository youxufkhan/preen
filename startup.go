package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Apps that start when you log in: XDG autostart entries and enabled systemd user services.
// Turning one off is reversible and needs no root:
//   - a system entry gets a ~/.config/autostart override with Hidden=true (removed again to turn it back on)
//   - a user entry gets Hidden=true plus a marker line, both removed to turn it back on
//   - a user service is `systemctl --user disable`d and remembered so it can be enabled again

const preenMark = "X-Preen-Disabled=true"

// User services that belong to the desktop session; turning them off breaks sound, login or files.
var protectedUnits = []string{
	"pipewire*", "wireplumber*", "pulseaudio*", "dbus*", "xdg-*", "at-spi*", "gvfs*", "gnome-*", "org.gnome.*", "plasma-*",
	"kde*", "org.kde.*", "kwallet*", "gpg-agent*", "ssh-agent*", "p11-kit*", "systemd-*", "snapd*", "obex*", "filter-chain*",
	"evolution-*", "tracker-*", "localsearch-*", "app-*", "grub-boot-success*", "flatpak-*", "speech-dispatcher*",
}

// System autostart entries that are pieces of the desktop session itself.
var protectedAutostart = []string{
	"org.kde.plasma*", "kglobalaccel*", "pam_kwallet*", "polkit*", "at-spi*", "gnome-keyring*", "xdg-user-dirs*", "im-launch*",
	"snap-userd*", "spice-vdagent*", "gmenudbusmenuproxy*", "xembedsniproxy*", "geoclue*", "org.kde.kunifiedpush*", "kaccess*",
	"powerdevil*", "gnome-*", "org.gnome.*", "xfce*", "xfsettingsd*", "lxqt-*", "mate-*", "cinnamon-*", "pulseaudio*", "pipewire*",
	"user-dirs-update*", "nm-applet*", "blueman*", "print-applet*", "ibus*", "fcitx*", "orca-autostart*",
}

func sessionPart(name string, k map[string]string) bool {
	return k["X-KDE-autostart-phase"] == "0" || k["X-GNOME-Autostart-Phase"] != "" || matchesAny(strings.ToLower(name), protectedAutostart)
}

var unitName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.@-]*\.service$`)

func autostartDirs() (user string, system []string) {
	user = filepath.Join(configHome(), "autostart")
	dirs := os.Getenv("XDG_CONFIG_DIRS")
	if dirs == "" {
		dirs = "/etc/xdg"
	}
	for _, d := range strings.Split(dirs, ":") {
		if d != "" {
			system = append(system, filepath.Join(d, "autostart"))
		}
	}
	return
}

func configHome() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return d
	}
	return filepath.Join(home(), ".config")
}

// desktopKeys reads the [Desktop Entry] group of a .desktop file.
func desktopKeys(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	in := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == "[Desktop Entry]"
		} else if k, v, ok := strings.Cut(l, "="); in && ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return m, nil
}

// showsHere applies OnlyShowIn/NotShowIn to the current desktop.
func showsHere(k map[string]string, desktops []string) bool {
	has := func(list string) bool {
		for _, d := range strings.Split(list, ";") {
			if d != "" && slices.ContainsFunc(desktops, func(x string) bool { return strings.EqualFold(x, d) }) {
				return true
			}
		}
		return false
	}
	if k["OnlyShowIn"] != "" && !has(k["OnlyShowIn"]) {
		return false
	}
	return !has(k["NotShowIn"])
}

type startupEntry struct {
	Item
	file   string // the file that decides (user copy when present)
	system string // the system file it overrides, if any
}

func listAutostart() []*startupEntry {
	user, system := autostartDirs()
	desktops := strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":")
	byName := map[string]*startupEntry{}
	for _, dir := range append([]string{user}, system...) {
		for _, p := range globs(dir + "/*.desktop") {
			name := filepath.Base(p)
			if e := byName[name]; e != nil {
				if e.system == "" && dir != user {
					e.system = p
				}
				continue
			}
			byName[name] = &startupEntry{file: p}
			if dir != user {
				byName[name].system = p
			}
		}
	}
	var out []*startupEntry
	for name, e := range byName {
		k, err := desktopKeys(e.file)
		if err != nil || k["Type"] != "Application" && k["Type"] != "" {
			continue
		}
		decide := k
		if e.system != "" && e.file != e.system {
			// A Preen override hides the system entry; show the system entry's details.
			if sk, err := desktopKeys(e.system); err == nil && k[strings.TrimSuffix(preenMark, "=true")] == "true" {
				decide = sk
			}
		}
		if !showsHere(decide, desktops) || e.system != "" && sessionPart(name, decide) {
			continue
		}
		enabled := k["Hidden"] != "true" && k["X-GNOME-Autostart-enabled"] != "false"
		label := decide["Name"]
		if label == "" {
			label = strings.TrimSuffix(name, ".desktop")
		}
		note := decide["Comment"]
		e.Item = Item{ID: "autostart:" + name, Group: "Apps", Label: label, Note: note, Icon: decide["Icon"], Selected: enabled, Risk: "safe"}
		out = append(out, e)
	}
	return out
}

func disabledUnitsFile() string { return filepath.Join(stateDir(), "startup-disabled") }

func listUnits() []*startupEntry {
	if !have("systemctl") {
		return nil
	}
	var out []*startupEntry
	seen := map[string]bool{}
	add := func(name string, enabled bool) {
		if seen[name] || !unitName.MatchString(name) || matchesAny(name, protectedUnits) {
			return
		}
		seen[name] = true
		// Only services installed in the home folder; vendor ones in /usr are desktop plumbing.
		// shortcut: a vendor service the user enabled (syncthing) isn't listed; add an opt-in list if asked for.
		if !strings.HasPrefix(cmdOut("systemctl", "--user", "show", "-P", "FragmentPath", name), home()+"/") {
			return
		}
		desc := cmdOut("systemctl", "--user", "show", "-P", "Description", name)
		out = append(out, &startupEntry{Item: Item{ID: "unit:" + name, Group: "Services", Label: strings.TrimSuffix(name, ".service"), Note: desc, Selected: enabled, Risk: "safe"}})
	}
	for _, l := range strings.Split(cmdOut("systemctl", "--user", "list-unit-files", "--type=service", "--state=enabled", "--no-legend", "--no-pager"), "\n") {
		if f := strings.Fields(l); len(f) > 0 {
			add(f[0], true)
		}
	}
	if b, err := os.ReadFile(disabledUnitsFile()); err == nil {
		for _, name := range strings.Fields(string(b)) {
			add(name, cmdOut("systemctl", "--user", "is-enabled", name) == "enabled")
		}
	}
	return out
}

func cmdStartup(args []string) error {
	fs := flag.NewFlagSet("startup", flag.ExitOnError)
	fs.BoolVar(&jsonOut, "json", false, "print NDJSON events")
	disable := fs.String("disable", "", "stop an app or service from starting at login")
	enable := fs.String("enable", "", "let it start at login again")
	fs.Parse(args)

	if *disable != "" || *enable != "" {
		id, on := *disable, false
		if *enable != "" {
			id, on = *enable, true
		}
		run := newRun("startup")
		err := setStartup(id, on)
		run.log(oplogEntry{Action: "item", ID: id, Err: errString(err)})
		run.log(oplogEntry{Action: "end"})
		if err != nil {
			emit(Event{Type: "result", ID: id, Status: "failed", Message: err.Error()})
			return err
		}
		emit(Event{Type: "result", ID: id, Status: "applied"})
		say("%s %s", map[bool]string{true: "Enabled", false: "Disabled"}[on], id)
		emit(Event{Type: "done"})
		return nil
	}

	entries := append(listAutostart(), listUnits()...)
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Group != entries[j].Group {
			return entries[i].Group == "Apps"
		}
		return strings.ToLower(entries[i].Label) < strings.ToLower(entries[j].Label)
	})
	say("%s", color("1", "Starts at login"))
	for _, e := range entries {
		it := e.Item
		emit(Event{Type: "item", Item: &it})
		mark := map[bool]string{true: color("32", "on "), false: color("2", "off")}[it.Selected]
		say("  %s %-32s %s", mark, it.Label, color("2", it.ID))
	}
	if len(entries) == 0 {
		say("  Nothing starts at login.")
	}
	emit(Event{Type: "done", Count: len(entries)})
	return nil
}

func setStartup(id string, on bool) error {
	kind, ref, _ := strings.Cut(id, ":")
	switch kind {
	case "autostart":
		for _, e := range listAutostart() {
			if e.ID == id {
				return setAutostart(e, on)
			}
		}
		return fmt.Errorf("no autostart entry %q (see preen startup)", ref)
	case "unit":
		for _, e := range listUnits() {
			if e.ID == id {
				return setUnit(ref, on)
			}
		}
		return fmt.Errorf("no user service %q that Preen manages (see preen startup)", ref)
	}
	return fmt.Errorf("unknown startup id %q", id)
}

func setAutostart(e *startupEntry, on bool) error {
	user, _ := autostartDirs()
	override := filepath.Join(user, filepath.Base(e.file))
	b, err := os.ReadFile(override)
	ownFile := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	switch {
	case on && !ownFile:
		if k, err := desktopKeys(e.file); err == nil && (k["Hidden"] == "true" || k["X-GNOME-Autostart-enabled"] == "false") {
			// The system file itself is switched off: a user override switches it on.
			if err := os.MkdirAll(user, 0o755); err != nil {
				return err
			}
			return os.WriteFile(override, []byte("[Desktop Entry]\nType=Application\nName="+e.Label+"\nHidden=false\nX-GNOME-Autostart-enabled=true\n"), 0o644)
		}
		return nil // the system entry already applies
	case on && strings.Contains(string(b), preenMark):
		if e.system != "" && isPreenOverride(string(b)) {
			return os.Remove(override)
		}
		return os.WriteFile(override, []byte(dropLines(string(b), preenMark, "Hidden=true")), 0o644)
	case on:
		s := setKey(string(b), "Hidden", "false")
		if strings.Contains(s, "X-GNOME-Autostart-enabled=false") {
			s = setKey(s, "X-GNOME-Autostart-enabled", "true")
		}
		return os.WriteFile(override, []byte(s), 0o644)
	case !on && !ownFile:
		if err := os.MkdirAll(user, 0o755); err != nil {
			return err
		}
		return os.WriteFile(override, []byte("[Desktop Entry]\nType=Application\nName="+e.Label+"\nHidden=true\n"+preenMark+"\n"), 0o644)
	case strings.Contains(string(b), preenMark):
		return nil // already off
	default:
		return os.WriteFile(override, []byte(insertAfterHeader(dropLines(string(b), "Hidden=false"), "Hidden=true\n"+preenMark+"\n")), 0o644)
	}
}

// isPreenOverride reports whether s is exactly the stub setAutostart writes for a system entry.
func isPreenOverride(s string) bool {
	return strings.HasPrefix(s, "[Desktop Entry]\nType=Application\nName=") && strings.HasSuffix(s, "\nHidden=true\n"+preenMark+"\n") && strings.Count(s, "\n") == 5
}

func dropLines(s string, lines ...string) string {
	var keep []string
	for _, l := range strings.SplitAfter(s, "\n") {
		if !slices.Contains(lines, strings.TrimRight(l, "\n")) {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "")
}

func insertAfterHeader(s, add string) string {
	i := strings.Index(s, "[Desktop Entry]\n")
	if i < 0 {
		return "[Desktop Entry]\n" + add + s
	}
	j := i + len("[Desktop Entry]\n")
	return s[:j] + add + s[j:]
}

func setKey(s, key, val string) string {
	lines := strings.SplitAfter(s, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, key+"=") {
			lines[i] = key + "=" + val + "\n"
			return strings.Join(lines, "")
		}
	}
	return insertAfterHeader(s, key+"="+val+"\n")
}

func setUnit(name string, on bool) error {
	if !unitName.MatchString(name) || matchesAny(name, protectedUnits) {
		return fmt.Errorf("%s is part of the desktop session and is not changed", name)
	}
	verb := map[bool]string{true: "enable", false: "disable"}[on]
	if err := run("systemctl", "--user", verb, name); err != nil {
		return err
	}
	b, _ := os.ReadFile(disabledUnitsFile())
	names := strings.Fields(string(b))
	if !on && !slices.Contains(names, name) {
		names = append(names, name)
	}
	if on {
		names = slices.DeleteFunc(names, func(n string) bool { return n == name })
	}
	os.MkdirAll(stateDir(), 0o700)
	return os.WriteFile(disabledUnitsFile(), []byte(strings.Join(names, "\n")+"\n"), 0o600)
}
