package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func skillStatus(out io.Writer) error {
	fmt.Fprintln(out, "Use the standalone omv skill via the host's skill invocation. No plugin, hooks or subagents required. Fresh-session discovery and model behavior unverified.")
	return nil
}

func pluginCommands(files map[string][]byte) []string {
	var commands []string
	for path := range files {
		if name, ok := strings.CutPrefix(path, plugin+"/skills/"); ok && strings.HasSuffix(name, "/SKILL.md") {
			commands = append(commands, "/omv:"+strings.TrimSuffix(name, "/SKILL.md"))
		}
	}
	slices.Sort(commands)
	return commands
}

func entryPoints(files map[string][]byte) []string {
	if files[plugin+"/plugin.json"] == nil {
		return []string{"omv"}
	}
	commands := pluginCommands(files)
	if files[shortcutFile] != nil {
		commands = append(commands, "/omv")
	}
	return commands
}

// Inline routing handles hosts that expose only SKILL.md. Ship the detailed
// workflows beside it for hosts that can read relative supporting files.
func standaloneFiles(src map[string][]byte) map[string][]byte {
	auto := string(src[shortcutFile])
	auto = strings.Replace(auto, "disable-model-invocation: true\n", "", 1)
	auto = strings.Replace(auto, "First load just the matching skill once unless already present. If unavailable, work inline.", "One model. Work inline. Open a playbook only if blocked. For named files use read_file directly. No shell for plan/review unless requested. For one-shot tasks omit OMV_NOTE.", 1)
	files := map[string][]byte{}
	for _, name := range []string{"plan", "review", "deepwork"} {
		rel := "playbooks/" + name + ".md"
		auto = strings.ReplaceAll(auto, "omv:"+name, rel)
		_, body, _ := strings.Cut(string(src[plugin+"/skills/"+name+"/SKILL.md"]), "\n---\n")
		// Delegation is an optional, separate sentence on plugin hosts.
		var lines []string
		for _, s := range strings.Split(body, "\n") {
			if !strings.HasPrefix(s, "Optional delegation:") {
				lines = append(lines, s)
			}
		}
		files[shortcut+"/"+rel] = []byte(strings.Join(lines, "\n"))
	}
	files[shortcutFile] = []byte(auto)
	return files
}
