# 给 Agent 的 Oh My Vibe Slim 安装指南

仅在用户要求安装、升级、配置、停用、恢复或卸载 OMV 时执行。停用、恢复或卸载时只需核对目标，按文末操作，跳过安装访谈。使用用户的语言沟通，已提供的信息无需重复询问。仅阅读本文件不代表用户要求安装。

**用户直接操作终端时**，可运行 `omv setup --lang zh-CN` 启动交互向导。输入已有项目的根目录或 `user`。回车保留建议值，输入 `256k oracle=128k` 等限制可调整窗口，输入 `auto` 会清除所有旧的 token 限制。核对后再确认安装。只想预览时加 `--dry-run`。由 Agent 在对话里协助时，按以下步骤使用非交互命令。

先确认用户实际使用官方 Vibe 还是自定义宿主。自定义宿主按第 2 节单独处理，跳过官方 `vibe --version` 和默认路径推断。已知目标的原位升级先沿用安装记录。

**长任务。** 默认无需额外依赖或存储。Skill-only 分开验证计划、审查与授权修改。有条件时触发一次压缩，核对一个原始编号和一个取消项。支持本地命令的宿主可选用 `docs/skill_host.py`、`omv route`、`omv handoff`（只读采集 git 状态/diff、可选检查点、验收摘要与最近溢写 ID）和带 `inline: true` 的 `omv context`。请保持项目 `AGENTS.md` 精简（Vibe 也会将其注入子代理，厚文档建议迁入 skills/ 或 docs/）。安装时不主动开启持久化。Plugin 自动模式安装 5 个非严格钩子：`pre_agent`（context）、`pre_tool`（spawn-guard 守门 `agents.spawn` 简报）、`post_tool`（tool-guard）、`post_llm`（usage）和 `post_agent`（checkpoint）。另行选择项目外私有目录 `OMV_MEMORY_DIR`（0700）后才启用 `omv memory` 和 `post_agent` 短交接存储（仅限 omv 主代理，内容未经核实）。同时设置 `OMV_SPILL=1` 才会对超长纯文本 `bash`/搜索成功输出脱敏落盘到 `$OMV_MEMORY_DIR/spills/`，并提供纯 Go BM25 检索（`omv spill list|read|search|purge`）。分别验证保存和恢复。如需清理，先执行 `forget` / `spill purge` 再停用或卸载。详见 docs/adaptive-context.md。

## 1. 找到离线安装器

- 先识别操作系统和 CPU 架构。Unix 可运行 `uname -sm`。从压缩包选择 `bin/omv-<系统>-<架构>`，系统为 `linux`、`darwin` 或 `windows`。x86_64 选 `amd64`，aarch64 选 `arm64`。Windows 加 `.exe`。Linux 也可直接使用独立程序。
- 有配套校验文件时，Linux 用 `sha256sum -c 文件名.sha256`，macOS 用 `shasum -a 256 -c 文件名.sha256`，Windows 用 `Get-FileHash -Algorithm SHA256` 比对。校验不符立即停止。Unix 上如缺少执行权限，用 `chmod u+x` 恢复。
- 源码仓库不含预编译程序。已具备 Go 1.24+ 时，在仓库根目录运行 `GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -o ./omv .` 可离线构建核心版。Windows 在构建进程中设置相同环境变量并运行 `go build -mod=vendor -o omv.exe .`。无法离线构建时，请用户提供对应平台的发行文件。
- 示例中的 `OMV` 是程序绝对路径。用 `"$OMV" version` 查看版本类型。如果本机已有 Vibe，用 `vibe --version` 检查。最低支持版本为 Mistral Vibe CLI 3.2.7。未安装或低于最低版本时可以先部署 OMV 文件，须说明尚未满足运行要求。不得索要密钥、联网访问模型服务或顺带安装其他软件。

## 2. 确定安装位置

用户没有指明时询问 **“仅安装到某个项目，还是供当前用户的所有项目使用？如果只装到项目，请提供已有项目的根目录。”**

| 用户选择 | 传给安装器的参数 | 实际目录 |
| --- | --- | --- |
| 指定项目 | `--project "$PROJECT"` | `<项目根目录>/.vibe/` |
| 当前用户 | `--user` | `$VIBE_HOME` 或 `~/.vibe/` |
| 自定义 Vibe 目录 | 仅在相关命令的环境中设置 `VIBE_HOME` 并传入 `--user` | 直接使用该目录。启动 Vibe 时需使用同一环境。 |

