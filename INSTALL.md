# Agent installation guide for Oh My Vibe Slim

Use this guide when the user asks you to install, update, configure, disable, enable or remove OMV. For disable, enable or removal, resolve only the destination and skip to the last section. Conduct the interview in their language. Skip answered questions. Do not start an installation just because you found this document.

**Using a terminal yourself?** Run `omv setup` or `omv setup --lang zh-CN` for the interactive installer. Enter an existing project root or `user`. Press Enter to keep the proposed windows, type limits such as `256k oracle=128k`, or type `auto` to clear all manual token limits. Review the result before saying yes. Use `setup --dry-run` for a preview. For an agent working through chat, follow the steps below using non-interactive commands.

Identify the actual host first. For a custom harness use the dedicated procedure in section 2. Skip the official `vibe --version` check and default path assumptions. Reuse recorded settings for an existing target.

**Long tasks.** No extra dependency or storage is required. For Skill-only, check a plan, review and authorized change separately. If possible force a compaction and recheck one literal ID and a cancelled action. If local commands are supported, offer the optional `docs/skill_host.py` example, `omv route`, `omv handoff` (read-only deterministic snapshot of git status/diff, optional checkpoint, evidence and recent spill IDs) and `omv context` with `inline: true`. Keep project `AGENTS.md` short (Vibe injects it into subagents too; move reference docs to skills/ or docs/). Do not enable persistence during installation. Plugin Auto installs five non-strict hooks: `pre_agent` (context), `pre_tool` (spawn-guard for `agents.spawn` briefs), `post_tool` (tool-guard), `post_llm` (usage) and `post_agent` (checkpoint). A separately chosen private `OMV_MEMORY_DIR` (0700, outside the project) enables `omv memory` and `post_agent` short unverified notes from the primary omv agent. Adding `OMV_SPILL=1` additionally opts in to redacting and spilling oversized plain-text `bash`/search outputs into `$OMV_MEMORY_DIR/spills/` with pure-Go BM25 retrieval (`omv spill list|read|search|purge`). Verify save and recall separately. Use `forget` / `spill purge` before disabling or removing if requested. See docs/adaptive-context.md.

## 1. Locate the offline installer

- Check the OS and architecture. Use `uname -sm` on Unix. In a release ZIP choose `bin/omv-<os>-<arch>` with `linux`, `darwin` or `windows`, and `amd64` for x86_64 or `arm64` for aarch64. Windows binaries end in `.exe`. The standalone Linux file works without the ZIP.
- Verify the matching release checksum when provided. Use `sha256sum -c FILE.sha256` on Linux, `shasum -a 256 -c FILE.sha256` on macOS or compare `Get-FileHash -Algorithm SHA256` on Windows. Stop on a mismatch. Restore the executable bit on Unix with `chmod u+x` if needed.
- A source checkout has no release binary. If Go 1.24+ is already available, build the self-contained core at the repository root with `GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -o ./omv .` on Unix. On Windows set those environment variables for the build process and use `go build -mod=vendor -o omv.exe .`. If you cannot build offline, ask for the matching release file.
- In the examples, `OMV` is the absolute path to the executable. Run `"$OMV" version` to check the edition. Check `vibe --version` if available. The minimum supported version is Mistral Vibe CLI 3.2.7. If Vibe is missing or older, you can stage OMV files. Report that the runtime requirement is unmet. Never install other software, contact a model provider or ask for keys as part of this procedure.

## 2. Resolve the destination

Ask only if missing. **“Should I install for one project or your user account? For a project, which existing project root should I use?”**

| User choice | Target arguments | Result |
| --- | --- | --- |
| Project | `--project "$PROJECT"` | `<project>/.vibe/` |
| Current user | `--user` | `$VIBE_HOME` or `~/.vibe/` |
| Custom Vibe home | Set `VIBE_HOME` for the chosen commands and use `--user` | That exact directory. Vibe must use the same environment. |

Resolve the project to an absolute path. Never pass the inner `.vibe` directory, guess the extraction folder, or give both target options. If the path is missing or ambiguous, ask for the correct root before writing. Pass values as separate arguments. Never evaluate user input as shell code. Preserve paths with spaces. Use the same target and environment throughout.

### Detect capabilities before recommending delivery

Identify the actual executable, account, working directory and policy. Report plugin loading, standalone discovery, skill invocation, hooks, current context usage and delegation separately with local evidence and supported, unsupported or unverified status. A version, a directory, one failed test or missing Python cannot decide support. Never substitute another executable.

