package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSandboxed(t *testing.T) {
	old := sandboxMarker
	defer func() { sandboxMarker = old }()
	sandboxMarker = filepath.Join(t.TempDir(), ".flatpak-info")
	if sandboxed() {
		t.Fatal("sandboxed without the marker file")
	}
	if err := os.WriteFile(sandboxMarker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !sandboxed() {
		t.Fatal("not sandboxed with the marker file")
	}
}

func TestUserFlatpak(t *testing.T) {
	if userFlatpak("/usr/bin/preen") {
		t.Fatal("a normal install is not a per-user Flatpak")
	}
	if os.Geteuid() == 0 {
		t.Skip("files made by the test are root-owned")
	}
	dir := filepath.Join(t.TempDir(), "app/uk.yousufkhan.preen/x86_64")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "preen")
	if err := os.WriteFile(bin, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	if !userFlatpak(bin) {
		t.Fatal("a user-owned Flatpak binary must be refused")
	}
}
