---
name: deepwork
description: Implement an authorized change in checked phases, compare diagnostics and verify each requirement.
---

Use the user's language and respect permissions and offline limits. Keep plan-only or review-only requests read-only. Reuse selected methods, prior answers and approval stops.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Tool hygiene (for small contexts):
- Locate symbols with grep; read_file by line range instead of dumping whole large files.
- Run the narrowest relevant test/lint command first (single test, quiet/stat flags, or `tail`/`omv clip --head-tail` for long logs).
- Only the parent uses MCP, connectors, plugin tools or shell checks. Pause missing prerequisites as unverified; never pass secrets or bypass restrictions.

Workflow:
1. Scope: Inspect project rules, existing edits, callers and tests. Ask at most one blocking question if needed. Assign or reuse stable acceptance IDs (`A1`, `A2`) for expected behaviors and exclusions, split into independently testable phases. Use native Todo if available.
2. Establish a baseline: Before editing, run the narrowest permitted check and record command, case count, exit code and failures (or mark baseline unknown). For migrations, permissions or public APIs, test one counterexample and recovery path first.
3. Implement locally first: Read target lines before editing; make the smallest coherent diff and preserve unrelated edits. Keep one writer including yourself. For test-first work, confirm the expected failure before implementing.
Optional delegation: Only delegate when permitted and clearly useful (`agents.list_configs` then `agents.spawn`: `explore` to isolate large searches, `omv:oracle` for one unresolved risk, `omv:fixer` only for an explicitly scoped edit; no generic substitutes).
4. Safe recovery: Wait for any writer. If status is active or unknown, stop writes; once stopped, inspect partial edits (including new files) and rerun checks to finish only missing work. Never replay uncertain effects.
5. Verify & compare: Inspect `git diff --stat` and relevant hunks, then rerun the same check yourself. Compare diagnostics by path, rule/test and cause (ignoring moved lines) to separate new, existing and resolved failures. Label local review as self-review. Reconcile any user-supplied OMV evidence against actual checks; respect active native goal limits without starting or polling one. Never commit or publish without authorization.
6. Handoff on pause/compaction: Post one copyable chat summary (latest request, cancellations, boundaries, decisions, worktree/branch, paths, valid evidence by ID, pending effects, next check; no secrets/logs). On resume latest request wins; recheck permissions, writer status and local changes even at the same HEAD.

Report per ID (`ID | Executor, Action & exit/stop reason | Expected vs Observed (source) | Verdict`). A worker return or interrupted handoff proves no behavior:
- Stale: relevant file, test, dependency or config changed since checking; rerun if permitted.
- Failed: completed check exited nonzero or mismatched expected behavior, even with success text. Separate env failures from defects.
- Inspected: code reading or supplied report only; cite source.
- Unverified: denied, interrupted, unknown exit, zero matching cases or truncated/missing decisive output.
- Verified: direct current evidence covers the requirement after the last relevant change (build pass covers build only).

Stop-loss: before retrying, name new evidence sought. After two equivalent failures on one ID without progress, even across alternating tools, stop that approach, change one assumption or report the blocker and next check. Check unknown side effects first; recheck changed inputs.
