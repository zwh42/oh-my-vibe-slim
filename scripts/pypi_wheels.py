#!/usr/bin/env python3
"""Build self-contained PEP 427 binary wheels for PyPI from a verified core release ZIP.

Uses only the Python standard library. Each wheel embeds the matching static Go binary
for one platform so `uvx oh-my-vibe-slim`, `pipx run oh-my-vibe-slim`, or offline
`pip install --no-index *.whl` work with zero compilation or network downloads.
"""

import argparse
import base64
import hashlib
import json
import re
import zipfile
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

ROOT = Path(__file__).resolve().parents[1]
DIST_NAME = "oh-my-vibe-slim"
PKG_NAME = "oh_my_vibe_slim"

PLATFORMS = [
    (
        "bin/omv-linux-amd64",
        "omv",
        ["manylinux_2_17_x86_64", "manylinux2014_x86_64", "musllinux_1_1_x86_64"],
    ),
    (
        "bin/omv-linux-arm64",
        "omv",
        ["manylinux_2_17_aarch64", "manylinux2014_aarch64", "musllinux_1_1_aarch64"],
    ),
    ("bin/omv-darwin-arm64", "omv", ["macosx_11_0_arm64"]),
    ("bin/omv-darwin-amd64", "omv", ["macosx_10_15_x86_64"]),
    ("bin/omv-windows-amd64.exe", "omv.exe", ["win_amd64"]),
    ("bin/omv-windows-arm64.exe", "omv.exe", ["win_arm64"]),
]

CLI_PY = '''"""Thin Python launcher for the bundled static Oh My Vibe Slim executable."""

from __future__ import annotations

import os
import stat
import subprocess
import sys
from pathlib import Path


def binary_path() -> Path:
    name = "omv.exe" if os.name == "nt" else "omv"
    return Path(__file__).resolve().parent / "bin" / name


def main() -> None:
    exe = binary_path()
    if not exe.is_file():
        print(f"oh-my-vibe-slim: bundled executable missing: {exe}", file=sys.stderr)
        raise SystemExit(1)
    if os.name != "nt" and not os.access(exe, os.X_OK):
        try:
            exe.chmod(exe.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
        except OSError:
            pass
    try:
        completed = subprocess.run([str(exe), *sys.argv[1:]])
    except KeyboardInterrupt:
        raise SystemExit(130)
    raise SystemExit(completed.returncode)
'''

MAIN_PY = """from oh_my_vibe_slim._cli import main

if __name__ == "__main__":
    main()
"""

ENTRY_POINTS = """[console_scripts]
omv = oh_my_vibe_slim._cli:main
oh-my-vibe-slim = oh_my_vibe_slim._cli:main
"""


def record_hash(data: bytes) -> str:
    digest = hashlib.sha256(data).digest()
    return "sha256=" + base64.urlsafe_b64encode(digest).rstrip(b"=").decode("ascii")


def rewrite_readme(text: str, version: str) -> str:
    base_blob = f"https://github.com/zwh42/oh-my-vibe-slim/blob/v{version}/"
    base_raw = f"https://raw.githubusercontent.com/zwh42/oh-my-vibe-slim/v{version}/"
    text = re.sub(
        r"!\[([^\]]*)\]\((docs/[^)]+)\)",
        lambda m: f"![{m.group(1)}]({base_raw}{m.group(2)})",
        text,
    )
    text = re.sub(
        r"\[([^\]]+)\]\(((?:docs/|AGENTS\.md|INSTALL(?:\.zh-CN)?\.md|README(?:\.zh-CN)?\.md|CHANGELOG\.md|GO-LICENSE\.txt|vendor/[^)]+)[^)]*)\)",
        lambda m: f"[{m.group(1)}]({base_blob}{m.group(2)})",
        text,
    )
    return text


def build_metadata(version: str, readme: str) -> bytes:
    headers = [
        "Metadata-Version: 2.1",
        f"Name: {DIST_NAME}",
        f"Version: {version}",
        "Summary: Offline-first adaptive workflow plugin and static installer for Mistral Vibe CLI.",
        "Home-page: https://github.com/zwh42/oh-my-vibe-slim",
        "Author: zwh42",
        "License: MIT",
        "Project-URL: Homepage, https://github.com/zwh42/oh-my-vibe-slim",
        "Project-URL: Repository, https://github.com/zwh42/oh-my-vibe-slim",
        "Project-URL: Releases, https://github.com/zwh42/oh-my-vibe-slim/releases",
        "Project-URL: Changelog, https://github.com/zwh42/oh-my-vibe-slim/blob/main/CHANGELOG.md",
        "Keywords: mistral,vibe,mistral-vibe,cli,offline,agent,plugin",
        "Classifier: Development Status :: 4 - Beta",
        "Classifier: Environment :: Console",
        "Classifier: Intended Audience :: Developers",
        "Classifier: License :: OSI Approved :: MIT License",
        "Classifier: Operating System :: MacOS",
        "Classifier: Operating System :: Microsoft :: Windows",
        "Classifier: Operating System :: POSIX :: Linux",
        "Classifier: Programming Language :: Go",
        "Classifier: Programming Language :: Python :: 3",
        "Requires-Python: >=3.9",
        "Description-Content-Type: text/markdown",
    ]
    return ("\n".join(headers) + "\n\n" + readme.rstrip() + "\n").encode("utf-8")


