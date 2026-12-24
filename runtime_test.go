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
	if len(manifest.Hooks) != 5 || manifest.Hooks[4].Type != "post_agent" || manifest.Hooks[4].Strict || manifest.Hooks[3].Type != "post_llm" || manifest.Hooks[3].Strict {
		t.Fatalf("expected context, spawn-guard, tool-guard, usage and checkpoint hooks, got %s", h)
	}
	hook := manifest.Hooks[0]
	if hook.Type != "pre_agent" || !strings.Contains(hook.Command, "context-hook") ||
		hook.Timeout != 10 || hook.Strict {
		t.Fatalf("expected a non-strict context hook with a 10s deadline, got %s", h)
	}
	spawn := manifest.Hooks[1]
	if spawn.Type != "pre_tool" || !strings.Contains(spawn.Command, "spawn-hook") ||
		spawn.Timeout != 5 || spawn.Strict {
		t.Fatalf("expected a non-strict spawn-guard hook with a 5s deadline, got %s", h)
	}
	guard := manifest.Hooks[2]
	if guard.Type != "post_tool" || !strings.Contains(guard.Command, "tool-hook") ||
		guard.Timeout != 5 || guard.Strict {
		t.Fatalf("expected a non-strict tool-guard hook with a 5s deadline, got %s", h)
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

func TestLocalSmallModelBudgets(t *testing.T) {
	project := t.TempDir()
	dir := filepath.Join(t.TempDir(), "sess-200k")
	p := policy{Project: filepath.Join(project, ".vibe"), Contexts: windows{"omv": 200000}}
	write(t, filepath.Join(p.Project, "config.toml"), `active_model = "qwen27b"
[models.qwen27b]
name = "qwen4-27b"
provider = "local"
max_context_length = 200000
`)
	ev := turn{Event: "pre_agent", InputKind: "user", Agent: "omv", Session: "sess-200k", Dir: dir, CWD: project, Prompt: "fix bug"}

	// 40% usage triggers early narrow-output nudge, explicit usage display, and single-model guidance.
	fakeSummary(t, dir, "qwen27b", 200000, 80000)
	got := turnBudget(ev, p)
	for _, want := range []string{"(200K tier)", "Context 80k/200k (40%).", "Single-model: edit/verify locally", "Keep tool outputs narrow"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}

	// Host enable_subagents = false switches to explicit local-only note.
	write(t, filepath.Join(p.Project, "config.toml"), `enable_subagents = false
active_model = "qwen27b"
[models.qwen27b]
name = "qwen4-27b"
provider = "local"
max_context_length = 200000
`)
	got = turnBudget(ev, p)
	if !strings.Contains(got, "Subagents disabled: work locally.") || strings.Contains(got, "Single-model:") {
		t.Fatalf("unexpected subagents-off budget: %s", got)
	}

	// Local server omits token usage (totalTokens == 0) while session files grow >= 256KiB.
	fakeSummary(t, dir, "qwen27b", 200000, 0)
	write(t, filepath.Join(dir, "journal.jsonl"), strings.Repeat("a", largeSessionFallbackBytes))
	got = turnBudget(ev, p)
	for _, want := range []string{"(<128K tier)", "Context usage n/a", "handoff in chat"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing fallback %q in %s", want, got)
		}
	}

	// Subdirectory of the installed project still extracts max_context_length from project config.
	sub := filepath.Join(project, "pkg", "sub")
	write(t, filepath.Join(sub, "keep"), "")
	subEv := turn{Event: "pre_agent", InputKind: "user", Agent: "omv", CWD: sub, Prompt: "check"}
	got = turnBudget(subEv, policy{Project: filepath.Join(project, ".vibe")})
	if !strings.Contains(got, "(200K tier)") || strings.Contains(got, "Ask the user once") {
		t.Fatalf("expected 200K from project config in subdir, got: %s", got)
	}

	// Missing context window in Vibe config asks the user once on a fresh turn.
	write(t, filepath.Join(p.Project, "config.toml"), `active_model = "mystery"
[models.mystery]
name = "mystery-27b"
provider = "local"
`)
	askEv := turn{Event: "pre_agent", InputKind: "user", Agent: "omv", CWD: project, Prompt: "hello"}
	got = turnBudget(askEv, policy{Project: filepath.Join(project, ".vibe")})
	if !strings.Contains(got, "(128K tier)") || !strings.Contains(got, "Ask the user once") {
		t.Fatalf("expected missing-window user question prompt, got: %s", got)
	}
	// Once conversation usage is nonzero, do not keep asking on every subsequent turn.
	fakeSummary(t, dir, "mystery", 0, 5000)
	askEv.Session, askEv.Dir = "sess-200k", dir
	got = turnBudget(askEv, policy{Project: filepath.Join(project, ".vibe")})
	if strings.Contains(got, "Ask the user once") {
		t.Fatalf("should not nag after turn 1, got: %s", got)
	}
}

