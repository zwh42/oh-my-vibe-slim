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
	Delivery         string                   `json:"delivery"`
	PreviousDelivery string                   `json:"previous_delivery,omitempty"`
	EntryPoints      []string                 `json:"entry_points"`
	Tradeoff         string                   `json:"tradeoff,omitempty"`
	Hooks            bool                     `json:"installs_hooks"`
	HarnessConfig    string                   `json:"harness_config,omitempty"`
	TextBytes        int                      `json:"context_bytes"`
	Version          string                   `json:"version"`
	Edition          string                   `json:"edition"`
	VibeCLI          string                   `json:"vibe_cli"`
	Previous         string                   `json:"previous_version,omitempty"`
	Scope            string                   `json:"scope"`
	Directory        string                   `json:"directory"`
	Mode             string                   `json:"mode"`
	Shortcut         bool                     `json:"shortcut"`
	InspectAgent     bool                     `json:"inspect_agent"`
	PluginOnly       bool                     `json:"plugin_only"`
	Packs            []string                 `json:"packs"`
	Models           aliases                  `json:"model_overrides"`
	Contexts         windows                  `json:"context_overrides"`
	Roles            map[string]windowPreview `json:"roles"`
	CompactTip       int                      `json:"recommended_compact_threshold,omitempty"`
	SettingsError    bool                     `json:"settings_unreadable"`
	Count            int                      `json:"file_count"`
	Changes          bool                     `json:"would_change"`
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
	fmt.Fprintf(out, "\nOMV %s %s | %s | %s\n", plan.Version, plan.Edition, plan.Delivery+" / "+plan.Mode, plan.Directory)
	if plan.Tradeoff != "" {
		if plan.Delivery == skillOnly {
			fmt.Fprintln(out, tr(plan.Tradeoff, "切换到独立技能后会移除受管插件、钩子和代理。保留原插件配置，切回时恢复。"))
		} else {
			fmt.Fprintln(out, tr(plan.Tradeoff, "切换到插件后，独立入口会变成快捷技能。需要宿主支持插件。"))
		}
	}
	if plan.HarnessConfig != "" {
		fmt.Fprintln(out, tr("Harness context source", "宿主上下文来源"), plan.HarnessConfig)
	}
	if plan.Changes {
		fmt.Fprintf(out, tr("Proposed installation covers %d managed files.\n", "预计管理 %d 个文件。\n"), plan.Count)
	} else {
		fmt.Fprintln(out, tr("The installation already matches this plan.", "当前安装已与预览一致。"))
	}
	if plan.Delivery == skillOnly {
		fmt.Fprintln(out, tr("Standalone omv skill. Use the host's skill invocation. No hooks or agents.", "独立 omv 技能，按宿主的实际方式调用。无钩子或代理。"))
	} else if plan.Shortcut {
		fmt.Fprintln(out, tr("Commands include /omv and /omv:auto.", "可用入口包括 /omv 和 /omv:auto。"))
	} else {
		fmt.Fprintln(out, tr("Skipping /omv to preserve existing skills. Use /omv:auto.", "保留已有技能，跳过 /omv，请用 /omv:auto。"))
	}
	if plan.Delivery == skillOnly && plan.Mode == "auto" {
		fmt.Fprintln(out, tr("Use host-visible occupancy or mark usage unknown.", "使用宿主可见的当前占用，缺失时标为未知。"))
	} else if plan.Mode == "auto" {
		fmt.Fprintln(out, tr("Live budgets require pre_agent and host usage data.", "逐轮调整预算需要宿主提供 pre_agent 钩子和用量信息。"))
	} else {
		fmt.Fprintln(out, tr("Budgets stay fixed until reinstallation.", "预算固定，重新安装才会更新。"))
	}
	if plan.Previous != "" {
		fmt.Fprintf(out, tr("Previously installed version %s.\n", "已安装版本 %s。\n"), plan.Previous)
	}
	if plan.SettingsError {
		fmt.Fprintln(out, tr("Host settings unreadable. Using fallback or manual limits.", "无法读取宿主配置，将使用保守档或手动上限。"))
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
		w, ok := plan.Roles[role]
		if !ok {
			continue
		}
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
	testHost := flags.String("detect", "", "probe this trusted executable before choosing delivery")
	delivery := flags.String("delivery", "", "plugin or skill-only")
	custom := flags.Bool("harness", false, "configure a custom harness")
	dry := flags.Bool("dry-run", false, "preview only")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(out, help)
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() != 0 || (*user && *project != "") || (*lang != "en" && *lang != "zh-CN") {
		return errors.New("usage: omv setup [--detect EXECUTABLE] [--delivery plugin|skill-only] [--harness] [--lang en|zh-CN] [--project DIR | --user] [--dry-run]")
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
			"Enter an existing project root (absolute path), user for %s, harness for a custom host, or q to cancel\n> ",
			"输入已有项目根目录的绝对路径，或输入 user 安装到 %s，自定义宿主可先输入 harness，输入 q 取消\n> "), vibeHome()))
		if err != nil {
			return err
		}
		switch answer {
		case "harness":
			*custom = true
			fmt.Fprintln(out, tr("Harness selected. Now enter user or the absolute project root.", "已选择自定义宿主。接下来请输入 user 或项目根目录绝对路径。"))
			continue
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
	action := "install"
	var plan installPlan
	options := append([]string{}, target...)
	if *testHost != "" {
		d, err := probeCapabilities(*testHost)
		if err != nil {
			return err
		}
		if *lang == "zh-CN" {
			fmt.Fprintln(out, "隔离回环测试结果，实际部署需另行验证。")
			labels := map[string]string{"plugin": "插件加载", "skill_discovery": "独立技能发现", "skill_invocation": "独立技能调用", "hooks": "钩子", "live_usage": "当前用量", "delegation": "委派"}
			statuses := map[string]string{"supported": "支持", "unsupported": "不支持", "unverified": "未验证"}
			for _, key := range capabilities {
				item := d.Capabilities[key]
				evidence := strings.NewReplacer("Loopback ", "回环检查 ", " = pass", " 通过", " = fail", " 未通过", " = unverified", " 无法核实").Replace(item.Evidence)
				if key == "delegation" {
					evidence = "隔离环境已关闭委派，实际权限需单独核对"
				}
				fmt.Fprintf(out, "%s　%s（%s）\n", labels[key], statuses[item.Status], evidence)
			}
			switch d.Recommendation {
			case pluginDelivery:
				fmt.Fprintln(out, "建议 plugin，已确认插件加载。钩子和用量请分别核对。")
			case skillOnly:
				fmt.Fprintln(out, "建议 skill-only，已确认独立技能可发现并调用，插件加载未确认。")
			default:
				fmt.Fprintln(out, "尚无已确认的入口。")
			}
		} else if err := showDetection(d, false, out); err != nil {
			return err
		}
		if *delivery == "" {
			base := vibeHome()
			if !*user {
				base = filepath.Join(*project, ".vibe")
			}
			if err := checkDirs(base); err != nil {
				return err
			}
			prev, err := inspect(base)
			if err != nil {
				return err
			}
			if prev != nil {
				*delivery = prev.Delivery
				fmt.Fprintln(out, tr("Keeping installed delivery", "保留已安装方式"), *delivery)
			} else {
				if d.Recommendation == "" {
					return errors.New(tr("Check a working entry point with the actual host first. No changes made", "请先确认实际宿主可用的入口，未写入文件"))
				}
				answer, err := ask(tr("Enter accepts this recommendation, or choose plugin, skill-only or q to cancel", "回车接受建议，或输入 plugin、skill-only，q 取消") + "\n> ")
				if err != nil {
					return err
				}
				if answer == "q" {
					return cancel()
				}
				if answer == "" {
					answer = d.Recommendation
				}
				*delivery = answer
			}
		}
	}
	if *delivery != "" {
		options = append(options, "--delivery", *delivery)
	}
	if *custom {
		root := vibeHome()
		if !*user {
			root = filepath.Join(*project, ".vibe")
		}
		fmt.Fprintln(out, tr("Confirm the root containing the selected plugins/ or skills/. For a different user root restart with VIBE_HOME. Never paste credentials or config contents.", "请核对包含所选 plugins/ 或 skills/ 的目录。用户级路径不同请设置 VIBE_HOME 后重启向导。不要粘贴密钥或配置正文。"), root)
		answer, err := ask(tr("Absolute harness TOML/JSON path, manual for a token window, Enter to keep an existing harness source, or q to cancel\n> ", "输入宿主 TOML/JSON 配置文件绝对路径，或输入 manual 手动设置窗口，回车沿用已有宿主来源，q 取消\n> "))
		if err != nil {
			return err
		}
		if answer == "q" {
			return cancel()
		}
		if answer != "" {
			options = append(options, "--harness-config", answer)
		}
	}
	initialArgs := len(options)
	for {
		var err error
		plan, err = preview(options)
		if err != nil {
			return err
		}
		if *custom && plan.HarnessConfig == "" {
			return errors.New(tr("Provide the config path or manual for a new harness.", "首次配置自定义宿主需提供配置路径或输入 manual。"))
		}
		showPlan(out, plan, tr)
		if plan.Previous != "" {
			action = "upgrade"
		}
		if len(options) > initialArgs {
			break // The user has edited the windows. This is the final preview.
		}
		var missing []string
		for _, role := range []string{"omv", "fixer", "oracle"} {
			if plan.Roles[role].Unknown {
				missing = append(missing, role)
			}
		}
		if plan.Delivery == skillOnly {
			if len(missing) > 0 {
				fmt.Fprintln(out, tr("Window unknown. Using a 128K fallback.", "窗口未知，暂用 128K 保守档。"))
			}
			fmt.Fprintln(out, tr("Enter keeps the single model window. Set tokens or bytes (e.g. 200k bytes=200KiB), auto to clear the window, or q to cancel.", "回车保留当前单模型窗口，或输入实际 token 数及可选字节上限（例如 200k bytes=200KiB）。auto 清除窗口限制，q 取消。"))
		} else if len(missing) > 0 {
			fmt.Fprintf(out, tr(
				"Context window was not found in host config for: %s (128K fallback).\nEnter the actual window in tokens (e.g. 200k oracle=128k) and/or bytes=200KB. Enter keeps the 128K fallback. q cancels.\n",
				"未在宿主配置中找到以下角色的上下文窗口：%s（当前暂用 128K 保守档）。\n请输入实际支持的窗口大小（按本地服务真实 ctx-size，如 200k oracle=128k），可另加 bytes=200KB。回车保留 128K 保守档，q 取消。\n"),
				strings.Join(missing, ", "))
		} else {
			fmt.Fprintln(out, tr(
				"Check the budget against the actual served window. Enter limits to override (e.g. 200k oracle=128k) and/or bytes=200KB. auto clears tokens, bytes=auto clears bytes. Enter keeps settings. q cancels.",
				"已确定预算窗口，请核对实际可用 token 数。直接回车保留，或输入覆盖值（如 200k oracle=128k）及 bytes=200KB。auto 清除 token 限制，bytes=auto 清除字节限制，q 取消。"))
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
			if plan.Delivery == skillOnly && strings.Contains(value, "=") && !strings.HasPrefix(value, "omv=") {
				fmt.Fprintln(out, tr("Skill-only uses one model. Enter a window such as 200k.", "独立技能仅使用一个模型，请输入 200k 等窗口值。"))
				valid = false
				break
			}
			if err := parsed.set(value); err != nil {
				fmt.Fprintln(out, tr(err.Error(), "窗口格式无效。请输入 16k 到 100m 的值或 auto。"))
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
	prompt := tr("Install these settings and run doctor? [y/N] ", "按以上设置安装并执行 doctor 检查？[y/N] ")
	if action == "upgrade" {
		prompt = tr("Upgrade in place with these settings and run doctor? [y/N] ", "按以上设置原位升级并执行 doctor 检查？[y/N] ")
	}
	answer, err := ask(prompt)
	if err != nil {
		return err
	}
	switch strings.ToLower(answer) {
	case "y", "yes", "是":
		if err := run(append([]string{action}, options...), io.Discard); err != nil {
			return err
		}
		if err := run(append([]string{"doctor"}, target...), out); err != nil {
			return fmt.Errorf("%s: %w", tr("installation finished but verification failed", "已安装，但本地检查未通过"), err)
		}
		if plan.Delivery == skillOnly {
			fmt.Fprintln(out, tr("Local files verified. Test the omv skill in a fresh host session.", "本地文件已验证。请在宿主新会话中调用 omv 技能。"))
			return nil
		}
		fmt.Fprintln(out, tr("Local files verified. Check /plugins and /omv: in a new Vibe session.", "本地文件已验证。请在新会话用 /plugins 和 /omv: 确认加载。"))
		return nil
	default:
		return cancel()
	}
}
