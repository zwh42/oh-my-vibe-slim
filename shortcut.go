package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

const (
	shortcut     = "skills/omv"
	shortcutFile = shortcut + "/SKILL.md"
)

// Plugin skills are always namespaced. Generate a regular manual skill
// from the same template before applying the installation's budget.
func addShortcut(files map[string][]byte) {
	files[shortcutFile] = bytes.Replace(files[plugin+"/skills/auto/SKILL.md"], []byte("\nname: auto\n"), []byte("\nname: omv\n"), 1)
}

// Many users share skills via symlinks. Never write through a shared parent,
// and never require owning it to manage an installation without a shortcut.
func checkSkillsDir(base string) error {
	name := filepath.Join(base, "skills")
	st, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return fmt.Errorf("expected a real skills directory, refusing %s", name)
	}
	return nil
}
