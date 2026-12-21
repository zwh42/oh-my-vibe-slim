---
name: deepwork
description: Implement a complex change in testable phases with one writer, focused checks and an independent review after each phase.
---

Follow the user's scope and language. If the request is only for planning or review, keep it read-only. Ask for the goal if absent.

Use companion skills explicitly supplied with this request once. Keep the selected workflow and pass its constraints to each child. Do not start a second coordinator or swarm. For compatible TDD skills use a single test loop. For test-first work split the writer's brief into test only, parent observes failure, then minimal implementation, parent verifies green. Preserve any active Ponytail level. Keep approvals and offline limits in force.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Batch extra reviews. Pass focused excerpts and paths. Summarize decisions, failed checks and next steps between phases.

1. Read applicable project rules. Identify existing changes, relevant tests, constraints and an observable acceptance check. Split the work into independently testable phases. Explain dependencies and the first check briefly.
2. If delegation is allowed, inspect agents.list_configs. Use agents.spawn with an instance name, an exact config_name and a self-contained message. If a named role is missing, perform only the permitted work locally and explain the gap. Do not replace it with an untyped child.
3. Resolve uncertainties before editing. Use config_name "explore" for independent repository questions that can run concurrently. Wait for their results. Handle external tools and tests in the parent. Respect offline constraints.
4. For each phase assign "omv:fixer" a bounded change with explicit owned paths, requirements, excluded files, existing user edits to preserve, and what to report. Keep one writer including yourself. Wait for completion. On error inspect partial changes before reassignment. Inspect the diff, including new files, and run a focused check yourself.
5. Give "omv:oracle" the acceptance check, paths, relevant diff and observed results. Ask for concrete failure scenarios. Wait and verify each serious finding. Fix confirmed blockers and repeat the check before starting another phase. If a failure repeats, stop the loop and report the evidence and unresolved decision.
6. Check the integrated result against the original request. Report paths changed, tests and outcomes, skipped checks and residual risks. Do not publish or commit without authorization.
