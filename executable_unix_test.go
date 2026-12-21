//go:build linux || darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepairContextHelperPermission(t *testing.T) {
	dir := t.TempDir()
	execute(t, dir, "install", "--context", "256k")
	path := filepath.Join(dir, ".vibe", runtimePath())
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	refuse(t, dir, "doctor")
	execute(t, dir, "install", "--dry-run")
	if checkExecutable(path) == nil {
		t.Fatal("dry run changed permissions")
	}
	execute(t, dir, "install")
	if out := execute(t, dir, "doctor"); !strings.Contains(out, "256000 (manual)") {
		t.Fatal(out)
	}
	if err := checkExecutable(path); err != nil {
		t.Fatal(err)
	}
}
