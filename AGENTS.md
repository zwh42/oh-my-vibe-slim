# Oh My Vibe Slim

## When the user asks you to install, upgrade, configure, disable, enable or remove OMV

Read [INSTALL.md](INSTALL.md) or [INSTALL.zh-CN.md](INSTALL.zh-CN.md) and conduct the short interview in the user's language. A standalone executable provides the same instructions with `guide en` or `guide zh-CN`.

For disable, enable or removal, confirm only the target if missing and follow the lifecycle instructions in the guide. Skip the installation interview and do not reinstall.

Identify the actual host first. Check its capabilities before recommending an installation mode. For a custom harness, ask only for missing information about the relevant plugin or skill directory, absolute config path or manual window, and effective token limits. Never request a config dump. Preserve the recorded harness source on upgrade. Follow the harness section of the guide and distinguish the optional isolated probe from testing the deployed session. Never substitute a different Vibe executable.

Use the target the user chose. The source checkout and extracted archive are usually different from the target project. Resolve missing choices with the user. For a managed upgrade use the **new** installer with `upgrade --dry-run --json` and the original explicit target. Never fall back to a fresh installation if the receipt is missing. For a fresh install preview with `install --dry-run --json` and an explicit target. Report the old and proposed versions, target, selected mode, retained settings and available entry points before writing. Apply the chosen options and run `doctor` against the same target. Follow the guide’s verification checklist and report local integrity, warnings, fresh-session plugin or standalone skill discovery and model testing separately. Never claim a running session loaded OMV based on the shortcut or file checks alone. Respect a preview-only request. Never request credentials or change unrelated Vibe settings.

For questions, review or development, opening this directory alone does not authorize an installation. These instructions belong in the distribution. Do not copy them into the user's project.

## Required architecture for the next release and later

Maintain two offline installation modes, **Plugin** and **Skill-only**. Keep the delivery mode separate from user or project scope and from automatic or static context budgeting. The existing `--plugin-only` option still requires plugins. Only offer installation paths actually supported by the supplied bundle.

1. **Detect before recommending.** Before writing, use local evidence from the actual host to check plugin loading, standalone skill discovery and invocation, hooks, live context usage and delegation separately. Report supported, unsupported and unverified capabilities with evidence. A version string, existing directory or failed probe alone cannot settle compatibility.
2. **Recommend and explain.** Prefer Plugin when plugin loading is confirmed. Recommend Skill-only when standalone skills work and plugins are unavailable or unverified. Skill-only must work with one model and no plugin, hook, external skill or subagent dependency. Use the host's actual invocation method. If neither route is confirmed, report the gap and ask for the smallest missing fact or check. Respect the user's choice and preview-only requests.
3. **Share workflows and context rules.** Use one maintained source for routing, planning, read-only review, authorized implementation, evidence checks, handoff and resume. Both modes must use the same effective window, manual caps, byte limits and pressure thresholds. Use current occupancy when available. Otherwise report usage as unknown, keep excerpts small and checkpoint at phase boundaries. Preserve the latest constraints and cancellations across compaction. Distinguish model guidance from controls enforced by the host.
4. **Preserve upgrades and verify both modes.** Retain the installed mode and user settings unless the user requests a change. Preview conflicts and explain trade-offs before switching. Never overwrite an existing skill or silently switch modes. Verify the selected entry point in a fresh session and report context behavior separately. Keep both installation guides and offline tests in sync, including a host with no plugin support and a session without usage data.

## Reference projects

