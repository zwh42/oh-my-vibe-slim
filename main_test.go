package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func execute(t *testing.T, dir, cmd string, options ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(append([]string{cmd, "--project", dir}, options...), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func refuse(t *testing.T, dir, cmd string, options ...string) {
	t.Helper()
	if err := run(append([]string{cmd, "--project", dir}, options...), io.Discard); err == nil {
		t.Fatalf("expected %s %v to fail", cmd, options)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func missing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be absent, got %v", path, err)
	}
}

func TestLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "项目 with spaces")
	base := filepath.Join(dir, ".vibe")
	unrelated := []string{"config.toml", "agents/personal.toml", "plugins/example/plugin.json", "skills/myskill/SKILL.md"}
	for _, p := range unrelated {
		write(t, filepath.Join(base, p), "user-data")
	}
	execute(t, dir, "install", "--mode", "static")
	execute(t, dir, "doctor")
	want, err := render(false, nil)
	if err != nil || len(want) != 10 {
		t.Fatal(err, len(want))
	}
	for name, expected := range want {
		if read(t, filepath.Join(base, name)) != string(expected) {
			t.Errorf("payload differs: %s", name)
		}
	}
	if !strings.Contains(execute(t, dir, "install"), "Already installed") {
		t.Fatal("not idempotent")
	}
	execute(t, dir, "uninstall", "--dry-run")
	execute(t, dir, "doctor")
	execute(t, dir, "uninstall")
	for _, name := range record(want, false, nil).roots() {
		missing(t, filepath.Join(base, name))
	}
	for _, p := range unrelated {
		if read(t, filepath.Join(base, p)) != "user-data" {
			t.Fatal(p)
		}
	}
	refuse(t, dir, "uninstall")
}

func TestNoWrites(t *testing.T) {
	dir := t.TempDir()
	execute(t, dir, "install", "--dry-run")
	refuse(t, dir, "doctor")
	refuse(t, dir, "install", "--user")
	refuse(t, dir, "install", "--model", "nonexistent=x")
	refuse(t, dir, "install", "--model", "fixer=abc\nmalformed")
	refuse(t, dir, "install", "--force")
	refuse(t, dir, "uninstall")
	missing(t, filepath.Join(dir, ".vibe"))
}

func TestUserHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "custom-vibe")
	t.Setenv("VIBE_HOME", home)
	for _, cmd := range []string{"install", "doctor", "uninstall"} {
		if err := run([]string{cmd, "--user"}, io.Discard); err != nil {
			t.Fatal(err)
		}
		if cmd == "install" {
			read(t, filepath.Join(home, primary))
		}
	}
	missing(t, filepath.Join(home, receipt))
}

func TestModels(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	execute(t, dir, "install", "--model", "oracle=review/v2", "--model", "omv=lead", "--model", `fixer=a"b`)
	execute(t, dir, "install")
	if !strings.Contains(read(t, filepath.Join(base, roleFiles["fixer"])), `active_model = "a\"b"`) {
		t.Fatal("unsafe escaping")
	}
	execute(t, dir, "install", "--model", "omv=", "--model", "oracle=new")
	execute(t, dir, "doctor")
	s, err := inspect(base)
	if err != nil || s.Models["omv"] != "" || s.Models["oracle"] != "new" || s.Models["fixer"] != `a"b` {
		t.Fatal(s, err)
	}
}

func TestPluginOnly(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".vibe", primary)
	write(t, file, "mine")
	refuse(t, dir, "install")
	execute(t, dir, "install", "--plugin-only")
	refuse(t, dir, "install", "--model", "omv=x")
	execute(t, dir, "install", "--model", "oracle=x")
	execute(t, dir, "uninstall")
	if read(t, file) != "mine" {
		t.Fatal("overwritten")
	}
}

func TestConflicts(t *testing.T) {
	for _, name := range []string{plugin + "/plugin.json", primary, receipt, ".omv-slim.lock/held"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, ".vibe", name)
			write(t, p, "mine")
			refuse(t, dir, "install")
			if read(t, p) != "mine" {
				t.Fatal("foreign file overwritten")
			}
		})
	}
}

func TestTampering(t *testing.T) {
	for _, name := range []string{plugin + "/plugin.json", primary, receipt, plugin + "/extra.txt", shortcutFile, "missing"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			execute(t, dir, "install")
			base := filepath.Join(dir, ".vibe")
			if name == "missing" {
				if err := os.Remove(filepath.Join(base, primary)); err != nil {
					t.Fatal(err)
				}
			} else {
				write(t, filepath.Join(base, name), "changed")
			}
			for _, cmd := range []string{"doctor", "uninstall", "install", "upgrade"} {
				refuse(t, dir, cmd)
			}
			if name != "missing" && read(t, filepath.Join(base, name)) != "changed" {
				t.Fatal("change lost")
			}
		})
	}
}

