package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestShortcutLifecycle(t *testing.T) {
	for _, mode := range []string{"auto", "static"} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		alias := filepath.Join(base, shortcutFile)
		execute(t, dir, "install", "--mode", mode, "--plugin-only", "--context", "64k", "--context-bytes", "20KB")
		auto := read(t, filepath.Join(base, plugin, "skills/auto/SKILL.md"))
		if read(t, alias) != strings.Replace(auto, "name: auto", "name: omv", 1) || !strings.Contains(auto, "20000 UTF-8 bytes") {
			t.Fatal("shortcut drifted from auto")
		}
		execute(t, dir, "disable")
		missing(t, alias)
		write(t, alias, "mine")
		refuse(t, dir, "enable")
		execute(t, dir, "uninstall")
		if read(t, alias) != "mine" {
			t.Fatal("replaced user's skill")
		}
	}
}

func TestShortcutConflict(t *testing.T) {
	for _, link := range []bool{true, false} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		skills := filepath.Join(base, "skills")
		write(t, filepath.Join(base, "config.toml"), "")
		if link {
			target := t.TempDir()
			if err := os.Symlink(target, skills); err != nil {
				t.Skip(err)
			}
			defer missing(t, filepath.Join(target, "omv"))
		} else {
			write(t, filepath.Join(base, shortcutFile), "mine")
		}
		plan, err := preview([]string{"--project", dir})
		if err != nil || plan.Shortcut {
			t.Fatal(err, plan)
		}
		execute(t, dir, "install")
		if !strings.Contains(execute(t, dir, "doctor"), "Shortcut /omv skipped") {
			t.Fatal("missing warning")
		}
		execute(t, dir, "upgrade")
		execute(t, dir, "disable")
		execute(t, dir, "enable")
		execute(t, dir, "uninstall")
		if !link && read(t, filepath.Join(base, shortcutFile)) != "mine" {
			t.Fatal("changed user's shortcut")
		}
	}
}

func TestUpgradeGuardsAndWizard(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	t.Chdir(dir)
	if run([]string{"upgrade"}, io.Discard) == nil {
		t.Fatal("implicit scope")
	}
	refuse(t, dir, "upgrade", "--dry-run", "--json")
	refuse(t, dir, "upgrade")
	missing(t, base)
	execute(t, dir, "install", "--mode", "static")
	var out bytes.Buffer
	if err := setup([]string{"--lang", "zh-CN", "--project", dir}, strings.NewReader("\nn\n"), &out); err != nil || !strings.Contains(out.String(), "原位升级") {
		t.Fatal(err, out.String())
	}
	state, err := inspect(base)
	if err != nil {
		t.Fatal(err)
	}
	state.Version = "9999.0.0"
	data, _ := json.Marshal(state)
	write(t, filepath.Join(base, receipt), string(data))
	refuse(t, dir, "upgrade")
	refuse(t, dir, "upgrade", "--dry-run", "--json")
	refuse(t, dir, "install")
	if !atLeast("1.10.0", "1.9.2") || atLeast("3.2.6", "3.2.7") || atLeast("3.2.7rc1", "3.2.7") {
		t.Fatal("invalid version order")
	}
}

func TestDoctorDiscovery(t *testing.T) {
	home := t.TempDir()
	dir := t.TempDir()
	t.Setenv("VIBE_HOME", home)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("VIBE_ENABLED_PLUGINS", "")
	t.Setenv("VIBE_DISABLED_PLUGINS", "")
	write(t, filepath.Join(home, "config.d", "off.toml"), "disabled_plugins=['omv']\napi_key='private-key'")
	execute(t, dir, "install", "--mode", "static")
	report := execute(t, dir, "doctor")
	for _, s := range []string{"CLI version unverified", "no saved decision", "disabled_plugins lists omv", "Session loading unverified", "managed files verified"} {
		if !strings.Contains(report, s) {
			t.Fatal(s, report)
		}
	}
	if strings.Contains(report, "private-key") {
		t.Fatal("leaked setting")
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	prefs := filepath.Join(home, "trusted_folders.toml")
	trust, _ := json.Marshal([]string{filepath.Dir(root)})
	write(t, prefs, "trusted = "+string(trust))
	write(t, filepath.Join(dir, ".vibe/config.toml"), "enabled_plugins=['omv']")
	if got := execute(t, dir, "doctor"); !strings.Contains(got, "trust: trusted") || !strings.Contains(got, "enabled_plugins lists omv") {
		t.Fatal(got)
	}
	t.Setenv("VIBE_DISABLED_PLUGINS", `["omv"]`)
	if got := execute(t, dir, "doctor"); !strings.Contains(got, "disabled_plugins lists omv (environment)") {
		t.Fatal(got)
	}
	deny, _ := json.Marshal([]string{root})
	write(t, prefs, "trusted = "+string(trust)+"\nuntrusted = "+string(deny))
	if got := execute(t, dir, "doctor"); !strings.Contains(got, "trust: untrusted") {
		t.Fatal(got)
	}
	write(t, prefs, "[private-raw")
	if got := execute(t, dir, "doctor"); strings.Contains(got, "private-raw") || !strings.Contains(got, "trust: unknown") {
		t.Fatal(got)
	}
}

func TestDoctorVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	path := filepath.Join(dir, "vibe")
	for value, want := range map[string]string{"vibe 3.2.6": "below the minimum", "vibe 3.2.10": "meets the minimum", "private-text": "could not verify"} {
		write(t, path, "#!/bin/sh\n[ \"$1\" = --version ] || exit 1\necho '"+value+"'\n")
		if err := os.Chmod(path, 0700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		checkVibe(&out)
		if !strings.Contains(out.String(), want) || strings.Contains(out.String(), "private-text") {
			t.Fatal(out.String())
		}
	}
}

func TestShortcutHook(t *testing.T) {
	for _, prompt := range []string{"/omv task", `<skill_content name="omv">`, "/omvX", "/omv/", "plain"} {
		event := turn{InputKind: "user", Prompt: prompt, Agent: "default"}
		want := prompt == "/omv task" || strings.HasPrefix(prompt, "<")
		if (event.role(true) == "omv") != want || event.role(false) != "" || event.explicitSwarm() {
			t.Fatal(prompt)
		}
	}
}
