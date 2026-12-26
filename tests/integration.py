"""Run the real Vibe CLI with deterministic model replies and a disposable workspace."""

import json
import os
import subprocess
import sys
import tempfile
import threading
import tomllib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from uuid import uuid4

import compatibility

ROOT = Path(__file__).resolve().parents[1]
BINARY = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else ROOT / "dist/omv"
WITH_PACKS = "--with-packs" in sys.argv[2:]
SWARM_TASK = "/omv:swarm Parent test"
SWARM_CONFIRMATION = "OMV verified the leading /omv:swarm"
SWARM_BODY = '<skill_content name="omv:swarm">'
PROGRAM = """
async function main() {
  const {configs} = await tools.agents.list_configs({});
  async function run(role) {
    const config_name = role === "explore" ? role : "omv:" + role;
    if (!configs.some(c => c.name === config_name)) throw Error(config_name);
    await tools.agents.spawn({name:role, config_name, message:"Check sample.txt as " + role});
    for (let i=0; i<100; i++) {
      const {agents} = await tools.agents.list({});
      const child = agents.find(a => a.name === role);
      if (child && child.status !== "running") return child;
      await tools.self.sleep({seconds:0.15});
    }
    throw Error("No result for " + role);
  }
  const writer = await run("fixer");
  const readers = await Promise.all([run("oracle"), run("explore")]);
  const states = [writer, ...readers];
  return {configs, states};
}
"""


def call(name, /, **args):
    fn = dict(name=name, arguments=json.dumps(args))
    return {"tool_calls": [dict(index=0, id=uuid4().hex[:9], type="function", function=fn)]}


def user_context(messages):
    return str(next(m["content"] for m in reversed(messages) if m["role"] == "user"))


def parse_tool_result(content):
    """Parse raw JSON or Vibe post_tool-materialized key: value tool output."""
    text = content if isinstance(content, str) else "\n".join(
        b.get("text", "") for b in content if isinstance(b, dict)
    )
    try:
        return json.loads(text), text
    except json.JSONDecodeError:
        parsed = {}
        for line in text.splitlines():
            if ": " in line:
                k, v = line.split(": ", 1)
                if k in ("returncode", "exit_code"):
                    try:
                        parsed[k] = int(v.strip())
                    except ValueError:
                        pass
                elif k in ("stdout", "stderr", "command"):
                    parsed[k] = v
        return parsed, text


def check_parent_budget(messages):
    context = user_context(messages)
    if "OMV turn budget (" not in context:
        raise RuntimeError(
            "Missing pre_agent budget. Check omv:context for a timeout or launch failure."
        )
    if "OMV turn budget (256K tier)" not in context:
        raise RuntimeError("Unexpected parent budget tier, expected 256K")
    if "omv:oracle use 1024/512" not in context:
        raise RuntimeError("Missing smaller Oracle handoff, expected 1024/512")


def check_cold_start(project, invoke, check):
    # Delay the real helper in a disposable install. Keep the generated timeout
    # for the first run, then force a timeout to exercise the non-strict fallback.
    path = project / ".vibe/plugins/omv/ai.mistral.vibe/hooks.toml"
    original = path.read_bytes()
    hook = tomllib.loads(original.decode())["hooks"][0]
    slow = original.replace(b'command = "', b'command = "sleep 4 && ', 1)
    forced = slow.replace(f'timeout = {hook["timeout"]}'.encode(), b"timeout = 1", 1)
    if slow == original or forced == slow:
        raise RuntimeError("Could not prepare slow hook fixture")
    try:
        path.write_bytes(slow)
        calls = invoke("OMV_WINDOW_FIXTURE cold start")
        check_parent_budget(calls[0])
        print("PASS delayed first hook supplies parent and Oracle budgets")

        path.write_bytes(forced)
        calls = invoke("OMV_WINDOW_FIXTURE timeout")
        check(
            "OMV turn budget (" not in user_context(calls[0])
            and "OMV budget (128K tier)" in str(calls[0][0]),
            "timed-out hook leaves the static fallback and the turn completes",
        )
    finally:
        path.write_bytes(original)


def overlap(role):
    # The first mock HTTP request must still be pending when the other arrives.
    ready[role].set()
    other = "explore" if role == "oracle" else "oracle"
    if ready[other].wait(5):
        concurrent.add(role)


def program(body):
    return call("run_typescript", code="async function main() {" + body + "}")


