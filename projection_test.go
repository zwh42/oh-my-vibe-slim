package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPressureAndProjection(t *testing.T) {
	for _, mode := range []string{pluginDelivery, skillOnly} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		execute(t, dir, "install", "--delivery", mode, "--context", "200k", "--context-bytes", "4KiB", "--harness-config", "manual")
		q := contextRequest{Version: 1, Window: 512000, Current: checkpoint{Session: "s", Worktree: "w", Latest: "review only"}}
		for _, tc := range []struct {
			used  int
			phase string
			brief int
		}{
			{-1, "unknown", 1024}, {79999, "normal", 1024}, {80000, "narrow", 1024}, {100000, "handoff", 512}, {150000, "critical", 512}, {0, "normal", 1024},
		} {
			if tc.used >= 0 {
				q.Used = &tc.used
			}
			raw, _ := json.Marshal(q)
			var buf bytes.Buffer
			if err := contextCommand(base, false, bytes.NewReader(raw), &buf); err != nil {
				t.Fatal(err)
			}
			var p projection
			if json.Unmarshal(buf.Bytes(), &p) != nil || p.Window != 200000 || p.TextBytes != 4096 || p.Phase != tc.phase || p.Brief != tc.brief || (p.Used == nil) != (tc.used < 0) {
				t.Fatal(tc, buf.String())
			}
		}
		execute(t, dir, "disable")
		if contextCommand(base, false, strings.NewReader("{}"), &bytes.Buffer{}) == nil {
			t.Fatal("disabled context")
		}
	}
}

func TestCheckpointProjection(t *testing.T) {
	state := &installation{Mode: "auto", Contexts: windows{"omv": 200000}}
	q := contextRequest{Version: 1, Window: 64000, Reserved: 48000,
		Previous: &checkpoint{Session: "s", Worktree: "w", Latest: "edit", Constraints: "private", Cancelled: []string{"x"}, Evidence: map[string]string{"x": "old", "B": "unchanged", "C": "old"}, Next: "deploy", Pending: "writer status"},
		Current:  checkpoint{Session: "s", Worktree: "w", Latest: "review", Cancelled: []string{"x", "C"}, Evidence: map[string]string{"D": "failed"}},
		Groups: []historyGroup{
			{ID: "r1", ReadKey: "a:1", Tokens: 6000},
			{ID: "old", Covered: true, Tokens: 8000},
			{ID: "protected", Covered: true, Protected: true, Tokens: 2000},
			{ID: "recent", Covered: true, Tokens: 7000},
			{ID: "r2", ReadKey: "a:1", Tokens: 5000},
			{ID: "tail", Covered: true, Tokens: 2000},
		}}
	p, err := projectContext(q, state, vibeSettings{})
	if err != nil || p.Window != 64000 || p.Remaining != 0 || !slices.Equal(p.Keep, []string{"protected", "recent", "r2", "tail"}) || !slices.Equal(p.Omit, []string{"r1", "old"}) {
		t.Fatal(p, err)
	}
	cp := p.Checkpoint
	if cp.Next != "" || cp.Latest != "review" || cp.Pending != "writer status" || cp.Constraints != "private" || len(cp.Cancelled) != 2 || len(cp.Evidence) != 2 || cp.Evidence["D"] != "failed" || cp.Evidence["B"] != "unchanged" {
		t.Fatal(cp)
	}
	q.Current.Worktree = "b"
	if _, err := projectContext(q, state, vibeSettings{}); err == nil {
		t.Fatal("cross worktree")
	}
	q.Current.Worktree = "w"
	q.Current.Session = "b"
	if _, err := projectContext(q, state, vibeSettings{}); err == nil {
		t.Fatal("cross session")
	}
	q.Current.Session = "s"
	q.Reserved = 63999
	if _, err := projectContext(q, state, vibeSettings{}); err == nil {
		t.Fatal("protected overflow")
	}
	q.Reserved = 1000
	state.Mode = "static"
	if p, err := projectContext(q, state, vibeSettings{}); err != nil || len(p.Omit) != 0 {
		t.Fatal(p, err)
	}
	state.TextBytes = 8
	if _, err := projectContext(q, state, vibeSettings{}); err == nil {
		t.Fatal("oversized")
	}
}

func TestHighInputNotice(t *testing.T) {
	dir := t.TempDir()
	p := policy{HarnessConfig: "manual", Contexts: windows{"omv": 200000}}
	event := turn{Agent: "omv", CWD: dir, Event: "post_llm", Session: "session", Dir: filepath.Join(dir, "session")}
	if usageNotice(event, p, 0) != "" || usageNotice(event, p, 99999) != "" || !strings.Contains(usageNotice(event, p, 110000), "Checkpoint") {
		t.Fatal("threshold")
	}
	fakeSummary(t, event.Dir, "wide", 200000, 120000)
	if usageNotice(event, p, 123000) != "" || !strings.Contains(usageNotice(event, p, 151000), "optional") {
		t.Fatal("repeated notice")
	}
	event.Agent = "default"
	if usageNotice(event, p, 160000) != "" {
		t.Fatal("unrelated agent")
	}
}

func TestFirstSnapshotDoesNotMutateInput(t *testing.T) {
	current := checkpoint{Session: "s", Worktree: "w", Latest: "plan", Facts: map[string]string{"old": "x", "unset": "", "valid": "yes"}, Cancelled: []string{"old"}}
	p, err := mergeCheckpoint(nil, current)
	if err != nil || len(p.Facts) != 1 || p.Facts["valid"] != "yes" || len(current.Facts) != 3 {
		t.Fatal(p, err)
	}
	current.Cancelled = []string{" "}
	if _, err = mergeCheckpoint(nil, current); err == nil {
		t.Fatal("blank cancellation accepted")
	}
}

func TestCompactHistoryCap(t *testing.T) {
	st := &installation{Mode: "auto", Delivery: skillOnly}
	q := contextRequest{Version: 1, Current: checkpoint{Session: "s", Worktree: "w", Latest: "请修复计费逻辑"}, Window: 32000, Reserved: 5000, Inline: true, HistoryBudget: 90, Groups: []historyGroup{{ID: "req+reply", Tokens: 100, Protected: true}}}
	if _, err := projectContext(q, st, vibeSettings{}); err == nil {
		t.Fatal("protected history squeezed out")
	}
	q.HistoryBudget = 100
	p, err := projectContext(q, st, vibeSettings{})
	if err != nil || p.Remaining != 0 || p.Route.ReadOnly || !strings.Contains(p.Guidance, "one writer") || p.Phase != "unknown" {
		t.Fatal(p, err)
	}
}
