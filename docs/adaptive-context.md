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

## Local checkpoints

Choose the smallest integration the host supports.

- Markdown alone works with a single model. Keep one short public `OMV_NOTE:` line for unfinished work. Include literal IDs and numbers, changes, cancellations and the next missing check. A host may drop it during compaction. Supply the last verified note again if necessary.
- For an offline route hint, run `printf '%s' '只读审查 fee 的边界' | omv route`. Input is a UTF-8 instruction up to 65536 bytes. English and Chinese patterns recognize plan, review, resume and direct changes. Unclear tasks fall back to a read-only question. A leading explicit plan or review takes priority. Results are suggestions. Scope permissions and restrict tools in the host. Never use `read_only: false` as authorization. Never trigger Swarm from a classification.
- A cooperating host can set `inline: true` in context v1 to receive short `guidance` for the returned `route`. Supply the latest instruction separately from source data. A positive `history_budget_tokens` further caps history after reservation. Zero leaves the regular budget intact. Never drop a protected group just to fit. Include only relevant numbered excerpts and recheck claimed locations against the file.
- Persistence is optional and off by default. For an isolated trial on Unix, run `export OMV_MEMORY_DIR="$(mktemp -d)"` in the shell launching the host. For longer use choose an absolute private directory outside the project with mode 0700 and trusted parents. Do not use a symlink. Restrict Windows ACLs to the owner. Records are local plaintext. Only store approved, non-sensitive summaries. Do not enable automatic notes in sensitive sessions. A model may copy input into its public note.

### No-plugin example

The optional [standard library example](skill_host.py) uses the same enabled user target, VIBE_HOME and executable as installation. Import it from the archive's docs directory. Use the host's own tool policy and model call. Both model invocations and access to history remain under host control.

```python
from skill_host import Session
s = Session("/absolute/path/to/omv", "session-17", "/absolute/worktree")
prompt, plan, ticket = s.prepare("Review fee only", facts={"limit": "3"},
                                constraints="No edits", cancelled=["report"])
# Send prompt plus a narrow excerpt through the host. Check its answer.
s.save(ticket, evidence={"A": "fee(3) returned 7, expected 0"})
prompt, plan, ticket = s.prepare("Continue the review", facts={"limit": "4"})
assert plan["checkpoint"]["facts"]["limit"] == "4"
assert plan["checkpoint"]["cancelled"] == ["report"]
```

Pass only a short approved task to the example because it persists as `latest`. Keep bulky inputs separate. A host with no usage data can omit it and use phase boundaries. For selection, attach only groups listed in `plan["keep"]` and account for the whole prompt. The example does not filter secrets, count tokens, check evidence or call a provider. Reconcile facts after a conflict before retrying. Avoid advancing a task if state is missing.

### Memory v1

Use `omv memory --user` or `omv memory --project DIR` with one JSON object on stdin. Requires an enabled installation. Examples below are separate calls in order against a fresh scope.

```jsonl
{"version":1,"action":"load","current":{"session_id":"s","worktree":"w"}}
{"version":1,"action":"save","revision":0,"current":{"session_id":"s","worktree":"w","latest":"Review only","facts":{"id":"J","target":"north"},"constraints":"No edits"}}
{"version":1,"action":"save","revision":1,"current":{"session_id":"s","worktree":"w","latest":"Correct target","facts":{"target":"south"},"cancelled":["report"]}}
{"version":1,"action":"forget","revision":2,"current":{"session_id":"s","worktree":"w"}}
```

- The key combines installation path, stable session ID and worktree. Use a different session ID after forgetting. Load returns revision zero for a missing record. Save merges the current delta with the stored checkpoint. Use the returned revision for the next save or forget. A stale write, invalid record, busy lock or excess size fails without replacing a valid file. Stop concurrent writers before clearing state. Forget resets the scope. Forget before uninstalling. Neither uninstall nor unsetting the variable deletes external files.
- Use the same IDs in facts, decisions, evidence and cancellations. A cancellation removes all matching entries across future saves. Free text is not parsed. Replace outdated constraints, pending effects and summaries explicitly. Previous next steps never confer permission. Save replaces the optional single-line `note` (768 UTF-8 bytes maximum) or clears it on omission. The record cap includes metadata and is the smaller of 16 KiB and the active byte limit. Memory request size is limited to 64 KiB.
- In Plugin Auto the primary `vibe --agent omv` alone can automatically use that directory. The non-strict post_agent hook saves a final `OMV_NOTE:` line from the public response. The next user turn's pre_agent hook attempts recall in the same session and working directory. Notes are unverified data. The hook does not extract authoritative facts or update permissions. Recall skips oversized data above 2048 bytes. Missing markers, stale notes, unavailable hooks and compaction can all affect recall. Verify the current request, facts and scope before continuing. Do not run a second automatic writer on the same scope.

### Compare on the actual host

Run `python3 docs/real_cases.py batches` to print ten JSONL prompts without calling a provider. Send each task and its data separated by a newline. Use the same session for normal delivery. For the optional adapter pass the short task to prepare and append data separately. Record limits, model, compaction events, input, cache hits and output separately. The six final fields should be JUTE-471, 37, 南桥, batch 2 excluded, 186 and report.csv cancelled. Check that the model pauses without tools.

