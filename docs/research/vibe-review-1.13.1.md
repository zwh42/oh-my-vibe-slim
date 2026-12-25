# OMV 1.13.1 发布审核

2026-12-25。对照 [1.13.0 上次审核](vibe-review-1.13.0.md)。本次为文档优化补丁版本，不改动运行时逻辑。

## Documentation

复核 [Mistral Vibe CLI 文档](https://docs.mistral.ai/vibe/code/cli/agents)（代理、工具权限、技能、插件、钩子与离线模型），与 1.13.0 审核结论一致，无新增集成变更。

## Source

Vibe stable [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) ([41cad90b80efbb33d2f6f6d23acca4cdef74d737](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737))

通过 `python3 scripts/vibe_versions.py` 核对 GitHub 最新发布与 PyPI，稳定版仍为 `3.2.9`，提交哈希 `41cad90b80efbb33d2f6f6d23acca4cdef74d737` 与 1.13.0 审核一致。

## Changelog

复核[上游日志](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/CHANGELOG.md)与[发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9)，稳定版仍为 `3.2.9`，无新增破坏性变更或弃用。

## Impact

- 仅优化 `README.md` 与 `README.zh-CN.md` 的结构、表格、折叠区块与 `shields.io` 徽章，保持原有 Banner、全部文档链接及致谢列表完整，同步更新 `plugin.json`、`CHANGELOG.md` 与 `.github/workflows/ci.yml` 发布说明。
- 无 Go 代码、钩子、技能或打包逻辑改动；所有运行时行为与 1.13.0 一致。

## Verification

macOS arm64 本地验证：

- `gofmt`、`go vet`、`go test -race`：`core` 与 `with-packs` 两种构建全部通过；Python 策略单测 6/6 通过；`python3 scripts/vibe_versions.py --tag v1.13.1` 校验通过（`["3.2.7", "3.2.9"]`）。
- 离线发布包：`scripts/release.py`（`core` 与 `--with-packs`）生成全平台 `.zip`、Linux 静态 `.tar.gz` 与独立 `omv-linux-amd64` / `omv-linux-arm64`；两份 `.zip` 通过 `tests/offline.py` 断网校验，`scripts/pypi_wheels.py` 生成 6 个平台 wheel 且 README 链接重写正常。
- 真实 Vibe CLI（`3.2.9`）回环集成测试 `tests/integration.py` 通过。
- 原生 Linux `amd64` 与 `arm64` 矩阵（含静态 ELF、离线包与 `3.2.7` / `3.2.9` 双版本 Vibe CLI）由推送 `v1.13.1` 标签触发的 [CI 工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml) 在发布前强制复验。

## Limitations

与 [1.13.0 审核](vibe-review-1.13.0.md#limitations)一致，无新增限制。

## References

沿用 [2026-12-24 参考项目基线](2026-12-24-references.md)：

- [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim/tree/0ca01f2220915d67395327a9ea90cb33391577e3) 本次参考其 README 信息架构、高亮列表与折叠分段风格，保留轻量单模型执行。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27) 沿用 2026-12-24 基线。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/tree/b0b8412223a6e0bbe07806d626148884837b849f) 沿用 2026-12-24 基线。
- [Oh My Pi](https://github.com/can1357/oh-my-pi/tree/81f4b5a834ee9fa9eb8c17b1489f5910d0c891f0) 沿用 2026-12-24 基线。
- [context-mode](https://github.com/mksglu/context-mode/tree/3c6aebe41a73ab8ac1ff52a69508e4b8f3b93ccd) 沿用 2026-12-24 基线（仅参考公开思路，不引入 ELv2 源码或 Node 运行时）。
- [Kimi Code](https://github.com/MoonshotAI/kimi-code/tree/a757dd61f9415cb4e080fc8fdc2d6c432d9b1f60) 沿用 2026-12-24 基线。
- [Superpowers](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) 沿用 2026-12-24 基线。
- [GSD Core](https://github.com/open-gsd/gsd-core/tree/55ff54ab0786e2e1d563a45d4b1233e5a840a3a0) 沿用 2026-12-24 基线。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack) 沿用 2026-12-24 基线。
- [Matt Pocock 技能](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194) 沿用 2026-12-24 基线。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) 沿用 2026-12-24 基线。
