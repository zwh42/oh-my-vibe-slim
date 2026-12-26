package main

import (
	"context"
	"encoding/json"
	"fmt"
	goversion "go/version"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var releaseNumber = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func atLeast(actual, minimum string) bool {
	return releaseNumber.MatchString(actual) && releaseNumber.MatchString(minimum) &&
		goversion.Compare("go"+actual, "go"+minimum) >= 0
}

// Never print raw output from a wrapper or start an interactive session.
func checkVibe(out io.Writer) {
	path, err := exec.LookPath("vibe")
	if err != nil || !filepath.IsAbs(path) {
		fmt.Fprintln(out, "Warning: vibe not found on PATH. CLI version unverified.")
		return
	}
	fmt.Fprintf(out, "Vibe executable: %s\n", path)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.WaitDelay = time.Second
	var output strings.Builder
	cmd.Stdout = &limitedOutput{&output, 1024}
	if err := cmd.Run(); err == nil {
		fields := strings.Fields(output.String())
		if len(fields) == 2 && (fields[0] == "vibe" || fields[0] == "mistral-vibe") && releaseNumber.MatchString(fields[1]) {
			if atLeast(fields[1], minVibeVersion) {
				fmt.Fprintf(out, "Vibe %s meets the minimum version.\n", fields[1])
			} else {
				fmt.Fprintf(out, "Warning: Vibe %s is below the minimum %s.\n", fields[1], minVibeVersion)
			}
			return
		}
	}
	fmt.Fprintln(out, "Warning: could not verify vibe --version. Check the executable in your launch shell.")
}

type limitedOutput struct {
	dst  io.Writer
	left int
}

func (w *limitedOutput) Write(p []byte) (int, error) {
	if len(p) > w.left {
		return 0, io.ErrShortWrite
	}
	w.left -= len(p)
	return w.dst.Write(p)
}

// Only persisted decisions are observable. Vibe may add a session grant.
func projectTrust(home, project string) string {
	var prefs struct{ Trusted, Untrusted []string }
	if home == "" || readLocalTOML(filepath.Join(home, "trusted_folders.toml"), &prefs) != nil {
		return "unknown (cannot read trusted_folders.toml)"
	}
	dir, err := filepath.EvalSymlinks(project)
	if err != nil {
		return "unknown (cannot resolve project)"
	}
	if scratch, err := filepath.EvalSymlinks(filepath.Join(home, "scratch")); err == nil {
		if rel, err := filepath.Rel(scratch, dir); err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return "untrusted (Vibe scratch)"
		}
	}
	for {
		if slices.Contains(prefs.Trusted, dir) {
			return "trusted"
		}
		if slices.Contains(prefs.Untrusted, dir) {
			return "untrusted"
		}
		if dir == filepath.Dir(dir) {
			return "no saved decision"
		}
		dir = filepath.Dir(dir)
	}
}

type switches struct {
	Enabled        []string `toml:"enabled_plugins" json:"enabled_plugins"`
	Disabled       []string `toml:"disabled_plugins" json:"disabled_plugins"`
	DisabledSkills []string `toml:"disabled_skills" json:"disabled_skills"`
	EnabledSkills  []string `toml:"enabled_skills" json:"enabled_skills"`
}

func reportSwitches(out io.Writer, home, project string) {
	var state, source string
	apply := func(s switches, layer string) {
		if slices.Contains(s.Disabled, "omv") {
			state, source = "disabled_plugins", layer
		} else if slices.Contains(s.Enabled, "omv") {
			state, source = "enabled_plugins", layer
		}
		if len(s.DisabledSkills)+len(s.EnabledSkills) > 0 {
			fmt.Fprintf(out, "Note: skill filters in %s can affect slash commands. Check enabled_skills and disabled_skills.\n", layer)
		}
	}
	paths, err := userConfigPaths(home)
	if err != nil {
		fmt.Fprintln(out, "Warning: cannot list config.d.")
	}
	if project != "" {
		paths = append(paths, filepath.Join(project, "config.toml"))
	}
	for _, path := range paths {
		var cfg switches
		if readLocalTOML(path, &cfg) != nil {
			fmt.Fprintf(out, "Warning: cannot check plugin settings in %s.\n", path)
			continue
		}
		apply(cfg, path)
	}
	var env switches
	for name, list := range map[string]*[]string{
		"VIBE_ENABLED_PLUGINS":  &env.Enabled,
		"VIBE_DISABLED_PLUGINS": &env.Disabled,
		"VIBE_DISABLED_SKILLS":  &env.DisabledSkills,
		"VIBE_ENABLED_SKILLS":   &env.EnabledSkills,
	} {
		if raw := os.Getenv(name); raw != "" && json.Unmarshal([]byte(raw), list) != nil {
			fmt.Fprintf(out, "Warning: cannot interpret %s.\n", name)
		}
	}
	apply(env, "environment")
	switch state {
	case "disabled_plugins":
		fmt.Fprintf(out, "Warning: disabled_plugins lists omv (%s). Check /plugins before using the shortcut.\n", source)
	case "enabled_plugins":
		fmt.Fprintf(out, "Local settings: enabled_plugins lists omv (%s).\n", source)
	default:
		fmt.Fprintln(out, "No explicit omv switch found in the checked settings.")
	}
	fmt.Fprintln(out, "Discovery estimate only. Admin policy, additional paths and live session state are unverified.")
}