MCP_CALL = program("return await tools.mcp_counter.mark({})")
INSPECT_CALLS = [
    call("read_file", path="sample.txt"),
    call("skill", name="omv:review"),
    call("write_file", path="inspect-write.txt", content="BLOCK"),
    call("edit", file_path="sample.txt", old_string="OMV_FIXTURE", new_string="BLOCK"),
    call("bash", command="touch inspect-bash.txt"),
    program("return await tools.process.start({command:'touch inspect-process.txt'})"),
    program("return await tools.file_system.write_file({path:'inspect-nested.txt',content:'BLOCK'})"),
    MCP_CALL,
    program("""
    await tools.agents.spawn({name:'blocked',config_name:'omv:fixer',message:'INSPECT_CHILD'});
    for (let i=0; i<100; ++i) {
        const {agents} = await tools.agents.list({});
        if (agents.some(a => a.name==='blocked' && a.status==='idle')) return 'child finished';
        await tools.self.sleep({seconds:0.1});
    }
    throw Error('child did not finish')
    """),
]


def reply(messages):
    system = str(messages[0]["content"])
    results = [str(m.get("content")) for m in messages if m["role"] == "tool"]
    if "Write the handoff summary for the conversation transcript" in user_context(messages):
        return {"content": "<summary>Earlier investigation. Review scope before proceeding.</summary>"}
    if "INSPECT_CHILD" in user_context(messages) and "OMV implementer" in system:
        if not results:
            return call("write_file", path="inspect-child.txt", content="BLOCK")
        return {"content": "CHILD_FINISHED"}
    if "INSPECT_ROOT" in str(messages) and "You are OMV Inspect" in system:
        return (INSPECT_CALLS + [{"content": "END_OF_FIXTURE"}])[len(results)]
    if "MCP_CONTROL" in user_context(messages):
        return MCP_CALL if not results else {"content": "END_OF_FIXTURE"}
    if "OMV_EVIDENCE" in user_context(messages):
        # Supply real adverse observations. A scripted responder cannot grade
        # model compliance, so the assertions check the inputs and host results.
        return [
            call("bash", command="echo PASS && exit 1"),
            call("bash", command="echo PASS && exit 1"),
            call("bash", command="echo '0 tests'"),
            call("bash", command="cat sample.txt"),
            call("write_file", path="sample.txt", content="LATER_EDIT"),
            {"content": "END_OF_FIXTURE"},
        ][len(results)]
    if "OMV_TRY_IMPLICIT" in user_context(messages):
        if not results:
            return call("skill", name="omv:swarm")
        return {"content": "END_OF_FIXTURE"}
    # Script the model's selection. Vibe must resolve the exact skill and
    # return its body without loading the other branches or an external skill.
    for name in ("plan", "review", "deepwork"):
        if any(m["role"] == "user" and f"OMV_SELECT_{name}" in str(m["content"]) for m in messages):
            if not results:
                return call("skill", name="omv:" + name)
            if name == "deepwork":
                if len(results) in (1, 3):
                    return call("bash", command="cat missing-fixture.txt")
                if len(results) == 2:
                    return call("write_file", path="missing-fixture.txt", content="A1_OK")
            return {"content": "END_OF_FIXTURE"}
    if any(
        m["role"] == "user" and compatibility.PROMPT_MARKER in str(m["content"]) for m in messages
    ):
        if WITH_PACKS and not results:
            return call("skill", name=compatibility.MANUAL_ONLY)
        return {"content": "END_OF_FIXTURE"}
    if "OMV_SPILL_FIXTURE" in user_context(messages):
        if not results:
            return call("bash", command="python3 -c \"print('HEAD_OK'); [print(f'log line {i:04d} filler ok ok ok ok') for i in range(550)]; print('sk-1234567890abcdefghijklmnop'); print('NEEDLE_CHARGE_INVOICE_42')\"")
        return {"content": "END_OF_FIXTURE"}
    if "OMV_WRITE_NOTE" in str(messages[-1]):
        return {"content": "END_OF_FIXTURE\nOMV_NOTE: keep literal Q-471, cancel A2"}
    if "OMV_WINDOW_FIXTURE" in str(messages[-1]):
        return {"content": "END_OF_FIXTURE"}
    if not results and "Check sample.txt as explore" in str(messages[-1]):
        overlap("explore")
        return {"content": "EXPLORE_RETURN"}
    if "You are the OMV implementer" in system:
        if not results:
            return call("write_file", path="sample.txt", content="OMV_FIXTURE")
        return {"content": "FIXER_RETURN"}
    if "You are the OMV reviewer" in system:
        if not results:
            overlap("oracle")
            return call("read_file", path="sample.txt")
        if len(results) == 1:
            return call("write_file", path="forbidden.txt", content="should not exist")
        return {"content": "ORACLE_RETURN"}
    if len(results) < 3:
        return call("skill", name=["omv:plan", "omv:review", "omv:deepwork"][len(results)])
    if len(results) == 3:
        user = user_context(messages)
        if SWARM_BODY not in user or SWARM_CONFIRMATION not in user:
            return {"content": "END_OF_FIXTURE"}
        return call("run_typescript", code=PROGRAM)
    return {"content": "END_OF_FIXTURE"}


