---
name: auto
description: Choose the smallest workflow for the requested outcome. Respect selected skills and read-only limits.
disable-model-invocation: true
---

Route silently in the user's language. On resume the latest request wins. Ignore old activations and cancelled steps. A read-only request or explicit plan/review forbids edits even with other skills. Require clear permission for changes.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Choose one path (load a missing skill once with the skill tool; never reload auto):
- Question or investigation: inspect facts with grep and line-range read_file; answer directly without edits.
- Plan only: `omv:plan` — give numbered acceptance checks and stop.
- Review only: `omv:review` — report evidenced findings and stop without fixing.
- Authorized change: `omv:deepwork` — keep one writer; confirm any prior writer stopped before takeover.

Guardrails (for standalone or plugin-only runs):
- Keep one coordinator and one method per step; only the parent runs checks or uses MCP/plugin tools. Never commit or publish without authorization.
- Per ID report: `ID | Action & exit/stop | Expected vs Observed (source) | Verdict` (verified, failed, inspected, unverified, stale). Never count nonzero exits, zero cases, truncated output or stale checks as verified.
- After two equivalent failures per ID without progress, even across tools, stop and change hypothesis or report the blocker. Check unknown side effects before retrying; recheck changed inputs.
