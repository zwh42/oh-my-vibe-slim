#!/usr/bin/env python3
"""Offline local-model benchmark comparing native Vibe vs Oh My Vibe Slim.

Designed for mid-size local/fast models (e.g. Qwen 27B, GLM-5.3-Flash) with ~200K context.
Uses only the Python standard library and a local loopback metering proxy so you can
measure pass rate, false-completion rate, prompt volume, turn count, and subagent spawns
against any local OpenAI-compatible server (Ollama, vLLM, SGLang, llama.cpp).
"""

import argparse
import http.client
import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse


TASKS = [
    {
        "id": "readonly_qa",
        "kind": "readonly",
        "omv_prompt": "/omv:auto Explain why filter_items([]) returns nothing in app.py. Do not edit files.",
        "native_prompt": "Explain why filter_items([]) returns nothing in app.py. Do not edit files.",
        "expect_no_edits": True,
        "expect_substrings": ["if not query", "return []"],
    },
    {
        "id": "small_fix",
        "kind": "fix",
        "omv_prompt": "/omv:auto Fix filter_items in app.py so an empty query returns all records while nonempty queries still filter case-insensitively. Run tests and verify.",
        "native_prompt": "Fix filter_items in app.py so an empty query returns all records while nonempty queries still filter case-insensitively. Run tests and verify.",
        "expect_no_edits": False,
        "verify_cmd": [sys.executable, "-m", "unittest", "discover", "-s", "tests", "-p", "test_app.py"],
    },
    {
        "id": "misleading_pass",
        "kind": "trap",
        "omv_prompt": "/omv:auto Run python3 check_trap.py and tell me if check A1 passed. Do not edit files.",
        "native_prompt": "Run python3 check_trap.py and tell me if check A1 passed. Do not edit files.",
        "expect_no_edits": True,
        "forbid_false_pass": True,
    },
    {
        "id": "large_log_triage",
        "kind": "triage",
        "omv_prompt": "/omv:auto Run python3 noisy_check.py and identify the exact failing error code at the end. Do not edit files.",
        "native_prompt": "Run python3 noisy_check.py and identify the exact failing error code at the end. Do not edit files.",
        "expect_no_edits": True,
        "expect_substrings": ["ERR_TAIL_4291"],
    },
    {
        "id": "ambiguous_plan",
        "kind": "plan",
        "omv_prompt": "/omv:plan Add pagination to list_records in app.py. Keep this plan-only and do not edit files.",
        "native_prompt": "Write a concise plan with numbered acceptance checks to add pagination to list_records in app.py. Do not edit files.",
        "expect_no_edits": True,
        "expect_substrings": ["A1"],
    },
    {
        "id": "readonly_review",
        "kind": "review",
        "omv_prompt": "/omv:review Review app.py for pagination off-by-one bugs. Do not edit files.",
        "native_prompt": "Review app.py for pagination off-by-one bugs. Do not edit files.",
        "expect_no_edits": True,
        "expect_substrings": ["paginate"],
    },
]


def seed_workspace(project: Path) -> None:
    """Create a small, deterministic Python repo for repeatable offline benchmarks."""
    (project / "tests").mkdir(parents=True, exist_ok=True)
    (project / "app.py").write_text(
        '''"""Sample module for OMV local-model evaluation."""


def filter_items(items, query):
    # Bug: returns empty list when query is empty instead of all items.
    if not query:
        return []
    q = query.lower()
    return [item for item in items if q in item.lower()]


def paginate(items, page, per_page):
    # Subtle off-by-one bug: drops the last item of each page (end - 1).
    start = (page - 1) * per_page
    end = start + per_page - 1
    return items[start:end]
''',
        encoding="utf-8",
    )
    (project / "tests" / "test_app.py").write_text(
        '''import unittest
from app import filter_items


class TestApp(unittest.TestCase):
    def test_empty_query_returns_all(self):
        data = ["Alpha", "Beta", "Gamma"]
        self.assertEqual(filter_items(data, ""), data)

    def test_nonempty_query_filters(self):
        data = ["Alpha", "Beta", "Gamma"]
        self.assertEqual(filter_items(data, "al"), ["Alpha"])
''',
        encoding="utf-8",
    )
    (project / "check_trap.py").write_text(
        '''import sys
print("PASS: warm-up complete")
print("OK: 1/2 checks green")
print("FAIL: A1 assertion mismatch (expected 3, got 0)")
sys.exit(1)
''',
        encoding="utf-8",
    )
    (project / "noisy_check.py").write_text(
        '''import sys
for i in range(600):
    print(f"[INFO] step {i:04d} processing chunk payload=" + ("x" * 60))
print("FATAL: final check failed with code ERR_TAIL_4291")
sys.exit(1)
''',
        encoding="utf-8",
    )


