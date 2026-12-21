//go:build packs

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestOptionalPacks(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".vibe")
	outside := filepath.Join(base, "skills/tdd/SKILL.md")
	write(t, outside, "my own TDD")
	execute(t, dir, "install", "--model", "oracle=local")
	pstack := filepath.Join(base, plugin, "skills/pstack-tdd/SKILL.md")
	matt := filepath.Join(base, plugin, "skills/matt-tdd/SKILL.md")
	ponytail := filepath.Join(base, plugin, "skills/ponytail/SKILL.md")
	missing(t, pstack)
	execute(t, dir, "install", "--with", "pstack,matt,pstack")
	for _, p := range []string{pstack, matt} {
		if !strings.Contains(read(t, p), "disable-model-invocation: true") {
			t.Fatal(p)
		}
	}
	missing(t, ponytail)
	execute(t, dir, "install", "--with", "all")
	execute(t, dir, "install", "--model", "fixer=small")
	status := execute(t, dir, "doctor")
	if strings.Count(strings.Split(status, "Try ")[0], "/omv:") != 12 || !strings.Contains(status, "matt, ponytail, pstack") || !strings.Contains(status, "oracle = local") {
		t.Fatal(status)
	}
	read(t, ponytail)
	for _, key := range availablePacks {
		if !strings.Contains(read(t, filepath.Join(base, plugin, "licenses", key+".txt")), "MIT License") {
			t.Fatal(key)
		}
	}
	execute(t, dir, "install", "--with", "ponytail")
	missing(t, matt)
	missing(t, pstack)
	read(t, ponytail)
	execute(t, dir, "install", "--with", "none")
	missing(t, ponytail)
	execute(t, dir, "doctor")
	execute(t, dir, "uninstall")
	if read(t, outside) != "my own TDD" {
		t.Fatal("foreign skill touched")
	}
}

func TestPacksRefuseBadInput(t *testing.T) {
	dir := t.TempDir()
	for _, arg := range []string{"", "../matt", "pstack,", "matt,unknown", "none,matt", "all,ponytail"} {
		refuse(t, dir, "install", "--with", arg)
	}
	refuse(t, dir, "install", "--with", "pstack", "--with", "matt")
	missing(t, filepath.Join(dir, ".vibe"))
	execute(t, dir, "install", "--with", "all", "--plugin-only")
	base := filepath.Join(dir, ".vibe")
	missing(t, filepath.Join(base, primary))
	file := filepath.Join(base, plugin, "skills/matt-tdd/design.md")
	write(t, file, "custom")
	refuse(t, dir, "install", "--with", "none")
	refuse(t, dir, "uninstall")
	if read(t, file) != "custom" {
		t.Fatal("changed pack lost")
	}
}
