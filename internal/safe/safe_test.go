package safe

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Must be refused. Linux translation of Mole's tests/fuzz_corpus/dangerous_paths.txt.
func dangerous() []string {
	return []string{
		"", "relative/path", "./foo", "~/Documents", "just-a-name", ".Trash",
		"/", "/bin", "/sbin", "/usr", "/usr/bin", "/usr/lib", "/usr/share", "/etc", "/var", "/boot",
		"/dev", "/dev/null", "/proc", "/proc/self/root", "/sys", "/run", "/root", "/snap", "/srv",
		"/bin/bash", "/sbin/init", "/usr/bin/ls", "/etc/passwd", "/etc/sudoers", "/boot/vmlinuz",
		"/var/lib/dpkg", "/var/lib/dpkg/status", "/var/log", "/var/lib/snapd/snaps",
		"/../etc/passwd", "/home/../etc/passwd", "/home/me/../../etc", "/var/../etc/passwd",
		"/tmp/../etc", "/var/cache/..", "/etc/..",
		"/home/me/foo\tbar", "/home/me/foo\nbar",
		"//etc/passwd", "///usr", "/etc/./passwd", "/etc/.",
		"/home", "/home/me", "/opt", "/media", "/mnt", "/tmp", "/swap.img", "/lost+found",
		"/usr/local", "/usr/local/bin", "/usr/local/share",
		"/var/cache", "/var/tmp", "/var/lib/systemd/coredump",
		"/tmp/.X11-unix", "/tmp/.X11-unix/X0", "/tmp/.ICE-unix",
		home, filepath.Dir(home), home + "/", home + "/.config", home + "/.cache", home + "/.local/share",
		home + "/Documents", home + "/Downloads", home + "/snap",
		home + "/.ssh", home + "/.ssh/id_ed25519", home + "/.gnupg/private-keys-v1.d",
		home + "/.local/share/keyrings/login.keyring",
		home + "/.config/google-chrome/Default/Cookies", home + "/.config/google-chrome/Default/Login Data",
		home + "/.mozilla/firefox/x.default/key4.db", home + "/.mozilla/firefox/x.default/logins.json",
	}
}

// Must be allowed: the places Preen actually cleans.
func cleanable() []string {
	return []string{
		home + "/.cache/google-chrome/Default/Cache", home + "/.cache/pip", home + "/.cache/thumbnails/large",
		home + "/.local/share/Trash/files/old.iso", home + "/.gradle/caches", home + "/.npm/_cacache",
		home + "/Downloads/setup.deb", home + "/.config/someapp", home + "/snap/thunderbird",
		"/var/cache/apt/archives/foo.deb", "/var/crash/_usr_bin_x.1000.crash",
		"/var/lib/systemd/coredump/core.x.zst", "/var/lib/snapd/cache/abc", "/var/tmp/old",
		"/tmp/preen-test", "/opt/someapp", "/usr/local/bin/sometool", "/usr/local/someapp",
	}
}

func TestDangerousRefused(t *testing.T) {
	for _, p := range dangerous() {
		if ValidateDelete(p) == nil {
			t.Errorf("allowed dangerous path %q", p)
		}
	}
}

func TestCleanableAllowed(t *testing.T) {
	skipRootHome(t)
	for _, p := range cleanable() {
		if err := ValidateDelete(p); err != nil {
			t.Errorf("refused cleanable path: %v", err)
		}
	}
}

func TestSymlinksCannotEscape(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "etc-link")
	if err := os.Symlink("/etc", link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{link, link + "/passwd", link + "/does-not-exist"} {
		if ValidateDelete(p) == nil {
			t.Errorf("allowed %q through a symlink to /etc", p)
		}
	}
	// A plain file next to the link stays deletable.
	ok := filepath.Join(dir, "plain")
	os.WriteFile(ok, nil, 0o600)
	if err := ValidateDelete(ok); err != nil {
		t.Errorf("refused plain temp file: %v", err)
	}
}

func TestRemoveDeletesOnlyValidated(t *testing.T) {
	f := filepath.Join(t.TempDir(), "x")
	os.WriteFile(f, []byte("x"), 0o600)
	if err := Remove(f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("file still exists after Remove")
	}
	if Remove("/etc/passwd") == nil {
		t.Fatal("Remove accepted /etc/passwd")
	}
}

