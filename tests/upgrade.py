"""Exercise two local release ZIPs without installing into the user's Vibe home."""

import json
import os
import platform
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

from offline import digest, verify


def unpack(archive, dest):
    checksum, name = Path(str(archive) + ".sha256").read_text().strip().split("  ", 1)
    if name != archive.name or digest(archive.read_bytes()) != checksum:
        raise ValueError(f"Checksum mismatch for {archive}")
    system = platform.system().lower()
    arch = {"arm64": "arm64", "aarch64": "arm64", "x86_64": "amd64", "amd64": "amd64"}[
        platform.machine().lower()
    ]
    suffix = ".exe" if system == "windows" else ""
    exe = dest / ("omv" + suffix)
    dest.mkdir()
    with zipfile.ZipFile(archive) as z:
        exe.write_bytes(z.read(f"{archive.stem}/bin/omv-{system}-{arch}{suffix}"))
        manifest = json.loads(z.read(f"{archive.stem}/payload/plugins/omv/plugin.json"))
    exe.chmod(0o700)
    return exe, manifest["version"]


def snapshot(root):
    return {
        path.relative_to(root): digest(path.read_bytes()) if path.is_file() else None
        for path in root.rglob("*")
    }


def exercise(base, old, new, packs, user, static, remove_disabled, plugin_only):
    project = base / "project with spaces"
    project.mkdir()
    home = base / "user"
    root = home if user else project / ".vibe"
    target = ["--user"] if user else ["--project", str(project)]
    env = {"HOME": str(base), "VIBE_HOME": str(home), "PATH": str(base / "empty")}
    if "SystemRoot" in os.environ:
        env["SystemRoot"] = os.environ["SystemRoot"]
    prefix = []
    if sys.platform == "darwin":
        prefix = [
            "/usr/bin/sandbox-exec",
            "-p",
            "(version 1)(allow default)(deny network*)",
        ]

    def run(exe, action, *options):
        return subprocess.check_output(
            [*prefix, str(exe), action, *target, *options],
            env=env,
            cwd=project,
            text=True,
            timeout=30,
        )

    if plugin_only:
        (root / "agents").mkdir(parents=True)
        (root / "agents/omv.toml").write_text("# user's primary agent\n")
        (root / "config.toml").write_text("# keep this configuration\n")
    initial = snapshot(base)
    options = [
        "--model",
        "oracle=local-review",
        "--context",
        "64k",
        "--context-bytes",
        "200KiB",
        "--mode",
        "static" if static else "auto",
    ]
    if plugin_only:
        options.append("--plugin-only")
    if packs:
        options.extend(["--with", "all"])
    run(old[0], "install", *options, "--dry-run", "--json")
    run(old[0], "install", *options)
    run(old[0], "doctor")
    before = snapshot(base)
    exe, version = new
    plan = json.loads(run(exe, "upgrade", "--dry-run", "--json"))
    if not (
        plan["previous_version"] == old[1]
        and plan["version"] == version
        and plan["inspect_agent"] == (not plugin_only)
        and plan["shortcut"]
        and plan["would_change"]
        and snapshot(base) == before
    ):
        raise RuntimeError("Unexpected upgrade preview")
    run(exe, "upgrade")
    if json.loads(run(exe, "upgrade", "--dry-run", "--json"))["would_change"]:
        raise RuntimeError("Repeated upgrade would change files")
    run(exe, "doctor")
    receipt = root / ".omv-slim.json"
    saved = json.loads(receipt.read_bytes())
    if not (
        saved["version"] == version
        and saved["plugin_only"] == plugin_only
        and (root / "agents/omv-inspect.toml").exists() == (not plugin_only)
        and saved["models"] == {"oracle": "local-review"}
        and saved["contexts"] == {"omv": 64000}
        and saved["context_bytes"] == 204800
        and (root / "skills/omv/SKILL.md").is_file()
        and saved["mode"] == ("static" if static else "auto")
        and set(saved.get("packs", []))
        == ({"matt", "ponytail", "pstack"} if packs else set())
    ):
        raise RuntimeError("Upgrade lost settings")
    active = snapshot(base)
    plugin = root / "plugins/omv"
    for action in (
        ["disable", "enable", "disable"] if remove_disabled else ["disable", "enable"]
    ):
        current = snapshot(base)
        run(exe, action, "--dry-run")
        if snapshot(base) != current:
            raise RuntimeError(f"{action} preview changed files")
        run(exe, action)
        status = run(exe, "doctor")
        if action == "disable":
            if (
                "disabled" not in status
                or plugin.exists()
                or (root / "skills/omv").exists()
                or (root / "agents/omv-inspect.toml").exists()
                or (not plugin_only and (root / "agents/omv.toml").exists())
            ):
                raise RuntimeError("Active paths remain after disable")
        elif snapshot(base) != active:
            raise RuntimeError("Enable did not restore the exact files")
    current = snapshot(base)
    run(exe, "uninstall", "--dry-run")
    if snapshot(base) != current:
        raise RuntimeError("Removal preview changed files")
    run(exe, "uninstall")
    verify(
        snapshot(base) == initial,
        f"{old[1]} -> {version}, user={user}, static={static}, packs={packs}, "
        f"plugin_only={plugin_only}, remove_disabled={remove_disabled}, original tree restored",
    )


def main(previous, candidate):
    packs = previous.name.endswith("-with-packs-offline.zip")
    if packs != candidate.name.endswith("-with-packs-offline.zip"):
        raise ValueError("Choose two releases of the same edition")
    with tempfile.TemporaryDirectory() as tmp:
        old = unpack(previous, Path(tmp) / "old")
        new = unpack(candidate, Path(tmp) / "new")
        for user in (False, True):
            for static in (False, True):
                for disabled in (False, True):
                    for plugin_only in (False, True):
                        with tempfile.TemporaryDirectory(dir=tmp) as work:
                            exercise(Path(work), old, new, packs, user, static, disabled, plugin_only)


if __name__ == "__main__":
    main(Path(sys.argv[1]), Path(sys.argv[2]))
