package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestHarnessInstallUpgrade(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "custom home")
	t.Setenv("VIBE_HOME", home)
	t.Setenv("VIBE_ACTIVE_MODEL", "wrong")
	write(t, filepath.Join(home, "config.toml"), "[models.wrong]\nmax_context_length=1000000")
	config := filepath.Join(root, "external settings.json")
	data := `{"api_key":"secret-value","disabled_plugins":["omv"],"model":"private-alias",
		"context_window":200000,"models":{"private-alias":{"contextWindow":"64K"},"review":{"context_length":"512k"}}}`
	write(t, config, data)
	call := func(command string, options ...string) string {
		t.Helper()
		var buf bytes.Buffer
		if err := run(append([]string{command, "--user"}, options...), &buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	opts := []string{"--harness-config", config, "--model", "oracle=review", "--context", "256k"}
	var plan installPlan
	check := func(raw string, changed bool) {
		t.Helper()
		if err := json.Unmarshal([]byte(raw), &plan); err != nil || plan.Directory != home || plan.HarnessConfig != config ||
			plan.SettingsError || plan.Changes != changed || plan.Roles["omv"].Tokens != 64000 ||
			plan.Roles["oracle"].Tokens != 200000 || plan.Roles["oracle"].Brief != 512 || plan.CompactTip != 0 {
			t.Fatalf("unexpected plan: %s", raw)
		}
	}
	raw := call("install", append(opts, "--dry-run", "--json")...)
	check(raw, true)
	call("install", opts...)
	status := call("doctor")
	if !strings.Contains(status, "disabled_plugins lists omv") || !strings.Contains(status, "probe --harness") ||
		strings.Contains(status, "CLI version unverified") {
		t.Fatal(status)
	}
	metadata := raw + status + read(t, filepath.Join(home, receipt)) + read(t, filepath.Join(home, plugin, policyName))
	if strings.Contains(metadata, "secret-value") || strings.Contains(metadata, "private-alias") ||
		!strings.Contains(read(t, filepath.Join(home, shortcutFile)), "512 tokens per brief") {
		t.Fatal("leaked config values or missing fallback for a small window")
	}
	call("disable")
	call("enable")
	check(call("upgrade", "--dry-run", "--json"), false)
	call("upgrade", "--harness-config", "manual", "--mode", "static")
	if !strings.Contains(call("doctor"), "Context omv = 256000 (manual)") {
		t.Fatal("manual setting lost")
	}
	call("upgrade", "--harness-config", "vibe", "--context", "auto")
	if !strings.Contains(call("doctor"), "Context omv = 1000000 (config)") {
		t.Fatal("native source was not restored")
	}
	call("uninstall")
	if read(t, config) != data {
		t.Fatal("external settings modified")
	}
}

func TestHarnessWizardAndFallback(t *testing.T) {
	dir := t.TempDir()
	refuse(t, dir, "install", "--harness-config", "relative")
	path := filepath.Join(dir, "broken.json")
	write(t, path, `{"token":"private"} invalid`)
	plan, err := preview([]string{"--project", dir, "--harness-config", path})
	if err != nil || !plan.SettingsError || !plan.Roles["omv"].Unknown {
		t.Fatal(plan, err)
	}
	var out bytes.Buffer
	if err := setup([]string{"--lang", "zh-CN"}, strings.NewReader("harness\n"+dir+"\nmanual\n200k bytes=200KiB\ny\n"), &out); err != nil ||
		!strings.Contains(out.String(), "宿主上下文来源 manual") || !strings.Contains(out.String(), "200000 (manual)") {
		t.Fatal(err, out.String())
	}
	plan, err = preview([]string{"--project", dir})
	if err != nil || plan.HarnessConfig != "manual" || plan.Changes || plan.TextBytes != 204800 {
		t.Fatal(plan, err)
	}
}

func TestHarnessContextObservation(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "settings.toml")
	write(t, config, "active_model='private'\n[[models]]\nalias='private'\nmax_context_length=512000\ncontext_window_tokens='200k'")
	p := policy{HarnessConfig: config, Contexts: windows{"omv": 256000}}
	event := turn{Session: "scope", Dir: filepath.Join(dir, "scope"), Event: "pre_agent", InputKind: "user", CWD: dir, Agent: "omv"}
	write(t, filepath.Join(event.Dir, "listing-summary.json"), `{"summary_version":1,"entry":{"session_id":"scope","session":{"contextUsage":{"totalTokens":155000}}}}`)
	write(t, filepath.Join(event.Dir, "unused"), strings.Repeat("x", largeSessionFallbackBytes))
	observe := func(used int) string {
		event.Context = json.RawMessage(fmt.Sprintf(`{"version":1,"session_id":"scope","window_tokens":300000,"used_tokens":%d}`, used))
		return turnBudget(event, p)
	}
	for used, want := range map[int]string{80000: "Keep tool outputs narrow", 100000: "handoff in chat", 150000: "Start no optional work", 0: "Context 0/200k (0%)"} {
		if line := observe(used); !strings.Contains(line, want) || (used < 100000 && strings.Contains(line, "handoff in chat")) {
			t.Fatal(line)
		}
	}
	for _, invalid := range []string{`{"version":1,"session_id":"other","window_tokens":64000,"used_tokens":0}`, `{"version":1,"session_id":"scope","window_tokens":64000}`, `"malformed"`} {
		event.Context = json.RawMessage(invalid)
		if line := turnBudget(event, p); !strings.Contains(line, "Start no optional work") || !strings.Contains(line, "/200k") {
			t.Fatal(line)
		}
	}
	write(t, config, `contextWindow="8k"`)
	if line := observe(4000); !strings.Contains(line, "/8k (50%)") || p.Contexts["omv"] != 256000 {
		t.Fatal(line)
	}
	p.HarnessConfig = "manual"
	event.Dir = ""
	if line := observe(0); !strings.Contains(line, "0/256k") {
		t.Fatal(line)
	}
	p.HarnessConfig = ""
	if line := observe(196000); strings.Contains(line, "Start no optional work") {
		t.Fatal("native mode accepted fork metadata")
	}
}

func TestProbeRequiresExecutable(t *testing.T) {
	if err := probe(nil, io.Discard); err == nil {
		t.Fatal("probe must be opt-in")
	}
}
