package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Isolate all tests from the developer's real Vibe profiles.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "omv-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("VIBE_HOME", home)
	os.Unsetenv("VIBE_ACTIVE_MODEL")
	os.Unsetenv("VIBE_AUTO_COMPACT_THRESHOLD")
	status := m.Run()
	os.RemoveAll(home)
	os.Exit(status)
}

func TestTiers(t *testing.T) {
	for n, want := range map[int]budget{
		16000:   {"<128K", 1, 512, 320},
		127999:  {"<128K", 1, 512, 320},
		128000:  {"128K", 1, 1024, 512},
		199999:  {"128K", 1, 1024, 512},
		200000:  {"200K", 1, 1024, 512},
		255999:  {"200K", 1, 1024, 512},
		256000:  {"256K", 2, 2048, 1024},
		262144:  {"256K", 2, 2048, 1024},
		512000:  {"512K", 3, 4096, 1536},
		1000000: {"1M+", 4, 6144, 2048},
		1048576: {"1M+", 4, 6144, 2048},
	} {
		if got := profile(n); got != want {
			t.Error(n, got, want)
		}
	}
}

func TestContextOptions(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []string{"", "0", "16", "-256k", "1.1m", "100000001", "other=1m", "omv=", "fixer=50kb", "99999999999999999M"} {
		refuse(t, dir, "install", "--context", bad)
	}
	base := filepath.Join(dir, ".vibe")
	out := execute(t, dir, "install", "--context", "256K", "--context", "oracle=64000", "--dry-run")
	if !strings.Contains(out, "readers 2") || !strings.Contains(out, "brief/result 512/320") {
		t.Fatal(out)
	}
	missing(t, base)
	execute(t, dir, "install", "--mode", "static", "--context", "256K", "--context", "oracle=64000", "--context", "fixer=1M")
	execute(t, dir, "install")
	for path, want := range map[string]string{
		primary:                            "omv:oracle use 512/320",
		roleFiles["oracle"]:                "within 320 tokens",
		roleFiles["fixer"]:                 "within 1024 tokens",
		plugin + "/skills/review/SKILL.md": "256K tier",
	} {
		if !strings.Contains(read(t, filepath.Join(base, path)), want) {
			t.Fatal(path, want)
		}
	}
	execute(t, dir, "install", "--model", "oracle=other", "--context", "fixer=auto")
	status := execute(t, dir, "doctor")
	if !strings.Contains(status, "oracle = 128000 (unknown") || !strings.Contains(status, "fixer = 256000 (inherited)") {
		t.Fatal(status)
	}
	execute(t, dir, "install", "--context", "auto")
	s, err := inspect(base)
	if err != nil || len(s.Contexts) != 0 || len(s.Packs) != 0 || s.Models["oracle"] != "other" {
		t.Fatal(s, err)
	}
	// Persist a manual choice even if the fallback would generate identical bytes.
	execute(t, dir, "install", "--context", "128k")
	if out := execute(t, dir, "doctor"); !strings.Contains(out, "omv = 128000 (manual)") {
		t.Fatal(out)
	}
}

func TestLocalConfig(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	t.Setenv("VIBE_HOME", home)
	write(t, filepath.Join(home, "config.d", "01.toml"), `active_model="private"
[[models]]
alias="private"
name="backend"
provider="test"
max_context_length=1000000
[[models]]
name="worker"
provider="test"
max_context_length=64000
auto_compact_threshold=50000
`)
	write(t, filepath.Join(home, "config.toml"), `[models.private]
max_context_length=512000
`)
	out := execute(t, dir, "install", "--mode", "static", "--model", "oracle=worker")
	base := filepath.Join(dir, ".vibe")
	main := filepath.Join(base, primary)
	if !strings.Contains(out, "tier 512K") || strings.Contains(read(t, main), "[[models]]") ||
		strings.Contains(read(t, filepath.Join(base, receipt)), "private") {
		t.Fatal(out)
	}
	cfg := filepath.Join(base, "config.toml")
	data := `api_key="never-copy"
[models.private]
max_context_length=256000
`
	write(t, cfg, data)
	refuse(t, dir, "doctor")
	out = execute(t, dir, "install", "--context", "1m")
	body := read(t, main)
	if !strings.Contains(out, "256000 (capped by config)") || strings.Count(body, "[[models]]") != 1 ||
		!strings.Contains(body, "auto_compact_threshold = 160000") || strings.Contains(body+out, "never-copy") || read(t, cfg) != data {
		t.Fatal(out, body)
	}
	execute(t, dir, "install", "--context", "oracle=128k", "--context", "fixer=16k")
	if !strings.Contains(read(t, main), "auto_compact_threshold = 50000") {
		t.Fatal("threshold outside Vibe range")
	}
	write(t, cfg, "auto_compact_threshold=48000\n"+data)
	execute(t, dir, "install")
	if strings.Contains(read(t, main), "[[models]]") {
		t.Fatal("overrode existing threshold")
	}
	write(t, cfg, "invalid-secret-here")
	out = execute(t, dir, "install", "--context", "auto")
	if !strings.Contains(out, "fallback") || strings.Contains(out, "invalid-secret-here") {
		t.Fatal(out)
	}
	var user bytes.Buffer
	if err := run([]string{"install", "--user", "--dry-run"}, &user); err != nil || !strings.Contains(user.String(), "512000 (config)") {
		t.Fatal(err, user.String())
	}
}

