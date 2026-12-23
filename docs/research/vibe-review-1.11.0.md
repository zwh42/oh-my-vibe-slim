# OMV 1.11.0 发布审核

2026-12-23，基线为 [1.10.0](vibe-review-1.10.0.md)。

## Documentation

- [技能](https://docs.mistral.ai/vibe/code/cli/skills)与[插件](https://docs.mistral.ai/vibe/code/cli/plugins)分开加载。项目技能和插件受信任目录约束，用户级技能可独立生效。项目覆盖、技能过滤与插件开关均会影响入口。独立技能去掉仅手动调用的 Vibe 字段，插件保留显式命令。安装器不更改已有信任和策略。
- [代理](https://docs.mistral.ai/vibe/code/cli/agents)受工具与委派策略限制。按[钩子契约](https://docs.mistral.ai/vibe/code/cli/hooks)在 pre_agent 追加预算，post_tool 追加证据或长度警告，post_llm 只返回 UI 消息。三者均非严格。钩子不替换工具结果、不拒绝模型响应，不增加重试。
- [配置优先级](https://docs.mistral.ai/vibe/code/cli/configuration)、[配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference)与[离线模型](https://docs.mistral.ai/vibe/code/cli/offline-models)。项目覆盖、管理员限制和同名模型可能改变结果。原生压缩由 Vibe 负责，插件不计入累计费用。仅对明确选择的可信 CLI 在隔离 HOME 内配置回环模型。

## Source

Vibe stable [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) ([41cad90b80efbb33d2f6f6d23acca4cdef74d737](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737))

首次检查 GitHub 已更新但 PyPI 仍返回 3.2.8。随后核对 [PyPI 3.2.9](https://pypi.org/project/mistral-vibe/3.2.9/)、该版 JSON、macOS arm64 Wheel 的 SHA-256 和实际 CLI 版本。再次运行版本脚本得到 3.2.7 和 3.2.9。默认分支与稳定标签相同。

- [3.2.8 至 3.2.9 提交差异](https://github.com/mistralai/mistral-vibe/compare/d2fb53228473fdce43f012b7ceb4a2249a4aa32d...41cad90b80efbb33d2f6f6d23acca4cdef74d737)。对照[插件控制](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/vibe/app_server/_plugins.py)、[插件测试](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/tests/app_server/test_host_local_plugins.py)、[技能列表测试](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/tests/app_server/test_host_skills_list.py)。精简宿主会隐藏部分内置帮助，不能从帮助条目推断第三方插件能力。
- [子代理工具实现和测试](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/core/features/subagents/tools.rs)增加深度和并发限制提示。实际执行权限单独核对。对照[钩子事件](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_runner.py)、[响应转换](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_foreign_hooks.py)与[恢复测试](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/tests/lifecycle_hooks.rs)。post_llm 的 usage 是单次候选响应，使用 input_tokens，不能作为持续的精确占用。post_tool 失败状态包含 failure。
- [压缩上下文](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/core/features/compaction/context.rs)保留近期用户消息受剩余空间限制。[压缩测试](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/tests/compaction_and_reconfiguration.rs)涉及固定输入超预算与进行中的轮次。只在自定义宿主明确传入分组时返回历史选择，不编辑 Vibe 的会话或索引。

## Changelog

核对[上游日志](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/CHANGELOG.md)和[发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9)。新增设备登录选项，Unix 后台服务可在无头运行成功后继续存活。改进敏感路径与通配符审批、长任务目标、共享技能界面和动画图输入。测试宿主未启动模型控制的后台服务。工具受阻时保留未验证状态。未见本轮所用插件、技能、钩子契约弃用或破坏性更改。默认分支无额外未发布差异。

## Impact

安装 Agent 先核对宿主证据。Plugin 与 Skill-only 共享自动路由、计划、只读审查、实现与验收。静态预算独立。旧记录按 Plugin 处理。切换只移动已验证的受管根目录，冲突时保留原文件。未接入宿主协议时用聊天交接。自定义宿主可自行保管增量检查点并选择最近历史，受保护组超过容量时报错，不自动删除。

## Verification

macOS arm64 运行两版 go vet 和 go test -race、6 项 Python 单测。核心与扩展 ZIP 的断网沙箱测试分别通过 40 和 42 项，分别从按 CI 固定校验和验证的官方 1.9.1 ZIP 和本地 1.10.0 ZIP 升级。两个来源、两种发行包各通过 16 组升级及清理，合计 64 组。Go 测试覆盖交付切换逐次回滚、冲突、未知占用、跨会话与工作树以及裁剪边界。使用真实 Vibe 3.2.7 和 3.2.9 配合临时目录与模拟模型，核心各 81 项，扩展各 85 项，含禁用、恢复、卸载、技能独立调用和压缩后取消约束。检测命令对 3.2.9 推荐 Plugin，对只有独立技能的测试宿主推荐 Skill-only。两者均未把关闭的委派判为宿主不支持。四个发行包内外校验和均通过。中文向导对无插件测试宿主推荐独立技能，预览目标保持空目录。使用最终两版 ZIP 内的 macOS arm64 程序对两个 Vibe 版本重跑 probe，每组通过 11 项。

原生 Linux amd64 和 arm64 的验收记录见[对应版本的工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml?query=branch%3Av1.11.0)。两种发行包分别检查静态 ELF、断网安装、升级和两个 Vibe 版本的真实 CLI。

## Limitations

本机测试没有使用用户真实模型或私有宿主。模拟请求证明提示到达，不能证明模型一定执行。post_llm 提示可能因索引更新延迟重复。上下文筛选依赖可信宿主的 token 计数、覆盖标记及检查点，未提供原生压缩替换或独立会话存储。

## References

[逐项比较、证据及取舍](2026-12-23-delivery.md)

- [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.10) 保留同名技能。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0) 分离发现和调用证据。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.28.2) 单独报告尚未核实的指令覆盖和加载状态。
- [Oh My Pi](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.11) 保护近期消息和必要工具结果。
- [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.11.0) 保留最新请求与撤销操作。
- [Superpowers](https://github.com/obra/superpowers/releases/tag/v7.1.0) 先复现再修复和复验。
- [GSD Core](https://github.com/open-gsd/gsd-core/compare/44f112d32f24c4ab16fc91ae7fdb1dd2a6128ac0...21010fffd90af86cef9c37271c2ab95955ecf7b8) 按工作树隔离检查点。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack) 参考 poteto-mode 的任务分类。
- [Matt Pocock 技能](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) 以公开入口验证行为。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) 保留一个工作流来源。