func TestToolGuardHook(t *testing.T) {
	runHook := func(payload string) string {
		var out bytes.Buffer
		toolHook(strings.NewReader(payload), &out)
		return strings.TrimSpace(out.String())
	}
	// Normal successes and grep exit 1 (no matches) stay silent.
	for _, quiet := range []string{
		`{"hook_event_name":"post_tool","tool_name":"file_system.bash","tool_status":"success","tool_output":{"returncode":0,"stdout":"secret"}}`,
		`{"hook_event_name":"post_tool","tool_name":"grep","tool_status":"success","tool_output":{"returncode":1}}`,
		`{"hook_event_name":"pre_agent","tool_name":"bash","tool_status":"error"}`,
		`malformed-json`,
	} {
		if got := runHook(quiet); got != "{}" {
			t.Errorf("expected silent {}, got %s for %s", got, quiet)
		}
	}
	for _, tc := range []struct {
		payload string
		want    string
	}{
		{`{"hook_event_name":"post_tool","tool_name":"file_system.bash","tool_status":"success","tool_output":{"returncode":1,"stdout":"PASS secret-token"}}`, "Command exited 1"},
		{`{"hook_event_name":"post_tool","tool_name":"bash","tool_status":"success","tool_output":{"exit_code":2,"was_truncated":true}}`, "Output was truncated"},
		{`{"hook_event_name":"post_tool","tool_name":"bash","tool_status":"success","tool_output":{"timed_out":true}}`, "Tool timed out"},
		{`{"hook_event_name":"post_tool","tool_name":"read_file","tool_status":"success","tool_output":{"was_truncated":true}}`, "omv clip --head-tail"},
		{`{"hook_event_name":"post_tool","tool_name":"write_file","tool_status":"denied"}`, "Tool call denied"},
		{`{"hook_event_name":"post_tool","tool_name":"edit","tool_status":"error"}`, "Re-read the target lines"},
		{`{"hook_event_name":"post_tool","tool_name":"mcp_tool","tool_status":"failed"}`, "Tool failed"},
	} {
		got := runHook(tc.payload)
		if !strings.Contains(got, tc.want) || strings.Contains(got, "secret-token") {
			t.Errorf("for %s: got %s, want %q", tc.payload, got, tc.want)
		}
	}
}

