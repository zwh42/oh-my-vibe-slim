package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCapabilityDecision(t *testing.T) {
	for _, tc := range []struct{ plugin, discovery, invocation, expected string }{
		{"supported", "supported", "supported", pluginDelivery},
		{"supported", "unsupported", "unsupported", pluginDelivery},
		{"unsupported", "supported", "supported", skillOnly},
		{"unverified", "supported", "supported", skillOnly},
		{"unverified", "supported", "unverified", ""},
		{"unsupported", "unverified", "supported", ""},
	} {
		raw, _ := json.Marshal(observations{"plugin": {tc.plugin, "namespaced invocation"}, "skill_discovery": {tc.discovery, "list"}, "skill_invocation": {tc.invocation, "tool response"}})
		var buf bytes.Buffer
		if err := detect([]string{"--observations", "--json"}, bytes.NewReader(raw), &buf); err != nil {
			t.Fatal(err)
		}
		var d detection
		if json.Unmarshal(buf.Bytes(), &d) != nil || d.Recommendation != tc.expected || len(d.Capabilities) != 6 || d.Capabilities["hooks"].Status != "unverified" || d.Capabilities["live_usage"].Status != "unverified" {
			t.Fatal(tc, buf.String())
		}
	}
	for _, s := range []string{`{"plugin":{"status":"supported"}}`, `{"plugin":{"status":"yes","evidence":"v3"}}`, `{"version":"4"}`, `null`} {
		if detect([]string{"--observations"}, strings.NewReader(s), io.Discard) == nil {
			t.Fatal(s)
		}
	}
}

func TestSkillOnlyLifecycle(t *testing.T) {
	for _, mode := range []string{"auto", "static"} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		opts := []string{"--delivery", skillOnly, "--mode", mode, "--harness-config", "manual", "--context", "200k", "--context-bytes", "16KiB"}
		raw := execute(t, dir, "install", append(opts, "--dry-run", "--json")...)
		var plan installPlan
		if json.Unmarshal([]byte(raw), &plan) != nil || plan.Delivery != skillOnly || plan.Hooks || plan.PluginOnly || plan.Shortcut || plan.InspectAgent || len(plan.Roles) != 1 || plan.Roles["omv"].Tokens != 200000 || plan.Count != 4 {
			t.Fatal(raw)
		}
		missing(t, base)
		execute(t, dir, "install", opts...)
		for _, path := range []string{"plugins", "agents"} {
			missing(t, filepath.Join(base, path))
		}
		for _, name := range []string{"SKILL.md", "playbooks/plan.md", "playbooks/review.md", "playbooks/deepwork.md"} {
			body := read(t, filepath.Join(base, shortcut, name))
			if strings.Contains(body, "omv:") || strings.Contains(body, "agents.spawn") || !strings.Contains(body, "16384 UTF-8 bytes") || !strings.Contains(body, "200000 tokens") || strings.Contains(body, pressureRules) != (mode == "auto") {
				t.Fatal(name, body)
			}
		}
		body := read(t, filepath.Join(base, shortcutFile))
		for _, marker := range []string{"playbooks/review.md", "Refactor:", "Performance:", "Bug:", "Feature:", "forbids edits", "cancellations", "unknown side effects"} {
			if !strings.Contains(body, marker) {
				t.Error(marker)
			}
		}
		if out := execute(t, dir, "doctor"); strings.Contains(out, "/plugins") || strings.Contains(out, "/omv:auto") {
			t.Fatal(out)
		}
		execute(t, dir, "disable")
		missing(t, filepath.Join(base, shortcut))
		execute(t, dir, "enable")
		if out := execute(t, dir, "upgrade"); !strings.Contains(out, "Already installed") {
			t.Error(out)
		}
		execute(t, dir, "uninstall")
		missing(t, base)
	}
}

func TestDeliverySwitch(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	execute(t, dir, "install", "--plugin-only", "--model", "oracle=test", "--context", "64k", "--context-bytes", "4096")
	old := read(t, filepath.Join(base, receipt))
	out := execute(t, dir, "upgrade", "--delivery", skillOnly, "--dry-run", "--json")
	if !strings.Contains(out, "dormant") || read(t, filepath.Join(base, receipt)) != old {
		t.Fatal(out)
	}
	execute(t, dir, "upgrade", "--delivery", skillOnly)
	missing(t, filepath.Join(base, plugin))
	execute(t, dir, "doctor")
	execute(t, dir, "upgrade", "--delivery", pluginDelivery)
	if read(t, filepath.Join(base, receipt)) != old {
		t.Fatal("changed retained settings")
	}
	execute(t, dir, "uninstall")
	missing(t, base)
	// A foreign plugin or skill must survive failed migrations in either direction.
	write(t, filepath.Join(base, shortcutFile), "mine")
	refuse(t, dir, "install", "--delivery", skillOnly)
	execute(t, dir, "install")
	refuse(t, dir, "upgrade", "--delivery", skillOnly, "--dry-run")
	execute(t, dir, "uninstall")
	if read(t, filepath.Join(base, shortcutFile)) != "mine" {
		t.Fatal("changed foreign skill")
	}
	dir = t.TempDir()
	base = filepath.Join(dir, ".vibe")
	write(t, filepath.Join(base, plugin, "mine"), "keep")
	execute(t, dir, "install", "--delivery", skillOnly)
	refuse(t, dir, "upgrade", "--delivery", pluginDelivery)
	execute(t, dir, "doctor")
	execute(t, dir, "uninstall")
	if read(t, filepath.Join(base, plugin, "mine")) != "keep" {
		t.Fatal("changed foreign plugin")
	}
}

func TestDeliveryRollback(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	execute(t, dir, "install")
	prev, err := inspect(base)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := render(false, nil)
	addShortcut(files)
	files = standaloneFiles(files)
	next := record(files, false, nil)
	next.Delivery = skillOnly
	files[receipt] = []byte("new")
	for fail := 1; fail <= len(prev.roots())+len(next.roots()); fail++ {
		calls := 0
		err := replaceLayout(base, prev, next, files, func(a, b string) error {
			calls++
			if calls == fail {
				return errors.New("stop")
			}
			return os.Rename(a, b)
		})
		if err == nil || calls != fail {
			t.Fatal(fail, err)
		}
		execute(t, dir, "doctor")
	}
}

func TestStandaloneSetup(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	if err := setup([]string{"--delivery", "skill-only", "--project", dir, "--harness"}, strings.NewReader("manual\n64k\ny\n"), &b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "/omv:auto") || strings.Contains(b.String(), "oracle=") || !strings.Contains(b.String(), "Standalone") {
		t.Error(b.String())
	}
	for _, opts := range [][]string{{"--plugin-only"}, {"--model", "oracle=x"}, {"--context", "oracle=64k"}, {"--delivery", "auto"}} {
		refuse(t, dir, "install", opts...)
	}
	write(t, filepath.Join(dir, ".vibe", shortcutFile), "local edit")
	refuse(t, dir, "uninstall")
	refuse(t, dir, "upgrade", "--delivery", "plugin")
}
