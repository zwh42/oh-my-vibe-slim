# Changelog

## 1.2.0 · 2026-12-21

- Detect model windows from local Vibe settings. Use `install --context 256k` or set separate budgets for the coordinator, Fixer and Oracle.
- Scale read-only concurrency and handoffs across five tiers. Show effective budgets and the source in `doctor` and `install --dry-run`.
- Scope native compaction to eligible custom model aliases and preserve configured thresholds. Verify 256K and 128K models in the same real Vibe CLI session using a scripted local provider.
- Bundle the TOML parser and its license for offline builds and installation. Existing pack and model selections survive upgrades.

## 1.1.0 · 2026-12-21

- Combine OMV workflows with existing Vibe skills while retaining explicit invocation and the selected method.
- Enable nine namespaced companion skills from pstack, Matt Pocock and Ponytail with `install --with all`. No download is required. The default install remains unchanged.
- Preserve the selected packs across upgrades, list installed commands in `doctor` and remove packs with `install --with none`.
- Verify combined slash commands, name collisions and manual-only invocation with the real Vibe CLI.

## 1.0.0 · 2026-12-21

Initial release targeting Mistral Vibe CLI 3.2.7.

- Optional OMV coordinator, built-in Explore, scoped Fixer and read-only Oracle.
- Three workflows for planning, phased implementation and independent review.
- Standalone offline installers for macOS, Linux and Windows on arm64 and amd64, plus a transparent manual payload.
- Project and user installation, local integrity check, model selection, conflict protection and uninstall.
- Local integration fixture using the real CLI and scripted model responses.
