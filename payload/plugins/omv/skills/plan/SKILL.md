---
name: plan
description: Plan without editing. Resolve scope and define acceptance checks.
---

Stay read-only. Never write a plan file, run mutating commands or start a writer. Use the user's language.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

1. Scope & existing facts: Check relevant paths, callers and tests with grep and line-range read_file first. Reuse prior answers and keep one interview method and approval stop if combined with other skills. Only the parent uses MCP, connectors or plugin tools; pause missing prerequisites as unverified.
2. Clarify only if blocking: If code or tests already set a convention, follow it without asking. Ask at most one concrete question (2 options + recommendation + consequences) only when an unresolved choice changes scope or acceptance. Tool approval never approves a plan.
3. Risk check: For high-risk changes, test one concrete counterexample and note a recovery path. Work locally by default.
Optional delegation: only if delegation is permitted and helpful, check agents.list_configs and spawn `explore` (facts) or `omv:oracle` (risk) with minimal redacted excerpts.
4. Deliverable (stop before implementation): Separate facts from assumptions. List ordered steps with paths, dependencies, exclusions and numbered acceptance IDs (`A1`, `A2`: input, expected behavior, narrowest check). Reuse existing IDs on resume.

Stop-loss: before retrying, name new evidence sought. After two equivalent failures on one ID without progress, even across alternating tools, stop and change one assumption or report the blocker. Check unknown side effects first; recheck changed inputs.
