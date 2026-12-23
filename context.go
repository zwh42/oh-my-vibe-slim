package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const fallbackSource = "unknown, fallback"

type windows map[string]int

func (w windows) set(input string) error {
	role, value, ok := strings.Cut(strings.ToLower(input), "=")
	if !ok {
		if role == "auto" {
			for r := range roleFiles {
				w[r] = 0
			}
			return nil
		}
		role, value = "omv", role
	}
	if roleFiles[role] == "" {
		return errors.New("unknown context role")
	}
	if value == "auto" {
		w[role] = 0
		return nil
	}
	n := parseWindow(value)
	if n < 16000 {
		return errors.New("expected [ROLE=]auto or a window from 16k to 100m, e.g. 256k")
	}
	w[role] = n
	return nil
}

func parseWindow(value string) int {
	scale := 1
	if strings.HasSuffix(value, "k") {
		scale = 1000
	} else if strings.HasSuffix(value, "m") {
		scale = 1000000
	}
	if scale != 1 {
		value = value[:len(value)-1]
	}
	n, err := strconv.ParseUint(value, 10, 32)
	if err != nil || n*uint64(scale) > 100000000 {
		return 0
	}
	return int(n) * scale
}

type budget struct {
	tier                  string
	readers, brief, reply int
}

func profile(n int) budget {
	switch {
	case n >= 1000000:
		return budget{"1M+", 4, 6144, 2048}
	case n >= 512000:
		return budget{"512K", 3, 4096, 1536}
	case n >= 256000:
		return budget{"256K", 2, 2048, 1024}
	case n >= 200000:
		return budget{"200K", 1, 1024, 512}
	case n >= 128000:
		return budget{"128K", 1, 1024, 512}
	default:
		return budget{"<128K", 1, 512, 320}
	}
}

type roleBudget struct {
	alias, source string
	window        int
	budget
}

// Only versioned Mistral IDs with known windows in the minimum supported CLI.
// Dynamic defaults, remote catalogs and custom endpoints require local facts.
func knownWindow(alias string, m modelSettings) int {
	if m.provider != "" && m.provider != "mistral" {
		return 0
	}
	if m.name != "" {
		alias = m.name
	}
	switch alias {
	case "mistral-large-4-0", "mistral-large-4":
		return 1048576
	case "mistral-medium-3-5", "mistral-medium-3.5", "mistral-medium-2604", "mistral-large-2512":
		return 262144
	}
	return 0
}

func lookupModel(c vibeSettings, alias string) modelSettings {
	m := c.models[alias]
	if m.window > 0 || alias == "" {
		return m
	}
	for _, candidate := range c.models {
		if candidate.name == alias && candidate.window > 0 && (m.window == 0 || candidate.window < m.window) {
			m = candidate
		}
	}
	return m
}

func resolve(c vibeSettings, models aliases, manual windows) map[string]roleBudget {
	resolved := map[string]roleBudget{}
	for _, r := range []string{"omv", "fixer", "oracle"} {
		parent := resolved["omv"]
		alias := models[r]
		if alias == "" {
			alias = c.active
			if r != "omv" {
				alias = parent.alias
			}
		}
		m := lookupModel(c, alias)
		n, source := m.window, "config"
		if c.window > 0 && (n == 0 || c.window < n) {
			n = c.window
		}
		if n == 0 && !c.harness {
			n, source = knownWindow(alias, m), "Vibe "+minVibeVersion
		}
		if manual[r] > 0 {
			if n > 0 && n < manual[r] {
				source = "capped by config"
			} else {
				n, source = manual[r], "manual"
			}
		} else if r != "omv" && alias == parent.alias {
			n, source = parent.window, "inherited"
		}
		if n == 0 {
			n, source = 128000, fallbackSource
		}
		// A larger worker cannot increase the parent's transfer budget.
		b := profile(n)
		if r != "omv" {
			b.brief = min(b.brief, parent.brief)
			b.reply = min(b.reply, parent.reply)
		}
		resolved[r] = roleBudget{alias, source, n, b}
	}
	return resolved
}

