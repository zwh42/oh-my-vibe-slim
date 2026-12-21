---
name: review
description: Review a change without editing it. Verify concrete defects, regression risks and missing checks against the intended behavior.
---

Keep this review read-only. Do not fix issues, write files, stage changes or run commands with side effects. Report in the user's language.

Honor explicit review criteria and output groupings. When the user requests independent review angles, give separate read-only Oracle instances focused excerpts if permitted. Keep the results grouped as requested. Reuse existing evidence. Avoid duplicate reviews, write operations and nested swarms.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Batch extra reviews. Pass focused excerpts and paths. Summarize decisions, failed checks and next steps between phases.

1. Identify the requested range. By default inspect staged and unstaged changes relative to HEAD, plus relevant untracked files. In a new repository inspect the current files. If the target is ambiguous, clarify it. Preserve unrelated work.
2. Read the changed logic and the nearest callers, constraints and tests. For a nontrivial change without an existing review, if delegation is allowed, inspect agents.list_configs and use agents.spawn with config_name "omv:oracle". Supply the intended behavior, exact paths and relevant diff excerpts. The reviewer cannot run git. Wait for its result. If unavailable, review locally and disclose the gap. Never substitute a generic agent.
3. Independently trace each candidate issue from a reproducible trigger to the observable consequence. Distinguish regressions from pre-existing issues. Discard speculative or style-only objections.
4. Keep any requested report format. Otherwise lead with confirmed findings in descending impact. Give path and line, trigger, impact and a minimal regression check. If none are confirmed, say so. Report untested assumptions and checks actually performed. Stop after the review.