For every OMV development update, check [Mistral Vibe CLI](https://github.com/mistralai/mistral-vibe/releases/latest) and revisit each project below. These checks are for maintainers in the source checkout. Installation and lifecycle operations stay offline.

| Project | What informed OMV and what to check |
| --- | --- |
| [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) | Lightweight roles, direct execution and delegation recovery |
| [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode) | Scope, baseline failures and per-item verification |
| [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex) | Focused interviews, handoffs and retry limits |
| [Oh My Pi](https://github.com/can1357/oh-my-pi) | Focused second opinions, review scope, diagnostic changes, subagent context isolation, spill/artifact recovery and compaction trade-offs (prefer native Vibe features; do not adopt raw transcript/bitmap forks or background daemons without measured offline single-model gains) |
| [context-mode](https://github.com/mksglu/context-mode) | Reference-only for output-filtering-in-code and indexed BM25 retrieval ideas. **Hard constraint**: ELv2 license and Node.js `>=24.15.0` / `node:sqlite` dependency — never vendor or bundle its source or runtime into OMV; keep OMV MIT and zero-dependency static Go, reuse Vibe's native `run_typescript`, and re-implement only minimal opt-in pure-Go capabilities independently |
| [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code) | Separate execution from acceptance, resume only unfinished work. Check the CLI release track |
| [Superpowers](https://github.com/obra/superpowers) | Reproduction, root causes and fresh verification |
| [GSD Core](https://github.com/open-gsd/gsd-core) | Pause, handoff and resume, continuing the original Get Shit Done project |
| [Cursor pstack](https://github.com/cursor/plugins/tree/main/pstack) | Optional adaptations for brief refinement, TDD and proof of results |
| [Matt Pocock’s skills](https://github.com/mattpocock/skills) | Optional adaptations for decision review, TDD and code review |
| [Ponytail](https://github.com/DietrichGebert/ponytail) | Optional adaptations for small solutions, diff review and repository audits |

Compare the last recorded revision with the latest relevant stable release and default branch. Read release notes, relevant diffs and tests. For unversioned projects, compare commits in the relevant paths. Distinguish shipped features from proposals and unreleased changes. Record dated links, changes or lack of changes, what OMV could borrow, and why to adopt, test, defer or skip it. Record inaccessible sources and the last known revision. Never infer no changes from missing evidence. For **Oh My Pi** and **context-mode**, explicitly verify license compatibility, runtime dependencies, overlap with Vibe's native `run_typescript` / `large_output`, and whether any borrowed idea preserves MIT licensing, offline static single-binary distribution, default-off privacy and single-model usability; never copy ELv2 code from `context-mode` or assume `agents.spawn` exposes `Session` API `forked` fields without probing the actual Vibe CLI.

Keep the comparison in `docs/research/` and summarize each project in the release review under `## References` with a direct link to its upstream release, commit or comparison. Keep both README acknowledgments and this list in sync. Prefer native Vibe features and test candidates against offline and single-model use. Update adapted files, pinned revisions, licenses and tests together only when deliberately adopting changes.

## Mandatory review before every OMV release

At the start of each update and again before tagging or publishing any release, including a patch or prerelease, run `python3 scripts/vibe_versions.py` from the checkout. Check GitHub’s latest stable Vibe release against [PyPI](https://pypi.org/project/mistral-vibe/). Resolve discrepancies before proceeding. Closely read all three upstream sources.

1. Read the current [Mistral Vibe CLI documentation](https://docs.mistral.ai/vibe/code/cli/agents) for each integration OMV uses. Recheck trust, precedence, agents, permissions, tools, skills, plugins, hooks, session handling, offline use and any newly affected features.
2. Fetch the [upstream source](https://github.com/mistralai/mistral-vibe). Compare the last reviewed upstream commit with the current stable tag and default branch. Inspect the relevant implementations and tests, including changes absent from release notes. If a prior review is missing, start from OMV's minimum supported Vibe tag.
3. Read the upstream changelog and [GitHub release notes](https://github.com/mistralai/mistral-vibe/releases) covering the range. Check breaking changes, deprecations, fixes and unreleased changes separately. If an upstream source is absent, record that fact and inspect the corresponding commit history.

Record the date, source links, exact revisions, findings, impact, mitigations, test evidence and remaining limitations in `docs/research/vibe-review-<OMV version>.md` with the exact headings used by the CI release check. Update affected code, tests, roadmap and both language guides. Public compatibility instructions should state only the minimum supported Vibe version and must not prescribe specific models.

Under `## Source`, include one line starting with `Vibe stable ` followed by Markdown links to the exact release (`.../releases/tag/vX.Y.Z`) and its commit (`.../tree/<full SHA>`). Run `python3 scripts/vibe_versions.py --tag v<OMV-version>` to check the review before tagging.

Adapt OMV to the latest stable Vibe. Run the real CLI integration suite on both the minimum and latest stable versions (once if identical) for both offline editions on Linux amd64 and arm64. Include reversible disable and clean removal. If the stable version changes, refresh the review and rerun the checks. Do not tag or publish until compatibility failures and other release blockers are resolved. If evidence is inaccessible, report the gap and hold the release. This requirement applies to OMV maintainers, not to users installing a release.

## Release triggers and distribution channels

Pushes to `main` and pull requests run verification only and never publish releases or packages. Automated publishing in `.github/workflows/ci.yml` runs **only** when a Git tag matching `v*` (e.g. `v1.9.1`) is pushed and all of the following conditions hold:

1. `payload/plugins/omv/plugin.json` has `"version": "<X.Y.Z>"` matching the pushed tag `v<X.Y.Z>`, and `CHANGELOG.md`, `README.md`, `README.zh-CN.md` and `.github/workflows/ci.yml` release notes are updated for that version.
2. `docs/research/vibe-review-<X.Y.Z>.md` exists with all required headings and passes `python3 scripts/vibe_versions.py --tag v<X.Y.Z>`, confirming the reviewed Vibe stable release still matches GitHub and PyPI.
3. Both `core` and `with-packs` builds pass `gofmt`, `go vet`, `go test -race`, native Linux `amd64` and `arm64` static ELF verification (`readelf -l`, no `INTERP`/`DYNAMIC`), `.tar.gz`/`.zip` offline sandbox tests and real Vibe CLI integration tests.

Once all gates pass, the `release` job and its independently retryable `pypi` job automatically publish to all channels:

- **GitHub Release**: attaches the verified cross-platform `.zip` bundles, static Linux `.tar.gz` offline bundles (baseline x86-64 and ARM64, zero glibc dependency, no `unzip` required), standalone `omv-linux-amd64` / `omv-linux-arm64` binaries, self-contained npm tarball (`oh-my-vibe-slim-<X.Y.Z>.tgz`) and all `.sha256` checksums.
- **GitHub Packages (npm)**: publishes `@zwh42/oh-my-vibe-slim` to `https://npm.pkg.github.com` using `GITHUB_TOKEN`.
- **Public npm (`npmjs.org`)**: publishes `oh-my-vibe-slim` to `https://registry.npmjs.org` via **tokenless OIDC Trusted Publishing** (`id-token: write`, `--provenance`, Node 24 / npm 11, bound to `zwh42/oh-my-vibe-slim` and `ci.yml`). No `NPM_TOKEN` secret is required once Trusted Publishing is bound.
- **PyPI (`pypi.org`)**: builds 6 platform-specific static binary wheels (`manylinux`/`musllinux` x86_64 & aarch64, macOS arm64 & x86_64, Windows amd64 & arm64) and publishes `oh-my-vibe-slim` via **tokenless PyPI OIDC Trusted Publishing** (`pypa/gh-action-pypi-publish@release/v1`, `id-token: write`, bound to `zwh42/oh-my-vibe-slim` and `ci.yml`).
- **Go Module Proxy (`proxy.golang.org` / `pkg.go.dev`)**: triggers `https://proxy.golang.org/github.com/zwh42/oh-my-vibe-slim/@v/<tag>.info` so `go install github.com/zwh42/oh-my-vibe-slim@latest` and `pkg.go.dev` index the release immediately.