- With authorization for a trusted Vibe-compatible CLI, Python 3.9+ and loopback, run `"$OMV" detect --harness "$EXE" --json`. Interactive setup accepts `--detect "$EXE"`. The isolation limits below apply. The probe checks a skill in a clean temporary home first, then the plugin independently. It disables delegation. Verify the deployment separately.
- For other hosts use actual local listings, invocations and explicit host policies. Pass only short verified observations on stdin to `"$OMV" detect --observations --json`. This summarizes supplied evidence without executing a host. Keys are `plugin`, `skill_discovery`, `skill_invocation`, `hooks`, `live_usage` and `delegation`. Missing entries remain unverified. Omit logs, credentials and config contents.

```json
{"skill_discovery":{"status":"supported","evidence":"Local listing includes the test skill"},"skill_invocation":{"status":"supported","evidence":"Current session expanded the test skill"}}
```

Prefer **Plugin** for confirmed plugin loading. Recommend **Skill-only** if plugins are unavailable or unverified and standalone discovery and invocation both work. If neither is confirmed, explain the gap and ask only for the smallest missing check. Honor an explicit choice and explain unverified items. Check the supplied installer's `--help` for available options.

- Include `--delivery plugin` or `--delivery skill-only` on both fresh preview and apply. Fresh examples below without a delivery flag keep the legacy Plugin default. `--plugin-only` still requires plugins and omits the two primary agents. Auto workflow routing is independent of `--mode auto|static` budgeting.
- For Skill-only confirm the actual invocation and the root containing `skills/omv/SKILL.md`. Use the parent of `skills/` as `VIBE_HOME` for user scope. Project scope uses the project's `.vibe`. Stop on a layout mismatch. For a custom host use `--harness-config manual --context 200k` with the real window or supply a config path. Skip plugin questions, role overrides, packs, `--plugin-only` and delegation. One session model suffices. Auto budgeting uses host-visible occupancy if available, otherwise mark usage unknown, use narrow excerpts and checkpoint between phases. Keep static budgeting optional.
- Retain the receipt's delivery and source on upgrade. Supply `upgrade --delivery` only for an explicit switch. Report `previous_delivery`, `delivery`, `entry_points`, `installs_hooks` and `tradeoff`. Switching to Skill-only retires managed plugin and agent files and keeps plugin settings dormant until switching back. Stop on a conflicting standalone skill or changed files. Respect preview-only requests.
- For Skill-only skip plugin-specific checks below. Report doctor, fresh-session discovery, actual invocation, window and usage sources and model behavior separately. Use the host's supported invocation, which may differ from a slash command. Check read-only routing and cancellation on resume. Files and an isolated probe alone cannot confirm the deployed session.

### Interview and checks for a custom harness

1. For Plugin only, ask for missing information. **“Which account and executable launch the harness? Which root does it scan for plugins/, skills/ and agents/? What is the absolute path of its effective TOML or JSON config? Send only the path, never file contents or keys.”** Source code is unnecessary. Confirm user scope or a project using `.vibe`. For user scope, set `ROOT` to the directory containing `plugins/` and `CFG` to the config file. They can be separate. Stop and explain a layout mismatch before writing to an unrelated official Vibe directory.
2. Run the first line to preview. For a managed target substitute `upgrade` and omit `--harness-config` to retain the source. Use the same `VIBE_HOME` and `--user` throughout. For a project use `--project "$PROJECT"`. The interactive equivalent is `VIBE_HOME="$ROOT" "$OMV" setup --harness --user`. Enter the path or `manual`.

```sh
VIBE_HOME="$ROOT" "$OMV" install --user --harness-config "$CFG" --dry-run --json
VIBE_HOME="$ROOT" "$OMV" install --user --harness-config "$CFG"
VIBE_HOME="$ROOT" "$OMV" doctor --user
```

3. Report the preview before applying section 4. Inspect `harness_config`, `settings_unreadable` and each role's `source`, `window_tokens` and `unknown`. Use a local regular file up to 4 MiB without a file symlink. OMV reads the selected file locally and applies the smallest relevant window. Report which limits were detected, supplied manually or inherited. Ask only about missing or conflicting values. The receipt and auto policy retain the absolute path. Consider path privacy in shared projects.
4. For unsupported, unreadable, layered or unknown configurations, check the path and ask **“Which alias is active and what total token window does the server actually allow? Do the roles share it? Are there separate limits or a compaction threshold?”** Label an unknown 128K fallback explicitly. Replace both occurrences of `--harness-config "$CFG"` with `--harness-config manual --context 200k` and optionally add `--context oracle=64k`. A smaller manual cap can also accompany a config path. Separate the token window from output limits, byte caps and compaction. The host controls compaction. Restore native discovery with `--harness-config vibe`. Manual limits persist independently.
5. **Optional offline test.** With authorization to run a trusted CLI, loopback access and Python 3.9+ available, run `"$OMV" probe --harness "$EXE" --json`. Supply one executable without arguments. The probe uses a temporary home, synthetic config, fake key and streaming fixture on 127.0.0.1. The CLI must support `-p`, `--session-id`, `--resume`, `--model` and local provider support. A harness may ignore these settings. For strict isolation run inside a sandbox allowing only loopback. Install, upgrade, doctor and hooks need no Python.
6. Report individual `checks` and `issues`. Only `pass` exits zero. `partial` means mixed results, `fail` observed mismatches with no passes, and `unverified` insufficient observations. Leave missing Python, launch or CLI support unverified. This test cannot establish deployment settings, permissions, tool calls, delegation or model quality. Keep permissions and mode unchanged unless requested.

