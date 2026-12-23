---
name: review
description: Inspect a change without edits. Trace regressions and check evidence against requirements.
---

Keep this review read-only. On resume the latest request wins. Ignore old activations and cancelled steps. Review forbids edits, staging and mutating commands.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Inspect supplied scope or current diff and callers. Without a baseline label provenance unknown. Check one concrete boundary case per risk. No speculative issues.
Rank findings by impact with trigger, effect and regression check. Never guess a line from unnumbered text. Cite path + symbol or exact excerpt. Use a line number only from numbered output. Separate new failures from existing ones. State untested gaps. Stop without fixing.

Per ID report source, expectation, result, exit or stop reason. Stale: inputs changed. Inspected: source only. Unverified: worker return alone, blocked, truncated, zero matching cases or missing exit. Failed: mismatch or nonzero even with success text. Verified: current direct evidence.
Check unknown side effects before retrying. After two equivalent failures even across alternating tools, change hypothesis or stop.
