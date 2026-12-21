# Oh My Vibe Slim

[简体中文](README.zh-CN.md) · [Offline release](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [Changelog](CHANGELOG.md)

OMV adds three workflows to **Mistral Vibe CLI 3.2.7**. Ask for a read-only plan, implement in small phases with one writer, or review an existing diff. The optional `omv` primary agent coordinates the work. The plugin runs inside Vibe using TOML, JSON and Markdown.

| In a Vibe session | Intended behavior |
| --- | --- |
| `/omv:plan Map the steps to migrate session storage` | Identify affected files, dependencies, open decisions and pass criteria. Stop before editing. |
| `/omv:deepwork Implement the migration and test rollback` | Explore, scope edits, run focused checks and review each phase. |
| `/omv:review Check the current diff for data loss` | Trace regressions and report evidence with file references. |

## Install offline

Download **oh-my-vibe-slim-1.0.0-offline.zip** and its **.sha256** file from Releases. GitHub's auto-generated source archives omit the executables. Transfer both files to the target machine. On macOS run `shasum -a 256 -c oh-my-vibe-slim-1.0.0-offline.zip.sha256` before extracting. On Linux use `sha256sum -c`. On Windows compare `Get-FileHash` with the checksum. The extracted archive also includes per-file SHA256SUMS.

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

**Offline scope.** Each executable embeds all seven payload files and runs alone. No downloads, background services, package managers, Go, Python, Node, external MCP servers or API keys are required to install. Vibe itself, model weights and inference services are separate. For offline inference, configure an existing local model with tool calling in Vibe and check the host's network settings. OMV does not enforce host network isolation.

### Manual installation

Copy `payload/plugins/omv/` into the project's `.vibe/plugins/omv/`. Optionally copy `payload/agents/omv.toml` into `.vibe/agents/omv.toml`. Create missing parents, stop on name conflicts and leave the files in place. Remove only those copies to uninstall. Manual installations have no receipt and must be managed manually.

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

From a source checkout use Go 1.24+ and Python 3.12+ with standard libraries. The last command additionally needs Vibe 3.2.7 on PATH. Its scripted loopback provider tests runtime behavior without paid inference. It does not benchmark model quality.

```sh
go test ./...
go vet ./...
python3 scripts/release.py
python3 tests/offline.py dist/*-offline.zip
go build -o dist/omv .
python3 tests/integration.py
```

The installer includes the Go runtime. See [Go license](GO-LICENSE.txt).
