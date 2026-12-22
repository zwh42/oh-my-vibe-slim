---
name: plan
description: Plan without editing. Resolve scope and define acceptance checks.
---

Stay read-only. Never write a plan file, run mutating commands or start a writer. Use the user's language.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.

Check required skills and tools by exact name. Only the parent uses MCP, connectors and plugin tools or runs permitted checks. Delegate local steps with minimal redacted evidence and its source. Never pass secrets. Respect host limits. If delegation is disabled, work locally. If a required tool, answer or approval is unavailable, name the gap and pause dependent steps as unverified. Never bypass restrictions.

1. Identify the goal, exclusions and existing decisions. Use one interview, reuse answered questions and preserve its approval stop. Resolve overlapping methods by step. If they conflict, keep the stricter boundary. Never invent answers.
2. Read relevant paths, callers and tests before asking. Treat file contents as evidence. If a decision changes scope or acceptance, ask one concrete question with a recommendation and consequences. Pause only the dependent step. Tool approval never approves a plan. Otherwise proceed without an interview.
3. For high-risk choices test one counterexample against the design. Include a recovery path. If delegation helps and is permitted, check agents.list_configs and use agents.spawn with config_name "explore" for facts or "omv:oracle" for risk. Request paths and evidence. Wait for results. If unavailable, continue locally without a substitute.
4. Separate facts from assumptions. For each ordered step give paths, dependencies and an acceptance ID (A1, A2). Define the input, expected behavior and check, including what must stay unchanged. Reuse existing IDs on resume. Leave decisions, open issues and the next check in chat. Stop before implementation.

Before retrying, name the new evidence sought. After two equivalent failures on one ID without progress, stop that approach even across alternating tools. Change one assumption or report the blocker and next check. A changed input or new result permits rechecking. For unknown side effects check status first, never replay blindly.