func TestVibeModels(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIBE_ACTIVE_MODEL", "mistral-large-4-0")
	out := execute(t, dir, "install", "--mode", "static", "--model", "oracle=mistral-medium-3-5")
	if !strings.Contains(out, "omv = 1048576") || !strings.Contains(out, "oracle = 262144") {
		t.Fatal(out)
	}
	if strings.Contains(read(t, filepath.Join(dir, ".vibe", primary)), "[[models]]") {
		t.Fatal("overrode built-in")
	}
	t.Setenv("VIBE_ACTIVE_MODEL", "unknown-model")
	refuse(t, dir, "doctor")
	execute(t, dir, "install")
	if !strings.Contains(execute(t, dir, "doctor"), "unknown, fallback") {
		t.Fatal("missing fallback")
	}
}

func TestPluginBudget(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	write(t, filepath.Join(base, "config.toml"), `active_model="local"
models=[{name="local", provider="test",max_context_length=262144}]
`)
	out := execute(t, dir, "install", "--mode", "static", "--plugin-only")
	missing(t, filepath.Join(base, primary))
	if !strings.Contains(out, "262144 (config)") || strings.Contains(out, "compact 163840") {
		t.Fatal(out)
	}
	if !strings.Contains(read(t, filepath.Join(base, plugin, "skills/plan/SKILL.md")), "256K tier") {
		t.Fatal(out)
	}
}

func TestThresholdRange(t *testing.T) {
	for n, want := range map[int]int{16000: 10000, 64000: 40000, 128000: 80000, 256000: 160000, 262144: 163840, 512000: 320000, 1048576: 400000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			cfg := vibeSettings{active: "lead", models: map[string]modelSettings{"lead": {name: "code", provider: "offline", window: n}}}
			roles := resolve(cfg, nil, nil)
			if got := thresholds(cfg, roles, nil, true, false)["lead"]; got != want {
				t.Fatal(got, want)
			}
		})
	}
}

func TestLocalCompactRecommendation(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	write(t, filepath.Join(base, "config.toml"), `active_model = "qwen"
[models.qwen]
name = "qwen4-27b"
provider = "local"
max_context_length = 200000
`)
	out := execute(t, dir, "install", "--dry-run")
	if !strings.Contains(out, "auto_compact_threshold = 100000") {
		t.Fatalf("expected local compact recommendation, got:\n%s", out)
	}
	// Once user sets a threshold, recommendation disappears.
	write(t, filepath.Join(base, "config.toml"), `active_model = "qwen"
[models.qwen]
name = "qwen4-27b"
provider = "local"
max_context_length = 200000
auto_compact_threshold = 90000
`)
	out = execute(t, dir, "install", "--dry-run")
	if strings.Contains(out, "auto_compact_threshold =") {
		t.Fatalf("unexpected recommendation when threshold already configured:\n%s", out)
	}
	// Also extracts context_window / matches by model name when active_model uses the name.
	write(t, filepath.Join(base, "config.toml"), `active_model = "glm-5.3-flash"
[[models]]
alias = "fast"
name = "glm-5.3-flash"
provider = "local"
context_window = 200000
`)
	out = execute(t, dir, "install", "--dry-run")
	if !strings.Contains(out, "Context omv = 200000 (config)") {
		t.Fatalf("expected 200000 extracted by model name / context_window, got:\n%s", out)
	}
}
