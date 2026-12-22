#!/usr/bin/env python3
"""Build a self-contained offline-capable npm package from a verified core release ZIP."""

import argparse
import hashlib
import json
import shutil
import subprocess
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

LAUNCHER_JS = """#!/usr/bin/env node
"use strict";

const { execFileSync } = require("node:child_process");
const path = require("node:path");

const platformMap = { darwin: "darwin", linux: "linux", win32: "windows" };
const archMap = { arm64: "arm64", x64: "amd64" };

const osName = platformMap[process.platform];
const archName = archMap[process.arch];
if (!osName || !archName) {
  console.error(`Unsupported platform for oh-my-vibe-slim: ${process.platform}/${process.arch}`);
  process.exit(1);
}

const ext = osName === "windows" ? ".exe" : "";
const binPath = path.join(__dirname, "..", "native", `omv-${osName}-${archName}${ext}`);

try {
  execFileSync(binPath, process.argv.slice(2), { stdio: "inherit" });
} catch (err) {
  if (typeof err.status === "number") {
    process.exit(err.status);
  }
  console.error(err.message || err);
  process.exit(1);
}
"""


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--zip", required=True, help="Path to core offline release ZIP")
    parser.add_argument("--out-dir", default="dist/npm", help="Directory to stage package and tarball")
    parser.add_argument("--scope", default="", help="Optional npm scope (e.g. @zwh42 for GitHub Packages)")
    parser.add_argument("--registry", default="", help="Optional publishConfig.registry URL")
    args = parser.parse_args()

    archive = Path(args.zip).resolve()
    version = json.loads((ROOT / "payload/plugins/omv/plugin.json").read_text(encoding="utf-8"))["version"]
    pkg_name = f"{args.scope}/oh-my-vibe-slim" if args.scope else "oh-my-vibe-slim"

    out_dir = Path(args.out_dir).resolve()
    out_dir.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="omv-npm-stage-") as tmp:
        stage = Path(tmp) / "pkg"
        (stage / "bin").mkdir(parents=True)
        (stage / "native").mkdir(parents=True)

        launcher = stage / "bin" / "omv.js"
        launcher.write_text(LAUNCHER_JS, encoding="utf-8")
        launcher.chmod(0o755)

        with zipfile.ZipFile(archive) as z:
            prefix = archive.stem + "/"
            for member in z.namelist():
                if not member.startswith(prefix):
                    continue
                rel = member[len(prefix):]
                if rel.startswith("bin/omv-"):
                    dest = stage / "native" / Path(rel).name
                    dest.write_bytes(z.read(member))
                    dest.chmod(0o755)
                elif rel in (
                    "README.md",
                    "README.zh-CN.md",
                    "INSTALL.md",
                    "INSTALL.zh-CN.md",
                    "CHANGELOG.md",
                    "LICENSE",
                    "GO-LICENSE.txt",
                    "TOML-LICENSE.txt",
                ):
                    (stage / rel).write_bytes(z.read(member))

        native_bins = sorted((stage / "native").iterdir())
        if len(native_bins) != 6:
            raise RuntimeError(f"Expected 6 native binaries in {archive}, found {len(native_bins)}")

        pkg_json = {
            "name": pkg_name,
            "version": version,
            "description": "Offline-first adaptive workflow plugin and static installer for Mistral Vibe CLI.",
            "keywords": [
                "mistral",
                "vibe",
                "mistral-vibe",
                "cli",
                "offline",
                "agent",
                "plugin",
            ],
            "homepage": "https://github.com/zwh42/oh-my-vibe-slim#readme",
            "repository": {
                "type": "git",
                "url": "git+https://github.com/zwh42/oh-my-vibe-slim.git",
            },
            "bugs": {
                "url": "https://github.com/zwh42/oh-my-vibe-slim/issues",
            },
            "license": "MIT",
            "engines": {"node": ">=18"},
            "os": ["darwin", "linux", "win32"],
            "cpu": ["x64", "arm64"],
            "bin": {
                "omv": "bin/omv.js",
                "oh-my-vibe-slim": "bin/omv.js",
            },
            "files": [
                "bin/omv.js",
                "native/",
                "README.md",
                "README.zh-CN.md",
                "INSTALL.md",
                "INSTALL.zh-CN.md",
                "CHANGELOG.md",
                "LICENSE",
                "GO-LICENSE.txt",
                "TOML-LICENSE.txt",
            ],
        }
        if args.registry:
            pkg_json["publishConfig"] = {"registry": args.registry}
        else:
            pkg_json["publishConfig"] = {"access": "public"}

        (stage / "package.json").write_text(
            json.dumps(pkg_json, indent=2) + "\n", encoding="utf-8"
        )

        # Smoke-test the Node launcher offline before packing.
        smoke = subprocess.run(
            ["node", str(launcher), "version"],
            check=True,
            capture_output=True,
            text=True,
        )
        if version not in smoke.stdout:
            raise RuntimeError(f"Unexpected launcher output: {smoke.stdout}")

        packed = subprocess.check_output(
            ["npm", "pack", "--pack-destination", str(out_dir)],
            cwd=stage,
            text=True,
        ).strip().splitlines()[-1]
        tgz = out_dir / packed
        digest = hashlib.sha256(tgz.read_bytes()).hexdigest()
        (out_dir / (tgz.name + ".sha256")).write_text(f"{digest}  {tgz.name}\n", encoding="ascii")
        print(f"Packed {tgz} ({digest})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