将项目路径解析为绝对路径。不要传入里面的 `.vibe`、默认选中解压目录或同时使用两种范围。路径不存在或含义不明时先询问。路径和模型别名作为独立参数传入，保留空格，禁止把用户输入当成脚本执行。所有步骤沿用相同的安装范围和环境。

### 先检测能力，再推荐交付方式

先核对实际启动程序、账号、工作目录和当前策略。分别记录插件加载、独立技能发现、独立技能调用、钩子、当前上下文用量和委派。逐项给出本机证据和 supported、unsupported 或 unverified。版本、目录存在、一次失败或缺少 Python 都不足以判断不支持。禁止用别的程序代测。可用以下两条路径之一。

- 已获准运行可信、兼容 Vibe 参数的程序且可用 Python 3.9+ 与本地回环时，执行 `"$OMV" detect --harness "$EXE" --json`。交互向导可加 `--detect "$EXE"`。沿用下文隔离探测的安全边界。先在临时目录只安装技能并核对本轮模型请求，再独立验证插件和钩子。该环境关闭委派，实际部署仍待核实。
- 其他宿主先从当前会话的工具、技能目录列表、实际调用结果和明确的策略限制取证。仅传入已核实的简短说明，勿传配置、日志或密钥。用 `"$OMV" detect --observations --json` 从标准输入读取下例格式。字段为 `plugin`、`skill_discovery`、`skill_invocation`、`hooks`、`live_usage`、`delegation`，省略即未验证。此命令整理已有证据，不执行宿主。

```json
{"skill_discovery":{"status":"supported","evidence":"实际技能列表列出测试技能"},"skill_invocation":{"status":"supported","evidence":"当前会话成功展开测试技能"}}
```

插件确认加载时优先推荐 **Plugin**。插件不可用或未验证且独立技能发现与调用均确认时推荐 **Skill-only**。两条路径都未确认时，先报告缺口，只询问能确定入口的最小信息或检查。用户已有明确选择时按选择办理，说明未验证项。先用 `--help` 确认所用发行包支持该选项。

- 全新安装在预览和写入时均显式带上 `--delivery plugin` 或 `--delivery skill-only`。下文未指定交付方式的全新安装示例沿用 Plugin 默认值。`--plugin-only` 仍依赖插件，仅省略两个主代理。自动工作流与 `--mode auto|static` 预算独立。
- Skill-only 只需确认能扫描 `skills/omv/SKILL.md` 的根目录与实际调用方式。用户级将包含 `skills/` 的父目录设为 `VIBE_HOME`，项目级默认是项目内的 `.vibe`。目录不匹配时不能猜测。自定义宿主选 `--harness-config manual --context 200k`（换成实际值）或指定配置路径。仅使用会话模型，无需插件、钩子、适配包或委派，不传 `--model`、`--plugin-only` 或 `--with`。独立技能的 auto 预算依赖模型可见的当前占用，缺失时报告未知、缩短摘录并在阶段边界交接。静态预算只在要求时选择。
- 升级沿用已记录的交付方式和配置来源。用户明确要求切换时再给 `upgrade` 加 `--delivery`。报告 `previous_delivery`、`delivery`、`entry_points`、`installs_hooks` 和 `tradeoff`。切到独立技能会移除受管插件和代理，插件覆盖项留在记录里，切回时重新应用。遇同名独立技能或本地修改时停下并说明冲突。预览请求到此为止。
- 独立技能验收时跳过插件专有检查。依次报告 doctor、实际宿主新会话能否发现并调用 omv、窗口及占用来源、模型行为。使用该宿主支持的入口，不假设一定有斜杠命令。用只读请求检查路由，再检查恢复后取消的操作没有重启。不要将文件存在或回环通过当作用户会话已加载。

### 自定义宿主的安装访谈与兼容性检查

