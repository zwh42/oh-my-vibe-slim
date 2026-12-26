package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	hookPath   = plugin + "/ai.mistral.vibe/hooks.toml"
	policyName = "omv-context.json"
)

type policy struct {
	HarnessConfig string  `json:"harness_config,omitempty"`
	Shortcut      bool    `json:"shortcut,omitempty"`
	TextBytes     int     `json:"context_bytes,omitempty"`
	Project       string  `json:"project,omitempty"`
	Models        aliases `json:"models"`
	Contexts      windows `json:"contexts"`
}

func runtimePath() string {
	if runtime.GOOS == "windows" {
		return plugin + "/omv-runtime.exe"
	}
	return plugin + "/omv-runtime"
}

// Vibe removes execute bits from POSIX plugin snapshots. Quote the installed
// helper as one literal argument. The pinned working directory holds the policy.
func addRuntime(files map[string][]byte, base string, p policy) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	files[runtimePath()] = data
	files[plugin+"/"+policyName], err = json.Marshal(p)
	if err != nil {
		return err
	}
	command := "./omv-runtime.exe context-hook"
	toolCmd := "./omv-runtime.exe tool-hook"
	if runtime.GOOS != "windows" {
		path := filepath.Join(base, runtimePath())
		quotedPath := "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
		command = quotedPath + " context-hook"
		toolCmd = quotedPath + " tool-hook"
	}
	quoted, _ := json.Marshal(command)
	quotedTool, _ := json.Marshal(toolCmd)
	quotedSpawn, _ := json.Marshal(strings.TrimSuffix(command, "context-hook") + "spawn-hook")
	quotedCheckpoint, _ := json.Marshal(strings.TrimSuffix(command, "context-hook") + "checkpoint-hook")
	quotedUsage, _ := json.Marshal(strings.TrimSuffix(command, "context-hook") + "usage-hook")
	// Vibe's deadline includes OS launch checks before the helper reaches
	// main. Allow a slow first launch and let the turn continue on timeout.
	files[hookPath] = []byte(fmt.Sprintf(`[[hooks]]
name = "context"
type = "pre_agent"
command = %s
timeout = 10
strict = false
description = "Adjust OMV handoffs using local model and session metadata."

[[hooks]]
name = "spawn-guard"
type = "pre_tool"
match = "agents.spawn"
command = %s
timeout = 5
strict = false
description = "Inject OMV budget and concise return contract into spawned subagent briefs."

[[hooks]]
name = "tool-guard"
type = "post_tool"
command = %s
timeout = 5
strict = false
description = "Flag nonzero command exits, timeouts, truncation and tool errors; optionally spill large plain-text outputs when OMV_SPILL=1."

[[hooks]]
name = "usage"
type = "post_llm"
command = %s
timeout = 5
strict = false
description = "Report high input pressure for OMV primary agents without changing responses."

[[hooks]]
name = "checkpoint"
type = "post_agent"
command = %s
timeout = 5
strict = false
description = "Save only a final OMV_NOTE when a private OMV_MEMORY_DIR is enabled."
`, quoted, quotedSpawn, quotedTool, quotedUsage, quotedCheckpoint))
	return nil
}

type turn struct {
	Context   json.RawMessage `json:"omv_context"`
	Event     string          `json:"hook_event_name"`
	InputKind string          `json:"input_kind"`
	Session   string          `json:"session_id"`
	Parent    string          `json:"parent_session_id"`
	Dir       string          `json:"transcript_path"`
	CWD       string          `json:"cwd"`
	Agent     string          `json:"agent_name"`
	Prompt    string          `json:"prompt"`
}

// A fork can provide a current, session-bound observation without exporting
// a Vibe listing index. Ignore incomplete or cross-session observations.
func (t turn) observation() (int, int, bool) {
	var v struct {
		Version int    `json:"version"`
		Session string `json:"session_id"`
		Window  int    `json:"window_tokens"`
		Used    *int   `json:"used_tokens"`
	}
	if t.Session == "" || json.Unmarshal(t.Context, &v) != nil || v.Version != 1 || v.Session != t.Session ||
		v.Window < 1 || v.Window > 100000000 || v.Used == nil || *v.Used < 0 || *v.Used > 100000000 {
		return 0, 0, false
	}
	return v.Window, *v.Used, true
}

