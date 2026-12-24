# OMV 1.13.0 发布审核

2026-12-24。对照 [1.12.0 上次审核](vibe-review-1.12.0.md)。

## Documentation

核对[配置及优先级](https://docs.mistral.ai/vibe/code/cli/configuration)、[配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference)、[代理与工具权限](https://docs.mistral.ai/vibe/code/cli/agents)、[技能](https://docs.mistral.ai/vibe/code/cli/skills)、[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[钩子](https://docs.mistral.ai/vibe/code/cli/hooks)及[离线模型](https://docs.mistral.ai/vibe/code/cli/offline-models)。同时检查本机安装的 `vibe 3.2.7` 与 `vibe 3.2.9`（`mistralai-vibe-harness 0.1.53`）配置模型中的 `max_context_length`、`auto_compact_threshold`、`max_output_tokens`、`agent_max_output_tokens`、`enable_subagents`、`max_subagents` 与 `max_concurrent_subagents`。

## Source

Vibe stable [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) ([41cad90b80efbb33d2f6f6d23acca4cdef74d737](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737))

与 1.12.0 审核相比，稳定标签与默认分支 HEAD 未变，PyPI 仍为 `3.2.9`。本机实测核对了 [_hook_runner.py](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_runner.py)、[_foreign_hooks.py](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_foreign_hooks.py)、[_agents_md_hooks.py](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/vibe/app_server/_agents_md_hooks.py) 及 [session_values.py](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/session_api/session_values.py)：

- `pre_tool` 与 `post_tool` 直接命中 `run_typescript` 内的工具调用（如 `agents.spawn`），`hook_specific_output.tool_input` 可改写子代理收到的 `message`。
- 在 `3.2.7` 与 `3.2.9` CLI 上，`tools.agents.spawn` 均仅允许 `name`、`message`、`config_name` 三个字段，拒绝 `context`；`ForkedContext` 仅存于 Session API。
- `pre_tool` / `post_tool` payload 不含 `agent_name`，仅含 `session_id` 与 `parent_session_id`；`pre_agent` 含 `agent_name`。
- `post_tool` 返回 `decision: "deny"` 会替换 `content`、清空 `structured_content` 并发出 warning UI 通知；且 `builtin:agents_md` 永远在插件 `post_tool` 之后执行（`order = max(...) + 1`），插件无法拦截或截断子目录 `AGENTS.md` 懒加载。

## Changelog

重新核对[上游日志](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/CHANGELOG.md)和[发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9)。稳定版仍为 `3.2.9`，无新增破坏性变更或弃用。

## Impact

- `config.go` 提取 `auto_compact_threshold` 实际数值、`max_output_tokens`、`agent_max_output_tokens`、`max_subagents`、`max_concurrent_subagents` 及其环境变量覆写，弱模型和受限窗口继续严格按 Vibe 配置收紧预算、并发、提前压缩提醒与溢写阈值。
- Plugin Auto 新增第 5 个非严格钩子 `spawn-guard`（`pre_tool`, `match = "agents.spawn"`），只注入简短 `[OMV spawn contract]`，不强插 CLI 未开放的 `context` 字段；若显式传入 `forked` 且无 `[allow-fork]`，降级为 `fresh`。
- 新增只读 `omv handoff` 子命令与双重显式开启的私有溢写/纯 Go BM25 检索 `omv spill`（须同时设置 `0700` `OMV_MEMORY_DIR` 与 `OMV_SPILL=1`）。头尾预览基于脱敏后的 `cleanText` 生成，`scopeHash` 对路径做符号链接规范化。
- `doctor` 对大于 8192 字节的项目 `AGENTS.md` 给出只读提示。Skill-only 模式仍无钩子、无外部依赖，共用相同规则和预算。

## Verification

macOS arm64 完成以下全量验证：

- `gofmt`、`go vet`、`go test -race`：`core` 与 `with-packs` 两种构建全部通过；Python 策略单测 6/6 通过；`python3 scripts/vibe_versions.py --tag v1.13.0` 校验通过（`["3.2.7", "3.2.9"]`）。
- 离线发布包：`scripts/release.py`（`core` 与 `--with-packs`）生成全平台 `.zip`、Linux 静态 `.tar.gz` 与独立 `omv-linux-amd64` / `omv-linux-arm64`；校验两枚 Linux ELF 程序头均无 `PT_INTERP` / `PT_DYNAMIC`；两份 `.zip` 通过 macOS 断网沙箱 `tests/offline.py`（含 5 钩子断言、`spawn-guard`、私有检查点、静态模式、冲突保护与卸载清理）。
- 真实 Vibe CLI 回环集成矩阵（`tests/integration.py`）：`3.2.7` 核心 86/86、扩展 90/90；`3.2.9` 核心 86/86、扩展 90/90。全部涵盖 `spawn-guard` 改写 `run_typescript` 内 `agents.spawn`、`OMV_SPILL=1` 脱敏溢写、`omv spill search` BM25 检索、`omv handoff` 汇总、200K 单模型压力档位、受限 `omv-inspect`、停用/恢复/升级/卸载与 `skill-only` 独立入口。
- `omv probe --harness /Users/zhaowenhao/.local/bin/vibe --json`（Vibe `3.2.9`）：11/11 全部为 `pass`。
- 原生 Linux `amd64` 与 `arm64` 矩阵（含静态 ELF、离线包与双版本 Vibe CLI）由推送 `v1.13.0` 标签触发的 [CI 工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml) 在发布前强制复验；任一组合失败将阻止发布。

## Limitations

- `builtin:agents_md` 无法被插件禁用或截断；纯插件侧只能通过精简项目 `AGENTS.md` 缓解。
- Vibe 仍未向插件暴露 `pre_compaction` / `post_compaction` 钩子；自动压缩前后锚点依赖对话内 `OMV_NOTE:`、`omv handoff` 或可选 `OMV_MEMORY_DIR` 恢复。
- 每次 `OMV_SPILL=1` 触发 `post_tool` `replace` 时，Vibe 会显示一条 warning 通知，因此默认关闭。
- 真实模型对照评测尚未针对 `OMV_SPILL=1` 和 `spawn-guard` 的净 token 节省重跑。

## References

[逐项约束、版本与取舍](2026-12-24-references.md)

- [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim/tree/0ca01f2220915d67395327a9ea90cb33391577e3) 沿用 2026-12-23 基线，保留轻量单模型执行。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27) 沿用 2026-12-23 基线，分离路由、改动与验收。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/tree/b0b8412223a6e0bbe07806d626148884837b849f) 沿用 2026-12-23 基线，保留未核实状态与重试止损。
- [Oh My Pi](https://github.com/can1357/oh-my-pi/tree/81f4b5a834ee9fa9eb8c17b1489f5910d0c891f0) 本轮复查：吸收子代理上下文去噪、确定性交接与溢写回查思路；跳过 `snapcompact`、向量记忆与 `ovnfs`。
- [context-mode](https://github.com/mksglu/context-mode/tree/3c6aebe41a73ab8ac1ff52a69508e4b8f3b93ccd) 本轮复查：确认 **ELv2** 许可与 **Node.js `>=24.15.0` / `node:sqlite`** 依赖，绝不打包其源码或运行时；仅参考公开思路复用 Vibe 原生 `run_typescript` 并独立实现可选纯 Go BM25 溢写检索。
- [Kimi Code](https://github.com/MoonshotAI/kimi-code/tree/a757dd61f9415cb4e080fc8fdc2d6c432d9b1f60) 沿用 2026-12-23 基线，按会话和工作树隔离检查点与溢写作用域。
- [Superpowers](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) 沿用 2026-12-23 基线，保持最小复现和新鲜验证。
- [GSD Core](https://github.com/open-gsd/gsd-core/tree/55ff54ab0786e2e1d563a45d4b1233e5a840a3a0) 沿用 2026-12-23 基线，分离只读快照与显式写入。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack) 沿用 2026-12-23 基线，按意图单选工作流。
- [Matt Pocock 技能](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194) 沿用 2026-12-23 基线，不更新适配包。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) 沿用 2026-12-23 基线，维持单一规则来源。