func reportDiscovery(out io.Writer, base string, user bool, prev *installation) {
	home := vibeHome()
	scope := "project"
	if user {
		scope = "user"
	}
	fmt.Fprintf(out, "Scope: %s | Vibe home: %s\n", scope, home)
	if prev != nil && prev.Delivery == skillOnly {
		fmt.Fprintf(out, "Standalone skill: %s. Discovery and invocation unverified.\n", filepath.Join(base, location(shortcut, prev.Disabled), "SKILL.md"))
		return
	}
	fmt.Fprintf(out, "Plugin manifest: %s\n", filepath.Join(base, location(plugin, prev != nil && prev.Disabled), "plugin.json"))
	if prev == nil {
		fmt.Fprintln(out, "No receipt here. Compare the installer and launch accounts, HOME, VIBE_HOME and target scope.")
		return
	}
	if prev.Disabled {
		return
	}
	if prev.HarnessConfig != "" {
		fmt.Fprintln(out, "Custom harness. Verify plugin discovery and pre_agent with omv probe --harness EXECUTABLE. Vibe trust and switches may differ.")
		if filepath.IsAbs(prev.HarnessConfig) {
			var cfg switches
			if readConfig(prev.HarnessConfig, &cfg, true) == nil && slices.Contains(cfg.Disabled, "omv") {
				fmt.Fprintln(out, "Warning: disabled_plugins lists omv in the harness configuration.")
			}
		}
		return
	}
	checkVibe(out)
	project := ""
	if user {
		fmt.Fprintln(out, "User plugin discovery does not require project trust.")
		if cwd, err := os.Getwd(); err == nil && filepath.Join(cwd, ".vibe") != base && projectTrust(home, cwd) == "trusted" {
			project = filepath.Join(cwd, ".vibe")
		}
	} else {
		root := filepath.Dir(base)
		decision := projectTrust(home, root)
		fmt.Fprintf(out, "Saved project trust: %s. Start Vibe in %s.\n", decision, root)
		if decision == "trusted" {
			project = base
		} else {
			fmt.Fprintln(out, "Warning: project plugins require a trusted working directory. Review trust in Vibe.")
		}
	}
	if project != "" && user {
		if _, err := os.Lstat(filepath.Join(project, shortcutFile)); err == nil {
			fmt.Fprintln(out, "Warning: a project skill may shadow the user shortcut /omv.")
		}
	}
	reportSwitches(out, home, project)
	checkAgentsMdSize(out, base, user)
	checkWatchdogFile(out, base, user)
}

func checkAgentsMdSize(out io.Writer, base string, user bool) {
	if user {
		return
	}
	path := filepath.Join(filepath.Dir(base), "AGENTS.md")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 8192 {
		return
	}
	fmt.Fprintf(out, "Tip: %s is %d bytes; Vibe injects AGENTS.md into subagents too. Keep hard rules short, move review-only priorities to WATCHDOG.md (or .vibe/omv-watchdog.md), and move reference docs to skills/ or docs/.\n", path, info.Size())
}

func checkWatchdogFile(out io.Writer, base string, user bool) {
	if user {
		return
	}
	rel, _, size, ok := findWatchdog(filepath.Dir(base))
	if !ok {
		return
	}
	if size > watchdogWarnSizeBytes {
		fmt.Fprintf(out, "Warning: %s is %d bytes (>%d); keep review priorities concise because OMV clips excerpts injected into oracle briefs.\n", rel, size, watchdogWarnSizeBytes)
		return
	}
	fmt.Fprintf(out, "Watchdog review priorities: %s (%d bytes, loaded on demand for review/oracle only).\n", rel, size)
}
