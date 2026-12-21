---
name: review
description: Inspect a change without edits. Trace regressions and check evidence against requirements.
---

Keep this review read-only. Do not edit, stage or run commands with side effects. Use the user's language and requested format. Reuse previous reviews and supplied criteria.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.

Check required skills and tools by exact name. Only the parent uses MCP, connectors and plugin tools or runs permitted checks. Delegate local steps with minimal redacted evidence and its source. Never pass secrets. Respect host limits. If delegation is disabled, work locally. If a required tool, answer or approval is unavailable, name the gap and pause dependent steps as unverified. Never bypass restrictions.

1. Confirm the comparison. Default to staged and unstaged changes against HEAD plus relevant untracked files. Without a baseline, review current files and label provenance unknown. Clarify only material ambiguity.
2. Reuse acceptance IDs or assign A1, A2 to requested behaviors. Inspect callers, tests and changed logic. Try a concrete failure scenario at each risky boundary. For a nontrivial change without a prior review, if allowed, check agents.list_configs and use agents.spawn with config_name "omv:oracle". Supply paths, expected behavior and diff excerpts. Oracle cannot run git. Wait for evidence. If unavailable review locally and disclose the gap.
3. Trace each finding to a trigger and impact. Compare equivalent before/after diagnostics by path, rule or test and cause. Identify new, existing and resolved issues only with evidence. Drop speculative and style-only complaints.
4. Lead with confirmed findings by severity, including path, line, trigger, impact and regression check. If none, say so. For each ID cite the actual observation and source. Distinguish inspected, verified, failed, unverified and stale after later edits. On pause summarize the range, decisions, gaps and next check in chat. On resume recheck the baseline. Stop without fixing.
