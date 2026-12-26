# [![Oh My Vibe Slim](docs/brand/oh-my-vibe-slim.webp)](docs/brand/swift.webp)

<div align="center">

**面向 [Mistral Vibe CLI](https://github.com/mistralai/mistral-vibe) 的离线优先自适应工作流插件与零依赖静态安装器**

[![Release](https://img.shields.io/github/v/release/zwh42/oh-my-vibe-slim?style=flat-square&color=orange)](https://github.com/zwh42/oh-my-vibe-slim/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/zwh42/oh-my-vibe-slim/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/zwh42/oh-my-vibe-slim/actions/workflows/ci.yml)
[![npm](https://img.shields.io/npm/v/oh-my-vibe-slim?style=flat-square&logo=npm&logoColor=white&color=CB3837)](https://www.npmjs.com/package/oh-my-vibe-slim)
[![PyPI](https://img.shields.io/pypi/v/oh-my-vibe-slim?style=flat-square&logo=pypi&logoColor=white&color=3775A9)](https://pypi.org/project/oh-my-vibe-slim/)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/zwh42/oh-my-vibe-slim)
[![Mistral Vibe](https://img.shields.io/badge/Mistral%20Vibe-%3E%3D3.2.7-FA520F?style=flat-square)](https://github.com/mistralai/mistral-vibe)
[![License: MIT](https://img.shields.io/github/license/zwh42/oh-my-vibe-slim?style=flat-square&color=2EA44F)](https://github.com/zwh42/oh-my-vibe-slim/blob/main/LICENSE)

[English](README.md) · **简体中文** · [安装指南](INSTALL.zh-CN.md) · [自适应上下文](docs/adaptive-context.md) · [下载离线包](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [版本记录](CHANGELOG.md)

</div>

> [!NOTE]
> **Vibe 插件最低支持版本：** Mistral Vibe CLI **3.2.7**。只需一个支持工具调用的模型即可运行，无需额外模型、云服务或外部运行时。

## Oh My Vibe Slim 是什么？

**Oh My Vibe Slim (OMV)** 是面向 **Mistral Vibe CLI**（及兼容独立技能宿主）的轻量工作流插件与技能套件。它为主代理提供任务自动路由、只读规划与审查、按需求编号的证据核验、可选专用子代理以及每轮自适应上下文预算管理——全部打包在零依赖的单个静态 Go 可执行文件中，支持完全离线安装。

### 核心亮点

- **统一入口，规范路由** — 输入 `/omv`（或 `/omv:auto`）加任务描述。提问、规划和审查保持只读；修复先复现；性能优化先测基准；重构核对行为一致性。
- **双模式离线交付** — 支持完整 **Plugin**（命名空间命令、专用子代理与自适应钩子），以及面向无插件宿主的 **Skill-only** 独立技能模式。
- **自适应上下文与溢写回查** — 根据当前模型窗口与实时占用动态缩放简报/结果预算和只读并发上限；内置 `omv clip`、`omv diff-summary`、`omv handoff`，并支持默认关闭的私有 `omv memory` 与纯 Go BM25 `omv spill`。
- **单模型与离线环境友好** — 单个支持工具调用的模型即可工作（可选按角色 `--model` 指定别名）。Linux（`x86_64`/`arm64`）、macOS 与 Windows 静态安装器均无需联网、root 权限或运行时依赖。
- **安全可逆的生命周期** — 支持 `--dry-run --json` 预览、`doctor` 体检、保留设置的 `upgrade`、无损 `disable`/`enable` 和干净 `uninstall`。绝不修改 `config.toml`、凭据或审批策略。

---

## 快速开始

### 1. 让 Agent 帮你安装

把解压后的离线包或本仓库交给 Agent（根目录包含 [AGENTS.md](AGENTS.md)、[INSTALL.zh-CN.md](INSTALL.zh-CN.md) 与 [INSTALL.md](INSTALL.md)），直接复制下面这段话：

```text
请阅读 INSTALL.zh-CN.md，帮我离线安装 Oh My Vibe Slim。如果我没指定安装位置，请先问我。自动识别各模型的上下文窗口，只询问无法识别的部分。展示方案，等我确认后安装并运行 doctor。
```

### 2. 通过包管理器安装（内置静态二进制）

以下包管理器均直接分发预编译静态二进制，**安装阶段不联网下载**：

```sh
# PyPI / Python（uvx 或 pip）
uvx oh-my-vibe-slim install --project "$PROJECT"
# 或：pip install oh-my-vibe-slim && omv install --project "$PROJECT"

# npm / Node
npx oh-my-vibe-slim install --project "$PROJECT"
# 或 GitHub Packages：npx @zwh42/oh-my-vibe-slim install --project "$PROJECT"

# Go
go install github.com/zwh42/oh-my-vibe-slim@latest
```

> [!TIP]
> 如需安装到当前用户目录（`$VIBE_HOME` 或 `~/.vibe`），将每条命令中的 `--project "$PROJECT"` 替换为 `--user`。加上 `--dry-run --json` 可先只读预览，或运行 `omv setup --lang zh-CN` 启动中文交互向导。

### 3. 通过独立二进制或离线压缩包安装

断网环境请从 [GitHub Releases](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) 下载对应平台的静态安装器或离线包及 `.sha256` 校验文件（**日常使用推荐独立核心版**）：

| 平台 | Apple 芯片 / ARM64 | Intel / AMD x64 |
| --- | --- | --- |
| **Linux（单文件）** | [omv-linux-arm64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64) ([SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-arm64.sha256)) | [omv-linux-amd64](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64) ([SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/latest/download/omv-linux-amd64.sha256)) |
| **macOS（ZIP 内）** | `bin/omv-darwin-arm64` | `bin/omv-darwin-amd64` |
| **Windows（ZIP 内）** | `bin/omv-windows-arm64.exe` | `bin/omv-windows-amd64.exe` |

<details>
<summary><b>Linux 离线一键校验安装脚本与 tar.gz 离线包说明</b></summary>

在目标机执行 `uname -m`，拷入对应单文件与 `.sha256` 后运行：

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

- 如环境仅有 `tar` 与 `gzip`（无需 `unzip`、静态链接无 glibc 依赖、支持标准 x86-64 与 ARM64），可下载 `oh-my-vibe-slim-1.14.0-linux-offline.tar.gz`（或扩展版 `-with-packs`）及 `.sha256`，解压后运行 `./install.sh install --project "$PROJECT"`。
- 单文件可直接输出离线指南或启动向导：`./omv-linux-amd64 guide zh-CN` 或 `./omv-linux-amd64 setup --lang zh-CN`。
- 若项目位于 `noexec` 分区，请改用 `--user` 安装到可执行分区，或加 `--mode static` 使用无钩子静态模式。
- 核心版和扩展版均在原生 Ubuntu 24.04 x86-64 与 ARM64 环境通过隔离网络命名空间及真实 Vibe CLI 集成测试。

</details>

<details>
<summary><b>全平台离线 ZIP（macOS / Windows / Linux）与手动复制安装</b></summary>

下载 `oh-my-vibe-slim-1.14.0-offline.zip` 及配套 `.sha256`（GitHub 自动生成的源码包不含安装器）。解压前校验哈希（macOS 用 `shasum -a 256 -c`，Linux 用 `sha256sum -c`，Windows 用 `Get-FileHash`）：

```sh
OMV="$PWD/bin/omv-darwin-arm64"
PROJECT="$HOME/Projects/my-app"
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
cd "$PROJECT"
vibe --agent omv
```

Windows PowerShell 示例：`./bin/omv-windows-amd64.exe install --project C:\work\my-app`。安装器未做发行商签名。

**离线范围：** 核心版安装器内嵌 10 个原始文件并按条件生成快捷技能，安装过程无需联网、运行时、包管理器、MCP 服务或密钥。Vibe CLI 与本地/远端模型需另行配置。

**不运行安装器（手动复制）：** 将 `payload/plugins/omv/` 复制到 `.vibe/plugins/omv/`，可选将 `payload/agents/` 中的 `omv.toml` 与 `omv-inspect.toml` 复制到 `.vibe/agents/`。扩展包需合并对应 `extras/<包名>/skills` 与 `licenses`。手动安装无安装记录，默认使用 128K 预算档。

</details>

### 4. 在新 Vibe 会话中使用

在已信任的项目中开启**新会话**，用 `/plugins` 确认已加载 `omv`（用 `/hooks` 查看 `omv:context`），然后输入 **`/omv` 加任务描述**（也可使用 `/omv:auto`，或直接运行 `vibe --agent omv` 描述任务）：

```text
/omv 空筛选为什么没有结果？先查原因，不要改代码
/omv:auto 修复空筛选，验证空条件返回全部记录，非空筛选保持不变
/omv:auto 审查当前改动，重点看分页是否受影响
```

---

## 选择交付方式（Plugin vs Skill-only）

OMV 会先检查实际宿主能力再推荐方案。可用 `omv detect --harness /实际程序路径 --json` 对可信兼容 CLI 做隔离回环探测，或用 `omv detect --observations --json` 整理本机已核实的证据。探测不改动部署目录。

| 已确认的宿主能力 | 建议交付方式 | 新装参数 |
| --- | --- | --- |
| 能加载插件 | **Plugin** — 命名空间命令、专用子代理与可选钩子 | `--delivery plugin` |
| 能发现并调用独立技能（插件未知或不可用） | **Skill-only** — 仅管理单技能目录与安装记录 | `--delivery skill-only` |
| 两者均未确认 | 先在新会话核对一个可用入口 | *(暂不推荐)* |

```sh
# 示例：200K 窗口的 Skill-only 用户级安装
omv install --user --delivery skill-only --context 200k --dry-run --json
omv install --user --delivery skill-only --context 200k
omv doctor --user
```

Skill-only 仅需单模型，不依赖插件、钩子、外部技能或子代理——即使宿主无法读取随附工作流文件也能按入口简版步骤执行。升级默认保留当前交付方式；显式切换前可用 `omv upgrade --user --delivery skill-only --dry-run --json` 预览影响。

<details>
<summary><b>小模型、长任务与自定义宿主接入</b></summary>

- **仅独立技能宿主：** 多轮工作保留最新一行 `OMV_NOTE`，宿主丢失历史时贴回；需要精确到行审查时附上带行号源码片段。
- **可调用本地命令的宿主：** 直接使用[无插件接入示例](docs/skill_host.py)配合[上下文接口](docs/adaptive-context.md#local-checkpoints)与[增量检查点与历史筛选](docs/adaptive-context.md#context-projection)，每轮仅传递选中工作流、已确认事实与必要证据。单独传入当前指令给 `omv route` 可查看路由建议。
- **自定义宿主向导与隔离探测：**
  ```sh
  VIBE_HOME="/宿主根目录" ./install.sh setup --harness --user --lang zh-CN
  ./install.sh probe --harness "/宿主程序绝对路径" --json
  ```
  向导支持 TOML/JSON 配置路径或 `manual` + 实际 token 数（如 `200k`）。可选 `probe` 需 Python 3.9+ 与可信宿主程序，通过回环模拟模型验证命令、钩子、压力与压缩恢复。无标准会话索引的宿主可接入[逐轮用量接口](docs/adaptive-context.md#custom-harnesses)。

</details>

---

## 代理分工与工作流

### 角色分工

所有角色默认继承当前会话模型。若只想由主代理处理，在请求里加上「不调用子代理」即可。

| 角色 / 代理 | 权限范围 | 职责 |
| --- | --- | --- |
| **`omv`**（主代理） | 父会话权限 | 任务路由协调、运行测试与外部工具、最终核验交付 |
| **`omv-inspect`**（主代理） | 受限只读配置 | 审阅文件或补丁（`vibe --agent omv-inspect`） |
| **`explore`**（内置） | 只读 | 代码库侦察与证据搜集 |
| **`omv:fixer`**（子代理） | 读 / 编辑 / 写入 | 在单写入者约束下完成聚焦实现 |
| **`omv:oracle`**（子代理） | 只读 | 高风险反例复核与代码审查（单次 `<=3` 次读工具预算、`[blocker]`/`[concern]`/`[nit]` 分级、按需读取 `WATCHDOG.md`） |

> [!TIP]
> **仅审查时加载的红线清单（`WATCHDOG.md` / `.vibe/omv-watchdog.md`）：** 把项目级审查红线放进 `.vibe/omv-watchdog.md` 或 `WATCHDOG.md`，避免膨胀 `AGENTS.md`。OMV **只在** `/omv:review`、`omv-inspect` 与 `omv:oracle` 简报中按需读取（脱敏并头尾截断），绝不占用日常编码轮次上下文。

### 命令与工作流

| 命令 | 模式 | 用途 |
| --- | --- | --- |
| `/omv` · `/omv:auto` | 自动路由 | 按任务意图选择流程；提问、规划与审查默认保持只读 |
| `/omv:plan` | 只读 | 澄清范围、核对代码与测试，输出可执行方案 |
| `/omv:deepwork` | 授权修改 | 端到端实现并按需求编号逐项验证 |
| `/omv:review` | 只读 | 审查补丁或文件，输出带编号的证据与回归检查 |
| `/omv:swarm` | 仅显式调用 | 多只读代理并行调研 + 单授权写入者（仅 Plugin 模式） |

### 任务推进规则

- **明确范围：** 先查现有实现和测试，只在决定会影响验收时追问一个具体问题；复用已有访谈和计划。
- **验证结果：** 为每个需求编号，修改前后对照同一检查，区分新增、已有与已解决的问题。每项写明动作、退出/停止原因、预期与实际观察、证据出处及结论（**已验证、失败、仅审阅、未验证、待复验**）。非零退出、跳过运行、零用例和修改后未复验均不算通过。
- **两次失败止损：** 输入未变时同一项遇到两次等价失败（即使更换工具）立即停止原方案，调整假设或报告阻塞；副作用不明时先核实再重试。
- **风险与接手：** 迁移、权限或公开接口变更前先找反例并确认恢复路径；写入者状态不明时暂停写入，核对已有改动后只补剩余部分；长任务在对话中留下可复制的交接摘要。

<details>
<summary><b>受限只读检查（<code>vibe --agent omv-inspect</code>）与显式 Swarm（<code>/omv:swarm</code>）</b></summary>

**受限只读检查（`omv-inspect`）：**
完整安装后用 `vibe --agent omv-inspect` 新开会话审阅文件或补丁，沿用 `omv` 的模型与预算设置（`--plugin-only` 不安装两个主代理）。配置仅开放文件读取、搜索、技能与询问（工具菜单仍可能显示写入工具）；自动化测试覆盖拒绝编辑、写入、shell、后台进程、程序化写入、本地 MCP 及子代理写入。已有钩子、用户手动命令、会话存储及切换代理/权限不在保护范围内。

**仅显式调用的 Swarm（`/omv:swarm`）：**
在消息开头输入 `/omv:swarm <任务>`（如 `/omv:swarm 分别检查分页和筛选条件，合并审查结论，不改代码`）。仅对本次请求生效，普通对话与 `/omv:auto` 永不自动触发。主代理将独立只读问题分配给读者、核实分歧，授权修改时仅允许一个写入者。自动模式钩子核对本轮用户输入首词；静态/手动安装靠技能指令执行相同规则。

</details>

---

## 自适应上下文与内置工具

**默认每轮自动调整，换模型无需重装。** 开启新会话并通过 `/hooks` 确认 `omv:context`。详见[自适应上下文指南](docs/adaptive-context.md)。

| 有效窗口（token） | 同时只读调查上限 | 每份简报目标 | 每份返回摘要目标 |
| --- | ---: | ---: | ---: |
| 小于 128K | 1 | 512 | 320 |
| 128K 至不足 200K | 1 | 1,024 | 512 |
| 200K 至不足 256K | 1 | 1,024 | 512 |
| 256K 至不足 512K | 2 | 2,048 | 1,024 |
| 512K 至不足 1M | 3 | 4,096 | 1,536 |
| 1M 及以上 | 4 | 6,144 | 2,048 |

- **动态压力降档：** OMV 优先读取 Vibe 会话索引与本地配置中的当前模型窗口（未知窗口默认 128K 档）。上下文占用达 **50%** 时降一档并提示留存交接摘要；达 **75%** 时切换最小档并跳过可选工作；用量回落后自动恢复。
- **字节上限：** 追加 `--context-bytes 200KiB`（或向导输入 `200k bytes=200KiB`）可为摘录、简报与返回结果单独设置 UTF-8 字节上限，不做近似换算。
- **私有持久化（默认关闭）：** 设置私有目录 `OMV_MEMORY_DIR` 启用显式 `omv memory` 调用及 `vibe --agent omv` 下的短交接恢复；再同时设置 `OMV_SPILL=1` 启用脱敏超长纯文本输出溢写与纯 Go BM25 检索（`omv spill`）。敏感任务请勿开启。

### 内置离线 CLI 工具

以下命令内置在 `omv` 单文件中，无需安装即可离线使用：

| 命令 | 用途 |
| --- | --- |
| `omv handoff` | 只读生成包含 Vibe 配置摘要、`git status`/`diff --stat`、检查点、验收摘要与最近溢写 ID 的确定性交接 |
| `omv clip [--bytes 16KB] [--head-tail]` | 严格限制日志 UTF-8 字节上限（`--head-tail` 保留约 20% 头部与 80% 尾部报错；发生截断返回非零退出码） |
| `omv diff-summary [--bytes 32KB]` | 从标准输入生成带字节上限的统一补丁摘要 |
| `omv stamp` · `omv evidence` | [离线文件指纹与按编号验收](docs/evidence.md)，自动识别检查后变更、重复失败与状态未知项 |
| `omv route` | 对单条指令输出离线路由建议 |
| `omv memory` · `omv spill` | 可选本地检查点（`OMV_MEMORY_DIR`）与纯 Go BM25 溢写检索（`list\|read\|search\|purge`，需 `OMV_SPILL=1`） |

<details>
<summary><b>窗口上限覆盖、静态模式与按角色指定模型</b></summary>

```sh
# 设定工作窗口上限（如 200K 单模型，或按角色覆盖）
"$OMV" install --context 200k
"$OMV" install --context 256k --context oracle=128k

# 恢复自动识别并清除所有手动窗口/字节限制
"$OMV" install --mode auto --context auto --context-bytes auto

# 纯文本静态模式（不安装本地钩子程序，安装时固定预算）
"$OMV" install --mode static

# 为指定角色分配不同 Vibe 模型别名（留空恢复继承）
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
```

- `--model omv=ALIAS` 指定主代理模型；`--plugin-only` 仅安装插件，跳过 `omv` 与 `omv-inspect` 主代理。
- 自动模式内置本地钩子程序（启动超时 10 秒）。请勿提交机器相关的生成文件，移动项目目录后请重跑安装器。

</details>

---

## 配合其他技能与可选扩展包

将已安装的外部技能与 `/omv:auto` 写在同一条消息中（空格分隔），使用 Vibe 斜杠菜单显示的确切名称（如 [pstack](https://github.com/cursor/plugins/tree/main/pstack/skills/poteto-mode)、[Matt Pocock 的技能](https://github.com/mattpocock/skills) 或 [Superpowers](https://github.com/obra/superpowers)）：

```text
/omv:auto /poteto-mode 找出导入变慢的原因，先给出证据
/omv:auto /grill-me 帮我确定缓存失效的边界，先不实现
/omv:auto /test-driven-development 修复分页遗漏最后一条的问题
```

如果菜单显示 `/pstack:poteto-mode` 或 `/superpowers:test-driven-development`，请使用带前缀名称。OMV 沿用所选方法的访谈、测试顺序与审查格式，同时保留只读约束。

<details>
<summary><b>可选 <code>with-packs</code> 扩展版（9 个离线适配命令）</b></summary>

仅当需要下表中的 9 个额外命令时，下载扩展版 `oh-my-vibe-slim-1.13.1-with-packs-offline.zip`（Linux 可选 `oh-my-vibe-slim-1.13.1-linux-with-packs-offline.tar.gz`）及校验文件：

```sh
"$OMV" install --project "$PROJECT" --with all
"$OMV" doctor --project "$PROJECT"
```

| 可选包 | 显式命令 | 用途 |
| --- | --- | --- |
| [pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack) | `/omv:pstack-sharpen`、`/omv:pstack-tdd`、`/omv:pstack-prove` | 澄清目标、复现缺陷、核验真实结果 |
| [Matt Pocock](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb) | `/omv:matt-grilling`、`/omv:matt-tdd`、`/omv:matt-code-review` | 需求访谈、按行为逐项测试、分别审查规范与需求 |
| [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | `/omv:ponytail`、`/omv:ponytail-review`、`/omv:ponytail-audit` | 最小完整实现、补丁审查、仓库审计 |

```text
/omv:auto /omv:matt-grilling 先讨论缓存失效策略，暂不改代码
/omv:auto /omv:pstack-tdd /omv:ponytail 用最小改动修复空筛选条件的回归问题
/omv:auto /omv:matt-code-review 对照 main 和 docs/cache.md 审查本次修改
/omv:auto /omv:ponytail-review 检查补丁有没有不必要的复杂度
```

- `--with pstack,matt` 选择指定包，`--with all` 启用全部，`--with none` 移除 OMV 管理的适配副本（从扩展版切回核心版时也需此参数）。
- 全部 9 个命令均需显式调用（输入「停止 Ponytail」可退出该模式）。随附 MIT 许可与精确源码版本：[pstack](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/pstack/licenses/pstack.txt)、[Matt Pocock](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/matt/licenses/matt.txt) 与 [Ponytail](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/ponytail/licenses/ponytail.txt)。

</details>

---

## 升级、停用、恢复与卸载

### 从已有版本升级

用**新版**安装器在原账号、原环境与原范围直接升级，无需先卸载。项目级安装把 `--user` 换成 `--project "$PROJECT"`，单文件下载把 `./install.sh` 换成对应程序路径：

```sh
./install.sh upgrade --user --dry-run --json
./install.sh upgrade --user
./install.sh doctor --user
```

- 核对预览中的 `previous_version`、`version`、`directory` 与 `would_change`。升级默认保留交付方式、模型别名、窗口/字节限制和 `--plugin-only` 设置（已启用扩展包请用新版 `with-packs`）。
- 若 `skills/omv/SKILL.md` 已被占用或其父目录为软链接，预览返回 `shortcut: false` 并保留原状（请用 `/omv:auto`）。

### 停用、恢复或卸载

先退出使用 OMV 的 Vibe 会话，再按原安装范围（`--user` 或 `--project DIR`）执行（均可加 `--dry-run` 预览）：

```sh
"$OMV" disable     # 暂停使用，完整保留所有设置
"$OMV" enable      # 原样恢复，无需重装
"$OMV" uninstall   # 启用或停用状态下均可干净卸载
```

- `disable` 将受管文件暂存至目标 Vibe 目录下的 `.omv-slim-shortcut`、`.omv-slim-plugin`、`.omv-slim-agent` 与 `.omv-slim-inspect`；升级前请先恢复。
- `uninstall` 仅删除经校验的受管文件、暂存副本、`.omv-slim.json` 记录及 OMV 创建且为空的目录，绝不触碰用户文件、`config.toml`、凭据与 Vibe 会话快照。
- `doctor` 校验本地完整性、尝试运行 `vibe --version` 并提示信任与发现条件，不启动模型会话。若安装意外中断，确认无安装进程后检查 `.omv-stage-*` 备份并删除空的 `.omv-slim.lock` 目录后重试。

---

## 设计边界与限制

- **指令引导 vs. 权限强制：** 单写入者、路径范围与只读工作流均由提示词引导；硬性安全边界请通过 Vibe 权限与 CI 落实。
- **子代理权限：** [子代理权限](https://docs.mistral.ai/vibe/code/cli/agents)不会超出父会话。MCP、连接器与插件工具由主代理调用并只传递最小脱敏证据。技能的 `allowed-tools` 不构成权限限制，非交互模式无法响应审批提示。
- **离线推理与宿主策略：** [离线运行](https://docs.mistral.ai/vibe/code/cli/offline-models)需另行检查流式用量统计、本地推理服务配置、遥测与网络隔离。用户级钩子不读取项目配置。
- **原生 Vibe 接口：** OMV 基于 Vibe 原生[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[代理](https://docs.mistral.ai/vibe/code/cli/agents)与[技能](https://docs.mistral.ai/vibe/code/cli/skills)构建（插件接口仍处于实验阶段）。

---

## 文档索引

| 文档 | 说明 |
| --- | --- |
| [INSTALL.zh-CN.md](INSTALL.zh-CN.md) · [INSTALL.md](INSTALL.md) | 完整离线安装、升级、自定义宿主与验收排障指南（中文 / EN） |
| [docs/adaptive-context.md](docs/adaptive-context.md) | 自适应上下文档位、本地检查点、历史筛选、隐私与排障（英文） |
| [docs/evidence.md](docs/evidence.md) | 离线文件指纹（`omv stamp`）与按编号核对证据（`omv evidence`） |
| [docs/skill_host.py](docs/skill_host.py) | 支持本地命令调用的无插件宿主接入示例 |
| [CHANGELOG.md](CHANGELOG.md) | 版本更新记录与兼容性说明 |
| [AGENTS.md](AGENTS.md) | 安装 Agent 访谈规范与维护者发布检查清单 |

---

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

---

## 开发与许可

开发与测试命令详见 [英文说明](README.md#development)（集成测试使用本地模拟模型验证接口与调度，不衡量真实模型的分工质量或成本）。

**许可证：** MIT。静态安装器包含 Go 运行时与 TOML 解析器，运行 `omv licenses` 可查看完整声明，或查阅 [Go 许可](GO-LICENSE.txt) 与 [TOML 许可](vendor/github.com/BurntSushi/toml/COPYING)。
