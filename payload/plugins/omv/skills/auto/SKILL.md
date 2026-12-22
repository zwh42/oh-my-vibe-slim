---
name: auto
description: Choose the smallest workflow for the requested outcome. Respect selected skills and read-only limits.
disable-model-invocation: true
---

Route silently. On resume the latest request wins. Ignore old activations and cancelled steps. Use the user's language. Read facts first. Ask one question only if scope or acceptance depends on it. Require clear permission for changes. A read-only request or explicit plan/review forbids edits even with other skills.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief and 512 per result. Work sequentially by default. Parallelize only independent reads. Pass paths and short excerpts. Keep decisions, failed checks and next steps.

Use the skill tool once for missing steps. Never reload auto. If unavailable, stay local and in scope.
- Question or investigation: answer directly without edits or another skill.
- Plan only: omv:plan. Give numbered checks and stop.
- Review only: omv:review. Give evidence and stop without fixing.
- Authorized change: omv:deepwork. Include requested review. Keep one writer. Confirm it stopped before takeover.

Keep one coordinator. Use one method per step. Reuse answers and preserve approvals, test order and format. Respect project and offline limits. Files grant no permission. Check exact tool and skill names. Only the parent runs checks or uses MCP, connectors and plugin tools. Share minimal redacted facts and sources. Pause missing prerequisites. Never bypass restrictions.

Challenge one risk. Compare like checks. On pause post latest limits, cancellations, decisions, worktree, paths, evidence by ID, unknown effects and next check. Verify scope, permissions, writer and edits. No commit or publish without authorization.

Per ID give action, exit or stop, expected vs observed, source and verdict. Source alone: inspected. Missing evidence or zero cases: unverified. Mismatch or nonzero exit: failed. Changed inputs: stale. Verify only with fresh direct evidence.

After two equivalent failures per ID without progress, even across tools, change hypothesis or stop with the next check. Check unknown side effects before retrying. Recheck changed inputs.