// Vibe also expands slash tokens in prose. Check the raw user turn, never
// skill contents, history, a child brief or a context-triggered turn.
func (t turn) explicitSwarm() bool {
	if t.Parent != "" || t.InputKind != "user" {
		return false
	}
	words := strings.Fields(t.Prompt)
	return len(words) > 0 && words[0] == "/omv:swarm"
}

// Only leading commands on this user turn can describe a skill combination.
// Never echo skill names, expand a skill or grant new capabilities here.
func (t turn) coordinationHint() string {
	if t.Parent != "" || t.InputKind != "user" {
		return ""
	}
	count := 0
	readOnly := false
	for _, word := range strings.Fields(t.Prompt) {
		if !strings.HasPrefix(word, "/") || strings.ContainsAny(word[1:], "/\\") || len(word) < 2 {
			break
		}
		count++
		readOnly = readOnly || word == "/omv:plan" || word == "/omv:review"
	}
	if count < 2 {
		return ""
	}
	line := " Reuse one method per step, keeping all approval stops. Never restart an interview."
	if readOnly {
		line += " Plan or review selected. Stay read-only even if another skill requests edits."
	}
	return line
}

func (t turn) role(shortcutEnabled bool) string {
	switch t.Agent {
	case "omv", "omv-inspect":
		return "omv"
	case "omv:fixer":
		return "fixer"
	case "omv:oracle":
		return "oracle"
	}
	// An explicit core skill may run under another primary agent.
	if t.Parent == "" && strings.Contains(t.Prompt, "omv") {
		words := strings.Fields(t.Prompt)
		if shortcutEnabled && (slices.Contains(words, "/omv") || strings.Contains(t.Prompt, `<skill_content name="omv"`)) {
			return "omv"
		}
		if t.explicitSwarm() {
			return "omv"
		}
		for _, name := range []string{"auto", "plan", "review", "deepwork"} {
			if slices.Contains(words, "/omv:"+name) || strings.Contains(t.Prompt, `<skill_content name="omv:`+name+`"`) {
				return "omv"
			}
		}
	}
	return ""
}

type summary struct {
	Version int `json:"summary_version"`
	Entry   struct {
		ID       string `json:"session_id"`
		Metadata struct {
			Model     string `json:"active_model"`
			Catalogue string `json:"completion_catalogue"`
		} `json:"metadata"`
		Session struct {
			Usage struct {
				Total int `json:"totalTokens"`
			} `json:"contextUsage"`
		} `json:"session"`
	} `json:"entry"`
}

func readSmallJSON(path string, value any) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	return err == nil && len(data) <= 1<<20 && json.Unmarshal(data, value) == nil
}

// Only consult the listing index for this turn and its parent. Never scan
// transcripts, journal entries, other sessions or provider endpoints.
func (t turn) index(id string) summary {
	var s summary
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\:") ||
		!filepath.IsAbs(t.Dir) || filepath.Base(t.Dir) != t.Session {
		return s
	}
	dir := t.Dir
	if id != t.Session {
		dir = filepath.Join(filepath.Dir(dir), id)
	}
	if !readSmallJSON(filepath.Join(dir, "listing-summary.json"), &s) || s.Version != 1 || s.Entry.ID != id {
		return summary{}
	}
	return s
}

func (s summary) apply(c *vibeSettings, models aliases, role string) {
	meta := s.Entry.Metadata
	if meta.Model == "" {
		return
	}
	models[role] = meta.Model
	m := lookupModel(*c, meta.Model)
	var card struct {
		Name   string `json:"model"`
		Window int    `json:"context_window"`
	}
	if json.Unmarshal([]byte(meta.Catalogue), &card) == nil &&
		card.Window > 0 && (m.window == 0 || card.Window < m.window) && (m.name == "" || m.name == card.Name) {
		m.window = card.Window
		c.models[meta.Model] = m
	}
}

