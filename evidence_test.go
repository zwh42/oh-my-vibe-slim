package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestStampScope(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write(t, "a", "one")
	write(t, "b", "two")
	finger := func(files ...string) string {
		var out bytes.Buffer
		if err := stamp(files, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	before := finger("a", "b")
	if before != finger("./b", "a", "a") {
		t.Fatal("unstable stamp")
	}
	write(t, "b", "edit")
	if before == finger("a", "b") {
		t.Fatal("unstaged change missed")
	}
	for _, files := range [][]string{nil, {"."}, {"../outside"}, {"missing"}, {filepath.Join(dir, "a")}} {
		if stamp(files, io.Discard) == nil {
			t.Error(files)
		}
	}
	t.Chdir(t.TempDir())
	write(t, "a", "one")
	write(t, "b", "two")
	if before == finger("a", "b") {
		t.Fatal("cross-worktree stamp")
	}
}

func TestEvidenceDecisionTable(t *testing.T) {
	good := `"status":"completed","cases":1,"exit":0,"match":true`
	for _, tt := range []struct{ run, verdict, next string }{
		{good, "verified", "retain"},
		{good + `,"truncated":true`, "unverified", "investigate"},
		{`"status":"completed","cases":0,"exit":0,"match":true`, "unverified", "investigate"},
		{`"status":"completed","exit":1,"match":true`, "failed", "investigate"},
		{`"status":"completed","exit":0,"match":false`, "failed", "investigate"},
		{`"status":"completed","cases":1,"exit":0`, "unverified", "investigate"},
		{`"status":"completed","cases":1,"match":true`, "unverified", "investigate"},
		{`"status":"inspected"`, "inspected", "check"},
		{`"status":"denied"`, "unverified", "pause"},
		{`"status":"quota"`, "unverified", "pause"},
		{`"status":"limited"`, "unverified", "reduce_concurrency"},
		{`"status":"unknown"`, "unverified", "confirm_status"},
		{`"status":"timeout"`, "unverified", "confirm_status"},
		{`"status":"interrupted"`, "unverified", "confirm_status"},
	} {
		var out bytes.Buffer
		err := evidence(strings.NewReader(`[{"id":"A1","current":"x","runs":[{"stamp":"x","check":"filter",`+tt.run+`}]}]`), &out)
		var got []assessment
		if err != nil || json.Unmarshal(out.Bytes(), &got) != nil || len(got) != 1 || got[0].Verdict != tt.verdict || got[0].Next != tt.next {
			t.Error(tt, out.String(), err)
		}
	}
}

func TestResumeAndDiagnosticDelta(t *testing.T) {
	zero, one, match := 0, 1, true
	ok := observation{Check: "suite", Stamp: "v2", Status: "completed", Exit: &zero, Cases: 1, Match: &match}
	fail := observation{Check: "suite", Stamp: "v1", Status: "completed", Exit: &one, Cause: "wrong order"}
	fail.Diagnostics = []diagnostic{{"a", "sort", "order", 5}, {"a", "other", "issue", 2}}
	ok.Diagnostics = []diagnostic{{"a", "sort", "order", 30}, {"a", "sort", "different", 5}}
	item := requirement{ID: "A1", Current: "v2", Runs: []observation{fail, ok}}
	got := assess(item)
	if got.Delta == nil || len(got.Delta.Added) != 1 || len(got.Delta.Existing) != 1 || len(got.Delta.Resolved) != 1 || got.Delta.Existing[0].Line != 30 {
		t.Fatal(got)
	}
	item.Pending = true
	if assess(item).Next != "confirm_status" {
		t.Fatal("replayed unknown effects")
	}
	item.Pending = false
	item.Current = "v3"
	if assess(item).Verdict != "stale" {
		t.Fatal("accepted stale evidence")
	}
	item.Current = "v1"
	other := fail
	other.Check = "another"
	item.Runs = []observation{fail, other}
	if got := assess(item); got.Next != "stop_approach" || got.Delta != nil {
		t.Fatal(got)
	}
	other.Stamp = "v2"
	item.Current = "v2"
	item.Runs = []observation{fail, other}
	if assess(item).Next == "stop_approach" {
		t.Fatal("changed inputs blocked")
	}
	item.Runs = []observation{fail, ok, other}
	if assess(item).Next == "stop_approach" {
		t.Fatal("progress ignored")
	}
	item.Runs = []observation{fail, ok}
	item.Runs[0].Truncated = true
	if assess(item).Delta != nil {
		t.Fatal("incomplete baseline")
	}
}

func TestMalformedEvidence(t *testing.T) {
	for _, input := range []string{"", "null", "[]", "[] []", `[{"id":"x"},{"id":"x"}]`, `[{"id":"x","force":true}]`, `[{"id":"x","runs":[{"status":"passed"}]}]`, strings.Repeat(" ", 1<<20+1)} {
		if err := evidence(strings.NewReader(input), io.Discard); err == nil {
			t.Error("accepted invalid evidence")
		}
	}
}

func TestRecoveryDoesNotAuthorizeReplay(t *testing.T) {
	for status, want := range map[string]string{"quota": "pause", "limited": "reduce_concurrency", "denied": "pause", "timeout": "confirm_status", "interrupted": "confirm_status", "running": "confirm_status", "unknown": "confirm_status"} {
		got := assess(requirement{ID: "A1", Current: "new", Runs: []observation{{Status: status, Stamp: "old"}}})
		if got.Next != want || got.Verdict != "unverified" {
			t.Fatal(status, got)
		}
	}
	var out bytes.Buffer
	data := `[{"id":"A1","current":"x","runs":[{"check":"suite","status":"completed","stamp":"x","exit":0,"match":true,"cases":1}]},{"id":"A2","current":"y","runs":[{"check":"lint","status":"completed","stamp":"y","exit":0,"cases":1,"match":true}]},{"id":"A3","pending":true}]`
	if err := evidence(strings.NewReader(data), &out); err != nil || strings.Count(out.String(), `"next":"retain"`) != 2 || !strings.Contains(out.String(), `"next":"confirm_status"`) {
		t.Fatal(out.String(), err)
	}
}

func TestAmbiguousEvidence(t *testing.T) {
	for _, key := range []string{"exit", "EXIT", "Exit", `e\u0078it`} {
		data := `[{"id":"A1","current":"a","runs":[{"check":"unit","status":"completed","stamp":"a","cases":1,"match":true,"exit":1,"` + key + `":0}]}]`
		var out bytes.Buffer
		if err := evidence(strings.NewReader(data), &out); err == nil || out.Len() != 0 {
			t.Fatal(key, out.String())
		}
	}
}
