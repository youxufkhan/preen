package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeHome points $HOME and XDG dirs at a temp folder and creates the given files.
func fakeHome(t *testing.T, files ...string) string {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(h, ".local/state"))
	for _, f := range files {
		p := filepath.Join(h, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, make([]byte, 8192), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func TestCleanAppliesOnlyChosenItemsAndHonorsWhitelist(t *testing.T) {
	h := fakeHome(t, ".cache/someapp/blob", ".cache/keep/blob", ".cache/pip/wheel", ".local/share/Trash/files/old.iso")
	os.MkdirAll(filepath.Join(h, ".config/preen"), 0o755)
	os.WriteFile(filepath.Join(h, ".config/preen/whitelist"), []byte("~/.cache/keep\n"), 0o644)
	wl, err := loadWhitelist()
	if err != nil {
		t.Fatal(err)
	}
	items := cleanScan(wl)
	byID := map[string]*Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	for _, id := range []string{"app-cache", "pip", "trash"} {
		if byID[id] == nil {
			t.Fatalf("missing item %q", id)
		}
	}
	for _, e := range byID["app-cache"].Entries {
		if filepath.Base(e.Path) == "keep" || filepath.Base(e.Path) == "pip" {
			t.Fatalf("app-cache includes %s", e.Path)
		}
	}
	jsonOut = true
	defer func() { jsonOut = false }()
	if err := runPlan("clean", "t", items, &opts{yes: true, only: map[string]bool{"app-cache": true, "trash": true}}, false); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]bool{".cache/someapp": false, ".local/share/Trash/files/old.iso": false, ".cache/keep/blob": true, ".cache/pip/wheel": true} {
		if exists(filepath.Join(h, f)) != want {
			t.Errorf("%s exists=%v, want %v", f, !want, want)
		}
	}
	if !exists(filepath.Join(h, ".local/state/preen/operations.log")) {
		t.Error("operations log not written")
	}
}

func TestUnreadableWhitelistStops(t *testing.T) {
	h := fakeHome(t)
	os.MkdirAll(filepath.Join(h, ".config/preen/whitelist"), 0o755) // a directory cannot be read as a file
	if _, err := loadWhitelist(); err == nil {
		t.Fatal("expected an error for an unreadable whitelist")
	}
}

func TestFreeableIgnoresFilesLinkedFromOutside(t *testing.T) {
	h := fakeHome(t, "cache/blob", "solo/file")
	os.MkdirAll(filepath.Join(h, "project"), 0o755)
	if err := os.Link(filepath.Join(h, "cache/blob"), filepath.Join(h, "project/blob")); err != nil {
		t.Skip("hard links unsupported:", err)
	}
	if du, fr := diskUsage(filepath.Join(h, "cache")), freeable(filepath.Join(h, "cache")); fr >= du {
		t.Errorf("freeable %d should be below du %d when the file is linked elsewhere", fr, du)
	}
	if freeable(filepath.Join(h, "solo")) == 0 {
		t.Error("an unlinked file should be freeable")
	}
	if freeable(h) < 8192 {
		t.Error("both links inside the scan: the file should count")
	}
}

func TestPurgeFindsOnlyRealArtifacts(t *testing.T) {
	h := fakeHome(t,
		"p/web/package.json", "p/web/node_modules/x/index.js",
		"p/stray/node_modules/y.js", // no package.json: not a project
		"p/rs/Cargo.toml", "p/rs/target/debug/app",
		"p/py/.venv/pyvenv.cfg", "p/py/.venv/lib/z.py")
	got := map[string]bool{}
	for _, it := range purgeScan([]string{filepath.Join(h, "p")}) {
		got[it.ID] = true
	}
	for _, want := range []string{"p/web/node_modules", "p/rs/target", "p/py/.venv"} {
		if !got[filepath.Join(h, want)] {
			t.Errorf("missing %s", want)
		}
	}
	if got[filepath.Join(h, "p/stray/node_modules")] {
		t.Error("node_modules without package.json was treated as an artifact")
	}
}

func TestInstallerScan(t *testing.T) {
	h := fakeHome(t, "Downloads/app_1.0_amd64.deb", "Downloads/tool.AppImage", "Downloads/notes.txt")
	sel := map[string]bool{}
	for _, it := range installerScan() {
		sel[filepath.Base(it.ID)] = it.Selected
	}
	if !sel["app_1.0_amd64.deb"] || sel["tool.AppImage"] || len(sel) != 2 {
		t.Errorf("unexpected installer selection: %v (home %s)", sel, h)
	}
}

func TestDesktopParsing(t *testing.T) {
	h := fakeHome(t)
	p := filepath.Join(h, "x.desktop")
	os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=My App\nName[de]=Meine\nExec=env FOO=1 \"/opt/My App/run\" %U\nIcon=myapp\n[Desktop Action new]\nName=New\n"), 0o644)
	d, ok := parseDesktop(p)
	if !ok || d.name != "My App" || d.icon != "myapp" {
		t.Fatalf("parsed %+v ok=%v", d, ok)
	}
	for in, want := range map[string]string{
		`env FOO=1 /usr/bin/app --x`:             "/usr/bin/app",
		`"/opt/YouTube Music/youtube-music" %U`:  "/opt/YouTube Music/youtube-music",
		`pkexec /usr/bin/software-properties-qt`: "/usr/bin/software-properties-qt",
		`"/opt/a \"b\"/run"`:                     `/opt/a "b"/run`,
	} {
		if got := execPath(in); got != want {
			t.Errorf("execPath(%s) = %q, want %q", in, got, want)
		}
	}
	os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=Hidden\nNoDisplay=true\n"), 0o644)
	if _, ok := parseDesktop(p); ok {
		t.Error("NoDisplay entry should be skipped")
	}
}

