---
name: swarm
description: Coordinate independent local investigations and verify one combined result for this request.
user-invocable: true
disable-model-invocation: true
---

Run Swarm only for this explicit user invocation. The first token of the current user message must be `/omv:swarm`; otherwise ignore this skill completely. Never infer it from task size, quoted examples, another skill, history or a prior turn, and never carry it into the next request. If asked to explain the command, just answer. Without a task, ask for the goal and stop.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Stay in the user's language. Preserve approvals, project rules, selected methods and offline limits. Questions, plans and reviews stay read-only; no new permission to edit, commit or publish.

1. Scope & roles: Define goal, exclusions and checks by ID; resolve blocking ambiguity first. Check `agents.list_configs` if delegation is permitted. For a single indivisible task or unavailable delegation, explain briefly and work locally.
2. Split independent reads: Partition independent questions by ID and path, merge duplicates, and track each ID (`pending`, `active`, `returned`, `blocked`). Filter bulky output inside `run_typescript`. Serialize shared cache, port, database or generated-file use in the parent. Spawn `explore` (facts) or `omv:oracle` (risk) with unique names and exact `config_name` within host and budget limits (with 1 slot, run sequentially). No nested delegation or generic substitutes. Only the parent asks the user, uses MCP/plugin tools or runs checks; send minimal redacted excerpts (no secrets).
3. Fault handling: On rate limit, stop launching readers, reduce to one and defer to host backoff. On quota exhaustion or denial, pause affected IDs; never poll or blindly retry. On timeout, confirm the original worker stopped, inspect partial work, keep valid returns and resume only missing IDs if safe (otherwise finish locally). Never replace a worker with unknown status.
4. Edits & reconciliation: Wait for readers and resolve conflicts against source/tests. For authorized edits only, check baseline and one risky counterexample; keep one writer (`omv:fixer` or local) and never overlap edits with readers. Confirm any failed writer stopped and inspect partial edits before resuming.
5. Verify & close: Rerun checks after the final edit, compare equivalent diagnostics and deliver one concise summary with conflicts, gaps and next check. Leave no running workers or persistent mode; later turns resume locally.

Report per ID (`ID | Action & exit/stop reason | Expected vs Observed (source) | Verdict`). A worker return or interrupted handoff proves no behavior:
- Stale: relevant file, test, dependency or config changed since checking.
- Failed: completed check exited nonzero or mismatched expected behavior, even with success text. Separate env failures from defects.
- Inspected: source or supplied report only; cite it.
- Unverified: denied, interrupted, unknown exit, zero matching cases or truncated/missing decisive output.
- Verified: direct current evidence covers the requirement after the last relevant change.

Stop-loss: before retrying, name new evidence sought. After two equivalent failures on one ID without progress, even across alternating tools, stop that approach, change one assumption or report the blocker and next check. Check unknown side effects first; recheck changed inputs.
