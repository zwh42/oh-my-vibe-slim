package main

import (
	"bufio"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed INSTALL.md
var guideEN string

//go:embed INSTALL.zh-CN.md
var guideZH string

func guide(args []string, out io.Writer) error {
	if len(args) == 0 || len(args) == 1 && args[0] == "en" {
		_, err := io.WriteString(out, guideEN)
		return err
	}
	if len(args) == 1 && args[0] == "zh-CN" {
		_, err := io.WriteString(out, guideZH)
		return err
	}
	return errors.New("usage: omv guide [en|zh-CN]")
}

// The same validated dry run backs the agent's JSON and the terminal wizard.
// No config contents, credentials or automatically discovered aliases are emitted.
type installPlan struct {
	TextBytes     int                      `json:"context_bytes"`
	Version       string                   `json:"version"`
	Edition       string                   `json:"edition"`
	VibeCLI       string                   `json:"vibe_cli"`
	Previous      string                   `json:"previous_version,omitempty"`
	Scope         string                   `json:"scope"`
	Directory     string                   `json:"directory"`
	Mode          string                   `json:"mode"`
	InspectAgent  bool                     `json:"inspect_agent"`
	PluginOnly    bool                     `json:"plugin_only"`
	Packs         []string                 `json:"packs"`
	Models        aliases                  `json:"model_overrides"`
	Contexts      windows                  `json:"context_overrides"`
	Roles         map[string]windowPreview `json:"roles"`
	CompactTip    int                      `json:"recommended_compact_threshold,omitempty"`
	SettingsError bool                     `json:"settings_unreadable"`
	Count         int                      `json:"file_count"`
	Changes       bool                     `json:"would_change"`
}

type windowPreview struct {
	Readers int    `json:"max_readers,omitempty"`
	Tokens  int    `json:"window_tokens"`
	Tier    string `json:"tier"`
	Source  string `json:"source"`
	Unknown bool   `json:"unknown"`
	Brief   int    `json:"brief_tokens"`
	Reply   int    `json:"result_tokens"`
}

// Guard both interactive and agent-guided installs against common target mistakes.
func validateProject(path string) error {
	root, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if filepath.Base(root) == ".vibe" {
		return errors.New("choose the project root containing .vibe")
	}
	if _, err := os.Stat(filepath.Join(root, "payload", plugin, "plugin.json")); err == nil {
		return errors.New("this looks like the OMV installer directory. Choose the target project root")
	}
	return nil
}

func preview(args []string) (installPlan, error) {
	var plan installPlan
	err := runCommand(append([]string{"install", "--dry-run"}, args...), io.Discard, &plan)
	return plan, err
}

func showPlan(out io.Writer, plan installPlan, tr func(string, string) string) {
	fmt.Fprintf(out, "\nOMV %s %s | %s | %s\n", plan.Version, plan.Edition, plan.Mode, plan.Directory)
	if plan.Changes {
		fmt.Fprintf(out, tr("Proposed installation covers %d managed files.\n", "预计管理 %d 个文件。\n"), plan.Count)
	} else {
		fmt.Fprintln(out, tr("The installation already matches this plan.", "当前安装已与预览一致。"))
	}
	if plan.Mode == "auto" {
		fmt.Fprintln(out, tr("The local hook adjusts budgets each turn.", "本地钩子将逐轮调整预算。"))
	} else {
		fmt.Fprintln(out, tr("Budgets stay fixed until reinstallation.", "预算固定，重新安装才会更新。"))
	}
	if plan.Previous != "" {
		fmt.Fprintf(out, tr("Previously installed version %s.\n", "已安装版本 %s。\n"), plan.Previous)
	}
	if plan.SettingsError {
		fmt.Fprintln(out, tr("Vibe settings unreadable. Using fallback or manual limits.", "无法读取 Vibe 配置，将使用保守档或手动上限。"))
	}
	if plan.TextBytes > 0 {
		fmt.Fprintf(out, tr("Additional UTF-8 cap per excerpt, brief or result: %d bytes.\n", "每份摘录、简报或结果另限 %d 个 UTF-8 字节。\n"), plan.TextBytes)
	}
	if plan.CompactTip > 0 {
		fmt.Fprintf(out, tr(
			"Tip: set auto_compact_threshold = %d in Vibe config.toml to compact earlier on smaller local models.\n",
			"提示：本地中小模型建议在 Vibe config.toml 中设置 auto_compact_threshold = %d，避免上下文过长降质。\n"), plan.CompactTip)
	}
	if plan.InspectAgent {
		fmt.Fprintln(out, tr("Primary agents: omv and omv-inspect.", "主代理包含 omv 和 omv-inspect。"))
	}
	if plan.PluginOnly {
		fmt.Fprintln(out, tr("Plugin only, keeping the existing primary agent.", "仅安装插件，沿用现有主代理。"))
	}
	if len(plan.Packs) > 0 {
		fmt.Fprintln(out, tr("Retained packs", "保留的可选包"), strings.Join(plan.Packs, ", "))
	}
	for _, role := range []string{"omv", "fixer", "oracle"} {
		w := plan.Roles[role]
		source := w.Source
		if alias := plan.Models[role]; alias != "" {
			fmt.Fprintf(out, "  %s → %s\n", role, alias)
		}
		switch source {
		case "config":
			source = tr(source, "来自本地配置")
		case "manual":
			source = tr(source, "手动设置")
		case "inherited":
			source = tr(source, "继承主代理")
		case "capped by config":
			source = tr(source, "受已知窗口限制")
		case fallbackSource:
			source = tr(source, "未知，暂用保守档")
		}
		fmt.Fprintf(out, "  %s  %d tokens (%s)  %s", role, w.Tokens, w.Tier, source)
		if w.Readers > 0 {
			fmt.Fprintf(out, tr("  readers ≤ %d, brief/result %d/%d tokens", "  读者上限 %d，简报/结果 %d/%d tokens"), w.Readers, w.Brief, w.Reply)
		}
		if cap := plan.Contexts[role]; cap > 0 && cap != w.Tokens {
			fmt.Fprintf(out, tr(" (requested %d)", "（指定值 %d）"), cap)
		}
		fmt.Fprintln(out)
	}
}

func setup(args []string, in io.Reader, out io.Writer) error {
	flags := flag.NewFlagSet("setup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	lang := flags.String("lang", "en", "en or zh-CN")
	project := flags.String("project", "", "project root")
	user := flags.Bool("user", false, "user installation")
	dry := flags.Bool("dry-run", false, "preview only")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(out, help)
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() != 0 || (*user && *project != "") || (*lang != "en" && *lang != "zh-CN") {
		return errors.New("usage: omv setup [--lang en|zh-CN] [--project DIR | --user] [--dry-run]")
	}
	tr := func(en, zh string) string {
		if *lang == "zh-CN" {
			return zh
		}
		return en
	}
	scanner := bufio.NewScanner(in)
	ask := func(prompt string) (string, error) {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return "", errors.New(tr("input ended before confirmation. No changes made", "未收到确认，未写入文件"))
		}
		return strings.TrimSpace(scanner.Text()), nil
	}
	cancel := func() error {
		fmt.Fprintln(out, tr("Cancelled. No changes made.", "已取消，未写入文件。"))
		return nil
	}
	for !*user && *project == "" {
		answer, err := ask(fmt.Sprintf(tr(
			"Enter an existing project root (absolute path), user for %s, or q to cancel\n> ",
			"输入已有项目根目录的绝对路径，或输入 user 安装到 %s，输入 q 取消\n> "), vibeHome()))
		if err != nil {
			return err
		}
		switch answer {
		case "q", "":
			return cancel()
		case "user":
			*user = true
		default:
			if !filepath.IsAbs(answer) {
				fmt.Fprintln(out, tr("Use an absolute path without shell quotes.", "请直接输入绝对路径，无需引号。"))
				continue
			}
			*project = answer
		}
	}
	target := []string{"--user"}
	if !*user {
		target = []string{"--project", *project}
	}
	options := append([]string{}, target...)
	for {
		plan, err := preview(options)
		if err != nil {
			return err
		}
		showPlan(out, plan, tr)
		if len(options) > len(target) {
			break // The user has edited the windows. This is the final preview.
		}
		var missing []string
		for _, role := range []string{"omv", "fixer", "oracle"} {
			if plan.Roles[role].Unknown {
				missing = append(missing, role)
			}
		}
		if len(missing) > 0 {
			fmt.Fprintf(out, tr(
				"Context window was not found in Vibe config for: %s (128K fallback).\nEnter the actual window in tokens (e.g. 200k oracle=128k) and/or bytes=200KB. Enter keeps the 128K fallback. q cancels.\n",
				"未在 Vibe 配置中找到以下角色的上下文窗口：%s（当前暂用 128K 保守档）。\n请输入实际支持的窗口大小（按本地服务真实 ctx-size，如 200k oracle=128k），可另加 bytes=200KB。回车保留 128K 保守档，q 取消。\n"),
				strings.Join(missing, ", "))
		} else {
			fmt.Fprintln(out, tr(
				"Extracted context window from Vibe config. Enter limits to override (e.g. 200k oracle=128k) and/or bytes=200KB. auto clears tokens, bytes=auto clears bytes. Enter keeps settings. q cancels.",
				"已从 Vibe 配置提取上下文窗口。直接回车保留，或输入覆盖值（如 200k oracle=128k）及 bytes=200KB。auto 清除 token 限制，bytes=auto 清除字节限制，q 取消。"))
		}
		answer, err := ask("> ")
		if err != nil {
			return err
		}
		if answer == "q" {
			return cancel()
		}
		if answer == "" {
			break
		}
		values := strings.Fields(answer)
		parsed := windows{}
		valid := true
		for _, value := range values {
			if unit, ok := strings.CutPrefix(value, "bytes="); ok {
				if _, err := parseBytes(unit); err != nil {
					fmt.Fprintln(out, tr(err.Error(), "字节格式无效。可用 200000、200KB、200KiB 或 auto。"))
					valid = false
					break
				}
				continue
			}
			if err := parsed.set(value); err != nil {
				fmt.Fprintln(out, tr(err.Error(), "窗口格式无效。请使用 omv、fixer 或 oracle，输入 16k 到 100m 的值或 auto。"))
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		for _, value := range values {
			if unit, ok := strings.CutPrefix(value, "bytes="); ok {
				options = append(options, "--context-bytes", unit)
			} else {
				options = append(options, "--context", value)
			}
		}
	}
	if *dry {
		fmt.Fprintln(out, tr("Preview only. No changes made.", "仅预览，未写入文件。"))
		return nil
	}
	answer, err := ask(tr("Install these settings and run doctor? [y/N] ", "按以上设置安装并执行 doctor 检查？[y/N] "))
	if err != nil {
		return err
	}
	switch strings.ToLower(answer) {
	case "y", "yes", "是":
		if err := run(append([]string{"install"}, options...), io.Discard); err != nil {
			return err
		}
		if err := run(append([]string{"doctor"}, target...), out); err != nil {
			return fmt.Errorf("%s: %w", tr("installation finished but verification failed", "已安装，但本地检查未通过"), err)
		}
		fmt.Fprintln(out, tr("Installation verified. Start a new Vibe session.", "安装已通过本地检查，请开启新的 Vibe 会话。"))
		return nil
	default:
		return cancel()
	}
}