// Vibe merges these rows by alias. A global threshold would also be applied
// to unrelated models and could exceed a smaller specialist's entire window.
func thresholds(c vibeSettings, roles map[string]roleBudget, models aliases, user, only bool) map[string]int {
	values := map[string]int{}
	if only || c.hasThreshold {
		return values
	}
	explicit := slices.Collect(maps.Values(models))
	for _, b := range roles {
		m := c.models[b.alias]
		if m.hasThreshold || m.window < 16000 || m.name == "" || m.provider == "" || m.provider == "mistral" {
			continue
		}
		// Never publish a private, implicitly selected home alias in a project.
		if !user && !slices.Contains(explicit, b.alias) && !c.projectAliases[b.alias] {
			continue
		}
		// Vibe validates the lower bound against the actual model even
		// if the user requested a much smaller working budget.
		floor := max(10000, min(50000, m.window/2))
		n := max(floor, min(640000, b.window)*5/8)
		if v := values[b.alias]; v == 0 || n < v {
			values[b.alias] = n
		}
	}
	return values
}

func budgetLine(role string, roles map[string]roleBudget) string {
	if role == "inspect" {
		b := roles["omv"]
		return fmt.Sprintf("OMV budget (%s tier). Work locally. Read line ranges; aim for %d tokens per finding.", b.tier, b.reply)
	}
	b := roles[role]
	if role != "omv" {
		return fmt.Sprintf("OMV budget (%s tier). Read line ranges; reply within %d tokens with blockers, evidence and IDs.", b.tier, b.reply)
	}
	line := fmt.Sprintf("OMV budget (%s tier). Concurrent readers at most %d. Target %d tokens per brief, %d per result.", b.tier, b.readers, b.brief, b.reply)
	for _, r := range []string{"fixer", "oracle"} {
		child := roles[r]
		if child.brief < b.brief || child.reply < b.reply {
			line += fmt.Sprintf(" For omv:%s use %d/%d.", r, child.brief, child.reply)
		}
	}
	return line + " Work sequentially by default. Read line ranges; keep logs short."
}

// Local/custom models around 200K often degrade well before the full window.
// Recommend a conservative Vibe auto_compact_threshold without modifying config.toml.
func compactRecommendation(c vibeSettings, roles map[string]roleBudget, mode string) int {
	if c.harness || mode != "auto" || c.hasThreshold {
		return 0
	}
	b := roles["omv"]
	m := c.models[b.alias]
	if m.hasThreshold || m.provider == "" || m.provider == "mistral" || b.window < 32000 || b.window > 262144 {
		return 0
	}
	return min(100000, max(48000, b.window/2))
}

