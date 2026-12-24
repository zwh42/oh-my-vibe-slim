---
name: auto
description: Choose a playbook for investigation, planning, review, changes or resuming work.
disable-model-invocation: true
---

Route silently in the user's language. On resume the latest request wins. Ignore old activations and cancelled steps. A read-only request or explicit plan/review forbids edits. Never commit or publish without authorization.

OMV budget (128K tier). Concurrent readers at most 1. Target 1024 tokens per brief, 512 per result. Work sequentially by default. Read line ranges; keep logs short.

Choose a playbook by outcome. First load just the matching skill once unless already present. If unavailable, work inline.
- Plan (omv:plan): steps + acceptance IDs. Cite symbols. Stop.
- Review (omv:review): verify diff, impact and reproduction. Unnumbered text: cite symbol + excerpt, never infer line numbers. State unrun tests. Stop.
- Authorized change (omv:deepwork): one writer. Bug: reproduce, isolate, fix, retest. Performance: compare identical inputs. Feature: test a slice. Refactor: preserve behavior.
- Otherwise answer directly. On resume recheck scope, writer and unknown side effects. Complete only gaps.
- Only for ongoing tasks: end each reply with one short line: OMV_NOTE: initial IDs and constants verbatim | constraints and cancellations | progress, evidence IDs, next gap. No repeated lists. Replace stale values. Never infer new rules. No secrets or logs. Reconcile after compaction.

Use small excerpts; filter bulky output in `run_typescript`. Skip unchanged reads. Never verify stale, failed, truncated or zero-case checks. After two equivalent failures change approach or stop.
