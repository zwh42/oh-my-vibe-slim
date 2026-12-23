# OMV 1.10.0 发布前审核

2026-12-23。本次包含 1.9.2 草稿中的分发改动，公开升级基线为 [OMV v1.9.1](https://github.com/zwh42/oh-my-vibe-slim/releases/tag/v1.9.1)。

## Documentation

- [插件](https://docs.mistral.ai/vibe/code/cli/plugins)按作用域发现，项目需信任，同名项目可遮盖用户插件。插件命令带前缀。[技能](https://docs.mistral.ai/vibe/code/cli/skills)可在作用域内独立注册。快捷技能在插件外，验收须另查插件加载。
- [配置](https://docs.mistral.ai/vibe/code/cli/configuration)和[配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference)说明配置层级、技能过滤及插件开关。诊断以已保存决定为依据，不写入权限。额外目录、会话临时信任和管理员策略需在实际环境核对。
- [代理](https://docs.mistral.ai/vibe/code/cli/agents)的工具过滤和审批策略保持独立。斜杠命令不切换主代理、审批或子代理权限。[钩子](https://docs.mistral.ai/vibe/code/cli/hooks)的 pre_agent 和 post_tool 继续使用非严格模式，失败保留静态预算。
- [离线模型](https://docs.mistral.ai/vibe/code/cli/offline-models)涉及独立的推理和后台请求设置。安装器不配置服务。使用新会话验证插件，恢复会话仍可能沿用旧快照。

## Source

Vibe stable [v3.2.8](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.8) ([d2fb53228473fdce43f012b7ceb4a2249a4aa32d](https://github.com/mistralai/mistral-vibe/tree/d2fb53228473fdce43f012b7ceb4a2249a4aa32d))

已核对 [PyPI](https://pypi.org/project/mistral-vibe/3.2.8/) 与 GitHub。默认分支和 1.9.2 草稿审核指向同一提交，无额外未发布差异。复查 [1.9.1 审核基线 3.2.7 至 3.2.8](https://github.com/mistralai/mistral-vibe/compare/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b...d2fb53228473fdce43f012b7ceb4a2249a4aa32d)。直接从上游仓库检查以下路径。

- [插件目录](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/vibe/core/config/harness_files/_harness_manager.py)、[最近信任决定](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/vibe/core/trusted_folders.py)、[启停优先级](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/vibe/core/plugins/_enablement.py)、[配置层](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/vibe/core/config/default_orchestrator.py)和[项目覆盖测试](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/tests/app_server/test_local_plugins_resolution.py)。同层关闭优先。用户插件加载与项目信任分开判断。
- [技能投影测试](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/tests/app_server/test_skills_projection.py)区分根技能和插件命令。保留插件内五个技能，单独生成手动调用的根技能。用同一份模板渲染各档预算。
- 对比 [pre_agent 期间插入消息的测试](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/harness/core/src/tests/acceptance_scenarios/pre_agent_hook_steering.rs)与 [Rust 钩子处理](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/harness/core/src/core/turn/lifecycle_hooks.rs)，确认取消与追加消息处理有改动。预算仍只匹配本轮请求，未放宽 Swarm 首词规则。核对[异常配置迁移测试](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/tests/core/config/test_user_config_layer.py)，解析失败时不披露原始配置。

## Changelog

复查[更新日志](https://github.com/mistralai/mistral-vibe/blob/d2fb53228473fdce43f012b7ceb4a2249a4aa32d/CHANGELOG.md)及 [3.2.8 发行说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.8)。自托管账号查询、工具配置迁移和凭证存储错误得到修复。大于 8 MiB 的结果可能只传摘录，验收仍将截断证据列为未验证。摘要模型、登录、终端交互与可选遥测有更新。未发现本次所用插件、代理和钩子格式的弃用或破坏性变更。

## Impact

- `upgrade` 仅对明确的已有范围工作。预览与应用沿用同一安装逻辑，保留模式、窗口和适配包，拒绝降级和受管文件改动。新根目录由安装记录追踪，停用、恢复、事务回退和卸载一起覆盖。
- `/omv` 复用 `/omv:auto`。已有技能目录冲突或软链接时跳过，保留带前缀入口。两种入口都无需额外模型或外部技能。
- `doctor` 尝试 `vibe --version`，检查本地设置和项目权限并报告限制。用户和 Agent 指南要求区分文件完整性、插件发现和模型验证。
- 自定义宿主单独选择 TOML、JSON 或手动来源。保持 Vibe 钩子和会话索引，另定义 OMV 可选的 `omv_context` 字段。它只接受相同会话当轮的非负占用，不能放宽已知上限。自定义宿主不生成压缩阈值。
- 复查官方钩子、插件、技能、离线及配置文档和上游默认分支，仍为上述稳定版提交。实测重复调用 auto 后触发压缩，宿主可能只保留已加载提示并截掉 review 中部。提前放置只读约束、字节数及备用预算，在模拟模型端检查最终输入。

## Verification

- macOS ARM64 通过 gofmt、两版 go vet 与 go test -race、Python 发布策略测试。两版 ZIP 在禁止网络的沙箱中通过 tests/offline.py。
- 自定义宿主改动前，tests/upgrade.py 使用通过校验的 1.9.1 官方 ZIP 和改动前的 1.9.2 本地构建。两个来源 × 两个发行包 × 用户或项目 × 完整或仅插件 × 自动或静态 × 启用或停用后卸载，共 64 组。检查选项、重复预览、恢复及最终目录快照。
- macOS 上用真实 Vibe 3.2.7 和 3.2.8 配合回环模拟服务分别执行 tests/integration.py，每个版本核心版 78 项、扩展版 82 项。包含非信任项目中的用户插件、自定义模型、禁用和重新启用。另用隔离 HOME 和伪终端启动两个版本，确认 `/plugins` 中 omv 标为 global，`/omv` 菜单列出快捷技能与五个插件命令。
- 自定义宿主改动前，断网 QEMU Linux x86-64 和 AArch64 各用 1.9.1 原版程序安装到自定义 VIBE_HOME，从两种 1.10.0 tar 包的 install.sh 执行升级预览、写入、doctor、无变更预览、停用、启用、卸载及空目录检查。无 Vibe 时保留版本未验证警告。

- 追加自定义宿主支持后，macOS 重新通过两版 go vet、go test -race、六项 Python 测试和两版真实 Vibe 的 78/82 项集成检查。另用两版 OMV × 两版 Vibe 测试 `probe`，每组十项通过。一组通过重命名的转发脚本验证敏感环境变量隔离。空程序退出零仍返回 unverified。用最终 ZIP 在 macOS 断网沙箱复测两版离线安装（35、37 项）、官方 1.9.1 升级（各 16 组）以及打包后的钩子在 200k 窗口下接收 40%、50%、75%、归零四次事件。两版 Linux tar 包及内部校验和验证通过。
- `python3 scripts/vibe_versions.py --tag v1.10.0` 复核 GitHub 和 PyPI 一致，矩阵为 3.2.7 和 3.2.8。

## Limitations

- 私有自定义宿主及配置不可用。改名转发程序使用官方 CLI，仅用于验证启动契约。探测使用临时配置与本地回环，无法保证其他程序遵循这些配置。实际宿主仍须在目标机核实插件扫描、会话用量、权限、工具和压缩行为。
- 本机缺少原生 Linux 双架构运行器。QEMU 验证覆盖安装器。原生 Linux 的两个 Vibe 版本 × 两版 × 两架构完整矩阵须由 CI 通过，发布前再核对上游稳定版。检查结果见[发布工作流](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml)。
- 本地探测未执行实际模型推理，未验证真实离线模型质量。快捷技能独立于插件菜单开关。额外搜索路径、符号链接配置、会话覆盖和管理员策略仍可能改变结果。未验证外部发布渠道。

## References

[2026-12-23 逐项目比较与取舍](2026-12-23-references.md)

- [oh-my-opencode-slim v3.0.10](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.10)。同名快捷技能保留原文件，并验证升级、停用和卸载。模型回退交给 Vibe。
- [Oh My ClaudeCode v5.29.0](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0)。在验收时分开核对插件列表、命名空间命令和独立快捷技能。跳过额外常驻服务。
- [Oh My Codex v0.28.1](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.28.1)。采用分层反馈，单独说明未验证的会话。保留 Vibe 原生 pre_agent。
- [Oh My Pi v19.8.11](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.11)。复测新会话和恢复后的预算差异。跳过供应商缓存与重启参数注入。
- [Kimi Code CLI 2.10.2](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2)。通过真实 CLI 的技能调用和预算验证加载，单独报告静态检查。复查[分支差异](https://github.com/MoonshotAI/kimi-code/compare/a27b18226e68e83cb0c5ade200aac456bbd522ca...a777b31aeaa97dd1567b67a2d9c49933a9210a7f)，只借鉴往返验证。[后续索引测试](https://github.com/MoonshotAI/kimi-code/commit/8e2dbf26131440f470fcf19a3b59852756e7c045)不影响 OMV 对未知格式的处理。
- [Superpowers v7.1.0](https://github.com/obra/superpowers/releases/tag/v7.1.0)。升级保留已有选项，跳过重复访谈。要求重新预览并核对不再写入。
- [GSD Core v1.25.0](https://github.com/open-gsd/gsd-core/releases/tag/v1.25.0)。测试用户快捷技能冲突和事务回退。保留旧发行包作为回归基线。[分支变化](https://github.com/open-gsd/gsd-core/compare/30efc087c183b05171ae520dd0efc1b5cf5484f2...44f112d32f24c4ab16fc91ae7fdb1dd2a6128ac0)提示在写入前确定回退方案。
- [Cursor pstack](https://github.com/cursor/plugins/tree/48669ee2546d78385e7ef9373fa389050f03b910/pstack)。保留轻量回归用例，随包来源仍为 6e5454d。
- [Matt Pocock’s skills](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb)。使用公开命令验证升级后配置与卸载结果。保留现有适配。
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67)。用同一份 auto 模板生成快捷技能。无需扩展包或常驻路由。
