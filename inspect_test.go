package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestInspectAgent(t *testing.T) {
	for _, mode := range []string{"auto", "static"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			base := filepath.Join(dir, ".vibe")
			path := filepath.Join(base, inspector)
			args := []string{"--mode", mode, "--model", "omv=shared", "--context", "64k"}
			preview := execute(t, dir, "install", append(args, "--dry-run", "--json")...)
			var plan installPlan
			if json.Unmarshal([]byte(preview), &plan) != nil || !plan.InspectAgent {
				t.Fatal(preview)
			}
			missing(t, base)
			execute(t, dir, "install", args...)
			original := read(t, path)
			var profile struct {
				Type         string   `toml:"agent_type"`
				Model        string   `toml:"active_model"`
				Tools        []string `toml:"enabled_tools"`
				Instructions string   `toml:"instructions"`
			}
			if _, err := toml.Decode(original, &profile); err != nil {
				t.Fatal(err)
			}
			if profile.Type != "agent" || profile.Model != "shared" || !slices.Equal(profile.Tools, []string{"read_file", "grep", "skill", "ask_user_question"}) ||
				!strings.Contains(profile.Instructions, "Without a baseline") || strings.Contains(original, "Concurrent readers") {
				t.Fatal(original)
			}
			if mode == "static" && !strings.Contains(original, "320 tokens per finding") {
				t.Fatal(original)
			}
			execute(t, dir, "disable")
			missing(t, path)
			hidden := filepath.Join(base, location(inspector, true))
			if read(t, hidden) != original {
				t.Fatal("inspector changed")
			}
			write(t, path, "foreign")
			refuse(t, dir, "enable")
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			execute(t, dir, "enable")
			if read(t, path) != original {
				t.Fatal("inspector did not restore")
			}
			write(t, path, original+"# changed")
			for _, cmd := range []string{"install", "doctor", "disable", "uninstall"} {
				refuse(t, dir, cmd)
			}
			write(t, path, original)
			execute(t, dir, "disable")
			execute(t, dir, "uninstall")
			missing(t, base)
		})
	}
}

func TestInspectLegacyOwnership(t *testing.T) {
	for _, only := range []bool{true, false} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		path := filepath.Join(base, inspector)
		if only {
			write(t, path, "foreign")
			execute(t, dir, "install", "--plugin-only")
			execute(t, dir, "doctor")
		} else {
			refuseIfOccupied := func() {
				t.Helper()
				refuse(t, dir, "install", "--dry-run", "--json")
				refuse(t, dir, "install")
			}
			write(t, path, "foreign")
			refuseIfOccupied()
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			execute(t, dir, "install")
			prev, err := inspect(base)
			if err != nil {
				t.Fatal(err)
			}
			delete(prev.Files, inspector)
			prev.Version = "1.7.1"
			data, err := json.Marshal(prev)
			if err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(base, receipt), string(data))
			write(t, path, "foreign")
			refuseIfOccupied()
		}
		execute(t, dir, "disable")
		execute(t, dir, "enable")
		execute(t, dir, "uninstall")
		if read(t, path) != "foreign" {
			t.Fatal("touched foreign inspector")
		}
	}
}

func TestInspectNeverConfirmsSwarm(t *testing.T) {
	project := t.TempDir()
	event := turn{Event: "pre_agent", Agent: "omv-inspect", InputKind: "user", Prompt: "/omv:swarm inspect", CWD: project}
	got := turnBudget(event, policy{Contexts: windows{"omv": 64000}})
	if !strings.Contains(got, "320 tokens per finding") || strings.Contains(got, "Swarm") || strings.Contains(got, "Concurrent readers") {
		t.Fatal(got)
	}
}

func TestWorkflowContracts(t *testing.T) {
	files, err := render(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	for path, b := range files {
		if path == plugin+"/plugin.json" {
			continue
		}
		body := string(b)
		if !strings.Contains(body, "two equivalent failures") || !strings.Contains(body, "unknown side effects") {
			t.Errorf("%s lacks the retry boundary", path)
		}
		if !strings.Contains(path, "/swarm/") && strings.Contains(body, "omv:swarm") {
			t.Errorf("%s routes to explicit-only Swarm", path)
		}
	}
	for _, skill := range []string{"deepwork", "review", "swarm"} {
		body := string(files[plugin+"/skills/"+skill+"/SKILL.md"])
		for _, rule := range []string{"Stale:", "Failed:", "Unverified:", "Verified:", "Inspected:", "worker return", "zero matching cases", "nonzero", "stop reason"} {
			if !strings.Contains(body, rule) {
				t.Errorf("%s missing %q", skill, rule)
			}
		}
	}
	// Specialists include read-only grep so weaker coordinators omitting line numbers do not stall them.
	for role, wantTools := range map[string][]string{
		"fixer":  {"read_file", "grep", "edit", "write_file"},
		"oracle": {"read_file", "grep"},
	} {
		var cfg struct {
			Tools []string `toml:"enabled_tools"`
		}
		if _, err := toml.Decode(string(files[roleFiles[role]]), &cfg); err != nil || !slices.Equal(cfg.Tools, wantTools) {
			t.Errorf("%s enabled_tools = %v, want %v (err=%v)", role, cfg.Tools, wantTools, err)
		}
	}
}
