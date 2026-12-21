package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestAdaptiveInstall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo's project")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, ".vibe")
	refuse(t, dir, "install", "--mode", "bad")
	execute(t, dir, "install", "--model", "oracle=review")
	h := read(t, filepath.Join(base, hookPath))
	var manifest struct {
		Hooks []struct {
			Type    string
			Command string
			Timeout int
			Strict  bool
		} `toml:"hooks"`
	}
	if _, err := toml.Decode(h, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Hooks) != 1 {
		t.Fatalf("expected one context hook, got %s", h)
	}
	hook := manifest.Hooks[0]
	if hook.Type != "pre_agent" || !strings.Contains(hook.Command, "context-hook") ||
		hook.Timeout != 10 || hook.Strict {
		t.Fatalf("expected a non-strict context hook with a 10s deadline, got %s", h)
	}
	agent := filepath.Join(base, primary)
	if strings.Contains(read(t, agent), "auto_compact_threshold") {
		t.Fatal("unexpected frozen threshold")
	}
	write(t, filepath.Join(base, "config.toml"), `active_model="wide"
[models.wide]
name="wide"
provider="custom"
max_context_length=1048576
`)
	if out := execute(t, dir, "doctor"); !strings.Contains(out, "tier 1M+") {
		t.Fatal(out)
	}
	if out := execute(t, dir, "install"); !strings.Contains(out, "Already installed") {
		t.Fatal(out)
	}
	execute(t, dir, "install", "--mode", "static")
	missing(t, filepath.Join(base, hookPath))
	missing(t, filepath.Join(base, runtimePath()))
	if !strings.Contains(read(t, agent), "threshold = 400000") {
		t.Fatal("missing static threshold")
	}
	execute(t, dir, "install", "--mode", "auto", "--context", "256k")
	if out := execute(t, dir, "doctor"); !strings.Contains(out, "Mode auto") || !strings.Contains(out, "Core skills only.") {
		t.Fatal(out)
	}
	write(t, filepath.Join(base, runtimePath()), "modified")
	refuse(t, dir, "doctor")
	refuse(t, dir, "install")
}

func fakeSummary(t *testing.T, dir, alias string, window, used int) {
	t.Helper()
	card, _ := json.Marshal(map[string]any{"model": alias, "context_window": window})
	data, _ := json.Marshal(map[string]any{"summary_version": 1, "entry": map[string]any{
		"session_id": filepath.Base(dir),
		"metadata":   map[string]any{"active_model": alias, "completion_catalogue": string(card)},
		"session":    map[string]any{"preview": "private", "contextUsage": map[string]int{"totalTokens": used}},
	}})
	write(t, filepath.Join(dir, "listing-summary.json"), string(data))
}

func TestSingleModelTurnBudgets(t *testing.T) {
	project := t.TempDir()
	const config = `active_model="local"
[models.local]
provider="custom"
max_context_length=`
	path := filepath.Join(project, ".vibe/config.toml")
	write(t, path, config+"64000\n")
	for agent, want := range map[string]string{
		"omv":        "Concurrent readers at most 1.",
		"omv:fixer":  "within 320 tokens",
		"omv:oracle": "within 320 tokens",
	} {
		got := turnBudget(turn{Event: "pre_agent", CWD: project, Agent: agent}, policy{Project: filepath.Join(project, ".vibe")})
		if !strings.Contains(got, "(<128K tier)") || !strings.Contains(got, want) {
			t.Errorf("%s: %s", agent, got)
		}
	}
	// A wide window permits extra readers but should not prompt a fan-out.
	write(t, path, config+"1000000\n")
	got := turnBudget(turn{Event: "pre_agent", CWD: project, Agent: "omv"}, policy{Project: filepath.Join(project, ".vibe")})
	if !strings.Contains(got, "at most 4.") || !strings.Contains(got, "Work sequentially by default.") {
		t.Fatal(got)
	}
}

