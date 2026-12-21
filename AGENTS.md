# Oh My Vibe Slim

## When the user asks you to install, upgrade, configure, disable, enable or remove OMV

Read [INSTALL.md](INSTALL.md) or [INSTALL.zh-CN.md](INSTALL.zh-CN.md) and conduct the short interview in the user's language. A standalone executable provides the same instructions with `guide en` or `guide zh-CN`.

For disable, enable or removal, confirm only the target if missing and follow the lifecycle instructions in the guide. Skip the installation interview and do not reinstall.

Use the target the user chose. The source checkout and extracted archive are usually different from the target project. Resolve missing choices with the user. Preview using `install --dry-run --json` with an explicit target, apply the chosen options, then run `doctor` against that same target. Respect a preview-only request. Never request credentials or change unrelated Vibe settings.

For questions, review or development, opening this directory alone does not authorize an installation. These instructions belong in the distribution. Do not copy them into the user's project.

## Mandatory review before every OMV release

Before publishing any release, including a patch or prerelease, closely read all three upstream sources.

1. Read the current [Mistral Vibe CLI documentation](https://docs.mistral.ai/vibe/code/cli/agents) for each integration OMV uses. Recheck trust, precedence, agents, permissions, tools, skills, plugins, hooks, session handling, offline use and any newly affected features.
2. Fetch the [upstream source](https://github.com/mistralai/mistral-vibe). Compare the last reviewed upstream commit with the current stable tag and default branch. Inspect the relevant implementations and tests, including changes absent from release notes. If a prior review is missing, start from OMV's minimum supported Vibe tag.
3. Read the upstream changelog and [GitHub release notes](https://github.com/mistralai/mistral-vibe/releases) covering the range. Check breaking changes, deprecations, fixes and unreleased changes separately. If an upstream source is absent, record that fact and inspect the corresponding commit history.

Record the date, source links, exact revisions, findings, impact, mitigations, test evidence and remaining limitations in `docs/research/vibe-review-<OMV version>.md` with the exact headings used by the CI release check. Update affected code, tests, roadmap and both language guides. Public compatibility instructions should state only the minimum supported Vibe version and must not prescribe specific models.

Do not tag or publish until the review is recorded, release blockers are resolved, and checks cover the minimum supported CLI, both offline editions, reversible disable and clean removal. If evidence is inaccessible, report the gap and hold the release. This requirement applies to OMV maintainers, not to users installing a release.
