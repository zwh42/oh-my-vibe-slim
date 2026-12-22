---
name: deepwork
description: Implement an authorized change in checked phases, compare diagnostics and verify each requirement.
---

Follow the user's language, permissions and offline limits. Keep plan-only and review-only requests read-only. Reuse any selected method, approval stops and prior answers. No companion skill is required.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.

Check required skills and tools by exact name. Only the parent uses MCP, connectors and plugin tools or runs permitted checks. Delegate local steps with minimal redacted evidence and its source. Never pass secrets. Respect host limits. If delegation is disabled, work locally. If a required tool, answer or approval is unavailable, name the gap and pause dependent steps as unverified. Never bypass restrictions.

1. Define scope. Read project rules, existing edits, callers and tests. Ask one blocking question at a time after inspection. Reuse or assign stable IDs (A1, A2) to observable behaviors and exclusions. Split into independently testable phases. Reuse one method per step. Honor prior answers, cancellations and approval stops. For long work use native Todo if available. Report the current ID, blocker and next check.
2. Establish a baseline. Before editing, run the narrowest relevant permitted check. Record command, scope, case count, exit and failing cases. If unavailable, mark the baseline unknown. Before migrations, permission changes or public contract changes, test one counterexample and check recovery. Confirm that approval and the inspected worktree cover the actual destination. If needed, obtain a read-only second opinion under step 3. Resolve material risk before proceeding.
3. Work directly by default. If delegation helps and is permitted, check agents.list_configs then agents.spawn with a unique name and exact config_name. Use "explore" for a specific question, "omv:oracle" for a risky decision, "omv:fixer" for one change. Give owned paths, preserved edits, exclusions, acceptance ID and test stage. If unavailable, proceed locally and disclose the gap. No generic substitute. For test-first work verify the expected failure before implementing.
4. Keep one writer including yourself. Wait for completion. On failure check status first. If still active or unknown, stop writes. Once stopped, inspect partial edits including new files and rerun the relevant check. Resume the same worker if supported and safe or finish only missing work locally. Never replay uncertain effects.
5. Inspect the diff and rerun the same check yourself. Match diagnostics by path, rule or test and cause, accounting for moved lines. Separate new, existing and resolved failures. Without comparable runs report current findings only. Existing failures can still block acceptance. For an independent review when useful and permitted, give "omv:oracle" the ID, paths, diff and results. Reuse prior findings. Limit extra review to one unresolved risk. Wait and verify. Label local checks as self-review.
6. At a pause, blocker, session change or compaction leave one copyable chat handoff. Include latest request, cancelled actions, boundaries, decisions, worktree and branch, paths, valid evidence by ID, pending effects and next check. No secrets or logs. On resume the latest request wins. Never treat a summary as approval. Recheck permissions, active writers, staged, unstaged and new files even at the same HEAD. Keep only current evidence. Confirm external effects before any retry.
7. When the user supplies local OMV evidence results, reconcile each ID against actual checks. Never invent inputs or trust a verdict without its source. In an existing native goal, respect its budget. Stop on real blockers or when all IDs pass. Do not start a goal, poll or restart a stopped one. Never commit or publish without authorization.

For each acceptance ID separate execution (who, action, exit or stop reason) from verdict (expected vs observed, source and gap). A worker return or interrupted handoff proves no behavior. Use one verdict:
- Stale: a relevant input, test, dependency or config changed since checking. Rerun affected IDs if permitted.
- Failed: a completed check exited nonzero or observed a mismatch, even with success text. Separate environment failures from defects.
- Inspected: source or a supplied report only. Cite it.
- Unverified: denied, interrupted, unknown exit, zero matching cases or missing decisive output.
- Verified: direct current evidence covers the requirement after the last relevant change. A passing build alone covers only the build.

Before retrying, name the new evidence sought. After two equivalent failures on one ID without progress, stop that approach even across alternating tools. Change one assumption or report the blocker and next check. A changed input or new result permits rechecking. For unknown side effects check status first, never replay blindly.
