// Command omv manages the bundled Mistral Vibe plugin without network access.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed payload
var bundle embed.FS

//go:embed GO-LICENSE.txt
var goLicense string

//go:embed vendor/github.com/BurntSushi/toml/COPYING
var tomlLicense string

const (
	pluginDelivery = "plugin"
	skillOnly      = "skill-only"
	minVibeVersion = "3.2.7"
	plugin         = "plugins/omv"
	primary        = "agents/omv.toml"
	inspector      = "agents/omv-inspect.toml"
	receipt        = ".omv-slim.json"
)

var roleFiles = map[string]string{
	"omv":    primary,
	"fixer":  plugin + "/ai.mistral.vibe/agents/fixer.toml",
	"oracle": plugin + "/ai.mistral.vibe/agents/oracle.toml",
}

func version() string {
	b, err := bundle.ReadFile("payload/" + plugin + "/plugin.json")
	var manifest struct{ Version string }
	if err != nil || json.Unmarshal(b, &manifest) != nil || manifest.Version == "" {
		panic("invalid embedded plugin manifest")
	}
	return manifest.Version
}

const help = `Usage: omv install|upgrade|doctor|disable|enable|uninstall [--project DIR | --user] [options]
       omv setup [--detect EXECUTABLE] [--delivery plugin|skill-only] [--harness] [--lang en|zh-CN] [--project DIR | --user] [--dry-run]
       omv guide [en|zh-CN]
       omv detect (--harness EXECUTABLE | --observations) [--json]
       omv probe --harness EXECUTABLE [--json]   (optional, Python 3.9+, loopback)
       omv route < task.txt
       omv context (--project DIR | --user) < context.json
       omv memory (--project DIR | --user) < memory.json   (requires OMV_MEMORY_DIR)
       omv handoff [--project DIR | --user] [--session ID] [--worktree DIR] [--evidence FILE] [--bytes N]
       omv spill list|read|search|purge (--project DIR | --user) --session ID [options]   (requires OMV_MEMORY_DIR + OMV_SPILL=1)
       omv clip [--project DIR | --user] [--bytes N] [--head-tail] < text
       omv diff-summary [--bytes N] < patch.diff
       omv stamp FILE [FILE ...]
       omv evidence < checks.json
       omv version|licenses

Default: the current project's .vibe directory. --user selects VIBE_HOME
or ~/.vibe. Installation works offline without dependencies or edits to host settings.

Upgrade requires an existing managed installation and an explicit --project DIR or --user.
Preview: omv upgrade --user --dry-run --json. Omitted options keep the installed settings.

Install and upgrade options:
  --delivery plugin|skill-only  Install a Vibe plugin (legacy default) or a standalone omv skill.
  --harness-config FILE Absolute TOML/JSON path for a custom harness, manual for explicit windows,
                        or vibe to restore standard Vibe settings. Omit to retain on upgrade.
  --with PACKS          ` + packHelp + `
  --plugin-only         Omit both primary agents on a fresh install.
  --model ROLE=ALIAS    Use a configured Vibe model (omv, oracle, fixer).
                        Repeat for more roles. ROLE= restores inheritance.
  --mode auto|static    Adjust per turn (default) or freeze at install time.
  --context [ROLE=]N    Working window in tokens (e.g. 256k, oracle=128k, 1m).
                        auto clears all overrides. ROLE=auto clears one.
  --context-bytes N     Extra UTF-8 cap per excerpt, brief or result (200KB, 200KiB, auto).
  --json                Machine-readable install preview. Requires --dry-run and an explicit target.
  --dry-run             Check for conflicts without writing (also disable, enable, uninstall).

Reinstall preserves packs, models and context overrides. Changed or foreign files block updates
and removal. Doctor checks local files and settings. Only native mode checks vibe --version.
Probe runs a trusted CLI with a temporary home and loopback model. It is not an OS sandbox.`

type aliases map[string]string

func (a aliases) String() string { return fmt.Sprint(map[string]string(a)) }
func (a aliases) Set(input string) error {
	role, value, ok := strings.Cut(input, "=")
	if !ok || roleFiles[role] == "" {
		return errors.New("expected omv, oracle or fixer followed by =ALIAS")
	}
	if !utf8.ValidString(value) || len(value) > 256 || strings.TrimSpace(value) != value || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return errors.New("invalid model alias")
	}
	a[role] = value
	return nil
}

