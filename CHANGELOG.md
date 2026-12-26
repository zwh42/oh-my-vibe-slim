# Changelog

## 1.14.0 · 2026-12-26

- Add context-isolated, review-only priority files (`.vibe/omv-watchdog.md` or `WATCHDOG.md`, inspired by Oh My Pi's `WATCHDOG.md` without background daemons or a mandatory second model). Normal coding turns receive zero extra bytes; `pre_agent` points `/omv:review`, `omv-inspect`, and `omv:oracle` turns to the watchdog file, and `spawn-guard` injects a secret-redacted, head-tail-clipped excerpt directly into `omv:oracle` spawn briefs.
- Upgrade `omv:oracle`, `omv-inspect`, `omv:review`, and `omv:deepwork` (shared across Plugin and Skill-only playbooks) with a 2–3 focused read/grep call budget for quick checks, anti-noise rules (never restate parent-seen build/test/lint errors, police scope/diff size, or raise unsolicited backwards-compatibility concerns), and a 3-tier severity contract (`[blocker]` / `[concern]` / `[nit]`) requiring direct evidence for any `[blocker]`.
- Extend `omv doctor` to report project-local watchdog priority files (and warn when exceeding 8192 bytes) and recommend moving review-only rules out of oversized `AGENTS.md` files.

## 1.13.1 · 2026-12-25

- Redesign `README.md` and `README.zh-CN.md` with compact `shields.io` status badges (Release, CI, npm, PyPI, Go, Mistral Vibe `>=3.2.7`, MIT License), an upfront overview and Quick Start, structured agent/workflow/utility tables, and collapsible `<details>` sections while preserving the original project banner and all offline/PyPI link checks.

## 1.13.0 · 2026-12-24

- Extract actual `auto_compact_threshold`, `max_output_tokens`, `agent_max_output_tokens`, `max_subagents` and `max_concurrent_subagents` values from Vibe configuration files and environment overrides to tighten budgets, reader caps, early compaction warnings and spill thresholds for weaker or constrained-window models.
- Add a non-strict `pre_tool` `spawn-guard` hook on `agents.spawn` that appends concise single-task scope and role/config-bounded return contracts without injecting unsupported `context` fields on Vibe 3.2.7–3.2.9 CLI (downgrading explicit caller-supplied `forked` context to `fresh` unless `[allow-fork]` is set).
- Add read-only `omv handoff` (Vibe config summary, `git status`/`diff --stat`, optional checkpoint, evidence summary and recent spill IDs, bounded with `clipHeadTail`).
- Add double-opt-in private output spilling and pure-Go bilingual BM25 search (`OMV_MEMORY_DIR` + `OMV_SPILL=1`, `omv spill list|read|search|purge`) for oversized plain-text `bash`/search successes with secret redaction on both disk and preview, `pre_agent` role mapping, symlink-canonicalized scope hashing and FIFO quota pruning. Never replaces errors, timeouts, `read_file`, `edit`, `write_file`, `agents.*` or `run_typescript`.
- Add a read-only `doctor` tip when a project `AGENTS.md` exceeds 8192 bytes, and concise `run_typescript` filtering / `omv handoff` guidance in core skills. Verified against both Mistral Vibe CLI 3.2.7 and 3.2.9 (`harness 0.1.53`).

## 1.12.0 · 2026-12-23

- Shorten the shared selector and work instructions. Add a bilingual offline route hint for the latest request. Keep Swarm explicit and planning and review read-only.
- Carry literal identifiers, corrections and cancellations through ongoing work. Add opt-in local checkpoint storage scoped to installation, session and worktree. Plugin Auto can recall a bounded advisory note for the primary omv agent.
- Add an optional history token ceiling, keyed facts and single-workflow guidance to context v1. Include a no-plugin host example in both offline editions. Standalone Markdown still works on its own.

## 1.11.0 · 2026-12-23

- Check host capabilities with isolated or reported evidence. Add Skill-only delivery with local playbooks, conflict checks and reversible lifecycle operations. Upgrades preserve delivery unless explicitly switched.
- Route tasks by outcome from a shared auto workflow. Keep planning and review read-only. Share window limits, pressure and checkpoint guidance with standalone skills.
- Add per-response input pressure notices for OMV primary agents and a stateless context projection API for cooperating hosts. The host owns history and compaction.
- Run PyPI publishing as a separate job so retries leave GitHub and npm releases intact.

## 1.10.0 · 2026-12-23

- Support custom harnesses via `setup --harness`, a retained TOML/JSON or manual source, optional session-bound `omv_context` usage and an opt-in loopback CLI probe. Keep read-only constraints and byte limits early in the compacted review skill.
- Add a managed `/omv` shortcut generated from `/omv:auto` and preserve existing skills on conflict. Disable, enable and removal cover both entry points.
- Add `upgrade --user` and `upgrade --project DIR` with JSON previews, explicit target and downgrade checks, retained settings and an upgrade prompt in setup.
- Extend `doctor` with offline CLI version, trust, plugin switches and skill filter diagnostics. Both agent guides now require separate feedback on files, discovery, hooks and optional model testing.
- Publish 6 platform-specific static binary wheels to PyPI (`oh-my-vibe-slim`) via tokenless OIDC Trusted Publishing (`uvx oh-my-vibe-slim`, `pip install oh-my-vibe-slim`, or offline `pip install --no-index *.whl`).
- Add a root MIT `LICENSE` file (included in all release archives, npm packages, and PyPI wheels) and automatically warm the Go Module Proxy (`proxy.golang.org` / `pkg.go.dev`) on release.
- Configure compatibility checks against the minimum supported Mistral Vibe CLI 3.2.7 and the latest stable release across native Linux `amd64` and `arm64`.

## 1.9.1 · 2026-12-22

- Publish `oh-my-vibe-slim` automatically to public npmjs.org via tokenless GitHub Actions OIDC Trusted Publishing with `--provenance`, alongside GitHub Releases and GitHub Packages.
- Document tag-driven release triggers and multi-channel publishing conditions in `AGENTS.md`.

## 1.9.0 · 2026-12-22

- Slim and restructure all nine core agent and skill prompts (~21% smaller overall) with explicit tool-output hygiene, local-first single-model guidance, fixed per-ID verification tables and read-only `grep` for `omv:fixer` and `omv:oracle`.
- Extract model context windows from Vibe `config.toml` / `config.d/*.toml` (including alias or model-name lookup and project subdirectories). When no window is configured, `omv setup` prompts directly for the missing role and the runtime `pre_agent` hook instructs the coordinator to ask the user once on a fresh turn.
- Show live `Context used/window (%)` in `pre_agent`, read Vibe's `enable_subagents`, add a 40% narrow-output nudge for windows up to 256K, fall back safely on session metadata when a local server omits streaming token usage, and surface `auto_compact_threshold` suggestions for smaller local models in `doctor` and `setup`.
- Add a stateless, non-strict `post_tool` guardrail (`omv:tool-guard`) that stays silent on normal tool calls and flags nonzero shell exits (even when output contains `PASS`/`OK`), timeouts, truncation, denials and failed edits without storing logs.
- Upgrade `omv clip` with standalone `--bytes` and streaming `--head-tail` mode, add offline `omv diff-summary`, and include an offline local-model evaluation script (`scripts/eval_local.py`).
- Publish statically linked Linux offline `.tar.gz` bundles (baseline x86-64 and ARM64, zero glibc dependency, no `unzip` required, with `install.sh`) alongside standalone Linux binaries, cross-platform ZIPs and offline-capable npm packaging.

## 1.8.0 · 2026-12-22

- Add a single-reader 200K tier, optional UTF-8 limits in setup and install, and an explicit `clip` command. Preserve tighter manual limits when hook instructions disappear.
- Add offline `stamp` and `evidence` commands for per-item verdicts, retry decisions and diagnostic changes. Neither stores a session history.
- Preserve approval stops across skills. Resume by ID, recheck uncertain effects and drop cancelled actions. Reuse an active goal and focus high-risk review on one counterexample.
- Add the optional `vibe --agent omv-inspect` profile to full installs. Review files or supplied patches with restricted tools. Plugin-only installs keep the current primary agent.
- Record execution and acceptance separately for each requirement. Stop an unchanged approach after two equivalent failures. Check uncertain effects before retrying. These decisions remain workflow guidance.
- Keep Swarm exclusive to an explicit leading `/omv:swarm` for one request. Cover inline references, combined workflows and resumed sessions.
- Rerun the installer on the original target, run `doctor` and start a fresh session. Existing unmanaged inspector files block the upgrade.

## 1.7.1 · 2026-12-21

- Add manual-only `/omv:swarm` for independent investigations and a single verified result. Start the request with the command. Automatic routing stays unchanged.
- Allow up to 10 seconds for the adaptive context hook. A slow OS launch check could exhaust the previous three-second deadline and leave the first turn without its computed budget. Rerun the updated installer and open a fresh session to apply the change.

## 1.7.0 · 2026-12-21

- Disable and enable a managed installation offline without changing user settings. Remove active or disabled copies and the empty directories created during installation. Warn about another scope.
- Keep MCP, connectors and plugin tools in the parent. Check skill requirements and report missing evidence. A user-wide context hook no longer reads project configuration.

- Start with `/omv:auto` or describe the task to the OMV primary agent. Retain explicit plan, deepwork and review commands. Reuse selected external methods and their approval boundaries.
- Add focused clarification, per-requirement evidence, before/after diagnostics, risk checks and partial-write recovery to the core workflows.
- Prompt the coordinator to summarize unfinished work in chat at 50% context use. Keep static and plugin-only workflows available without a separate state store.

## 1.6.0 · 2026-12-21

- Add [AGENTS.md](AGENTS.md) and installation guides in [English](INSTALL.md) and [Chinese](INSTALL.zh-CN.md) to the repository and both offline ZIPs. Every standalone executable includes both guides via `omv guide`.
- Add `omv setup` with project or user selection, model window detection, optional role limits, a confirmation step and local verification. Use `--lang zh-CN` for Chinese or `--dry-run` to preview.
- Provide `install --dry-run --json` for agents with an explicit target, existing choices, per-role budget sources and unknown-window indicators. Both guided paths reject the installer directory and nested `.vibe` targets.

## 1.5.0 · 2026-12-21

- Publish self-contained Linux x86-64 and ARM64 core installers with individual SHA-256 checksums. The binaries match the offline ZIP and include runtime and parser license notices.
- Run both editions on native Ubuntu 24.04 x86-64 and ARM64 before publishing. Verify static linking, offline installation, shell hook execution and integration with the minimum supported Mistral Vibe CLI version.
- Detect non-executable adaptive helpers before activation. Report permission issues in `doctor` and restore lost execute bits when reinstalling. Document user and static installations for projects on noexec mounts in English and Chinese.

## 1.4.0 · 2026-12-21

- Ship a standalone core. Planning, implementation, review and per-turn budgets work without third-party skills. Core builds and release packaging work with the entire `extras/` directory absent.
- Keep direct composition with user-installed skills. The separate `with-packs` archive preserves the optional offline adaptations and `--with all` command.
- Protect existing packs during upgrades. Use the optional installer to retain them or explicitly select `--with none` to switch to core.
- Test both editions offline and run the core Vibe workflows in an isolated environment before introducing external skill fixtures.

## 1.3.0 · 2026-12-21

- Adjust OMV budgets at the start of each turn using Vibe's current model and last reported context usage. The installer enables auto mode by default.
- Step down one tier at 50% utilization and use the smallest tier at 75%. Restore larger budgets when usage falls. Handoffs respect the smaller role's allowance.
- Leave automatic compaction to Vibe in auto mode. Select `install --mode static` to keep the text-only 1.2 behavior. Existing limits, role assignments and packs survive upgrades.
- Bundle the [English adaptive context guide](docs/adaptive-context.md) and updated Chinese instructions in the offline release. Verify real Vibe model selection and resumed sessions with a scripted provider.

## 1.2.0 · 2026-12-21

- Detect model windows from local Vibe settings. Use `install --context 256k` or set separate budgets for the coordinator, Fixer and Oracle.
- Scale read-only concurrency and handoffs across five tiers. Show effective budgets and the source in `doctor` and `install --dry-run`.
- Scope native compaction to eligible custom model aliases and preserve configured thresholds. Verify 256K and 128K models in the same real Vibe CLI session using a scripted local provider.
- Bundle the TOML parser and its license for offline builds and installation. Existing pack and model selections survive upgrades.

## 1.1.0 · 2026-12-21

- Combine OMV workflows with existing Vibe skills while retaining explicit invocation and the selected method.
- Enable nine namespaced companion skills from pstack, Matt Pocock and Ponytail with `install --with all`. No download is required. The default install remains unchanged.
- Preserve the selected packs across upgrades, list installed commands in `doctor` and remove packs with `install --with none`.
- Verify combined slash commands, name collisions and manual-only invocation with the real Vibe CLI.

## 1.0.0 · 2026-12-21

Initial release with Mistral Vibe CLI 3.2.7 as the minimum supported version.

- Optional OMV coordinator, built-in Explore, scoped Fixer and read-only Oracle.
- Three workflows for planning, phased implementation and independent review.
- Standalone offline installers for macOS, Linux and Windows on arm64 and amd64, plus a transparent manual payload.
- Project and user installation, local integrity check, model selection, conflict protection and uninstall.
- Local integration fixture using the real CLI and scripted model responses.
