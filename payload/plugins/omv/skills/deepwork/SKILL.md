---
name: deepwork
description: Implement an authorized change in checked phases, compare diagnostics and verify each requirement.
---

Use the user's language and respect permissions and offline limits. Keep plan-only or review-only requests read-only. Reuse selected methods, prior answers and approval stops.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Split by acceptance ID into independently testable phases. Establish a baseline with the smallest allowed check, case count and exit, or mark unknown. Read target lines. Reproduce, isolate and make a minimal fix. Preserve other edits. No commit or publish without authorization.
Use one writer. Filter bulky searches or logs inside `run_typescript` when available, returning only decisive lines and exits. On resume or after compaction recheck scope, cancellations, worktree, pending effects and `omv handoff` if available. If writer status is unknown stop edits. Rerun equivalent checks after changes. Compare failures by cause.
Before high-risk edits, stop-loss or final delivery, run one focused counterexample check (label self-check vs independent review). Resolve or explicitly waive any evidence-backed `[blocker]`, address or justify `[concern]`, and treat `[nit]` as non-blocking.
Optional delegation: if `omv:oracle` is available for a high-risk decision or pre-delivery check, delegate one concise read-only counterexample review instead of continuous polling.

Per ID report source, expectation, result, exit or stop reason. Stale: inputs changed. Inspected: source only. Unverified: worker return alone, blocked, truncated, zero matching cases or missing exit. Failed: mismatch or nonzero even with success text. Verified: current direct evidence.
Check unknown side effects before retrying. After two equivalent failures even across alternating tools, change hypothesis or stop.
