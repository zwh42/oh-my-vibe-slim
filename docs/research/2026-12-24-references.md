# 上游参考复查 · 2026-12-24

基线为 [2026-12-23 压缩恢复与路由复查](2026-12-23-memory.md)。本轮重点核对 `oh-my-pi`、`context-mode` 与 Mistral Vibe CLI `3.2.7`/`3.2.9` 的契约边界及许可/运行时约束。

| 项目 | 修订 | 核对结论 | OMV 1.13.0 取舍 |
| --- | --- | --- | --- |
| [Oh My Pi](https://github.com/can1357/oh-my-pi) | [81f4b5a](https://github.com/can1357/oh-my-pi/tree/81f4b5a834ee9fa9eb8c17b1489f5910d0c891f0) | 核对多策略压缩、子代理 `excludeAgentsMd`/隔离、溢写 `local://` 与 `history://`、以及 `context_notes` 思路。 | 吸收「精简子代理上下文」「确定性交接」和「溢写回查」概念；跳过 `snapcompact` 位图帧、常驻记忆库和 `ovnfs` 等重型运行时依赖。 |
| [context-mode](https://github.com/mksglu/context-mode) | [3c6aebe](https://github.com/mksglu/context-mode/tree/3c6aebe41a73ab8ac1ff52a69508e4b8f3b93ccd) | 核对许可证与依赖：**Elastic License 2.0 (ELv2)**，2.x 依赖 **Node.js `>=24.15.0`**（`node:sqlite` + FTS5），且与 Vibe 原生 `run_typescript` / `large_output` 重叠。 | **绝不打包/vendoring 其源码或运行时**。仅参考公开架构思路：复用 Vibe 原生 `run_typescript` 过滤输出，独立用纯 Go 实现双重显式开启的脱敏溢写与 BM25 检索（`omv spill`）。 |
| [Mistral Vibe](https://github.com/mistralai/mistral-vibe) | [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) · [41cad90](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737) | 本机实测 `3.2.7` 与 `3.2.9`（`harness 0.1.53`）：`pre_tool` 可拦截并改写 `run_typescript` 内的 `agents.spawn`；CLI `tools.agents.spawn` 仅允许 `name`、`message`、`config_name`（拒绝 `context`）；`post_tool` payload 无 `agent_name`；`builtin:agents_md` 排在插件 `post_tool` 之后（`order = max+1`）；`post_tool` `replace` 清空 `structured_content`。 | `spawn-guard` 不主动注入 `context`；`pre_agent` 记录 `session_id -> agent_name` 映射；溢写严格限定成功纯文本工具白名单并默认关闭；读取 Vibe 配置实际数值（`auto_compact_threshold`、`max_output_tokens`、`agent_max_output_tokens`、`max_concurrent_subagents`）。 |

其余 9 个参考项目沿用 [2026-12-23 基线](2026-12-23-memory.md)，本轮无新增采纳改动，未更换可选扩展包、固定来源或许可证。
