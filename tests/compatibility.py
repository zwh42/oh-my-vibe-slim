"""Coexistence checks driven by Vibe's actual slash-command resolver."""

import json
import re

PROMPT_MARKER = "OMV_COMPAT_FIXTURE"
MANUAL_ONLY = "omv:pstack-tdd"


def exercise(home, project, manage, invoke, check, with_packs):
    # Stand-ins have deliberately distinct content. No user directories are read.
    pstack = home / ".vibe/plugins/pstack"
    superpowers = home / ".vibe/plugins/superpowers"
    paths = {
        "auto": project / ".vibe/skills/auto",
        "pstack:poteto-mode": pstack / "skills/poteto-mode",
        "grill-me": home / ".agents/skills/grill-me",
        "superpowers:test-driven-development": superpowers / "skills/test-driven-development",
        "superpowers:brainstorming": superpowers / "skills/brainstorming",
        "tdd": home / ".agents/skills/tdd",
        "pstack-tdd": home / ".vibe/skills/pstack-tdd",
        "pstack:tdd": pstack / "skills/tdd",
        "ponytail": project / ".agents/skills/ponytail",
        "review": project / ".vibe/skills/review",
    }
    fixtures = {}
    for name, directory in paths.items():
        directory.mkdir(parents=True)
        file = directory / "SKILL.md"
        fixtures[file] = (
            f"---\nname: {name.split(':')[-1]}\ndescription: Test {name}\n"
            f"disable-model-invocation: true\n---\n\nEXTERNAL({name})\n"
        )
    for plugin in (pstack, superpowers):
        fixtures[plugin / "plugin.json"] = json.dumps(
            {"$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json", "name": plugin.name}
        )
    for path, text in fixtures.items():
        path.write_text(text)

    if with_packs:
        manage("install", "--with", "all")
    manage("doctor")
    skills = project / ".vibe/plugins/omv/skills"
    legacy = ["tdd", "pstack-tdd", "pstack:tdd", "ponytail", "review"]
    groups = [
        ["omv:deepwork", "omv:pstack-tdd", "omv:matt-tdd", "omv:ponytail", *legacy],
        ["omv:plan", "omv:pstack-sharpen", "omv:matt-grilling", "omv:ponytail-audit"],
        ["omv:review", "omv:pstack-prove", "omv:matt-code-review", "omv:ponytail-review"],
    ]
    if with_packs:
        groups.append(["omv:auto", "omv:matt-grilling", "pstack:poteto-mode"])
    else:
        groups = [["omv:deepwork", *legacy], ["omv:plan", "tdd"], ["omv:review", "review"]]
    groups += [
        ["omv:auto", "pstack:poteto-mode", "superpowers:test-driven-development"],
        ["grill-me", "omv:auto"],
        ["omv:auto", "superpowers:brainstorming"],
        ["omv:auto", "omv:review"],
    ]
    for names in groups:
        prompt = " ".join("/" + name for name in names) + " " + PROMPT_MARKER
        calls = invoke(prompt, "--agent", "default") if "omv:auto" in names else invoke(prompt)
        user = next(m["content"] for m in calls[0] if m["role"] == "user")
        included = re.findall(r'<skill_content name="([^"]+)"', user)
        check(included == names, f"explicit skill composition {names[0]} (loaded {included})")
        if "omv:auto" in names:
            check(
                "OMV turn budget (" in user and "EXTERNAL(auto)" not in user,
                "namespaced auto keeps its budget without activating the unrelated /auto",
            )
        for name in names:
            if name in paths:
                marker = f"EXTERNAL({name})"
            else:
                skill = skills / name.split(":")[1] / "SKILL.md"
                marker = skill.read_text().split("\n---\n", 1)[1].strip()[:65]
            if marker not in user:
                raise RuntimeError(f"Wrong body for {name}")
        if not with_packs:
            check(
                "OMV turn budget (" in user and not (skills / "matt-tdd").exists(),
                "standalone OMV composes with an explicit external skill without adapters",
            )
            continue
        results = [m["content"] for m in calls[-1] if m["role"] == "tool"]
        check(
            len(results) == 1
            and "not available" in results[0]
            and MANUAL_ONLY not in str(calls[0][0]["content"]),
            "manual-only skill is hidden from autonomous tool calls",
        )

    if with_packs:
        manage("install", "--with", "none")
        check(
            not (skills / "matt-tdd").exists() and (skills / "deepwork").exists(),
            "pack removal kept core skills",
        )
    manage("uninstall")
    check(
        all(p.read_text() == s for p, s in fixtures.items()),
        "foreign plugins and user/project skills unchanged",
    )
