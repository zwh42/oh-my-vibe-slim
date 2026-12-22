# OMV 1.9.0 发布前审核

审核日期为 2026-12-22 UTC。最低支持 Mistral Vibe CLI 3.2.7。本版本聚焦离线单模型与中等上下文窗口体验优化：精简重构全部 9 份核心提示词、为子代理补齐只读 `grep`、强化 Vibe 配置上下文窗口提取与缺失询问、增加无状态 `post_tool` 客观异常护栏、升级 `omv clip --head-tail` 与新增 `omv diff-summary`，并补充静态链接 Linux `.tar.gz` 离线包与离线可用的 npm 打包脚本。

## Documentation

| 复读资料 | 影响 |
| --- | --- |
| [Configuration](https://docs.mistral.ai/vibe/code/cli/configuration) 与 [Configuration reference](https://docs.mistral.ai/vibe/code/cli/configuration-reference) | 复核 `max_context_length`、`auto_compact_threshold`、`enable_subagents` 及分层优先级（`config.d/*.toml` → 用户 `config.toml` → 项目 `.vibe/config.toml`）。项目安装允许在项目子目录读取所属 `.vibe/config.toml`，用户级安装仍严格忽略项目配置。 |
| [Hooks](https://docs.mistral.ai/vibe/code/cli/hooks) | 复核 `pre_agent` 与 `post_tool` 的 `hook_specific_output.additional_context` 行为。实测 Vibe 3.2.7 在 `post_tool` 返回 `additional_context` 时会将工具结构化结果序列化为文本并追加提示块；非严格钩子超时或失败不影响主流程。 |
| [Agents](https://docs.mistral.ai/vibe/code/cli/agents) 与 [Skills](https://docs.mistral.ai/vibe/code/cli/skills) | 为 `omv:fixer` 与 `omv:oracle` 增加只读 `grep`，不扩大写入或命令权限；核心提示词总字节减少约 21%。 |
| [Offline models](https://docs.mistral.ai/vibe/code/cli/offline-models) | 离线本地推理可能缺失流式 `contextUsage.totalTokens`，新增仅读文件大小的元数据兜底与本地压缩阈值建议；发布静态链接（`CGO_ENABLED=0`, `GOAMD64=v1`）Linux `.tar.gz` 离线包与内嵌二进制的 npm 打包方案，安装阶段均不联网。 |

## Source

Vibe stable [v3.2.7](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7) ([c3b1461b22133d2b6154b2ad0c54ca74c6c6320b](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b))。

通过 `python3 scripts/vibe_versions.py` 核对 GitHub 最新稳定版与 PyPI 均为 `3.2.7`，与 1.8.0 基线一致。另直接检查本机安装的 Vibe 3.2.7 源码：
- `vibe/core/config/models.py`：`max_context_length` 与 `auto_compact_threshold` 字段约束。
- `vibe/app_server/_target_hooks.py` 与 `mistralai_vibe_local_harness/vibe/_foreign_hooks.py`：`post_tool` 钩子在 `append` 模式下调用 `tool_result_text` 并将 `additional_context` 附加为文本块，不修改工具执行本身。

## Changelog

复核 [CHANGELOG](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/CHANGELOG.md#L8-L34) 与 [GitHub 发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)。较 1.8.0 审核无新增破坏性变更、弃用或未发布提交。

## Impact

1. 全部 9 份载荷提示词从 25,196 字节精简至 19,796 字节（-21.4%），保留全部只读、逐项验收、重复失败停损与显式 Swarm 契约；为 `omv:fixer` 与 `omv:oracle` 补充只读 `grep`。
2. `config.go`、`context.go`、`runtime.go` 支持读取 `enable_subagents`、按模型别名或名称查找窗口、兼容项目子目录；缺失窗口时，`omv setup` 与首轮 `pre_agent` 主动引导询问用户。
3. 自动模式新增无状态非严格 `post_tool` 钩子 `omv:tool-guard`（正常成功静默返回 `{}`，仅对非零 shell 退出、超时、截断、拒绝与编辑失败发出极短纠偏提示，不写日志、不回显正文）。
4. `omv clip` 新增 `--bytes` 与 `O(limit)` 流式 `--head-tail`；新增 `omv diff-summary`；新增 `scripts/eval_local.py` 本地模型评测脚本；`scripts/release.py` 增加静态链接基线 x86-64/ARM64 Linux `.tar.gz` 离线包，并新增 `scripts/npm_package.py`。

## Verification

- `gofmt -l *.go` 无差异；`go vet ./...` 通过；核心版与扩展版（`-tags packs`）`go test -race -count=1 -cover ./...` 均通过（语句覆盖率 87.3%）。
- 本机实装 `vibe 3.2.7` 运行 `tests/integration.py`（核心版与扩展版均通过），覆盖 `omv:tool-guard` 实时拦截失败命令、缺失 `max_context_length` 触发询问提示、受限代理 `omv-inspect`、显式 Swarm、压缩恢复与停用卸载。
- macOS 断网沙箱运行 `tests/offline.py`（核心版与扩展版）及 `tests/upgrade.py`（从旧版升级到 1.9.0 全 16 组矩阵），验证静态链接、`post_tool`、`clip --head-tail`、`diff-summary`、启停与无残留卸载。
- Linux 原生 amd64/arm64 静态链接（`readelf -l` 无 `INTERP`/`DYNAMIC`）、`.tar.gz` 校验、断网安装与真实 Vibe CLI 集成将在 GitHub Actions 发布流水线中完整运行。

## Limitations

- `omv:tool-guard` 只对客观异常信号发提示，不推断成功、不替调用方验收语义，也不拦截工具执行。
- 缺失上下文窗口时的运行时询问由 `pre_agent` 引导模型发起，依赖模型遵守；持久配置仍需写入 Vibe `config.toml` 或运行 `omv install --context`。
- 公开 npm 仓库（npmjs.org）发布需配置 `NPM_TOKEN` 或本地登录后推送；GitHub Packages（`@zwh42/oh-my-vibe-slim`）可由 GitHub Actions `GITHUB_TOKEN` 自动发布。

## References

延续 [2026-12-22 参考项目复查](2026-12-22-references.md)，本次发布核对基线未变更：

- [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.9)（分支 [2788e9b](https://github.com/alvinunreal/oh-my-opencode-slim/commit/2788e9b7f0584195d38100a397817ae1162dfcb6)）：强化单模型默认本地执行，减少不必要委派。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0)（分支 [6c8b573](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27)）：保留逐项验收与基线对照，避免持久化原始会话。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.27.6)（分支 [7715a53](https://github.com/Yeachan-Heo/oh-my-codex/tree/7715a53f844a8dd2fe3f9b777540cd89cfe7cc76)）：保持短访谈与两次等价失败停损。
- [Oh My Pi](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.9)（分支 [411bede](https://github.com/can1357/oh-my-pi/tree/411bede3499f8a7489fe8ee64a29dd2a473b1496)）：精简提示体积并优先突出工具失败与新增诊断。
- [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2)（分支 [29aa5a3](https://github.com/MoonshotAI/kimi-code/commit/29aa5a365cdee09a6516398da615a9dd1d59b193)）：执行与验收分离，超时保持未知副作用状态。
- [Superpowers](https://github.com/obra/superpowers/releases/tag/v7.1.0)（分支 [522986d](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195)）：简化小修路径并减少多余追问。
- [GSD Core](https://github.com/open-gsd/gsd-core/releases/tag/v1.25.0)（分支 [8360464](https://github.com/open-gsd/gsd-core/tree/83604648bcfb09ff7258d214ba37ced47e0df9)）：保持对话内短交接摘要与安全卸载。
- [Cursor pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack)：保留现有三项可选适配。
- [Matt Pocock’s skills](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb)：保留现有三项可选适配。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67)：保留现有三项可选适配。