func TestSessionBudgets(t *testing.T) {
	project := t.TempDir()
	dir := filepath.Join(t.TempDir(), "session")
	event := turn{Event: "pre_agent", Session: "session", Dir: dir, CWD: project, Agent: "omv"}
	p := policy{Project: filepath.Join(project, ".vibe"), Models: aliases{"omv": "old", "oracle": "small"}}
	write(t, filepath.Join(project, ".vibe/config.toml"), `[models.old]
max_context_length=64000
[models.small]
max_context_length=128000
`)
	for _, tc := range []struct {
		model   string
		n, used int
		want    string
	}{
		{"wide", 1048576, 0, "1M+"},
		{"mid", 256000, 127999, "256K"},
		{"mid", 256000, 128000, "128K"},
		{"mid", 256000, 192000, "<128K"},
		{"mid", 256000, 1, "256K"},
		{"small", 1048576, 0, "128K"},
		{"unknown", 0, 0, "128K"},
	} {
		fakeSummary(t, dir, tc.model, tc.n, tc.used)
		got := turnBudget(event, p)
		if !strings.Contains(got, "("+tc.want+" tier)") || strings.Contains(got, "private") ||
			strings.Contains(got, "handoff in chat") != (tc.used >= 128000) {
			t.Error(tc, got)
		}
	}
	fakeSummary(t, dir, "wide", 1048576, 0)
	p.Contexts = windows{"omv": 256000}
	if got := turnBudget(event, p); !strings.Contains(got, "256K tier") || !strings.Contains(got, "omv:oracle use 1024/512") {
		t.Fatal(got)
	}
	child := turn{Event: "pre_agent", Session: "child", Parent: "session", Dir: filepath.Join(filepath.Dir(dir), "child"), CWD: project, Agent: "omv:fixer"}
	if got := turnBudget(child, p); !strings.Contains(got, "within 1024") {
		t.Fatal(got)
	}
	fakeSummary(t, dir, "wide", 1048576, 200000)
	if got := turnBudget(child, p); !strings.Contains(got, "within 320") || strings.Contains(got, "handoff in chat") {
		t.Fatal(got)
	}
	event.Session = "another"
	if got := turnBudget(event, p); !strings.Contains(got, "<128K tier") {
		t.Fatal(got)
	}
}

func TestHookScope(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write(t, policyName, "{}")
	for _, tc := range []struct {
		agent, prompt string
		active        bool
	}{
		{"omv", "private", true}, {"omv:oracle", "private", true}, {"other", "private", false},
		{"main", "/omv:plan private", true}, {"main", `<skill_content name="omv:review">`, true},
		{"main", "/omv:auto private", true}, {"main", `<skill_content name="omv:auto">`, true},
		{"main", "/omv:swarm audit", true}, {"main", `<skill_content name="omv:swarm">`, false},
		{"main", "omv:swarm", false}, {"main", "/omv:swarms audit", false},
		{"main", "explain `/omv:swarm`", false}, {"main", "/omv:automate private", false}, {"main", "/auto private", false},
		{"main", "/omv:planet private", false}, {"main", "/omv:optional private", false}, {"explore", "private", false},
	} {
		event := turn{Event: "pre_agent", InputKind: "user", CWD: dir, Agent: tc.agent, Prompt: tc.prompt}
		data, _ := json.Marshal(event)
		var output bytes.Buffer
		hook(bytes.NewReader(data), &output)
		got := output.String()
		if strings.Contains(got, "additional_context") != tc.active || strings.Contains(got, "private") ||
			strings.Contains(got, `"decision"`) || strings.Contains(got, `"prompt"`) {
			t.Fatal(tc, got)
		}
	}
	var out bytes.Buffer
	hook(strings.NewReader("malformed"), &out)
	if strings.TrimSpace(out.String()) != "{}" {
		t.Fatal(out.String())
	}
}

func TestHookIgnoresUnrelatedProject(t *testing.T) {
	home := t.TempDir()
	t.Setenv("VIBE_HOME", home)
	t.Setenv("VIBE_ACTIVE_MODEL", "local")
	dir := t.TempDir()
	write(t, filepath.Join(home, "config.toml"), "[models.local]\nmax_context_length=64000")
	write(t, filepath.Join(dir, ".vibe/config.toml"), "[models.local]\nmax_context_length=1000000")
	for _, project := range []string{"", t.TempDir()} {
		got := turnBudget(turn{Event: "pre_agent", CWD: dir, Agent: "omv"}, policy{Project: project})
		if !strings.Contains(got, "(<128K tier)") {
			t.Fatal(got)
		}
	}
}

func TestExplicitSwarm(t *testing.T) {
	project := t.TempDir()
	for _, tc := range []struct {
		prompt, parent, kind string
		want                 bool
	}{
		{"/omv:swarm inspect", "", "user", true},
		{"  /omv:swarm\n审查", "", "user", true},
		{"/omv:swarmish", "", "user", false},
		{"omv:swarm", "", "user", false},
		{"explain /omv:swarm", "", "user", false},
		{"/omv:auto /omv:swarm", "", "user", false},
		{"/omv:swarm inspect", "parent", "user", false},
		{"/omv:swarm inspect", "", "context", false},
		{"/omv:swarm inspect", "", "", false},
		{"continue", "", "user", false},
	} {
		for _, agent := range []string{"omv", "default"} {
			event := turn{Agent: agent, Event: "pre_agent", CWD: project, InputKind: tc.kind, Prompt: tc.prompt, Parent: tc.parent}
			if got := strings.Contains(turnBudget(event, policy{}), "OMV verified the leading /omv:swarm"); got != tc.want {
				t.Errorf("%s: confirmation for %+v = %v", agent, tc, got)
			}
		}
	}
}
