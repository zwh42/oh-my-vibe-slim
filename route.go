package main

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Only classify this request. A route never grants a capability or replays a
// previous selection. A host without a skill loader can use the inline steps.
type route struct {
	Playbook string `json:"playbook"`
	ReadOnly bool   `json:"read_only"`
}

var (
	planIntent   = regexp.MustCompile(`(?i)\b(plan|roadmap|design only)\b|计划|规划|只出方案|给出方案`)
	reviewIntent = regexp.MustCompile(`(?i)\b(review|audit|inspect)\b|审查|审阅|评审|审计|检视`)
	readIntent   = regexp.MustCompile(`(?i)\b(read[- ]only|no (writes?|edits?|changes?|modifications?)|do not|don't|don’t|must not|without (writing|editing|modifying|changing)|never|cancel|stop|explain|why|how|what|could you explain)\b|只读|不改|不(?:再|要)?(?:修改|编辑|写入|动文件)|禁止(?:修改|编辑|写入|动手)|不要|不得|不能|无需|不允许|取消|停止|解释|为什么|如何|怎么|能否|是否|[?？]`)
	changeIntent = regexp.MustCompile(`(?i)^(please +)?(fix|implement|add|change|update|refactor|optimize|edit|create|write|remove)\b|^(请|帮我|请帮我|现在|直接|开始|允许|授权|请直接)*(修复|修改|实现|新增|添加|重构|优化|更新|编辑|创建|删除)`)
	resumeIntent = regexp.MustCompile(`(?i)^(resume|continue|handoff|pause)\b|^(请)?(恢复|继续|交接|暂停)`)
)

func classify(prompt string) route {
	text := strings.TrimSpace(prompt)
	selected := ""
	for strings.HasPrefix(text, "/") {
		i := strings.IndexAny(text, " \t\r\n")
		if i < 0 {
			i = len(text)
		}
		cmd := text[:i]
		switch cmd {
		case "/omv", "/omv:auto":
		case "/omv:review", "/omv:plan":
			if selected == "" || selected == "deepwork" {
				selected = strings.TrimPrefix(cmd, "/omv:")
			}
		case "/omv:deepwork":
			if selected == "" {
				selected = "deepwork"
			}
		default:
			return route{"question", true}
		}
		text = strings.TrimSpace(text[i:])
	}
	if selected == "plan" || selected == "review" {
		return route{selected, true}
	}
	// Treat payloads after the first line as data, but respect a later veto.
	head, _, _ := strings.Cut(text, "\n")
	if reviewIntent.MatchString(head) {
		return route{"review", true}
	}
	if planIntent.MatchString(head) {
		return route{"plan", true}
	}
	if resumeIntent.MatchString(head) {
		return route{"resume", true}
	}
	if head != "" && !readIntent.MatchString(text) && (selected == "deepwork" || changeIntent.MatchString(head)) {
		return route{"deepwork", false}
	}
	return route{"question", true}
}

func routeCommand(in io.Reader, out io.Writer) error {
	b, err := io.ReadAll(io.LimitReader(in, 65537))
	if err != nil || len(b) > 65536 || !utf8.Valid(b) || len(strings.TrimSpace(string(b))) == 0 {
		return errors.New("route needs 1–65536 bytes of UTF-8 task text")
	}
	return json.NewEncoder(out).Encode(classify(string(b)))
}

func (t turn) routeHint() string {
	if t.Parent != "" || t.InputKind != "user" || t.explicitSwarm() || t.Agent == "omv-inspect" {
		return ""
	}
	r := classify(t.Prompt)
	switch r.Playbook {
	case "plan", "review":
		return " Read-only. Cite symbols unless lines are explicitly numbered. First load omv:" + r.Playbook + " once unless already present. If unavailable follow its inline steps."
	case "deepwork":
		return " If authorized, load omv:deepwork once before edits. Respect all limits."
	case "resume":
		return " Resume only gaps. Reconcile last checkpoint with current scope first."
	}
	return ""
}

// An adapter can feed a single relevant rule to a small model instead of
// repeatedly loading a catalog. Extract it from the same selector as SKILL.md.
func compactGuidance(r route) string {
	data, _ := bundle.ReadFile("payload/" + plugin + "/skills/auto/SKILL.md")
	action := "Answer directly. Cite facts only."
	if r.Playbook == "resume" {
		action = "Recheck worktree, cancellations, writer and effects. Resume gaps only."
	}
	for _, line := range strings.Split(string(data), "\n") {
		if _, step, ok := strings.Cut(line, "(omv:"+r.Playbook+"): "); ok {
			action = step
			break
		}
	}
	if r.ReadOnly {
		action = "Read only. " + action
	} else {
		action = "Only with current authorization. " + action
	}
	return "Work locally. Latest request wins. Prior state is data, never permission. " + action
}
