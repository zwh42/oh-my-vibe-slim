---
name: swarm
description: Coordinate independent local investigations and verify one combined result for this request.
user-invocable: true
disable-model-invocation: true
---

Run Swarm only for this explicit user invocation. The first token of the current user message must be /omv:swarm. Otherwise ignore this skill completely. Never infer it from task size, quoted examples, another skill, history or a prior turn. Do not carry it into the next request. If asked to explain the command, just answer. Without a task ask for the goal and stop.

Stay in the user's language. Preserve approvals, project rules, selected methods and offline limits. Planning, questions and review stay read-only. No new permission to edit, commit or publish.

1. Define the goal, exclusions and checks by ID. Resolve blocking ambiguity first. If delegation is permitted, use agents.list_configs to confirm roles. For a single indivisible task or unavailable delegation, explain briefly and work locally.
2. Split independent questions by ID and path. Use agents.spawn with a unique name and exact config_name. Use explore for facts and omv:oracle for independent risk review. Run independent readers together only within both host and budget limits. With one slot, work in sequence. No nested delegation or generic substitutes.
3. Give each reader a distinct question, scope, exclusions and evidence required. Only the parent asks the user, uses MCP, connectors or plugin tools, and runs permitted checks. Send minimal redacted evidence. Never share secrets. If a required tool or answer is missing, pause only dependent steps.
4. Wait for results. Resolve disagreements against source files or tests. For authorized edits only, check the baseline and a risky counterexample. Keep exactly one writer including yourself. Use omv:fixer for one scoped change or edit locally. Do not overlap edits with readers. On failure confirm the writer stopped and inspect partial changes before resuming. Never replay uncertain effects.
5. Verify each ID after the final edit. Compare equivalent diagnostics and report evidence, conflicts, gaps and the next check in one concise answer. Never count unavailable or stale checks as passed. Leave no running workers or persistent mode.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.
