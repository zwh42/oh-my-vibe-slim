# [![Oh My Vibe Slim](docs/brand/oh-my-vibe-slim.webp)](docs/brand/swift.webp)

[English](README.md) · [下载离线包](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [版本记录](CHANGELOG.md)

## 小模型和长任务

只有独立技能入口时选 Skill-only。多轮工作保留最新一行 `OMV_NOTE`，宿主丢失历史后可贴回。要求审查精确到行时，附上带行号的小段源码。

宿主能调用本地程序时，可直接使用[无插件接入示例](docs/skill_host.py)和[上下文接口](docs/adaptive-context.md#local-checkpoints)，每轮只传选中的工作流、已确认事实和必要证据。把本轮指令单独传给 `omv route` 可检查路由建议。工具权限仍由宿主执行。

持久化默认关闭。指定私有目录 `OMV_MEMORY_DIR` 后可显式调用 `omv memory`；在 Plugin 自动预算模式下，`vibe --agent omv` 也会尝试恢复短交接。再同时设置 `OMV_SPILL=1` 才启用超长纯文本 `bash`/搜索输出的脱敏溢写与纯 Go BM25 检索（`omv spill list|read|search|purge`）。`omv handoff` 可只读生成包含 Vibe 配置摘要、git 状态、检查点、验收摘要和最近溢写 ID 的确定性交接。敏感任务请勿开启。

## 先选择交付方式

1.13.0 的安装 Agent 先检查实际宿主，再按[安装指南](INSTALL.zh-CN.md)推荐交付方式。可用 `omv detect --harness /实际程序路径 --json` 对可信的兼容 CLI 做隔离回环测试，也可用 `omv detect --observations --json` 整理本机已核实的证据。探测不改部署目录。

| 已确认的能力 | 建议 | 新装参数 |
| --- | --- | --- |
| 能加载插件 | Plugin，保留命名空间命令及可选钩子 | `--delivery plugin` |
| 能发现并调用独立技能，插件未知或不可用 | Skill-only，使用宿主自身的 omv 技能调用方式 | `--delivery skill-only` |
| 两者都未确认 | 先在新会话核对一个可用入口 | 暂不推荐 |

```sh
omv install --user --delivery skill-only --context 200k --dry-run --json
omv install --user --delivery skill-only --context 200k
omv doctor --user
```

示例假设实际窗口为 200K。用户级可指定包含 `skills/` 的 `VIBE_HOME`。Skill-only 只管理一个技能目录和安装记录，支持单模型，若无法打开随附的工作流文件，也能按照入口里的简版步骤执行。`--plugin-only` 仍是 Plugin 的选项。升级默认保留现有交付方式。显式切换前用 `omv upgrade --user --delivery skill-only --dry-run --json` 检查影响。

两种入口默认按任务选步骤。修复先复现，性能优化先测基准，重构检查行为一致性，计划和审查保持只读。用户指定的方法优先，Swarm 仍仅限插件手动调用。`--mode auto` 单独控制预算。没有当前占用时，报告未知、缩短摘录、分阶段交接。自定义宿主还可接入[增量检查点与历史筛选](docs/adaptive-context.md#context-projection)。以下插件命令仅适用于 Plugin。

**Vibe 插件最低支持版本为 Mistral Vibe CLI 3.2.7。** 一个支持工具调用的模型即可。安装后，在 Vibe 里输入 **`/omv` 加上你要做的事**，也可继续用 `/omv:auto`。使用 `vibe --agent omv` 启动时也可以直接描述任务。

```text
/omv 空筛选为什么没有结果？先查原因，不要改代码
/omv:auto 修复空筛选，验证空条件返回全部记录，非空筛选保持不变
/omv:auto 审查当前改动，重点看分页是否受影响
```

每行是一个独立请求。模型根据目标选择处理方式。提问、规划和审查保持只读，明确要求修改时才动手。仍可用 `/omv:plan`、`/omv:deepwork` 或 `/omv:review` 指定工作流。组合使用时保留只读限制。只读指令的执行取决于模型，强制限制请使用宿主权限。

### 受限只读检查

完整安装后用 `vibe --agent omv-inspect` 新开会话。可指定文件或提供补丁。没有基线时只审阅现状。检查代理沿用 omv 的模型和预算设置。仅安装插件时不安装两个主代理。

配置只开放宿主可用的文件读取、搜索、技能和询问。工具菜单仍可能显示写入工具。测试覆盖编辑、写入、shell、后台进程、程序化写入、本地 MCP 以及子代理写入。宿主仍可能启动子代理，但其写入也受限。已有钩子、用户手动命令、会话存储和切换代理或权限不在保护范围内。恢复会话后请核对当前代理。普通斜杠命令不会切换权限。

### 任务怎样推进

每个验收编号先写明动作、退出状态或停止原因，再给出预期、实际观察、证据出处及结论。结论分为**已验证、失败、仅审阅、未验证、待复验**。子代理中断前留下的摘要可以提供线索，主代理须复核后才能宣布成功。

同一项在输入未变时两次遇到等价失败，即使换了工具也停止原方案。改查其他假设或报告阻塞。副作用未知时首次就先核实，输入改变后可复验。这些规则由模型执行，OMV 不在磁盘记录工具调用，也不强制判定 CI 结果。

- **明确范围。** 先查现有实现和测试。遇到会改变验收结果的决定，再问一个具体问题。已有访谈和计划可以接着用。
- **验证结果。** 为每个要求编号。修改前后对照同一检查，分别报告新增、已有和消失的问题。没有可比基线时只报告现状。交付时列出预期、实际结果、命令或文件位置。测试退出非零、未执行、零用例和修改后未复验都不能算通过。
- **及时纠偏。** 迁移、权限或公开接口变更前，先找一个会失败的例子，检查恢复办法。必要时再请只读审查代理复核。所有角色默认继承会话模型。
- **接手未完成任务。** 写入者状态不明时暂停写入。确认停止后检查已有改动，只做剩余部分。长任务会在对话中保留范围、决策、证据、待确认动作和下一步。换会话时可复制这段摘要，继续前先核对工作树和权限。

`/omv:auto` 在静态安装中也能使用。安装参数 `--mode auto` 控制上下文预算。上述工作步骤由技能指令引导。OMV 不另存会话或自动执行恢复动作。若只想由主代理处理，可在请求里加上「不调用子代理」。

### 仅显式调用的 Swarm 模式

在消息开头输入 `/omv:swarm` 并写明任务，例如 `/omv:swarm 分别检查分页和筛选条件，合并审查结论，不改代码`。仅对本次请求生效。普通对话和 `/omv:auto` 不会选择此模式。仅讨论命令时，可用反引号包住命令名。

主代理将独立问题分给只读代理，核实证据、解决分歧后统一交付。用户授权修改时也只允许一个写入者。预算只容纳一个读者时依次调查，宿主禁止委派时由主代理本地处理。无需额外模型或服务。

自动模式的钩子核对本轮用户输入的第一个词。钩子未确认时，技能要求跳过 Swarm。静态模式与手动复制安装仅靠技能指令检查命令位置。执行效果仍受模型和 Vibe 权限限制。

## 从已有版本升级

用**新版**安装器在原账号、原环境和原范围升级，无需先卸载。Linux 离线包解压后，在包含 `install.sh` 的目录运行以下命令。先看预览再决定是否写入。项目级安装把每个 `--user` 换成 `--project "$PROJECT"`，单文件下载把 `./install.sh` 换成对应程序路径。

```sh
./install.sh upgrade --user --dry-run --json
./install.sh upgrade --user
./install.sh doctor --user
```

- 核对 `previous_version`、`version`、`directory` 和 `would_change`。找不到受管安装、已停用或版本倒退时，`upgrade` 会停止。默认保留模型、窗口、字节上限、模式和仅插件设置，已启用适配包请用新版 with-packs。交互向导 `setup --lang zh-CN` 也会识别已有版本。
- `/omv` 是安装器在同范围 `skills/omv/SKILL.md` 生成的独立快捷技能，与 `/omv:auto` 共用工作流。目标被占用或技能父目录为软链接时保留原状，预览显示 `shortcut: false`，请用 `/omv:auto`。手动复制插件也只提供带前缀的命令。仅在 Vibe 菜单关闭插件仍可能看见快捷技能，完整停用请用安装器。
- 新开普通 `vibe` 会话，在 `/plugins` 中确认 omv 已加载，输入 `/omv:` 核对补全。用户级安装无需信任项目，启动与安装必须使用同一账号和 VIBE_HOME。项目级安装从已信任的项目根目录启动。详见[安装验收和排障](INSTALL.zh-CN.md)。
- 可以直接告诉 Agent：“请阅读 INSTALL.zh-CN.md，离线升级当前用户的 OMV，保留设置。先报告版本、目录和变更，完成后反馈文件检查、插件加载、命令和钩子的验证结果，未实测项请注明。”

## 停用、恢复或卸载

退出正在使用 OMV 的会话，在项目根目录用原安装器执行所需的一条命令。`$OMV` 是安装器路径。用户级安装加 `--user`，指定项目用 `--project DIR`，各操作均可加 `--dry-run` 预览。

```sh
"$OMV" disable     # 暂停使用，保留所有设置
"$OMV" enable      # 原样恢复，无需重装
"$OMV" uninstall   # 启用或停用时均可直接卸载
```

- 停用会把受管快捷技能移到 `.omv-slim-shortcut`，把插件和可选主代理移到所选 Vibe 目录的 `.omv-slim-plugin`、`.omv-slim-agent` 和 `.omv-slim-inspect`。用 `doctor` 查本地状态，升级前先恢复。新开普通 Vibe 会话，用 `/plugins` 和 `/hooks` 核对。运行中的会话保留原钩子。项目副本会遮盖同名用户副本，停用一处可能露出另一处。
- 卸载删除经校验的受管文件、停用副本、安装记录及由本次安装创建且仍为空的目录。原有目录、旧版未记载归属的目录、用户文件和 Vibe 的共享会话快照会保留。手动复制的安装需手动移除。

## 让 Agent 帮你安装

把解压后的离线包或本仓库交给 Agent。两者的根目录都包含 [AGENTS.md](AGENTS.md)、[中文安装指南](INSTALL.zh-CN.md) 和[英文安装指南](INSTALL.md)。可以直接复制下面这段话。

> 请阅读 INSTALL.zh-CN.md，帮我离线安装 Oh My Vibe Slim。如果我没指定安装位置，请先问我。自动识别各模型的上下文窗口，只询问无法识别的部分。展示方案，等我确认后安装并运行 doctor。

Agent 可以通过 `install --project "/项目绝对路径" --dry-run --json` 或 `install --user --dry-run --json` 只读预览。窗口未知时暂用 128K 保守档。安装指南留在发行包里，项目原有的 Agent 规则保持不变。

如果只有 Linux x86-64 单文件，请先按[下文](#linux)校验并赋予执行权限。第一条命令输出同一份指南，第二条启动中文交互向导。ARM64 将程序名改为 `omv-linux-arm64`。

```sh
./omv-linux-amd64 guide zh-CN
./omv-linux-amd64 setup --lang zh-CN
```

向导会询问项目根目录或 `user`。查看窗口识别结果后，可回车保留，或输入 `256k oracle=128k` 等上限。确认前不会写入文件。仅预览可加 `--dry-run`。

## 使用自定义宿主

把[安装指南](INSTALL.zh-CN.md)交给目标机上的 Agent。告诉它实际启动程序、包含 `plugins/` 的目录、配置文件绝对路径和未识别的有效窗口。无需发源码、密钥或配置正文。Linux 用户级向导示例使用解压包中的 `install.sh`。

```sh
VIBE_HOME="/宿主根目录" ./install.sh setup --harness --user --lang zh-CN
./install.sh probe --harness "/宿主程序绝对路径" --json
```

第一行接受 TOML 或 JSON 路径，也可以输入 `manual` 再填 `200k` 等实际 token 数。升级沿用来源和手动限制。第二行是可选的独立测试，需要 Python 3.9+ 和可信的 宿主程序。用临时配置和回环模拟模型验证命令、钩子、窗口切换、压力和压缩恢复。请另在实际新会话验收。宿主没有标准会话摘要时，可接入[逐轮用量接口](docs/adaptive-context.md#custom-harnesses)。

## Linux

下表链接指向最新发布版。`/omv:auto` 需要 OMV 1.7.0 或更新版本。核心版提供 64 位静态链接的独立安装器。在目标机执行 `uname -m`，按下表下载对应程序和校验文件。离线机器只需拷入这两个文件。安装无需联网、解压、root 权限或额外运行时。

| `uname -m` 输出 | 安装程序 | 校验文件 |
| --- | --- | --- |
| `x86_64` | [omv-linux-amd64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64.sha256) |
| `aarch64` 或 `arm64` | [omv-linux-arm64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64.sha256) |

在两个文件所在目录运行以下命令，先把 `PROJECT` 改为已有项目路径。安装后请保留程序，便于检查、升级和卸载。Linux 离线环境如仅有 `tar` 与 `gzip`（无需 `unzip`、静态链接无 glibc 依赖、支持标准 x86-64 与 ARM64），也可直接下载 `oh-my-vibe-slim-1.13.0-linux-offline.tar.gz`（或扩展版 `oh-my-vibe-slim-1.13.0-linux-with-packs-offline.tar.gz`）及对应 `.sha256`，解压后运行 `./install.sh install --project "$PROJECT"`。

```sh
PROJECT="$HOME/Projects/my-app"
(
  set -e
  case "$(uname -m)" in
    x86_64) OMV=omv-linux-amd64 ;;
    aarch64|arm64) OMV=omv-linux-arm64 ;;
    *) echo "暂不支持此架构" >&2; exit 1 ;;
  esac
  sha256sum -c "$OMV.sha256"
  chmod u+x "$OMV"
  "./$OMV" install --project "$PROJECT"
  "./$OMV" doctor --project "$PROJECT"
  cd "$PROJECT"
  vibe --agent omv
)
```

- 最后一行启动 Vibe，需要另行准备 CLI 和模型。进入已信任的项目后，用 `/hooks` 查看 `omv:context`，然后试用 `/omv:auto 解释这个项目的测试入口，不修改文件`。
- 如需安装到当前用户目录，两条命令都用 `--user` 替换 `--project "$PROJECT"`，目标为 `$VIBE_HOME` 或 `~/.vibe`。卸载时用 `uninstall` 并保持同一目标。
- 若 `doctor` 提示钩子缺少执行权限，可重新运行 `install` 修复。若项目在 `noexec` 分区，请在允许执行程序的用户目录安装，或在安装命令上加 `--mode static` 使用无钩子的静态模式。安装器本身也应放在允许执行程序的位置。
- 核心版和扩展版均在原生 Ubuntu 24.04 x86-64、ARM64 环境验证。离线安装测试使用独立网络命名空间，集成测试使用真实 Vibe CLI 和本地模拟模型。如果需要扩展版，请选择 with-packs 压缩包内相应架构的程序。

## 从离线压缩包安装

**推荐独立核心版。** `/omv:auto`、规划、开发、审查、两个专用子代理和上下文自适应都可独立工作。默认包不内嵌第三方技能，构建、安装和运行均无需其他技能。用户已有的技能仍可显式组合调用。

如果旧版本启用过 OMV 适配包，使用核心版执行 `install --with none` 可移除 OMV 管理的适配副本，保留模型、上下文配置和自行安装的外部技能。省略此参数时核心版会在改动前停止。如需保留适配包，请用下方的扩展版升级。

请下载 `oh-my-vibe-slim-1.13.0-offline.zip` 及配套的 `.sha256` 文件，传到目标机。GitHub 自动生成的源码压缩包不含安装器。macOS 可在解压前运行以下命令。Linux 可使用 `sha256sum -c`（或改用 `oh-my-vibe-slim-1.13.0-linux-offline.tar.gz` 配合 `tar -xzf`），Windows 可用 `Get-FileHash` 对照校验值。也可通过包管理器直接运行内嵌静态二进制的安装器（安装阶段不联网下载）：
- **PyPI / Python**：`uvx oh-my-vibe-slim install --project "$PROJECT"` 或 `pip install oh-my-vibe-slim && omv install --project "$PROJECT"`
- **npm / Node**：`npx oh-my-vibe-slim install --project "$PROJECT"`（npmjs.org）或 `npx @zwh42/oh-my-vibe-slim install --project "$PROJECT"`（GitHub Packages）
- **Go**：`go install github.com/zwh42/oh-my-vibe-slim@latest`

```sh
shasum -a 256 -c oh-my-vibe-slim-1.13.0-offline.zip.sha256
unzip oh-my-vibe-slim-1.13.0-offline.zip
cd oh-my-vibe-slim-1.13.0-offline
```

| 系统 | Apple 芯片或 ARM64 | Intel 或 AMD x64 |
| --- | --- | --- |
| macOS | omv-darwin-arm64 | omv-darwin-amd64 |
| Linux | omv-linux-arm64 | omv-linux-amd64 |
| Windows | omv-windows-arm64.exe | omv-windows-amd64.exe |

以 Apple 芯片的 Mac 为例，把项目路径改成已有项目的根目录。安装器未做发行商签名。如设备限制执行，可使用下方手动安装方式。

```sh
OMV="$PWD/bin/omv-darwin-arm64"
PROJECT="$HOME/Projects/my-app"
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
cd "$PROJECT"
vibe --agent omv
```

Windows PowerShell 示例为 `./bin/omv-windows-amd64.exe install --project C:\work\my-app`。各平台安装器可独立运行，Vibe 宿主仍需支持目标系统。

在已信任的项目里开启新会话，用 `/plugins` 确认已加载 `omv`，输入 `/omv:` 查看命令。默认安装到当前目录的 `.vibe/`。需要为当前用户安装时，每条命令都用 `--user` 替代 `--project DIR`，优先读取 `VIBE_HOME`，默认使用 `~/.vibe`。

**离线范围**。核心版安装器内嵌 10 个原始文件，另按条件生成快捷技能，扩展版额外内嵌可选适配包。安装不联网，无需运行时、包管理器、MCP 服务或密钥。Vibe CLI、推理服务与模型权重单独准备。如需断网运行模型，请在 Vibe 中配置支持工具调用的本地模型，并检查宿主的网络设置。插件不会替宿主禁用网络。

## 配合其他技能使用

把已安装的技能和 `/omv:auto` 写在同一条消息里，用空格分隔。按 Vibe 斜杠菜单显示的确切名称输入。以下示例分别使用 [pstack](https://github.com/cursor/plugins/tree/main/pstack/skills/poteto-mode)、[Matt Pocock 的技能](https://github.com/mattpocock/skills)和 [Superpowers](https://github.com/obra/superpowers)。

```text
/omv:auto /poteto-mode 找出导入变慢的原因，先给出证据
/omv:auto /grill-me 帮我确定缓存失效的边界，先不实现
/omv:auto /test-driven-development 修复分页遗漏最后一条的问题
```

如果菜单显示 `/pstack:poteto-mode` 或 `/superpowers:test-driven-development`，请用带前缀的名称。OMV 沿用所选方法的访谈、确认步骤、测试顺序和审查格式，只补缺少的步骤。目标明确时无需再选择模式。建议每次只选一种负责同一步骤的方法。

外部技能由用户自行安装。部分入口还会引用其他技能、文件或专用工具，例如 `grill-me` 需要 `grilling`。缺少必需条件时应说明并暂停相应步骤。核心版和下方的精选扩展包都不包含完整的第三方工具链。

**仅当需要下表中的九个额外命令时**，下载扩展版 `oh-my-vibe-slim-1.13.0-with-packs-offline.zip`（Linux 可选 `oh-my-vibe-slim-1.13.0-linux-with-packs-offline.tar.gz`）及校验文件。将 `OMV` 指向扩展版压缩包中的安装器。运行 `"$OMV" version` 可查看版本类型。安装目标与上次相同。

```sh
"$OMV" install --project "$PROJECT" --with all
"$OMV" doctor --project "$PROJECT"
```

| 可选包 | 命令 | 用途 |
| --- | --- | --- |
| [pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack) | `/omv:pstack-sharpen`、`/omv:pstack-tdd`、`/omv:pstack-prove` | 澄清目标、复现缺陷、核验真实结果 |
| [Matt Pocock](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) | `/omv:matt-grilling`、`/omv:matt-tdd`、`/omv:matt-code-review` | 需求访谈、按行为逐项测试、分别审查代码规范与需求 |
| [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | `/omv:ponytail`、`/omv:ponytail-review`、`/omv:ponytail-audit` | 最小完整实现、补丁审查、仓库审计 |

重启会话后即可组合使用。下面每行是独立示例。

```text
/omv:auto /omv:matt-grilling 先讨论缓存失效策略，暂不改代码
/omv:auto /omv:pstack-tdd /omv:ponytail 用最小改动修复空筛选条件的回归问题
/omv:auto /omv:matt-code-review 对照 main 和 docs/cache.md 审查本次修改
/omv:auto /omv:ponytail-review 检查补丁有没有不必要的复杂度
```

- 扩展版默认也只启用核心功能。`--with pstack,matt` 会将选择替换为指定的两个包，`--with all` 启用三个，`--with none` 移除可选包。升级省略该参数时保留上次选择。`doctor` 可列出已安装的 OMV 命令。
- 九个适配技能都需要用户显式调用。一个任务建议只选一种 TDD 方法。输入「停止 Ponytail」可结束该模式。主代理沿用选定的工作流，把约束传给子代理，自己运行检查。组合命令不扩大权限，原有只读要求仍然适用。
- 三个精选包只含适配过的 Markdown、参考资料和许可文件。命令已加命名空间，依赖本地资料。未引入其他宿主专属的安装器、云端代理或会话钩子。原始版本和 MIT 许可见 [pstack](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/pstack/licenses/pstack.txt)、[Matt Pocock](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/matt/licenses/matt.txt) 和 [Ponytail](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/ponytail/licenses/ponytail.txt)。已有的外部技能可能有自己的运行要求。

### 不运行安装器

将 `payload/plugins/omv/` 整个目录复制到项目的 `.vibe/plugins/omv/`。需要主代理时，再将 `payload/agents/` 中的 `omv.toml` 和 `omv-inspect.toml` 复制到 `.vibe/agents/`。先创建缺失的父目录，遇到重名文件时停止。手动安装扩展版中的可选包时，还需将相应 `extras/<包名>/` 下的 `skills` 和 `licenses` 合并到 `.vibe/plugins/omv/` 中，保留已有文件。手动安装没有安装记录，后续更新和卸载也需手动完成，卸载时只移除手动复制的文件。

## 上下文窗口

**默认每轮自动调整，换模型无需重装。** 安装后开启新会话，通过 `/hooks` 查看 `omv:context`。详见[英文自适应配置指南](docs/adaptive-context.md)。

| 窗口（token） | 同时只读调查数上限 | 每份简报目标 | 每份返回摘要目标 |
| --- | ---: | ---: | ---: |
| 小于 128K | 1 | 512 | 320 |
| 128K 至不足 200K | 1 | 1,024 | 512 |
| 200K 至不足 256K | 1 | 1,024 | 512 |
| 256K 至不足 512K | 2 | 2,048 | 1,024 |
| 512K 至不足 1M | 3 | 4,096 | 1,536 |
| 1M 及以上 | 4 | 6,144 | 2,048 |

OMV 优先采用 Vibe 会话索引记录的当前模型。本地配置的 `max_context_length` 和匹配的会话模型信息同时可用时取较小值，两者缺失时再查内置版本信息。未知窗口使用 128K 档。主代理和子代理交接时取双方较小预算。并行数是上限。默认逐项处理，只有相互独立的只读调查才考虑并行。预算由提示词引导，自动压缩由 Vibe 管理。

每轮开始时，OMV 根据上一次记录的上下文用量重新计算。达到 50% 降一档，并提醒主代理为未完成的工作留下交接摘要，达到 75% 使用最小档，用量回落后可以恢复。例如窗口为 256,000 token 的模型，已用 140,000 时会降至 128K 档，已用 192,000 时采用最小档。没有用量信息时按基础档工作。

**单模型 200K 窗口。** 若确认窗口为 200,000 token，向导输入 `200k`，或用 `install --context 200k`。已用 100,000 token 时，简报和结果目标分别降到 512 和 320 token。已用 150,000 时跳过可选工作。已知的更小窗口优先。

**可选字节限制与补丁摘要。** 另有文本大小要求时追加 `--context-bytes 200KiB`，向导可在同一行输入 `200k bytes=200KiB`。每份摘录、简报和返回结果各以 204,800 个 UTF-8 字节为上限。提示只引导模型，不修改用户消息或 Vibe 窗口，也不在字节与 token 间换算。要严格限制某一份日志，可用 `omv clip [--bytes 16KB] [--head-tail] < log.txt`（`--head-tail` 保留约 20% 头部与 80% 尾部报错，发生截断会返回非零退出码）。审查补丁前可用 `omv diff-summary [--bytes 32KB] < patch.diff` 生成带字节上限的变更摘要。

**离线验收。** 可选命令 `omv stamp` 和 `omv evidence` 无需安装即可[按编号核对证据和比较诊断](docs/evidence.md)。可以识别检查后输入发生变化、重复失败和状态未知的操作。

仅在明确需要切换到自动模式并清除所有手动窗口和字节限制时，在目标项目根目录运行以下命令。常规升级请保留原设置。

```sh
"$OMV" install --mode auto --context auto --context-bytes auto
"$OMV" doctor
vibe --agent omv
```

- 可用 `install --context 256k --context oracle=128k` 限制工作窗口，已知的更小模型上限优先。K 和 M 按十进制计算，也可以传入 `262144` 等精确值。`--context oracle=auto` 只清除一个角色的上限。`doctor` 预览本地基础档，运行时以实际会话为准。
- 自动模式在插件内安装独立程序和 `pre_agent` 钩子。启动超时上限为 10 秒。升级请用新版安装器对原目标运行 `upgrade`，然后开启新会话。钩子收到 Vibe 提供的事件，按需读取本机配置和本轮或父会话的 `listing-summary.json`。默认不保存用户输入，不读取会话日志正文，不联网。开启本地记忆后，模型的短交接可能包含输入原文。普通主代理仅在显式使用 OMV 核心工作流时收到预算。无法读取会话信息时退回本地配置，钩子不可用时使用 128K 或手动设置的更小上限作为文本预案。
- macOS 和 Linux 上的钩子会引用本机程序的绝对路径。请勿把机器相关文件提交到共享仓库。项目移动后重新运行安装器。若只允许文本插件，可用 `install --mode static`，该模式在安装时固定预算，保留 1.2 的按别名压缩策略。手动复制文件时使用 128K 档。

## 模型与维护

只有需要为角色单独指定模型时才用 `--model`。下例在项目根目录执行，请将别名换成已在 Vibe 中配置的模型。主代理对应 `omv`，实现代理对应 `fixer`，审查代理对应 `oracle`。别名留空时恢复继承，Vibe 在会话启动时校验模型是否可用。

```sh
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
```

- 首次安装加 `--plugin-only` 可保留原主代理，只安装插件。若要增减主代理，请先卸载。升级请用新版的 `upgrade` 并明确指定原目标。
- 启用时安装器管理 Vibe 目录下的 `plugins/omv/`、成功生成的 `skills/omv/`、可选的 `agents/omv.toml`、`agents/omv-inspect.toml` 和安装记录 `.omv-slim.json`。不会改动用户的 `config.toml`、凭据、批准策略和其他插件。遇到本地修改会停止，请先备份改动并恢复原安装文件。迁移时请保留安装记录。
- `doctor` 校验本地文件、尝试运行 `vibe --version` 并提示信任和加载条件，不启动模型会话。退出码 0 仍需查看警告。若安装被强制打断，请先确认没有其他安装进程，检查 `.omv-stage-*` 目录中的备份，必要时恢复文件，再移除空的 `.omv-slim.lock` 目录。

## 工作方式与限制

内置 `explore` 查找仓库证据，`omv:fixer` 可读写和编辑文件，`omv:oracle` 只允许读取文件。主会话负责测试、外部工具和最终验收。单写入者、指定文件范围和只读工作流由提示词引导，关键限制应通过 Vibe 权限和 CI 落实。

[子代理权限](https://docs.mistral.ai/vibe/code/cli/agents)受父会话限制。MCP、连接器和插件工具由主代理调用，只传递必要的脱敏证据。缺少必需技能、授权或用户回答时，标明未验证的步骤。禁用委派时由主代理直接完成可做的工作。非交互模式无法回答审批提示。技能的 `allowed-tools` 不构成权限限制。

[离线运行指南](https://docs.mistral.ai/vibe/code/cli/offline-models)要求另行检查本地推理、流式用量统计、遥测、更新与外部工具。用户级钩子不读取当前项目配置。宿主策略可能限制技能、工具和并行数，请以实际会话为准。

OMV 使用 Vibe 原生[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[代理](https://docs.mistral.ai/vibe/code/cli/agents)和[技能](https://docs.mistral.ai/vibe/code/cli/skills)。插件接口仍在实验阶段。开发及测试命令见 [英文说明](README.md#development)。集成测试使用本地模拟模型，验证接口和调度，不衡量真实模型的分工质量或成本。

## 致谢

OMV 基于 [Mistral Vibe CLI](https://github.com/mistralai/mistral-vibe) 开发。感谢以下项目的维护者和贡献者。

| 参考项目 | 对 OMV 的启发 |
| --- | --- |
| [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) | 保持角色分工轻量，简单任务由主代理直接完成。 |
| [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode) 和 [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex) | 只追问会改变方案的问题，区分已有失败和新增失败，及时停止无效重试。 |
| [Oh My Pi](https://github.com/can1357/oh-my-pi) | 在高风险决策前找一个反例，审查时优先报告新增诊断，隔离子代理上下文并借鉴溢写回查思路（不引入原始日志改写或位图分叉）。 |
| [context-mode](https://github.com/mksglu/context-mode) | 仅作架构思路参考（ELv2，依赖 Node.js `>=24.15.0` / `node:sqlite`）：启发了复用 Vibe 原生 `run_typescript` 过滤大输出与独立纯 Go 可选 BM25 溢写检索。OMV 不打包其源码或运行时。 |
| [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code) | 分开记录任务执行情况与验收证据，恢复时只补未完成的部分。 |
| [Superpowers](https://github.com/obra/superpowers) 和 [Get Shit Done](https://github.com/gsd-build/get-shit-done)（现为 [GSD Core](https://github.com/open-gsd/gsd-core)） | 先复现故障，修复后重新取证，暂停时留下简短交接说明。 |

可选的 `with-packs` 扩展版改编了 [Cursor pstack](https://github.com/cursor/plugins/tree/main/pstack)、[Matt Pocock 的技能库](https://github.com/mattpocock/skills)和 [Ponytail](https://github.com/DietrichGebert/ponytail) 的部分技能。各包随附来源版本和许可证。两个版本均使用 [Go](https://github.com/golang/go) 和 [BurntSushi/toml](https://github.com/BurntSushi/toml)。
