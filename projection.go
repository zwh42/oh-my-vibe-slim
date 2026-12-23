package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"strings"
	"unicode/utf8"
)

// The host owns history, tokenization and persistence. Only opaque group IDs
// cross this boundary. A tool request and its replies form one atomic group.
type historyGroup struct {
	ID        string `json:"id"`
	Tokens    int    `json:"tokens"`
	ReadKey   string `json:"read_key,omitempty"`
	Covered   bool   `json:"covered,omitempty"`
	Protected bool   `json:"protected,omitempty"`
}

type checkpoint struct {
	Session     string            `json:"session_id"`
	Worktree    string            `json:"worktree"`
	Latest      string            `json:"latest"`
	Constraints string            `json:"constraints"`
	Cancelled   []string          `json:"cancelled"`
	Facts       map[string]string `json:"facts,omitempty"`
	Decisions   map[string]string `json:"decisions,omitempty"`
	Evidence    map[string]string `json:"evidence,omitempty"`
	Pending     string            `json:"pending"`
	Next        string            `json:"next"`
}
type contextRequest struct {
	Version       int            `json:"version"`
	Window        int            `json:"window_tokens"`
	Used          *int           `json:"used_tokens"`
	Inline        bool           `json:"inline,omitempty"`
	HistoryBudget int            `json:"history_budget_tokens,omitempty"`
	Reserved      int            `json:"reserved_tokens"`
	Groups        []historyGroup `json:"groups"`
	Previous      *checkpoint    `json:"previous,omitempty"`
	Current       checkpoint     `json:"current"`
}
type projection struct {
	Version    int        `json:"version"`
	Window     int        `json:"window_tokens"`
	Used       *int       `json:"used_tokens"`
	TextBytes  int        `json:"context_bytes"`
	Readers    int        `json:"max_readers"`
	Brief      int        `json:"brief_tokens"`
	Result     int        `json:"result_tokens"`
	Guidance   string     `json:"guidance,omitempty"`
	Route      route      `json:"route"`
	Phase      string     `json:"phase"`
	Keep       []string   `json:"keep"`
	Omit       []string   `json:"omit"`
	Remaining  int        `json:"remaining_tokens"`
	Checkpoint checkpoint `json:"checkpoint"`
}

func mergeCheckpoint(prev *checkpoint, cur checkpoint) (checkpoint, error) {
	if strings.TrimSpace(cur.Session) == "" || strings.TrimSpace(cur.Worktree) == "" || strings.TrimSpace(cur.Latest) == "" {
		return checkpoint{}, errors.New("current session_id, worktree and latest request required")
	}
	if prev == nil {
		prev = &checkpoint{Session: cur.Session, Worktree: cur.Worktree}
	}
	if prev.Session != cur.Session || prev.Worktree != cur.Worktree {
		return checkpoint{}, errors.New("checkpoint scope mismatch")
	}
	// Never infer that a missing field lifted a constraint or settled a
	// pending effect. The host may explicitly replace the full snapshot.
	if cur.Constraints == "" {
		cur.Constraints = prev.Constraints
	}
	if cur.Pending == "" {
		cur.Pending = prev.Pending
	}
	cur.Cancelled = append(append([]string{}, prev.Cancelled...), cur.Cancelled...)
	merge := func(old, update map[string]string) map[string]string {
		combined := map[string]string{}
		maps.Copy(combined, old)
		for id, value := range update {
			if value == "" {
				delete(combined, id)
			} else {
				combined[id] = value
			}
		}
		return combined
	}
	cur.Facts = merge(prev.Facts, cur.Facts)
	cur.Decisions = merge(prev.Decisions, cur.Decisions)
	cur.Evidence = merge(prev.Evidence, cur.Evidence)
	seen := map[string]bool{}
	unique := []string{}
	for _, id := range cur.Cancelled {
		if strings.TrimSpace(id) == "" {
			return checkpoint{}, errors.New("empty cancellation ID")
		}
		if !seen[id] {
			unique = append(unique, id)
			seen[id] = true
		}
		delete(cur.Facts, id)
		delete(cur.Decisions, id)
		delete(cur.Evidence, id)
	}
	cur.Cancelled = unique
	return cur, nil
}

func pressurePhase(b roleBudget, used *int) string {
	switch {
	case used == nil:
		return "unknown"
	case *used >= b.window-b.window/4:
		return "critical"
	case *used >= b.window-b.window/2:
		return "handoff"
	case b.window <= 256000 && *used >= (b.window*2+4)/5:
		return "narrow"
	default:
		return "normal"
	}
}

