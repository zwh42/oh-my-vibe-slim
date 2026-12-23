"""Build the offline distribution. Developer tools: Go with vendored TOML and the Python standard library."""

import argparse
import gzip
import hashlib
import io
import json
import os
import subprocess
import tarfile
import tempfile
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument(
    "--with-packs",
    action="store_true",
    help="build the optional offline edition with companion packs",
)
with_packs = parser.parse_args().with_packs
root = Path(__file__).resolve().parents[1]
dist = root / "dist"
dist.mkdir(exist_ok=True)
version = json.loads((root / "payload/plugins/omv/plugin.json").read_text())["version"]
variant = "-with-packs" if with_packs else ""
name = f"oh-my-vibe-slim-{version}{variant}-offline"
archive = dist / (name + ".zip")
linux_name = f"oh-my-vibe-slim-{version}-linux{variant}-offline"
linux_archive = dist / (linux_name + ".tar.gz")

LINUX_INSTALL_SH = b"""#!/bin/sh
set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "$(uname -m)" in
  x86_64|amd64) BIN="$DIR/bin/omv-linux-amd64" ;;
  aarch64|arm64) BIN="$DIR/bin/omv-linux-arm64" ;;
  *) echo "Unsupported Linux architecture: $(uname -m)" >&2; exit 1 ;;
esac
if [ "$#" -eq 0 ]; then
  exec "$BIN" setup
fi
exec "$BIN" "$@"
"""


def sha(data):
    return hashlib.sha256(data).hexdigest()


def builds(folder):
    for system in ("darwin", "linux", "windows"):
        for arch in ("arm64", "amd64"):
            exe = f"omv-{system}-{arch}" + (".exe" if system == "windows" else "")
            print("Building", exe, flush=True)
            env = dict(
                os.environ,
                GOTOOLCHAIN="local",
                GOPROXY="off",
                GOSUMDB="off",
                GOOS=system,
                GOARCH=arch,
                GOAMD64="v1",
                CGO_ENABLED="0",
                GOWORK="off",
                GOFLAGS="",
            )
            subprocess.run(
                [
                    "go",
                    "build",
                    *(["-tags", "packs"] if with_packs else []),
                    "-trimpath",
                    "-buildvcs=false",
                    "-ldflags=-s -w",
                    "-o",
                    str(folder / exe),
                    ".",
                ],
                cwd=root,
                env=env,
                check=True,
            )
            yield "bin/" + exe, (folder / exe).read_bytes()


def add(z, path, data):
    info = ZipInfo(name + "/" + path, (2026, 1, 1, 0, 0, 0))
    info.create_system = 3
    info.external_attr = (0o100755 if path.startswith("bin/") else 0o100644) << 16
    z.writestr(info, data, compress_type=ZIP_DEFLATED, compresslevel=9)


def write_linux_tarball(folder, files):
    linux_files = {
        path: data
        for path, data in files.items()
        if not path.startswith("bin/") or path.startswith("bin/omv-linux-")
    }
    linux_files["install.sh"] = LINUX_INSTALL_SH
    sums = "".join(f"{sha(data)}  {path}\n" for path, data in sorted(linux_files.items()))
    linux_files["SHA256SUMS"] = sums.encode()
    staged = folder / linux_archive.name
    with staged.open("wb") as raw:
        with gzip.GzipFile(filename="", mode="wb", fileobj=raw, compresslevel=9, mtime=0) as gz:
            with tarfile.open(fileobj=gz, mode="w", format=tarfile.PAX_FORMAT) as tf:
                for path, data in sorted(linux_files.items()):
                    ti = tarfile.TarInfo(name=linux_name + "/" + path)
                    ti.size = len(data)
                    ti.mtime = 1767225600
                    ti.uid = 0
                    ti.gid = 0
                    ti.uname = ""
                    ti.gname = ""
                    ti.mode = 0o755 if (path.startswith("bin/") or path == "install.sh") else 0o644
                    tf.addfile(ti, io.BytesIO(data))
    staged.replace(linux_archive)
    checksum = f"{sha(linux_archive.read_bytes())}  {linux_archive.name}\n"
    (dist / (linux_archive.name + ".sha256")).write_text(checksum, encoding="ascii")
    print(checksum.strip())


with tempfile.TemporaryDirectory(dir=dist) as scratch:
    folder = Path(scratch)
    files = dict(builds(folder))
    files["TOML-LICENSE.txt"] = (root / "vendor/github.com/BurntSushi/toml/COPYING").read_bytes()
    for doc in (
        "docs/adaptive-context.md",
        "docs/skill_host.py",
        "docs/real_cases.py",
        "docs/evidence.md",
        "docs/brand/oh-my-vibe-slim.webp",
        "docs/brand/swift.webp",
        "AGENTS.md",
        "INSTALL.md",
        "INSTALL.zh-CN.md",
        "README.md",
        "README.zh-CN.md",
        "LICENSE",
        "GO-LICENSE.txt",
        "CHANGELOG.md",
    ):
        files[doc] = (root / doc).read_bytes()
    folders = [("payload", 10)]
    if with_packs:
        folders.append(("extras", 15))
    for folder_name, expected in folders:
        count = 0
        for path in sorted((root / folder_name).rglob("*")):
            if path.is_symlink():
                raise RuntimeError(f"symlink inside {folder_name}: {path}")
            if path.is_file() and not path.name.startswith("."):
                files[path.relative_to(root).as_posix()] = path.read_bytes()
                count += 1
        if count != expected:
            raise RuntimeError(f"unexpected release file count for {folder_name}: {count}")
    sums = "".join(f"{sha(data)}  {path}\n" for path, data in sorted(files.items()))
    staged = folder / archive.name
    with ZipFile(staged, "w") as z:
        for path, data in sorted(files.items()):
            add(z, path, data)
        add(z, "SHA256SUMS", sums.encode())
    with ZipFile(staged) as z:
        if z.testzip() is not None:
            raise RuntimeError("corrupt ZIP")
    staged.replace(archive)

    write_linux_tarball(folder, files)

checksum = f"{sha(archive.read_bytes())}  {archive.name}\n"
(dist / (archive.name + ".sha256")).write_text(checksum, encoding="ascii")
print(checksum.strip())

# The standalone Linux downloads are the exact core bytes checked inside the ZIP.
if not with_packs:
    for arch in ("amd64", "arm64"):
        program = dist / f"omv-linux-{arch}"
        data = files["bin/" + program.name]
        program.write_bytes(data)
        program.chmod(0o755)
        checksum = f"{sha(data)}  {program.name}\n"
        program.with_suffix(".sha256").write_text(checksum, encoding="ascii")
        print(checksum.strip())