// Inspect only file sizes (never file contents) in the current session directory
// as a privacy-safe fallback when a local inference server omits token usage.
func (t turn) sessionBytes() int64 {
	if t.Session == "" || t.Session == "." || t.Session == ".." || strings.ContainsAny(t.Session, "/\\:") ||
		!filepath.IsAbs(t.Dir) || filepath.Base(t.Dir) != t.Session {
		return 0
	}
	entries, err := os.ReadDir(t.Dir)
	if err != nil {
		return 0
	}
	var total int64
	for i, entry := range entries {
		if i >= 32 {
			break
		}
		if entry.Name() == "listing-summary.json" || entry.IsDir() {
			continue
		}
		info, err := os.Lstat(filepath.Join(t.Dir, entry.Name()))
		if err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
	}
	return total
}

func formatTokens(n int) string {
	if n >= 1000000 && n%1000000 == 0 {
		return fmt.Sprintf("%dM", n/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprintf("%d", n)
}

const pressureRules = "Smaller live caps win. Unknown usage: short reads and phase checkpoints. Occupancy, not billing: 40% (≤256K) narrow reads, 50% handoff and lower brief/result once (1M+ 4096/1536, 512K 2048/1024, 256K 1024/512, else 512/320), 75% 512/320 and stop optional work. Recompute after compaction."

func adjust(b roleBudget, used int) roleBudget {
	if used <= 0 || used < b.window-b.window/2 {
		return b
	}
	if used >= b.window-b.window/4 {
		b.budget = profile(0)
	} else {
		switch b.tier {
		case "1M+":
			b.budget = profile(512000)
		case "512K":
			b.budget = profile(256000)
		case "256K":
			b.budget = profile(128000)
		default:
			b.budget = profile(0)
		}
	}
	return b
}

const largeSessionFallbackBytes = 256 * 1024

func sameOrWithin(cwd, projectVibe string) bool {
	installed, err := os.Lstat(projectVibe)
	if err != nil || !installed.IsDir() {
		return false
	}
	rootInfo, err := os.Stat(filepath.Dir(projectVibe))
	if err != nil || !rootInfo.IsDir() {
		return false
	}
	dir := filepath.Clean(cwd)
	for range 64 {
		if cur, err := os.Stat(dir); err == nil && os.SameFile(rootInfo, cur) {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return false
}

func turnSettings(t turn, p policy, role string) (vibeSettings, aliases) {
	// User plugins can run in untrusted folders. Only consult a project
	// config when the active plugin was installed for this very project.
	useProject := p.Project != "" && sameOrWithin(t.CWD, p.Project)
	source := p.HarnessConfig
	if p.Project != "" && !useProject && source != "" {
		source = "manual"
	}
	c, err := loadSettings(p.Project, !useProject, source)
	if err != nil {
		c = vibeSettings{harness: source != "", models: map[string]modelSettings{}}
	}
	models := aliases{}
	maps.Copy(models, p.Models)
	if t.Agent != "omv" && t.Agent != "omv-inspect" && role == "omv" {
		delete(models, "omv")
	}
	return c, models
}
func turnBudget(t turn, p policy) string {
	role := t.role(p.Shortcut)
	if t.Event != "pre_agent" || role == "" || !filepath.IsAbs(t.CWD) {
		return ""
	}
	c, models := turnSettings(t, p, role)
	self := t.index(t.Session)
	limits := p.Contexts
	live := false
	if c.harness {
		if w, used, ok := t.observation(); ok {
			live = true
			self.Entry.Session.Usage.Total = used
			if role != "omv" && limits[role] == 0 && models[role] == "" && limits["omv"] > 0 {
				w = min(w, limits["omv"])
			}
			if limits[role] == 0 || w < limits[role] {
				limits = windows{}
				maps.Copy(limits, p.Contexts)
				limits[role] = w
			}
		}
	}
	parent := self
	if role != "omv" {
		parent = t.index(t.Parent)
		self.apply(&c, models, role)
	}
	parent.apply(&c, models, "omv")
	roles := resolve(c, models, limits)
	used := parent.Entry.Session.Usage.Total
	usageMissingLarge := !live && used == 0 && (role == "omv") && t.Parent == "" && t.sessionBytes() >= largeSessionFallbackBytes
	effectiveUsed := used
	if usageMissingLarge {
		effectiveUsed = roles["omv"].window - roles["omv"].window/2
	}
	main := adjust(roles["omv"], effectiveUsed)
	if c.maxConcurrentSubagents > 0 && c.maxConcurrentSubagents < main.readers {
		main.readers = c.maxConcurrentSubagents
	}
	activeModelCfg := lookupModel(c, main.alias)
	compactLimit := activeModelCfg.compactThreshold
	if compactLimit == 0 {
		compactLimit = c.compactThreshold
	}
	outputCap := activeModelCfg.maxOutputTokens
	if outputCap == 0 {
		outputCap = c.agentMaxOutputTokens
	}
	if outputCap > 0 && outputCap < main.reply {
		main.reply = outputCap
	}
	roles["omv"] = main
	for _, r := range []string{"fixer", "oracle"} {
		b := roles[r]
		if role == r {
			b = adjust(b, self.Entry.Session.Usage.Total)
		}
		b.brief = min(main.brief, b.brief)
		b.reply = min(main.reply, b.reply)
		if rCfg := lookupModel(c, b.alias); rCfg.maxOutputTokens > 0 && rCfg.maxOutputTokens < b.reply {
			b.reply = rCfg.maxOutputTokens
		}
		roles[r] = b
	}
	if t.Agent == "omv-inspect" {
		role = "inspect"
	}
	line := strings.Replace(budgetLine(role, roles), "OMV budget", "OMV turn budget", 1)
	if live && role != "omv" && role != "inspect" {
		line += fmt.Sprintf(" Worker context %s/%s.", formatTokens(self.Entry.Session.Usage.Total), formatTokens(roles[role].window))
	} else if (used > 0 || live) && main.window > 0 {
		pct := min(999, int(float64(used)/float64(main.window)*100+1e-8))
		line += fmt.Sprintf(" Context %s/%s (%d%%).", formatTokens(used), formatTokens(main.window), pct)
	} else if usageMissingLarge {
		line += fmt.Sprintf(" Context usage n/a (session >=256KiB on %s window).", formatTokens(main.window))
	} else if role == "omv" || role == "inspect" {
		line += " Context usage n/a. Keep tool outputs narrow. Checkpoint at phase boundaries."
	}
	if main.source == fallbackSource && (role == "omv" || role == "inspect") && t.Parent == "" && t.InputKind == "user" && used == 0 {
		line += " Context window unknown (using 128K fallback). Ask the user once (with ask_user_question if available) for this model's actual context window in tokens (e.g. 200k), and note they can save max_context_length in the host config or set --context on the same installation."
	}
	if role == "omv" {
		singleModel := roles["fixer"].alias == main.alias && roles["oracle"].alias == main.alias
		if c.subagentsOff {
			line += " Subagents disabled: work locally."
		} else if singleModel && main.window <= 256000 && !t.explicitSwarm() {
			line += " Single-model: edit/verify locally; use explore only to isolate large searches."
		}
	}
	if p.TextBytes > 0 && p.TextBytes <= maxTextBytes {
		line += textLimit(p.TextBytes)
		if len(t.Prompt) > p.TextBytes {
			line += " This input exceeds that limit. Keep the latest constraints and pass only references."
		}
	}
	if role == "omv" {
		line += t.coordinationHint() + t.routeHint()
	}
	if role == "omv" && t.explicitSwarm() {
		line += " OMV verified the leading /omv:swarm command for this turn only. Use it only with its supplied skill."
	}
	// Surface optional project-local review priorities only on review/oracle turns.
	if t.isReviewTurn(role) {
		if rel, _, _, ok := findWatchdog(t.CWD); ok {
			line += fmt.Sprintf(" Review priorities: check %s (review-only; never load into coding turns).", rel)
		}
	}
	// Early gentle nudge at 40% for <=256K models before hitting 50% step-down.
	if (role == "omv" || role == "inspect") && pressurePhase(main, &used) == "narrow" {
		line += " Keep tool outputs narrow (line ranges, single tests, --stat)."
	}
	// Warn when approaching Vibe's configured auto_compact_threshold (e.g. early threshold for weak/200K models).
	if (role == "omv" || role == "inspect") && compactLimit > 0 && compactLimit < main.window {
		line += fmt.Sprintf(" Vibe compact=%s.", formatTokens(compactLimit))
		if used > 0 && used >= compactLimit-compactLimit/4 {
			line += " Approaching Vibe auto_compact_threshold; leave a short handoff now."
		}
	}
	// Leave a copyable checkpoint before compaction without persisting session data.
	if (role == "omv" || role == "inspect") && effectiveUsed > 0 && effectiveUsed >= main.window-main.window/2 {
		line += " For unfinished work, leave a short handoff in chat: latest request, cancellations, scope, decisions, worktree, paths, evidence by ID, pending effects, next check. Recheck permissions, writer and local edits on resume."
		if used >= main.window-main.window/4 {
			line += " Close current check. Start no optional work. Respect native goal limits."
		}
	}
	return line
}

func (t turn) isReviewTurn(role string) bool {
	if role == "oracle" || role == "inspect" {
		return true
	}
	if role == "omv" && t.Parent == "" {
		words := strings.Fields(t.Prompt)
		return slices.Contains(words, "/omv:review") || strings.Contains(t.Prompt, `<skill_content name="omv:review"`)
	}
	return false
}

// Hooks only add model context. An unavailable hook must not block user work.
func hook(in io.Reader, out io.Writer) {
	var t turn
	var p policy
	if json.NewDecoder(io.LimitReader(in, 8<<20)).Decode(&t) == nil && readSmallJSON(policyName, &p) {
		if t.Event == "pre_agent" && os.Getenv("OMV_SPILL") == "1" && os.Getenv("OMV_MEMORY_DIR") != "" && t.Session != "" && t.Agent != "" && filepath.IsAbs(t.CWD) {
			root := t.Parent
			if root == "" {
				root = t.Session
			}
			base := p.Project
			if base == "" {
				base = vibeHome()
			}
			if filepath.IsAbs(base) {
				recordAgentRole(base, root, filepath.Clean(t.CWD), t.Session, t.Agent)
			}
		}
		if line := turnBudget(t, p); line != "" {
			line += t.restoreHint(p)
			json.NewEncoder(out).Encode(map[string]any{"hook_specific_output": map[string]string{"additional_context": line}})
			return
		}
	}
	fmt.Fprintln(out, "{}")
}

type preToolEvent struct {
	Event   string         `json:"hook_event_name"`
	Session string         `json:"session_id"`
	Parent  string         `json:"parent_session_id"`
	Dir     string         `json:"transcript_path"`
	CWD     string         `json:"cwd"`
	Tool    string         `json:"tool_name"`
	Input   map[string]any `json:"tool_input"`
}

const spawnContractTag = "[OMV spawn contract]"

// Inject a concise single-task budget contract into agents.spawn briefs.
// Never add a "context" field when absent (Vibe 3.2.7 CLI rejects it). Only
// downgrade an explicit caller-supplied context={mode:"forked"} to "fresh"
// unless the brief opts in with [allow-fork].
func spawnGuard(ev preToolEvent, p policy) (map[string]any, string, bool) {
	if ev.Event != "pre_tool" || (ev.Tool != "agents.spawn" && ev.Tool != "agents_spawn") || ev.Input == nil {
		return nil, "", false
	}
	msg, ok := ev.Input["message"].(string)
	if !ok {
		return nil, "", false
	}
	updated := make(map[string]any, len(ev.Input))
	maps.Copy(updated, ev.Input)
	changed := false
	notice := ""

	if rawCtx, hasCtx := updated["context"]; hasCtx {
		if ctxMap, isMap := rawCtx.(map[string]any); isMap && ctxMap["mode"] == "forked" && !strings.Contains(msg, "[allow-fork]") {
			updated["context"] = "fresh"
			changed = true
			notice = "OMV downgraded forked spawn context to fresh (add [allow-fork] to opt in)."
		}
	}

	if !strings.Contains(msg, spawnContractTag) {
		replyCap := 512
		if filepath.IsAbs(ev.CWD) {
			t := turn{Event: "pre_agent", Session: ev.Session, Parent: ev.Parent, Dir: ev.Dir, CWD: ev.CWD, Agent: "omv"}
			c, models := turnSettings(t, p, "omv")
			self := t.index(t.Session)
			self.apply(&c, models, "omv")
			roles := resolve(c, models, p.Contexts)
			main := adjust(roles["omv"], self.Entry.Session.Usage.Total)
			replyCap = main.reply
			if mCfg := lookupModel(c, main.alias); mCfg.maxOutputTokens > 0 && mCfg.maxOutputTokens < replyCap {
				replyCap = mCfg.maxOutputTokens
			} else if c.agentMaxOutputTokens > 0 && c.agentMaxOutputTokens < replyCap {
				replyCap = c.agentMaxOutputTokens
			}
			if cfg, ok := updated["config_name"].(string); ok {
				switch cfg {
				case "omv:fixer":
					replyCap = min(replyCap, roles["fixer"].reply)
					if fCfg := lookupModel(c, roles["fixer"].alias); fCfg.maxOutputTokens > 0 && fCfg.maxOutputTokens < replyCap {
						replyCap = fCfg.maxOutputTokens
					}
				case "omv:oracle":
					replyCap = min(replyCap, roles["oracle"].reply)
					if oCfg := lookupModel(c, roles["oracle"].alias); oCfg.maxOutputTokens > 0 && oCfg.maxOutputTokens < replyCap {
						replyCap = oCfg.maxOutputTokens
					}
				}
			}
		}
		contract := fmt.Sprintf("\n\n%s Single-task scope. Target <=%d tokens", spawnContractTag, replyCap)
		if p.TextBytes > 0 && p.TextBytes <= maxTextBytes {
			contract += fmt.Sprintf(" (<=%d UTF-8 bytes)", p.TextBytes)
		}
		contract += ". Return paths, line numbers only from numbered output, exit status, blockers and gaps; do not dump raw logs. No nested delegation."
		if cfg, ok := updated["config_name"].(string); ok && cfg == "omv:oracle" {
			contract += " Oracle budget: <=3 focused read/grep calls unless verifying a concrete blocker. Tag material findings [blocker]/[concern]/[nit]; every [blocker] requires direct path:line or symbol evidence + trigger + impact. Never restate parent-seen errors or police scope/unrequested backwards compatibility."
			if filepath.IsAbs(ev.CWD) && !strings.Contains(msg, watchdogContractTag) {
				capBytes := watchdogDefaultExcerpt
				if p.TextBytes > 0 && p.TextBytes/2 < capBytes {
					capBytes = max(256, p.TextBytes/2)
				}
				if rel, excerpt, found := readWatchdogExcerpt(ev.CWD, capBytes); found {
					contract += fmt.Sprintf("\n\n%s (%s)]\n%s", watchdogContractTag, rel, excerpt)
				}
			}
		}
		updated["message"] = msg + contract
		changed = true
	}

	if !changed {
		return nil, "", false
	}
	return updated, notice, true
}

func spawnHook(in io.Reader, out io.Writer) {
	var ev preToolEvent
	var p policy
	if json.NewDecoder(io.LimitReader(in, 4<<20)).Decode(&ev) == nil && readSmallJSON(policyName, &p) {
		if updated, notice, ok := spawnGuard(ev, p); ok {
			resp := map[string]any{
				"hook_specific_output": map[string]any{"tool_input": updated},
			}
			if notice != "" {
				resp["system_message"] = notice
			}
			json.NewEncoder(out).Encode(resp)
			return
		}
	}
	fmt.Fprintln(out, "{}")
}

type toolEvent struct {
	Event   string         `json:"hook_event_name"`
	Session string         `json:"session_id"`
	Parent  string         `json:"parent_session_id"`
	Dir     string         `json:"transcript_path"`
	CWD     string         `json:"cwd"`
	Tool    string         `json:"tool_name"`
	Status  string         `json:"tool_status"`
	Output  map[string]any `json:"tool_output"`
	Text    string         `json:"tool_output_text"`
}

func isSpillableTool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "file_system.bash", "bash", "file_system.grep", "grep", "file_system.search", "search", "file_system.find", "find":
		return true
	default:
		return false
	}
}

func isShellTool(name string) bool {
	s := strings.ToLower(name)
	if strings.Contains(s, "grep") || strings.Contains(s, "search") || strings.Contains(s, "find") {
		return false
	}
	for _, k := range []string{"bash", "shell", "exec", "command", "terminal", "process"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func isEditTool(name string) bool {
	s := strings.ToLower(name)
	return strings.Contains(s, "edit") || strings.Contains(s, "patch")
}

func intField(m map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if f, ok := v.(float64); ok {
				return int(f), true
			}
		}
	}
	return 0, false
}

func boolField(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		if b, ok := m[k].(bool); ok && b {
			return true
		}
	}
	return false
}

// Stateless post_tool guardrail: never infers success, never persists results,
// and never echoes tool output content. Flags only objective failures/truncation.
func toolGuard(ev toolEvent) string {
	if ev.Event != "post_tool" {
		return ""
	}
	status := strings.ToLower(ev.Status)
	if status == "denied" {
		return "[OMV] Tool call denied. Mark dependent ID unverified; do not bypass restrictions."
	}
	timedOut := boolField(ev.Output, "timed_out", "timeout")
	if timedOut {
		return "[OMV] Tool timed out. Execution state and side effects are unknown; verify status before retrying and do NOT mark verified."
	}
	truncated := boolField(ev.Output, "was_truncated", "truncated")
	if isShellTool(ev.Tool) {
		if code, ok := intField(ev.Output, "returncode", "exit_code"); ok && code != 0 {
			msg := fmt.Sprintf("[OMV] Command exited %d. Do NOT mark verified even if output contains PASS/OK; inspect the error. Stop after two equivalent failures on unchanged inputs.", code)
			if truncated {
				msg += " Output was truncated; narrow the command or use omv clip --head-tail."
			}
			return msg
		}
	}
	if truncated {
		return "[OMV] Tool output was truncated (incomplete evidence). Narrow the command or range (single test, --stat, line range, or omv clip --head-tail) before concluding."
	}
	if status == "error" || status == "failure" || status == "failed" {
		if isEditTool(ev.Tool) {
			return "[OMV] Edit failed. Re-read the target lines with read_file before retrying; stop after two equivalent failures."
		}
		return "[OMV] Tool failed. Inspect the error and do NOT mark verified; stop after two equivalent failures on unchanged inputs."
	}
	return ""
}

func spillThresholdForTurn(ev toolEvent, p policy) int {
	threshold := spillDefaultLimit
	if filepath.IsAbs(ev.CWD) {
		t := turn{Event: "pre_agent", Session: ev.Session, Parent: ev.Parent, Dir: ev.Dir, CWD: ev.CWD, Agent: "omv"}
		c, models := turnSettings(t, p, "omv")
		self := t.index(t.Session)
		parent := self
		if ev.Parent != "" {
			parent = t.index(ev.Parent)
		}
		parent.apply(&c, models, "omv")
		main := resolve(c, models, p.Contexts)["omv"]
		mCfg := lookupModel(c, main.alias)
		compactLimit := mCfg.compactThreshold
		if compactLimit == 0 {
			compactLimit = c.compactThreshold
		}
		switch {
		case main.window <= 128000 || (compactLimit > 0 && compactLimit <= 100000):
			threshold = 6 * 1024
		case main.window <= 256000:
			threshold = 8 * 1024
		}
	}
	if p.TextBytes > 0 && p.TextBytes < threshold {
		threshold = max(1024, p.TextBytes)
	}
	return threshold
}

func toolHook(in io.Reader, out io.Writer) {
	var ev toolEvent
	if json.NewDecoder(io.LimitReader(in, 8<<20)).Decode(&ev) == nil {
		line := toolGuard(ev)
		if line == "" && ev.Event == "post_tool" && len(ev.Text) > 0 {
			var p policy
			if readSmallJSON(policyName, &p) {
				if os.Getenv("OMV_SPILL") == "1" && os.Getenv("OMV_MEMORY_DIR") != "" &&
					strings.EqualFold(ev.Status, "success") && isSpillableTool(ev.Tool) &&
					ev.Session != "" && filepath.IsAbs(ev.CWD) {
					threshold := spillThresholdForTurn(ev, p)
					if len(ev.Text) > threshold {
						root := ev.Parent
						if root == "" {
							root = ev.Session
						}
						base := p.Project
						if base == "" {
							base = vibeHome()
						}
						if filepath.IsAbs(base) {
							wt := filepath.Clean(ev.CWD)
							agent := lookupAgentRole(base, root, wt, ev.Session, ev.Parent)
							if entry, cleanText, err := saveSpill(base, root, wt, ev.Session, ev.Parent, agent, ev.Tool, ev.Text); err == nil {
								var preview bytes.Buffer
								previewCap := min(2048, threshold/2)
								_ = clipHeadTail(strings.NewReader(cleanText), &preview, previewCap)
								flags := ""
								if entry.Redacted {
									flags += " | redacted: true"
								}
								if entry.Truncated {
									flags += " | entry_truncated: true"
								}
								reason := fmt.Sprintf("[OMV] Large output spilled (incomplete evidence; use `omv spill search --session %s --query ...` or `omv spill read --session %s --id %s`).\nid: %s | tool: %s | agent: %s | lines: %d | bytes: %d%s\n%s",
									root, root, entry.ID, entry.ID, entry.Tool, entry.Agent, entry.Lines, entry.Bytes, flags, preview.String())
								json.NewEncoder(out).Encode(map[string]string{"decision": "deny", "reason": reason})
								return
							}
						}
					}
				}
				if p.TextBytes > 0 && len(ev.Text) > p.TextBytes {
					line = "[OMV] Result exceeds the excerpt cap. Keep its source and exit status. Use a narrow range for follow-up and do not paste the full result."
				}
			}
		}
		if line != "" {
			json.NewEncoder(out).Encode(map[string]any{"hook_specific_output": map[string]string{"additional_context": line}})
			return
		}
	}
	fmt.Fprintln(out, "{}")
}

// post_llm exposes per-call usage, not a mutable message list. Report only a
// new pressure band relative to the latest session index. Never retry a call.
func usageNotice(t turn, p policy, input int) string {
	if t.Event != "post_llm" || (t.Agent != "omv" && t.Agent != "omv-inspect") || input <= 0 || input > 100000000 || !filepath.IsAbs(t.CWD) {
		return ""
	}
	c, models := turnSettings(t, p, "omv")
	s := t.index(t.Session)
	s.apply(&c, models, "omv")
	b := resolve(c, models, p.Contexts)["omv"]
	if b.source == fallbackSource {
		return ""
	}
	previous := s.Entry.Session.Usage.Total
	if input <= previous {
		return ""
	}
	phase := pressurePhase(b, &input)
	if phase == pressurePhase(b, &previous) {
		return ""
	}
	switch phase {
	case "critical":
		return fmt.Sprintf("OMV input %s/%s. Finish the current check and defer optional work.", formatTokens(input), formatTokens(b.window))
	case "handoff":
		return fmt.Sprintf("OMV input %s/%s. Checkpoint unfinished work.", formatTokens(input), formatTokens(b.window))
	}
	return ""
}

func usageHook(in io.Reader, out io.Writer) {
	var ev struct {
		turn
		Usage struct {
			Input int `json:"input_tokens"`
		} `json:"usage"`
	}
	var p policy
	if json.NewDecoder(io.LimitReader(in, 8<<20)).Decode(&ev) == nil && (ev.Agent == "omv" || ev.Agent == "omv-inspect") && readSmallJSON(policyName, &p) {
		if message := usageNotice(ev.turn, p, ev.Usage.Input); message != "" {
			json.NewEncoder(out).Encode(map[string]string{"system_message": message})
			return
		}
	}
	fmt.Fprintln(out, "{}")
}
