---
name: review
description: Inspect a change without edits. Trace regressions and check evidence against requirements.
---

Keep this review read-only. On resume the latest request wins. Ignore old activations and cancelled steps. Review forbids edits, staging and mutating commands.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Use the user's language and requested format. Reuse prior reviews and supplied criteria.

1. Scope & diff: Default to staged/unstaged changes against HEAD plus relevant untracked files (start with `git diff --stat`, then inspect changed hunks and callers via grep and line ranges). Without shell access, use a supplied patch; without a baseline, review current files and label provenance unknown. Only the parent uses MCP, connectors, plugin tools or permitted read-only checks.
2. Inspect & challenge: Reuse or assign acceptance IDs (`A1`, `A2`). Check callers, tests and changed logic with one concrete failure scenario at each risky boundary. Work locally by default.
Optional delegation: only for one unresolved material risk when permitted, check `agents.list_configs` and spawn `omv:oracle` with ID, paths, expected behavior, diff excerpts and one claim to disprove (Oracle cannot run git).
3. Findings first: Compare equivalent before/after diagnostics by path, rule/test and cause; separate new, existing and resolved issues only with evidence. Drop speculative or style-only nitpicks. Lead with confirmed findings by severity (`path:line | trigger | impact | regression check`), or state none found. Stop without fixing.
4. Pause/resume: On pause note range, decisions, gaps and next check in chat; on resume check latest scope, cancellations and actual worktree before reusing evidence.

Report per ID (`ID | Action & exit/stop reason | Expected vs Observed (source) | Verdict`). A worker return or interrupted handoff proves no behavior:
- Stale: relevant file, test, dependency or config changed since checking.
- Failed: completed check exited nonzero or mismatched expected behavior, even with success text. Separate env failures from defects.
- Inspected: source or supplied report only; cite it.
- Unverified: denied, interrupted, unknown exit, zero matching cases or truncated/missing decisive output.
- Verified: direct current evidence covers the requirement after the last relevant change.

Stop-loss: before retrying, name new evidence sought. After two equivalent failures on one ID without progress, even across alternating tools, stop that approach, change one assumption or report the blocker and next check. Check unknown side effects first; recheck changed inputs.
