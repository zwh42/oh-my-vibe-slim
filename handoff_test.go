package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandoffCommand(t *testing.T) {
	project := t.TempDir()
	memDir := t.TempDir()
	if err := os.Chmod(memDir, 0700); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(project, ".vibe")
	if err := os.MkdirAll(base, 0700); err != nil {
		t.Fatal(err)
	}

	// Disabled memory + non-git directory degrades cleanly without writing files.
	t.Setenv("OMV_MEMORY_DIR", "")
	var out bytes.Buffer
	if err := handoffCommand([]string{"--project", project, "--session", "s1"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"# OMV Deterministic Handoff", "Worktree:", "Session: s1", "disabled", "Resume Check"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}

	// Initialize git repo, add dirty file, checkpoint, evidence file and spill entry.
	if git, err := exec.LookPath("git"); err == nil {
		for _, args := range [][]string{
			{"init"},
			{"config", "user.email", "test@example.com"},
			{"config", "user.name", "Test"},
		} {
			cmd := exec.Command(git, args...)
			cmd.Dir = project
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}
		}
		write(t, filepath.Join(project, "app.go"), "package app\n")
		cmd := exec.Command(git, "add", "app.go")
		cmd.Dir = project
		_ = cmd.Run()
		cmd = exec.Command(git, "commit", "-m", "init")
		cmd.Dir = project
		_ = cmd.Run()
		write(t, filepath.Join(project, "app.go"), "package app\n// edited\n")
		write(t, filepath.Join(project, "untracked.txt"), "new\n")
	}

	t.Setenv("OMV_MEMORY_DIR", memDir)
	rev := int64(0)
	if _, err := updateMemory(base, memoryRequest{
		Version: 1, Action: "save", Revision: &rev, Note: "check fee boundary",
		Current: checkpoint{
			Session: "s1", Worktree: filepath.Clean(project), Latest: "Fix fee",
			Constraints: "no deploy", Cancelled: []string{"old-step"},
			Facts: map[string]string{"target": "south"}, Pending: "writer stopped", Next: "rerun tests",
		},
	}, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := saveSpill(base, "s1", filepath.Clean(project), "s1", "", "omv", "file_system.bash", "sample output\n"); err != nil {
		t.Fatal(err)
	}
	evPath := filepath.Join(t.TempDir(), "checks.json")
	zero := 0
	okTrue := true
	evData, _ := json.Marshal([]requirement{
		{ID: "A1", Current: "s1", Runs: []observation{{Check: "go test", Stamp: "s1", Status: "completed", Exit: &zero, Cases: 2, Match: &okTrue}}},
		{ID: "A2", Current: "s2", Runs: []observation{{Check: "go test", Stamp: "s1", Status: "completed", Exit: &zero, Cases: 1, Match: &okTrue}}},
	})
	write(t, evPath, string(evData))

	out.Reset()
	if err := handoffCommand([]string{"--project", project, "--session", "s1", "--evidence", evPath}, &out); err != nil {
		t.Fatal(err)
	}
	got = out.String()
	for _, want := range []string{"Fix fee", "no deploy", "old-step", "south", "check fee boundary", "Verified: 1 | Open/non-verified: 1", "A2: stale", "s1 (file_system.bash"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}

	// Byte limit clips cleanly and reports nonzero truncation error.
	out.Reset()
	if err := handoffCommand([]string{"--project", project, "--session", "s1", "--evidence", evPath, "--bytes", "160"}, &out); err == nil {
		t.Fatal("expected truncation error")
	}
	if out.Len() > 160 {
		t.Fatalf("exceeded byte cap: %d", out.Len())
	}
}

func TestDoctorWarnsLargeAgentsMd(t *testing.T) {
	dir := t.TempDir()
	execute(t, dir, "install")
	write(t, filepath.Join(dir, "AGENTS.md"), strings.Repeat("x", 9000))
	out := execute(t, dir, "doctor")
	if !strings.Contains(out, "AGENTS.md") || !strings.Contains(out, "subagents") {
		t.Fatalf("expected AGENTS.md size tip, got:\n%s", out)
	}
}