func configure(files map[string][]byte, base string, user, only bool, models aliases, manual windows, byteLimit int, mode, harness string, out io.Writer, preview *installPlan) error {
	standalone := files[plugin+"/plugin.json"] == nil
	if standalone {
		models = nil
	}
	c, err := loadSettings(base, user, harness)
	if harness != "" {
		fmt.Fprintf(out, "Harness context source: %s. Host discovery and live usage unverified.\n", harness)
	}
	if preview != nil {
		preview.SettingsError = err != nil
	}
	if err != nil {
		fmt.Fprintln(out, "Warning: settings unreadable. Using manual or fallback budgets. Confirm the actual window before use.")
		c = vibeSettings{harness: harness != ""}
	}
	roles := resolve(c, models, manual)
	if standalone {
		roles["fixer"], roles["oracle"] = roles["omv"], roles["omv"]
	}
	if byteLimit > 0 {
		fmt.Fprintf(out, "Additional UTF-8 limit per excerpt, brief or result: %d bytes.\n", byteLimit)
	}
	native := thresholds(c, roles, models, user, standalone || only || mode == "auto" || harness != "")
	if standalone && mode == "auto" {
		fmt.Fprintln(out, "Mode auto. Use current host-visible usage when available. Otherwise usage is unknown.")
	} else if mode == "auto" {
		fmt.Fprintln(out, "Mode auto. Base budgets below. Live adjustment requires host session data and pre_agent.")
	} else {
		fmt.Fprintln(out, "Mode static. Budgets are fixed at installation.")
	}
	if tip := compactRecommendation(c, roles, mode); tip > 0 && !standalone {
		if preview != nil {
			preview.CompactTip = tip
		}
		fmt.Fprintf(out, "Tip: local model has no auto_compact_threshold; consider setting auto_compact_threshold = %d in Vibe config.toml for smaller models.\n", tip)
	}
	for _, r := range []string{"omv", "fixer", "oracle"} {
		if standalone && r != "omv" {
			continue
		}
		b := roles[r]
		if preview != nil {
			readers := 0
			if r == "omv" {
				readers = b.readers
			}
			preview.Roles[r] = windowPreview{Readers: readers,
				Tokens: b.window, Tier: b.tier, Source: b.source,
				Unknown: b.source == fallbackSource, Brief: b.brief, Reply: b.reply,
			}
		}
		compact := "Vibe"
		if standalone || harness != "" {
			compact = "host"
		}
		if n := native[b.alias]; n != 0 {
			compact = strconv.Itoa(n)
		}
		fmt.Fprintf(out, "Context %s = %d (%s), tier %s, brief/result %d/%d, compact %s", r, b.window, b.source, b.tier, b.brief, b.reply, compact)
		if r == "omv" {
			fmt.Fprintf(out, ", readers %d", b.readers)
		}
		fmt.Fprintln(out)
	}
	// A primary-agent session can start without a slash command. Reuse the
	// auto selector rather than maintaining another list of task strategies.
	if mode == "auto" && files[primary] != nil {
		auto := string(files[plugin+"/skills/auto/SKILL.md"])
		_, selector, ok := strings.Cut(auto, "Choose a playbook by outcome.")
		block, _, end := strings.Cut(selector, "\n\n")
		agent, rest, found := strings.Cut(string(files[primary]), "Routing (load a missing skill once):")
		_, tail, routed := strings.Cut(rest, "\n- One coordinator")
		if !ok || !end || !found || !routed {
			return errors.New("missing auto playbook selector")
		}
		files[primary] = []byte(agent + "Choose a playbook by outcome." + block + "\n- One coordinator" + tail)
	}
	fallback := resolve(vibeSettings{}, nil, nil)
	// Hook context can be omitted during compaction. Keep a smaller manual
	// ceiling in the installed text even when the hook never reaches the model.
	caps := windows{}
	for r, limit := range manual {
		caps[r] = min(limit, 128000)
	}
	if harness != "" {
		for role, b := range roles {
			caps[role] = min(b.window, 128000)
		}
	}
	safe := resolve(vibeSettings{harness: harness != ""}, models, caps)
	for path, data := range files {
		if path == plugin+"/plugin.json" {
			continue
		}
		role := "omv"
		if path == inspector {
			role = "inspect"
		}
		if path == roleFiles["fixer"] {
			role = "fixer"
		}
		if path == roleFiles["oracle"] {
			role = "oracle"
		}
		before := []byte(budgetLine(role, fallback))
		if bytes.Count(data, before) != 1 {
			return fmt.Errorf("missing budget in %s", path)
		}
		line := budgetLine(role, roles)
		if standalone {
			line = budgetLine("omv", roles)
			line += fmt.Sprintf(" Working window %d tokens (%s).", roles["omv"].window, roles["omv"].source)
		} else if mode == "auto" {
			line = "Use only this turn's OMV budget. If absent, use this fallback. " + budgetLine(role, safe)
			if path == plugin+"/skills/swarm/SKILL.md" {
				line = "Also require a separate confirmation from the OMV context hook on this turn. Without it, do not start Swarm.\n\n" + line
			}
		}
		if mode == "auto" && (role == "omv" || role == "inspect") {
			line += " " + pressureRules
		}
		// Compaction may retain only the beginning and end of a skill.
		if byteLimit > 0 {
			line = fmt.Sprintf("Limit each excerpt, brief and result to %d UTF-8 bytes. ", byteLimit) + line
		}
		files[path] = bytes.Replace(data, before, []byte(line), 1)
	}
	if standalone {
		return nil
	}
	if mode == "auto" {
		p := policy{HarnessConfig: harness, Shortcut: files[shortcutFile] != nil, TextBytes: byteLimit, Models: models, Contexts: manual}
		if !user {
			p.Project = base
		}
		return addRuntime(files, base, p)
	}
	for _, alias := range slices.Sorted(maps.Keys(native)) {
		q, _ := json.Marshal(alias)
		for _, agent := range []string{primary, inspector} {
			files[agent] = fmt.Appendf(files[agent], "\n[[models]]\nalias = %s\nauto_compact_threshold = %d\n", q, native[alias])
		}
	}
	return nil
}