func TestSmallParsers(t *testing.T) {
	if parseSize("512.5M") != 537395200 || parseSize("1G") != 1<<30 {
		t.Error("parseSize")
	}
	if lastField("Archived and active journals take up 196.8M in the file system.") != "196.8M" {
		t.Error("lastField")
	}
	if !verLess("7.0.0-34-generic", "7.0.0-38-generic") || verLess("7.0.10-1-generic", "7.0.9-1-generic") {
		t.Error("verLess")
	}
	if human(1_500_000) != "1.5 MB" || human(999) != "999 B" {
		t.Error("human:", human(1_500_000))
	}
}

func TestLockedBy(t *testing.T) {
	dir := t.TempDir()
	live, dead := filepath.Join(dir, "live"), filepath.Join(dir, "dead")
	os.Symlink("my-host-name-"+strconv.Itoa(os.Getpid()), live)
	os.Symlink("my-host-name-999999999", dead)
	if !lockedBy(live) || lockedBy(dead) || lockedBy(filepath.Join(dir, "none")) {
		t.Error("lockedBy")
	}
}

func TestPackageGuards(t *testing.T) {
	if !have("dpkg-query") {
		t.Skip("not a dpkg system")
	}
	for _, p := range []string{"bash", "coreutils", "", "../etc", "kubuntu-desktop",
		"btop+", "btop-", "bt*", "~nbtop", "?name(btop)", "btop:amd64", "-btop", "Btop", "a b"} {
		if checkRemovablePackage(p) == nil {
			t.Errorf("package %q passed the removal guard", p)
		}
	}
	for _, s := range []string{"core22", "snapd", "bare", "gnome-46-2404", "a/b", "fire*", "firefox-", "-firefox"} {
		if checkRemovableSnap(s) == nil {
			t.Errorf("snap %q passed the removal guard", s)
		}
	}
}

