# OMV 1.9.1 发布前审核

审核日期为 2026-12-22 UTC。最低支持 Mistral Vibe CLI 3.2.7。本补丁版本打通无 token 的 GitHub Actions OIDC Trusted Publishing（`--provenance`）自动发布 `oh-my-vibe-slim` 到 npmjs.org，并在 `AGENTS.md` 中明确记录发布触发条件与多渠道分发策略。核心插件与运行时逻辑较 1.9.0 无破坏性变化。

## Documentation

| 复读资料 | 影响 |
| --- | --- |
| [Configuration](https://docs.mistral.ai/vibe/code/cli/configuration) 与 [Agents](https://docs.mistral.ai/vibe/code/cli/agents) | 较 1.9.0 审核无变化；继续支持 `max_context_length` 提取与缺失询问，最低支持 Vibe CLI 3.2.7。 |
| [Hooks](https://docs.mistral.ai/vibe/code/cli/hooks) 与 [Offline models](https://docs.mistral.ai/vibe/code/cli/offline-models) | 保持 `pre_agent` 与无状态 `post_tool` 非严格钩子及静态链接 Linux `.tar.gz`/`.zip`/npm 离线分发。 |

## Source

Vibe stable [v3.2.7](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7) ([c3b1461b22133d2b6154b2ad0c54ca74c6c6320b](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b))。

通过 `python3 scripts/vibe_versions.py --tag v1.9.1` 复核 GitHub 最新稳定版与 PyPI 均为 `3.2.7`，与 1.9.0 基线一致，无上游新增提交。

## Changelog

复核 [CHANGELOG](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/CHANGELOG.md#L8-L34) 与 [GitHub 发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)，无新增变更。

## Impact

1. `.github/workflows/ci.yml` 的 `release` 任务启用 `id-token: write` 与 Node 24（npm 11），无需 `NPM_TOKEN` Secret 即可通过 OIDC Trusted Publishing + `--provenance` 将 `oh-my-vibe-slim` 发布到 npmjs.org。
2. `AGENTS.md` 新增 `## Release triggers and distribution channels`，固化 `main` 仅校验、`v*` 标签触发多渠道自动发布的条件。
3. 同步更新 `plugin.json`、`CHANGELOG.md`、`README.md`、`README.zh-CN.md` 版本号为 `1.9.1`。

## Verification

- 本地运行 `python3 scripts/vibe_versions.py --tag v1.9.1`、`gofmt -l *.go`、`go vet ./...` 及核心/扩展两版 `go test -race -count=1 ./...` 均通过。
- GitHub Actions 流水线在原生 Linux `amd64` 和 `arm64` 上对 `core` 和 `with-packs` 两版执行静态链接验证、`.tar.gz`/`.zip` 离线安装与真实 Vibe 3.2.7 集成测试，并端到端验证 GitHub Release、GitHub Packages 与 npmjs.org OIDC 自动发布。

## Limitations

- 与 1.9.0 一致；OIDC Trusted Publishing 依赖 npmjs.org 上绑定的 `zwh42/oh-my-vibe-slim` + `ci.yml` 信任关系。

## References

沿用 [2026-12-22 参考项目复查](2026-12-22-references.md) 与 [1.9.0 审核](vibe-review-1.9.0.md)，本次补丁未变更上游参考基线：

- [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.9)（[2788e9b](https://github.com/alvinunreal/oh-my-opencode-slim/commit/2788e9b7f0584195d38100a397817ae1162dfcb6)）
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0)（[6c8b573](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27)）
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.27.6)（[7715a53](https://github.com/Yeachan-Heo/oh-my-codex/tree/7715a53f844a8dd2fe3f9b777540cd89cfe7cc76)）
- [Oh My Pi](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.9)（[411bede](https://github.com/can1357/oh-my-pi/tree/411bede3499f8a7489fe8ee64a29dd2a473b1496)）
- [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2)（[29aa5a3](https://github.com/MoonshotAI/kimi-code/commit/29aa5a365cdee09a6516398da615a9dd1d59b193)）
- [Superpowers](https://github.com/obra/superpowers/releases/tag/v7.1.0)（[522986d](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195)）
- [GSD Core](https://github.com/open-gsd/gsd-core/releases/tag/v1.25.0)（[8360464](https://github.com/open-gsd/gsd-core/tree/83604648bcfb09ff7258d214ba37ced47e0df9)）
- [Cursor pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack)
- [Matt Pocock’s skills](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb)
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67)
