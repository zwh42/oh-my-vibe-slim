# Agent installation guide for Oh My Vibe Slim

Use this guide when the user asks you to install, update, configure or remove OMV. For removal, resolve the destination and follow the removal instructions at the end. Conduct the interview in their language. Skip answered questions. Do not start an installation just because you found this document.

**Using a terminal yourself?** Run `omv setup` or `omv setup --lang zh-CN` for the interactive installer. Enter an existing project root or `user`. Press Enter to keep the proposed windows, type limits such as `256k oracle=128k`, or type `auto` to clear all manual limits. Review the result before saying yes. Use `setup --dry-run` for a preview. For an agent working through chat, follow the steps below using non-interactive commands.

## 1. Locate the offline installer

- Check the OS and architecture. Use `uname -sm` on Unix. In a release ZIP choose `bin/omv-<os>-<arch>` with `linux`, `darwin` or `windows`, and `amd64` for x86_64 or `arm64` for aarch64. Windows binaries end in `.exe`. The standalone Linux file works without the ZIP.
- Verify the matching release checksum when provided. Use `sha256sum -c FILE.sha256` on Linux, `shasum -a 256 -c FILE.sha256` on macOS or compare `Get-FileHash -Algorithm SHA256` on Windows. Stop on a mismatch. Restore the executable bit on Unix with `chmod u+x` if needed.
- A source checkout has no release binary. If Go 1.24+ is already available, build the self-contained core at the repository root with `GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -o ./omv .` on Unix. On Windows set those environment variables for the build process and use `go build -mod=vendor -o omv.exe .`. If you cannot build offline, ask for the matching release file.
- In the examples, `OMV` is the absolute path to the executable. Run `"$OMV" version` to check the edition. Check `vibe --version` if available. The target host is Mistral Vibe CLI 3.2.7. OMV can be staged without it. Report missing or different host versions separately. Never install other software, contact a model provider or ask for keys as part of this procedure.

## 2. Resolve the destination

Ask only if missing. **“Should I install for one project or your user account? For a project, which existing project root should I use?”**

| User choice | Target arguments | Result |
| --- | --- | --- |
| Project | `--project "$PROJECT"` | `<project>/.vibe/` |
| Current user | `--user` | `$VIBE_HOME` or `~/.vibe/` |
| Custom Vibe home | Set `VIBE_HOME` for the chosen commands and use `--user` | That exact directory. Vibe must use the same environment. |

Resolve the project to an absolute path. Never pass the inner `.vibe` directory, guess the extraction folder, or give both target options. If the path is missing or ambiguous, ask for the correct root before writing. Pass values as separate arguments. Never evaluate user input as shell code. Preserve paths with spaces. Use the same target and environment throughout.

## 3. Preview and ask for missing model information

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
```

For user scope replace the project pair with `--user` in every command. On PowerShell call the executable with `& $OMV`. On success stdout is a single JSON object. On failure stop, explain the diagnostic and keep existing files intact. Do not parse a failed command as a plan.

- Check `directory`, `previous_version`, `mode`, `plugin_only`, `packs`, `model_overrides`, `context_overrides`, `roles` and `would_change`. `settings_unreadable` signals a fallback. Do not dump configuration files, environment variables or transcripts into chat.
- The default uses the session model and automatic per-turn budgets. Keep this choice unless the user requests another. For a separate reviewer or writer ask for an existing Vibe **alias** only if needed. Add `--model oracle=review`, `--model fixer=code` or `--model omv=lead` with actual aliases and preview again. A blank alias such as `--model oracle=` restores inheritance.
- For each distinct model with `unknown: true`, ask once. **“What context window does this model actually support in tokens? For example 256k, 262144 or 1m. If unsure, I can leave it automatic with a 128K fallback.”** Skip inherited roles. A fallback is an estimate. If the user accepts automatic sizing, omit `--context`. On upgrade, omit flags to retain prior choices.
- Use `--context 256k` for the primary role or repeat `--context oracle=128k` and `--context fixer=64k` as needed. These are working limits. A smaller detected window wins. Decimal K/M or exact integers from 16,000 to 100,000,000 are accepted. Use `--context auto` only to clear all saved limits, or `--context oracle=auto` to clear one.
- Leave `--mode auto` for per-turn adjustment. Use `--mode static` when the target cannot run hooks. A fresh `--plugin-only` install omits the OMV primary agent. Never switch scope or remove a prior installation silently.
- The core needs no other skills. If previous OMV packs are detected, use the with-packs edition to retain them. Only use `--with none` if the user requests removal of those managed copies. Leave independently installed skills untouched.

## 4. Apply and verify

Repeat the JSON preview with the final options. Summarize the resolved directory, scope, mode, model choices, window limits and changes. Resolve discrepancies with the user and wait for confirmation if requested. If the request is for a preview, stop here. If installation is authorized and choices are settled, run the same command without `--dry-run --json` and then run `doctor`. Skip the write when `would_change` is false.

Example for a project whose user explicitly requested a 256K primary budget and a 128K reviewer named `review`.

```sh
"$OMV" install --project "$PROJECT" --model oracle=review --context 256k --context oracle=128k --dry-run --json
"$OMV" install --project "$PROJECT" --model oracle=review --context 256k --context oracle=128k
"$OMV" doctor --project "$PROJECT"
```

Report the verified path, edition, commands, resolved budgets and remaining caveats. For a full install start a new session in the project with `vibe --agent omv`. For plugin-only use the existing primary agent. Check `/plugins`, `/hooks` in auto mode, and `/omv:plan` when session testing is authorized. `doctor` only verifies local files. Never claim a live model test from its output.

On conflict, preserve local changes and report the path. For removal requested by the user, preview `uninstall --dry-run` with the same target, then use `uninstall`. This removes managed files. It does not restore an earlier release.
