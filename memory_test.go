package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPrivateCheckpoint(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	t.Setenv("OMV_MEMORY_DIR", "")
	cp := checkpoint{Session: "a", Worktree: "w", Latest: "plan", Facts: map[string]string{"id": "J", "target": "north"}, Evidence: map[string]string{"b": "52"}, Constraints: "local only", Pending: "writer unknown"}
	rev := int64(0)
	q := memoryRequest{Version: 1, Action: "save", Revision: &rev, Current: cp}
	reject := func(q memoryRequest, limit int) {
		t.Helper()
		if _, err := updateMemory(base, q, limit); err == nil {
			t.Fatal("accepted invalid update")
		}
	}
	reject(q, 0)
	t.Setenv("OMV_MEMORY_DIR", dir)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		reject(q, 0)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	r, err := updateMemory(base, q, 0)
	if err != nil || r.Revision != 1 {
		t.Fatal(r, err)
	}
	reject(q, 0)
	rev = 1
	q.Current = checkpoint{Session: "a", Worktree: "w", Latest: "review", Cancelled: []string{"b", "b"}, Facts: map[string]string{"target": "south"}}
	q.Note = "bad\nline"
	reject(q, 0)
	q.Note = strings.Repeat("南", 257)
	reject(q, 0)
	q.Note = "advisory"
	reject(q, 50)
	r, err = updateMemory(base, q, 0)
	if err != nil || r.Revision != 2 || len(r.Checkpoint.Cancelled) != 1 || r.Checkpoint.Facts["id"] != "J" || r.Checkpoint.Facts["target"] != "south" || len(r.Checkpoint.Evidence) > 0 || r.Checkpoint.Constraints != "local only" || r.Checkpoint.Pending != "writer unknown" {
		t.Fatal(r, err)
	}
	rev = 2
	q.Current.Evidence = cp.Evidence
	r, err = updateMemory(base, q, 0)
	if err != nil || len(r.Checkpoint.Evidence) > 0 {
		t.Fatal("cancelled evidence returned", err)
	}
	for _, scope := range []checkpoint{{Session: "b", Worktree: "w"}, {Session: "a", Worktree: "x"}} {
		result, err := updateMemory(base, memoryRequest{Version: 1, Action: "load", Current: scope}, 0)
		if err != nil || result.Revision != 0 {
			t.Fatal(result, err)
		}
	}
	path, _ := memoryPath(base, cp)
	q.Action = "forget"
	reject(q, 0)
	rev = 3
	if _, err := updateMemory(base, q, 5); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	data, _ := json.Marshal(r)
	if err := os.WriteFile(path, append(data, '{'), 0600); err != nil {
		t.Fatal(err)
	}
	q.Action = "load"
	reject(q, 0)
	if runtime.GOOS != "windows" {
		if err := os.Rename(path, path+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path+".old", path); err != nil {
			t.Fatal(err)
		}
		reject(q, 0)
	}
}

func TestPostAgentRecall(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	p := policy{Project: dir}
	raw, _ := json.Marshal(p)
	if err := os.WriteFile(policyName, raw, 0600); err != nil {
		t.Fatal(err)
	}
	e := turn{Event: "post_agent", InputKind: "user", CWD: dir, Session: "session", Agent: "omv", Prompt: "never persist"}
	send := func(response string) {
		data, _ := json.Marshal(struct {
			turn
			Response string `json:"response_text"`
		}{e, response})
		var out bytes.Buffer
		checkpointHook(bytes.NewReader(data), &out)
		if strings.TrimSpace(out.String()) != "{}" {
			t.Fatal(out.String())
		}
	}
	t.Setenv("OMV_MEMORY_DIR", "")
	send("OMV_NOTE: disabled")
	if e.restoreHint(p) != "" {
		t.Fatal("not opted in")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMV_MEMORY_DIR", dir)
	e.Parent = "parent"
	send("OMV_NOTE: worker")
	e.Parent = ""
	send("OMV_NOTE: middle\nend")
	if strings.Contains(e.restoreHint(p), "unverified_note") {
		t.Fatal("unexpected note")
	}
	send("answer\nOMV_NOTE：JUTE-471")
	e.Event = "pre_agent"
	got := e.restoreHint(p)
	if !strings.Contains(got, `"unverified_note":"JUTE-471"`) || strings.Contains(got, "never persist") {
		t.Fatal(got)
	}
	e.CWD = filepath.Join(dir, "other")
	if strings.Contains(e.restoreHint(p), "JUTE") {
		t.Fatal("scope leak")
	}
}
