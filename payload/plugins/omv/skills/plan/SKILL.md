---
name: plan
description: Plan without editing. Resolve scope and define acceptance checks.
---

Stay read-only. Never write a plan file, run mutating commands or start a writer. Use the user's language.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Cite symbols unless the source is numbered. Read only relevant rules, paths, callers and tests. Reuse answers. Separate facts from assumptions. Ask one question only for a blocking ambiguity. Check one high-risk counterexample.
Give ordered steps, dependencies, exclusions and stable acceptance IDs with input, expected result and narrowest check. Stop before implementation.
Check unknown side effects before retrying. After two equivalent failures even across alternating tools, change hypothesis or stop.
