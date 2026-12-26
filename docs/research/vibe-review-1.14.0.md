# OMV 1.14.0 发布审核

2026-12-26。对照 [1.13.1 上次审核](vibe-review-1.13.1.md) 与 [1.13.0 运行时审核](vibe-review-1.13.0.md)。

## Documentation

复核 [Mistral Vibe CLI 文档](https://docs.mistral.ai/vibe/code/cli/agents)（代理、工具权限、技能、插件、钩子与离线模型），与 1.13.0/1.13.1 审核一致，无新增集成变更或弃用。

## Source

Vibe stable [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) ([41cad90b80efbb33d2f6f6d23acca4cdef74d737](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737))

通过 `python3 scripts/vibe_versions.py` 核对 GitHub 最新发布与 PyPI，稳定版仍为 `3.2.9`，提交哈希 `41cad90b80efbb33d2f6f6d23acca4cdef74d737` 与 1.13.1 审核一致。

## Changelog

复核[上游日志](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/CHANGELOG.md)与[发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9)，稳定版仍为 `3.2.9`，无新增破坏性变更或弃用。

## Impact

- 新增纯 Go 只读模块 `watchdog.go`：发现项目本地 `.vibe/omv-watchdog.md` 或 `WATCHDOG.md`（仅普通文件、拒绝符号链接、默认脱敏并按 `clipHeadTail` 截断至 `<=1536` 字节，受 `--context-bytes` 进一步收紧）。
- `runtime.go`：`pre_agent` 仅在 `/omv:review`、`omv-inspect` 与 `omv:oracle` 轮次追加审查红线提示，日常编码轮次零额外字节；`pre_tool` `spawn-guard` 仅对 `config_name == "omv:oracle"` 注入 `<=3` 次只读工具调用预算、`[blocker]/[concern]/[nit]` 严重度与反噪声纪律以及脱敏截断的 `[OMV watchdog (...)]` 片段，不泄漏给 `omv:fixer` 或普通编码父会话。
- 更新 `oracle.toml`、`omv-inspect.toml`、`review/SKILL.md` 与 `deepwork/SKILL.md`（全部控制在原有 `TestFixedPromptSizes` 字节上限内，且 Plugin 与 Skill-only 共享同一套规则），落地 2–3 次读工具预算、反噪声铁律与 `[blocker]` 强制直接举证门禁。
- `doctor.go` 新增项目级 watchdog 清单体检（超过 8192 字节告警），并在过长 `AGENTS.md` 提示中引导将仅用于审查的规则迁至 `WATCHDOG.md` / `.vibe/omv-watchdog.md`。

## Verification

macOS arm64 本地全量验证：

- `gofmt`、`go vet`、`go test -race`：`core` 与 `with-packs` 两种构建全部通过（含 `watchdog_test.go` 与原有 `TestFixedPromptSizes` 提示字节门禁）；Python 策略单测 6/6 通过；`python3 scripts/vibe_versions.py --tag v1.14.0` 校验通过（`["3.2.7", "3.2.9"]`）。
- 离线发布包：`scripts/release.py`（`core` 与 `--with-packs`）生成全平台 `.zip`、Linux 静态 `.tar.gz` 与独立 `omv-linux-amd64` / `omv-linux-arm64`；校验两枚 Linux ELF 程序头均无 `PT_INTERP` / `PT_DYNAMIC`；两份 `.zip` 通过 macOS 断网沙箱 `tests/offline.py`，`scripts/pypi_wheels.py` 生成 6 个平台 wheel。
- 真实 Vibe CLI（`3.2.9`）回环集成测试 `tests/integration.py`（`core` 与 `with-packs`）全部通过，覆盖 `WATCHDOG.md` 仅注入 `omv:oracle` 简报、不泄漏给 `omv:fixer` 或普通编码父会话及 `doctor` 体检。
- 原生 Linux `amd64` 与 `arm64` 矩阵（含静态 ELF、离线包与 `3.2.7` / `3.2.9` 双版本 Vibe CLI）由推送 `v1.14.0` 标签触发的 [CI 工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml) 在发布前强制复验；任一组合失败将阻止发布。

## Limitations

- 与 [1.13.0 审核](vibe-review-1.13.0.md#limitations)一致：`builtin:agents_md` 与压缩钩子仍由宿主控制。
- 本次未引入后台常驻异步旁观或强制双模型 Advisor；多模型对照评测仍在真实模型评测计划中。

## References

[2026-12-26 上游深度调研与取舍](2026-12-26-references.md)

- [Oh My Pi](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.14) 深度复查 Advisor / Watchdog 机制：吸收上下文隔离的 `WATCHDOG.md`、2–3 次读工具预算、反噪声铁律与 `[blocker]`/`[concern]`/`[nit]` 举证门禁；跳过后台异步旁观与强制双模型。
- [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.10) 复核 `v3.0.10`：保持轻量单模型优先与按需委派；跳过终端分屏与后台对账循环。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27) 沿用 2026-12-24 基线。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/tree/b0b8412223a6e0bbe07806d626148884837b849f) 沿用 2026-12-24 基线。
- [context-mode](https://github.com/mksglu/context-mode/tree/3c6aebe41a73ab8ac1ff52a69508e4b8f3b93ccd) 沿用 2026-12-24 基线（仅参考公开思路，不引入 ELv2 源码或 Node 运行时）。
- [Kimi Code](https://github.com/MoonshotAI/kimi-code/tree/a757dd61f9415cb4e080fc8fdc2d6c432d9b1f60) 沿用 2026-12-24 基线。
- [Superpowers](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) 沿用 2026-12-24 基线。
- [GSD Core](https://github.com/open-gsd/gsd-core/tree/55ff54ab0786e2e1d563a45d4b1233e5a840a3a0) 沿用 2026-12-24 基线。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack) 沿用 2026-12-24 基线。
- [Matt Pocock 技能](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194) 沿用 2026-12-24 基线。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) 沿用 2026-12-24 基线。
