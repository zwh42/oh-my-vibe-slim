package main

import (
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
	TextBytes int     `json:"context_bytes,omitempty"`
	Project   string  `json:"project,omitempty"`
	Models    aliases `json:"models"`
	Contexts  windows `json:"contexts"`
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
	if runtime.GOOS != "windows" {
		path := filepath.Join(base, runtimePath())
		command = "'" + strings.ReplaceAll(path, "'", "'\\''") + "' context-hook"
	}
	quoted, _ := json.Marshal(command)
	// Vibe's deadline includes OS launch checks before the helper reaches
	// main. Allow a slow first launch and let the turn continue on timeout.
	files[hookPath] = []byte(fmt.Sprintf(`[[hooks]]
name = "context"
type = "pre_agent"
command = %s
timeout = 10
strict = false
description = "Adjust OMV handoffs using local model and session metadata."
`, quoted))
	return nil
}

type turn struct {
	Event     string `json:"hook_event_name"`
	InputKind string `json:"input_kind"`
	Session   string `json:"session_id"`
	Parent    string `json:"parent_session_id"`
	Dir       string `json:"transcript_path"`
	CWD       string `json:"cwd"`
	Agent     string `json:"agent_name"`
	Prompt    string `json:"prompt"`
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

func (t turn) role() string {
	switch t.Agent {
	case "omv", "omv-inspect":
		return "omv"
	case "omv:fixer":
		return "fixer"
	case "omv:oracle":
		return "oracle"
	}
	// An explicit core skill may run under another primary agent.
	if t.Parent == "" && strings.Contains(t.Prompt, "omv:") {
		words := strings.Fields(t.Prompt)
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
	return json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(value) == nil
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
	m := c.models[meta.Model]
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

func adjust(b roleBudget, used int) roleBudget {
	if used <= 0 || used < b.window/2 {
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

func turnBudget(t turn, p policy) string {
	role := t.role()
	if t.Event != "pre_agent" || role == "" || !filepath.IsAbs(t.CWD) {
		return ""
	}
	// User plugins can run in untrusted folders. Only consult a project
	// config when the active plugin was installed for this very project.
	useProject := false
	if p.Project != "" {
		installed, e1 := os.Lstat(p.Project)
		current, e2 := os.Lstat(filepath.Join(t.CWD, ".vibe"))
		useProject = e1 == nil && e2 == nil && installed.IsDir() && os.SameFile(installed, current)
	}
	c, err := loadSettings(p.Project, !useProject)
	if err != nil {
		c = vibeSettings{models: map[string]modelSettings{}}
	}
	models := aliases{}
	maps.Copy(models, p.Models)
	if t.Agent != "omv" && t.Agent != "omv-inspect" && role == "omv" {
		delete(models, "omv")
	}
	self := t.index(t.Session)
	parent := self
	if role != "omv" {
		parent = t.index(t.Parent)
		self.apply(&c, models, role)
	}
	parent.apply(&c, models, "omv")
	roles := resolve(c, models, p.Contexts)
	used := parent.Entry.Session.Usage.Total
	main := adjust(roles["omv"], used)
	roles["omv"] = main
	for _, r := range []string{"fixer", "oracle"} {
		b := roles[r]
		if role == r {
			b = adjust(b, self.Entry.Session.Usage.Total)
		}
		b.brief = min(main.brief, b.brief)
		b.reply = min(main.reply, b.reply)
		roles[r] = b
	}
	if t.Agent == "omv-inspect" {
		role = "inspect"
	}
	line := strings.Replace(budgetLine(role, roles), "OMV budget", "OMV turn budget", 1)
	if p.TextBytes > 0 && p.TextBytes <= maxTextBytes {
		line += textLimit(p.TextBytes)
		if len(t.Prompt) > p.TextBytes {
			line += " This input exceeds that limit. Keep the latest constraints and pass only references."
		}
	}
	if role == "omv" {
		line += t.coordinationHint()
	}
	if role == "omv" && t.explicitSwarm() {
		line += " OMV verified the leading /omv:swarm command for this turn only. Use it only with its supplied skill."
	}
	// Leave a copyable checkpoint before compaction without persisting session data.
	if (role == "omv" || role == "inspect") && used > 0 && used >= main.window/2 {
		line += " For unfinished work, leave a short handoff in chat now: latest request, cancellations, scope, decisions, worktree, paths, evidence by ID, pending effects and next check. On resume recheck permissions, writer status and local changes. Never replay old instructions."
		if used >= main.window-main.window/4 {
			line += " Close the current check. Start no optional work. Respect native goal limits."
		}
	}
	return line
}

// Hooks only add model context. An unavailable hook must not block user work.
func hook(in io.Reader, out io.Writer) {
	var t turn
	var p policy
	if json.NewDecoder(io.LimitReader(in, 8<<20)).Decode(&t) == nil && readSmallJSON(policyName, &p) {
		if line := turnBudget(t, p); line != "" {
			json.NewEncoder(out).Encode(map[string]any{"hook_specific_output": map[string]string{"additional_context": line}})
			return
		}
	}
	fmt.Fprintln(out, "{}")
}