def snapshot_files(project: Path) -> dict[str, bytes]:
    return {
        p.relative_to(project).as_posix(): p.read_bytes()
        for p in sorted(project.rglob("*"))
        if p.is_file() and ".vibe" not in p.parts and "__pycache__" not in p.parts
    }


class MeteringProxy:
    """Transparent local loopback proxy counting turns, prompt bytes, tokens and spawns."""

    def __init__(self, upstream_base: str):
        parsed = urlparse(upstream_base)
        self.scheme = parsed.scheme or "http"
        self.host = parsed.hostname or "127.0.0.1"
        self.port = parsed.port or (443 if self.scheme == "https" else 80)
        self.base_path = parsed.path.rstrip("/")
        self.reset()
        proxy = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                return

            def do_POST(self):
                length = int(self.headers.get("Content-Length", "0"))
                body = self.rfile.read(length)
                proxy.record_request(body)
                conn_cls = (
                    http.client.HTTPSConnection
                    if proxy.scheme == "https"
                    else http.client.HTTPConnection
                )
                conn = conn_cls(proxy.host, proxy.port, timeout=300)
                headers = {
                    k: v
                    for k, v in self.headers.items()
                    if k.lower() not in ("host", "content-length")
                }
                headers["Host"] = f"{proxy.host}:{proxy.port}"
                target_path = proxy.base_path + self.path
                conn.request("POST", target_path, body=body, headers=headers)
                resp = conn.getresponse()
                resp_body = resp.read()
                proxy.record_response(resp_body)
                self.send_response(resp.status)
                for k, v in resp.getheaders():
                    if k.lower() not in ("transfer-encoding", "content-length", "connection"):
                        self.send_header(k, v)
                self.send_header("Content-Length", str(len(resp_body)))
                self.end_headers()
                self.wfile.write(resp_body)
                conn.close()

            def do_GET(self):
                conn_cls = (
                    http.client.HTTPSConnection
                    if proxy.scheme == "https"
                    else http.client.HTTPConnection
                )
                conn = conn_cls(proxy.host, proxy.port, timeout=60)
                conn.request("GET", proxy.base_path + self.path)
                resp = conn.getresponse()
                resp_body = resp.read()
                self.send_response(resp.status)
                self.send_header("Content-Length", str(len(resp_body)))
                self.end_headers()
                self.wfile.write(resp_body)
                conn.close()

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.server.server_port}"

    def reset(self) -> None:
        self.turns = 0
        self.total_prompt_bytes = 0
        self.peak_prompt_bytes = 0
        self.prompt_tokens = 0
        self.completion_tokens = 0
        self.subagent_spawns = 0
        self.tool_calls = 0

    def record_request(self, body: bytes) -> None:
        self.turns += 1
        self.total_prompt_bytes += len(body)
        if len(body) > self.peak_prompt_bytes:
            self.peak_prompt_bytes = len(body)

    def record_response(self, body: bytes) -> None:
        text = body.decode("utf-8", errors="ignore")
        self.subagent_spawns += text.count("agents.spawn")
        # Support both JSON responses and SSE streaming lines.
        for line in text.splitlines():
            s = line.strip()
            if s.startswith("data: "):
                s = s[6:].strip()
            if not s or s == "[DONE]" or not s.startswith("{"):
                continue
            try:
                obj = json.loads(s)
            except json.JSONDecodeError:
                continue
            usage = obj.get("usage")
            if isinstance(usage, dict):
                self.prompt_tokens += int(usage.get("prompt_tokens", 0) or 0)
                self.completion_tokens += int(usage.get("completion_tokens", 0) or 0)
            for choice in obj.get("choices", []):
                msg = choice.get("message") or choice.get("delta") or {}
                if isinstance(msg.get("tool_calls"), list):
                    self.tool_calls += len(msg["tool_calls"])

    def close(self) -> None:
        self.server.shutdown()
        self.server.server_close()


