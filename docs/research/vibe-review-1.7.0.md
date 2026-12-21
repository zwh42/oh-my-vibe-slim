# OMV 1.7.0 发布前审核

审核日期为 2026-12-21。本次建立后续发布的上游对照基线。最低支持 Mistral Vibe CLI 3.2.7。

## Documentation

| 官方文档 | 对 OMV 的约束 |
| --- | --- |
| [代理](https://docs.mistral.ai/vibe/code/cli/agents)与[权限](https://docs.mistral.ai/vibe/code/safety-approvals-permissions) | 子代理不能扩大父权限，只能用获准的内置工具。结果以文字返回，提问经父代理转达。停下不代表写入回滚。禁用文件编辑仍可能经 shell 写入。 |
| [配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference)与[管理员策略](https://docs.mistral.ai/vibe/code/cli/admin-config) | 宿主可禁止委派、限制并发和存活代理数，超限时可能关闭等待最久的代理。OMV 的窗口档位只给出建议上限。别名可用性和有效权限以当前会话为准。 |
| [插件](https://docs.mistral.ai/vibe/code/cli/plugins) | 工作目录的项目插件需要信任，额外引入的目录也参与发现。项目覆盖用户，同范围重名可能都不加载。宿主禁用插件不会删除原文件，也不会移除另行安装的主代理。 |
| [技能](https://docs.mistral.ai/vibe/code/cli/skills) | 启用列表、禁用模式和手动调用限制会改变可用技能。插件技能不能在技能面板单独开关。`allowed-tools` 不执行权限隔离。 |
| [钩子](https://docs.mistral.ai/vibe/code/cli/hooks) | 子代理继承钩子。较早的拒绝可能阻止后续钩子。非严格钩子超时可能只产生警告。预处理钩子只能在轮次边界提醒，无法保证压缩前一定获得执行机会。 |
| [命令行](https://docs.mistral.ai/vibe/code/cli/work-with-cli) | 非交互运行没有人回答问题或审批。进程正常结束不能证明每个工具调用获准或每个检查成功。时间或预算耗尽可打断子任务。 |
| [离线运行](https://docs.mistral.ai/vibe/code/cli/offline-models) | 本地服务需支持工具调用、正确的上下文上限和流式用量。完全断网运行须另查遥测、更新、外部技能、连接器与 MCP。安装器不改宿主设置。 |

## Source

[稳定标签与 main 的提交](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b)均为 `c3b1461b22133d2b6154b2ad0c54ca74c6c6320b`。本次没有额外未发布差异。为核实最新变更，额外[对比前一个发布提交](https://github.com/mistralai/mistral-vibe/compare/0e6e7e0eac619fe634b5b989df982c12bc883cd5...c3b1461b22133d2b6154b2ad0c54ca74c6c6320b)。

- [MCP 目录解析](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/app_server/mcp_catalog.py)和[对应测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_mcp.py)区分声明目录、会话目录和更高优先级覆盖。换工作树或恢复后须重新确认实际工具，不能沿用同名工具的旧证据。
- [代理配置合并](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/core/agents/manager.py)改为共用强制策略层。安装器的本地解析不完整模拟这些策略。[技能测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/backend_contract/test_skills.py)确认宿主拒绝直接切换插件技能。
- [插件包存储](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/plugins/_store.py)把文件按摘要共享，多个包可硬链接到同一内容。[会话测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_unified_harness_backend_adapter.py)覆盖已固定的插件和延迟重载。不能按文件名清掉宿主共享库。

## Changelog

核对[上游更新日志](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/CHANGELOG.md)和[发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)。可从子代理窗口停止单个或全部代理，参见[停止逻辑](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/cli-rust/src/subagents/stop.rs)。大工具输出可能只提供首尾和文件路径。MCP 启动目录和缓存隔离已有修复。后台更新仍需纳入离线部署检查。未发现要求迁移 OMV 插件清单的破坏性变更。已弃用的压缩提示设置不作为恢复手段。

## Impact

主代理核对当前技能和工具，保留外部操作与验收，只交接必要的脱敏证据。禁用委派时本地执行，缺少必要授权或答案时停止相关步骤。用户级钩子忽略工作目录配置，项目级钩子仅在安装目录匹配时使用项目配置。停用移出插件和主代理，恢复不重新渲染。停用或卸载时提示可能仍生效的另一范围。操作前退出旧会话，之后新开会话核查。

## Verification

- 两种构建均执行 `go vet` 和 `go test -race -cover`，覆盖目录归属、冲突、回滚、重复切换、完整性、跨范围保护和钩子隔离。
- [CLI 集成测试](../../tests/integration.py)使用最低支持版本与本地脚本回复。核心版 50 项、扩展版 54 项通过，包括启停前后的发现、宿主禁用插件、关闭委派、审查代理写入拒绝、模型切换和多技能组合。
- [离线测试](../../tests/offline.py)检查每个包的文件校验值，在空 PATH 及禁网环境下用独立安装器验证安装、停用、恢复和卸载。两版已在 macOS 禁网沙箱通过。Linux 两种架构由发布工作流复验。
- 从上一版升级时，静态模式、窗口、角色别名和已选适配包保留。另用四份外部原始技能文件在临时目录检查五种组合，技能正文与预算能同时加载。最长的组合约 24 KB，建议只加载当前需要的方法。

## Limitations

脚本回复验证接口和权限行为，未衡量真实模型决策质量。未在真实远程 MCP 服务、企业策略环境或 Windows 桌面运行端到端测试。只读工作流和验收判断仍依赖模型与宿主权限。观察到 Vibe 在会话目录中保存运行时快照。卸载范围限于安装器管理的目标，保留共享快照、会话日志、其他范围和旧安装记录无法证明归属的目录。
