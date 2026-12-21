# Oh My Vibe Slim

## When the user asks you to install, upgrade, configure or remove OMV

Read [INSTALL.md](INSTALL.md) or [INSTALL.zh-CN.md](INSTALL.zh-CN.md) and conduct the short interview in the user's language. A standalone executable provides the same instructions with `guide en` or `guide zh-CN`.

Use the target the user chose. The source checkout and extracted archive are usually different from the target project. Resolve missing choices with the user. Preview using `install --dry-run --json` with an explicit target, apply the chosen options, then run `doctor` against that same target. Respect a preview-only request. Never request credentials or change unrelated Vibe settings.

For questions, review or development, opening this directory alone does not authorize an installation. These instructions belong in the distribution. Do not copy them into the user's project.