// Property: whatever the input, an accepted path is never a system root, a
// top-level entry, an ancestor of $HOME, or inside a secrets folder.
func FuzzValidateDelete(f *testing.F) {
	for _, p := range append(dangerous(), cleanable()...) {
		f.Add(p)
	}
	critical := []string{"/bin", "/sbin", "/lib", "/lib64", "/etc", "/boot", "/proc", "/sys", "/dev", "/run", "/root", "/snap", "/srv"}
	f.Fuzz(func(t *testing.T, s string) {
		if ValidateDelete(s) != nil {
			return
		}
		if !filepath.IsAbs(s) || strings.Contains("/"+s+"/", "/../") {
			t.Fatalf("accepted non-absolute or '..' path %q", s)
		}
		p := filepath.Clean(s)
		if p == "/" || filepath.Dir(p) == "/" || p == home || strings.HasPrefix(home+"/", p+"/") {
			t.Fatalf("accepted root, top-level or home ancestor %q", s)
		}
		for _, c := range critical {
			if p == c || strings.HasPrefix(p, c+"/") {
				t.Fatalf("accepted system path %q", s)
			}
		}
		if strings.HasPrefix(p, "/usr/") && !strings.HasPrefix(p, "/usr/local/") {
			t.Fatalf("accepted /usr path %q", s)
		}
		if p == home+"/.ssh" || p == home+"/.gnupg" || strings.HasPrefix(p, home+"/.ssh/") || strings.HasPrefix(p, home+"/.gnupg/") {
			t.Fatalf("accepted secrets path %q", s)
		}
	})
}

var passwordStores = []string{"Login Data", "Login Data-journal", "key4.db", "logins.json", "cert9.db", "Web Data", "places.sqlite", "Bookmarks"}

func TestValidatePrivacy(t *testing.T) {
	skipRootHome(t)
	ok := []string{
		home + "/.config/google-chrome/Default/History", home + "/.config/google-chrome/Profile 1/Cookies",
		home + "/.config/google-chrome/Default/Network/Cookies", home + "/.mozilla/firefox/x.default/cookies.sqlite",
		home + "/.local/share/recently-used.xbel", home + "/.local/share/RecentDocuments/a.desktop", home + "/.bash_history",
	}
	for _, p := range ok {
		if err := ValidatePrivacy(p); err != nil {
			t.Errorf("refused %q: %v", p, err)
		}
	}
	bad := []string{"/tmp/History", "/etc/History", home + "/.ssh/History", home, home + "/.config", home + "/Documents/report.pdf", home + "/../History"}
	for _, n := range passwordStores {
		bad = append(bad, home+"/.config/google-chrome/Default/"+n, home+"/.mozilla/firefox/x.default/"+n)
	}
	for _, p := range bad {
		if ValidatePrivacy(p) == nil {
			t.Errorf("accepted %q", p)
		}
	}
	if ValidateDelete(home+"/.config/google-chrome/Default/Cookies") == nil {
		t.Error("ValidateDelete accepted Cookies")
	}
	link := filepath.Join(t.TempDir(), "x")
	if err := os.Symlink("/etc/passwd", link); err == nil && ValidatePrivacy(link) == nil {
		t.Error("accepted symlink")
	}
}

// Property: neither validator ever accepts a password, key or certificate store.
func FuzzValidatePrivacy(f *testing.F) {
	for _, n := range passwordStores {
		f.Add(home + "/.config/google-chrome/Default/" + n)
	}
	f.Add(home + "/.bash_history")
	f.Fuzz(func(t *testing.T, s string) {
		base := filepath.Base(filepath.Clean(s))
		for _, n := range []string{"Login Data", "key4.db", "logins.json", "cert9.db"} {
			if base == n && (ValidatePrivacy(s) == nil || ValidateDelete(s) == nil) {
				t.Fatalf("accepted password store %q", s)
			}
		}
		if ValidatePrivacy(s) == nil && !strings.HasPrefix(filepath.Clean(s), home+"/") {
			t.Fatalf("accepted privacy path outside home %q", s)
		}
	})
}

func TestHomeTrash(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	for i := 0; i < 2; i++ {
		f := filepath.Join(tmp, "a b%.txt")
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := homeTrash(f); err != nil {
			t.Fatal(err)
		}
	}
	trash := filepath.Join(tmp, "data", "Trash")
	for _, name := range []string{"a b%.txt", "a b%.txt.2"} {
		if _, err := os.Stat(filepath.Join(trash, "files", name)); err != nil {
			t.Error(err)
		}
		b, err := os.ReadFile(filepath.Join(trash, "info", name+".trashinfo"))
		if err != nil || !strings.Contains(string(b), "Path="+filepath.ToSlash(tmp)+"/a%20b%25.txt\n") {
			t.Errorf("info %s = %q, %v", name, b, err)
		}
	}
}

// Package builds (rpmbuild, sbuild) run as root, and /root is a system path by design.
func skipRootHome(t *testing.T) {
	if home == "/root" || strings.HasPrefix(home, "/root/") {
		t.Skip("HOME is /root, which ValidateDelete refuses on purpose")
	}
}