func TestSpawnGuardHook(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	p := policy{Project: filepath.Join(project, ".vibe"), TextBytes: 8000, Contexts: windows{"omv": 256000, "oracle": 128000}}
	raw, _ := json.Marshal(p)
	write(t, policyName, string(raw))

	run := func(ev preToolEvent) string {
		data, _ := json.Marshal(ev)
		var out bytes.Buffer
		spawnHook(bytes.NewReader(data), &out)
		return strings.TrimSpace(out.String())
	}

	// Normal spawn without "context" field must NOT inject "context" (Vibe 3.2.7 rejects it).
	got := run(preToolEvent{
		Event: "pre_tool", Session: "s1", CWD: project, Tool: "agents.spawn",
		Input: map[string]any{"name": "o1", "config_name": "omv:oracle", "message": "Check risk"},
	})
	var resp struct {
		Notice string `json:"system_message"`
		Out    struct {
			Input map[string]any `json:"tool_input"`
		} `json:"hook_specific_output"`
	}
	if err := json.Unmarshal([]byte(got), &resp); err != nil {
		t.Fatal(err, got)
	}
	if _, hasCtx := resp.Out.Input["context"]; hasCtx {
		t.Fatalf("must not add context field when absent: %s", got)
	}
	msg, _ := resp.Out.Input["message"].(string)
	if !strings.Contains(msg, spawnContractTag) || !strings.Contains(msg, "<=512 tokens") || !strings.Contains(msg, "<=8000 UTF-8 bytes") {
		t.Fatalf("unexpected rewritten message: %s", msg)
	}

	// Idempotent when tag already present.
	if again := run(preToolEvent{
		Event: "pre_tool", Session: "s1", CWD: project, Tool: "agents.spawn",
		Input: map[string]any{"name": "o1", "config_name": "omv:oracle", "message": msg},
	}); again != "{}" {
		t.Fatalf("expected idempotent {}, got %s", again)
	}

	// Explicit forked context is downgraded to fresh unless [allow-fork] is present.
	gotFork := run(preToolEvent{
		Event: "pre_tool", Session: "s1", CWD: project, Tool: "agents.spawn",
		Input: map[string]any{"name": "e1", "config_name": "explore", "message": "Find files", "context": map[string]any{"mode": "forked", "turns": "all"}},
	})
	if !strings.Contains(gotFork, `"context":"fresh"`) || !strings.Contains(gotFork, "downgraded") {
		t.Fatalf("expected forked downgrade, got %s", gotFork)
	}
	gotAllow := run(preToolEvent{
		Event: "pre_tool", Session: "s1", CWD: project, Tool: "agents.spawn",
		Input: map[string]any{"name": "e1", "config_name": "explore", "message": "[allow-fork] Keep history", "context": map[string]any{"mode": "forked", "turns": "all"}},
	})
	if strings.Contains(gotAllow, `"context":"fresh"`) || !strings.Contains(gotAllow, spawnContractTag) {
		t.Fatalf("expected allow-fork preservation + contract, got %s", gotAllow)
	}

	// Non-spawn or missing message fails open.
	if got := run(preToolEvent{Event: "pre_tool", Tool: "file_system.bash", Input: map[string]any{"message": "x"}}); got != "{}" {
		t.Fatalf("unexpected rewrite on non-spawn: %s", got)
	}
	if got := run(preToolEvent{Event: "pre_tool", Tool: "agents.spawn", Input: map[string]any{"name": "x"}}); got != "{}" {
		t.Fatalf("unexpected rewrite without message: %s", got)
	}
}

