# Adaptive context in Oh My Vibe Slim

OMV adjusts the amount of work handed to agents at the start of each turn. The default mode is `auto`. The minimum supported version is Mistral Vibe CLI 3.2.7. Vibe handles conversation compaction and the provider's actual input limit.

## Delivery and budgeting

`--delivery plugin` supports host hooks and named agents. `--delivery skill-only` installs the auto entry and three relative playbooks under `skills/omv/` with a receipt at the host root. The short selector works even if the host only loads SKILL.md. In either delivery the default workflow picks a playbook by outcome, including reproduction for defects and a matched baseline for performance work. A request for a plan or review still stops before changes. Swarm is manual and plugin-specific.

Both deliveries use the same window resolver, manual ceiling, optional UTF-8 limit and pressure rules. With `--mode auto`, Plugin reads the latest index or a supported host observation. Skill-only uses the window rendered on install and any smaller live limit the model can see. Refresh the standalone text with a preview and upgrade after changing config or models. With no current measurement, report unknown usage, keep reads narrow and update a short in-chat checkpoint between phases. Do not estimate occupancy from billing. Explicit zero from a supported observation permits recovery. Static freezes targets. Neither delivery grants permission or forces a model to obey instructions.

## Context projection

A cooperating host may run `omv context --project DIR` or `omv context --user` with a JSON request on stdin. Use the same target and environment as installation. This optional interface works with both deliveries. Native Vibe does not call it automatically. It changes no files, calls no model and never reads conversation logs. No executable is required to use the standalone skill itself.

```json
{
  "version": 1,
  "window_tokens": 200000,
  "used_tokens": 100000,
  "reserved_tokens": 50000,
  "current": {
    "session_id": "s1",
    "worktree": "repo-a/tree-1",
    "latest": "Review only",
    "constraints": "No writes",
    "cancelled": ["edit"],
    "evidence": {"A1": "test_filter returned 1"},
    "pending": "Check prior writer",
    "next": "Inspect the failing assertion"
  },
  "groups": [
    {"id": "read1", "read_key": "a.go:1-40", "tokens": 600},
    {"id": "read2", "read_key": "a.go:1-40", "tokens": 610},
    {"id": "last", "protected": true, "tokens": 400}
  ]
}
```

- Use trusted host measurements. Supply positive current capacity when known. Omit `used_tokens` for unknown occupancy. The returned `phase` is normal, narrow, handoff, critical, unknown or static. The working window cannot exceed a known smaller limit. `brief_tokens`, `result_tokens`, `max_readers` and `context_bytes` guide subsequent work. A zero byte cap means off.
- Send the last returned `checkpoint` as `previous` to merge within the same session and worktree. Supply the latest user request every time. A nonempty constraints or pending field replaces that full field. Omission carries it forward. Set it explicitly to “none” when cleared. Key decisions and evidence by ID. An empty update removes a previous value. Cancellation IDs accumulate and remove matching facts. Use a new ID for a new authorization. Recheck old evidence, permissions, active writers and actual local changes before resuming. A checkpoint cannot authorize a write.
- History selection is optional. Pass oldest-first atomic groups with unique IDs. Never split calls from results. Reserve tokens for the system, tools, checkpoint, new request, output and a safety margin. Mark protected constraints, unresolved errors and side effects. Only set `read_key` on interchangeable successful reads of the same scope and range, and `covered` on work already represented by the checkpoint. In auto, superseded unprotected reads can be omitted. The most recent group, protected groups, latest keyed reads and uncovered work must fit. Remaining room goes to a contiguous recent suffix of covered groups. Static retains all groups. The example under a 200K limit keeps read2 and last, omits read1 and leaves 148990 tokens after reservation.
- Apply `keep` only to the next model request. Preserve the original host history. Recount before sending. The helper relies on supplied counts and cannot verify semantic coverage. Reject a nonzero exit without modifying history. Unknown capacity, insufficient reserve or oversized protected history can require native compaction. Input is bounded at 1 MiB and 4096 groups. A checkpoint is limited to 16 KiB or the configured smaller byte limit. Keep secrets out of all metadata.

## Custom harnesses

Use the [host interview](../INSTALL.md) to select `--harness-config /absolute/file` or `--harness-config manual`. When a file is selected, auto mode reads it on each turn. It uses explicit window sizes and leaves compaction to the host. The text fallback also respects smaller windows detected at installation. Refresh it with a preview and upgrade after reducing the configured window. Keep a manual cap if the file may become unavailable. Under static mode re-run the installer for any window change.