func TestRunPlanSkipsOnlyDependantsOfAFailure(t *testing.T) {
	fakeHome(t)
	jsonOut = true
	defer func() { jsonOut = false }()
	ran := map[string]bool{}
	step := func(id string, err error) func() error {
		return func() error { ran[id] = true; return err }
	}
	items := []*Item{
		{ID: "a", Group: "Apps", Label: "a", Selected: true, apply: step("a", errors.New("boom"))},
		{ID: "b", Group: "Apps", Label: "b", Selected: true, apply: step("b", nil)},
		{ID: "a-left", Group: "Leftovers", Label: "a-left", Selected: true, Requires: []string{"a"}, apply: step("a-left", nil)},
		{ID: "b-left", Group: "Leftovers", Label: "b-left", Selected: true, Requires: []string{"b"}, apply: step("b-left", nil)},
		{ID: "shared", Group: "Leftovers", Label: "shared", Selected: true, Requires: []string{"a", "b"}, apply: step("shared", nil)},
	}
	if err := runPlan("t", "t", items, &opts{yes: true}, false); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{"a": true, "b": true, "b-left": true, "a-left": false, "shared": false} {
		if ran[id] != want {
			t.Errorf("%s ran=%v, want %v", id, ran[id], want)
		}
	}
}

func TestRunPlanDeselectsItemsWhoseRequirementIsDisabled(t *testing.T) {
	fakeHome(t)
	jsonOut = true
	defer func() { jsonOut = false }()
	ran := false
	items := []*Item{
		{ID: "app", Group: "Apps", Label: "app", Disabled: true, Selected: true},
		{ID: "left", Group: "Leftovers", Label: "left", Selected: true, Requires: []string{"app"}, apply: func() error { ran = true; return nil }},
	}
	if err := runPlan("t", "t", items, &opts{yes: true}, false); err != nil {
		t.Fatal(err)
	}
	if ran || items[1].Selected {
		t.Error("a leftover ran although the removal it depends on was disabled")
	}
}

func TestAptHostsFoldsAppsAnotherPurgeRemoves(t *testing.T) {
	apps := []*App{{ID: "apt:lib-app"}, {ID: "apt:plugin"}, {ID: "flatpak:x"}}
	rem := []*Item{
		{Entries: []Entry{{Path: "lib-app"}, {Path: "plugin"}}},
		{Entries: []Entry{{Path: "plugin"}}},
		{Entries: []Entry{{Path: "flatpak x"}}},
	}
	if h := aptHosts(apps, rem); len(h) != 1 || h[1] != 0 {
		t.Errorf("want plugin folded into lib-app, got %v", h)
	}
	rem[1].Entries = append(rem[1].Entries, Entry{Path: "lib-app"}) // each removes the other
	if h := aptHosts(apps, rem); len(h) != 1 || h[1] != 0 {
		t.Errorf("mutual removal: want the first app kept, got %v", h)
	}
	rem[0].Disabled = true // a protected app cannot carry the other one
	if h := aptHosts(apps, rem); len(h) != 1 || h[0] != 1 {
		t.Errorf("disabled host: want lib-app folded into plugin, got %v", h)
	}
}

func TestUninstallPlanArguments(t *testing.T) {
	h := fakeHome(t)
	jsonOut = true
	defer func() { jsonOut = false }()
	app := &App{ID: "local:" + filepath.Join(h, "x.desktop"), Name: "X", Source: "local", names: map[string]bool{}}
	if err := uninstallPlan([]*App{app}, []string{app.ID, "--dry-run"}, false, &opts{dryRun: true}); err == nil || !strings.Contains(err.Error(), "flag") {
		t.Errorf("a flag after the app id should explain flag order, got %v", err)
	}
	if err := uninstallPlan([]*App{app}, []string{app.ID, app.ID}, false, &opts{dryRun: true}); err != nil {
		t.Errorf("a repeated id should be accepted once, got %v", err)
	}
}