func TestToolHookOptInSpill(t *testing.T) {
	project := t.TempDir()
	memDir := t.TempDir()
	if err := os.Chmod(memDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)
	p := policy{Project: filepath.Join(project, ".vibe")}
	raw, _ := json.Marshal(p)
	write(t, policyName, string(raw))

	big := "HEAD_MARKER\n" + strings.Repeat("ordinary log line\n", 800) + "sk-1234567890abcdefghijklmnop\nTAIL_MARKER\n"
	ev := toolEvent{
		Event: "post_tool", Session: "child-1", Parent: "root-1", CWD: project,
		Tool: "file_system.bash", Status: "success", Output: map[string]any{"returncode": 0}, Text: big,
	}
	runTool := func(e toolEvent) string {
		data, _ := json.Marshal(e)
		var out bytes.Buffer
		toolHook(bytes.NewReader(data), &out)
		return strings.TrimSpace(out.String())
	}

	// Without OMV_SPILL=1, stays completely silent.
	t.Setenv("OMV_MEMORY_DIR", memDir)
	t.Setenv("OMV_SPILL", "")
	if got := runTool(ev); got != "{}" {
		t.Fatalf("must not spill when OMV_SPILL unset, got %s", got)
	}

	// Enable OMV_SPILL=1 and record child agent role via pre_agent.
	t.Setenv("OMV_SPILL", "1")
	preEv, _ := json.Marshal(turn{Event: "pre_agent", Session: "child-1", Parent: "root-1", CWD: project, Agent: "explore"})
	var preOut bytes.Buffer
	hook(bytes.NewReader(preEv), &preOut)

	got := runTool(ev)
	if !strings.Contains(got, `"decision":"deny"`) || !strings.Contains(got, "agent: explore") || !strings.Contains(got, "redacted: true") || strings.Contains(got, "sk-1234567890abcdefghijklmnop") {
		t.Fatalf("unexpected spill response: %s", got)
	}

	// Non-whitelist tools and failing shell commands must NEVER be replaced/spilled.
	for _, skip := range []toolEvent{
		{Event: "post_tool", Session: "child-1", Parent: "root-1", CWD: project, Tool: "file_system.read_file", Status: "success", Text: big},
		{Event: "post_tool", Session: "child-1", Parent: "root-1", CWD: project, Tool: "agents.list_configs", Status: "success", Text: big},
		{Event: "post_tool", Session: "child-1", Parent: "root-1", CWD: project, Tool: "run_typescript", Status: "success", Text: big},
		{Event: "post_tool", Session: "child-1", Parent: "root-1", CWD: project, Tool: "file_system.bash", Status: "success", Output: map[string]any{"returncode": 1}, Text: big},
	} {
		out := runTool(skip)
		if strings.Contains(out, `"decision":"deny"`) {
			t.Fatalf("must not spill %s: %s", skip.Tool, out)
		}
	}
}

func TestVibeConfigDrivenBudgetsAndSpillThreshold(t *testing.T) {
	project := t.TempDir()
	sessDir := filepath.Join(t.TempDir(), "s-cfg")
	p := policy{Project: filepath.Join(project, ".vibe")}
	write(t, filepath.Join(p.Project, "config.toml"), `active_model = "small-local"
max_concurrent_subagents = 1
agent_max_output_tokens = 384
[models.small-local]
name = "small-local"
provider = "local"
max_context_length = 200000
auto_compact_threshold = 90000
`)
	fakeSummary(t, sessDir, "small-local", 200000, 70000)
	ev := turn{Event: "pre_agent", InputKind: "user", Agent: "omv", Session: "s-cfg", Dir: sessDir, CWD: project, Prompt: "check"}
	got := turnBudget(ev, p)
	for _, want := range []string{
		"Concurrent readers at most 1.",
		"384 per result.",
		"Vibe compact=90k.",
		"Approaching Vibe auto_compact_threshold",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in: %s", want, got)
		}
	}
	// Spill threshold tightens automatically to 6 KiB when auto_compact_threshold <= 100k or window <= 128k.
	th := spillThresholdForTurn(toolEvent{Event: "post_tool", Session: "s-cfg", Dir: sessDir, CWD: project}, p)
	if th != 6*1024 {
		t.Fatalf("expected 6KiB threshold for constrained config, got %d", th)
	}
	// Spawn guard respects agent_max_output_tokens from Vibe config.
	updated, _, ok := spawnGuard(preToolEvent{
		Event: "pre_tool", Session: "s-cfg", Dir: sessDir, CWD: project, Tool: "agents.spawn",
		Input: map[string]any{"name": "e1", "config_name": "explore", "message": "search"},
	}, p)
	if !ok || !strings.Contains(updated["message"].(string), "<=384 tokens") {
		t.Fatalf("unexpected spawnGuard msg: %v %v", ok, updated)
	}
	// Wide model with no tight compact threshold uses 12 KiB default.
	write(t, filepath.Join(p.Project, "config.toml"), `active_model = "wide-local"
[models.wide-local]
name = "wide-local"
provider = "local"
max_context_length = 600000
`)
	fakeSummary(t, sessDir, "wide-local", 600000, 10000)
	thWide := spillThresholdForTurn(toolEvent{Event: "post_tool", Session: "s-cfg", Dir: sessDir, CWD: project}, p)
	if thWide != 12*1024 {
		t.Fatalf("expected 12KiB threshold for wide model, got %d", thWide)
	}
}
