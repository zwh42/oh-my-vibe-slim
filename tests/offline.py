"""Check the release, then run the native installer with no sibling files or PATH."""

import hashlib
import json
import os
import platform
import subprocess
import sys
import tempfile
import tomllib
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify(condition, label):
    if not condition:
        raise RuntimeError(label)
    print("PASS", label, flush=True)


def run(archive):
    expected, filename = Path(str(archive) + ".sha256").read_text().strip().split("  ", 1)
    verify(filename == archive.name and digest(archive.read_bytes()) == expected, "ZIP checksum")
    with_packs = archive.name.endswith("-with-packs-offline.zip")
    system = platform.system().lower()
    arch = {"arm64": "arm64", "aarch64": "arm64", "x86_64": "amd64", "amd64": "amd64"}[
        platform.machine().lower()
    ]
    suffix = ".exe" if system == "windows" else ""
    member = f"bin/omv-{system}-{arch}{suffix}"
    with zipfile.ZipFile(archive) as z:
        prefix = archive.stem + "/"
        sums = z.read(prefix + "SHA256SUMS").decode().splitlines()
        entries = dict(line.split("  ", 1)[::-1] for line in sums)
        verify(
            len(z.namelist()) == len(entries) + 1
            and all(
                digest(z.read(prefix + path)) == checksum for path, checksum in entries.items()
            ),
            "all bundled files match SHA256SUMS",
        )
        guides = {
            path: z.read(prefix + path) for path in ("AGENTS.md", "INSTALL.md", "INSTALL.zh-CN.md")
        }
        verify(
            all((ROOT / path).read_bytes() == content for path, content in guides.items()),
            "both agent guides and AGENTS.md match the repository",
        )
        verify(z.read(prefix + "docs/skill_host.py") == (ROOT / "docs/skill_host.py").read_bytes(),
               "offline host example matches source")
        artwork = ("docs/brand/oh-my-vibe-slim.webp", "docs/brand/swift.webp")
        verify(
            all(
                path in entries
                and (ROOT / path).read_bytes() == z.read(prefix + path)
                and all(path in z.read(prefix + doc).decode() for doc in ("README.md", "README.zh-CN.md"))
                for path in artwork
            ),
            "both offline READMEs reference bundled artwork",
        )
        data = z.read(prefix + member)
        extras = {
            path.split("/", 2)[2]: z.read(prefix + path)
            for path in entries
            if path.startswith("extras/")
        }
        if not with_packs:
            programs = [path for path in entries if path.startswith("bin/")]
            verify(
                not extras
                and len(programs) == 6
                and all(
                    all(
                        marker not in z.read(prefix + path).lower()
                        for marker in (
                            b"pstack-tdd",
                            b"matt-tdd",
                            b"ponytail-review",
                            b"matt pocock",
                        )
                    )
                    for path in programs
                ),
                "core archive and all six executables are free of companion skills",
            )
        payload = {p[8:]: z.read(prefix + p) for p in entries if p.startswith("payload/")}
        verify(
            len(payload) == 10
            and all((ROOT / "payload" / name).read_bytes() == b for name, b in payload.items()),
            "portable payload matches source",
        )

    with tempfile.TemporaryDirectory() as tmp:
        base = Path(tmp)
        exe = base / ("omv" + suffix)
        exe.write_bytes(data)
        exe.chmod(0o700)
        project = base / "user's offline project"
        project.mkdir()
        env = {"PATH": str(base / "empty"), "HOME": str(base), "VIBE_HOME": str(base / "user")}
        if "SystemRoot" in os.environ:
            env["SystemRoot"] = os.environ["SystemRoot"]
        prefix = []
        if system == "darwin":
            prefix = ["/usr/bin/sandbox-exec", "-p", "(version 1)(allow default)(deny network*)"]

        def omv(*args, answers=None):
            return subprocess.run(
                [*prefix, str(exe), *args],
                cwd=project,
                env=env,
                check=True,
                capture_output=True,
                input=answers,
                encoding="utf-8",
                timeout=15,
            )

        for lang, filename in [("en", "INSTALL.md"), ("zh-CN", "INSTALL.zh-CN.md")]:
            verify(
                omv("guide", lang).stdout.encode() == guides[filename],
                f"standalone {lang} guide matches the ZIP",
            )
        target = ["--project", str(project)]
        plan = json.loads(omv("install", *target, "--dry-run", "--json").stdout)
        verify(
            plan["directory"] == str(project / ".vibe")
            and plan["inspect_agent"]
            and plan["roles"]["omv"]["unknown"]
            and not plan["roles"]["oracle"]["unknown"]
            and plan["would_change"],
            "agent preview identifies missing windows",
        )
        omv("setup", "--lang", "zh-CN", answers=f"{project}\n256k\nn\n")
        omv("setup", *target, "--dry-run", answers="256k\n")
        verify(not list(project.iterdir()), "preview and cancellation write nothing")
        guided = base / "guided 项目"
        guided.mkdir()
        result = omv("setup", answers=f"{guided}\n256k oracle=128k\ny\n")
        verify(
            "OK:" in result.stdout
            and "oracle = 128000 (manual)" in result.stdout
            and "omv = 256000 (manual)" in result.stdout,
            "interactive installation verifies both chosen windows with doctor",
        )
        omv("uninstall", "--project", str(guided))

        verify(not list(guided.iterdir()), "guided install leaves no files or directories")
        config = base / "harness settings.json"
        config.write_text('{"model":"local","models":{"local":{"contextWindow":"64k"}}}')
        omv("setup", "--user", "--harness", answers=f"{config}\n200k\ny\n")
        plan = json.loads(omv("upgrade", "--user", "--dry-run", "--json").stdout)
        verify(plan["harness_config"] == str(config) and not plan["would_change"]
               and plan["roles"]["omv"]["window_tokens"] == 64000
               and "Custom harness" in omv("doctor", "--user").stdout,
               "standalone harness setup and retained limits without Python or host CLI")
        omv("uninstall", "--user")
        verify(config.exists(), "preserve external harness config")
        evidence = {k: {"status": v, "evidence": "offline fixture"} for k, v in
                    [("skill_discovery", "supported"), ("skill_invocation", "supported"),
                     ("plugin", "unsupported")]}
        detection = json.loads(omv("detect", "--observations", "--json", answers=json.dumps(evidence)).stdout)
        verify(detection["recommendation"] == "skill-only"
               and detection["capabilities"]["live_usage"]["status"] == "unverified",
               "host without plugins or occupancy recommends standalone skill")
        omv("install", "--user", "--delivery", "skill-only", "--harness-config", "manual",
            "--context", "200k", "--context-bytes", "16KiB")
        host = base / "user"
        body = (host / "skills/omv/SKILL.md").read_text()
        verify("Unknown usage" in body and "200000 tokens" in body and "16384 UTF-8 bytes" in body
               and "omv:" not in body and not (host / "plugins").exists() and not (host / "agents").exists()
               and (host / "skills/omv/playbooks/review.md").is_file(),
               "standalone auto includes pressure rules and local playbooks without hooks")
        store = base / "memory"
        store.mkdir(mode=0o700)
        env["OMV_MEMORY_DIR"] = str(store.resolve())
        scope = {"session_id": "fixture", "worktree": "repo"}
        request = {"version": 1, "current": dict(scope, latest="fix fee", facts={"key": "ID-41"},
                                                   evidence={"B": "removed"})}

        def memory(action, **fields):
            body = dict(request, action=action, **fields)
            return json.loads(omv("memory", "--user", answers=json.dumps(body)).stdout)

        verify(memory("save", revision=0)["revision"] == 1, "save opt-in checkpoint")
        previous = memory("load", current=scope)["checkpoint"]
        current = dict(scope, latest="只读审查", cancelled=["B"])
        context = dict(request, previous=previous, current=current, inline=True,
                       history_budget_tokens=20, reserved_tokens=500,
                       groups=[dict(id="old", covered=True, tokens=5), dict(id="latest", tokens=20)])
        plan = json.loads(omv("context", "--user", answers=json.dumps(context)).stdout)
        route = json.loads(omv("route", answers=current["latest"]).stdout)
        verify(plan["phase"] == "unknown" and plan["keep"] == ["latest"] and
               plan["checkpoint"]["facts"]["key"] == "ID-41" and
               "B" not in plan["checkpoint"].get("evidence", {}) and
               route == plan["route"] == {"playbook": "review", "read_only": True}
               and "Read only." in plan["guidance"], "recover without plugin or live usage")
        memory("forget", current=scope, revision=1)
        verify(not list(store.iterdir()), "forget removes the scoped file")
        del env["OMV_MEMORY_DIR"]
        omv("doctor", "--user")
        omv("disable", "--user")
        omv("enable", "--user")
        plan = json.loads(omv("upgrade", "--user", "--dry-run", "--json").stdout)
        verify(plan["delivery"] == "skill-only" and not plan["would_change"], "retain standalone delivery")
        omv("uninstall", "--user")
        omv("install", "--user", "--plugin-only")
        omv("disable", "--user")
        omv("uninstall", "--user")
        verify(not (base / "user").exists(), "disabled user install removed without residue")
        omv("install")
        status = omv("doctor").stdout
        verify("Try /omv " in status and "/omv:auto" in status and "CLI version unverified" in status
               and "Session loading unverified" in status,
               "offline doctor distinguishes installed commands from session discovery")
        root = project / ".vibe"
        plugin = root / "plugins/omv"
        runtime = plugin / ("omv-runtime" + suffix)
        verify(runtime.read_bytes() == data, "installed hook is self-contained")
        hooks = tomllib.loads((plugin / "ai.mistral.vibe/hooks.toml").read_text())
        hook = hooks["hooks"][0]
        spawn = hooks["hooks"][1]
        guard = hooks["hooks"][2]
        usage = hooks["hooks"][3]
        ckpt = hooks["hooks"][4]
        verify(
            len(hooks["hooks"]) == 5 and ckpt["type"] == "post_agent" and not ckpt["strict"]
            and usage["type"] == "post_llm" and not usage["strict"]
            and spawn["type"] == "pre_tool" and spawn["match"] == "agents.spawn" and not spawn["strict"]
            and hook["type"] == "pre_agent" and hook["timeout"] == 10 and not hook["strict"]
            and guard["type"] == "post_tool" and guard["timeout"] == 5 and not guard["strict"],
            "context, spawn-guard and stateless tool-guard hooks fail open",
        )
        swarm = plugin / "skills/swarm/SKILL.md"
        verify(
            "disable-model-invocation: true" in swarm.read_text()
            and "separate confirmation from the OMV context hook" in swarm.read_text(),
            "adaptive Swarm requires manual invocation and hook confirmation",
        )

        def adaptive():
            command = [str(runtime), "context-hook"]
            if system == "linux":
                command = ["/bin/sh", "-c", hooks["hooks"][0]["command"]]
            result = subprocess.run(
                [*prefix, *command],
                cwd=plugin,
                env=env,
                input=json.dumps(
                    {
                        "hook_event_name": "pre_agent",
                        "agent_name": "omv",
                        "cwd": str(project),
                        "prompt": "private",
                    }
                ),
                check=True,
                capture_output=True,
                text=True,
                timeout=15,
            )
            return json.loads(result.stdout)["hook_specific_output"]["additional_context"]

        if system == "linux":
            runtime.chmod(0o600)
            try:
                omv("doctor")
            except subprocess.CalledProcessError as e:
                verify("cannot execute" in e.stderr, "doctor diagnoses missing execute permission")
            else:
                raise RuntimeError("doctor ignored missing execute permission")
            omv("install")
            omv("doctor")
            verify(os.access(runtime, os.X_OK), "reinstall repairs execute permission")
            omv("install", "--user")
            omv("doctor", "--user")
            omv("uninstall", "--user")
            verify(
                not (base / "user").exists(),
                "Linux user install and clean removal",
            )
            if Path("/dev/shm").is_dir() and os.access("/dev/shm", os.W_OK):
                with tempfile.TemporaryDirectory(dir="/dev/shm") as shm:
                    probe = Path(shm) / "probe"
                    probe.write_bytes(b"")
                    probe.chmod(0o700)
                    if not os.access(probe, os.X_OK):
                        try:
                            omv("install", "--project", shm)
                        except subprocess.CalledProcessError as e:
                            verify(
                                "noexec" in e.stderr
                                and not (Path(shm) / ".vibe/plugins/omv").exists(),
                                "noexec mount rejected before activation",
                            )
                        else:
                            raise RuntimeError("noexec mount accepted an executable hook")
                        omv("install", "--project", shm, "--mode", "static")
                        omv("doctor", "--project", shm)
                        omv("uninstall", "--project", shm)
                        verify(
                            not any((Path(shm) / ".vibe").rglob("omv-runtime")),
                            "static mode works on noexec mounts",
                        )

        cfg = root / "config.toml"
        for n, tier in [(256000, "256K"), (1048576, "1M+"), (64000, "<128K")]:
            cfg.write_text(f'active_model="local"\n[models.local]\nmax_context_length={n}\n')
            verify(
                f"({tier} tier)" in adaptive(),
                f"offline adaptive hook tracks {tier} without reinstall",
            )
        cfg.unlink()
        omv("install", "--context", "200k", "--context-bytes", "200KiB")
        omv("disable")
        omv("enable")
        omv("doctor")
        plan = json.loads(omv("install", *target, "--dry-run", "--json").stdout)
        verify(
            plan["roles"]["omv"]["window_tokens"] == 200000
            and plan["roles"]["omv"]["max_readers"] == 1
            and plan["context_bytes"] == 204800
            and "204800 UTF-8 bytes" in adaptive()
            and omv("clip", answers="中文🌍").stdout == "中文🌍",
            "independent token and byte budgets survive disable and enable",
        )
        # Verify stateless post_tool guardrail, standalone head-tail clip, and diff-summary offline.
        event = {"hook_event_name": "post_llm", "agent_name": "omv", "cwd": str(project),
                 "response_text": "private text", "usage": {"input_tokens": 151000}}
        notice = json.loads(
            subprocess.check_output([*prefix, str(runtime), "usage-hook"], cwd=plugin, env=env,
                                    text=True, input=json.dumps(event), timeout=15))
        verify(set(notice) == {"system_message"} and "151k/200k" in notice["system_message"]
               and "private" not in str(notice), "high input notice cannot replace a model reply")
        request = {"version": 1, "window_tokens": 512000, "reserved_tokens": 16000,
                   "current": {"session_id": "s", "worktree": "w", "latest": "review only"},
                   "groups": [{"id": name, "read_key": "same-range", "tokens": 250}
                              for name in ("old", "latest")]}
        projection = json.loads(omv("context", *target, answers=json.dumps(request)).stdout)
        verify(projection["phase"] == "unknown" and projection["window_tokens"] == 200000
               and projection["keep"] == ["latest"] and projection["omit"] == ["old"],
               "host projection respects caps and separates missing usage from zero")
        tool_fail = subprocess.run(
            [*prefix, str(runtime), "tool-hook"],
            cwd=plugin,
            env=env,
            input=json.dumps({
                "hook_event_name": "post_tool",
                "tool_name": "file_system.bash",
                "tool_status": "success",
                "tool_output": {"returncode": 1, "stdout": "PASS"},
            }),
            check=True,
            capture_output=True,
            text=True,
            timeout=15,
        )
        tool_ok = subprocess.run(
            [*prefix, str(runtime), "tool-hook"],
            cwd=plugin,
            env=env,
            input=json.dumps({
                "hook_event_name": "post_tool",
                "tool_name": "file_system.bash",
                "tool_status": "success",
                "tool_output": {"returncode": 0},
            }),
            check=True,
            capture_output=True,
            text=True,
            timeout=15,
        )
        ht = subprocess.run(
            [*prefix, str(exe), "clip", "--bytes", "140", "--head-tail"],
            cwd=project,
            env=env,
            input="HEAD\n" + ("noise-line\n" * 40) + "TAIL_ERR_42\n",
            capture_output=True,
            text=True,
            timeout=15,
        )
        ds = omv(
            "diff-summary",
            answers="diff --git a/a.py b/a.py\n--- a/a.py\n+++ b/a.py\n@@ -1 +1 @@\n-old\n+new\n",
        )
        verify(
            "Command exited 1" in tool_fail.stdout
            and tool_ok.stdout.strip() == "{}"
            and ht.returncode != 0
            and len(ht.stdout.encode("utf-8")) <= 140
            and "TAIL_ERR_42" in ht.stdout
            and "Files changed: 1 (+1 -1)" in ds.stdout,
            "post_tool guardrail, head-tail clip and diff-summary work offline",
        )
        omv("install", "--context", "auto", "--context-bytes", "auto", "--mode", "static")
        verify(not runtime.exists(), "static mode removes runtime helper")
        verify(
            all((root / name).read_bytes() == b for name, b in payload.items()),
            "static install matches all portable files",
        )
        manifest = json.loads((root / "plugins/omv/plugin.json").read_bytes())
        verify(
            manifest["version"] in archive.name and manifest["name"] == "omv", "release identity"
        )
        for f in root.rglob("*.toml"):
            tomllib.loads(f.read_text(encoding="utf-8"))
        omv("install", "--context", "1m", "--context", "oracle=256K")
        omv("doctor")
        auto = (plugin / "skills/auto/SKILL.md").read_text()
        verify(
            "1M+ tier" in auto and "omv:swarm" not in auto
            and all("omv:" + name in auto for name in ("plan", "deepwork", "review")),
            "static auto routes only to the three regular workflows",
        )
        verify(
            "disable-model-invocation: true" in swarm.read_text()
            and "first token" in swarm.read_text() and "1M+ tier" in swarm.read_text()
            and "separate confirmation" not in swarm.read_text(),
            "static Swarm stays manual without requiring a hook",
        )
        primary = root / "agents/omv.toml"
        verify(
            "1M+ tier" in primary.read_text() and "omv:oracle use 2048/1024" in primary.read_text(),
            "per-role context overrides work offline",
        )
        omv("install", "--context", "auto")
        verify(primary.read_bytes() == payload["agents/omv.toml"], "clear manual budgets")
        omv("install", "--model", "oracle=local/review")
        oracle = root / "plugins/omv/ai.mistral.vibe/agents/oracle.toml"
        verify(
            tomllib.loads(oracle.read_text(encoding="utf-8"))["active_model"] == "local/review",
            "offline model selection",
        )
        plugin = root / "plugins/omv"
        verify(len(list(plugin.rglob("SKILL.md"))) == 5, "packs are opt-in")
        if with_packs:
            omv("install", "--mode", "auto", "--with", "all")
            omv("doctor")
            verify(
                len(extras) == 15
                and all((plugin / path).read_bytes() == b for path, b in extras.items()),
                "all optional skills, references and licenses installed from the binary",
            )
            verify(
                len(list(plugin.rglob("SKILL.md"))) == 14, "five core and nine companion skills"
            )
            omv("disable")
            omv("enable")
            omv("doctor")
            verify(
                all((plugin / path).read_bytes() == b for path, b in extras.items()),
                "toggle restores exact companion files",
            )
            omv("install", "--with", "none")
            verify(
                len(list(plugin.rglob("SKILL.md"))) == 5 and "local/review" in oracle.read_text(),
                "removing optional packs preserves core and model choices",
            )
        else:
            omv("install", "--mode", "auto")
            omv("doctor")
            verify(
                sorted(p.parent.name for p in plugin.rglob("SKILL.md"))
                == ["auto", "deepwork", "plan", "review", "swarm"]
                and not (plugin / "licenses").exists(),
                "core upgrade and runtime require only the five built-in commands",
            )
        omv("uninstall")
        verify(
            not root.exists() and not (base / "user").exists(),
            "clean removal without user config changes",
        )
        if prefix:
            print("Network access denied by macOS sandbox for every installer command.")


if __name__ == "__main__":
    run(Path(sys.argv[1]).resolve())
