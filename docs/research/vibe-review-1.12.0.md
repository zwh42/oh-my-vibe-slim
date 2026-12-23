# OMV 1.12.0 发布审核

2026-12-23。对照 [1.11.0 上次审核](vibe-review-1.11.0.md)。

## Documentation

核对[配置及优先级](https://docs.mistral.ai/vibe/code/cli/configuration)、[配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference)、[代理与工具权限](https://docs.mistral.ai/vibe/code/cli/agents)、[技能](https://docs.mistral.ai/vibe/code/cli/skills)、[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[钩子](https://docs.mistral.ai/vibe/code/cli/hooks)及[离线模型](https://docs.mistral.ai/vibe/code/cli/offline-models)。项目可信状态、用户和项目配置覆盖、管理员策略以及工具过滤仍由宿主处理。单独检查技能调用、插件加载和工具许可。恢复时沿用宿主会话标识，并重新核对当前范围。离线安装及回环验收不依赖模型服务。

## Source

Vibe stable [v3.2.9](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9) ([41cad90b80efbb33d2f6f6d23acca4cdef74d737](https://github.com/mistralai/mistral-vibe/tree/41cad90b80efbb33d2f6f6d23acca4cdef74d737))

上次审核、稳定标签与默认分支 HEAD 为同一提交。[PyPI](https://pypi.org/project/mistral-vibe/3.2.9/) 一致。检查 [hook runner](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_runner.py) 和[事件转换](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_foreign_hooks.py) 中的 post_agent.response_text、pre_agent 注入与 post_llm 用量。对照[钩子生命周期](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/tests/lifecycle_hooks.rs)和[压缩场景](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/harness/core/src/tests/acceptance_scenarios/compaction/hook_context.rs)。压缩后的请求可能缺失钩子附加内容，保留对话内短交接与可选的外部检查点。

## Changelog

重新核对[上游日志](https://github.com/mistralai/mistral-vibe/blob/v3.2.9/CHANGELOG.md)和[发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.9)。上一轮已覆盖设备登录、后台服务、路径审批和长任务变化。本轮无新增发行、破坏性变更、弃用或默认分支差异。没有据此扩展权限。

## Impact

Plugin 自动预算新增非严格 post_agent 钩子。只有显式选择私有目录时才存储主代理的公开短交接，恢复的数据不能授予权限。原有 pre_agent 追加本轮路由，post_tool 和 post_llm 仍仅提示。独立技能不需要钩子。自建宿主可自行传入事实、撤销项和原子消息组，控制实际发给模型的内容。两种交付均不改写原生日志。

## Verification

macOS arm64 的 3.2.7 和 3.2.9 各运行核心与扩展版真实 CLI 回环集成，分别通过 82 和 86 项，包括独立技能、受限工具、显式 Swarm、压缩、停用、恢复及卸载。两版通过 Go vet、race、断网 ZIP 验收和 32 组原位升级组合。两套 Linux 包逐文件校验，核对两种架构的 ELF 程序头无 INTERP、DYNAMIC。另见[真实模型对照](2026-12-23-real-1.12.0.md)。

[原生 Linux 首轮验证记录](https://github.com/zwh42/oh-my-vibe-slim/actions/runs/51369036552)覆盖 amd64 和 arm64、两种发行包及两个 Vibe 版本。[发布工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml)在标签上复验，任一组合未通过均阻止发布。

## Limitations

真实模型实验使用隔离的本机 Vibe 与合成数据，未接入工作环境的私有宿主。无插件示例需要宿主选择事实并发送精简信息。模型可能漏写、误写交接，宿主必须独立检查证据。

## References

[逐项版本、比较与测试](2026-12-23-memory.md)

- [OpenCode Slim](https://github.com/alvinunreal/oh-my-opencode-slim/tree/0ca01f2220915d67395327a9ea90cb33391577e3) 保留本地单模型执行，不依赖供应商切换。
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27) 将路由、文件变化与外部验收分开计分。
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/tree/b0b8412223a6e0bbe07806d626148884837b849f) 保留未核实状态。跳过轮询服务。
- [Oh My Pi](https://github.com/can1357/oh-my-pi/tree/ea89b9131da94a20b76c08eb3583de9273c16e89) 保留宿主报告的占用量，不把本地删减视为服务器已释放空间。
- [Kimi Code](https://github.com/MoonshotAI/kimi-code/tree/a757dd61f9415cb4e080fc8fdc2d6c432d9b1f60) 按会话及工作树隔离，恢复时重新检查写入权限与技能入口。
- [Superpowers](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195) 保留最小复现和外部执行验收，跳过额外技能依赖。
- [GSD Core](https://github.com/open-gsd/gsd-core/tree/55ff54ab0786e2e1d563a45d4b1233e5a840a3a0) 分离无状态投影和显式保存，过期版本拒写。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack) 按本轮意图只给一条工作流，避免重复加载。
- [Matt Pocock 技能](https://github.com/mattpocock/skills/tree/688f28b1fffc493a91d0d92f4a41ec1a8a853194) 继续用公开命令验证，不更新适配包。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) 从共享模板派生独立入口，避免第二套工作流。
