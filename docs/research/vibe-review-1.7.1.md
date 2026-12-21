# OMV 1.7.1 发布前审核

审核日期为 2026-12-21 UTC。最低支持 Mistral Vibe CLI 3.2.7。结论为本地候选包通过，公开发行仍须通过 GitHub 的原生 Linux 验证。

## Documentation

| 复核资料 | 约束与处理 |
| --- | --- |
| [钩子](https://docs.mistral.ai/vibe/code/cli/hooks) | `pre_agent` 在模型读取消息前执行。超时会终止进程，非严格钩子失败只发出警告。保留非严格配置和文本预案。检查每次的用户输入，不在磁盘保存开关。 |
| [插件](https://docs.mistral.ai/vibe/code/cli/plugins) | 工作目录的插件依赖信任。项目级覆盖用户级，同范围重名可能都不生效。额外目录也参与发现。管理策略优先于用户配置。运行中的会话保留原钩子，更新后新开会话验证。 |
| [技能](https://docs.mistral.ai/vibe/code/cli/skills) | 显式技能可在斜杠菜单使用，同时禁止模型自行加载。技能过滤仍生效。`allowed-tools` 不提供权限隔离。Swarm 不进自动路由。 |
| [代理与权限](https://docs.mistral.ai/vibe/code/cli/agents)及[配置参考](https://docs.mistral.ai/vibe/code/cli/configuration-reference) | 子代理受限于父权限和允许使用的内置工具。MCP、连接器、插件工具、用户提问和最终验证留给主会话。按宿主并发、存活代理和上下文上限分批，关闭委派时本地处理。停止后核查已有写入。 |
| [非交互执行](https://docs.mistral.ai/vibe/code/cli/work-with-cli)与[离线运行](https://docs.mistral.ai/vibe/code/cli/offline-models) | 需要人工审批的调用可能被拒绝，进程正常退出不能替代结果核对。离线安装无需推理服务。完全断网推理还需本地服务、流式用量统计和外联配置检查。 |

## Source

从上游重新获取 main 与稳定版标签，核对[上次审核](vibe-review-1.7.0.md)的基线、[稳定标签](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)和默认分支。三者均指向 [c3b1461b22133d2b6154b2ad0c54ca74c6c6320b](https://github.com/mistralai/mistral-vibe/tree/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b)，两个范围的提交和文件差异均为空。复读与本次功能有关的实际实现和测试。

- [技能元数据](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/core/skills/models.py)及[模型可见性过滤](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/vibe/app_server/_skills.py)区分用户可调用和模型可调用。对照[手动技能测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/skills/test_manager.py#L459)，另用真实 CLI 测试普通对话和自动入口请求模型加载时均被拒绝。
- [钩子执行进程](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_process.py#L174)对 shell 启动后的管道和子进程等待计时。此时系统可能还在检查辅助程序。[事件处理](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/harness/runtimes/python/python/mistralai_vibe_local_harness/vibe/_hook_runner.py#L799)区分用户和上下文事件。对照[上游钩子测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_target_hooks.py)和[子会话恢复测试](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/tests/app_server/test_unified_api_subagent_resume.py)，补测当前请求与恢复后请求的区别。

## Changelog

复核[上游更新日志](https://github.com/mistralai/mistral-vibe/blob/c3b1461b22133d2b6154b2ad0c54ca74c6c6320b/CHANGELOG.md)和[最新发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.7)。最近的子代理停止操作、长输出落盘、后台更新及 MCP 工作目录与缓存修复仍适用。上次审核以来没有新的破坏性变更、弃用、修复或未发布差异。继续核对写入状态和完整证据，保持外部工具在主会话。

## Impact

1. macOS 两个旧辅助进程在启动检查期间分别约 3.000 秒、2.998 秒被中断。给真实辅助程序加 4 秒延迟可复现旧版丢失首轮预算。上限调至 10 秒后主预算和较小的审查代理预算都恢复。强制 1 秒超时时仍可完成本轮，保留 128K 预案。
2. Vibe 会展开正文中独立出现的斜杠技能。自动安装仅在顶层用户输入第一个词为完整的 `/omv:swarm` 时附加本轮确认。技能要求同时具备显式调用和对应确认。普通提及、相近名称、自动入口、子代理和上下文事件均不确认。无跨轮开关。写入者至多一个。

## Verification

- 两版通过 Go 静态检查、竞态测试和格式检查，语句覆盖率 88.3%。[安装及预算测试](../../runtime_test.go)覆盖超时配置、调用边界和回退。
- macOS arm64 上用最低支持的真实 CLI 和本地脚本模型执行[集成测试](../../tests/integration.py)，核心版 58 项、扩展版 62 项通过。核对了用户显式加载、模型调用拒绝、只读调查实际重叠、委派禁用时的指令、停用与恢复后的插件发现、下一轮不再注入和慢启动。
- 两个候选 ZIP 的[离线检查](../../tests/offline.py)分别通过 30 项和 32 项。macOS 沙箱禁网，安装器无 PATH 依赖。校验包内文件与独立安装器。
- [跨版本测试](../../tests/upgrade.py)分别接受旧版与新版同一发行类型的本地 ZIP 和相邻校验文件。使用已发布的 OMV 1.7.0 和候选 1.7.1 完成 16 组测试。项目全量安装和用户级仅插件安装各测自动与静态配置，保留窗口、模型别名和所选适配包。检查预览不写入、停用移出发现路径、恢复后逐文件哈希一致、从启用与停用状态卸载后目录树还原。

## Limitations

静态及手动安装没有钩子，首词检查由技能指令引导。宿主的手动技能限制不能禁止模型通过其他原生能力委派。脚本模型只验证接口、权限与调度，不评估真实模型决策。未在 Windows 桌面或真实外部服务运行端到端测试。卸载不删除 Vibe 自行维护的共享快照、会话历史、其他范围的副本或无法确认归属的目录。