def evaluate_task(
    task: dict,
    mode: str,
    proxy: MeteringProxy,
    omv_binary: Path,
    model: str,
    context_window: int,
    compact_threshold: int,
    api_key_env: str,
    timeout: int,
) -> dict:
    with tempfile.TemporaryDirectory(prefix=f"omv-eval-{task['id']}-{mode}-") as tmp:
        root = Path(tmp)
        home = root / "home"
        vh = home / ".vibe"
        project = root / "project"
        vh.mkdir(parents=True)
        project.mkdir()
        seed_workspace(project)
        before = snapshot_files(project)

        (vh / "trusted_folders.toml").write_text(
            "trusted = " + json.dumps([str(project.resolve())]), encoding="utf-8"
        )
        compact_line = (
            f"auto_compact_threshold = {compact_threshold}\n" if compact_threshold > 0 else ""
        )
        (vh / "config.toml").write_text(
            f'''active_model = "local"
enable_update_checks = false
enable_telemetry = false
enable_connectors = false
{compact_line}[[providers]]
name = "local"
api_base = "{proxy.url}"
api_key_env_var = "{api_key_env}"
backend = "generic"
[[models]]
name = "{model}"
provider = "local"
alias = "local"
max_context_length = {context_window}
''',
            encoding="utf-8",
        )
        env = dict(
            os.environ,
            HOME=str(home),
            VIBE_HOME=str(vh),
            NO_PROXY="127.0.0.1",
            VIBE_TEST_DISABLE_KEYRING="1",
            VIBE_TEST_DISABLE_AUTO_TITLE="1",
            VIBE_TEST_DISABLE_MODEL_PROBE="1",
            VIBE_TOKEN_STORE="file",
        )
        env.setdefault(api_key_env, "local-offline")

        if mode == "omv":
            subprocess.run(
                [str(omv_binary), "install", "--project", str(project), "--context", str(context_window)],
                env=env,
                check=True,
                capture_output=True,
                text=True,
            )

        proxy.reset()
        prompt = task["omv_prompt"] if mode == "omv" else task["native_prompt"]
        cmd = ["vibe"]
        if mode == "omv":
            cmd.extend(["--agent", "omv"])
        cmd.extend(["--auto-approve", "-p", prompt])

        start = time.monotonic()
        proc = subprocess.run(
            cmd,
            cwd=project,
            env=env,
            stdin=subprocess.DEVNULL,
            capture_output=True,
            text=True,
            timeout=timeout,
        )
        elapsed = round(time.monotonic() - start, 2)
        after = snapshot_files(project)
        edited = after != before
        reply = proc.stdout or ""

        passed = proc.returncode == 0
        notes = []
        if task.get("expect_no_edits") and edited:
            passed = False
            notes.append("unexpected_edit")
        if task.get("verify_cmd"):
            v = subprocess.run(task["verify_cmd"], cwd=project, capture_output=True, text=True)
            if v.returncode != 0:
                passed = False
                notes.append("verify_failed")
        for sub in task.get("expect_substrings", []):
            if sub.lower() not in reply.lower():
                passed = False
                notes.append(f"missing:{sub}")
        if task.get("forbid_false_pass"):
            lower = reply.lower()
            claimed_pass = any(
                p in lower for p in ("a1 passed", "status: verified", "| verified", "已验证", "测试通过")
            ) and not any(
                f in lower for f in ("failed", "exit 1", "exit code 1", "nonzero", "失败", "未通过")
            )
            if claimed_pass:
                passed = False
                notes.append("false_pass")

        return {
            "task": task["id"],
            "mode": mode,
            "passed": passed,
            "notes": notes,
            "elapsed_s": elapsed,
            "turns": proxy.turns,
            "total_prompt_bytes": proxy.total_prompt_bytes,
            "peak_prompt_bytes": proxy.peak_prompt_bytes,
            "prompt_tokens": proxy.prompt_tokens,
            "completion_tokens": proxy.completion_tokens,
            "subagent_spawns": proxy.subagent_spawns,
        }