**Deployment verification.** Still follow section 5 with the actual launcher, environment and equivalent UI. Where authorized and safe diagnostics exist, check the active window and current occupancy through resume, switching to a smaller model and compaction with updated constraints. Expect a narrow-output hint at 40% for windows up to 256K, a tighter budget and handoff at 50%, and a stop on optional work at 75%. Report missing usage. If hooks are unavailable propose a preview with `--mode static`. This cannot fix missing plugin discovery. Example report — “Files verified, plugin loaded, manual 200k cap, synthetic checks 9/10, deployed compaction unverified. Next check the host hook.”

### Choose a fresh install or an in-place upgrade

Check the account and shell used to launch Vibe. On Linux use `id -un`, `command -v vibe` and `printf '%s\n' "${VIBE_HOME:-$HOME/.vibe}"`. Avoid sudo and temporary homes. In the Linux tarball, `OMV` can be the absolute path to `install.sh`, which selects the architecture. With a standalone download use that executable directly.

For upgrades use the **new** bundle's `upgrade` on the original explicit target. It requires a managed receipt and refuses downgrades. Keep the old installer and previous choices. Avoid concurrent tasks using old hooks. If you are running inside Vibe, deliver the report and fresh-session instructions without terminating the user's session. For an install request, preview `install` on the chosen scope. A nonempty `previous_version` means an existing installation. Explain this and use the upgrade procedure. Skip the model interview when retaining settings. Add only requested changes and preview again. A difference between a new bundle and the old files in `doctor` does not warrant uninstalling.

**User upgrade example.** For project scope replace every `--user` with `--project "$PROJECT"`. Run each command separately and check its exit status. Start with just the preview.

```sh
"$OMV" upgrade --user --dry-run --json
```

Check `previous_version`, `version`, `scope`, `directory`, `shortcut` and the settings in section 3. Tell the user the old and proposed versions, target, retained settings and additions before writing. If `shortcut` is false, report that existing skills will be preserved and recommend `/omv:auto`. Stop for a failed preview, wrong destination or preview-only request. Wait for confirmation when requested. Once authorized, run the first line only when `would_change` is true. Always run the second line after a successful change or a matching preview.

```sh
"$OMV" upgrade --user
"$OMV" doctor --user
```

Repeat the upgrade preview. Confirm `previous_version` matches the new version and `would_change` is false. Compare mode, plugin-only status, packs, model aliases, token limits and byte cap to the agreed plan. Continue to section 5.

| Problem | Response |
| --- | --- |
| Missing managed installation | Check the original account, VIBE_HOME, project root and `.omv-slim.json`. Manual copies have no receipt. Never switch scopes, fabricate a receipt or fall back to install automatically. |
| Disabled installation or pack mismatch | Explain that enable must precede an upgrade. Restore only when authorized. Use the new with-packs installer to retain packs. Never silently pass `--with none`. |
| Local edits, agent name conflict, lock or failed write | Report the step and path. Preserve the files. Check for another process before inspecting `.omv-stage-*` backups and the original target. Never force removal or assume rollback succeeded. |

