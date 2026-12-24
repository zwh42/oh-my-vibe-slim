# [![Oh My Vibe Slim](docs/brand/oh-my-vibe-slim.webp)](docs/brand/swift.webp)

[Adaptive context](docs/adaptive-context.md) · [简体中文](README.zh-CN.md) · [Offline release](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [Changelog](CHANGELOG.md)

## Small models and long tasks

On a host with only standalone skills, use Skill-only. Keep the last short `OMV_NOTE` for ongoing work and supply it again if the host drops history. Include numbered source when a review needs exact lines.

If the host can run local commands, use [the optional adapter](docs/skill_host.py) with [context v1](docs/adaptive-context.md#local-checkpoints). It can pass just the selected workflow, confirmed facts and recent evidence. Use `omv route` on the current instruction alone to inspect the recommendation. Enforce tool limits in the host.

Persistence is off by default. A private `OMV_MEMORY_DIR` enables explicit `omv memory` calls and, under Plugin Auto with `vibe --agent omv`, advisory recall. Adding `OMV_SPILL=1` additionally enables redacted plain-text output spilling and pure-Go BM25 retrieval (`omv spill list|read|search|purge`). Use `omv handoff` for a read-only deterministic snapshot of Vibe config, git state, checkpoint, evidence and recent spill IDs. Keep sensitive work out of the store.

## Choose delivery first

The 1.13.0 installation agent checks the actual host before recommending a route. Follow the [installation guide](INSTALL.md). Use `omv detect --harness /actual/executable --json` for an isolated loopback test of a trusted compatible CLI or `omv detect --observations --json` for verified local observations. Detection leaves the deployment untouched.

| Confirmed capability | Recommended delivery | Fresh install flag |
| --- | --- | --- |
| Plugin loading | Plugin with namespaced commands and optional hooks | `--delivery plugin` |
| Standalone discovery and invocation, plugin unavailable or unknown | Skill-only via the host's own omv invocation | `--delivery skill-only` |
| Neither route confirmed | Check one entry point in a fresh session | No recommendation yet |

```sh
omv install --user --delivery skill-only --context 200k --dry-run --json
omv install --user --delivery skill-only --context 200k
omv doctor --user
```

This example assumes a 200K window. For user scope set `VIBE_HOME` to the parent of `skills/` if needed. Skill-only manages one skill directory and a receipt. It works with one model, even when the host cannot open the supporting playbooks. `--plugin-only` still requires Plugin. Upgrades keep delivery by default. Preview an explicit switch with `omv upgrade --user --delivery skill-only --dry-run --json`.

Both entry points choose steps by task. Reproduce bugs, measure performance before changes and check behavior across refactors. Plans and reviews stay read-only. Explicit methods take priority. Swarm remains manual and plugin-specific. The separate `--mode auto` option controls budgets. With no occupancy data, report unknown usage, narrow excerpts and checkpoint between phases. Custom hosts can use [incremental checkpoints and history selection](docs/adaptive-context.md#context-projection). The plugin commands below apply to Plugin delivery.

**The minimum supported plugin host version is Mistral Vibe CLI 3.2.7.** One model with tool calling is enough. After installation, type **`/omv` followed by your task** or continue using `/omv:auto` in Vibe. When you start `vibe --agent omv`, you can also describe the task directly.

```text
/omv Explain why an empty filter returns nothing. Do not edit files.
/omv:auto Fix empty filters so they return all records. Preserve nonempty filters.
/omv:auto Review the current diff for pagination regressions.
```

Each line is a separate request. The model chooses a workflow. Questions, plans and reviews stay read-only. Changes require clear intent. You can still select `/omv:plan`, `/omv:deepwork` or `/omv:review` explicitly. Read-only limits still apply when combining skills. Use host permissions to enforce them.

### Restricted inspection

After a full install, start a fresh session with `vibe --agent omv-inspect`. Ask for a review of files or a supplied patch. Without a baseline, findings describe the current files only. The profile shares the omv model and budget settings. A plugin-only install omits both primary agents.

Vibe limits the profile to reading files, search, skills and questions where available. Its tool menu can still show write tools. Tests cover denied edits, shell commands, background starts, programmatic writes, a local MCP tool and writes from a spawned Fixer. Delegation can still start. Existing hooks, user commands, session storage and changes of agent or permissions are outside this boundary. Check the active profile after resuming. Ordinary slash commands do not switch profiles.

### How work proceeds

Report each ID with the action and exit or stop reason, then expected vs observed behavior, evidence and a verdict. Use **verified**, **failed**, **inspected**, **unverified** or **stale**. An interrupted worker can supply a lead. The coordinator checks it before claiming success.

After two equivalent failures on an unchanged item, stop that approach, even across different tools. Change the hypothesis or report the blocker. Check uncertain effects before any retry. Changed inputs allow a fresh check. These are instructions for the model. OMV does not track tool calls on disk or enforce CI verdicts.

- **Scope.** Check the code and tests before asking one question that affects acceptance. Reuse existing interviews and plans.
- **Evidence.** Number the requirements. Compare equivalent checks before and after editing. Separate new, existing and resolved issues. Without a baseline, report current findings only. Give expected and observed outcomes with commands or file references. Failed tests, skipped runs, zero cases and stale results do not count as passes.
- **Risk.** Before migrations, permission changes or public API changes, try a counterexample and check recovery. Request a read-only second opinion when useful. All roles inherit the session model by default.
- **Recovery.** Pause writes while a writer's status is unknown. Once stopped, inspect partial work and continue only missing steps. Long tasks leave a copyable summary of scope, decisions, evidence, uncertain effects and next check in chat. Recheck the worktree and permissions before continuing.

The task command `/omv:auto` also works in static installations. The separate installer option `--mode auto` controls context budgets. These workflows are instructions to the model. OMV keeps no separate conversation store and never replays actions automatically. To work entirely in the primary agent, add “Do this without subagents.”

### Explicit Swarm mode

Start a message with `/omv:swarm` followed by one task. For example, `/omv:swarm Review pagination and filter handling independently. Do not edit files.` The command applies only to that request. Ordinary chat and `/omv:auto` never select this mode. Write the command in backticks when discussing it.

The coordinator assigns independent questions to readers, reconciles evidence and checks the result. Only one writer may work on an authorized edit. With one reader slot, investigations run in sequence. If delegation is unavailable, the coordinator works locally. No extra model or service is required.

The adaptive hook checks the first token of the current user prompt. Without its confirmation, the skill directs the agent to skip Swarm. Static and manual installs use the same first-token rule in the skill instructions alone. Model behavior remains subject to Vibe permissions.

## Upgrade an existing installation

Use the **new** installer under the original account, environment and scope. Keep the installation in place. In the extracted Linux bundle run the preview first, check it, then apply and verify. For projects replace every `--user` with `--project "$PROJECT"`. For a standalone download substitute its executable path for `./install.sh`.

```sh
./install.sh upgrade --user --dry-run --json
./install.sh upgrade --user
./install.sh doctor --user
```

- Check `previous_version`, `version`, `directory` and `would_change`. Upgrade stops for missing receipts, disabled copies or downgrades. Omitted options retain model aliases, token and byte limits, mode and plugin-only settings. Use with-packs to keep enabled packs. The interactive `setup` wizard also detects upgrades.
- The installer generates a standalone `skills/omv/SKILL.md` in the same scope from the `/omv:auto` workflow. If the path is occupied or its parent is a symlink, preview shows `shortcut: false` and the installer leaves it alone. Use `/omv:auto` in that case or for a manual plugin copy. Turning off the plugin in Vibe alone can leave the shortcut visible. Use the installer to disable both.
- Start a fresh ordinary `vibe` session. Confirm omv loads in `/plugins` and type `/omv:` to check completion. User installs require the same account and VIBE_HOME and work without project trust. Start project installations from the trusted project root. See the [verification and troubleshooting guide](INSTALL.md).
- Sample request for an agent: “Read INSTALL.md and upgrade my user installation of OMV offline. Keep my settings. Report the versions, destination and changes first. Then report file verification, plugin discovery, commands and hooks, marking any untested items.”

## Disable, enable or uninstall

Close sessions using OMV. From the project root run the command you need with the original installer. Set `$OMV` to its path. Add `--user` for a user install or `--project DIR` for another project. Add `--dry-run` to preview any action.

```sh
"$OMV" disable     # Pause with all settings intact
"$OMV" enable      # Restore without reinstalling
"$OMV" uninstall   # Remove either an active or a disabled install
```

- Disable parks the shortcut at `.omv-slim-shortcut` and the plugin and any managed agents at `.omv-slim-plugin`, `.omv-slim-agent` and `.omv-slim-inspect` in the selected Vibe directory. Check local state with `doctor`. Enable before upgrading. Check `/plugins` and `/hooks` in a fresh default Vibe session. Running sessions retain their hooks. Disabling a project copy may reveal a user copy.
- Removal deletes verified managed files, parked copies, the receipt and recorded directories that are still empty. It preserves existing directories, legacy directories of unknown origin, user content and Vibe's shared session snapshots. Remove manual copies by hand.

## Install with an agent

Give your agent the extracted offline ZIP or this repository. Both contain [AGENTS.md](AGENTS.md), the [English installation guide](INSTALL.md) and its [Chinese translation](INSTALL.zh-CN.md). You can paste this request into chat.

> Read INSTALL.md and help me install Oh My Vibe Slim offline. Ask where to install it if I haven't specified a target. Detect model windows first and ask only about unknown ones. Show me the plan, wait for my confirmation, then install and run doctor.

The agent can use `install --project "/absolute/project/path" --dry-run --json` or `install --user --dry-run --json` for a read-only preview. An unknown window defaults to 128K until better information is available. These instructions stay in the distribution and leave the project's agent rules alone.

For a standalone Linux x86-64 download, verify the binary and make it executable as described [below](#linux). Print the same guide with the first command or start the terminal wizard with the second. On ARM64 use `omv-linux-arm64`.

```sh
./omv-linux-amd64 guide en
./omv-linux-amd64 setup
```

Enter the project root or `user`, then press Enter to keep current limits or enter values such as `256k oracle=128k`. Nothing is written until you confirm. Run `setup --dry-run` to stop at the preview.

## Using a custom harness

Give the local agent the [installation guide](INSTALL.md), the actual launcher, the root containing `plugins/`, the absolute config path and any missing effective token windows. Keep source, config contents and credentials private. For a Linux user installation from the extracted tarball run the wizard.

```sh
VIBE_HOME="/path/to/host-root" ./install.sh setup --harness --user
./install.sh probe --harness "/path/to/trusted-cli" --json
```

The wizard accepts a TOML or JSON path, or `manual` followed by a token window such as `200k`. Upgrades retain the source and limits. The second command is optional and requires Python 3.9+ and a trusted harness executable. It checks commands, hooks, window changes, pressure and compaction using temporary settings and a loopback model. Verify the actual deployment in a fresh session too. Hosts without a session index can supply [per-turn usage](docs/adaptive-context.md#custom-harnesses).

## Linux

The links below point to the latest release. `/omv:auto` requires OMV 1.7.0 or later.

The core installer is a static 64-bit Linux executable. Check `uname -m` on the target host. Download the matching pair on any connected machine and transfer both files together. The installer needs no network, root access, interpreter or package manager.

| `uname -m` | Installer | Verify |
| --- | --- | --- |
| `x86_64` | [omv-linux-amd64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64.sha256) |
| `aarch64` or `arm64` | [omv-linux-arm64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64.sha256) |

From the folder containing the two files, set `PROJECT` to an existing project. Keep the installer for updates, checks and removal. For an offline archive that needs only `tar` and `gzip` (no `unzip`, zero glibc dependency, baseline x86-64 and ARM64), download `oh-my-vibe-slim-1.13.0-linux-offline.tar.gz` (or the `-with-packs` variant) with its `.sha256`, extract with `tar -xzf`, and run `./install.sh install --project "$PROJECT"`.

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

- Install Vibe and configure a model separately. In a trusted project, check `/hooks` for `omv:context` and try `/omv:auto Explain the test entry point without editing`. The installer does not need Vibe to run. The final command launches Vibe.
- For a user install replace `--project "$PROJECT"` with `--user` on both commands. The destination is `$VIBE_HOME` or `~/.vibe`. To remove OMV, use `uninstall` with the same target.
- If `doctor` reports a missing execute bit, rerun `install`. When the project is on a `noexec` mount, use a user installation on an executable filesystem or add `--mode static` to install without the adaptive hook. Run the installer itself from an executable filesystem.
- The Linux release checks both editions on native Ubuntu 24.04 x86-64 and ARM64 runners. Installation tests use an isolated network namespace. Integration tests use the actual CLI with a local scripted provider. For the optional edition, use the matching binary in the with-packs ZIP.

## Install from the offline ZIP

**Choose the standalone core for normal use.** It contains `/omv:auto`, all three workflows, both specialists and the adaptive context hook. It builds and runs without third-party skills. The core installer never downloads, scans for or enables companion packs. Existing Vibe skills remain available when explicitly requested.

If a previous OMV installation enabled optional packs, run the core installer with `install --with none` to remove only OMV-managed copies. The installer stops before changing files if you omit that choice. To retain those packs, upgrade with the separate `with-packs` edition. Both editions preserve model and context choices.

Download **oh-my-vibe-slim-1.13.0-offline.zip** and its **.sha256** file from Releases. GitHub's auto-generated source archives omit the executables. Transfer both files to the target machine. On macOS run `shasum -a 256 -c oh-my-vibe-slim-1.13.0-offline.zip.sha256` before extracting. On Linux use `sha256sum -c` (or use `oh-my-vibe-slim-1.13.0-linux-offline.tar.gz` with `tar -xzf`). On Windows compare `Get-FileHash` with the checksum. The extracted archive also includes per-file SHA256SUMS.

You can also run the self-contained installer via package managers (all ship prebuilt static binaries with zero postinstall downloads):
- **PyPI / Python**: `uvx oh-my-vibe-slim install --project "$PROJECT"` or `pip install oh-my-vibe-slim && omv install --project "$PROJECT"`
- **npm / Node**: `npx oh-my-vibe-slim install --project "$PROJECT"` (npmjs.org) or `npx @zwh42/oh-my-vibe-slim install --project "$PROJECT"` (GitHub Packages)
- **Go**: `go install github.com/zwh42/oh-my-vibe-slim@latest`

| Platform | Apple Silicon or ARM64 | Intel or AMD x64 |
| --- | --- | --- |
| macOS | omv-darwin-arm64 | omv-darwin-amd64 |
| Linux | omv-linux-arm64 | omv-linux-amd64 |
| Windows | omv-windows-arm64.exe | omv-windows-amd64.exe |

From the extracted directory, set OMV to the binary for your machine. Replace the example project with an existing directory.

```sh
OMV="$PWD/bin/omv-darwin-arm64"
PROJECT="$HOME/Projects/my-app"
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
cd "$PROJECT"
vibe --agent omv
```

On Windows, for example, run `./bin/omv-windows-amd64.exe install --project C:\work\my-app` in PowerShell. Native builds are supplied for installer portability. Host support depends on Vibe. The binaries are not publisher-signed. Use the manual method if your organization restricts executables.

Start a **new session** in a trusted project. Check `/plugins` for `omv` and type `/omv:` to list workflows. Vibe can load the skills without selecting the primary agent. The default installation target is the current project's `.vibe/`. For a user installation, use `--user` instead of `--project DIR` on every command. It respects `VIBE_HOME`, falling back to `~/.vibe`.

**Offline scope.** Core executables embed ten payload files and generate the shortcut when available. The optional edition also embeds the companion packs. Each executable works by itself. No downloads, background services, package managers, Go, Python, Node, external MCP servers or API keys are required to install. Vibe itself, model weights and inference services are separate. For offline inference, configure an existing local model with tool calling in Vibe and check the host's network settings. OMV does not enforce host network isolation.

## Combine skills

Use `/omv:auto` alongside installed skills, separated by spaces. Use the exact names in Vibe's slash menu. These examples use [pstack](https://github.com/cursor/plugins/tree/main/pstack/skills/poteto-mode), [Matt Pocock's skills](https://github.com/mattpocock/skills) and [Superpowers](https://github.com/obra/superpowers).

```text
/omv:auto /poteto-mode Investigate the slow import. Show evidence first.
/omv:auto /grill-me Clarify cache invalidation boundaries before implementation.
/omv:auto /test-driven-development Fix the missing last item in pagination.
```

If listed as `/pstack:poteto-mode` or `/superpowers:test-driven-development`, use the namespaced form. OMV follows the selected interview, approval stops, test sequence and review format, filling in missing steps. Use one method per step.

Install external skills separately. Some require supporting skills, files or host-specific tools. For example, `grill-me` needs `grilling`. Report missing prerequisites and pause dependent steps. Neither edition bundles the full third-party toolchains.

**Optional offline adaptations.** Only if you want the nine extra commands below, download `oh-my-vibe-slim-1.13.0-with-packs-offline.zip` (or `oh-my-vibe-slim-1.13.0-linux-with-packs-offline.tar.gz` on Linux) and its checksum. Use the installer from that archive in place of the core executable. Check the edition with `"$OMV" version`. Select the same installation target as before.

```sh
"$OMV" install --project "$PROJECT" --with all
"$OMV" doctor --project "$PROJECT"
```

| Optional pack | Explicit commands | Useful for |
| --- | --- | --- |
| [pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack) | `/omv:pstack-sharpen`, `/omv:pstack-tdd`, `/omv:pstack-prove` | Refine a brief, reproduce a bug, verify the actual result |
| [Matt Pocock](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) | `/omv:matt-grilling`, `/omv:matt-tdd`, `/omv:matt-code-review` | Clarify decisions, implement one tested behavior at a time, compare standards and spec separately |
| [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | `/omv:ponytail`, `/omv:ponytail-review`, `/omv:ponytail-audit` | Choose a small complete solution, review a diff or audit a repository |

Start a fresh session. Each line below is an independent example.

```text
/omv:auto /omv:matt-grilling Clarify cache invalidation before implementation
/omv:auto /omv:pstack-tdd /omv:ponytail Fix empty-filter results with a minimal patch
/omv:auto /omv:matt-code-review Compare against main and docs/cache.md
/omv:auto /omv:ponytail-review Check the patch for unnecessary complexity
```

- In the optional edition, `--with pstack,matt` selects exactly two packs, `--with all` selects three, and `--with none` removes the extras. Omitting the flag preserves your selection on upgrade. `doctor` lists the installed OMV commands.
- All nine companion skills require explicit invocation. Use one TDD method per task. To end Ponytail mode, say “stop ponytail”. OMV keeps one coordinator and passes relevant constraints to workers. The parent handles tests. Read-only scopes still apply. A skill cannot grant approval or add a missing host feature.
- These are selected Markdown adaptations with namespaced commands and local references. They do not include upstream installers, network services, platform-specific agents or session hooks. The optional archive bundles the MIT notices and exact revisions for [pstack](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/pstack/licenses/pstack.txt), [Matt Pocock](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/matt/licenses/matt.txt) and [Ponytail](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/ponytail/licenses/ponytail.txt). Existing external skills may have their own prerequisites.

### Manual installation

Copy `payload/plugins/omv/` into the project's `.vibe/plugins/omv/`. Optionally copy `omv.toml` and `omv-inspect.toml` from `payload/agents/` into `.vibe/agents/`. Create missing parents, stop on name conflicts and leave the files in place. Remove only those copies to uninstall. In the optional archive, for each requested pack also merge its `extras/<pack>/skills` and `licenses` directories into `.vibe/plugins/omv/` without replacing existing files. Manual installations have no receipt and must be managed manually.

## Context windows

**OMV adjusts automatically on each turn.** Use the normal installer, open a fresh Vibe session and check `/hooks` for `omv:context`. Changing the model does not require reinstalling. See the [English guide to adaptive context](docs/adaptive-context.md) for model setup, examples, privacy and troubleshooting.

| Window in tokens | Max concurrent readers | Brief target | Result target |
| --- | ---: | ---: | ---: |
| Below 128K | 1 | 512 | 320 |
| 128K to below 200K | 1 | 1,024 | 512 |
| 200K to below 256K | 1 | 1,024 | 512 |
| 256K to below 512K | 2 | 2,048 | 1,024 |
| 512K to below 1M | 3 | 4,096 | 1,536 |
| 1M or more | 4 | 6,144 | 2,048 |

OMV reads the active model from the local session index and looks up its window from local configuration, cached model metadata or known Mistral IDs. Unknown windows use the 128K tier. When reported context usage reaches 50%, OMV steps down one tier and prompts the coordinator to summarize unfinished work. At 75% it uses the smallest tier. It can move back up when usage falls. Each handoff takes the smaller budget of the two roles. Start with one task at a time. The reader limit allows parallel work only for independent read-only questions. These budgets guide the model. Vibe controls compaction and enforces its own limits.

For one model with a confirmed 200,000-token window, enter `200k` in setup or run `install --context 200k`. At 100,000 tokens used the brief and result targets fall to 512 and 320. At 150,000 skip optional work. A smaller known window takes priority.

**Optional byte limit & diff summary.** Add `--context-bytes 200KiB` or enter `200k bytes=200KiB` in setup. This gives each excerpt, brief and result a separate 204,800-byte UTF-8 target. There is no automatic byte-to-token conversion. Use `omv clip [--bytes 16KB] [--head-tail] < log.txt` to enforce a byte cap (`--head-tail` preserves ~20% head and ~80% tail where test/compiler errors live; truncation returns nonzero). Use `omv diff-summary [--bytes 32KB] < patch.diff` for a bounded unified-diff overview. OMV leaves user messages and Vibe's window intact.

**Offline verification.** [Stamp selected files and assess evidence by ID](docs/evidence.md) with `omv stamp` and `omv evidence`. These optional commands work without installation. They can compare diagnostics and flag stale checks, repeated failures and unresolved actions.

Use the following commands in the project root only to switch to auto mode and clear all manual token and byte limits. Omit these flags for a routine upgrade.

```sh
"$OMV" install --mode auto --context auto --context-bytes auto
"$OMV" doctor
vibe --agent omv
```

For optional caps use `install --context 256k --context oracle=128k`. Auto mode includes a local helper executable. The launch deadline is 10 seconds. Run the updated installer on the original target and start a fresh session. Keep the generated files local and rerun the installer if you move the project. For a text-only installation use `install --mode static`. Static mode freezes budgets at install time and retains the 1.2 per-alias compaction settings. Manual file copies use the 128K fallback.

## Models and maintenance

Use `--model` only to assign a different model to a role. Replace the example names with aliases already configured in Vibe.

```sh
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
```

- `--model omv=ALIAS` selects the primary model. An empty value restores inheritance. Vibe validates model availability when starting the session.
- `install --plugin-only` omits both primary agents. Uninstall first to add or remove these profiles. Use `upgrade` on the original explicit target to retain model choices.
- While enabled, the installer manages `plugins/omv/`, the generated `skills/omv/` when available, optional `agents/omv.toml` and `agents/omv-inspect.toml`, and `.omv-slim.json` under the selected Vibe directory. It leaves `config.toml`, credentials, approvals and other plugins alone. It refuses modified or unmanaged files. Back up local edits and restore the original managed files before retrying. Keep the receipt with managed installations.
- `doctor` checks local integrity against this bundle. It tries `vibe --version` and reports local trust and discovery conditions without starting a model session. Read warnings even on exit 0. If interrupted, ensure no installer is active, inspect any `.omv-stage-*` backups, recover files as needed and remove the empty `.omv-slim.lock` directory before retrying.

## Design and limits

The built-in `explore` gathers evidence. `omv:fixer` can read, edit and write files. `omv:oracle` can only read files. The parent runs tests, handles external tools and inspects actual changes. The model decides when to delegate and whether a check passes. One writer, path scopes and read-only **workflows** are instructions. Use Vibe permissions and CI for enforcement.

[Subagent permissions](https://docs.mistral.ai/vibe/code/cli/agents) cannot exceed the parent’s. Keep MCP, connectors and plugin tools in the parent and pass minimal redacted evidence. Mark checks blocked by missing skills, answers or approval as unverified. Work locally if delegation is disabled. Programmatic mode cannot answer approval prompts. Skill `allowed-tools` does not enforce permissions.

For [offline inference](https://docs.mistral.ai/vibe/code/cli/offline-models), review streaming usage support, local provider settings, telemetry, updates and external tools separately. User-level hooks ignore project config files. Host policy may restrict skills, tools and concurrency.

OMV uses Vibe's native [plugins](https://docs.mistral.ai/vibe/code/cli/plugins), [agents](https://docs.mistral.ai/vibe/code/cli/agents) and [skills](https://docs.mistral.ai/vibe/code/cli/skills). The plugin API is experimental.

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

## Development

From a source checkout use Go 1.24+ and Python 3.12+ with the vendored Go TOML parser and Python standard library. The last command additionally needs `vibe` on PATH. Its scripted loopback provider tests runtime behavior without paid inference. It does not benchmark model quality.

```sh
go test ./...
go vet ./...
python3 scripts/release.py
python3 tests/offline.py dist/oh-my-vibe-slim-1.13.0-offline.zip
go build -o dist/omv .
python3 tests/integration.py
```

The default build and release commands work without the `extras/` directory. For the optional edition use `go test -tags packs ./...` and `python3 scripts/release.py --with-packs`. To test that edition with Vibe, pass its binary path followed by `--with-packs` to `tests/integration.py`.

The installer includes the Go runtime. Run `omv licenses` to display the bundled runtime and parser notices. See [Go license](GO-LICENSE.txt) and [TOML license](vendor/github.com/BurntSushi/toml/COPYING). The offline ZIP includes both license texts.
