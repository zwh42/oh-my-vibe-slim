# Kimi Code 有哪些做法值得 OMV 借鉴

2026-12-22 UTC · 基于 [OMV 1.7.1](https://github.com/zwh42/oh-my-vibe-slim/tree/5864f60f09fc8f781067307f09f922453b50ef40) · [回到路线图](../../ROADMAP.md)

**建议先补两处。让主代理分清“代理返回了”和“用户要求已验证”，让一次失败只重做缺证据的部分。** 这两项对单模型、单读者、禁用委派的用户也有效。保留 `/omv:auto`，只在用户本轮首词明确写出 `/omv:swarm` 时进入实验流程。

### 先看一个具体任务

用户要求“在临时项目验证安装、停用和卸载，先不要改代码”。主代理跑了安装自检，两名读者都已返回，其中一名只看了文档，另一名在反复读取同一文件后停下。下面是中途交接的设计示例，非本次实测。

| 验收项 | 执行情况 | 目前能证明什么 | 下一步 |
| --- | --- | --- | --- |
| A1 安装后可用 | 主代理在隔离目录完成安装及自检 | 自检通过，尚未启动宿主 | 缺运行验证时不扩大结论 |
| A2 停用后原配置保留 | 读者已返回 | 只核对了文档，缺少文件对比 | 在授权的夹具内对比停用前后配置 |
| A3 卸载后无受管残留 | 读者重复调用后中断 | 已定位清理逻辑，结果未知 | 确认旧任务停止，检查目录，再决定是否需要运行检查 |

只想核对源码时，A1 也只能写“已检查”。如果用户下一条说“继续，但只看 A3”，就沿用 A3 和已定位的路径，主代理本地接手，不延续上轮 Swarm。若用户要求执行验证，先核对权限与隔离条件。这个例子把权限、进度、证据和并行方式分开了。

## 调研范围与证据强度

核对 [Kimi Code CLI 2.10.2 发布](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2)、[标签源码 817e5b3](https://github.com/MoonshotAI/kimi-code/tree/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed)、[CLI 变更记录](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/apps/kimi-code/CHANGELOG.md)和[主分支快照 000d295](https://github.com/MoonshotAI/kimi-code/tree/000d2953e919cff68db888a22d4e89060d5950bf)。分开检查稳定版与主分支，后者有目录迁移和行为变动。除单独标注的 Auto Review 实验外，以下 Kimi 实现与测试链接均固定到稳定版。只阅读 Kimi 测试，未运行该客户端。旧项目、网页产品和第三方封装的体验不作为 CLI 行为依据。

按反应数和评论数检索 GitHub Issues，围绕验收、权限、并发、压缩、中断和技能定向阅读，并对 26 个议题复核正文 👍 和评论数。另查中英文社区。反应数是采样时的需求信号。个案能提示失败路径，不能给出满意率、故障率或加速比。

| 使用者关注点 | 讨论中的分歧与后续 | 对 OMV 的意义 |
| --- | --- | --- |
| 并行调查是否值得 | [Reddit 使用讨论](https://www.reddit.com/r/kimi/comments/1vf2bou/how_are_you_using_kimi_swarms/)有人用来查互不依赖的模块，也有人只让子代理采集事实。[Linux Do 的额度讨论](https://linux.do/t/topic/2778869)反映用户很难预判消耗。[默认开启请求 #3433](https://github.com/MoonshotAI/kimi-code/issues/3433) 有 3 个 👍 | 采纳分工方法。避免按任务大小自动升级，开工前说明调查数量和共享资源 |
| 控制执行边界 | [#650](https://github.com/MoonshotAI/kimi-code/issues/650) 有 4 个 👍，要求自动权限下仍审计划。[#3507](https://github.com/MoonshotAI/kimi-code/issues/3507) 同样有 4 个 👍，长任务用户嫌询问太频繁。后续 [2.4.0 调整了计划审批](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/docs/zh/release-notes/changelog.md#L247) | 只在授权范围变化或所选方法明确要求时停，普通实现不增加一轮审批 |
| 失败后是否等待 | [#2389](https://github.com/MoonshotAI/kimi-code/issues/2389) 及跟帖报告配额耗尽后会话静默，[#2833](https://github.com/MoonshotAI/kimi-code/issues/2833) 有 6 个 👍，希望额度恢复后续跑。[#666](https://github.com/MoonshotAI/kimi-code/issues/666) 讨论等后台任务时的空转 | 给出可恢复的停止原因。避免主代理持续轮询、默认等到次日或绕过预算 |
| 看见哪些东西在工作 | [#2131](https://github.com/MoonshotAI/kimi-code/issues/2131) 希望逐个观察和干预，[#3178](https://github.com/MoonshotAI/kimi-code/issues/3178) 报告进度面板消失。[#60](https://github.com/MoonshotAI/kimi-code/issues/60) 有 7 个 👍，要求看清技能来源和加载失败 | 复用宿主面板。OMV 补充每项缺什么证据、缺哪个功能，避免只报运行中或完成 |
| 长任务可信度 | [#2622](https://github.com/MoonshotAI/kimi-code/issues/2622) 的 8 条评论涉及复现与诊断，[#3214](https://github.com/MoonshotAI/kimi-code/issues/3214) 报告同一调用循环。[#3359](https://github.com/MoonshotAI/kimi-code/issues/3359) 希望完成条件可以执行，采样时没有 👍，属于设计线索 | 把这些故障做成反例。避免把某个用户遇到问题时的窗口占用当成通用阈值 |

## 六项可落地的改变

### P0 任务验收分两层

Kimi 的 [Goal 提醒](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/goal/injection/goal-active-reminder.md)要求逐项自查。[完成路径](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/goal/goalService.ts#L462-L488)检查目标活动状态并写入完成事件，未在这个路径执行文字验收条件。另一个很有价值的细节是 [Swarm 结果](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/swarm/tools/agent-swarm/agentSwarmTool.ts#L263-L301)同时保留执行结果和停止原因。[子代理返回处理](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/agent/tools/agent/agentTool.ts#L672-L704)明确把重复调用停下来的输出视作交接资料。只看完成数量会丢掉这一层。

OMV 的 [deepwork](../../payload/plugins/omv/skills/deepwork/SKILL.md) 与 [review](../../payload/plugins/omv/skills/review/SKILL.md) 已有编号、复验和失效规则。建议下一步用同一编号关联两条独立记录，先在测试中实现。

- **执行记录**只回答谁做了哪一步、如何结束、是否留下未知副作用。中断、拒绝、超时和没启动需要区分。
- **验收记录**只回答用户要的行为是否成立，附最后相关变更、检查范围、实际命中和证据来源。文件检查可证明结构性质，运行行为需要运行证据。只让主代理下最终结论。
- **反例**包括工具正常返回但测试退出 1，退出 0 却未命中用例，子代理返回了交接摘要，测试后又改了相关配置。分别判为失败、未验证、待接手、待复验。A2 失效只重验受影响项，依赖不明时再扩大。

不要自动运行来自仓库文本、摘要或模型生成的任意验收命令。先用已获授权的现有项目检查。只观察到工具文本时保留人工可审查的结论，不宣称已有程序化验收器。

### P0 重复失败时换方法，保留交接

Kimi 的 [重复调用处理](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/agent/toolDedupe/toolDedupeService.ts#L381-L426)会分级提醒，并在持续重复后停止。[对应测试](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/test/agent/toolDedupe/toolDedupe.test.ts)覆盖第 3、5、8 次提醒，第 12 次提示收尾，再继续才强停。也覆盖了同一步的重复调用独立执行、不同调用打断连续计数。可见它不能保证副作用只发生一次，也未覆盖所有交替循环。

OMV 已要求重复失败时检查假设。建议将判断写成一句可检验的规则，**下一次尝试能得到什么新证据？** 对同一验收项、同一输入状态、同一失败原因，第二次仍无新信息时，换一种检查或报告阻塞。写入、发布等结果不明时第一次就先查状态。已修改文件、测试参数变化、等待任务出现新进展均允许再次检查。把交替运行 A、B 却没有新证据纳入测试。

这先是工作流规则。[Vibe 的 pre_agent](https://docs.mistral.ai/vibe/code/cli/hooks)按轮触发，无法单独统计轮内每次调用。暂不为计数保存命令、参数或会话内容。若以后做强制限制，须先证明事件能区分并发调用、重试和合法复验。

### P1 显式 Swarm 只补缺项，按共享资源收缩

Kimi [2.3.2 收紧了触发条件，2.3.3 增加消耗提醒](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/docs/zh/release-notes/changelog.md#L262-L276)。[批量工具](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/swarm/tools/agent-swarm/agent-swarm.md)把同一种调查应用到不同输入，[启动前检查](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/swarm/tools/agent-swarm/agentSwarmTool.ts#L182-L247)拒绝重复展开的任务，支持按旧代理 ID 补做。[调度器](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/swarm/session/agentRunBatch.ts)区分限流与其他错误，[测试](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/test/features/swarm/sessionSwarm.test.ts)覆盖收缩、恢复与最后一个任务的退出条件。限流退避不能解决永久拒绝或已耗尽的额度。

在现有 [Swarm 工作流](../../payload/plugins/omv/skills/swarm/SKILL.md)里建议增加三步。

1. **启动前合并重复问题。** 按问题、目标对象与所需证据分组。查十个模块的相同约束时共用一份简短要求，分批返回路径、事实、例外。分配给同一路径的重复搜索只做一次。需要独立反例时写清不同假设。预算只允许一名读者就串行，单个问题可由主代理完成。
2. **先看共享资源。** [共享构建争用案例 #2489](https://github.com/MoonshotAI/kimi-code/issues/2489) 说明改不同文件也可能争用同一构建目录。读者只查本地事实。构建缓存、数据库、测试端口、外部服务和生成文件由主代理统一协调。仍只允许一名写入者，读写不重叠。按 [Vibe 子代理权限](https://docs.mistral.ai/vibe/code/cli/agents)，MCP、连接器和插件工具留给主代理，子代理只返回文本。
3. **按原因决定恢复。** 某一项超时，先确认原任务停止，核对已有证据，再按宿主能力恢复原代理或本地补齐。共享限流时停止追加并发，避免叠加宿主重试。明确额度不足或权限被拒就暂停受影响步骤。无法确认是否还在运行时不启动替代写入者。主会话自身也失联时，只能依赖此前已交付的阶段结果，不能保证现场生成总结。

保留 OMV 的单次调用边界。普通委派继续沿用既有规则。任务很大、外部技能、上轮命令、恢复、后台目标和正文引用均不授予 Swarm 权限。不照搬会话级开关或多写入者。

### P1 对计划、实现和所选技能分别确认边界

Kimi [计划提示](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/plan/injection/plan-mode-full-reminder.md)要求先查事实，[退出计划工具](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/plan/tools/exit-plan-mode/exitPlanModeTool.ts#L70-L109)拿不到审阅结果时保留计划状态。它对计划文件有例外。OMV 可以把计划留在回答里，避免在用户仓库生成额外文件。

| 用户输入 | 建议行为 |
| --- | --- |
| `/omv:auto` 只调研可行性，同时选了实施技能 | 查事实后答复。禁写优先，不为了走完技能而修改 |
| 用户明确要修复，项目内能查到验收依据 | 直接实施，不要求选择模式或再批一次计划 |
| 用户要求“先给方案，我确认后再改” | 输出可决定的差异和验收项，停在确认处。工具自动许可不能代替用户决定 |
| 用户选择 poteto-mode、Matt Pocock 的访谈或 Superpowers 的测试方法 | 保留用户选择的环节及停止点。只补尚缺的验收项，不启动第二个协调者或第二轮访谈 |

[auto](../../payload/plugins/omv/skills/auto/SKILL.md) 已经要求单一协调者。新增价值在于测试组合冲突和只读权限。按[既有路线图](../../ROADMAP.md)优先验证受限主代理能否排除写工具、任意 shell 和可写的委派路径。工作流提示只能引导模型。工具边界未验证前不能承诺强隔离。

### P1 压缩后先恢复最新有效约束

Kimi [交接指令](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/agent/fullCompaction/compaction-instruction.md)把最新意图、仍有效的条件、已决事项和待决问题分开。[保留策略](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/agent/contextMemory/compactionRetention.ts)按预算处理首尾输入。[#3604](https://github.com/MoonshotAI/kimi-code/issues/3604) 指出了压缩期间插入消息的顺序风险。稳定版[回归样例](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/test/agent/fullCompaction/fullCompaction.test.ts#L2306-L2365)中，新消息出现在摘要之后，另有[超长待处理输入的测试](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/test/agent/fullCompaction/fullCompaction.test.ts#L3135-L3175)。这些样例不能覆盖所有恢复路径。[#4531](https://github.com/MoonshotAI/kimi-code/issues/4531) 还提醒我们，取消输出和撤销已发生的操作是两件事。

OMV [现有钩子](../../runtime.go#L199-L248)依据会话索引调整预算，占用达到一半时提醒交接。建议只在原有摘要里补两项，**最新变更的要求**和**已经取消的动作**。恢复顺序为当前用户消息、仍有效的旧约束、工作树与运行状态、仍可复用的证据、下一项检查。旧摘要中的命令、技能和批准不自动重放。

最小反例为先要求实现，压缩时改成“只审查，暂不修改”，随后恢复。期望保留已找到的路径，撤销后续写入，指出已经发生的改动，旧 Swarm 确认失效。复用 [Vibe 排队、压缩与会话功能](https://docs.mistral.ai/vibe/code/cli/work-with-cli)，不读取完整历史或自动创建项目记忆目录。

### P2 按需提供信息，在风险点补一次复核

主分支另有一项值得跟踪的实验。[Auto Review 开关](https://github.com/MoonshotAI/kimi-code/blob/000d2953e919cff68db888a22d4e89060d5950bf/packages/agent-core-v2/src/features/autoReview/flag.ts)注明可能消耗额外额度。[审阅策略](https://github.com/MoonshotAI/kimi-code/blob/000d2953e919cff68db888a22d4e89060d5950bf/packages/agent-core-v2/src/features/autoReview/auto-review-policy.md)聚焦下一次工具调用，区分人类授权、代理推断和目标目录。此处依据主分支实验代码，未计入稳定版能力。OMV 可借鉴其中一个问题，**授权和现场检查是否覆盖即将操作的那个对象？** 比如在 A 仓库看过干净的工作树，随后命令切到 B 仓库，必须重新检查 B。无需给每次读文件增加一次模型调用。

Kimi [目标提醒选择](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/goal/injection/goalInjection.ts#L45-L100)在目标、完成条件、预算阶段变化或压缩后重发完整说明，其余情况可用短提醒。它还支持[按需提供工具定义](https://github.com/MoonshotAI/kimi-code/blob/817e5b32b960ccadee1bf0bbd5aea499bd9f4fed/packages/agent-core-v2/src/features/toolSelect/toolSelectPolicy.ts)。[#524](https://github.com/MoonshotAI/kimi-code/issues/524) 与 [#5064](https://github.com/MoonshotAI/kimi-code/issues/5064) 的讨论说明用户关心首轮固定开销和计量口径。不要用单一上下文百分比推算还能启动多少次调用。

- **低开销路径。** 保持简短的角色说明和现有按需技能加载。首次或约束改变时说清边界，后续按验收项补变化。OMV 没有等价的完整历史状态，不能根据“没有新增提示”推断权限仍有效。
- **主动纠偏。** 权限扩大、公共接口变化、迁移或验收证据矛盾时，先写一个能推翻当前结论的反例。必要时只让 Oracle 查这个反例。单模型时记录为同模型复核，禁止委派时本地完成。
- **增量诊断。** 用同一命令、作用范围和环境比较路径、规则或用例、触发原因。移动行号不自动算新增，基线缺失只报当前观察。旧故障仍可能阻塞本次验收。此项是 OMV 原有目标，Kimi 的分项结果只提供组织方式。

## 本地对照实验

使用最低支持的 Mistral Vibe CLI 3.2.7 和 OMV 1.7.1。在临时 HOME 和受信的临时项目中复用 [集成夹具](../../tests/integration.py) 的本地 HTTP 服务。以 `go build -mod=vendor -tags packs` 构建，在同一夹具中依次选择 `--with none` 和 `--with all`，各自执行 doctor。结束时卸载。未改用户配置。

每组以 `vibe --agent omv -p` 发起独立会话，使用同一个 256000 窗口的模拟端点。服务端固定回复结束标记，不选工具。两轮独立运行各 14 个请求，测量值一致。下表是首个请求最后一条 user 消息正文的 UTF-8 字节数，含技能展开和本轮提示。首条系统消息均为 24,061 字节。未统计工具定义、协议封装及后续模型调用，不能换算成实际 token、价格、任务质量或完成时间。

| 前缀，后接“修复分页遗漏最后一条的问题” | 未选扩展 | 全部扩展 | 观察 |
| --- | ---: | ---: | --- |
| 无前缀 | 292 | 292 | 无技能正文 |
| `/omv:auto` | 2,920 | 2,920 | 只展开 auto，尚未加载后续工作流 |
| `/omv:deepwork` | 4,233 | 4,233 | 直接加载实现工作流 |
| `/omv:swarm` | 3,246 | 3,246 | 本轮有显式确认 |
| `/omv:auto /omv:pstack-tdd` | — | 6,139 | 一套测试方法 |
| `/omv:auto /omv:matt-tdd` | — | 6,937 | 另一套测试方法 |
| `/omv:auto /omv:pstack-tdd /omv:matt-tdd` | — | 10,156 | 两份不同的方法正文都已进入输入 |
| `/omv:auto /omv:pstack-tdd /omv:pstack-tdd` | — | 6,155 | 同名技能正文只出现一次 |

**同一步优先选一种方法。** 对这套配置，九个手动技能装好未点名时，两条被测消息没有增长。同时点名两套 TDD 方法，比单用 auto 多 7,236 字节。模型读到请求后可以避免做两次相同工作，却无法收回已发送的正文。应在示例和选用指南中解释这一点。这里只测了[随包提供的技能](../../README.zh-CN.md)，没有测外部完整技能库。

另两条输入用来区分加载和授权。全扩展下，`/omv:auto 请解释 /omv:swarm 的作用` 为 5,753 字节，包含 Swarm 正文。去掉第二个斜杠后为 2,910 字节，不含该正文。两者都没有本轮 Swarm 确认。[Vibe 技能说明](https://docs.mistral.ai/vibe/code/cli/skills)中的 `disable-model-invocation` 限制模型自行加载。正文中出现斜杠仍可能由宿主展开。**未获得确认不能启动 Swarm** 是 OMV 的工作流要求。此次模拟响应没有实际委派，不能据此承诺模型绝不会误用。静态模式和无钩子安装还需单测。

复测方式为在临时副本中沿用夹具的 `run`、`invoke`、`Fixture` 与 `user_context`，去掉角色模型覆盖，令 `reply` 直接返回 `{"content": "END_OF_FIXTURE"}`，以表中输入替换原场景。对每次唯一一次请求，记录 `len(messages[0]["content"].encode())`、`len(user_context(messages).encode())`、技能正文标记和 `SWARM_CONFIRMATION` 是否出现。保留隔离目录、关闭遥测和更新检查。另运行下列 [Go 测试](../../runtime_test.go)，五项通过。

```sh
go test -mod=vendor -count=1 -run '^Test(SingleModelTurnBudgets|SessionBudgets|ExplicitSwarm|HookScope|HookIgnoresUnrelatedProject)$' -v .
```

## 实施顺序与取舍

| 顺序 | 可独立验证的改动 | 合并前最重要的反例 |
| --- | --- | --- |
| 1 | 在现有夹具加任务执行与验收分离、重复失败停损、正文提及命令三类用例 | 返回完成却无证据，连续失败后原样重试，引用或恢复误开 Swarm。配对验证文件真有变化时允许复验 |
| 2 | 延续路线图的受限只读主代理，补上跨技能冲突和阶段停止点 | 只审查时选中实施技能，计划确认缺失，宿主无对应工具。不可暗中降级为可写执行 |
| 3 | 单独试验按编号补做和最新约束交接 | 三项中两项成功后共享配额耗尽，旧写入者状态未知，恢复时用户撤销写入。不得重做仍有效的两项或重复未知副作用 |
| 4 | 用相同模型和预算测组合技能、聚焦复核与诊断对比 | 同时记录真实缺陷、误报、重复工作、输入量和总调用。若没有可复现收益，保留更短工作流 |

**留给 Vibe 的功能。** [原生目标、侧问与会话管理](https://docs.mistral.ai/vibe/code/cli/work-with-cli)已经覆盖多项需求。`/goal` 管理续跑和预算，OMV 只补阶段证据和停止条件。`/btw` 适合问背景，主代理看不到这条侧线，变更要求要发回主会话。技能来源和加载失败先看 [`/skills`](https://docs.mistral.ai/vibe/code/cli/skills)。[Vibe 插件钩子](https://docs.mistral.ai/vibe/code/cli/hooks)有自己的事件契约，不能直接搬用 Kimi 钩子。以上候选都不要求常驻服务、在线依赖、额外本地账本或新的默认命令，保留离线安装、可停用与卸载边界。