func TestSymlinks(t *testing.T) {
	for _, p := range []string{"", "plugins", "agents", plugin, primary} {
		t.Run("link-"+p, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, ".vibe", p)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			other := t.TempDir()
			if err := os.Symlink(other, path); err != nil {
				t.Skip(err)
			}
			refuse(t, dir, "install")
			if entries, err := os.ReadDir(other); err != nil || len(entries) > 0 {
				t.Fatal("escaped target")
			}
		})
	}
}

func TestRollback(t *testing.T) {
	for fail := 1; fail <= 10; fail++ {
		dir := t.TempDir()
		execute(t, dir, "install")
		base := filepath.Join(dir, ".vibe")
		files, _ := render(false, aliases{"omv": "other"})
		addShortcut(files)
		files[receipt] = []byte("staged")
		calls := 0
		err := replace(base, record(files, false, nil), files, func(from, to string) error {
			calls++
			if calls == fail {
				return errors.New("simulated I/O failure")
			}
			return os.Rename(from, to)
		})
		if err == nil {
			t.Fatal("expected injected error")
		}
		execute(t, dir, "doctor")
		if strings.Contains(read(t, filepath.Join(base, primary)), "active_model") {
			t.Fatal("unexpected new model")
		}
		if m, _ := filepath.Glob(filepath.Join(base, ".omv-stage-*")); len(m) > 0 {
			t.Fatal(m)
		}
	}
}

func TestToggleLifecycle(t *testing.T) {
	for _, options := range [][]string{{"--mode", "static"}, {"--plugin-only"}, {"--model", "oracle=review", "--context", "64k"}} {
		dir := t.TempDir()
		base := filepath.Join(dir, ".vibe")
		execute(t, dir, "install", options...)
		original := read(t, filepath.Join(base, receipt))
		execute(t, dir, "disable", "--dry-run")
		execute(t, dir, "doctor")
		execute(t, dir, "disable")
		execute(t, dir, "disable")
		missing(t, filepath.Join(base, primary))
		missing(t, filepath.Join(base, plugin))
		refuse(t, dir, "install")
		execute(t, dir, "enable", "--dry-run")
		if !strings.Contains(execute(t, dir, "doctor"), "disabled") {
			t.Fatal("not paused")
		}
		execute(t, dir, "enable")
		execute(t, dir, "enable")
		execute(t, dir, "doctor")
		if read(t, filepath.Join(base, receipt)) != original {
			t.Fatal("changes after toggle")
		}
		execute(t, dir, "install", "--context", "128k")
		execute(t, dir, "disable")
		execute(t, dir, "uninstall", "--dry-run")
		execute(t, dir, "doctor")
		execute(t, dir, "uninstall")
		missing(t, base)
	}
}

func TestTogglePreservesForeignData(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	if err := os.MkdirAll(filepath.Join(base, "plugins"), 0700); err != nil {
		t.Fatal(err)
	}
	execute(t, dir, "install", "--mode", "static")
	hidden := filepath.Join(base, location(primary, true))
	write(t, hidden, "mine")
	refuse(t, dir, "disable")
	if read(t, hidden) != "mine" {
		t.Fatal("overwritten")
	}
	if err := os.Remove(hidden); err != nil {
		t.Fatal(err)
	}
	execute(t, dir, "disable")
	original := read(t, hidden)
	write(t, hidden, "modified")
	refuse(t, dir, "enable")
	refuse(t, dir, "uninstall")
	write(t, hidden, original)
	active := filepath.Join(base, primary)
	write(t, active, "new user agent")
	refuse(t, dir, "enable")
	execute(t, dir, "uninstall")
	if read(t, active) != "new user agent" {
		t.Fatal("overwritten")
	}
	if entries, err := os.ReadDir(filepath.Join(base, "plugins")); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	missing(t, hidden)
	missing(t, filepath.Join(base, location(plugin, true)))
	missing(t, filepath.Join(base, receipt))
}

func TestToggleRollback(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	execute(t, dir, "install", "--mode", "static")
	for _, cmd := range []string{"disable", "enable"} {
		before, err := inspect(base)
		if err != nil {
			t.Fatal(err)
		}
		for fail := 1; fail <= len(before.roots())+1; fail++ {
			n := 0
			err := toggle(base, before, func(from, to string) error {
				n++
				if n == fail {
					return errors.New("simulated rename failure")
				}
				return os.Rename(from, to)
			})
			if err == nil {
				t.Fatal("missing failure")
			}
			current, err := inspect(base)
			if err != nil || current.Disabled != before.Disabled {
				t.Fatal(current, err)
			}
		}
		execute(t, dir, cmd)
	}
	execute(t, dir, "uninstall")
	missing(t, base)
}

func TestSeparateScopes(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(t.TempDir(), "user")
	t.Setenv("VIBE_HOME", home)
	t.Chdir(dir)
	if err := run([]string{"install", "--user"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	execute(t, dir, "install")
	if !strings.Contains(execute(t, dir, "disable"), "user scope") {
		t.Fatal("missing shadow warning")
	}
	if err := run([]string{"doctor", "--user"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	execute(t, dir, "uninstall")
	missing(t, filepath.Join(dir, ".vibe"))
	if err := run([]string{"uninstall", "--user"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	missing(t, home)
}