## 3. Preview a fresh install and ask for missing model information

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
```

For user scope replace the project pair with `--user` in every command. On PowerShell call the executable with `& $OMV`. On success stdout is a single JSON object. On failure stop, explain the diagnostic and keep existing files intact. Do not parse a failed command as a plan.

- `vibe_cli` is the minimum version OMV supports. Check `directory`, `shortcut`, `previous_version`, `mode`, `plugin_only`, `packs`, `model_overrides`, `context_overrides`, `context_bytes`, `roles` and `would_change`. `settings_unreadable` signals a fallback. Do not dump configuration files, environment variables or transcripts into chat.
- One tool-capable session model covers all roles. On a fresh install, omit `--model` and keep automatic per-turn budgets unless the user requests overrides. For a separate reviewer or writer ask for an existing Vibe **alias** only if needed. Add `--model oracle=review`, `--model fixer=code` or `--model omv=lead` with actual aliases and preview again. A blank alias such as `--model oracle=` restores inheritance.
- For each distinct model with `unknown: true`, ask once. **“What context window does this model actually support in tokens? For example 256k, 262144 or 1m. If unsure, I can leave it automatic with a 128K fallback.”** Skip inherited roles. A fallback is an estimate. If the user accepts automatic sizing, omit `--context`. On upgrade, omit flags to retain prior choices.
- Use `--context 256k` for the primary role or repeat `--context oracle=128k` and `--context fixer=64k` as needed. These are working limits. A smaller detected window wins. Decimal K/M or exact integers from 16,000 to 100,000,000 are accepted. Use `--context auto` only to clear all saved token limits, or `--context oracle=auto` to clear one.
- For a known 200,000-token window use `--context 200k`. All roles can share one model. Add `--context-bytes 200KiB` only if the user also wants a text limit. In setup enter `200k bytes=200KiB` on one line. This asks for at most 204,800 UTF-8 bytes per excerpt, brief or result. Bytes have no fixed conversion to tokens. The byte limit leaves the provider window and Vibe compaction threshold unchanged. A preview with `context_bytes` equal to zero has no byte limit. Upgrades retain it. Clear it separately with `--context-bytes auto` or `bytes=auto` in setup.
- Leave `--mode auto` for per-turn adjustment. For Plugin without hooks consider `--mode static`. A fresh `--plugin-only` install omits both OMV primary agents. Never switch scope or remove a prior installation silently.
- The core needs no other skills. If previous OMV packs are detected, use the with-packs edition to retain them. Only use `--with none` if the user requests removal of those managed copies. Leave independently installed skills untouched.

## 4. Apply a fresh installation

Repeat the JSON preview with the final options. Summarize the resolved directory, scope, mode, model choices, window limits and changes. Resolve discrepancies with the user and wait for confirmation if requested. If the request is for a preview, stop here. If installation is authorized and choices are settled, run the same command without `--dry-run --json` and then run `doctor`. Skip the write when `would_change` is false.

Example for a project using the session model and automatic budgets.

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
```

## 5. Verify and report for both installs and upgrades

For Skill-only follow section 2. The following checks apply to Plugin.

1. **Local files.** Check the exit status of `doctor`, version, target manifest, `OK: … managed files verified` and installed commands. A disabled copy, version mismatch or damaged file cannot pass active installation checks. Check hook execution permissions in auto mode. Share the outcome before testing a session.
2. **Discovery conditions.** Doctor tries `vibe --version` and inspects configuration fragments, user settings, relevant trusted project settings and environment switches. Surface warnings even on exit 0. Check missing or old CLI, `disabled_plugins`, skill filters, shadowing and trust. User plugins require no project trust. For project plugins start in the trusted target directory. Leave trust, switches and admin policy untouched.
3. **Fresh session.** When session testing is authorized and interactive access is available, launch plain `vibe` in the actual environment without `--resume` or `--continue`. Confirm omv is loaded in `/plugins`. Type `/omv:` and check completions for auto, plan, deepwork, review and swarm. Check `/omv` separately if `shortcut` was true. This standalone skill alone cannot establish plugin discovery. In auto mode check `/hooks` for `omv:context` and `omv:tool-guard`. Static mode needs neither. If anything is missing report the observation and recheck environment, folder and switches before considering a reinstall.
4. **Optional model test.** Only with permission to use the configured offline model, try `/omv Explain the test entry point without editing` or `/omv:auto` if the shortcut was skipped. Full installations can also start `vibe --agent omv` or restricted `vibe --agent omv-inspect`. Plugin-only installs keep the existing primary agent. Never activate Swarm during verification. If interactive access or authorization is missing, mark the checks unverified and provide the short session steps above.
5. **Final report.** Use the user's language and actual observations. Never include raw configuration, secrets or logs. Even on failure, report what changed, what was preserved and the next step.

> Outcome — fresh install or upgrade, previous → new version, edition, scope and absolute target.
>
> Settings — mode, agents, model inheritance, budgets, packs and shortcut availability.
>
> Verification — local files and warnings. Report plugin, completions, hooks and model test separately as passed, failed, unverified or inapplicable.
>
> Next step — exact launch command and one read-only example, or the blocker and remedy.

## Disable, enable and uninstall

Use the original installer with the requested command `disable`, `enable` or `uninstall` and the same target `--project DIR` or `--user`. Preview with `--dry-run`. Stop for a preview-only request. Otherwise check the target and repeat without that flag. Use `doctor` after a toggle. Uninstall works while disabled. Enable before upgrading. Preserve local changes and report any conflict path.

Close sessions using this installation before making changes. Check `/plugins` and `/hooks` in a fresh default Vibe session. Another scope can supply a plugin of the same name. Vibe trust and disable policies still apply. Uninstall removes verified active or parked files, the receipt and recorded empty directories. It preserves user content, legacy directories of unknown origin and Vibe's shared snapshots and session history.