func render(only bool, models aliases) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(bundle, "payload", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := strings.TrimPrefix(path, "payload/")
		if only && (name == primary || name == inspector) {
			return nil
		}
		files[name], err = bundle.ReadFile(path)
		return err
	})
	if err != nil {
		return nil, err
	}
	for role, value := range models {
		path := roleFiles[role]
		if files[path] == nil || value == "" {
			return nil, fmt.Errorf("model override not applicable to %q", role)
		}
		// JSON string escapes for printable aliases are also valid TOML basic strings.
		quoted, _ := json.Marshal(value)
		prefix := "active_model = " + string(quoted) + "\n"
		files[path] = append([]byte(prefix), files[path]...)
		if role == "omv" {
			files[inspector] = append([]byte(prefix), files[inspector]...)
		}
	}
	return files, nil
}

func run(args []string, out io.Writer) error {
	return runCommand(args, out, nil)
}

func runCommand(args []string, out io.Writer, preview *installPlan) (result error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, help)
		return nil
	}
	cmd := args[0]
	upgrading := cmd == "upgrade"
	if upgrading {
		cmd = "install"
	}
	switch cmd {
	case "route":
		if len(args) != 1 {
			return errors.New("usage: omv route < task.txt")
		}
		return routeCommand(os.Stdin, out)
	case "detect":
		return detect(args[1:], os.Stdin, out)
	case "probe":
		return probe(args[1:], out)
	case "diff-summary":
		df := flag.NewFlagSet("diff-summary", flag.ContinueOnError)
		df.SetOutput(io.Discard)
		diffLimit := 32000
		df.Func("bytes", "max UTF-8 output bytes (default 32KB)", func(value string) error {
			n, err := parseBytes(value)
			if err == nil {
				diffLimit = n
			}
			return err
		})
		if err := df.Parse(args[1:]); errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(out, help)
			return nil
		} else if err != nil {
			return err
		}
		if df.NArg() != 0 {
			return errors.New("usage: omv diff-summary [--bytes N] < patch.diff")
		}
		return diffSummary(os.Stdin, out, diffLimit)
	case "handoff":
		return handoffCommand(args[1:], out)
	case "spill":
		return spillCommand(args[1:], out)
	case "stamp":
		return stamp(args[1:], out)
	case "evidence":
		if len(args) != 1 {
			return errors.New("usage: omv evidence < checks.json")
		}
		return evidence(os.Stdin, out)
	case "guide":
		return guide(args[1:], out)
	case "setup":
		return setup(args[1:], os.Stdin, out)
	case "licenses":
		fmt.Fprintln(out, "Go runtime and standard library")
		fmt.Fprintln(out, goLicense)
		fmt.Fprintln(out, "TOML parser")
		fmt.Fprint(out, tomlLicense)
		return nil
	case "version", "--version":
		fmt.Fprintf(out, "omv %s %s (Mistral Vibe CLI >= %s)\n", version(), edition, minVibeVersion)
		return nil
	case "install", "uninstall", "doctor", "disable", "enable", "clip", "context", "memory":
	default:
		return fmt.Errorf("unknown command %q. Run omv --help", cmd)
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	project := flags.String("project", "", "project root")
	user := flags.Bool("user", false, "install for the current user")
	only, dry, asJSON, headTail := false, false, false, false
	changes := aliases{}
	contextChanges := windows{}
	byteLimit := -1
	clipBytes := 0
	mode := ""
	delivery := ""
	onlySet := false
	harness := ""
	var selected []string
	var explicit bool
	if cmd == "clip" {
		flags.BoolVar(&headTail, "head-tail", false, "keep ~20% head and ~80% tail on truncation")
		flags.Func("bytes", "standalone UTF-8 byte cap (e.g. 16KB, 200KiB)", func(value string) error {
			n, err := parseBytes(value)
			if err != nil || n == 0 {
				return errors.New("expected 1 to 1073741824 bytes, e.g. 16KB or 200KiB")
			}
			clipBytes = n
			return nil
		})
	}
	if cmd == "install" {
		flags.StringVar(&delivery, "delivery", "", "plugin or skill-only")
		flags.Func("harness-config", "absolute path, manual or vibe", func(v string) error {
			if v != "manual" && v != "vibe" && (!filepath.IsAbs(v) || strings.IndexFunc(v, unicode.IsControl) >= 0) {
				return errors.New("use an absolute path, manual or vibe")
			}
			harness = v
			return nil
		})
		flags.BoolVar(&asJSON, "json", false, "structured preview")
		flags.BoolVar(&only, "plugin-only", false, "omit both primary agents")
		flags.Func("mode", "budget mode", func(value string) error {
			if value != "auto" && value != "static" {
				return errors.New("expected auto or static")
			}
			mode = value
			return nil
		})
		flags.Func("context", "context window", contextChanges.set)
		flags.Func("context-bytes", "UTF-8 bytes per handoff", func(value string) error {
			n, err := parseBytes(value)
			if err == nil {
				byteLimit = n
			}
			return err
		})
		flags.Var(changes, "model", "role=alias")
		flags.Func("with", "optional skill packs", func(value string) error {
			if explicit {
				return errors.New("use one --with and a comma-separated list")
			}
			explicit = true
			var err error
			selected, err = selection(value)
			return err
		})
	}
	if cmd != "doctor" && cmd != "clip" && cmd != "context" && cmd != "memory" {
		flags.BoolVar(&dry, "dry-run", false, "check only")
	}
	if err := flags.Parse(args[1:]); errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(out, help)
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() != 0 || (*project != "" && *user) {
		return errors.New("choose either --project DIR or --user. Run omv --help")
	}
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "plugin-only" {
			onlySet = true
		}
	})
	writer := out
	if upgrading && !*user && *project == "" {
		return errors.New("upgrade requires --user or --project DIR")
	}
	if asJSON {
		if !dry || (!*user && *project == "") {
			return errors.New("--json requires --dry-run with --project DIR or --user")
		}
		preview = &installPlan{}
		out = io.Discard
	}
	dir := filepath.Join(*project, ".vibe")
	if *user {
		dir = vibeHome()
		if dir == "" {
			return errors.New("cannot determine Vibe home")
		}
	} else {
		root := *project
		if root == "" {
			root = "."
		}
		if preview != nil {
			if err := validateProject(root); err != nil {
				return err
			}
		}
		if st, err := os.Stat(root); err != nil || !st.IsDir() {
			return fmt.Errorf("project directory does not exist: %s", root)
		}
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if cmd == "context" || cmd == "memory" {
		if *project == "" && !*user {
			return fmt.Errorf("%s requires an explicit target", cmd)
		}
		if cmd == "memory" {
			return memoryCommand(base, os.Stdin, out)
		}
		return contextCommand(base, *user, os.Stdin, out)
	}
	if cmd == "clip" {
		limit := clipBytes
		if limit == 0 {
			if err := checkDirs(base); err != nil {
				return err
			}
			state, err := inspect(base)
			if err != nil {
				return err
			}
			if state == nil || state.Disabled || state.TextBytes == 0 {
				return errors.New("clip needs --bytes N or an enabled installation with --context-bytes")
			}
			limit = state.TextBytes
		}
		if headTail {
			return clipHeadTail(os.Stdin, out, limit)
		}
		return clip(os.Stdin, out, limit)
	}
	fmt.Fprintf(out, "OMV %s %s  |  Vibe CLI >= %s  |  %s\n", version(), edition, minVibeVersion, base)
	if err := checkDirs(base); err != nil {
		return err
	}
	var created, cleanup createdDirs
	if cmd == "disable" || cmd == "uninstall" || cmd == "doctor" {
		warnOtherScope(out, base, *user)
	}
	if !dry && cmd != "doctor" {
		defer func() { result = errors.Join(result, cleanup.cleanup(base)) }()
		if cmd == "install" && !upgrading {
			if err := os.MkdirAll(filepath.Dir(base), 0700); err != nil {
				return err
			}
			if err := ensureDir(base, &created.Base); err != nil {
				return err
			}
			cleanup.Base = created.Base
		} else if _, err := os.Lstat(base); os.IsNotExist(err) {
			return errors.New("no managed installation")
		}
		lock := filepath.Join(base, ".omv-slim.lock")
		if err := os.Mkdir(lock, 0700); err != nil {
			return fmt.Errorf("cannot acquire install lock: %w", err)
		}
		defer func() { result = errors.Join(result, os.Remove(lock)) }()
	}
	prev, err := inspect(base)
	if err != nil {
		return err
	}
	if cmd == "doctor" {
		reportDiscovery(out, base, *user, prev)
	}
	if upgrading && prev == nil {
		return errors.New("no managed installation at this target. Check the original account, VIBE_HOME and scope. Use install only for a new target")
	}
	if cmd == "install" && prev != nil && !atLeast(version(), prev.Version) {
		return fmt.Errorf("cannot upgrade %s to %s. Use a matching or newer bundle", prev.Version, version())
	}
	if cmd != "install" && prev == nil {
		return errors.New("no managed installation")
	}
	if cmd == "uninstall" {
		if dry {
			fmt.Fprintln(out, "Would remove the verified OMV installation.")
			return nil
		}
		if err := replace(base, prev, nil, os.Rename); err != nil {
			return err
		}
		cleanup = prev.Created
		fmt.Fprintln(out, "Removed OMV. Start a new host session.")
		return nil
	}
	if cmd == "disable" || cmd == "enable" {
		disabled := cmd == "disable"
		if prev.Disabled == disabled {
			fmt.Fprintf(out, "Already %sd. No changes made.\n", cmd)
			return nil
		}
		if err := checkVacant(base, prev.roots(), disabled); err != nil {
			return err
		}
		if dry {
			fmt.Fprintf(out, "Would %s OMV. No changes made.\n", cmd)
			return nil
		}
		if err := toggle(base, prev, os.Rename); err != nil {
			return err
		}
		fmt.Fprintf(out, "OMV %sd. Start a new host session.\n", cmd)
		return nil
	}
	if prev != nil && prev.Disabled {
		if cmd == "doctor" {
			fmt.Fprintf(out, "OMV %s disabled. %d stored files verified. Use enable to restore.\n", prev.Version, len(prev.Files))
			return nil
		}
		return errors.New("OMV is disabled. Run enable before updating")
	}
	if delivery == "" {
		delivery = pluginDelivery
		if prev != nil {
			delivery = prev.Delivery
		}
	}
	if delivery != pluginDelivery && delivery != skillOnly {
		return errors.New("expected --delivery plugin or skill-only")
	}
	standalone := delivery == skillOnly
	if standalone && (contextChanges["oracle"] > 0 || contextChanges["fixer"] > 0) {
		return errors.New("skill-only uses the current model. Specify a single context limit")
	}
	if standalone && (onlySet || len(changes) > 0 || explicit) {
		return errors.New("skill-only uses the host model and has no plugin, role overrides or packs")
	}
	fmt.Fprintf(out, "Delivery: %s.\n", delivery)
	if byteLimit < 0 {
		byteLimit = 0
		if prev != nil {
			byteLimit = prev.TextBytes
		}
	}
	manual := windows{}
	models := aliases{}
	if prev != nil {
		if only && !prev.PluginOnly && prev.Delivery != skillOnly {
			return errors.New("uninstall before changing installation mode")
		}
		if prev.Delivery != skillOnly || !onlySet {
			only = prev.PluginOnly
		}
		if harness == "" {
			harness = prev.HarnessConfig
		}
		if !explicit {
			selected = prev.Packs
		}
		if mode == "" {
			mode = prev.Mode
		}
		maps.Copy(manual, prev.Contexts)
		models = maps.Clone(prev.Models)
		if models == nil {
			models = aliases{}
		}
	}
	if harness == "vibe" {
		harness = ""
	}
	if mode == "" {
		mode = "auto"
	}
	for role, value := range changes {
		if models[role] != value {
			delete(manual, role)
		}
		if value == "" {
			delete(models, role)
		} else {
			models[role] = value
		}
	}
	for role, n := range contextChanges {
		if n == 0 {
			delete(manual, role)
		} else {
			manual[role] = n
		}
	}
	files, err := render(only, models)
	if err != nil {
		return err
	}
	if preview != nil {
		*preview = installPlan{
			Delivery: delivery, Hooks: !standalone && mode == "auto", HarnessConfig: harness, Version: version(), Edition: edition, VibeCLI: minVibeVersion, Directory: base,
			Scope: "project", Mode: mode, PluginOnly: only && !standalone, InspectAgent: !only && !standalone, TextBytes: byteLimit, Models: models, Contexts: manual,
			Packs: append([]string{}, selected...), Roles: map[string]windowPreview{},
		}
		if *user {
			preview.Scope = "user"
		}
		if prev != nil {
			preview.Previous = prev.Version
			preview.PreviousDelivery = prev.Delivery
		}
	}
	hasShortcut := prev != nil && prev.Files[shortcutFile] != ""
	if !hasShortcut && cmd == "install" {
		hasShortcut = checkVacant(base, []string{shortcut}, false) == nil
	}
	if standalone && !hasShortcut {
		return errors.New("skill-only requires a vacant skills/omv under a real skills directory. Existing skills are preserved")
	}
	tradeoff := ""
	if prev != nil && prev.Delivery != delivery {
		tradeoff = "Switch to Plugin. The standalone entry becomes a shortcut. Plugin support is required."
		if standalone {
			tradeoff = "Switch to Skill-only. Remove plugin commands, hooks and agents. Keep plugin settings dormant."
		}
		fmt.Fprintln(out, tradeoff)
	}
	if preview != nil {
		preview.Tradeoff = tradeoff
		preview.Shortcut = hasShortcut && !standalone
	}
	if hasShortcut {
		addShortcut(files)
	} else {
		fmt.Fprintln(out, "Shortcut /omv skipped. Check skills/omv and its parent. Existing skills are preserved. Use /omv:auto.")
	}
	if standalone {
		files = standaloneFiles(files)
	}
	if err := configure(files, base, *user, only, models, manual, byteLimit, mode, harness, out, preview); err != nil {
		return err
	}
	if !standalone {
		if err := addPacks(files, selected); err != nil {
			return err
		}
	}
	if preview != nil {
		preview.EntryPoints = entryPoints(files)
	}
	next := record(files, only, models)
	next.Delivery = delivery
	next.HarnessConfig = harness
	next.Packs = selected
	next.Contexts = manual
	next.Mode = mode
	next.TextBytes = byteLimit
	if standalone {
		fmt.Fprintln(out, "Standalone skill only. Plugin settings are inactive.")
	} else if len(selected) > 0 {
		fmt.Fprintln(out, "Optional skill packs:", strings.Join(selected, ", "))
	} else {
		fmt.Fprintln(out, "Core skills only.")
	}
	// New roots on upgrade are unowned until the transaction succeeds.
	var additions []string
	for _, root := range next.roots() {
		if prev == nil || !slices.Contains(prev.roots(), root) {
			additions = append(additions, root)
		}
	}
	if err := checkVacant(base, additions, false); err != nil {
		return err
	}
	same := prev != nil && prev.Mode == mode && prev.Delivery == delivery && slices.Equal(prev.Packs, selected) && maps.Equal(prev.Models, models) && prev.Version == next.Version && prev.HarnessConfig == next.HarnessConfig && prev.TextBytes == next.TextBytes && maps.Equal(prev.Files, next.Files) && maps.Equal(prev.Contexts, next.Contexts)
	if same && mode == "auto" && !standalone {
		if err := checkExecutable(filepath.Join(base, runtimePath())); err != nil {
			if cmd == "doctor" {
				return err
			}
			same = false
		}
	}
	if cmd == "doctor" {
		if !same {
			return fmt.Errorf("installed %s differs from this bundle or the current context settings. Preview upgrade with the original target", prev.Version)
		}
		fmt.Fprintf(out, "OK: %d managed files verified.\n", len(files))
		if standalone {
			return skillStatus(out)
		}
		commands := pluginCommands(files)
		fmt.Fprintln(out, "Installed commands:", strings.Join(commands, " "))
		if hasShortcut {
			fmt.Fprintln(out, "Shortcut: /omv (same workflow as auto)")
		}
		for _, role := range []string{"omv", "fixer", "oracle"} {
			if alias := models[role]; alias != "" {
				fmt.Fprintf(out, "Model %s = %s\n", role, alias)
			}
		}
	} else if dry {
		if preview != nil {
			preview.Changes = !same
			preview.Count = len(files)
			if asJSON {
				return json.NewEncoder(writer).Encode(preview)
			}
		}
		if upgrading {
			fmt.Fprintf(out, "Upgrade %s -> %s. Would change: %t. No changes made.\n", prev.Version, version(), !same)
		} else {
			fmt.Fprintf(out, "Would install %d files. No changes made.\n", len(files))
		}
		return nil
	} else if same {
		fmt.Fprintln(out, "Already installed. No changes made.")
	} else {
		if prev != nil {
			next.Created = prev.Created
		} else {
			next.Created = created
		}
		if !standalone {
			if err := ensureDir(filepath.Join(base, "plugins"), &created.Plugins); err != nil {
				return err
			}
			cleanup = created
			if !only {
				if err := ensureDir(filepath.Join(base, "agents"), &created.Agents); err != nil {
					return err
				}
			}
			cleanup = created
			next.Created.Plugins = next.Created.Plugins || created.Plugins
			next.Created.Agents = next.Created.Agents || created.Agents
		}
		if hasShortcut {
			if err := ensureDir(filepath.Join(base, "skills"), &created.Skills); err != nil {
				return err
			}
			cleanup = created
			next.Created.Skills = next.Created.Skills || created.Skills
		}
		data, err := json.MarshalIndent(next, "", "  ")
		if err != nil {
			return err
		}
		files[receipt] = append(data, '\n')
		if err := replaceLayout(base, prev, next, files, os.Rename); err != nil {
			return err
		}
		cleanup = createdDirs{}
		if prev != nil && prev.Version != next.Version {
			fmt.Fprintf(out, "Upgraded OMV %s -> %s. %d managed files.\n", prev.Version, next.Version, len(next.Files))
		} else {
			fmt.Fprintf(out, "Installed %d managed files.\n", len(next.Files))
		}
	}
	if standalone {
		return skillStatus(out)
	}
	if harness != "" {
		fmt.Fprintln(out, "Start a fresh session with your harness. Check its plugin directory, commands, hooks and live context usage.")
	} else if only {
		fmt.Fprintln(out, "Start a new Vibe session.")
	} else {
		fmt.Fprintln(out, "Start a new session: vibe --agent omv")
		fmt.Fprintln(out, "Restricted inspection: vibe --agent omv-inspect")
	}
	if hasShortcut {
		fmt.Fprintln(out, "Try /omv followed by your task, or use /omv:auto.")
	} else {
		fmt.Fprintln(out, "Try /omv:auto followed by your task.")
	}
	fmt.Fprintln(out, "Session loading unverified. Check /plugins for omv and /omv: for commands in a fresh session.")
	return nil
}

// A project plugin can mask a separate user installation. Do not edit it.
func warnOtherScope(out io.Writer, base string, user bool) {
	other, scope := vibeHome(), "user"
	if user {
		other, scope = ".vibe", "current project"
	}
	if other == "" {
		return
	}
	dir, err := filepath.Abs(other)
	if err != nil || dir == base {
		return
	}
	for _, name := range []string{plugin + "/plugin.json", primary, inspector} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			fmt.Fprintf(out, "Note: another OMV path exists at %s scope (%s). It may still load. Check /plugins in a fresh session.\n", scope, dir)
			return
		}
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "checkpoint-hook" {
		checkpointHook(os.Stdin, os.Stdout)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "context-hook" {
		hook(os.Stdin, os.Stdout)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "spawn-hook" {
		spawnHook(os.Stdin, os.Stdout)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "usage-hook" {
		usageHook(os.Stdin, os.Stdout)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "tool-hook" {
		toolHook(os.Stdin, os.Stdout)
		return
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "omv:", err)
		os.Exit(1)
	}
}
