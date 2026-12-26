package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindAndReadWatchdog(t *testing.T) {
	root := t.TempDir()
	if _, _, _, ok := findWatchdog(root); ok {
		t.Fatal("expected no watchdog in empty dir")
	}
	if _, _, _, ok := findWatchdog("relative/path"); ok {
		t.Fatal("expected relative path to be rejected")
	}

	// Empty WATCHDOG.md is ignored.
	wdRoot := filepath.Join(root, "WATCHDOG.md")
	if err := os.WriteFile(wdRoot, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := findWatchdog(root); ok {
		t.Fatal("expected empty WATCHDOG.md to be ignored")
	}

	// Symlink WATCHDOG.md is rejected.
	target := filepath.Join(root, "real.md")
	if err := os.WriteFile(target, []byte("- Never bypass durable queue\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(wdRoot)
	if err := os.Symlink(target, wdRoot); err == nil {
		if _, _, _, ok := findWatchdog(root); ok {
			t.Fatal("expected symlink WATCHDOG.md to be rejected")
		}
		_ = os.Remove(wdRoot)
	}

	// Regular WATCHDOG.md works and redacts secrets + clips long content.
	secretText := "# Review priorities\n- Check auth\n- Token: ghp_1234567890abcdefghijklmnopqrstuvwxyz\n" + strings.Repeat("rule line\n", 300)
	if err := os.WriteFile(wdRoot, []byte(secretText), 0o644); err != nil {
		t.Fatal(err)
	}
	rel, excerpt, ok := readWatchdogExcerpt(root, 512)
	if !ok || rel != "WATCHDOG.md" {
		t.Fatalf("expected WATCHDOG.md, got ok=%v rel=%q", ok, rel)
	}
	if strings.Contains(excerpt, "ghp_1234567890") {
		t.Fatalf("expected secret to be redacted in watchdog excerpt: %q", excerpt)
	}
	if len(excerpt) > 512 {
		t.Fatalf("expected excerpt <= 512 bytes, got %d", len(excerpt))
	}

	// .vibe/omv-watchdog.md takes precedence over WATCHDOG.md.
	if err := os.MkdirAll(filepath.Join(root, ".vibe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".vibe", "omv-watchdog.md"), []byte("- Prefer .vibe watchdog\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rel, excerpt, ok = readWatchdogExcerpt(root, 512)
	if !ok || rel != ".vibe/omv-watchdog.md" || !strings.Contains(excerpt, "Prefer .vibe watchdog") {
		t.Fatalf("expected .vibe/omv-watchdog.md precedence, got ok=%v rel=%q excerpt=%q", ok, rel, excerpt)
	}
}

func TestWatchdogIsolationInTurnBudgetAndSpawnGuard(t *testing.T) {
	project := t.TempDir()
	vibeDir := filepath.Join(project, ".vibe")
	if err := os.MkdirAll(vibeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "WATCHDOG.md"), []byte("- Never bypass durable queue\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := policy{
		Project:  vibeDir,
		Contexts: windows{"omv": 200000, "fixer": 200000, "oracle": 200000},
	}

	// Normal coding turn must NOT load or mention WATCHDOG.md.
	codingLine := turnBudget(turn{
		Event:     "pre_agent",
		InputKind: "user",
		Session:   "s1",
		CWD:       project,
		Agent:     "omv",
		Prompt:    "fix the search filter",
	}, p)
	if strings.Contains(codingLine, "WATCHDOG.md") || strings.Contains(codingLine, "Review priorities:") {
		t.Fatalf("normal coding turn leaked watchdog hint: %s", codingLine)
	}

	// Explicit /omv:review turn, omv-inspect, and omv:oracle DO get the review-only pointer.
	for _, tc := range []struct {
		name   string
		agent  string
		prompt string
	}{
		{"review", "omv", "/omv:review check the diff"},
		{"inspect", "omv-inspect", "check the diff"},
		{"oracle", "omv:oracle", "check risk"},
	} {
		line := turnBudget(turn{
			Event:     "pre_agent",
			InputKind: "user",
			Session:   "s2",
			CWD:       project,
			Agent:     tc.agent,
			Prompt:    tc.prompt,
		}, p)
		if !strings.Contains(line, "Review priorities: check WATCHDOG.md") {
			t.Fatalf("%s turn missing watchdog hint: %s", tc.name, line)
		}
	}

	// spawnGuard for omv:fixer must NOT include oracle rules or watchdog excerpt.
	fixerUpd, _, ok := spawnGuard(preToolEvent{
		Event: "pre_tool",
		CWD:   project,
		Tool:  "agents.spawn",
		Input: map[string]any{"name": "fix-1", "config_name": "omv:fixer", "message": "Fix bug A1"},
	}, p)
	if !ok {
		t.Fatal("expected fixer spawnGuard rewrite")
	}
	fixerMsg := fixerUpd["message"].(string)
	if strings.Contains(fixerMsg, watchdogContractTag) || strings.Contains(fixerMsg, "Oracle budget:") {
		t.Fatalf("fixer spawn brief leaked oracle/watchdog contract: %s", fixerMsg)
	}

	// spawnGuard for omv:oracle MUST include oracle budget, severity gate and watchdog excerpt.
	oracleUpd, _, ok := spawnGuard(preToolEvent{
		Event: "pre_tool",
		CWD:   project,
		Tool:  "agents.spawn",
		Input: map[string]any{"name": "rev-1", "config_name": "omv:oracle", "message": "Check risk in queue.go"},
	}, p)
	if !ok {
		t.Fatal("expected oracle spawnGuard rewrite")
	}
	oracleMsg := oracleUpd["message"].(string)
	for _, want := range []string{
		"Oracle budget: <=3 focused read/grep calls",
		"[blocker]/[concern]/[nit]",
		"[OMV watchdog (WATCHDOG.md)]",
		"Never bypass durable queue",
	} {
		if !strings.Contains(oracleMsg, want) {
			t.Fatalf("oracle spawn brief missing %q: %s", want, oracleMsg)
		}
	}
}

func TestDoctorWatchdogReporting(t *testing.T) {
	project := t.TempDir()
	base := filepath.Join(project, ".vibe")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	wd := filepath.Join(project, "WATCHDOG.md")
	if err := os.WriteFile(wd, []byte("- No unescaped HTML\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	checkWatchdogFile(&out, base, false)
	if !strings.Contains(out.String(), "Watchdog review priorities: WATCHDOG.md") {
		t.Fatalf("expected watchdog info line, got: %s", out.String())
	}

	// Oversized watchdog triggers warning.
	if err := os.WriteFile(wd, bytes.Repeat([]byte("a"), watchdogWarnSizeBytes+10), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	checkWatchdogFile(&out, base, false)
	if !strings.Contains(out.String(), "Warning: WATCHDOG.md") {
		t.Fatalf("expected oversized watchdog warning, got: %s", out.String())
	}

	// User scope stays silent.
	out.Reset()
	checkWatchdogFile(&out, base, true)
	if out.Len() != 0 {
		t.Fatalf("expected user scope to skip project watchdog check, got: %s", out.String())
	}
}

func TestStandalonePlaybooksShareWatchdogAndSeverity(t *testing.T) {
	src, err := render(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	addShortcut(src)
	out := standaloneFiles(src)
	review := string(out[shortcut+"/playbooks/review.md"])
	for _, want := range []string{"WATCHDOG.md", "[blocker]", "[concern]", "[nit]"} {
		if !strings.Contains(review, want) {
			t.Fatalf("standalone review playbook missing %q", want)
		}
	}
	deepwork := string(out[shortcut+"/playbooks/deepwork.md"])
	if strings.Contains(deepwork, "Optional delegation:") {
		t.Fatalf("standalone deepwork playbook should strip Optional delegation line")
	}
	if !strings.Contains(deepwork, "[blocker]") {
		t.Fatalf("standalone deepwork playbook missing severity handling")
	}
}
