"""Resolve the Vibe CI matrix and check the maintainer's release review."""

import argparse
import json
import os
import re
import subprocess
from pathlib import Path
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[1]
VIBE = "https://github.com/mistralai/mistral-vibe"


def fetch(url):
    headers = {"User-Agent": "oh-my-vibe-slim"}
    token = os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN")
    if token and url.startswith("https://api.github.com/"):
        headers["Authorization"] = f"Bearer {token}"
    with urlopen(Request(url, headers=headers), timeout=30) as response:
        return json.load(response)


def versions(minimum, release, package):
    latest = package["info"]["version"]
    if (
        not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", latest)
        or release["draft"]
        or release["prerelease"]
        or release["tag_name"] != "v" + latest
        or package["info"]["yanked"]
    ):
        raise ValueError(
            f"Check upstream releases: GitHub {release['tag_name']}, PyPI {latest}"
        )
    if tuple(map(int, latest.split("."))) < tuple(map(int, minimum.split("."))):
        raise ValueError(
            f"Latest Vibe {latest} is below the supported minimum {minimum}"
        )
    return [minimum] if latest == minimum else [minimum, latest]


def tag_commit(tag):
    ref = f"refs/tags/{tag}"
    output = subprocess.check_output(
        ["git", "ls-remote", "--exit-code", VIBE + ".git", ref, ref + "^{}"], text=True
    )
    refs = {name: sha for sha, name in map(str.split, output.splitlines())}
    return refs.get(ref + "^{}", refs[ref])


def projects():
    section = (ROOT / "AGENTS.md").read_text().split("## Reference projects\n", 1)[1]
    section = section.split("\n## ", 1)[0]
    return re.findall(
        r"^\| \[[^\]]+\]\((https://github\.com/[^/\s]+/[^/)\s]+)", section, re.M
    )


def check_review(review, tag, commit):
    sections = re.split(r"^## (.+)$", review, flags=re.MULTILINE)
    body = dict(zip(sections[1::2], sections[2::2]))
    for name in (
        "Documentation",
        "Source",
        "Changelog",
        "Impact",
        "Verification",
        "Limitations",
        "References",
    ):
        if not body.get(name, "").strip():
            raise ValueError(f"Missing review section: {name}")
    if "https://docs.mistral.ai/vibe/code/cli/" not in body["Documentation"]:
        raise ValueError("Missing Vibe documentation links")
    stable = [
        line for line in body["Source"].splitlines() if line.startswith("Vibe stable ")
    ]
    if (
        len(stable) != 1
        or f"({VIBE}/releases/tag/{tag})" not in stable[0]
        or f"({VIBE}/tree/{commit})" not in stable[0]
    ):
        raise ValueError(
            f"Review the latest Vibe stable {tag} at {commit} before releasing"
        )
    for url in projects():
        if url + "/" not in body["References"]:
            raise ValueError(f"Missing project update or baseline link: {url}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", help="also check the review for this OMV release tag")
    args = parser.parse_args()
    minimum = re.search(
        r'^\s*minVibeVersion\s*=\s*"([0-9.]+)"', (ROOT / "main.go").read_text(), re.M
    )[1]
    matrix = versions(
        minimum,
        fetch("https://api.github.com/repos/mistralai/mistral-vibe/releases/latest"),
        fetch("https://pypi.org/pypi/mistral-vibe/json"),
    )
    if args.tag:
        version = json.loads((ROOT / "payload/plugins/omv/plugin.json").read_text())[
            "version"
        ]
        if args.tag != "v" + version:
            raise ValueError(f"Expected OMV tag v{version}")
        review = (ROOT / f"docs/research/vibe-review-{version}.md").read_text()
        tag = "v" + matrix[-1]
        check_review(review, tag, tag_commit(tag))
    print(json.dumps(matrix))


if __name__ == "__main__":
    main()
