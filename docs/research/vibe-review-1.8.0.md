# OMV 1.8.0 发布前审核

审核日期为 2026-12-22 UTC。最低支持 Mistral Vibe CLI 3.2.7。本记录覆盖受限主代理、逐项验收、重复失败停损、压缩恢复、组合技能、字节预算与兼容性回归。发布前再次抓取上游并对照稳定版与默认分支。运行时代码已通过[原生 Linux 双架构 CI](https://github.com/zwh42/oh-my-vibe-slim/actions/runs/50945607042)。正式包还须通过标签工作流的打包、校验和原生测试。

## Documentation

| 复读资料 | 影响 |
| --- | --- |
| [Configuration](https://docs.mistral.ai/vibe/code/cli/configuration) 和 [Safety, approvals and permissions](https://docs.mistral.ai/vibe/code/safety-approvals-permissions) | 信任影响项目配置发现。用户配置片段按文件名排序，用户主文件优先于片段，可信项目设置可覆盖用户设置。组织策略和环境也可能改变实际权限。安装预览只供估算，不能替代真实会话检查。 |
| [Agents](https://docs.mistral.ai/vibe/code/cli/agents) 和 [Configuration reference](https://docs.mistral.ai/vibe/code/cli/configuration-reference) | 单独禁用写入和编辑还可能留下 shell。自定义主代理用 `enabled_tools` 收窄工具。审批策略独立，子代理只可用允许的内置工具，MCP、插件工具和连接器留给普通主代理。 |
| [Skills](https://docs.mistral.ai/vibe/code/cli/skills) 和 [Plugins](https://docs.mistral.ai/vibe/code/cli/plugins) | 项目发现依赖信任，项目与用户范围可能互相遮盖，附加目录和同名定义也要检查。技能的 `allowed-tools` 不强制执行。禁止模型自行加载技能仍允许用户输入斜杠。插件在会话里有固定副本，升级和切换状态后开启新会话。 |
| [Hooks](https://docs.mistral.ai/vibe/code/cli/hooks) | `pre_agent` 每轮执行，附加内容会留在会话中。只以顶层本轮原始用户输入确认 Swarm。非严格钩子不可用时保留文本预案，自动安装缺少当轮确认就不应启动 Swarm。未引入读取工具输出的新钩子。 |
| [Work with the CLI](https://docs.mistral.ai/vibe/code/cli/work-with-cli) | 恢复会话沿用原代理和权限，不依赖传入另一 `--agent` 切换。手动命令和工具审批独立。非交互运行不能提供临时人工批准，因此反例用明确的自动批准测试，避免把等待审批当作只读拦截。 |
| [Offline models](https://docs.mistral.ai/vibe/code/cli/offline-models) | 安装、停用与卸载无需外网。运行模型、外部服务、遥测与更新由宿主管理。集成测试用隔离的 HOME、回环模拟端点和本地 stdio MCP 夹具。 |

## Source

本次从 [上游仓库](https://github.com/mistralai/mistral-vibe) 重新获取默认分支和标签。上次[审核基线](vibe-review-1.7.1.md)、[稳定标签](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)与本次抓取的 main 均为 [c3b1461b22133d2b6154b2ad0c54ca74c6c6320b](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b)。基线到稳定版、稳定版到 main 的两段差异均为空。围绕本次新增集成复读以下实现和测试。

- [主代理可设置的字段](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/core/agents/models.py#L198-L222)和[可用工具过滤](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/core/tools/manager.py#L178-L190)。代理文件只设置必要字段，不改变用户的默认代理或审批策略。对照[审批策略测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/core/agents/test_approval_policies.py#L597)。
- [文件和进程权限来源](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/app_server/_unified_permissions.py#L194-L207)、[附加工具的过滤](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/app_server/_provided_tools.py#L669-L685)和[子代理工具上限](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/app_server/_runtime.py#L4915-L4967)。[子会话绑定](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_subagents/_configuration.py#L282-L296)将父会话模式与子代理上限取严格方。对照[子代理权限测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_unified_harness_backend_adapter.py#L15805-L15868)。
- [钩子事件](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_runner.py#L799)、[宿主钩子测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_target_hooks.py)和[子代理恢复测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_unified_api_subagent_resume.py)。历史指令、子任务和上下文事件不能授予本轮 Swarm 确认。

[压缩实现](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/core/src/core/features/compaction/context.rs#L1384-L1398)及[测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/core/src/core/features/compaction/context/tests.rs#L957)显示，压缩会排除带有 `omitFromCut` 标记的内容。实测钩子追加内容可能消失，长组合技能中段可能被裁去。把当前轮授权、取消、只读与回退预算放在入口前部。自动安装下显式 Swarm 还需本轮独立钩子确认，确认丢失时不启动。

## Changelog

复核 [CHANGELOG](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/CHANGELOG.md#L8-L34) 和 [GitHub 发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)。当前稳定版涉及子代理停止、长工具结果保存、MCP 工作目录及缓存修正、后台更新。停止不保证回滚，截断结果不保证检查完成，故只接受当前可核实的证据。自上次审核没有新增的破坏性变更、弃用、修复或未发布提交。

## Impact

1. 完整安装新增 `agents/omv-inspect.toml`，沿用 omv 模型和上下文上限。静态版也使用代理自身的工具白名单。自动模式只给检查代理本地阅读预算，不提供并行提示或 Swarm 确认。普通工作流不切换代理。
2. 旧安装仅拥有清单中记录的根路径。升级新增代理前检查冲突。仅插件安装、旧版停用与卸载均需保留同名非受管文件。停用时将检查代理移至 `.omv-slim-inspect`，重新启用先检查目的地。
3. 运行状态与验收分开，重复失败按编号与输入状态判断。验收、停止与恢复建议通过工作流下发。保留轻量 `pre_agent`，不新增工具调用日志、后台任务或联网依赖。

4. 已知 200K 窗口只分配一个只读调查。配置与匹配的会话模型卡取较小值。允许安装时另限单份文本 UTF-8 字节数，不推算 token。显式 `clip` 提供流式截断，截断或无效 UTF-8 返回非零。
5. 离线 `stamp` 与 `evidence` 只处理明确给定的文件与记录。组合技能复用既有访谈与审批，交接记录取消项。共享限流时减少并发，配额耗尽暂停。已有原生目标由宿主管理。

## Verification

本地复测均通过。两个构建的 Go 语句覆盖率均为 89.1%。真实 CLI 搭配脚本响应的检查点为核心版 72 项、扩展版 76 项，包含自动和静态模式的读写反例。两个离线包的安装与升级脚本合计 82 个通过项，其中 16 项逐一比较升级与卸载前后的目录。两个版本还分别校验中英文指南的本地图片引用、文件内容和清单。图片只随文档打包，不装入插件。结果仅代表这些夹具覆盖的行为。

启动开销抽查只计源文件 UTF-8 字节。与 1.7.1 比较，普通主代理从 2,424 降至 2,280 字节，自动入口从 2,376 降至 2,204 字节。这个比较不包括技能按需展开、工具定义和宿主模板，也不等于整轮 token 用量。

- 两种构建分别执行 `go vet ./...` 和 `go test -race -count=1 -cover ./...`，扩展版加 `-tags=packs`。覆盖旧版所有权、同名冲突、已修改文件、启停恢复、回滚、预算、Swarm 触发与技能正文约定。
- [真实 CLI 集成夹具](../../tests/integration.py)先确认普通主代理能调用可写本地 MCP，再在受限代理组合加载自动与实施技能。验证实际读取、加载审查技能、直接写入、编辑、shell、后台进程、程序化写入、同一个 MCP 工具和 Fixer 写入。检查工具返回与文件。保留显式 Swarm 正例，对正文、近似名称、组合技能、自行加载、上下文事件和后续会话做反例。
- 200K 单模型关闭委派，用脚本返回 110,000 用量并在夹具中提高原生压缩阈值，验证普通恢复降档。另用 140,000 用量触发原生压缩，检查实际最终请求仍有只读和回退限制，没有沿用旧 Swarm 确认。测试限定于本轮输入和具体组合，不能保证任意长文本完全保留。
- [验收判定测试](../../evidence_test.go)覆盖过期检查、重复字段、编号恢复、相同原因跨工具停损、限流与未知操作，及诊断基线不完整时拒绝比较。调用方需保证文件清单、环境、检查身份和观察结果可信。工具不会自动取证或阻塞合并。
- 验收夹具产生两次带成功字样的退出码 1、退出码 0 的零用例、检查后再次修改文件。核对实际观测和对应工作流规则。真实模型是否能正确分类或及时停止需要另测。
- 两个离线 ZIP 各含三种系统的两种架构。使用 [offline.py](../../tests/offline.py) 和 [upgrade.py](../../tests/upgrade.py) 在 macOS 禁网沙箱中验证安装器，覆盖从 1.7.1 升级的 16 种组合。包含项目完整安装和用户级仅插件安装、自动和静态、启用和停用状态下卸载。启用恢复原始字节，卸载后测试目录与安装前一致。

## Limitations

受限代理只约束测试范围内的模型工具。Vibe 仍可能展示写工具和启动子代理。已有插件钩子、手动命令、宿主存储、不同运行时与权限覆盖需另行评估。用户设置、凭据和其他插件不由 OMV 管理。未使用在线推理，不能据此断言模型遵守率或预算节省。无钩子时显式 Swarm 规则依赖用户调用和技能指令。Linux 测试覆盖两种架构，Windows 可执行文件经过交叉编译和归档校验，未做 Windows 原生运行验证。