func TestMarkInstallerPackages(t *testing.T) {
	f := filepath.Join(t.TempDir(), "initial-status.gz")
	out, _ := os.Create(f)
	zw := gzip.NewWriter(out)
	zw.Write([]byte("Package: foo\nStatus: install ok installed\nDescription: " + strings.Repeat("x", 100_000) + "\n\nPackage: bar\nStatus: deinstall ok config-files\n\nPackage: baz\nStatus: install ok installed\n"))
	zw.Close()
	out.Close()
	apps := map[string]*App{"apt:foo": {}, "apt:bar": {}, "apt:baz": {}}
	if !markInstallerPackages(apps, f) {
		t.Fatal("inventory not read")
	}
	if !apps["apt:foo"].systemInstalled || apps["apt:bar"].systemInstalled || !apps["apt:baz"].systemInstalled {
		t.Errorf("foo=%v bar=%v baz=%v", apps["apt:foo"].systemInstalled, apps["apt:bar"].systemInstalled, apps["apt:baz"].systemInstalled)
	}
	if markInstallerPackages(apps, filepath.Join(t.TempDir(), "missing.gz")) {
		t.Error("a missing inventory should report false")
	}
}

func TestFailedUnits(t *testing.T) {
	out := `app-orca\x2dide@8e51c7ec.service loaded failed failed Orca
cups.service loaded failed failed CUPS Scheduler
app-foo.scope loaded failed failed foo`
	got := failedUnits(out)
	if len(got) != 1 || got[0] != "CUPS Scheduler (cups.service)" {
		t.Errorf("failedUnits = %q", got)
	}
}

func TestCancelledPasswordPromptStopsTheRun(t *testing.T) {
	fakeHome(t)
	jsonOut = true
	defer func() { jsonOut = false; helperRunner = runHelper }()
	helperRunner = func([]string) (map[string]Event, error) { return map[string]Event{}, errAuthCancelled }
	ran := false
	items := []*Item{
		{ID: "apt-app", Group: "Apps", Label: "apt app", Selected: true, Root: true, action: "pkg-remove:x"},
		{ID: "user-app", Group: "Apps", Label: "user app", Selected: true, apply: func() error { ran = true; return nil }},
	}
	if err := runPlan("t", "t", items, &opts{yes: true}, false); err != nil {
		t.Fatal(err)
	}
	if ran {
		t.Error("a user-level item ran after the password prompt was dismissed")
	}
}

func TestAllSelectsOnlyReviewItems(t *testing.T) {
	fakeHome(t)
	items := []*Item{
		{ID: "r", Risk: "review"},
		{ID: "p", Risk: "personal"},
		{ID: "shared", Risk: "safe", Note: "also used by Y"},
	}
	runPlan("t", "t", items, &opts{dryRun: true, all: true}, false)
	got := map[string]bool{}
	for _, it := range items {
		got[it.ID] = it.Selected
	}
	if !got["r"] || got["p"] || got["shared"] {
		t.Errorf("--all selected %v", got)
	}
}

// planID returns the id of the newest saved plan for cmd.
func planID(t *testing.T, cmd string) string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(plansDir(), cmd+"-*.json"))
	if len(files) == 0 {
		t.Fatal("no plan saved")
	}
	return strings.TrimSuffix(filepath.Base(files[len(files)-1]), ".json")
}

