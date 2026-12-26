# [![Oh My Vibe Slim](docs/brand/oh-my-vibe-slim.webp)](docs/brand/swift.webp)

<div align="center">

**Offline-first adaptive workflow plugin & zero-dependency static installer for [Mistral Vibe CLI](https://github.com/mistralai/mistral-vibe)**

[![Release](https://img.shields.io/github/v/release/zwh42/oh-my-vibe-slim?style=flat-square&color=orange)](https://github.com/zwh42/oh-my-vibe-slim/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/zwh42/oh-my-vibe-slim/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml)
[![npm](https://img.shields.io/npm/v/oh-my-vibe-slim?style=flat-square&logo=npm&logoColor=white&color=CB3837)](https://www.npmjs.com/package/oh-my-vibe-slim)
[![PyPI](https://img.shields.io/pypi/v/oh-my-vibe-slim?style=flat-square&logo=pypi&logoColor=white&color=3775A9)](https://pypi.org/project/oh-my-vibe-slim/)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/zwh42/oh-my-vibe-slim)
[![Mistral Vibe](https://img.shields.io/badge/Mistral%20Vibe-%3E%3D3.2.7-FA520F?style=flat-square)](https://github.com/mistralai/mistral-vibe)
[![License: MIT](https://img.shields.io/github/license/zwh42/oh-my-vibe-slim?style=flat-square&color=2EA44F)](https://github.com/zwh42/oh-my-vibe-slim/blob/main/LICENSE)

**English** · [简体中文](README.zh-CN.md) · [Install Guide](INSTALL.md) · [Adaptive Context](docs/adaptive-context.md) · [Offline Releases](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [Changelog](CHANGELOG.md)

</div>

> [!NOTE]
> **Minimum supported plugin host version:** Mistral Vibe CLI **3.2.7**. One model with tool calling is enough — no extra models, cloud services, or external runtimes required.

## What Is Oh My Vibe Slim?

**Oh My Vibe Slim (OMV)** is a lightweight workflow plugin and standalone skill kit for **Mistral Vibe CLI** (and compatible skill hosts). It gives your primary agent disciplined routing, read-only planning and review, per-requirement evidence checks, optional specialist subagents, and per-turn adaptive context budgeting — all shipped inside a single zero-dependency static Go binary that installs completely offline.

### Highlights

- **One entry point, disciplined routing** — Type `/omv` (or `/omv:auto`) followed by your task. Questions, plans, and reviews stay read-only; bug fixes reproduce first; performance work measures a baseline; refactors verify parity.
- **Dual offline delivery** — Install as a full **Plugin** (namespaced commands, specialists, adaptive hooks) or **Skill-only** for hosts that only support standalone skills.
- **Adaptive context & spill recovery** — Automatically scales brief/result budgets and reader concurrency to your active model's window and live context pressure, with `omv clip`, `omv diff-summary`, `omv handoff`, and opt-in private `omv memory` / pure-Go BM25 `omv spill`.
- **Single-model & air-gap ready** — Works with one tool-calling model (with optional per-role `--model` overrides). Static binaries for Linux (`x86_64`/`arm64`), macOS, and Windows require zero network, root, or runtime dependencies to install.
- **Safe, reversible lifecycle** — Every mutation supports `--dry-run --json` previews, `doctor` diagnostics, setting-preserving `upgrade`, instant `disable`/`enable`, and clean `uninstall`. Never modifies `config.toml`, credentials, or approvals.

---

## Quick Start

### 1. Let your agent install it

Give your agent the extracted offline archive or this repository (both include [AGENTS.md](AGENTS.md), [INSTALL.md](INSTALL.md), and [INSTALL.zh-CN.md](INSTALL.zh-CN.md)), then paste:

```text
Read INSTALL.md and help me install Oh My Vibe Slim offline. Ask where to install it if I haven't specified a target. Detect model windows first and ask only about unknown ones. Show me the plan, wait for my confirmation, then install and run doctor.
```

### 2. Install via package managers (prebuilt static binaries)

All package managers ship self-contained static binaries with **zero postinstall downloads**:

```sh
# PyPI / Python (uvx or pip)
uvx oh-my-vibe-slim install --project "$PROJECT"
# or: pip install oh-my-vibe-slim && omv install --project "$PROJECT"

# npm / Node
npx oh-my-vibe-slim install --project "$PROJECT"
# or GitHub Packages: npx @zwh42/oh-my-vibe-slim install --project "$PROJECT"

# Go
go install github.com/zwh42/oh-my-vibe-slim@latest
```

> [!TIP]
> Replace `--project "$PROJECT"` with `--user` on every command for a user-level installation (`$VIBE_HOME` or `~/.vibe`). Add `--dry-run --json` to preview before writing, or run `omv setup` for the interactive terminal wizard.

### 3. Install from offline binary or archive

For air-gapped environments, download the standalone static binary or offline archive + `.sha256` from [GitHub Releases](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) (**choose the standalone core edition for normal use**):

| Platform | Apple Silicon / ARM64 | Intel / AMD x64 |
| --- | --- | --- |
| **Linux (standalone)** | [omv-linux-arm64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64) ([SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64.sha256)) | [omv-linux-amd64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64) ([SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64.sha256)) |
| **macOS (in ZIP)** | `bin/omv-darwin-arm64` | `bin/omv-darwin-amd64` |
| **Windows (in ZIP)** | `bin/omv-windows-arm64.exe` | `bin/omv-windows-amd64.exe` |

<details>
<summary><b>Linux air-gapped quick script &amp; tarball instructions</b></summary>

Check `uname -m` on the target host, transfer the matching binary and `.sha256` together, and run:

```sh
PROJECT="$HOME/Projects/my-app"
(
  set -e
  case "$(uname -m)" in
    x86_64) OMV=omv-linux-amd64 ;;
    aarch64|arm64) OMV=omv-linux-arm64 ;;
    *) echo "Unsupported architecture" >&2; exit 1 ;;
  esac
  sha256sum -c "$OMV.sha256"
  chmod u+x "$OMV"
  "./$OMV" install --project "$PROJECT"
  "./$OMV" doctor --project "$PROJECT"
  cd "$PROJECT"
  vibe --agent omv
)
```

- For an offline archive needing only `tar` and `gzip` (no `unzip`, zero glibc dependency, baseline x86-64 and ARM64), download `oh-my-vibe-slim-1.14.0-linux-offline.tar.gz` (or `-with-packs`) with its `.sha256`, extract with `tar -xzf`, and run `./install.sh install --project "$PROJECT"`.
- Print the offline guide or start the terminal wizard directly from the binary: `./omv-linux-amd64 guide en` or `./omv-linux-amd64 setup`.
- If the project is on a `noexec` mount, use `--user` on an executable filesystem or add `--mode static` to install without the adaptive hook.
- Linux releases are verified on native Ubuntu 24.04 x86-64 and ARM64 runners using isolated network namespaces and real Vibe CLI integration tests.

</details>

<details>
<summary><b>Offline ZIP (macOS / Windows / Linux) &amp; manual installation</b></summary>

Download `oh-my-vibe-slim-1.14.0-offline.zip` and its `.sha256` from Releases (GitHub's auto-generated source archives omit the executables). Verify before extracting (`shasum -a 256 -c` on macOS, `sha256sum -c` on Linux, `Get-FileHash` on Windows):

```sh
OMV="$PWD/bin/omv-darwin-arm64"
PROJECT="$HOME/Projects/my-app"
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
cd "$PROJECT"
vibe --agent omv
```

On Windows PowerShell: `./bin/omv-windows-amd64.exe install --project C:\work\my-app`. Binaries are not publisher-signed.

**Offline scope:** Core executables embed 10 payload files and generate the `/omv` shortcut when available. No downloads, background services, Go, Python, Node, MCP servers, or API keys are required to install. Configure Vibe and a local or remote tool-calling model separately.

**Manual copy (no installer):** Copy `payload/plugins/omv/` into `.vibe/plugins/omv/` and optionally copy `omv.toml` and `omv-inspect.toml` from `payload/agents/` into `.vibe/agents/`. For optional packs, merge `extras/<pack>/skills` and `licenses` into `.vibe/plugins/omv/` without replacing existing files. Manual copies have no receipt and use the 128K fallback.

</details>

### 4. Start using OMV in a fresh Vibe session

Open a **new** Vibe session in a trusted project, check `/plugins` for `omv` (and `/hooks` for `omv:context`), then type **`/omv` followed by your task** (or `/omv:auto`, or start `vibe --agent omv` and describe the task directly):

```text
/omv Explain why an empty filter returns nothing. Do not edit files.
/omv:auto Fix empty filters so they return all records. Preserve nonempty filters.
/omv:auto Review the current diff for pagination regressions.
```

---

## Choose Delivery Mode (Plugin vs Skill-only)

OMV checks the actual host before recommending a delivery route. Run `omv detect --harness /actual/executable --json` for an isolated loopback check of a trusted compatible CLI, or `omv detect --observations --json` for verified local observations. Detection never modifies your deployment.

| Confirmed host capability | Recommended delivery | Fresh install flag |
| --- | --- | --- |
| Plugin loading | **Plugin** — namespaced commands, specialists & optional hooks | `--delivery plugin` |
| Standalone skill discovery & invocation (plugin unavailable/unknown) | **Skill-only** — single skill directory + receipt via host invocation | `--delivery skill-only` |
| Neither route confirmed | Verify one entry point in a fresh session first | *(no recommendation yet)* |

```sh
# Example: Skill-only installation with a 200K context window
omv install --user --delivery skill-only --context 200k --dry-run --json
omv install --user --delivery skill-only --context 200k
omv doctor --user
```

Skill-only works with one model and no plugin, hook, external skill, or subagent dependency — even when the host cannot open supporting playbooks. Upgrades preserve your installed delivery mode by default; preview a switch with `omv upgrade --user --delivery skill-only --dry-run --json`.

<details>
<summary><b>Small models, long tasks &amp; custom harnesses</b></summary>

- **Standalone skill hosts:** Keep the last short `OMV_NOTE` for ongoing work and supply it again if the host drops history. Include numbered source lines when a review needs exact line references.
- **Hosts with local command execution:** Use [the optional adapter](docs/skill_host.py) with [context v1](docs/adaptive-context.md#local-checkpoints) and [incremental checkpoints / history projection](docs/adaptive-context.md#context-projection) to pass only the selected workflow, confirmed facts, and recent evidence. Run `omv route` on the current instruction alone to inspect the routing recommendation.
- **Custom harness wizard & loopback probe:**
  ```sh
  VIBE_HOME="/path/to/host-root" ./install.sh setup --harness --user
  ./install.sh probe --harness "/path/to/trusted-cli" --json
  ```
  The wizard accepts a TOML/JSON config path or `manual` + token window (e.g. `200k`). The optional `probe` requires Python 3.9+ and a trusted harness executable to verify commands, hooks, pressure, and compaction with a loopback model. Hosts without a session index can supply [per-turn usage](docs/adaptive-context.md#custom-harnesses).

</details>

---

## Agents & Workflows

### Meet the Team

All roles inherit your active session model by default. You can work entirely in the primary agent by adding *"Do this without subagents."*

| Role / Agent | Access | Purpose |
| --- | --- | --- |
| **`omv`** (primary) | Parent session | Coordinates routing, runs tests & external tools, verifies final results |
| **`omv-inspect`** (primary) | Read-only profile | Restricted review of files or patches (`vibe --agent omv-inspect`) |
| **`explore`** (built-in) | Read-only | Codebase reconnaissance and evidence gathering |
| **`omv:fixer`** (subagent) | Read / Edit / Write | Focused implementation under a single-writer contract |
| **`omv:oracle`** (subagent) | Read-only | Focused counterexample & code review (`<=3` read/grep calls, `[blocker]`/`[concern]`/`[nit]`, on-demand `WATCHDOG.md`) |

> [!TIP]
> **Review-only priorities (`WATCHDOG.md` / `.vibe/omv-watchdog.md`):** Place project-specific review invariants in `.vibe/omv-watchdog.md` or `WATCHDOG.md` to keep `AGENTS.md` lean. OMV loads it **only** on review turns and `omv:oracle` briefs (secret-redacted and head-tail clipped) — never on normal coding turns.

### Commands & Workflows

| Command | Mode | What it does |
| --- | --- | --- |
| `/omv` · `/omv:auto` | Auto-routed | Picks the right workflow by task intent; keeps questions, plans, and reviews read-only |
| `/omv:plan` | Read-only | Clarifies scope, checks code/tests, and produces a concrete plan |
| `/omv:deepwork` | Authorized edit | End-to-end implementation with per-requirement verification |
| `/omv:review` | Read-only | Reviews diffs or files with numbered evidence and regression checks |
| `/omv:swarm` | Explicit only | Multi-reader parallel investigation + single authorized writer (Plugin only) |

### How Work Proceeds

- **Scope:** Check code and tests before asking a question that affects acceptance. Reuse existing interviews and plans.
- **Evidence:** Number requirements and compare equivalent checks before and after editing. Separate new, existing, and resolved issues. Report each ID with action, exit/stop reason, expected vs. observed behavior, evidence, and verdict (**verified**, **failed**, **inspected**, **unverified**, or **stale**). Failed tests, skipped runs, zero cases, and stale results never count as passes.
- **Two-failure stop rule:** After two equivalent failures on an unchanged item (even across different tools), stop that approach, change the hypothesis, or report the blocker. Check uncertain side effects before retrying.
- **Risk & Recovery:** Before migrations, permission changes, or public API changes, test a counterexample and check recovery. Pause writes if a writer's status is unknown; inspect partial work and resume only missing steps. Long tasks leave a copyable handoff summary in chat.

<details>
<summary><b>Restricted inspection (<code>vibe --agent omv-inspect</code>) &amp; Explicit Swarm (<code>/omv:swarm</code>)</b></summary>

**Restricted inspection (`omv-inspect`):**
After a full install, start a fresh session with `vibe --agent omv-inspect` to review files or a supplied patch. It shares `omv`'s model and budget settings (omitted in `--plugin-only` installs). Vibe restricts the profile to file reading, search, skills, and questions (even if the tool menu still displays write tools). Automated tests cover denied edits, shell commands, background starts, programmatic writes, local MCP tools, and writes from a spawned Fixer. Existing hooks, user commands, session storage, and agent/permission switches remain outside this boundary.

**Explicit Swarm (`/omv:swarm`):**
Start a prompt with `/omv:swarm <task>` (e.g. `/omv:swarm Review pagination and filter handling independently. Do not edit files.`). Applies only to that request — ordinary chat and `/omv:auto` never trigger Swarm. The coordinator assigns independent read-only questions to readers, reconciles evidence, and allows at most one writer on an authorized edit. The adaptive hook verifies the first token of the user prompt; static/manual installs enforce the same rule in skill instructions.

</details>

---

## Adaptive Context & Built-in Utilities

**OMV adjusts automatically on each turn** — switching models does not require reinstalling. Open a fresh Vibe session and verify `omv:context` in `/hooks`. See [docs/adaptive-context.md](docs/adaptive-context.md) for full details.

| Effective window (tokens) | Max concurrent readers | Brief target | Result target |
| --- | ---: | ---: | ---: |
| Below 128K | 1 | 512 | 320 |
| 128K to below 200K | 1 | 1,024 | 512 |
| 200K to below 256K | 1 | 1,024 | 512 |
| 256K to below 512K | 2 | 2,048 | 1,024 |
| 512K to below 1M | 3 | 4,096 | 1,536 |
| 1M or more | 4 | 6,144 | 2,048 |

- **Live pressure step-down:** OMV reads the active model from Vibe's local session index and local config (unknown windows default to the 128K tier). At **50%** context usage, it steps down one tier and prompts a handoff summary; at **75%**, it uses the smallest tier and skips optional work. Budgets recover when usage drops.
- **Byte caps:** Add `--context-bytes 200KiB` (or `200k bytes=200KiB` in `setup`) to set a separate UTF-8 byte ceiling per excerpt, brief, and result without guessing byte-to-token ratios.
- **Private persistence (off by default):** Set a private `OMV_MEMORY_DIR` to enable explicit `omv memory` calls and advisory recall under Plugin Auto with `vibe --agent omv`. Adding `OMV_SPILL=1` enables redacted plain-text output spilling and pure-Go BM25 retrieval (`omv spill`). Keep sensitive work out of the store.

### Built-in CLI Utilities

These utilities are built into the `omv` binary and work offline without installation:

| Command | Purpose |
| --- | --- |
| `omv handoff` | Read-only deterministic snapshot of Vibe config, git status/diff stat, checkpoint, evidence, and recent spill IDs |
| `omv clip [--bytes 16KB] [--head-tail]` | Enforce a UTF-8 byte cap on logs (`--head-tail` keeps ~20% head / ~80% tail where errors live; nonzero exit on truncation) |
| `omv diff-summary [--bytes 32KB]` | Generate a bounded unified-diff overview from stdin |
| `omv stamp` · `omv evidence` | [Stamp files and assess evidence by ID](docs/evidence.md) to catch stale checks, repeated failures, and unresolved actions |
| `omv route` | Inspect the offline routing recommendation for a single instruction |
| `omv memory` · `omv spill` | Opt-in local checkpoints (`OMV_MEMORY_DIR`) and pure-Go BM25 spill search (`list\|read\|search\|purge`, requires `OMV_SPILL=1`) |

<details>
<summary><b>Context overrides, static mode &amp; per-role model configuration</b></summary>

```sh
# Cap working window (e.g. 200K single model, or per-role override)
"$OMV" install --context 200k
"$OMV" install --context 256k --context oracle=128k

# Reset to automatic detection and clear manual limits
"$OMV" install --mode auto --context auto --context-bytes auto

# Text-only mode (no local hook binary; freezes budgets at install time)
"$OMV" install --mode static

# Assign different Vibe model aliases to specific roles (empty value restores inheritance)
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
```

- `--model omv=ALIAS` sets the primary model; `--plugin-only` omits both primary agents (`omv` and `omv-inspect`).
- Auto mode installs a local hook helper (10s launch deadline). Keep generated files local and rerun `install` if you move the project directory.

</details>

---

## Combine Skills & Optional Packs

Use `/omv:auto` alongside any already-installed skills in Vibe's slash menu, separated by spaces (e.g., [pstack](https://github.com/cursor/plugins/tree/main/pstack/skills/poteto-mode), [Matt Pocock's skills](https://github.com/mattpocock/skills), or [Superpowers](https://github.com/obra/superpowers)):

```text
/omv:auto /poteto-mode Investigate the slow import. Show evidence first.
/omv:auto /grill-me Clarify cache invalidation boundaries before implementation.
/omv:auto /test-driven-development Fix the missing last item in pagination.
```

Use the exact name shown in Vibe's slash menu (such as `/pstack:poteto-mode` or `/superpowers:test-driven-development`). OMV follows the selected method's interview, test sequence, and review format while keeping read-only boundaries intact.

<details>
<summary><b>Optional <code>with-packs</code> edition (9 adapted offline skills)</b></summary>

Only if you want the 9 pre-adapted offline commands below, download `oh-my-vibe-slim-1.13.1-with-packs-offline.zip` (or `oh-my-vibe-slim-1.13.1-linux-with-packs-offline.tar.gz`) and its `.sha256`:

```sh
"$OMV" install --project "$PROJECT" --with all
"$OMV" doctor --project "$PROJECT"
```

| Optional pack | Explicit commands | Useful for |
| --- | --- | --- |
| [pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack) | `/omv:pstack-sharpen`, `/omv:pstack-tdd`, `/omv:pstack-prove` | Refine a brief, reproduce a bug, verify the actual result |
| [Matt Pocock](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) | `/omv:matt-grilling`, `/omv:matt-tdd`, `/omv:matt-code-review` | Clarify decisions, implement one tested behavior at a time, compare standards & spec |
| [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | `/omv:ponytail`, `/omv:ponytail-review`, `/omv:ponytail-audit` | Choose a small complete solution, review a diff, or audit a repository |

```text
/omv:auto /omv:matt-grilling Clarify cache invalidation before implementation
/omv:auto /omv:pstack-tdd /omv:ponytail Fix empty-filter results with a minimal patch
/omv:auto /omv:matt-code-review Compare against main and docs/cache.md
/omv:auto /omv:ponytail-review Check the patch for unnecessary complexity
```

- Use `--with pstack,matt` for specific packs, `--with all` for all three, or `--with none` to remove OMV-managed copies (also required when switching from `with-packs` back to the core installer).
- All 9 commands require explicit invocation (say *"stop ponytail"* to exit Ponytail mode). Includes MIT notices and exact revisions for [pstack](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/pstack/licenses/pstack.txt), [Matt Pocock](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/matt/licenses/matt.txt), and [Ponytail](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/ponytail/licenses/ponytail.txt).

</details>

---

## Lifecycle: Upgrade, Disable, Enable & Uninstall

### Upgrade an existing installation

Run the **new** installer under the original account, environment, and scope — no need to uninstall first. Replace `--user` with `--project "$PROJECT"` for project installs, and `./install.sh` with your binary path if using a standalone executable:

```sh
./install.sh upgrade --user --dry-run --json
./install.sh upgrade --user
./install.sh doctor --user
```

- Verify `previous_version`, `version`, `directory`, and `would_change` in the preview. Upgrades retain delivery mode, model aliases, token/byte limits, and `--plugin-only` settings (use the `with-packs` installer to keep enabled packs).
- If `skills/omv/SKILL.md` is already occupied or its parent is a symlink, preview reports `shortcut: false` and leaves it untouched (use `/omv:auto`).

### Disable, enable, or uninstall

Close active Vibe sessions using OMV, then run with `--user` or `--project DIR` (add `--dry-run` to preview):

```sh
"$OMV" disable     # Pause cleanly with all settings intact
"$OMV" enable      # Restore without reinstalling
"$OMV" uninstall   # Remove either an active or a disabled install
```

- `disable` parks managed files at `.omv-slim-shortcut`, `.omv-slim-plugin`, `.omv-slim-agent`, and `.omv-slim-inspect` inside the target Vibe directory. Enable before upgrading.
- `uninstall` removes only verified managed files, parked copies, the `.omv-slim.json` receipt, and empty directories created by OMV. User files, `config.toml`, credentials, and Vibe session snapshots are never touched.
- `doctor` validates local integrity, runs `vibe --version`, and checks trust/discovery without starting a model session. If an install is interrupted, verify no installer is running, inspect any `.omv-stage-*` backups, and remove the empty `.omv-slim.lock` directory before retrying.

---

## Design Boundaries & Limits

- **Instructions vs. enforcement:** Single-writer discipline, path scopes, and read-only workflows are model guidance. Enforce hard security boundaries with Vibe permissions and CI.
- **Subagent permissions:** [Subagent permissions](https://docs.mistral.ai/vibe/code/cli/agents) never exceed the parent's. Keep MCP, connectors, and plugin tools in the parent and pass minimal redacted evidence. Skill `allowed-tools` does not enforce permissions, and programmatic mode cannot answer approval prompts.
- **Offline inference & host policy:** For [offline inference](https://docs.mistral.ai/vibe/code/cli/offline-models), verify streaming usage support, local provider settings, telemetry, and network isolation separately. User-level hooks ignore project config files.
- **Native Vibe APIs:** OMV builds on Vibe's native [plugins](https://docs.mistral.ai/vibe/code/cli/plugins), [agents](https://docs.mistral.ai/vibe/code/cli/agents), and [skills](https://docs.mistral.ai/vibe/code/cli/skills) (the plugin API is experimental).

---

## Documentation

| Document | Description |
| --- | --- |
| [INSTALL.md](INSTALL.md) · [INSTALL.zh-CN.md](INSTALL.zh-CN.md) | Full offline installation, upgrade, custom harness, and verification guides (EN / 中文) |
| [docs/adaptive-context.md](docs/adaptive-context.md) | Adaptive context tiers, local checkpoints, history projection, privacy, and troubleshooting |
| [docs/evidence.md](docs/evidence.md) | Offline file stamping (`omv stamp`) and per-ID evidence verification (`omv evidence`) |
| [docs/skill_host.py](docs/skill_host.py) | Optional adapter for non-plugin hosts that can execute local commands |
| [CHANGELOG.md](CHANGELOG.md) | Release history and compatibility notes |
| [AGENTS.md](AGENTS.md) | Agent installation interview rules and maintainer release checklist |

---

## Acknowledgments

OMV builds on [Mistral Vibe CLI](https://github.com/mistralai/mistral-vibe). Thanks to the maintainers and contributors whose work informed these choices.

| Project | What we learned |
| --- | --- |
| [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) | Keep roles small and let the primary agent handle simple tasks directly. |
| [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode) and [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex) | Ask only questions that change the plan, track existing failures and stop unproductive retries. |
| [Oh My Pi](https://github.com/can1357/oh-my-pi) | Ask for a counterexample at risky decisions, highlight new diagnostics, isolate subagent context and explore spill/artifact recovery without raw transcript forks. |
| [context-mode](https://github.com/mksglu/context-mode) | Architectural reference only (ELv2, Node.js `>=24.15.0` / `node:sqlite`): informed filtering bulky outputs in Vibe's native `run_typescript` and an independent, opt-in pure-Go BM25 spill store. No source or runtime is bundled in OMV. |
| [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code) | Verify outcomes independently of task status and resume only the missing work. |
| [Superpowers](https://github.com/obra/superpowers) and [Get Shit Done](https://github.com/gsd-build/get-shit-done) (now [GSD Core](https://github.com/open-gsd/gsd-core)) | Reproduce failures, verify fixes with fresh evidence and preserve a short handoff when pausing. |

The optional `with-packs` edition adapts selected skills from [Cursor pstack](https://github.com/cursor/plugins/tree/main/pstack), [Matt Pocock’s skills](https://github.com/mattpocock/skills) and [Ponytail](https://github.com/DietrichGebert/ponytail). Each pack includes its source revision and license. Both editions use [Go](https://github.com/golang/go) and [BurntSushi/toml](https://github.com/BurntSushi/toml).

---

## Development

From a source checkout, use **Go 1.24+** and **Python 3.12+** (vendored Go TOML parser + Python standard library). The last command additionally requires `vibe` on `PATH` and uses a scripted loopback provider without paid inference.

```sh
go test ./...
go vet ./...
python3 scripts/release.py
python3 tests/offline.py dist/oh-my-vibe-slim-1.13.1-offline.zip
go build -o dist/omv .
python3 tests/integration.py
```

For the optional `with-packs` edition, run `go test -tags packs ./...`, `python3 scripts/release.py --with-packs`, and pass the built binary + `--with-packs` to `tests/integration.py`.

**Licenses:** MIT. The static installer embeds the Go runtime and TOML parser — run `omv licenses` to view notices, or see [Go license](GO-LICENSE.txt) and [TOML license](vendor/github.com/BurntSushi/toml/COPYING).
