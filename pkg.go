package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Native package managers other than apt. apt keeps its own code paths; on a
// Debian-family system pkgBackend is "" and nothing in this file runs.
func pkgBackend() string {
	switch {
	case have("apt-get") || exists("/var/lib/dpkg/status"): // not the dpkg binary: Arch and Fedora package it for building .debs
		return ""
	case have("pacman"):
		return "pacman"
	case have("zypper") && have("rpm"):
		return "zypper"
	case have("dnf") && have("rpm"):
		return "dnf"
	}
	return ""
}

var backendLabel = map[string]string{"dnf": "Fedora package", "pacman": "Arch package", "zypper": "openSUSE package"}

// rpm and pacman package names. No leading '-' (read as an option), no glob or shell characters.
var nativeName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_+.@-]*$`)

// Packages whose removal breaks the system on rpm and pacman distros, on top of protectedPkgs (lowercase).
var protectedNative = []string{
	"glibc*", "filesystem", "base", "pacman*", "rpm*", "dnf*", "libdnf*", "zypper", "libzypp", "kernel*", "linux",
	"linux-lts", "linux-zen", "linux-hardened", "linux-firmware*", "fedora-*", "opensuse-*", "plasma-workspace",
	"gnome-session*", "mutter", "networkmanager*", "shadow*", "util-linux*", "pam*", "selinux*", "*-release",
}

func nativeProtected(name string) bool {
	n := strings.ToLower(name)
	return matchesAny(n, protectedPkgs) || matchesAny(n, protectedNative)
}

// cmdOutC runs with the C locale, because the parsers below read English labels,
// and gives up after 30 s so a package manager waiting on a lock can't stall a scan.
func cmdOutC(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), "LANG=C", "LC_ALL=C")
	out, _ := c.Output()
	return strings.TrimSpace(string(out))
}

// nativeOwners maps each file to the package that installed it.
func nativeOwners(backend string, files []string) map[string]string {
	if len(files) == 0 {
		return map[string]string{}
	}
	if backend == "pacman" {
		return parsePacmanOwners(cmdOutC("pacman", append([]string{"-Qo"}, files...)...))
	}
	want := map[string]bool{}
	for _, f := range files {
		want[f] = true
	}
	return parseRPMOwners(cmdOutC("rpm", append([]string{"-qf", "--qf", `[%{FILENAMES}|%{=NAME}\n]`}, files...)...), want)
}

// parsePacmanOwners reads "/usr/share/applications/nano.desktop is owned by nano 9.4-1".
func parsePacmanOwners(out string) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		path, rest, ok := strings.Cut(l, " is owned by ")
		if f := strings.Fields(rest); ok && len(f) > 0 {
			m[path] = f[0]
		}
	}
	return m
}

// parseRPMOwners reads "file|package" lines, one per file of each owning package,
// and keeps only the files that were asked about, so a misordered line can't misattribute.
func parseRPMOwners(out string, want map[string]bool) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if path, name, ok := strings.Cut(l, "|"); ok && want[path] {
			m[path] = name
		}
	}
	return m
}

type pkgInfo struct {
	bytes, installed int64
}

// nativeInfo returns installed size and install time (unix, 0 when unknown) per package.
func nativeInfo(backend string, pkgs []string) map[string]pkgInfo {
	if len(pkgs) == 0 {
		return map[string]pkgInfo{}
	}
	if backend == "pacman" {
		return parsePacmanInfo(cmdOutC("pacman", append([]string{"-Qi"}, pkgs...)...))
	}
	return parseRPMInfo(cmdOutC("rpm", append([]string{"-q", "--qf", `%{NAME}|%{SIZE}|%{INSTALLTIME}\n`}, pkgs...)...))
}

func parseRPMInfo(out string) map[string]pkgInfo {
	m := map[string]pkgInfo{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Split(l, "|")
		if len(f) != 3 {
			continue
		}
		b, err1 := strconv.ParseInt(f[1], 10, 64)
		t, err2 := strconv.ParseInt(f[2], 10, 64)
		if err1 == nil && err2 == nil {
			m[f[0]] = pkgInfo{b, t}
		}
	}
	return m
}

// parsePacmanInfo reads the "Name" and "Installed Size  : 2.89 MiB" lines of pacman -Qi.
func parsePacmanInfo(out string) map[string]pkgInfo {
	m := map[string]pkgInfo{}
	name := ""
	for _, l := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "Name":
			name = strings.TrimSpace(v)
		case "Installed Size":
			if name != "" {
				m[name] = pkgInfo{bytes: parseSize(strings.ReplaceAll(strings.ReplaceAll(v, "iB", ""), " ", ""))}
			}
		}
	}
	return m
}

// nativeSimulate lists every package removing pkg would take with it, pkg included.
// nil means the package manager refused or the package isn't installed.
func nativeSimulate(backend, pkg string) []string {
	switch backend {
	case "dnf": // removal needs only the installed-package database, never the network
		return parseDnfRemoval(cmdOutC("dnf", "--disablerepo=*", "remove", "--assumeno", pkg))
	case "pacman":
		return parsePacmanRemoval(cmdOutC("pacman", "-Rs", "--print", "--print-format", "%n", pkg))
	case "zypper":
		return parseZypperRemoval(cmdOutC("zypper", "-n", "rm", "--dry-run", pkg))
	}
	return nil
}

// parseDnfRemoval reads the package names out of dnf5's transaction table:
// rows under "Removing…:" headings start with a space; "Transaction Summary:" ends it.
func parseDnfRemoval(out string) []string {
	var names []string
	in := false
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "Transaction Summary"):
			return names
		case strings.HasPrefix(l, "Removing"):
			in = true
		case strings.HasPrefix(l, " ") && in:
			if f := strings.Fields(l); len(f) > 0 {
				names = append(names, f[0])
			}
		case l != "" && !strings.HasPrefix(l, " "):
			in = false
		}
	}
	return names
}

// parsePacmanRemoval reads one name per line; pacman reports a refused transaction as text, not an exit code.
func parsePacmanRemoval(out string) []string {
	if strings.Contains(out, "error:") {
		return nil
	}
	return strings.Fields(out)
}

// parseZypperRemoval reads the indented name lines after "…going to be REMOVED:".
func parseZypperRemoval(out string) []string {
	var names []string
	in := false
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasSuffix(l, "going to be REMOVED:"):
			in = true
		case in && strings.HasPrefix(l, " "):
			names = append(names, strings.Fields(l)...)
		case in:
			return names
		}
	}
	return names
}

func checkNativeRemovable(backend, pkg string) error {
	if !nativeName.MatchString(pkg) {
		return fmt.Errorf("invalid package name %q", pkg)
	}
	if nativeProtected(pkg) {
		return fmt.Errorf("%s is part of the system and is not removed", pkg)
	}
	if _, ok := nativeInfo(backend, []string{pkg})[pkg]; !ok {
		return fmt.Errorf("%s is not installed", pkg)
	}
	removed := nativeSimulate(backend, pkg)
	if len(removed) == 0 && os.Geteuid() != 0 && backend == "zypper" {
		return nil // zypper only simulates as root: the helper runs this same check before removing
	}
	if !slices.Contains(removed, pkg) {
		return fmt.Errorf("the package manager won't remove %s on its own", pkg)
	}
	for _, name := range removed {
		// The user could not be shown what else zypper removes, so anything else is refused.
		if nativeProtected(name) || backend == "zypper" && name != pkg {
			return fmt.Errorf("removing %s would also remove %s", pkg, name)
		}
	}
	return nil
}

func nativeRemove(backend, pkg string) error {
	if err := checkNativeRemovable(backend, pkg); err != nil {
		return err
	}
	switch backend {
	case "dnf":
		return run("dnf", "remove", "-y", pkg)
	case "pacman":
		return run("pacman", "-Rns", "--noconfirm", pkg)
	case "zypper":
		return run("zypper", "-n", "rm", pkg)
	}
	return fmt.Errorf("no supported package manager")
}

// nativeEntries lists packages with their installed size.
func nativeEntries(backend string, pkgs []string) []Entry {
	info := nativeInfo(backend, pkgs)
	es := make([]Entry, 0, len(pkgs))
	for _, p := range pkgs {
		es = append(es, Entry{Path: p, Bytes: info[p].bytes})
	}
	return es
}

// ---- clean items ----

// nativeCacheFiles lists the downloaded package files the backend's own clean command removes.
func nativeCacheFiles(backend string) []string {
	switch backend {
	case "dnf":
		return globs("/var/cache/libdnf5/*/packages/*.rpm", "/var/cache/dnf/*/packages/*.rpm")
	case "zypper":
		var out []string
		filepath.WalkDir("/var/cache/zypp/packages", func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".rpm") {
				out = append(out, p)
			}
			return nil
		})
		return out
	case "pacman":
		// pacman -Sc keeps the file of each installed version and removes the rest.
		keep := map[string]bool{}
		for _, l := range strings.Split(cmdOut("pacman", "-Q"), "\n") {
			if f := strings.Fields(l); len(f) == 2 {
				keep[f[0]+"-"+f[1]] = true
			}
		}
		return pacmanStale(globs("/var/cache/pacman/pkg/*.pkg.tar*"), keep)
	}
	return nil
}

// pacmanStale drops cache files named <name>-<ver>-<rel>-<arch>.pkg.tar.* whose name-ver-rel is installed.
func pacmanStale(files []string, installed map[string]bool) []string {
	var out []string
	for _, p := range files {
		base, _, _ := strings.Cut(filepath.Base(p), ".pkg.tar")
		if i := strings.LastIndex(base, "-"); i < 0 || !installed[base[:i]] {
			out = append(out, p)
		}
	}
	return out
}

func nativeCacheItem() *Item {
	b := pkgBackend()
	es := entries(nativeCacheFiles(b))
	if len(es) == 0 {
		return nil
	}
	it := &Item{ID: "pkg-cache", Group: "System", Label: "Downloaded packages", Risk: "safe", Selected: true, Entries: es, Bytes: sum(es)}
	if b == "pacman" {
		it.Note = "keeps the files of installed versions"
	}
	return it
}

func nativeOrphans(backend string) []string {
	switch backend {
	case "dnf":
		return parseDnfRemoval(cmdOutC("dnf", "--disablerepo=*", "autoremove", "--assumeno"))
	case "pacman":
		return strings.Fields(cmdOut("pacman", "-Qdtq"))
	}
	return nil // shortcut: zypper's unneeded list isn't parsed yet; add it once its table output is captured
}

func nativeOrphansItem() *Item {
	b := pkgBackend()
	es := nativeEntries(b, nativeOrphans(b))
	if len(es) == 0 {
		return nil
	}
	return &Item{ID: "pkg-orphans", Group: "System", Label: "Unused dependency packages", Risk: "review", Entries: es, Bytes: sum(es)}
}

// Helper actions, run as root. Each re-reads the system state itself.
func nativeCleanCache() error {
	switch pkgBackend() {
	case "dnf":
		return run("dnf", "clean", "packages")
	case "pacman":
		return run("pacman", "-Sc", "--noconfirm")
	case "zypper":
		return run("zypper", "-n", "clean")
	}
	return fmt.Errorf("no supported package manager")
}

func nativeRemoveOrphans() error {
	b := pkgBackend()
	pkgs := nativeOrphans(b)
	for _, p := range pkgs {
		if !nativeName.MatchString(p) || nativeProtected(p) {
			return fmt.Errorf("unused-package list includes %s, which Preen doesn't remove", p)
		}
	}
	switch {
	case len(pkgs) == 0:
		return nil
	case b == "dnf":
		return run("dnf", "autoremove", "-y")
	case b == "pacman":
		return run("pacman", append([]string{"-Rns", "--noconfirm"}, pkgs...)...)
	}
	return fmt.Errorf("no supported package manager")
}