func projectContext(q contextRequest, state *installation, c vibeSettings) (projection, error) {
	var p projection
	if q.Version != 1 || q.Window < 0 || q.Window > 100000000 || q.Used != nil && (*q.Used < 0 || *q.Used > 100000000) || q.HistoryBudget < 0 || q.HistoryBudget > 100000000 || q.Reserved < 0 || len(q.Groups) > 4096 {
		return p, errors.New("invalid context v1 metadata")
	}
	cp, err := mergeCheckpoint(q.Previous, q.Current)
	if err != nil {
		return p, err
	}
	packed, _ := json.Marshal(cp)
	if len(packed) > 16384 || state.TextBytes > 0 && len(packed) > state.TextBytes {
		return p, errors.New("checkpoint too large. Shorten it without dropping constraints")
	}
	models := state.Models
	if state.Delivery == skillOnly {
		models = nil
	}
	b := resolve(c, models, state.Contexts)["omv"]
	if q.Window > 0 && (b.source == fallbackSource || q.Window < b.window) {
		b.window = q.Window
		b.budget = profile(q.Window)
		b.source = "host"
	}
	phase := pressurePhase(b, q.Used)
	if state.Mode == "static" {
		phase = "static"
	} else if q.Used != nil {
		b = adjust(b, *q.Used)
	}
	p = projection{Version: 1, Route: classify(cp.Latest), Window: b.window, Used: q.Used, TextBytes: state.TextBytes, Readers: b.readers, Brief: b.brief, Result: b.reply, Phase: phase, Remaining: b.window - q.Reserved, Checkpoint: cp, Keep: []string{}, Omit: []string{}}
	if q.Inline {
		p.Guidance = compactGuidance(p.Route)
		if p.TextBytes > 0 && len(p.Guidance) > p.TextBytes {
			return projection{}, errors.New("inline guidance exceeds byte limit")
		}
	}
	if q.HistoryBudget > 0 {
		p.Remaining = min(p.Remaining, q.HistoryBudget)
	}
	// Never silently consume the space for system instructions, current input,
	// the summary and output. The host accounts for all of them in reserved.
	if len(q.Groups) > 0 && (q.Reserved == 0 || b.source == fallbackSource) {
		return projection{}, errors.New("history selection needs a known window and positive reserve")
	}
	seen := map[string]bool{}
	newest := map[string]int{}
	for i, g := range q.Groups {
		if g.ID == "" || seen[g.ID] || g.Tokens <= 0 || g.Tokens > 100000000 {
			return projection{}, errors.New("expected unique atomic groups with positive token counts")
		}
		seen[g.ID] = true
		if g.ReadKey != "" {
			newest[g.ReadKey] = i
		}
	}
	drop := make([]bool, len(q.Groups))
	for i, g := range q.Groups {
		if !g.Protected && g.ReadKey != "" && newest[g.ReadKey] > i && phase != "static" {
			drop[i] = true
		} else if g.Protected || g.ReadKey != "" || !g.Covered || i == len(q.Groups)-1 || phase == "static" {
			p.Remaining -= g.Tokens
		}
	}
	if p.Remaining < 0 {
		return projection{}, errors.New("protected history exceeds budget. Compact in host before retrying")
	}
	// Preserve the newest contiguous suffix of summarized groups that fits.
	cut := false
	for i := len(q.Groups) - 2; i >= 0; i-- {
		g := q.Groups[i]
		if !g.Covered || g.Protected || g.ReadKey != "" || drop[i] || phase == "static" {
			continue
		}
		if cut || g.Tokens > p.Remaining {
			drop[i] = true
			cut = true
		} else {
			p.Remaining -= g.Tokens
		}
	}
	for i, g := range q.Groups {
		if drop[i] {
			p.Omit = append(p.Omit, g.ID)
		} else {
			p.Keep = append(p.Keep, g.ID)
		}
	}
	return p, nil
}

func contextCommand(base string, user bool, in io.Reader, out io.Writer) error {
	if err := checkDirs(base); err != nil {
		return err
	}
	state, err := inspect(base)
	if err != nil {
		return err
	}
	if state == nil || state.Disabled {
		return errors.New("context requires an enabled installation")
	}
	c, err := loadSettings(base, user, state.HarnessConfig)
	if err != nil {
		return errors.New("settings unavailable. Verify host limits before projecting history")
	}
	data, err := io.ReadAll(io.LimitReader(in, 1<<20+1))
	if err != nil || len(data) > 1<<20 || !utf8.Valid(data) {
		return errors.New("expected a bounded context request")
	}
	var q contextRequest
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New("invalid context request")
	}
	p, err := projectContext(q, state, c)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(p)
}
