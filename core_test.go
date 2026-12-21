//go:build !packs

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandaloneCore(t *testing.T) {
	dir := t.TempDir()
	for _, pack := range []string{"all", "pstack", "matt", "ponytail"} {
		refuse(t, dir, "install", "--with", pack)
	}
	missing(t, filepath.Join(dir, ".vibe"))
	execute(t, dir, "install")
	out := execute(t, dir, "doctor")
	if strings.Count(strings.Split(out, "Try ")[0], "/omv:") != 4 || !strings.Contains(out, "Installed commands: /omv:auto ") {
		t.Fatal(out)
	}
	files, err := render(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range files {
		for _, term := range []string{"pstack", "pocock", "ponytail", "matt-"} {
			if strings.Contains(strings.ToLower(string(data)), term) {
				t.Errorf("foreign reference %s in %s", term, path)
			}
		}
	}
}

func TestCoreUpgradeProtectsPacks(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	files, err := render(false, aliases{"oracle": "local"})
	if err != nil {
		t.Fatal(err)
	}
	extra := plugin + "/skills/optional/SKILL.md"
	files[extra] = []byte("existing")
	prev := record(files, false, aliases{"oracle": "local"})
	prev.Packs = []string{"optional"}
	prev.Version = "1.3.0"
	for name, b := range files {
		write(t, filepath.Join(base, name), string(b))
	}
	data, err := json.Marshal(prev)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(base, receipt), string(data))
	refuse(t, dir, "install")
	if read(t, filepath.Join(base, extra)) != "existing" {
		t.Fatal("implicit removal")
	}
	execute(t, dir, "install", "--with", "none")
	missing(t, filepath.Join(base, extra))
	if out := execute(t, dir, "doctor"); !strings.Contains(out, "oracle = local") {
		t.Fatal(out)
	}
}
