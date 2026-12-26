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