1. 仅对 Plugin 补问尚不清楚的项目。**“平时用哪个账号、哪个程序启动？它在哪个目录下查找 plugins/、skills/ 和 agents/？生效的 TOML 或 JSON 配置文件绝对路径是什么？只给路径，不要发文件内容或密钥。”** 不需要源码。确认是用户级目录还是项目内的 `.vibe`。用户级把包含 `plugins/` 的父目录赋给下例的 `ROOT`，将配置文件路径赋给 `CFG`。二者可以分开。不要把安装位置设成文件路径或 `plugins/omv`。如果目录结构不兼容，先说明缺口，不能悄悄装到官方目录。
2. 用下面第一行预览。已有受管安装将 `install` 改成 `upgrade`，保留来源时省略 `--harness-config`。后续每个管理命令使用同一个 `VIBE_HOME` 和 `--user`。项目级改用 `--project "$PROJECT"`。交互向导可直接运行 `VIBE_HOME="$ROOT" "$OMV" setup --harness --user --lang zh-CN`，按提示提供路径或输入 `manual`。

```sh
VIBE_HOME="$ROOT" "$OMV" install --user --harness-config "$CFG" --dry-run --json
VIBE_HOME="$ROOT" "$OMV" install --user --harness-config "$CFG"
VIBE_HOME="$ROOT" "$OMV" doctor --user
```

3. 先向用户反馈预览，再按第 4 节决定是否写入。检查 `harness_config`、`settings_unreadable` 和各角色的 `source`、`window_tokens`、`unknown`。支持本地普通文件，最多 4 MiB，不接受文件软链接。OMV 在本机读取指定文件，取适用上限中的较小值。向用户说明哪些窗口来自自动识别、手动设置或角色继承。只追问缺失或有冲突的值。安装记录及自动模式的钩子策略会保存绝对路径，项目共享时留意路径隐私。
4. 格式不支持、路径不可读、多个配置叠加或未识别时，先核对路径。再问 **“实际启用的模型别名和服务端当前开放的总窗口是多少 token？各角色是否共用？是否另有限制或压缩阈值？”** 不知道时明确标为暂用 128K，不能当作实测值。可把两行中的 `--harness-config "$CFG"` 都换成 `--harness-config manual --context 200k`，按需增加 `--context oracle=64k`。实际窗口小于识别值时也可保留路径并加手动上限。手动值、单次输出上限、UTF-8 字节数、压缩阈值含义不同。宿主自行管理压缩。切回官方配置用 `--harness-config vibe`，手动限制独立保留。
5. **可选的离线实测**。仅在用户授权运行可信宿主、允许本地回环且已有 Python 3.9+ 时，运行 `"$OMV" probe --harness "$EXE" --json`。`EXE` 是可执行文件路径，不含参数。使用临时 HOME、模拟配置、假密钥和 127.0.0.1 流式模型，不传用户配置给测试。宿主须支持 `-p`、`--session-id`、`--resume`、`--model` 和本地服务。临时目录不提供操作系统隔离，无法保证宿主程序遵守测试环境。严格断网时请使用只允许回环的隔离环境。安装、升级、doctor 和钩子无需 Python。
6. 逐项反馈 `checks` 和 `issues`。只有 `pass` 返回零。`partial` 说明部分通过，`fail` 表示有不符且无通过项，`unverified` 表示没有足够观测。启动失败、没有 Python 或参数不兼容时保留未验证项。探测不会证明用户的真实配置、权限、工具调用、子代理或推理质量。不要自动更改模式或放宽权限。

**实际验收**。仍执行第 5 节，使用用户的程序和启动环境，核对宿主等效入口。仅在有授权且能查看安全诊断时，核对当前模型、窗口和当前占用，检查恢复、切换小窗口以及压缩后最新约束是否保留。自动模式大约在 40%（窗口不超过 256K）提醒缩短输出，50% 收紧预算并提示交接，75% 停止可选工作。无可用占用数据时明确说明。缺少钩子时可提议 `--mode static` 并重新预览，缺少插件发现时不能宣称静态模式可以修复。报告示例为“文件通过，插件已加载，窗口 200k 来自手动限制，模拟探测 9/10，实际会话压缩待验证，下一步核对宿主钩子”。

### 选择全新安装或原位升级

- 先核对用户实际启动 Vibe 的账号和环境。Linux 可在该终端运行 `id -un`、`command -v vibe` 和 `printf '%s\n' "${VIBE_HOME:-$HOME/.vibe}"`。不要使用 sudo 或临时 HOME。记录绝对路径。离线 tar 包可将 `OMV` 设为解压目录中 `install.sh` 的绝对路径，脚本会选择架构。仅下载了单文件时直接用它。
- 用户说“升级”时，用**新包**的 `upgrade`，明确指定原目标。它只更新有安装记录的目标，拒绝降级。不要卸载旧版。保留原包和上次的选项，升级期间停止使用旧钩子的任务。若你正在负责安装的 Vibe 会话里，先报告结果并交代新会话复验步骤，不要强行结束用户的会话。
- 若用户只说“安装”，先在其指定范围预览 `install`。发现 `previous_version` 时说明已有安装，切换到下方升级流程。保留原设置的升级无需重新访谈。只有明确要求改配置时才追加相应选项并重新预览。不要把旧版的 `doctor` 或新版对旧文件的版本差异当成卸载理由。