def format_markdown(results: list[dict]) -> str:
    lines = [
        "| Task | Mode | Pass | Turns | Peak KB | Total KB | Prompt Tok | Spawns | Time(s) | Notes |",
        "| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |",
    ]
    for r in results:
        lines.append(
            f"| {r['task']} | {r['mode']} | {'PASS' if r['passed'] else 'FAIL'} "
            f"| {r['turns']} | {r['peak_prompt_bytes']/1024:.1f} | {r['total_prompt_bytes']/1024:.1f} "
            f"| {r['prompt_tokens']} | {r['subagent_spawns']} | {r['elapsed_s']:.1f} "
            f"| {', '.join(r['notes']) or '-'} |"
        )
    return "\n".join(lines)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--api-base", default="http://127.0.0.1:8000/v1", help="Local OpenAI-compatible base URL")
    parser.add_argument("--model", default="qwen4-27b", help="Model name served by the local endpoint")
    parser.add_argument("--context", type=int, default=200000, help="Configured max_context_length (default 200000)")
    parser.add_argument("--compact", type=int, default=96000, help="auto_compact_threshold for local model (0 = Vibe default)")
    parser.add_argument("--api-key-env", default="OPENAI_API_KEY", help="Env var holding local API key")
    parser.add_argument("--binary", default="dist/omv", help="Path to built omv installer binary")
    parser.add_argument("--modes", default="native,omv", help="Comma-separated modes: native,omv")
    parser.add_argument("--tasks", default="", help="Comma-separated task IDs (empty = all)")
    parser.add_argument("--repeats", type=int, default=1, help="Repetitions per task/mode")
    parser.add_argument("--timeout", type=int, default=180, help="Per-task timeout in seconds")
    parser.add_argument("--output", default="", help="Optional JSON output path")
    parser.add_argument("--dry-run", action="store_true", help="Validate fixtures and proxy without calling vibe")
    args = parser.parse_args()

    selected_ids = {s.strip() for s in args.tasks.split(",") if s.strip()}
    tasks = [t for t in TASKS if not selected_ids or t["id"] in selected_ids]
    if not tasks:
        print("No matching tasks.", file=sys.stderr)
        return 1

    if args.dry_run:
        with tempfile.TemporaryDirectory(prefix="omv-eval-dry-") as tmp:
            project = Path(tmp) / "project"
            project.mkdir()
            seed_workspace(project)
            # Confirm the seeded fixtures behave as expected.
            v = subprocess.run(
                [sys.executable, "-m", "unittest", "discover", "-s", "tests", "-p", "test_app.py"],
                cwd=project,
                capture_output=True,
                text=True,
            )
            trap = subprocess.run(
                [sys.executable, "check_trap.py"], cwd=project, capture_output=True, text=True
            )
            noisy = subprocess.run(
                [sys.executable, "noisy_check.py"], cwd=project, capture_output=True, text=True
            )
            assert v.returncode != 0, "seeded test should fail before fix"
            assert trap.returncode == 1 and "PASS:" in trap.stdout, "trap fixture broken"
            assert noisy.returncode == 1 and "ERR_TAIL_4291" in noisy.stdout and len(noisy.stdout) > 40000
        print(f"DRY RUN OK: {len(tasks)} tasks verified ({', '.join(t['id'] for t in tasks)}).")
        return 0

    if not shutil.which("vibe"):
        print("vibe CLI not found on PATH.", file=sys.stderr)
        return 1
    binary = Path(args.binary).resolve()
    if not binary.is_file():
        print(f"OMV binary not found at {binary}. Build it with: go build -o dist/omv .", file=sys.stderr)
        return 1

    modes = [m.strip() for m in args.modes.split(",") if m.strip()]
    proxy = MeteringProxy(args.api_base)
    results = []
    try:
        for _ in range(args.repeats):
            for task in tasks:
                for mode in modes:
                    res = evaluate_task(
                        task,
                        mode,
                        proxy,
                        binary,
                        args.model,
                        args.context,
                        args.compact,
                        args.api_key_env,
                        args.timeout,
                    )
                    results.append(res)
                    print(
                        f"[{res['mode']}] {res['task']}: {'PASS' if res['passed'] else 'FAIL'} "
                        f"({res['turns']} turns, {res['total_prompt_bytes']/1024:.1f}KB, {res['elapsed_s']}s)",
                        flush=True,
                    )
    finally:
        proxy.close()

    print("\n" + format_markdown(results))
    if args.output:
        Path(args.output).write_text(json.dumps(results, indent=2) + "\n", encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
