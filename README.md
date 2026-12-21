# Oh My Vibe Slim

[简体中文](README.zh-CN.md) · [Offline release](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [Changelog](CHANGELOG.md)

OMV adds three workflows to **Mistral Vibe CLI 3.2.7**. Ask for a read-only plan, implement in small phases with one writer, or review an existing diff. The optional `omv` primary agent coordinates the work. The plugin runs inside Vibe using TOML, JSON and Markdown.

| In a Vibe session | Intended behavior |
| --- | --- |
| `/omv:plan Map the steps to migrate session storage` | Identify affected files, dependencies, open decisions and pass criteria. Stop before editing. |
| `/omv:deepwork Implement the migration and test rollback` | Explore, scope edits, run focused checks and review each phase. |
| `/omv:review Check the current diff for data loss` | Trace regressions and report evidence with file references. |

## Install offline

Download **oh-my-vibe-slim-1.2.0-offline.zip** and its **.sha256** file from Releases. GitHub's auto-generated source archives omit the executables. Transfer both files to the target machine. On macOS run `shasum -a 256 -c oh-my-vibe-slim-1.2.0-offline.zip.sha256` before extracting. On Linux use `sha256sum -c`. On Windows compare `Get-FileHash` with the checksum. The extracted archive also includes per-file SHA256SUMS.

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

**Offline scope.** Each executable embeds all seven core files and all optional packs and runs alone. No downloads, background services, package managers, Go, Python, Node, external MCP servers or API keys are required to install. Vibe itself, model weights and inference services are separate. For offline inference, configure an existing local model with tool calling in Vibe and check the host's network settings. OMV does not enforce host network isolation.

## Combine skills

Already using other skills? Keep them in place. In a trusted project, Vibe can resolve a leading slash command and additional slash mentions in the same prompt. Use **exact names shown by your Vibe session**, separated by spaces. For example, if your session lists the native pstack plugin and a local Ponytail skill, try `/omv:deepwork /pstack:tdd /ponytail Fix the empty-filter regression`. Bare `/tdd` might be another author's skill. OMV never rewrites shared skill folders or requires the optional packs.

For a machine without those skills, enable the offline adaptations from the extracted release. Use the same target as the original install.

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
/omv:plan /omv:matt-grilling Clarify cache invalidation before implementation
/omv:deepwork /omv:pstack-tdd /omv:ponytail Fix empty-filter results with a minimal patch
/omv:review /omv:matt-code-review Compare against main and docs/cache.md
/omv:review /omv:ponytail-review Check the patch for unnecessary complexity
```

- The core stays small by default. `--with pstack,matt` selects exactly two packs, `--with all` selects three, and `--with none` removes the extras. Omitting the flag preserves your selection on upgrade. `doctor` lists the installed OMV commands.
- All nine companion skills require explicit invocation. Use one TDD method per task. To end Ponytail mode, say “stop ponytail”. OMV keeps one coordinator and passes relevant constraints to workers. The parent handles tests. Read-only scopes still apply. A skill cannot grant approval or add a missing host feature.
- These are selected Markdown adaptations with namespaced commands and local references. They do not include upstream installers, network services, platform-specific agents or session hooks. The MIT notices and exact revisions are bundled for [pstack](extras/pstack/licenses/pstack.txt), [Matt Pocock](extras/matt/licenses/matt.txt) and [Ponytail](extras/ponytail/licenses/ponytail.txt). Existing external skills may have their own prerequisites.

### Manual installation

Copy `payload/plugins/omv/` into the project's `.vibe/plugins/omv/`. Optionally copy `payload/agents/omv.toml` into `.vibe/agents/omv.toml`. Create missing parents, stop on name conflicts and leave the files in place. Remove only those copies to uninstall. For each optional pack, also merge its `extras/<pack>/skills` and `licenses` directories into `.vibe/plugins/omv/` without replacing existing files. Manual installations have no receipt and must be managed manually.

## Context windows

Run `install` to size the workflow from local model settings. To budget for a 256K window, run these commands from the project root. Add `--dry-run` to the first line to preview the result.

```sh
"$OMV" install --context 256k
"$OMV" doctor
vibe --agent omv
```

For a 1M coordinator and a 128K reviewer, substitute your configured aliases.

```sh
"$OMV" install --model omv=lead --model oracle=review --context 1m --context oracle=128k
```

| Window in tokens | Concurrent readers | Brief target | Result target |
| --- | ---: | ---: | ---: |
| Below 128K | 1 | 512 | 320 |
| 128K to below 256K | 1 | 1,024 | 512 |
| 256K to below 512K | 2 | 2,048 | 1,024 |
| 512K to below 1M | 3 | 4,096 | 1,536 |
| 1M or more | 4 | 6,144 | 2,048 |

The primary agent and core skills ask the model to batch read-only work, pass focused excerpts and paths, and summarize decisions and failures between phases. Each handoff uses the smaller budget of the two roles. Counts and lengths are prompt guidance. OMV does not truncate output. All tiers keep one writer and the same optional packs. Manual file copies use the 128K tier.

**Overrides.** `--context 256k` means `--context omv=256000`. Supply exact counts such as `262144` or decimal K/M from 16K through 100M. A known smaller model window wins. These settings cannot expand a provider's context. Children on the same model inherit the coordinator's budget by default. Reinstalling retains overrides unless you change that role's alias. Use `install --context oracle=auto` to clear one role or `install --context auto` to clear all.

**Discovery.** The installer reads the user Vibe directory's `config.d/*.toml` in order, then `config.toml`, then the target project's `.vibe/config.toml` for project installs. It matches `--model`, `VIBE_ACTIVE_MODEL` or `active_model` against local `max_context_length`. It also recognizes selected versioned Mistral IDs such as `mistral-large-4-0`. Unknown windows use the 128K tier. There is no network probe. Live model choices, organization policies, remaining session capacity and remote limits can differ. After changing models or windows, rerun `install` and start a new session. Use `doctor` to preview budgets and check for drift.

**Vibe compaction.** For local custom models with an explicit name, non-Mistral provider and window of at least 16K, the primary agent can set [Vibe's compaction threshold](https://docs.mistral.ai/vibe/code/cli/configuration-reference) per alias. It uses 62.5% of the budget window up to 400,000, subject to Vibe's minimum. Shared aliases take the lowest threshold. A window of 256,000 gives 160,000 and 262,144 gives 163,840. A project only receives aliases declared there or explicitly selected with `--model`. Existing global or per-model thresholds take priority. Built-ins, unknown windows and `--plugin-only` also leave compaction to Vibe, shown as `compact Vibe`. OMV never edits the original settings.

## Models and maintenance

The bundled agents inherit the session model by default. To assign existing Vibe aliases to individual roles, use the installer. Replace the example names with aliases already configured in Vibe.

```sh
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
"$OMV" uninstall --dry-run
"$OMV" uninstall
```

- `--model omv=ALIAS` selects the primary model. An empty value restores inheritance. Vibe validates model availability when starting the session.
- `install --plugin-only` omits the primary agent. Uninstall first to switch modes. Rerun `install` to upgrade, retaining model choices. Use `install --dry-run` to check conflicts first.
- The installer manages `plugins/omv/`, optional `agents/omv.toml` and `.omv-slim.json` under the selected Vibe directory. It leaves `config.toml`, credentials, approvals and other plugins alone. It refuses modified or unmanaged files. Back up local edits and restore the original managed files before retrying. Keep the receipt with managed installations.
- `doctor` checks local integrity against this bundle. It does not launch Vibe. If interrupted, ensure no installer is active, inspect any `.omv-stage-*` backups, recover files as needed and remove the empty `.omv-slim.lock` directory before retrying.

## Design and limits

The built-in `explore` gathers evidence. `omv:fixer` can read, edit and write files. `omv:oracle` can only read files. The parent runs tests, handles external tools and inspects actual changes. The model decides when to delegate and whether a check passes. One writer, path scopes and read-only **workflows** are instructions. Use Vibe permissions and CI for enforcement.

Inspired by [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim). OMV uses Vibe's native [plugins](https://docs.mistral.ai/vibe/code/cli/plugins), [agents](https://docs.mistral.ai/vibe/code/cli/agents) and [skills](https://docs.mistral.ai/vibe/code/cli/skills). The plugin API is experimental. This release targets Vibe 3.2.7 only.

## Development

From a source checkout use Go 1.24+ and Python 3.12+ with the vendored Go TOML parser and Python standard library. The last command additionally needs Vibe 3.2.7 on PATH. Its scripted loopback provider tests runtime behavior without paid inference. It does not benchmark model quality.

```sh
go test ./...
go vet ./...
python3 scripts/release.py
python3 tests/offline.py dist/oh-my-vibe-slim-1.2.0-offline.zip
go build -o dist/omv .
python3 tests/integration.py
```

The installer includes the Go runtime. See [Go license](GO-LICENSE.txt) and [TOML license](vendor/github.com/BurntSushi/toml/COPYING). The offline ZIP includes both license texts.