**用户级升级示例**，项目级逐行把 `--user` 换成 `--project "$PROJECT"`。每步单独运行并检查退出码。先只运行预览。

```sh
"$OMV" upgrade --user --dry-run --json
```

检查 `previous_version`、`version`、`scope`、`directory`、`shortcut` 以及下节的设置。向用户说明“检测到 OMV 旧版本 → 新版本，目标为…，将保留…，新增或跳过…，尚未写入”。`shortcut: false` 表示快捷入口将跳过，保留已有内容，提示使用 `/omv:auto`。如果路径不符、预览失败或用户只要预览，到此停止。按用户要求等待确认。已授权且 `would_change` 为真时执行第一行，无变更则直接执行第二行。

```sh
"$OMV" upgrade --user
"$OMV" doctor --user
```

成功后再次运行同一升级预览，确认 `previous_version` 等于新版本、`would_change` 为假，核对模式、插件范围、扩展包、模型别名、token 上限和字节上限。跳到第 5 节验收。失败时报告具体步骤和路径，保留原文件。

| 遇到的问题 | 处理 |
| --- | --- |
| 找不到受管安装 | 对照原账号、VIBE_HOME、项目根目录与 `.omv-slim.json`。手动复制的安装没有记录。不要自动改用 install、切换范围或伪造记录。 |
| 已停用或扩展包不匹配 | 告知需先恢复再升级，按用户授权操作。已有扩展包请用新版 with-packs，不能擅自加 `--with none`。 |
| 本地改动、同名主代理、锁或写入失败 | 保留文件并说明冲突路径。先确认没有并发操作，再检查 `.omv-stage-*` 备份和原目标状态。不要强删锁、覆盖冲突或承诺已回滚。 |

## 3. 全新安装预览与模型信息

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
```

用户级安装时，以下每条命令都将 `--project "$PROJECT"` 替换成 `--user`。在 PowerShell 中用 `& $OMV` 调用程序。成功时标准输出为一个 JSON 对象。失败时停止，解释诊断信息，保留已有文件。

- `vibe_cli` 表示 OMV 支持的最低版本。查看 `directory`、`shortcut`、`previous_version`、`mode`、`plugin_only`、`packs`、`model_overrides`、`context_overrides`、`context_bytes`、`roles` 和 `would_change`。若 `settings_unreadable` 为真，说明本机设置未能正常读取。不要把完整配置、环境变量或对话日志贴到聊天里。
- 一个支持工具调用的会话模型即可供所有角色使用。全新安装默认省略 `--model`，每轮自动调整预算。只有明确要求分别选模时，才问对应角色在 Vibe 中的模型别名。按需加入 `--model omv=lead`、`--model fixer=code` 或 `--model oracle=review`，替换示例别名后重新预览。传入 `--model oracle=` 可恢复继承。
- 对 `unknown: true` 的不同模型各询问一次，继承角色无需重复提问。**“这个模型实际可用的上下文窗口是多少 token？可填 256k、262144、1m 等。如果不确定，可以继续自动识别，暂用 128K 保守档。”** 不能把保守档说成已检测到的上限。接受自动识别时省略 `--context`。升级时省略选项会保留原设置。
- 用户主动指定限制时，主代理用 `--context 256k`，其他角色可追加 `--context oracle=128k`、`--context fixer=64k`。已知的更小窗口优先。支持 16,000 至 100,000,000 的整数，K 和 M 为十进制。仅在用户要清除全部旧 token 限制时用 `--context auto`，单独清除某个角色可用 `--context oracle=auto`。
- 已知窗口为 200,000 token 时用 `--context 200k`，所有角色可共用一个模型。仅在用户另有文本字节限制时追加 `--context-bytes 200KiB`。向导同一行可输入 `200k bytes=200KiB`。每份摘录、简报和结果各限 204,800 个 UTF-8 字节，预算由提示引导。字节数不能直接换算成 token，字节限制不会修改服务端窗口或 Vibe 压缩阈值。预览中 `context_bytes` 为 0 表示未设置。升级默认保留，用 `--context-bytes auto` 或向导中的 `bytes=auto` 单独清除。
- Plugin 自动模式为 `--mode auto`，无法运行钩子时可选 `--mode static`。全新安装加 `--plugin-only` 不安装两个 OMV 主代理。不要擅自改变安装范围或卸载旧版。
- 核心版无需其他技能。如果旧版启用过 OMV 适配包，可用 with-packs 版保留。只有用户明确需要移除这些副本时，才加 `--with none`。用户自行安装的技能保持不变。

## 4. 执行全新安装

带完整选项重新运行 JSON 预览。告知实际目录、安装范围、模式、模型选择、窗口预算和变更，存在分歧或用户要求确认时，等待用户答复。用户只要预览时到此为止。已经授权安装且信息齐全时，移除 `--dry-run --json` 执行安装，再用相同目标运行 `doctor`。若 `would_change` 为假，可直接运行检查。

以下示例使用会话模型和自动预算，安装到指定项目。

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
```