**Optional input for harness maintainers.** If the session index is unavailable, add an `omv_context` object to the standard `pre_agent` JSON. This extension belongs to OMV. Supply current occupied tokens after any compaction, excluding cumulative billing. Generate it from host metadata on each turn. Never take it from the user prompt.

```json
{
  "hook_event_name": "pre_agent",
  "input_kind": "user",
  "agent_name": "omv",
  "cwd": "/work",
  "session_id": "example",
  "omv_context": {
    "version": 1,
    "session_id": "example",
    "window_tokens": 200000,
    "used_tokens": 100000
  }
}
```

Expect `hook_specific_output.additional_context` to include `Context 100k/200k (50%)` and a handoff. At 150000 expect no optional work. At zero expect the normal budget, even if the session directory remains large. Send a nonempty matching session ID and integer counts up to 100000000, with a positive window and nonnegative usage. An accepted sample replaces that session's index usage only. Its window can supply an unknown value or lower an existing limit. A worker cannot increase the parent's transfer budget. Invalid samples fall back to the index and normal missing-usage handling. Native installations ignore this extension.

The optional `probe --harness EXECUTABLE --json` runs the actual CLI with a temporary test configuration. It checks the final user message received on loopback, including after resume and compaction. Inspect each item. A missing request or an unsupported CLI argument leaves checks unverified. Probe results do not exercise your deployed config or certify the optional event extension. Verify that extension with host-generated events like the example above.

## Start here

