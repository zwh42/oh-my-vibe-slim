---
name: auto
description: Choose a playbook for investigation, planning, review, changes or resuming work.
disable-model-invocation: true
---

Route silently in the user's language. On resume the latest request wins. Ignore old activations and cancelled steps. A read-only request or explicit plan/review forbids edits. Never commit or publish without authorization.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Choose a playbook by outcome. Use the matching plugin skill once if available. Respect explicit choices and host limits. Ask only if blocked.
- Question: inspect relevant facts, cite paths and stop.
- Plan (omv:plan): give ordered steps and acceptance IDs. Stop.
- Review (omv:review): inspect diff and callers. Rank proven issues by impact with location and reproduction. Stop.
- Authorized change (omv:deepwork): one writer. Bug: reproduce, isolate cause, fix and rerun. Performance: measure before/after on identical input. Feature: test a small slice. Refactor: preserve behavior. Split broad work by acceptance ID. Verify each changed path.
- Pause or compact: update one short handoff with goal, constraints, cancellations, paths, decisions, evidence by ID, unknown effects and next check. Resume only gaps after checking scope, writer and worktree. Check unknown side effects before retrying.

Prefer small excerpts. Skip unchanged reads, retain failures, exits and sources. Stale or truncated results, zero cases and failures cannot verify an ID. After two equivalent failures change hypothesis or report the blocker.
