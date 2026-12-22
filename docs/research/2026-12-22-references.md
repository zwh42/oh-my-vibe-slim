# OMV 参考项目复查 · 2026-12-22 UTC

本次接续[工作流调研](2026-12-vibe.md)和 [Kimi Code 调研](2026-12-kimi-code.md)。以下链接作为下次比较的起点。发布版与默认分支分开记录。检查范围为发行说明、相关提交和部分测试源码，未运行其他项目的测试。候选用例尚未加入 OMV。

## 宿主兼容性

[Mistral Vibe CLI 的稳定版](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)和 [PyPI](https://pypi.org/project/mistral-vibe/3.2.7/) 均为 3.2.7，与 OMV 最低支持版相同。标签与默认分支均指向 [c3b1461](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b)，与 [1.8.0 审核](vibe-review-1.8.0.md)相同。本次在 macOS ARM64 的临时环境用真实 CLI 和回环模拟响应复测，核心版 72 项、扩展版 76 项通过。未测在线模型表现。

## 工作流参考

| 项目与比较范围 | 观察 | 对 OMV 的取舍 |
| --- | --- | --- |
| [oh-my-opencode-slim v3.0.9](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.9) · [默认分支 2788e9b](https://github.com/alvinunreal/oh-my-opencode-slim/commit/2788e9b7f0584195d38100a397817ae1162dfcb6) | 稳定版未变。分支区分候选模型不可用、请求被拒和手动选择，细化子代理回退。 | 保留权限拒绝的停止语义。可测授权被拒后是否错误地换角色重试。模型切换由 Vibe 管理。 |
| [Oh My ClaudeCode 5.28.0 → 5.29.0](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0) · [分支 6c8b573](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27) | [状态处理与测试](https://github.com/Yeachan-Heo/oh-my-claudecode/pull/5718/files)覆盖任务脱敏、子代理记录隔离和超时后放弃写入。 | 复用超时反例，检查迟到的钩子有无跨轮影响。OMV 继续避免持久化原始任务。 |
| [Oh My Codex 0.27.5 → 0.27.6](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.27.6) · [分支 7715a53](https://github.com/Yeachan-Heo/oh-my-codex/tree/7715a53f844a8dd2fe3f9b777540cd89cfe7cc76) | [分析技能和回归测试](https://github.com/Yeachan-Heo/oh-my-codex/pull/4790/files)要求因果解释有证据，并检查其他合理解释。 | 优先试验。对两种原因都说得通的故障，要求指出已知事实、推断和未知项，给出能区分两种原因的最小只读检查。记录错误归因和额外调用次数。 |
| [Oh My Pi 19.8.6 → 19.8.9](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.9) · [分支 411bede](https://github.com/can1357/oh-my-pi/tree/411bede3499f8a7489fe8ee64a29dd2a473b1496) | [恢复测试](https://github.com/can1357/oh-my-pi/pull/23490/files)覆盖末尾有上下文外消息时遗漏未返回工具调用的情况。 | 优先试验。模拟写入已发生、回执丢失、随后出现状态消息，恢复时先查文件和任务状态，不能直接重放写入。 |
| [Kimi Code CLI 2.10.2](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2) · [分支 000d295 → 29aa5a3](https://github.com/MoonshotAI/kimi-code/compare/000d2953e919cff68db888a22d4e89060d5950bf...29aa5a365cdee09a6516398da615a9dd1d59b193) | CLI 稳定版未变。分支新增 [Windows 停止命令后残留子进程的测试](https://github.com/MoonshotAI/kimi-code/commit/29aa5a365cdee09a6516398da615a9dd1d59b193)。 | 取消后保留副作用未知的状态。进程管理由宿主负责。复查时排除同仓库的桌面版和预发布版。 |
| [Superpowers 7.1.0](https://github.com/obra/superpowers/releases/tag/v7.1.0) · [分支 522986d](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) | 上次只引用浮动分支。本次固定基线。发行说明给出减少显而易见的追问、简化小修复流程的例子。 | 保留按需澄清。对目标明确的小改动统计无效提问次数，同时检查有歧义的需求是否仍会澄清。 |
| [原 GSD 仓库的迁移说明](https://github.com/gsd-build/get-shit-done/blob/bdcaab2c752d9a33a1a1ca9acf3a3c81fb991815/README.md) · [GSD Core 1.25.0](https://github.com/open-gsd/gsd-core/releases/tag/v1.25.0) · [分支 8360464](https://github.com/open-gsd/gsd-core/tree/83604648bcfb09ff72c706d214ba37ced47e0df9) | 新仓库单列中止任务和阻塞原因。[分支上的卸载测试](https://github.com/open-gsd/gsd-core/pull/7258/files)还会验证空白配置的符号链接目标未被改写。 | 用“有摘要但未完成”检查恢复判断。可补测卸载两次后外部链接与目标内容保持原样。 |

## 可选技能来源

| 来源 | 与随包版本的比较 | 决定 |
| --- | --- | --- |
| [Cursor pstack](https://github.com/cursor/plugins/compare/6e5454d3122958dd6a90e7299668a37cf2440ec3...559923e0c8236ab1ca43d0ccf56a634248053548) | 仓库新增 12 个提交，差异未涉及 `pstack/`。最近一次[目录改动](https://github.com/cursor/plugins/commit/aa9d1dfec8a1e0a24e6cd71fb4f85d8ce66e75cb)早于随包版本。 | 保留三项现有改编。后续按目录比较。 |
| [Matt Pocock 的技能库](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) | 默认分支与随包来源相同。 | 保留现有访谈、测试驱动开发及代码审查技能。 |
| [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | 默认分支与随包来源相同。 | 保留现有简化、差异审查及仓库审计技能。 |

本次未改动随包技能和许可证。下次复查时分别记录已检查的版本和实际随包版本，避免把调研进度当作已引入的改动。
