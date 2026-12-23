#!/usr/bin/env bash
# Exercise the release files on native GitHub Linux runners as the requesting user.
set -euo pipefail

case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported test architecture" >&2; exit 1 ;;
esac
test "$arch" = "$1"
case "$2" in
  core) flags=() ;;
  with-packs) flags=(--with-packs) ;;
  *) exit 1 ;;
esac

(cd dist && sha256sum -c -- *.sha256)
archives=(dist/*-offline.zip)
test "${#archives[@]}" -eq 1
archive=${archives[0]}
tarballs=(dist/*-linux*-offline.tar.gz)
test "${#tarballs[@]}" -eq 1
tarball=${tarballs[0]}
unzip -q "$archive" -d dist
tar_dir=$(mktemp -d)
trap 'rm -rf "$tar_dir"' EXIT
tar -xzf "$tarball" -C "$tar_dir"
tar_root="${tar_dir}/$(basename "${tarball%.tar.gz}")"
(cd "$tar_root" && sha256sum -c SHA256SUMS >/dev/null)
"$tar_root/install.sh" version
program="omv-linux-$arch"
exe="${archive%.zip}/bin/$program"
test -x "$exe"
cmp "$exe" "$tar_root/bin/$program"
if [[ "$2" == core ]]; then
  cmp "$exe" "dist/$program"
  # Downloaded files may have lost the executable bit.
  chmod u+x "dist/$program"
  exe="dist/$program"
fi
file "$exe"
headers=$(readelf -l "$exe")
if grep -Eq 'INTERP|DYNAMIC' <<< "$headers"; then
  echo "Expected a static Linux executable" >&2
  exit 1
fi
"$exe" version

# Create an empty network namespace, dropping privileges before running any
# repository code. The Vibe test below uses a separate loopback model fixture.
sudo /usr/bin/unshare --net --setgid "$(id -g)" --setuid "$(id -u)" \
  -- "$(command -v python)" tests/offline.py "$archive"
# Exercise a published pre-shortcut installation on both native architectures.
# Pin the archive bytes before using its executable in an isolated network.
if [[ "$2" == core ]]; then
  baseline=oh-my-vibe-slim-1.9.1-offline.zip
  digest=c878e1dc7f4f5cc4e89d1763e720a380fb57ac2ac29e928803b6db3c8949bca9
else
  baseline=oh-my-vibe-slim-1.9.1-with-packs-offline.zip
  digest=d7c7ded102b80d654ca35d7ac2af79f495a860e9bbfd0b2b1a701fc6aa5e7937
fi
curl --fail --silent --show-error --location --retry 3 --max-time 90 \
  "https://github.com/zwh42/oh-my-vibe-slim/releases/download/v1.9.1/$baseline" -o "$tar_dir/$baseline"
printf '%s  %s\n' "$digest" "$baseline" > "$tar_dir/$baseline.sha256"
sudo /usr/bin/unshare --net --setgid "$(id -g)" --setuid "$(id -u)" \
  -- "$(command -v python)" tests/upgrade.py "$tar_dir/$baseline" "$archive"

"$exe" detect --harness "$PWD/tests/skill_host.py" --json > "$tar_dir/skills.json"
python - "$tar_dir/skills.json" <<'PYTHON'
import json
import sys

with open(sys.argv[1]) as data:
    result = json.load(data)
assert result["recommendation"] == "skill-only", result
for key in ("plugin", "hooks", "live_usage", "delegation"):
    assert result["capabilities"][key]["status"] == "unverified", result
PYTHON

python -m pip install --disable-pip-version-check "mistral-vibe==${3:?expected Vibe version}"
vibe --version
"$exe" probe --harness "$(command -v vibe)" --json
python tests/integration.py "$exe" "${flags[@]}"