The standalone core handles all adaptive behavior without companion skills. Linux users can [install the single executable](../README.md#linux). For the cross-platform ZIP, download the [offline release](https://github.com/zwh42/oh-my-vibe-slim/releases/latest), verify the checksum and extract it. From the extracted directory, choose the [binary for your platform](../README.md#install-from-the-offline-zip). This example uses Apple Silicon.

```sh
OMV="$PWD/bin/omv-darwin-arm64"
PROJECT="$HOME/Projects/my-app"
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
cd "$PROJECT"
vibe --agent omv
```

In a trusted project, open `/hooks` and look for `omv:context`. Try `/omv:auto Explain how the test runner discovers tests`. For user-wide installs, use `--user` on every installer command in place of `--project "$PROJECT"`.

**Upgrading.** Run the new installer once and start a fresh session. Existing model aliases and manual limits are retained. If you enabled optional OMV packs, use the with-packs edition to keep them or pass `--with none` to the core installer to remove their managed copies. Use the following command for fully automatic sizing if you previously set limits. It also switches a static install back to auto.

```sh
"$OMV" install --project "$PROJECT" --mode auto --context auto --context-bytes auto
```

## What changes during a session

A [Vibe pre_agent hook](https://docs.mistral.ai/vibe/code/cli/hooks) runs before the model sees a turn. For both OMV primary agents, Fixer and Oracle it adds short, numeric instructions. When using another primary agent, OMV adds them only for an explicit managed `/omv` shortcut, `/omv:auto`, `/omv:plan`, `/omv:deepwork` or `/omv:review` request. For `/omv:swarm`, the hook confirms only a leading command on the current user turn, outside any child session. It never promotes a mention in prose to a Swarm request. You can keep using your existing skills, including pstack, Matt Pocock and Ponytail.

| Model window in tokens | Max concurrent readers | Target tokens per brief | Target tokens per result |
| --- | ---: | ---: | ---: |
| Below 128,000 | 1 | 512 | 320 |
| 128,000–199,999 | 1 | 1,024 | 512 |
| 200,000–255,999 | 1 | 1,024 | 512 |
| 256,000–511,999 | 2 | 2,048 | 1,024 |
| 512,000–999,999 | 3 | 4,096 | 1,536 |
| 1,000,000 and above | 4 | 6,144 | 2,048 |

The restricted `omv-inspect` profile shares the omv model and context settings. Its own budget suggests a length per finding and asks it to work locally. It receives no Swarm confirmation.

A large window alone gives no reason to start more agents. Start with one task and one check. If you have one model, let all roles inherit it and pass only the paths, excerpts and expected result for the current step. Parallel reads are optional and only useful for independent questions.

Each handoff uses the smaller budget of the two participants. On a 256K coordinator with a 128K Oracle, two read-only investigations can run at once. The Oracle brief targets 1,024 tokens and its response targets 512. The coordinator still uses a single writer.

OMV compares the last reported context usage with the role's working window. It ignores cumulative billing totals.

| Last reported usage | Action | Example for 256,000 tokens |
| --- | --- | --- |
| Below 50% or unavailable | Use the base tier | Up to 2 readers, 2,048 / 1,024 tokens |
| 50% to below 75% | Step down one tier | 1 reader, 1,024 / 512 tokens |
| 75% and above | Use the smallest tier | 1 reader, 512 / 320 tokens |

At 50% and above the hook also asks the coordinator to leave a short in-chat handoff for unfinished work. The model records scope, decisions, paths, evidence by requirement, pending effects and the next check. Recheck the files and any active writer on resume. This reminder depends on the last reported usage and cannot guarantee a summary before compaction. OMV never writes a separate session history.

A later turn can move back up after Vibe compacts the conversation. Each turn uses a fresh calculation. OMV does not count the pending message or adjust in the middle of a tool call. Concurrency and lengths are instructions to the model. They do not truncate output or enforce quotas.

### One model around 200K

For a confirmed 200,000-token window use `--context 200k`. The 200K tier keeps one reader and tells single-model sessions to edit and verify locally, using `explore` only to isolate bulky searches. The hook shows live `Context used/window (%)` when reported. At 40% used it nudges narrow tool outputs; at 50% (100,000 tokens) brief and result targets drop to 512 and 320 with a handoff reminder; at 75% (150,000) it stops optional work. If a local inference server omits streaming token usage (`totalTokens = 0`) while session files grow large (>=256 KiB, checked via metadata only without reading contents), OMV steps down and prompts for a handoff anyway. For mid-size local models (such as 27B/Flash class), `doctor` and `setup` also suggest configuring an earlier Vibe `auto_compact_threshold` (e.g. `100000`) in `config.toml`. If `enable_subagents = false` is set in Vibe, OMV switches directly to local-only guidance. If a native goal is already active, report evidence and blockers there. OMV starts no additional loop.

Plugin auto mode also installs a stateless, non-strict `post_tool` guardrail (`omv:tool-guard`). It stays silent (`{}`) on normal tool calls within the excerpt cap and never infers success or writes logs, but flags nonzero shell exits (even when logs contain `PASS`/`OK`), timeouts, truncated tool output, denied calls and failed edits so smaller models do not hallucinate verification.

An oversized tool result receives a narrow-read reminder. The guard does not rewrite or hide the original output. A non-strict `post_llm` hook for OMV primary agents compares per-response input tokens with the previous index and may display a high-pressure UI notice. This neither denies a response nor requests a retry. The index can lag and notices can repeat. Hooks persist no separate session history.

### Optional UTF-8 limit & diff summary

`--context-bytes 200000` and `--context-bytes 200KB` mean 200,000 bytes. `200KiB` means 204,800. The range is 1 to 1,073,741,824 bytes. K and M are decimal, KiB and MiB binary. Enter `200k bytes=200KiB` in setup to set both values or `bytes=auto` to remove only the byte limit. It is off by default and retained on upgrade.

Both installation modes ask for each excerpt, brief and result to fit both limits. The auto hook can flag a long incoming prompt. It does not truncate messages or count the whole conversation in bytes. There is no fixed conversion between UTF-8 length and tokens.

To bound a specific stream locally, run `"$OMV" clip --project "$PROJECT" < log.txt` (or standalone `"$OMV" clip --bytes 16KB --head-tail < log.txt`). `--head-tail` keeps ~20% head and ~80% tail where build and test failures usually appear, streaming in `O(limit)` memory. Truncation or invalid UTF-8 always exits nonzero; treat partial output as incomplete evidence. To summarize a large unified diff within a strict byte cap before review (especially for `omv-inspect`), run `"$OMV" diff-summary --bytes 32KB < patch.diff`.

## Switching models

To try two windows on the same installation, replace the aliases below with models already configured in Vibe. Run each command from the project root for a new session.

```sh
vibe --agent omv --model small-local
vibe --agent omv --model wide-local
```

OMV follows the model Vibe records for the session, including changes visible in its local session index at the next turn. No reinstall is needed. A model's maximum window and the remaining space in the conversation are separate inputs.

1. For model identity, the session's active alias wins. If missing, OMV uses the role's configured alias or the inherited model. Local defaults come from `VIBE_ACTIVE_MODEL` or `active_model`.
2. For the window, OMV reads `max_context_length` (falling back to `context_window` or `context_length` if present, matching by alias or model name) from user `config.d/*.toml`, user `config.toml` and the installed project's `.vibe/config.toml` (including subdirectories of that project) in that order, taking the smaller of local config and a matching cached session card when both are available. If neither is available it checks selected versioned Mistral IDs. It never probes a provider.
3. Unknown models use the 128K tier unless you supply a working window. When the active model's window is missing from Vibe config, session metadata, and `--context`, `omv setup` explicitly prompts for it and the runtime hook asks the coordinator to ask the user once (via `ask_user_question` if available) on a fresh turn. If a local server runs a smaller window than its model card advertises, set the real `max_context_length` in Vibe or set an OMV limit.
4. With unavailable session metadata, OMV uses local settings and skips usage-based reductions. A disabled or failed hook leaves the text fallback in the plugin. The fallback uses the 128K tier or a smaller manual cap. Compaction can remove the hook instructions and parts of combined skills. Recheck the latest request, cancelled actions, active writer and changed inputs before continuing. An old Swarm activation never carries forward.

### First turn uses the fallback

Check `/hooks` in a fresh session for `omv:context`. An OS launch check can delay the first execution of the helper. The updated installer gives the hook up to 10 seconds, including startup. A normal run returns immediately when the helper finishes. If it times out, Vibe continues the turn with the text fallback and tries the hook again on the next turn. Rerun the updated installer for the same target and start a new session to replace an older three-second deadline.

Example Vibe model entry for a provider already named `local`. Set the name and window to the values your server actually supports.

```toml
[[models]]
name = "my-code-model"
alias = "small-local"
provider = "local"
max_context_length = 262144
```

## Overrides and static installations

Run the examples from the project root. Each is independent.

```sh
# Cap the coordinator and its inherited model at 256,000 tokens.
"$OMV" install --context 256k

# Use a smaller review model with a separate working window.
"$OMV" install --model oracle=review --context oracle=128k

# Clear one role's manual limit.
"$OMV" install --context oracle=auto

# Turn off hooks and compute fixed budgets once.
"$OMV" install --mode static
```

Use decimal K/M or an exact count from 16,000 to 100,000,000. The smaller known model window always wins. Limits survive upgrades. Changing a role's `--model` assignment clears that role's previous manual limit unless you supply a new one. `--context auto` clears all token limits. `--mode auto` enables turn-by-turn adaptation. The two flags are independent.

In auto mode, Vibe manages [native compaction](https://docs.mistral.ai/vibe/code/cli/configuration-reference) so a model switch cannot leave an OMV threshold designed for a larger window. Static mode retains the 1.2 behavior for eligible custom models. For an explicitly named non-Mistral provider model with a known window of at least 16K, OMV can set a per-alias threshold of 62.5% of the budget, subject to Vibe's minimum and a 400,000 cap. Existing global and model thresholds are preserved. Project installs only emit aliases defined in that project or explicitly selected with `--model`. Plugin-only installs leave compaction to Vibe. Rerun the static installer when the model changes.

## Local files and troubleshooting

- `doctor` verifies the installation and previews the base tiers from local configuration. Runtime overrides and session usage are visible only at turn time. Check `/hooks` in a new session if a workflow seems stuck at its fallback.
- Plugin auto mode installs `ai.mistral.vibe/hooks.toml`, `omv-context.json` and a platform-specific copy of the OMV executable under `plugins/omv/`. No additional interpreter, network service or background process is needed. The hook runs in Vibe's plugin working directory. On macOS and Linux its command references the installed executable by absolute path because Vibe removes executable permissions from the session copy. Rerun `install` after moving the project. Keep the executable and machine-specific paths out of source control. Use static mode for a text-only deployment.
- The hook receives Vibe's standard event, which includes prompt text. It checks for OMV workflow names, reads the local configuration and the current or parent session's `listing-summary.json`, and returns budget instructions. It never stores prompts, opens transcript journals, sends network requests, changes approvals or rewrites the user's message. If the index format is unrecognized, OMV falls back to local settings.
- If you copied the portable payload manually, it contains no hook. Back up and remove those manual copies before using the managed installer. The installer refuses to overwrite unknown or modified files.
