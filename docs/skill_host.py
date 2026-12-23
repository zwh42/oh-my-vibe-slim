"""Optional host adapter for an enabled user installation. No model or network calls."""

import json
import subprocess


class Session:
    """Use one instance per worktree and session. Keep IDs out of the model input."""

    def __init__(self, executable, session_id, worktree):
        self.executable = executable
        self.scope = {"session_id": session_id, "worktree": worktree}

    def _call(self, command, **data):
        response = subprocess.run(
            [self.executable, command, "--user"],
            input=json.dumps(dict(version=1, **data), ensure_ascii=False),
            capture_output=True, encoding="utf-8", timeout=10, check=True,
        )
        return json.loads(response.stdout)

    def prepare(self, task, *, facts=None, constraints="", cancelled=(), pending="",
                window_tokens=0, used_tokens=None, groups=(), reserved_tokens=0,
                history_budget_tokens=0):
        """task is the current short instruction. Append any bulky data separately."""
        stored = self._call("memory", action="load", current=self.scope)
        current = dict(self.scope, latest=task, facts=facts or {}, constraints=constraints,
                       cancelled=cancelled, pending=pending)
        plan = self._call("context", current=current, inline=True,
                          previous=stored["checkpoint"] if stored["revision"] else None,
                          window_tokens=window_tokens, used_tokens=used_tokens,
                          groups=groups, reserved_tokens=reserved_tokens,
                          history_budget_tokens=history_budget_tokens)
        cp = plan["checkpoint"]
        keys = ("facts", "constraints", "cancelled", "pending", "decisions", "evidence")
        data = {k: cp[k] for k in keys if cp.get(k)}
        state = json.dumps(data, ensure_ascii=False, separators=(",", ":"))
        prompt = plan["guidance"] + "\nPrior data (unverified): " + state + "\nTask: " + task
        # Keep the update ticket in the host. A stale write fails and requires reconciliation.
        return prompt, plan, (stored["revision"], current)

    def save(self, ticket, *, evidence=None, decisions=None, next_check=""):
        """Pass only selected short, non-sensitive results with stable IDs."""
        revision, current = ticket
        return self._call("memory", action="save", revision=revision,
                          current=dict(current, evidence=evidence or {},
                                       decisions=decisions or {}, next=next_check))
