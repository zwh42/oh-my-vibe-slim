#!/usr/bin/env python3
"""Minimal offline-probe fixture. No plugin scanner, hooks, usage or workers."""

import json
import os
import sys
import tomllib
from pathlib import Path
from urllib.request import urlopen

if __name__ == "__main__":
    home = Path(os.environ["VIBE_HOME"])
    cfg = tomllib.loads((home / "config.toml").read_text())
    prompt = sys.argv[sys.argv.index("-p") + 1]
    name, _, task = prompt.partition(" ")
    if name == "/omv":
        text = (home / "skills/omv/SKILL.md").read_text()
        prompt = f'<skill_content name="omv">{text}</skill_content> {task}'
    url = cfg["providers"][0]["api_base"] + "/chat/completions"
    if not url.startswith("http://127.0.0.1:") or os.getenv("MISTRAL_API_KEY") != "local-fixture":
        raise SystemExit("Use only through the isolated probe")
    body = json.dumps({"model": "fixture", "messages": [{"role": "user", "content": prompt}]})
    with urlopen(url, body.encode(), timeout=4) as response:
        response.read()