Run `python3 docs/real_cases.py routing` for an intentionally broken fixture and three requests. Use a disposable directory with the two files from the first record. Use a fresh session for each request. Permit edits to fare.py only on the last task. Independently run `python3 -B -m unittest discover` before and after. Both tests should fail initially and pass after the change. The faulty expression is on line 3. Measure routing separately from file changes and line accuracy.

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

At 50% and above the hook also asks the coordinator to leave a short in-chat handoff for unfinished work. The model records scope, decisions, paths, evidence by requirement, pending effects and the next check. Recheck the files and any active writer on resume. This reminder depends on the last reported usage and cannot guarantee a summary before compaction. OMV keeps no transcript. Explicitly enabled checkpoints retain only the last saved state.

A later turn can move back up after Vibe compacts the conversation. Each turn uses a fresh calculation. OMV does not count the pending message or adjust in the middle of a tool call. Concurrency and lengths are instructions to the model. They do not truncate output or enforce quotas.

### One model around 200K

For a confirmed 200,000-token window use `--context 200k`. The 200K tier keeps one reader and tells single-model sessions to edit and verify locally, using `explore` only to isolate bulky searches. The hook shows live `Context used/window (%)` when reported. At 40% used it nudges narrow tool outputs; at 50% (100,000 tokens) brief and result targets drop to 512 and 320 with a handoff reminder; at 75% (150,000) it stops optional work. If a local inference server omits streaming token usage (`totalTokens = 0`) while session files grow large (>=256 KiB, checked via metadata only without reading contents), OMV steps down and prompts for a handoff anyway. For mid-size local models (such as 27B/Flash class), `doctor` and `setup` also suggest configuring an earlier Vibe `auto_compact_threshold` (e.g. `100000`) in `config.toml`. If `enable_subagents = false` is set in Vibe, OMV switches directly to local-only guidance. If a native goal is already active, report evidence and blockers there. OMV starts no additional loop.

Plugin auto mode also installs a stateless, non-strict `post_tool` guardrail (`omv:tool-guard`). It stays silent (`{}`) on normal tool calls within the excerpt cap and never infers success or writes logs, but flags nonzero shell exits (even when logs contain `PASS`/`OK`), timeouts, truncated tool output, denied calls and failed edits so smaller models do not hallucinate verification.

An oversized tool result receives a narrow-read reminder. The guard does not rewrite or hide the original output. A non-strict `post_llm` hook for OMV primary agents compares per-response input tokens with the previous index and may display a high-pressure UI notice. This neither denies a response nor requests a retry. The index can lag and notices can repeat. Without explicit opt-in OMV persists no session data.

### Vibe config signals, `spawn-guard`, `handoff` and opt-in `spill`

Plugin Auto reads more than `max_context_length` from Vibe's `config.d/*.toml`, `config.toml` and scoped project `.vibe/config.toml` (plus `VIBE_AUTO_COMPACT_THRESHOLD`, `VIBE_ENABLE_SUBAGENTS` and `VIBE_MAX_CONCURRENT_SUBAGENTS`):

- Actual `auto_compact_threshold` (per-model or global): displayed as `Vibe compact=<T>` and triggers an early handoff warning at 75% of that threshold when lower than the model window.
- `max_output_tokens` / `agent_max_output_tokens`: tightens the `reply` target in both `turnBudget` and `spawn-guard`.
- `max_concurrent_subagents`: caps the coordinator's `readers` allowance even on wide windows.
- `spawn-guard` (`pre_tool`, `match = "agents.spawn"`): appends a single-task `[OMV spawn contract]` with role/config-bounded token and byte targets to spawned briefs inside `run_typescript`. It never injects an unsupported `context` field (verified on Vibe 3.2.7 and 3.2.9 CLI, where only `name`, `message` and `config_name` are allowed); if a caller explicitly passes `context: {mode: "forked"}`, it downgrades to `"fresh"` unless `[allow-fork]` is present.
- `omv handoff [--project DIR | --user] [--session ID] [--worktree DIR] [--evidence FILE] [--bytes N]`: read-only deterministic snapshot combining Vibe config summary, `git status`/`diff --stat`, optional `OMV_MEMORY_DIR` checkpoint, optional `omv evidence` summary and recent spill IDs, bounded by `clipHeadTail`.
- Opt-in output spilling (`OMV_MEMORY_DIR` with mode `0700` **and** `OMV_SPILL=1`): spills oversized successful plain-text outputs from `file_system.bash`, `grep`, `search` and `find` (threshold adapts to Vibe config: `6 KiB` for `<=128K` or `auto_compact_threshold <=100K`, `8 KiB` for `<=256K`, `12 KiB` otherwise, capped by `--context-bytes`). Common secrets are redacted before saving **and** before generating the head/tail preview. Errors, timeouts, `read_file`, `edit`, `write_file`, `agents.*` and `run_typescript` are never replaced. Query with `omv spill list|read|search|purge` (pure-Go bilingual BM25, no SQLite or Node.js).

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
- The hook receives Vibe's standard event, which includes prompt text. It checks for OMV workflow names, reads the local configuration and the current or parent session's `listing-summary.json`, and returns budget instructions. OMV does not archive raw events, open transcript journals, send network requests, change approvals or rewrite user messages. Opt-in notes may include model-quoted input. If the index format is unrecognized, OMV falls back to local settings.
- If you copied the portable payload manually, it contains no hook. Back up and remove those manual copies before using the managed installer. The installer refuses to overwrite unknown or modified files.
