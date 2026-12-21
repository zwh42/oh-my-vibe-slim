package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuide(t *testing.T) {
	for lang, path := range map[string]string{"": "INSTALL.md", "en": "INSTALL.md", "zh-CN": "INSTALL.zh-CN.md"} {
		args := []string{"guide"}
		if lang != "" {
			args = append(args, lang)
		}
		var out bytes.Buffer
		if err := run(args, &out); err != nil || out.String() != read(t, path) {
			t.Fatal(lang, err)
		}
	}
	if err := run([]string{"guide", "unknown"}, io.Discard); err == nil {
		t.Fatal("accepted unknown language")
	}
}

func TestAgentPreview(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	check := func(options ...string) installPlan {
		t.Helper()
		raw := execute(t, dir, "install", append([]string{"--dry-run", "--json"}, options...)...)
		var plan installPlan
		if err := json.Unmarshal([]byte(raw), &plan); err != nil || strings.Contains(raw, "private") {
			t.Fatal("invalid or unsanitized preview", err)
		}
		return plan
	}
	p := check()
	if p.Directory != base || p.Scope != "project" || p.Mode != "auto" || p.Edition != edition || p.Previous != "" ||
		!p.Changes || p.Count == 0 || p.SettingsError || len(p.Roles) != 3 || !p.Roles["omv"].Unknown ||
		p.Roles["fixer"].Unknown || p.Roles["oracle"].Source != "inherited" || p.Packs == nil || p.Models == nil || p.Contexts == nil {
		t.Fatal(p)
	}
	refuse(t, dir, "install", "--json")
	if err := run([]string{"install", "--json", "--dry-run"}, io.Discard); err == nil {
		t.Fatal("accepted implicit target")
	}
	missing(t, base)

	cfg := filepath.Join(base, "config.toml")
	write(t, cfg, "[private-invalid")
	p = check()
	if !p.SettingsError || !p.Roles["omv"].Unknown {
		t.Fatal(p)
	}
	write(t, cfg, `active_model="private-alias"
api_key="private-key"
[[models]]
alias="private-alias"
name="private-name"
provider="local"
max_context_length=128000
`)
	p = check("--model", "oracle=review")
	if p.SettingsError || p.Roles["omv"].Unknown || p.Roles["omv"].Tokens != 128000 || !p.Roles["oracle"].Unknown {
		t.Fatal(p)
	}
	options := []string{"--mode", "static", "--model", "oracle=review", "--context", "256k", "--context", "oracle=64k"}
	p = check(options...)
	if p.Roles["omv"].Source != "capped by config" || p.Roles["omv"].Tokens != 128000 ||
		p.Roles["oracle"].Unknown || p.Roles["oracle"].Reply != 320 || p.Models["oracle"] != "review" || p.Contexts["omv"] != 256000 {
		t.Fatal(p)
	}
	missing(t, filepath.Join(base, plugin))
	execute(t, dir, "install", options...)
	p = check()
	if p.Changes || p.Previous != version() || p.Mode != "static" || p.Contexts["oracle"] != 64000 {
		t.Fatal(p)
	}
	if !check("--context", "auto").Changes || check().Changes {
		t.Fatal("preview modified persisted choices")
	}
	write(t, filepath.Join(base, primary), "edited")
	refuse(t, dir, "install", "--json", "--dry-run")
	if err := setup([]string{"--project", dir}, strings.NewReader("\ny\n"), io.Discard); err == nil || read(t, filepath.Join(base, primary)) != "edited" {
		t.Fatal("did not preserve local changes")
	}
}

func TestWizardNoWrite(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	t.Setenv("VIBE_HOME", filepath.Join(dir, "user"))
	for _, tc := range []struct {
		args    []string
		answers string
		fails   bool
	}{
		{nil, "q\n", false},
		{nil, "\n", false},
		{nil, "user\n\nn\n", false},
		{nil, dir + "\nq\n", false},
		{nil, dir + "\n256k\nn\n", false},
		{nil, dir + "\n256k\n", true},
		{nil, dir + "\n\n\n", false},
		{[]string{"--lang", "xx"}, "", true},
		{[]string{"--project", dir, "--user"}, "", true},
		{[]string{"--dry-run", "--project", dir}, "256k oracle=128k\ny\n", false},
		{[]string{"--project", base}, "\ny\n", true},
	} {
		if err := setup(tc.args, strings.NewReader(tc.answers), io.Discard); (err != nil) != tc.fails {
			t.Fatalf("%+v: %v", tc, err)
		}
		missing(t, base)
		missing(t, vibeHome())
	}
	write(t, filepath.Join(dir, "payload", plugin, "plugin.json"), "{}")
	refuse(t, dir, "install", "--dry-run", "--json")
	if err := setup(nil, strings.NewReader(dir+"\n\ny\n"), io.Discard); err == nil {
		t.Fatal("accepted installer directory")
	}
	missing(t, base)
}

func TestGuidedProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "user's 项目")
	write(t, filepath.Join(dir, "AGENTS.md"), "project rules")
	var out bytes.Buffer
	answers := "relative\n" + dir + "\nfixer=1m bad\n256k oracle=128k\n是\n"
	if err := setup([]string{"--lang", "zh-CN"}, strings.NewReader(answers), &out); err != nil {
		t.Fatal(err, out.String())
	}
	for _, want := range []string{"绝对路径", "未知", "手动设置", "256000", "OK:"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	base := filepath.Join(dir, ".vibe")
	state, err := inspect(base)
	if err != nil || state == nil || len(state.Contexts) != 2 || state.Contexts["omv"] != 256000 || state.Contexts["oracle"] != 128000 {
		t.Fatal(state, err)
	}
	execute(t, dir, "doctor")
	if read(t, filepath.Join(dir, "AGENTS.md")) != "project rules" {
		t.Fatal("changed user project rules")
	}
	missing(t, filepath.Join(dir, "INSTALL.md"))
	if err := setup([]string{"--project", dir}, strings.NewReader("auto\ny\n"), io.Discard); err != nil {
		t.Fatal(err)
	}
	state, err = inspect(base)
	if err != nil || state == nil || len(state.Contexts) != 0 {
		t.Fatal(state, err)
	}
}

func TestGuidedUser(t *testing.T) {
	home := filepath.Join(t.TempDir(), "custom home")
	t.Setenv("VIBE_HOME", home)
	write(t, filepath.Join(home, "config.toml"), "active_model='small'\n[models.small]\nmax_context_length=64000\n")
	var out bytes.Buffer
	if err := setup(nil, strings.NewReader("user\n\nyes\n"), &out); err != nil {
		t.Fatal(err, out.String())
	}
	p, err := preview([]string{"--user"})
	if err != nil || p.Scope != "user" || p.Directory != home || p.Roles["omv"].Tokens != 64000 || p.Changes || len(p.Contexts) != 0 {
		t.Fatal(p, err)
	}
}