def build_wheel_file(tags: list[str]) -> bytes:
    lines = [
        "Wheel-Version: 1.0",
        "Generator: oh-my-vibe-slim-release",
        "Root-Is-Purelib: false",
        *(f"Tag: py3-none-{tag}" for tag in tags),
    ]
    return ("\n".join(lines) + "\n").encode("utf-8")


def write_zip_entry(zf: ZipFile, path: str, data: bytes, executable: bool = False) -> None:
    info = ZipInfo(path, (2026, 1, 1, 0, 0, 0))
    info.create_system = 3
    info.external_attr = (0o100755 if executable else 0o100644) << 16
    zf.writestr(info, data, compress_type=ZIP_DEFLATED, compresslevel=9)


def build_all(archive: Path, out_dir: Path) -> list[Path]:
    version = json.loads((ROOT / "payload/plugins/omv/plugin.json").read_text(encoding="utf-8"))[
        "version"
    ]
    out_dir.mkdir(parents=True, exist_ok=True)

    with zipfile.ZipFile(archive) as z:
        prefix = archive.stem + "/"
        readme = rewrite_readme(z.read(prefix + "README.md").decode("utf-8"), version)
        license_mit = z.read(prefix + "LICENSE")
        go_license = z.read(prefix + "GO-LICENSE.txt")
        toml_license = z.read(prefix + "TOML-LICENSE.txt")
        binaries = {member: z.read(prefix + member) for member, _, _ in PLATFORMS}

    metadata_bytes = build_metadata(version, readme)
    init_bytes = f'__version__ = "{version}"\n'.encode("utf-8")
    dist_info = f"{PKG_NAME}-{version}.dist-info"

    built: list[Path] = []
    for member, exe_name, tags in PLATFORMS:
        tag_part = ".".join(tags)
        whl_path = out_dir / f"{PKG_NAME}-{version}-py3-none-{tag_part}.whl"
        entries: list[tuple[str, bytes, bool]] = [
            (f"{PKG_NAME}/__init__.py", init_bytes, False),
            (f"{PKG_NAME}/__main__.py", MAIN_PY.encode("utf-8"), False),
            (f"{PKG_NAME}/_cli.py", CLI_PY.encode("utf-8"), False),
            (f"{PKG_NAME}/bin/{exe_name}", binaries[member], True),
            (f"{dist_info}/METADATA", metadata_bytes, False),
            (f"{dist_info}/WHEEL", build_wheel_file(tags), False),
            (f"{dist_info}/entry_points.txt", ENTRY_POINTS.encode("utf-8"), False),
            (f"{dist_info}/LICENSE", license_mit, False),
            (f"{dist_info}/GO-LICENSE.txt", go_license, False),
            (f"{dist_info}/TOML-LICENSE.txt", toml_license, False),
        ]
        records = [f"{path},{record_hash(data)},{len(data)}" for path, data, _ in entries]
        record_path = f"{dist_info}/RECORD"
        records.append(f"{record_path},,")
        record_bytes = ("\n".join(records) + "\n").encode("utf-8")

        with ZipFile(whl_path, "w") as zf:
            for path, data, exe in entries:
                write_zip_entry(zf, path, data, executable=exe)
            write_zip_entry(zf, record_path, record_bytes, executable=False)
        with ZipFile(whl_path) as zf:
            if zf.testzip() is not None:
                raise RuntimeError(f"Corrupt wheel: {whl_path}")
        digest = hashlib.sha256(whl_path.read_bytes()).hexdigest()
        print(f"Built {whl_path.name} ({digest})")
        built.append(whl_path)
    return built


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--zip", required=True, help="Path to core offline release ZIP")
    parser.add_argument("--out-dir", default="dist/wheels", help="Output directory for wheels")
    args = parser.parse_args()
    build_all(Path(args.zip).resolve(), Path(args.out_dir).resolve())
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
