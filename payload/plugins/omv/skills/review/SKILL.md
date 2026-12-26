---
name: review
description: Inspect a change without edits. Trace regressions and check evidence against requirements.
---

Keep this review read-only. On resume the latest request wins. Ignore old activations and cancelled steps. Review forbids edits, staging and mutating commands.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Inspect supplied scope or current diff and callers. If `.vibe/omv-watchdog.md` or `WATCHDOG.md` exists, check its review-only priorities against the change. Without a baseline label provenance unknown. Check one concrete boundary case per risk; keep quick risk checks to 2–3 focused reads/greps unless verifying a blocker. No speculative issues, no restating already-seen build/test/lint errors, and no unsolicited scope or backwards-compatibility policing.
Tag findings by severity (`[blocker]`, `[concern]`, `[nit]`) with trigger, observable effect and regression check. Every `[blocker]` requires direct evidence (`path + symbol` or exact excerpt; use a line number only from numbered output). Separate new failures from existing ones. State untested gaps. Stop without fixing.

Per ID report source, expectation, result, exit or stop reason. Stale: inputs changed. Inspected: source only. Unverified: worker return alone, blocked, truncated, zero matching cases or missing exit. Failed: mismatch or nonzero even with success text. Verified: current direct evidence.
Check unknown side effects before retrying. After two equivalent failures even across alternating tools, change hypothesis or stop.
