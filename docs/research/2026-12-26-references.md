# 上游参考复查 · 2026-12-26

基线为 [2026-12-24 参考复查](2026-12-24-references.md)。本轮深度调研 [Oh My Pi](https://github.com/can1357/oh-my-pi)（重点分析 Advisor / Watchdog 子系统源码、提示词与社区 Issue）及 [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim) 最新稳定版与社区口碑，并对照 Mistral Vibe CLI `3.2.9` 边界评估 OMV `1.14.0` 取舍。

| 项目 | 修订 | 核对结论 | OMV 1.14.0 取舍 |
| --- | --- | --- | --- |
| [Oh My Pi](https://github.com/can1357/oh-my-pi) | [v19.8.14](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.14) | 核对 `docs/advisor-watchdog.md`、`site/src/routes/docs/pages/advisor.mdx`、`packages/coding-agent/src/prompts/advisor/system.md` 与 advisor 高讨论 Issue（`#7130` 2–3 次工具预算、`#7226` 缓存浪费、`#9745`/`#10600` 异步过期建议竞态、`#12927` 无证据假阳性 blocker、`#17281` 429 重试风暴）。MIT 许可。 | **采纳 4 项零依赖精华**：(1) 项目级只读 `.vibe/omv-watchdog.md` / `WATCHDOG.md` 审查清单（日常编码零字节开销，仅在 review/oracle 注入脱敏截断片段）；(2) `oracle` 与 `review` 2–3 次只读工具调用预算；(3) 反噪声铁律（不复述已知报错、不越权干涉范围或未要求的向后兼容）；(4) `[blocker]`/`[concern]`/`[nit]` 三级严重度与 `blocker` 强制直接举证门禁。**跳过**：后台异步每轮旁观、中途打断、强制双模型、内置 LSP/DAP 与第三方 OAuth 封装。 |
| [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim) | [v3.0.10](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.10) | 复核 `v3.0.10` 发布与社区反馈（极简角色边界、`presets`、`foreground-fallback`、`Council` 与多路复用器分屏；以及简单任务编排税与 `#863`/`#1560` 后台状态对账风险）。MIT 许可。 | 保持 OMV 单模型本地优先与按需委派；跳过终端分屏接管、后台对账循环与厂商配额文案容灾；后续在真实模型评测中纳入类似 `orchestrator-direct-execution` 的零委派反例指标。 |
| [Mistral Vibe](https://github.com/mistralai/mistral-vibe) | [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) · [41cad90](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737) | 通过 `python3 scripts/vibe_versions.py` 核对 GitHub 与 PyPI，稳定版仍为 `3.2.9`。同步钩子（`pre_agent`、`pre_tool`）可精准区分 `omv:oracle` 与普通编码轮次，无需后台进程或额外 LLM 请求。 | 在 `pre_agent` 与 `spawn-guard` 中落地按需 watchdog 注入与 oracle 纪律契约，并通过真实 Vibe CLI 回环测试验证普通编码轮次零泄漏。 |

其余参考项目（`Oh My ClaudeCode`、`Oh My Codex`、`context-mode`、`Kimi Code`、`Superpowers`、`GSD Core`、`Cursor pstack`、`Matt Pocock’s skills`、`Ponytail`）沿用 [2026-12-24 基线](2026-12-24-references.md)，本轮未新增第三方代码、运行时依赖或扩展包改动。