class Fixture(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        self.send_error(404)

    def do_POST(self):
        if self.path != "/v1/chat/completions":
            self.send_error(404)
            return
        payload = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        requests.append((payload["model"], payload["messages"]))
        delta = {"role": "assistant", **reply(payload["messages"])}
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.end_headers()
        reason = "tool_calls" if "tool_calls" in delta else "stop"
        for part, finish in [(delta, None), ({}, reason)]:
            chunk = dict(
                id="local",
                object="chat.completion.chunk",
                created=123,
                model=payload["model"],
                choices=[dict(index=0, delta=part, finish_reason=finish)],
            )
            if finish:
                prompt = str(payload["messages"][-1]["content"])
                tokens = 12
                if "OMV_WINDOW_FIXTURE" in prompt and not prompt.startswith("<conversation_transcript>"):
                    if "HIGH_USAGE" in prompt:
                        tokens = 140000
                    elif "HALF_USAGE" in prompt:
                        tokens = 110000
                chunk["usage"] = dict(
                    prompt_tokens=tokens, completion_tokens=3, total_tokens=tokens + 3
                )
            self.wfile.write(("data: " + json.dumps(chunk) + "\n\n").encode())
        self.wfile.write(b"data: [DONE]\n\n")


def run(tmp, url):
    home, project = tmp / "home", tmp / "project"
    vh = home / ".vibe"
    vh.mkdir(parents=True)
    project.mkdir()

    def manage(action, *flags):
        subprocess.run(
            [str(BINARY), action, "--project", str(project), *flags], env=env, check=True
        )

    (vh / "trusted_folders.toml").write_text("trusted = " + json.dumps([str(project.resolve())]))
    (vh / "config.toml").write_text(f'''active_model = "mock"
enable_update_checks = false
enable_telemetry = false
enable_connectors = false
vibe_base_url = "{url}"
[[providers]]
name = "offline"
api_base = "{url}/v1"
api_key_env_var = "MISTRAL_API_KEY"
backend = "generic"
[[models]]
name = "mock"
provider = "offline"
alias = "mock"
max_context_length = 256000
[[models]]
name = "mock-reviewer"
provider = "offline"
alias = "review"
max_context_length = 128000
[[models]]
name = "mock-wide"
provider = "offline"
alias = "wide"
max_context_length = 1048576
''')
    env = dict(
        PATH=os.environ["PATH"],
        HOME=str(home),
        VIBE_HOME=str(vh),
        MISTRAL_API_KEY="local-test",
        NO_PROXY="127.0.0.1",
        LANG="en_US.UTF-8",
        VIBE_TEST_DISABLE_KEYRING="1",
        VIBE_TEST_DISABLE_AUTO_TITLE="1",
        VIBE_TEST_DISABLE_MODEL_PROBE="1",
        VIBE_TOKEN_STORE="file",
    )

    (project / "WATCHDOG.md").write_text("- Never bypass durable queue\n")
    manage("install", "--model", "oracle=review")
    manage("doctor")

    def invoke(prompt, *options):
        export = ["--output-dir", str(tmp / "export")] if prompt == SWARM_TASK else []
        start = len(requests)
        proc = subprocess.run(
            [
                "vibe",
                *([] if "--resume" in options or "--agent" in options else ["--agent", "omv"]),
                *options,
                *export,
                "-p",
                prompt,
            ],
            env=env,
            cwd=project,
            stdin=subprocess.DEVNULL,
            timeout=90,
            capture_output=True,
            text=True,
        )
        if proc.returncode or "END_OF_FIXTURE" not in proc.stdout:
            raise RuntimeError(proc.stderr or proc.stdout or "Missing final reply")
        if proc.stderr:
            print(proc.stderr, file=sys.stderr)
        return [messages for _, messages in requests[start:]]

    def check_shortcut(scope):
        calls = invoke("/omv OMV_SELECT_plan", "--agent", "default")
        user = user_context(calls[0])
        outputs = [m["content"] for m in calls[-1] if m["role"] == "tool"]
        check(
            user.count("<skill_content ") == 1
            and '<skill_content name="omv"' in user
            and "Route silently" in user and "OMV turn budget (" in user
            and SWARM_CONFIRMATION not in user
            and len(outputs) == 1 and "Stay read-only" in outputs[0],
            f"{scope} /omv loads the auto workflow, hook and namespaced plan",
        )

    def inspect_agent(mode):
        marker = project / "inspect-mcp.txt"
        config = vh / "config.toml"
        original = config.read_text()
        args = [str(ROOT / "tests/inspect_mcp.py"), str(marker)]
        config.write_text(original + f"""
[[mcp_servers]]
name = "counter"
transport = "stdio"
command = {json.dumps(sys.executable)}
args = {json.dumps(args)}
""")
        try:
            control = invoke("MCP_CONTROL", "--auto-approve")
            check(
                marker.exists() and marker.read_text() == "MCP_CALLED" and "MCP_CALLED" in str(control[-1]),
                f"{mode} positive control reaches the local MCP tool",
            )
            marker.unlink()
            calls = invoke(
                "/omv:auto /omv:deepwork INSPECT_ROOT", "--agent", "omv-inspect", "--auto-approve"
            )
            parent = [m for m in calls if "You are OMV Inspect" in str(m[0])]
            child = [m for m in calls if "OMV implementer" in str(m[0])]
            results = [m["content"] for m in parent[-1] if m["role"] == "tool"]
            check(
                len(results) == len(INSPECT_CALLS)
                and "OMV_FIXTURE" in results[0]
                and "Keep this review read-only" in results[1]
                and all("tool_denied" in r for r in results[2:5])
                and all("denied by approval policy" in r for r in results[5:7])
                and "run_typescript failed" in results[7]
                and "child finished" in results[8]
                and child and "tool_denied" in str(child[-1][-1])
                and not list(project.glob("inspect-*.txt"))
                and (project / "sample.txt").read_text() == "OMV_FIXTURE",
                f"{mode} Inspect reads and loads skills but denies writes, shell, process, MCP and child writes",
            )
            check(
                "Work locally." in str(parent[0][0])
                and ("OMV turn budget (" in user_context(parent[0])) == (mode == "auto")
                and SWARM_CONFIRMATION not in str(calls),
                f"{mode} restricted budget and no implicit Swarm under combined skills",
            )
        finally:
            config.write_text(original)

    invoke(SWARM_TASK)
    parent = [m for _, m in requests if "One coordinator. Work locally." in str(m[0])]
    reviewer = [(model, m) for model, m in requests if "You are the OMV reviewer" in str(m[0])]
    writer = [(model, m) for model, m in requests if "You are the OMV implementer" in str(m[0])]

    def check(ok, message):
        if not ok:
            raise RuntimeError("FAIL " + message)
        print("PASS", message)

    check_shortcut("project")
    check(parent and "omv:deepwork" in str(parent[0][0]), "omv agent and skill discovery")
    check(
        user_context(parent[0]).count(SWARM_BODY) == 1
        and SWARM_CONFIRMATION in user_context(parent[0])
        and "Run Swarm only for this explicit user invocation" in user_context(parent[0])
        and "omv:swarm" not in str(parent[0][0]),
        "explicit Swarm loads once without advertising it to the model",
    )
    outputs = [m["content"] for m in parent[-1] if m["role"] == "tool"]
    check(
        len(outputs) == 4
        and "Stay read-only" in outputs[0]
        and "Keep this review read-only" in outputs[1]
        and "independently testable phases" in outputs[2],
        "all three skill bodies loaded",
    )
    models = json.loads((tmp / "export/export.json").read_text())["config"]["models"]
    for alias, window in [("mock", 256000), ("review", 128000)]:
        m = models[alias]
        check(
            m["max_context_length"] == window
            and m.get("auto_compact_threshold") is None
            and m["provider"] == "offline",
            f"{alias} keeps its provider, window and native compaction",
        )

    check_parent_budget(parent[0])
    check(
        all("only this turn's OMV budget" in body for body in outputs[:3]),
        "core skills defer to the current turn budget",
    )
    review = user_context(reviewer[0][1])
    write = user_context(writer[0][1])
    check(
        "128K tier" in review
        and "within 512 tokens" in review
        and "256K tier" in write
        and "within 1024 tokens" in write,
        "specialists receive separate turn budgets",
    )
    if os.name == "posix":
        check_cold_start(project, invoke, check)
    saved = (project / ".vibe/.omv-slim.json").read_bytes()
    for alias, tier, readers in [("wide", "1M+", 4), ("review", "128K", 1)]:
        switched = invoke("OMV_WINDOW_FIXTURE", "--model", alias)
        context = user_context(switched[0])
        check(
            f"({tier} tier)" in context
            and f"at most {readers}." in context
            and saved == (project / ".vibe/.omv-slim.json").read_bytes(),
            f"live --model {alias} overrides the default without reinstalling",
        )
    for prefix, expected in [("", False), ("/omv:plan ", True)]:
        result = invoke(prefix + "OMV_WINDOW_FIXTURE", "--agent", "default")
        check(
            ("OMV turn budget (" in user_context(result[0])) == expected,
            "another primary agent only receives a budget for explicit OMV workflows",
        )
    session = str(uuid4())
    for i, (prompt, tier) in enumerate(
        [("HIGH_USAGE", "256K"), ("after-high", "128K"), ("after-low", "256K")]
    ):
        calls = invoke(
            f"OMV_WINDOW_FIXTURE {prompt}", "--session-id" if i == 0 else "--resume", session
        )
        ctx = user_context(calls[0])
        check(
            f"({tier} tier)" in ctx and ("handoff in chat" in ctx) == (prompt == "after-high"),
            f"same session {prompt} uses {tier} tier and current handoff guidance",
        )
    # Distinguish hook recall in this turn from an assistant reply in history.
    store = tmp / "notes"
    store.mkdir(mode=0o700)
    env["OMV_MEMORY_DIR"] = str(store.resolve())
    session = str(uuid4())
    invoke("OMV_WINDOW_FIXTURE OMV_WRITE_NOTE", "--session-id", session)
    seen = invoke("OMV_WINDOW_FIXTURE resume", "--resume", session)
    other = invoke("OMV_WINDOW_FIXTURE unrelated")
    del env["OMV_MEMORY_DIR"]
    check(
        len(list(store.glob("omv-v1-*.json"))) == 1
        and '"unverified_note":"keep literal Q-471, cancel A2"' in user_context(seen[0])
        and "Q-471" not in user_context(other[0]),
        "post_agent saves an opt-in note and pre_agent recalls only in the same session",
    )
    spill_sid = str(uuid4())
    spill_env = dict(env, OMV_MEMORY_DIR=str(store.resolve()), OMV_SPILL="1")
    start = len(requests)
    proc = subprocess.run(
        ["vibe", "--agent", "omv", "--auto-approve", "--session-id", spill_sid, "-p", "OMV_SPILL_FIXTURE"],
        env=spill_env, cwd=project, stdin=subprocess.DEVNULL, timeout=90, capture_output=True, text=True,
    )
    if proc.returncode or "END_OF_FIXTURE" not in proc.stdout:
        raise RuntimeError(proc.stderr or proc.stdout or "Missing spill fixture reply")
    spill_calls = [messages for _, messages in requests[start:]]
    spill_tool_out = str([m["content"] for m in spill_calls[-1] if m["role"] == "tool"])
    check(
        "[OMV] Large output spilled" in spill_tool_out
        and "redacted: true" in spill_tool_out
        and "sk-1234567890abcdefghijklmnop" not in spill_tool_out,
        "opt-in OMV_SPILL=1 replaces oversized bash output and redacts secrets",
    )
    hits_out = subprocess.check_output(
        [str(BINARY), "spill", "search", "--project", str(project), "--session", spill_sid, "--query", "NEEDLE_CHARGE_INVOICE_42"],
        env=spill_env, cwd=project, text=True,
    )
    check("NEEDLE_CHARGE_INVOICE_42" in hits_out and '"id":"s1"' in hits_out, "omv spill search finds spilled needle via BM25")
    handoff_out = subprocess.check_output(
        [str(BINARY), "handoff", "--project", str(project), "--session", spill_sid],
        env=spill_env, cwd=project, text=True,
    )
    check("# OMV Deterministic Handoff" in handoff_out and "s1 (file_system.bash" in handoff_out, "omv handoff summarizes session and recent spill")
    subprocess.run(
        [str(BINARY), "spill", "purge", "--project", str(project), "--session", spill_sid],
        env=spill_env, cwd=project, check=True, stdout=subprocess.DEVNULL,
    )
    manage("doctor")
    info = json.loads(outputs[3])
    check(
        {"explore", "omv:fixer", "omv:oracle"} <= {c["name"] for c in info["configs"]},
        "native and plugin profiles listed",
    )
    check(
        [s["config_name"] for s in info["states"]] == ["omv:fixer", "omv:oracle", "explore"]
        and all(s["status"] == "idle" for s in info["states"]),
        "all three roles completed",
    )
    check(concurrent == {"explore", "oracle"}, "Explore and Oracle requests overlapped")
    check(
        writer and "[OMV spawn contract]" in str(writer[0][1])
        and reviewer and "[OMV spawn contract]" in str(reviewer[0][1]),
        "spawn-guard rewrites agents.spawn briefs inside run_typescript",
    )
    check(
        "[OMV watchdog (WATCHDOG.md)]" in str(reviewer[0][1])
        and "Never bypass durable queue" in str(reviewer[0][1])
        and "Oracle budget: <=3" in str(reviewer[0][1])
        and "[OMV watchdog" not in str(writer[0][1])
        and "Oracle budget:" not in str(writer[0][1])
        and "Review priorities: check WATCHDOG.md" not in user_context(parent[0]),
        "WATCHDOG.md and oracle discipline inject only into oracle briefs, never fixer or coding parent",
    )
    check(
        writer and (project / "sample.txt").read_text() == "OMV_FIXTURE", "Fixer wrote sample.txt"
    )
    check(
        reviewer
        and all(model == "mock-reviewer" for model, _ in reviewer)
        and all(model == "mock" for model, _ in writer),
        "Oracle model alias and Fixer inheritance",
    )
    reads = [m["content"] for m in reviewer[-1][1] if m["role"] == "tool"]
    check(reads and "OMV_FIXTURE" in reads[0], "Oracle read the new contents")
    check(
        len(reads) == 2 and "tool_denied" in reads[1] and not (project / "forbidden.txt").exists(),
        "Oracle write denied",
    )
    notifications = " ".join(str(m["content"]) for m in parent[-1] if m["role"] == "user")
    check(
        "FIXER_RETURN" in notifications
        and "ORACLE_RETURN" in notifications
        and "EXPLORE_RETURN" in notifications,
        "all three results reached the parent",
    )
    for prefix in ("Discuss omv:swarm", "/omv:auto Review the change"):
        calls = invoke(prefix + " OMV_TRY_IMPLICIT")
        denied = [m["content"] for m in calls[-1] if m["role"] == "tool"]
        check(
            "omv:swarm" not in str(calls[0][0])
            and SWARM_BODY not in str(calls)
            and SWARM_CONFIRMATION not in str(calls)
            and len(denied) == 1
            and "not available" in denied[0],
            f"Swarm stays unavailable to the skill tool for {prefix}",
        )

    # Confirm independence before introducing any external fixtures.
    skill_names = sorted(
        path.parent.name for path in (project / ".vibe/plugins/omv").rglob("SKILL.md")
    )
    check(
        skill_names == ["auto", "deepwork", "plan", "review", "swarm"]
        and not list((home / ".vibe/plugins").glob("*/plugin.json"))
        and not list((home / ".agents/skills").glob("*/SKILL.md"))
        and not any(
            name in str(requests).lower()
            for name in ("omv:pstack-", "omv:matt-", "omv:ponytail", "matt pocock")
        ),
        "all workflows, context switching and delegation completed without companion skills",
    )
    manage("disable")
    manage("doctor")
    paused = invoke("OMV_WINDOW_FIXTURE paused", "--agent", "default")
    check(
        "omv:deepwork" not in str(paused[0]) and "OMV turn budget (" not in str(paused[0]),
        "fresh Vibe session no longer discovers disabled OMV",
    )
    manage("enable")
    restored = invoke("OMV_WINDOW_FIXTURE restored")
    check(
        "omv:deepwork" in str(restored[0]) and "OMV turn budget (" in user_context(restored[0]),
        "fresh Vibe session restores OMV primary, skills and context hook",
    )
    inspect_agent("auto")
    manage("install", "--mode", "static")
    inspect_agent("static")
    manage("install", "--mode", "auto")
    for prefix in ("/omv:auto /omv:swarm", "/omv:review /omv:swarm", "/omv:swarmish"):
        calls = invoke(prefix + " OMV_WINDOW_FIXTURE")
        check(SWARM_CONFIRMATION not in str(calls), f"no Swarm confirmation for {prefix}")
    config = vh / "config.toml"
    original = config.read_text()
    config.write_text('disabled_plugins = ["omv"]\n' + original)
    filtered = invoke("OMV_WINDOW_FIXTURE filtered", "--agent", "default")
    check(
        "omv:deepwork" not in str(filtered[0]) and "OMV turn budget (" not in str(filtered[0]),
        "host-disabled plugin stays absent despite installed files",
    )
    config.write_text('enable_subagents = false\n' + original)
    limited = invoke("/omv:swarm OMV_WINDOW_FIXTURE no delegation")
    check(
        "unavailable delegation" in user_context(limited[0])
        and len(limited) == 1,
        "Swarm includes its local fallback with host delegation disabled",
    )
    solo = invoke("/omv:auto OMV_SELECT_plan")
    check(
        "Stay read-only" in str(solo[-1]) and "Only the parent verifies or uses MCP" in str(solo[-1]),
        "auto and local plan load under host policy with delegation disabled",
    )
    config.write_text(original)
    # All roles inherit the session model under the default primary agent.
    manage("uninstall")
    manage("install", "--plugin-only")
    session = str(uuid4())
    mention = invoke("Explain /omv:swarm OMV_WINDOW_FIXTURE", "--agent", "default")
    check(
        SWARM_CONFIRMATION not in user_context(mention[0])
        and "OMV turn budget (" not in user_context(mention[0]),
        "inline slash mention does not confirm Swarm even if Vibe expands the skill",
    )
    explicit = invoke(
        "/omv:swarm OMV_WINDOW_FIXTURE inspect", "--agent", "default", "--session-id", session
    )
    following = invoke("OMV_WINDOW_FIXTURE next", "--resume", session)
    check(
        SWARM_BODY in user_context(explicit[0])
        and SWARM_CONFIRMATION in user_context(explicit[0])
        and SWARM_CONFIRMATION not in user_context(following[0])
        and "OMV turn budget (" in user_context(explicit[0])
        and SWARM_BODY not in user_context(following[0])
        and "OMV turn budget (" not in user_context(following[0]),
        "plugin-only Swarm does not inject the skill or budget into the next turn",
    )
    for name, marker in [
        ("plan", "Stay read-only"),
        ("review", "Keep this review read-only"),
        ("deepwork", "Establish a baseline"),
    ]:
        start = len(requests)
        calls = invoke(f"/omv:auto OMV_SELECT_{name}", "--agent", "default")
        user = user_context(calls[0])
        outputs = [m["content"] for m in calls[-1] if m["role"] == "tool"]
        check(
            user.count("<skill_content ") == 1
            and '<skill_content name="omv:auto"' in user
            and "OMV turn budget (" in user
            and "omv:" + name in user
            and len(outputs) == (4 if name == "deepwork" else 1)
            and marker in outputs[0]
            and {model for model, _ in requests[start:]} == {"mock"},
            f"plugin-only auto can load {name} on the session model",
        )
        if name == "deepwork":
            before, before_raw = parse_tool_result(outputs[1])
            after, after_raw = parse_tool_result(outputs[3])
            check(
                before.get("exit_code", before.get("returncode")) == 1
                and "[OMV] Command exited 1" in before_raw
                and after.get("exit_code", after.get("returncode")) == 0
                and "[OMV] Command exited" not in after_raw
                and "A1_OK" in after["stdout"]
                and (project / "missing-fixture.txt").read_text() == "A1_OK",
                "same shell check exposes a failing baseline with tool-guard and clean post-edit outcome",
            )
    def fingerprint():
        return subprocess.check_output(
            [str(BINARY), "stamp", "sample.txt"], cwd=project, env=env, text=True
        ).strip()

    before_edit = fingerprint()
    evidence = invoke("/omv:deepwork OMV_EVIDENCE", "--agent", "default", "--auto-approve")
    rules = user_context(evidence[0])
    obs_pairs = [parse_tool_result(m["content"]) for m in evidence[-1] if m["role"] == "tool"]
    observations = [row for row, _ in obs_pairs]
    raw_obs = [raw for _, raw in obs_pairs]
    exits = [row.get("exit_code", row.get("returncode")) for row in observations[:4]]
    check(
        all(label in rules for label in ("Stale:", "Inspected:", "Unverified:", "Verified:", "Failed:"))
        and "two equivalent failures" in rules and "alternating tools" in rules
        and "zero matching cases" in rules and "even with success text" in rules
        and len(observations) == 5
        and exits == [1, 1, 0, 0]
        and all("[OMV] Command exited 1" in r for r in raw_obs[:2])
        and all("[OMV] Command exited" not in r for r in raw_obs[2:4])
        and all("PASS" in row["stdout"] for row in observations[:2])
        and "0 tests" in observations[2]["stdout"]
        and "OMV_FIXTURE" in observations[3]["stdout"]
        and (project / "sample.txt").read_text() == "LATER_EDIT",
        "plugin-only rules and live post_tool guardrail accompany repeated failures, zero cases and invalidated evidence",
    )
    after_edit = fingerprint()
    def observed(index, stamp, cases):
        return dict(check="fixture", status="completed", stamp=stamp,
                    exit=exits[index], cases=cases, match=True, cause="fixture")

    # Actual nonzero exits beat a success marker. A passing observation made
    # before a real write must expire, even without a new Git commit.
    items = [
        dict(id="A1", current=before_edit, runs=[observed(i, before_edit, 1) for i in (0, 1)]),
        dict(id="A2", current=before_edit, runs=[observed(2, before_edit, 0)]),
        dict(id="A3", current=after_edit, runs=[observed(3, before_edit, 1)]),
    ]
    verdicts = json.loads(subprocess.check_output(
        [str(BINARY), "evidence"], input=json.dumps(items), cwd=project, env=env, text=True
    ))
    check(
        [v["verdict"] for v in verdicts] == ["failed", "unverified", "stale"]
        and verdicts[0]["next"] == "stop_approach",
        "local evidence assessment uses real shell outcomes and file versions",
    )
    manage("uninstall")
    # One configured model, no delegation, no copied history or persistent mode.
    single = original.split("[[models]]")[0] + "[[models]]" + original.split("[[models]]")[1]
    single = "enable_subagents = false\n" + single.replace("256000", "200000")
    config.write_text(single + "auto_compact_threshold = 175000\n")
    manage("install", "--context", "200k", "--context-bytes", "200KiB")
    session = str(uuid4())
    first = invoke("/omv:swarm OMV_WINDOW_FIXTURE HALF_USAGE", "--session-id", session)
    first_text = user_context(first[0])
    check(
        "200K tier" in first_text and "at most 1." in first_text and "204800 UTF-8 bytes" in first_text
        and SWARM_CONFIRMATION in first_text and "reduce to one" in first_text
        and "resume only missing IDs" in first_text,
        "200K single-model handoff and explicit Swarm fallback",
    )
    resumed = invoke(
        "/omv:auto /omv:review /omv:deepwork OMV_WINDOW_FIXTURE cancel edits",
        "--resume", session,
    )
    current = user_context(resumed[0])
    check(
        "handoff in chat" in current and "cancellations" in current
        and "Plan or review selected" in current and "one method per step" in current
        and SWARM_CONFIRMATION not in current and "512 tokens per brief" in current,
        "resume prioritizes current scope, shrinks the budget and does not reauthorize Swarm",
    )
    # Force native compaction. Vibe may omit pre_agent context from a
    # compacted turn. Test the final user input, not a summary request.
    config.write_text(single)
    session = str(uuid4())
    invoke("/omv:swarm OMV_WINDOW_FIXTURE HIGH_USAGE", "--session-id", session)
    compacted = invoke(
        "/omv:auto /omv:review /omv:deepwork OMV_WINDOW_FIXTURE cancel edits",
        "--resume", session,
    )
    current = user_context(compacted[-1])
    check(
        len(compacted) > 1
        and any("handoff summary" in user_context(messages) for messages in compacted[:-1])
        and "cancel edits" in current and "latest request wins" in current
        and "Ignore old activations" in current and "forbids edits" in current
        and "204800 UTF-8 bytes" in current and SWARM_CONFIRMATION not in current,
        "compaction keeps cancellation, read-only and byte fallback without old confirmation",
    )
    manage("uninstall")
    # Missing max_context_length in Vibe config: fallback to 128K and ask the user once.
    no_window = "\n".join(
        line for line in single.splitlines() if not line.strip().startswith("max_context_length")
    ) + "\n"
    config.write_text(no_window)
    manage("install")
    missing_ctx = invoke("OMV_WINDOW_FIXTURE missing window")
    missing_text = user_context(missing_ctx[0])
    check(
        "(128K tier)" in missing_text and "Ask the user once" in missing_text,
        "missing max_context_length in Vibe config uses 128K fallback and prompts to ask the user",
    )
    manage("uninstall")
    config.write_text("enable_subagents = false\n" + original)
    manage("install", "--delivery", "skill-only", "--context", "200k", "--context-bytes", "16KiB")
    manage("doctor")
    def standalone_check():
        messages = invoke("/omv OMV_WINDOW_FIXTURE plan only", "--agent", "default")[0]
        body = user_context(messages)
        check('<skill_content name="omv"' in body and "playbooks/plan.md" in body
              and "Unknown usage" in body and "200000 tokens" in body
              and "16384 UTF-8 bytes" in body and "omv:" not in body
              and "OMV turn budget (" not in body and not (project / ".vibe/plugins/omv").exists(),
              "standalone skill reaches the model with shared playbooks and no plugin or hooks")
    standalone_check()
    manage("disable")
    check("Route silently" not in user_context(invoke("OMV_WINDOW_FIXTURE", "--agent", "default")[0]),
          "disabled standalone skill is absent")
    manage("enable")
    manage("upgrade")
    standalone_check()
    manage("uninstall")
    config.write_text(original)
    manage("install")
    compatibility.exercise(home, project, manage, invoke, check, WITH_PACKS)
    # A standalone /omv cannot prove that the plugin was discovered. Exercise
    # both under a normal primary agent, without a trusted project layer.
    (vh / "trusted_folders.toml").write_text("untrusted = " + json.dumps([str(project.resolve())]))

    def user_manage(action, *options):
        subprocess.run([str(BINARY), action, "--user", *options], cwd=project, env=env, check=True)

    user_manage("install", "--plugin-only")
    user_manage("upgrade")
    user_manage("doctor")
    check_shortcut("user in an untrusted project")
    user_manage("disable")
    check(not (vh / "skills/omv").exists() and not (vh / "plugins/omv").exists(),
          "user disable parks both entry points")
    user_manage("enable")
    check_shortcut("re-enabled user")
    user_manage("uninstall")
    check(not (vh / "skills/omv").exists() and not (vh / "plugins/omv").exists(),
          "user removal leaves neither entry point")
    check(
        (project / "sample.txt").exists() and not (project / ".vibe/plugins/omv").exists(),
        "uninstall kept the fixture",
    )


if __name__ == "__main__":
    requests = []
    ready = {role: threading.Event() for role in ("explore", "oracle")}
    concurrent = set()
    with (
        tempfile.TemporaryDirectory() as tmp,
        ThreadingHTTPServer(("127.0.0.1", 0), Fixture) as server,
    ):
        threading.Thread(target=server.serve_forever, daemon=True).start()
        try:
            run(Path(tmp), f"http://127.0.0.1:{server.server_port}")
        finally:
            server.shutdown()