func TestFromPlanAppliesOnlyWhatWasReviewed(t *testing.T) {
	h := fakeHome(t, ".cache/old/blob")
	o := &opts{dryRun: true}
	items, _ := o.scan("clean", func() []*Item { return cleanScan(nil) })
	if err := runPlan("clean", "t", items, o, false); err != nil {
		t.Fatal(err)
	}
	id := planID(t, "clean")
	fakeFile := filepath.Join(h, ".cache/new/blob") // appears after the review
	os.MkdirAll(filepath.Dir(fakeFile), 0o755)
	os.WriteFile(fakeFile, []byte("x"), 0o644)

	o = &opts{yes: true, fromPlan: id, only: map[string]bool{"app-cache": true}}
	items, err := o.scan("clean", func() []*Item { t.Fatal("scanned again"); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := runPlan("clean", "t", items, o, false); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(h, ".cache/old")) {
		t.Error("the reviewed folder was not removed")
	}
	if !exists(fakeFile) {
		t.Error("a folder that was never reviewed was removed")
	}
	if _, err := loadPlan("clean", id); err == nil {
		t.Error("an applied plan can be applied again")
	}
}

func TestLoadPlanRefusesBadPlans(t *testing.T) {
	fakeHome(t)
	os.MkdirAll(plansDir(), 0o700)
	write := func(id string, p savedPlan, mode os.FileMode) {
		b, _ := json.Marshal(p)
		os.WriteFile(filepath.Join(plansDir(), id+".json"), b, mode)
		os.Chmod(filepath.Join(plansDir(), id+".json"), mode)
	}
	now := time.Now()
	write("clean-a", savedPlan{Cmd: "clean", Time: now, Items: []savedItem{{Item: Item{ID: "x", Root: true}, Action: "pkg-remove:bash"}}}, 0o600)
	write("clean-b", savedPlan{Cmd: "clean", Time: now, Items: []savedItem{{Item: Item{ID: "x", Root: true}, Action: "rm-rf"}}}, 0o600)
	write("clean-c", savedPlan{Cmd: "clean", Time: now.Add(-25 * time.Hour)}, 0o600)
	write("clean-d", savedPlan{Cmd: "clean", Time: now}, 0o666)
	write("clean-e", savedPlan{Cmd: "purge", Time: now}, 0o600)
	write("purge-f", savedPlan{Cmd: "purge", Time: now}, 0o600)
	for _, id := range []string{"clean-a", "clean-b", "clean-c", "clean-d", "clean-e", "purge-f", "clean-../x", "clean-", "clean-missing"} {
		if _, err := loadPlan("clean", id); err == nil {
			t.Errorf("plan %q was accepted", id)
		}
	}
	write("clean-ok", savedPlan{Cmd: "clean", Time: now, Items: []savedItem{{Item: Item{ID: "apt-cache", Root: true}, Action: "apt-clean"}}}, 0o600)
	if items, err := loadPlan("clean", "clean-ok"); err != nil || len(items) != 1 || items[0].action != "apt-clean" {
		t.Errorf("a valid plan was refused: %v %v", items, err)
	}
}

func TestFromPlanChecksRunningAppsAgain(t *testing.T) {
	h := fakeHome(t, ".config/app/Cache/blob")
	self, _ := os.ReadFile("/proc/self/comm")
	it := hold(&Item{ID: "electron:app", Group: "Apps", Label: "App cache", Risk: "safe", Selected: true,
		Entries: []Entry{{Path: filepath.Join(h, ".config/app/Cache"), Bytes: 1}}}, guard{Who: "App"})
	o := &opts{dryRun: true}
	o.scan("clean", func() []*Item { return nil })
	runPlan("clean", "t", []*Item{it}, o, false)
	id := planID(t, "clean")

	// the app starts after the review
	b, _ := os.ReadFile(filepath.Join(plansDir(), id+".json"))
	b = []byte(strings.Replace(string(b), `"guard":{"who":"App"}`, `"guard":{"who":"App","procs":["`+strings.TrimSpace(string(self))+`"]}`, 1))
	os.WriteFile(filepath.Join(plansDir(), id+".json"), b, 0o600)

	o = &opts{yes: true, fromPlan: id, only: map[string]bool{"electron:app": true}}
	items, err := o.scan("clean", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].Disabled || items[0].Busy != "App" {
		t.Fatalf("running app not detected: %+v", items)
	}
	runPlan("clean", "t", items, o, false)
	if !exists(filepath.Join(h, ".config/app/Cache/blob")) {
		t.Error("removed files of an app that is running")
	}
}

func TestFromPlanOnlyForPlanCommands(t *testing.T) {
	fakeHome(t)
	if err := runPlan("optimize", "t", nil, &opts{yes: true, fromPlan: "optimize-x"}, false); err == nil {
		t.Error("--from-plan accepted by a command that cannot save plans")
	}
}

func TestTopProcsGroupsByName(t *testing.T) {
	var pids []int
	for range 2 {
		c := exec.Command("sleep", "5")
		if err := c.Start(); err != nil {
			t.Skip(err)
		}
		defer c.Process.Kill()
		pids = append(pids, c.Process.Pid)
	}
	a := raw{procs: map[int]uint64{pids[0]: 0, pids[1]: 0}}
	b := raw{procs: map[int]uint64{pids[0]: 50, pids[1]: 30}}
	got := topProcs(a, b, 1)
	if len(got) != 1 || got[0].Name != "sleep" || got[0].Count != 2 || got[0].CPU != 80 {
		t.Errorf("topProcs = %+v", got)
	}
}

func TestHelperCommand(t *testing.T) {
	got := strings.Join(helperCommand("/usr/bin/preen", "", "", false, []string{"apt-clean"}), " ")
	if got != "pkexec /usr/bin/preen helper apt-clean" {
		t.Errorf("installed: %s", got)
	}
	got = strings.Join(helperCommand("/tmp/.mount_x/usr/bin/preen", "/home/u/Preen.AppImage", "/tmp/.mount_x", false, []string{"apt-clean"}), " ")
	if got != "pkexec /home/u/Preen.AppImage helper apt-clean" {
		t.Errorf("appimage: %s", got)
	}
	// a stray APPIMAGE variable outside an AppImage changes nothing
	got = strings.Join(helperCommand("/usr/bin/preen", "/home/u/x.AppImage", "/tmp/.mount_x", false, nil), " ")
	if got != "pkexec /usr/bin/preen helper" {
		t.Errorf("stray env: %s", got)
	}
}

func TestNativeParsers(t *testing.T) {
	dnf := "Package              Arch   Version      Repository      Size\nRemoving:\n nano                x86_64 0:9.2-1.fc45 fedora       2.9 MiB\nRemoving dependent packages:\n nano-default-editor noarch 0:9.2-1.fc45 fedora     514.0   B\n\nTransaction Summary:\n Removing:           2 packages\n"
	if got := parseDnfRemoval(dnf); !slices.Equal(got, []string{"nano", "nano-default-editor"}) {
		t.Errorf("dnf removal = %v", got)
	}
	if got := parseDnfRemoval("Nothing to do."); len(got) != 0 {
		t.Errorf("dnf nothing = %v", got)
	}
	if got := parsePacmanRemoval("error: failed to prepare transaction (could not satisfy dependencies)\n:: removing glibc breaks dependency 'glibc' required by acl"); got != nil {
		t.Errorf("pacman refused = %v", got)
	}
	if got := parsePacmanRemoval("nano\nnano-syntax"); !slices.Equal(got, []string{"nano", "nano-syntax"}) {
		t.Errorf("pacman removal = %v", got)
	}
	zyp := "Reading installed packages...\n\nThe following 4 packages are going to be REMOVED:\n  file-magic liblz1 libmagic1 nano\n\n4 packages to remove.\n"
	if got := parseZypperRemoval(zyp); !slices.Equal(got, []string{"file-magic", "liblz1", "libmagic1", "nano"}) {
		t.Errorf("zypper removal = %v", got)
	}
	owners := parsePacmanOwners("error: No package owns /nope\n/usr/share/applications/nano.desktop is owned by nano 9.4-1")
	if len(owners) != 1 || owners["/usr/share/applications/nano.desktop"] != "nano" {
		t.Errorf("pacman owners = %v", owners)
	}
	want := map[string]bool{"/usr/share/applications/a.desktop": true}
	rpm := parseRPMOwners("/usr/bin/a|a\n/usr/share/applications/a.desktop|a\nfile /x is not owned by any package", want)
	if len(rpm) != 1 || rpm["/usr/share/applications/a.desktop"] != "a" {
		t.Errorf("rpm owners = %v", rpm)
	}
	if in := parseRPMInfo("bash|8865529|1793515654\nbad line"); in["bash"] != (pkgInfo{8865529, 1793515654}) || len(in) != 1 {
		t.Errorf("rpm info = %v", in)
	}
	if in := parsePacmanInfo("Name            : nano\nInstalled Size  : 2.89 MiB\nName            : bash\nInstalled Size  : 512.00 KiB"); in["nano"].bytes != 3030384 || in["bash"].bytes != 512<<10 {
		t.Errorf("pacman info = %v", in)
	}
	stale := pacmanStale([]string{"/c/htop-3.5.3-1-x86_64.pkg.tar.zst", "/c/htop-3.5.3-1-x86_64.pkg.tar.zst.sig", "/c/nano-9.3-1-x86_64.pkg.tar.zst", "/c/lib32-foo-1-2-x86_64.pkg.tar.xz"},
		map[string]bool{"htop-3.5.3-1": true, "nano-9.4-1": true})
	if !slices.Equal(stale, []string{"/c/nano-9.3-1-x86_64.pkg.tar.zst", "/c/lib32-foo-1-2-x86_64.pkg.tar.xz"}) {
		t.Errorf("pacman stale = %v", stale)
	}
	for _, bad := range []string{"-Rns", "glibc", "kernel-core", "a b", "x*", "NetworkManager"} {
		if nativeName.MatchString(bad) && !nativeProtected(bad) {
			t.Errorf("%q accepted as removable", bad)
		}
	}
}

func TestStartupToggleRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "cfg"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(tmp, "xdg"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	sys := filepath.Join(tmp, "xdg", "autostart")
	user := filepath.Join(tmp, "cfg", "autostart")
	os.MkdirAll(sys, 0o755)
	os.MkdirAll(user, 0o755)
	os.WriteFile(filepath.Join(sys, "tray.desktop"), []byte("[Desktop Entry]\nType=Application\nName=Tray\nExec=tray\n"), 0o644)
	os.WriteFile(filepath.Join(sys, "gnomeonly.desktop"), []byte("[Desktop Entry]\nType=Application\nName=G\nOnlyShowIn=GNOME;\n"), 0o644)
	own := "[Desktop Entry]\nType=Application\nName=Mine\nExec=mine\n"
	os.WriteFile(filepath.Join(user, "mine.desktop"), []byte(own), 0o644)

	state := func() map[string]bool {
		m := map[string]bool{}
		for _, e := range listAutostart() {
			m[e.ID] = e.Selected
		}
		return m
	}
	if got := state(); len(got) != 2 || !got["autostart:tray.desktop"] || !got["autostart:mine.desktop"] {
		t.Fatalf("initial = %v", got)
	}
	for _, id := range []string{"autostart:tray.desktop", "autostart:mine.desktop"} {
		if err := setStartup(id, false); err != nil {
			t.Fatal(err)
		}
		if err := setStartup(id, false); err != nil { // idempotent
			t.Fatal(err)
		}
	}
	if got := state(); got["autostart:tray.desktop"] || got["autostart:mine.desktop"] || len(got) != 2 {
		t.Fatalf("after disable = %v", got)
	}
	for _, id := range []string{"autostart:tray.desktop", "autostart:mine.desktop"} {
		if err := setStartup(id, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(user, "tray.desktop")); !os.IsNotExist(err) {
		t.Error("override for the system entry was not removed")
	}
	if b, _ := os.ReadFile(filepath.Join(user, "mine.desktop")); string(b) != own {
		t.Errorf("user entry not restored byte for byte: %q", b)
	}
	os.WriteFile(filepath.Join(sys, "off.desktop"), []byte("[Desktop Entry]\nType=Application\nName=Off\nX-GNOME-Autostart-enabled=false\n"), 0o644)
	if got := state(); got["autostart:off.desktop"] {
		t.Fatal("vendor-disabled entry listed as on")
	}
	if err := setStartup("autostart:off.desktop", true); err != nil || !state()["autostart:off.desktop"] {
		t.Errorf("enabling a vendor-disabled entry: err %v, state %v", err, state())
	}
	if setStartup("unit:pipewire.service", false) == nil || setUnit("../x.service", false) == nil {
		t.Error("protected or invalid unit accepted")
	}
}

func TestDisksIsNeverNullInJSON(t *testing.T) {
	old := mountsFile
	defer func() { mountsFile = old }()
	mountsFile = filepath.Join(t.TempDir(), "mounts") // no such file, so no disks
	if b, _ := json.Marshal(disks()); string(b) != "[]" {
		t.Errorf("disks() = %s, want []", b)
	}
}
