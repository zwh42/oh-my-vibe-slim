"""Opt-in Vibe CLI contract test. Run via omv probe --harness EXECUTABLE."""

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from uuid import uuid4

CHECKS = {
    "standalone": "Check the omv skill without a plugin, hooks or subagents.",
    "shortcut": "Check root skill discovery and the /omv command.",
    "plugin": "Check plugins/omv and namespaced /omv:auto expansion.",
    "pre_agent": "Check hooks.toml, executable permissions and additional_context.",
    "window_cap": "Check the 256k manual cap on the 512k fixture.",
    "early_warning": "Check the 40% warning before the budget shrinks.",
    "resume_pressure": "Check --resume, current token usage and the 50% handoff.",
    "critical": "Check the 75% minimum budget and stop-optional-work instruction.",
    "recovery": "Use current context occupancy, not cumulative billing.",
    "model_switch": "Check the active model and smaller 64k model window.",
    "compaction": "Check native compaction and retention of the latest constraints.",
}


class Model(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_POST(self):
        if self.path != self.server.route:
            return self.send_error(404)
        try:
            size = int(self.headers.get("Content-Length", "-1"))
            if not 0 < size <= 4 * 1024 * 1024:
                return self.send_error(413)
            payload = json.loads(self.rfile.read(size))
            latest = next(m["content"] for m in reversed(payload["messages"]) if m["role"] == "user")
            if isinstance(latest, list):
                latest = "\n".join(p.get("text", "") for p in latest if isinstance(p, dict))
            if not isinstance(latest, str) or len(self.server.calls) >= 24:
                return self.send_error(400)
            self.server.calls.append(latest)
        except (ValueError, TypeError, KeyError, StopIteration):
            return self.send_error(400)
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.end_headers()
        for delta, finish in [({"role": "assistant", "content": "OMV_PROBE_DONE"}, None), ({}, "stop")]:
            chunk = dict(id="local", object="chat.completion.chunk", created=123,
                         model=payload["model"], choices=[dict(index=0, delta=delta, finish_reason=finish)])
            if finish:
                n = self.server.tokens
                chunk["usage"] = dict(prompt_tokens=n, completion_tokens=3, total_tokens=n + 3)
            self.wfile.write(("data: " + json.dumps(chunk) + "\n\n").encode())
        self.wfile.write(b"data: [DONE]\n\n")


def exercise(installer, host, root, server, status):
    home, project = root / "home", root / "workspace"
    vh = home / ".vibe"
    vh.mkdir(parents=True)
    project.mkdir()
    url = "http://127.0.0.1:" + str(server.server_port)
    route = "/" + uuid4().hex + "/v1"
    server.route = route + "/chat/completions"
    server.calls = []
    config = vh / "config.toml"
    config.write_text(f'''active_model = "wide"
enable_telemetry = false
enable_update_checks = false
enable_connectors = false
enable_subagents = false
vibe_base_url = "{url}"
[[providers]]
name = "offline"
api_base = "{url}{route}"
api_key_env_var = "MISTRAL_API_KEY"
backend = "generic"
[[models]]
name = "wide"
provider = "offline"
alias = "wide"
max_context_length = 512000
[[models]]
name = "small"
provider = "offline"
alias = "small"
max_context_length = 64000
[[models]]
name = "compact"
provider = "offline"
alias = "compact"
max_context_length = 200000
''', encoding="utf-8")
    (vh / "trusted_folders.toml").write_text("trusted = " + json.dumps([str(project.resolve())]))
    env = {k: os.environ[k] for k in ("PATH", "SystemRoot", "WINDIR") if k in os.environ}
    env.update(HOME=str(home), USERPROFILE=str(home), VIBE_HOME=str(vh), TMPDIR=str(root),
               TEMP=str(root), TMP=str(root), XDG_CONFIG_HOME=str(home / ".config"),
               XDG_CACHE_HOME=str(home / ".cache"), XDG_DATA_HOME=str(home / ".local/share"),
               MISTRAL_API_KEY="local-fixture", LANG="en_US.UTF-8", NO_PROXY="127.0.0.1",
               VIBE_TEST_DISABLE_KEYRING="1", VIBE_TEST_DISABLE_AUTO_TITLE="1",
               VIBE_TEST_DISABLE_MODEL_PROBE="1", VIBE_TOKEN_STORE="file")
    opts = dict(cwd=project, env=env, stdin=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                stdout=subprocess.DEVNULL, timeout=25, check=True)
    def turn(command, *args, tokens=12):
        server.tokens = tokens
        server.calls.clear()
        marker = uuid4().hex
        try:
            subprocess.run([host, *args, "-p", command + " " + marker], **opts)
        except subprocess.CalledProcessError:
            return ""
        # A previous turn, a summary call, or a zero exit without a request
        # cannot prove delivery of the current instruction.
        if server.calls and marker in server.calls[-1]:
            return server.calls[-1]
        return ""

    def check(name, current, *markers):
        if current:
            status[name] = "pass" if all(m in current for m in markers) else "fail"

    # Use the actual standalone payload, in a clean home before plugin setup.
    subprocess.run([installer, "install", "--user", "--delivery", "skill-only",
                    "--harness-config", str(config), "--context", "256k"], **opts)
    standalone = turn("/omv test")
    check("standalone", standalone, '<skill_content name="omv"', "Route silently",
          "playbooks/plan.md", "Unknown usage", "256000 tokens")
    subprocess.run([installer, "uninstall", "--user"], **opts)
    subprocess.run([installer, "install", "--user", "--harness-config", str(config),
                    "--context", "256k", "--context-bytes", "200KiB"], **opts)

    sid = str(uuid4())
    first = turn("/omv test", "--session-id", sid, tokens=110000)
    check("shortcut", first, '<skill_content name="omv"', "Route silently")
    check("pre_agent", first, "OMV turn budget (", "Subagents disabled")
    check("window_cap", first, "OMV turn budget (256K tier)", "204800 UTF-8 bytes")
    if first:
        early = turn("/omv test", "--resume", sid, tokens=132000)
        check("early_warning", early, "OMV turn budget (256K tier)", "Keep tool outputs narrow", "/256k (42%)")
        half = turn("/omv:auto test", "--resume", sid, tokens=196000)
        check("resume_pressure", half, "OMV turn budget (128K tier)", "handoff in chat", "/256k (51%)")
        if half:
            high = turn("/omv:auto test", "--resume", sid)
            check("critical", high, "OMV turn budget (<128K tier)", "Start no optional work")
            if high:
                recovered = turn("/omv:auto test", "--resume", sid)
                check("recovery", recovered, "OMV turn budget (256K tier)")
    else:
        half = ""
    direct = half or turn("/omv:auto test")
    check("plugin", direct, '<skill_content name="omv:auto"', "Route silently")
    small = turn("/omv:auto test", "--model", "small")
    check("model_switch", small, "OMV turn budget (<128K tier)", "512 tokens per brief")
    sid = str(uuid4())
    if turn("/omv:auto test", "--model", "compact", "--session-id", sid, tokens=140000):
        latest = turn("/omv:auto /omv:review cancel edits", "--resume", sid)
        if latest and any("handoff summary" in c for c in server.calls[:-1]):
            check("compaction", latest, "cancel edits", "latest request wins", "Ignore old activations", "forbids edits", "204800 UTF-8 bytes",
                  "OMV budget (128K tier)")


def main():
    checks = dict.fromkeys(CHECKS, "unverified")
    reason = ""
    try:
        with tempfile.TemporaryDirectory(prefix="omv-probe-") as tmp, ThreadingHTTPServer(("127.0.0.1", 0), Model) as server:
            threading.Thread(target=server.serve_forever, daemon=True).start()
            try:
                exercise(sys.argv[1], sys.argv[2], Path(tmp), server, checks)
            finally:
                server.shutdown()
    except subprocess.TimeoutExpired:
        reason = "CLI timeout"
    except (OSError, subprocess.CalledProcessError):
        reason = "Check temporary storage, executable permissions and loopback access."
    passed = all(v == "pass" for v in checks.values())
    result = "unverified"
    if passed:
        result = "pass"
    elif "pass" in checks.values():
        result = "partial"
    elif "fail" in checks.values():
        result = "fail"
    issues = {k: CHECKS[k] for k, value in checks.items() if value != "pass"}
    if "--json" in sys.argv[3:]:
        print(json.dumps(dict(result=result, checks=checks, issues=issues, error=reason)))
    else:
        print("Isolated harness probe:", result)
        for name, value in checks.items():
            print(f"  {name}: {value}", issues.get(name, ""))
        if reason:
            print(reason)
        print("Synthetic model only. Verify your actual configuration and permissions separately.")
    return 0 if passed else 1


if __name__ == "__main__":
    sys.exit(main())
