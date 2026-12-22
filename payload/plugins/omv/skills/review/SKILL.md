---
name: review
description: Inspect a change without edits. Trace regressions and check evidence against requirements.
---

Keep this review read-only. Do not edit, stage or run commands with side effects. Use the user's language and requested format. Reuse previous reviews and supplied criteria.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.

Check required skills and tools by exact name. Only the parent uses MCP, connectors and plugin tools or runs permitted checks. Delegate local steps with minimal redacted evidence and its source. Never pass secrets. Respect host limits. If delegation is disabled, work locally. If a required tool, answer or approval is unavailable, name the gap and pause dependent steps as unverified. Never bypass restrictions.

1. Confirm the comparison. When permitted, default to staged and unstaged changes against HEAD plus relevant untracked files. If shell access is unavailable use a supplied diff or patch. Without a baseline, review current files and label provenance unknown. Clarify only material ambiguity.
2. Reuse acceptance IDs or assign A1, A2 to requested behaviors. Inspect callers, tests and changed logic. Try a concrete failure scenario at each risky boundary. Only for one unresolved material risk without prior review, if allowed, check agents.list_configs and use agents.spawn with config_name "omv:oracle". Supply the ID, paths, expected behavior, diff excerpts and a single claim to try to disprove. Oracle cannot run git. Wait for evidence. If unavailable review locally and disclose the gap.
3. Trace each finding to a trigger and impact. Compare equivalent before/after diagnostics by path, rule or test and cause. Identify new, existing and resolved issues only with evidence. Drop speculative and style-only complaints.
4. Lead with confirmed findings by severity, including path, line, trigger, impact and regression check. If none, say so. For each ID cite the actual observation and source. On pause summarize the range, decisions, gaps and next check in chat. On resume check latest scope, cancellations and actual worktree before reusing evidence. Stop without fixing.

For each acceptance ID separate execution (who, action, exit or stop reason) from verdict (expected vs observed, source and gap). A worker return or interrupted handoff proves no behavior. Use one verdict:
- Stale: a relevant input, test, dependency or config changed since checking. Rerun affected IDs if permitted.
- Failed: a completed check exited nonzero or observed a mismatch, even with success text. Separate environment failures from defects.
- Inspected: source or a supplied report only. Cite it.
- Unverified: denied, interrupted, unknown exit, zero matching cases or missing decisive output.
- Verified: direct current evidence covers the requirement after the last relevant change. A passing build alone covers only the build.

Before retrying, name the new evidence sought. After two equivalent failures on one ID without progress, stop that approach even across alternating tools. Change one assumption or report the blocker and next check. A changed input or new result permits rechecking. For unknown side effects check status first, never replay blindly.