## 5. 安装和升级都要验收并反馈

独立技能按第 2 节验收。以下为 Plugin 验收步骤。

1. **本地文件**。核对同目标 `doctor` 的退出码、版本、清单路径、`OK: … managed files verified` 和命令列表。停用提示、版本差异、文件损坏均不能报告为可用。自动模式还要看钩子可执行性。告知用户这一阶段结果，再做会话验证。
2. **加载条件**。`doctor` 会尝试 `vibe --version`，只读检查配置片段、用户配置、相关受信任项目的配置和环境开关。缺失或版本过低、`disabled_plugins`、技能过滤、同名遮盖和信任提示都要逐项反馈。退出码 0 仍可能有警告。用户级插件无需项目信任，项目级需从已信任的目标目录启动。不要更改信任、禁用列表或管理员策略。
3. **新会话**。有会话测试授权且能操作终端界面时，在实际启动环境新开普通 `vibe`，不要用旧会话、`--resume` 或 `--continue`。用 `/plugins` 核对 omv 的加载状态，在输入框打 `/omv:` 核对 auto、plan、deepwork、review、swarm 的补全。若预览为 `shortcut: true`，另核对 `/omv`。它是独立技能，单独出现不能证明插件已加载。自动模式用 `/hooks` 看 `omv:context` 和 `omv:tool-guard`，静态模式无需钩子。缺项时报告实际观察，复查启动目录、环境和开关，不要反复重装。
4. **可选试用**。获准使用已配置的离线模型后，才发送 `/omv 解释这个项目的测试入口，不修改文件`，无快捷入口时用 `/omv:auto`。完整安装还可新开 `vibe --agent omv` 或受限审阅会话 `vibe --agent omv-inspect`。仅插件安装沿用原主代理。不要试跑 Swarm。无法操作新会话或未获授权时，明确说明未验证的项目，给用户上述最短复验步骤。
5. **交付反馈**。用用户的语言填入真实结果，缺失证据写“未验证”。不贴完整配置、密钥或日志。即使中途失败也要报告已写入的内容、保留的内容和下一步。

> 已完成／未完成：全新安装或升级，旧版 → 新版及版本类型，账号范围和实际目录。
> 保留或变更：模式、主代理、模型继承、预算、适配包、快捷入口。
> 本地检查：通过／失败及警告。新会话：插件、命令、钩子分别通过／失败／未验证。模型试用：结果或未验证原因。
> 下一步：给出实际可用的启动命令和一个只读例子，或具体故障与处理建议。

## 停用、恢复与卸载

使用原安装器，按用户请求选用 `disable`、`enable` 或 `uninstall`，加上原目标 `--project DIR` 或 `--user`。先加 `--dry-run` 预览，确认目标正确后去掉该参数执行。仅预览的请求到此停止，不执行写入。停用和恢复后可用同目标的 `doctor` 查状态。停用时可直接卸载，升级前先恢复。遇到冲突请保留用户文件并报告路径。

退出使用该安装的会话，再执行操作。新开普通 Vibe 会话检查 `/plugins` 和 `/hooks`。其他范围的同名安装可能生效。安装器不会更改 Vibe 的信任或禁用策略。卸载移除经过校验的安装文件、停用副本、安装记录和有创建记录的空目录，保留用户内容、来源不明的旧目录及 Vibe 管理的共享快照和会话历史。
