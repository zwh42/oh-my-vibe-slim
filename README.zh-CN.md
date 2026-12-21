# Oh My Vibe Slim 中文指南

[English](README.md) · [下载离线包](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [版本记录](CHANGELOG.md)

OMV 为 **Mistral Vibe CLI 3.2.7** 提供三个工作流。可以单独使用命令，也可以启动 `omv` 主代理，让模型根据任务选择分工方式。

| 在 Vibe 中输入 | 预期行为 |
| --- | --- |
| `/omv:plan 梳理会话存储迁移方案` | 只做分析，列出文件、依赖、风险和验收条件 |
| `/omv:deepwork 实现迁移并补充回滚测试` | 分阶段实现，每次只安排一个写入者，执行检查并独立复核 |
| `/omv:review 检查当前改动是否会丢失数据` | 只做审查，给出缺陷位置、触发条件、影响和验证方法 |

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

## Linux

核心版提供 64 位静态链接的独立安装器。在目标机执行 `uname -m`，按下表下载对应程序和校验文件。离线机器只需拷入这两个文件。安装无需联网、解压、root 权限或额外运行时。

| `uname -m` 输出 | 安装程序 | 校验文件 |
| --- | --- | --- |
| `x86_64` | [omv-linux-amd64](https://github.com/zwh42/oh-my-vibe-slim/releases/download/v1.6.0/omv-linux-amd64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/download/v1.6.0/omv-linux-amd64.sha256) |
| `aarch64` 或 `arm64` | [omv-linux-arm64](https://github.com/zwh42/oh-my-vibe-slim/releases/download/v1.6.0/omv-linux-arm64) | [SHA-256](https://github.com/zwh42/oh-my-vibe-slim/releases/download/v1.6.0/omv-linux-arm64.sha256) |

在两个文件所在目录运行以下命令，先把 `PROJECT` 改为已有项目路径。安装后请保留程序，便于检查、升级和卸载。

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

- 最后一行启动 Vibe，需要另行准备 Mistral Vibe CLI 3.2.7 和模型。进入已信任的项目后，用 `/hooks` 查看 `omv:context`，然后试用 `/omv:plan`。
- 如需安装到当前用户目录，两条命令都用 `--user` 替换 `--project "$PROJECT"`，目标为 `$VIBE_HOME` 或 `~/.vibe`。卸载时用 `uninstall` 并保持同一目标。
- 若 `doctor` 提示钩子缺少执行权限，可重新运行 `install` 修复。若项目在 `noexec` 分区，请在允许执行程序的用户目录安装，或在安装命令上加 `--mode static` 使用无钩子的静态模式。安装器本身也应放在允许执行程序的位置。
- 核心版和扩展版均在原生 Ubuntu 24.04 x86-64、ARM64 环境验证。离线安装测试使用独立网络命名空间，集成测试使用真实 Vibe CLI 和本地模拟模型。如果需要扩展版，请选择 with-packs 压缩包内相应架构的程序。

## 从离线压缩包安装

**推荐独立核心版。** 规划、开发、审查、两个专用子代理和上下文自适应都可独立工作。默认包不内嵌第三方技能，构建、安装和运行均无需其他技能。用户已有的技能仍可显式组合调用。

如果旧版本启用过 OMV 适配包，使用核心版执行 `install --with none` 可移除 OMV 管理的适配副本，保留模型、上下文配置和自行安装的外部技能。省略此参数时核心版会在改动前停止。如需保留适配包，请用下方的扩展版升级。

从 Releases 下载 `oh-my-vibe-slim-1.6.0-offline.zip` 及配套的 `.sha256` 文件，传到目标机。GitHub 自动生成的源码压缩包不含安装器。macOS 可在解压前运行以下命令。Linux 可使用 `sha256sum -c`，Windows 可用 `Get-FileHash` 对照校验值。

```sh
shasum -a 256 -c oh-my-vibe-slim-1.6.0-offline.zip.sha256
unzip oh-my-vibe-slim-1.6.0-offline.zip
cd oh-my-vibe-slim-1.6.0-offline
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

**离线范围**。核心版安装器内嵌 7 个核心文件，扩展版额外内嵌可选适配包。安装不联网，无需运行时、包管理器、MCP 服务或密钥。Vibe CLI、推理服务与模型权重单独准备。如需断网运行模型，请在 Vibe 中配置支持工具调用的本地模型，并检查宿主的网络设置。插件不会替宿主禁用网络。

## 配合其他技能使用

**已有技能可以继续用。** 在同一条消息中用空格分隔命令，Vibe 会加载对应技能。请以当前会话的斜杠菜单为准。例如，已加载原生 pstack 和本地 Ponytail 时，可以输入 `/omv:deepwork /pstack:tdd /ponytail 修复空筛选条件的回归问题`。如果你的命令名是 `/pstack-tdd`，就写这个全名。裸命令 `/tdd` 可能属于另一个作者。OMV 不会改写共享目录，也不要求重复安装外部技能。

**仅当需要下表中的九个额外命令时**，下载扩展版 `oh-my-vibe-slim-1.6.0-with-packs-offline.zip` 及校验文件。将 `OMV` 指向扩展版压缩包中的安装器。运行 `"$OMV" version` 可查看版本类型。安装目标与上次相同。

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
/omv:plan /omv:matt-grilling 先讨论缓存失效策略，暂不改代码
/omv:deepwork /omv:pstack-tdd /omv:ponytail 用最小改动修复空筛选条件的回归问题
/omv:review /omv:matt-code-review 对照 main 和 docs/cache.md 审查本次修改
/omv:review /omv:ponytail-review 检查补丁有没有不必要的复杂度
```

- 扩展版默认也只启用核心功能。`--with pstack,matt` 会将选择替换为指定的两个包，`--with all` 启用三个，`--with none` 移除可选包。升级省略该参数时保留上次选择。`doctor` 可列出已安装的 OMV 命令。
- 九个适配技能都需要用户显式调用。一个任务建议只选一种 TDD 方法。输入「停止 Ponytail」可结束该模式。主代理沿用选定的工作流，把约束传给子代理，自己运行检查。组合命令不扩大权限，原有只读要求仍然适用。
- 三个精选包只含适配过的 Markdown、参考资料和许可文件。命令已加命名空间，依赖本地资料。未引入其他宿主专属的安装器、云端代理或会话钩子。原始版本和 MIT 许可见 [pstack](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/pstack/licenses/pstack.txt)、[Matt Pocock](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/matt/licenses/matt.txt) 和 [Ponytail](https://github.com/zwh42/oh-my-vibe-slim/blob/v1.6.0/extras/ponytail/licenses/ponytail.txt)。已有的外部技能可能有自己的运行要求。

### 不运行安装器

将 `payload/plugins/omv/` 整个目录复制到项目的 `.vibe/plugins/omv/`。需要主代理时，再将 `payload/agents/omv.toml` 复制到 `.vibe/agents/omv.toml`。先创建缺失的父目录，遇到重名文件时停止。手动安装扩展版中的可选包时，还需将相应 `extras/<包名>/` 下的 `skills` 和 `licenses` 合并到 `.vibe/plugins/omv/` 中，保留已有文件。手动安装没有安装记录，后续更新和卸载也需手动完成，卸载时只移除这两份副本。

## 上下文窗口

**默认每轮自动调整，换模型无需重装。** 安装后开启新会话，通过 `/hooks` 查看 `omv:context`。详见[英文自适应配置指南](docs/adaptive-context.md)。

| 窗口（token） | 同时只读调查数上限 | 每份简报目标 | 每份返回摘要目标 |
| --- | ---: | ---: | ---: |
| 小于 128K | 1 | 512 | 320 |
| 128K 至不足 256K | 1 | 1,024 | 512 |
| 256K 至不足 512K | 2 | 2,048 | 1,024 |
| 512K 至不足 1M | 3 | 4,096 | 1,536 |
| 1M 及以上 | 4 | 6,144 | 2,048 |

OMV 优先采用 Vibe 会话索引记录的当前模型。窗口大小依次取自本地模型的 `max_context_length`、会话中缓存的模型信息和已知的 Mistral 版本。未知窗口使用 128K 档。主代理和子代理交接时取双方较小预算。以上并行数和长度由提示词引导，自动压缩由 Vibe 管理。

每轮开始时，OMV 根据上一次记录的上下文用量重新计算。达到 50% 降一档，达到 75% 使用最小档，用量回落后可以恢复。例如窗口为 256,000 token 的模型，已用 140,000 时会降至 128K 档，已用 192,000 时采用最小档。没有用量信息时按基础档工作。

新安装直接运行 `install` 即可。从旧版本升级时，在目标项目根目录执行以下命令可一次性清除之前手动设置的窗口上限，保留已有模型别名。此前启用过适配包时，请先参考上面的升级说明。

```sh
"$OMV" install --mode auto --context auto
"$OMV" doctor
vibe --agent omv
```

- 可用 `install --context 256k --context oracle=128k` 限制工作窗口，已知的更小模型上限优先。K 和 M 按十进制计算，也可以传入 `262144` 等精确值。`--context oracle=auto` 只清除一个角色的上限。`doctor` 预览本地基础档，运行时以实际会话为准。
- 自动模式在插件内安装独立程序和 `pre_agent` 钩子。钩子收到 Vibe 提供的事件，按需读取本机配置和本轮或父会话的 `listing-summary.json`。不保存用户输入，不读取会话日志正文，不联网。普通主代理仅在显式使用 OMV 核心工作流时收到预算。无法读取会话信息时退回本地配置，钩子不可用时使用 128K 文本预案。
- macOS 和 Linux 上的钩子会引用本机程序的绝对路径。请勿把机器相关文件提交到共享仓库。项目移动后重新运行安装器。若只允许文本插件，可用 `install --mode static`，该模式在安装时固定预算，保留 1.2 的按别名压缩策略。手动复制文件时使用 128K 档。

## 模型与维护

默认继承会话模型。下例在项目根目录执行，请将别名换成已在 Vibe 中配置的模型。主代理对应 `omv`，实现代理对应 `fixer`，审查代理对应 `oracle`。别名留空时恢复继承，Vibe 在会话启动时校验模型是否可用。

```sh
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
"$OMV" uninstall --dry-run
"$OMV" uninstall
```

- 首次安装加 `--plugin-only` 可保留原主代理，只安装插件。若要增减主代理，请先卸载。升级时直接运行新版的 `install`，会保留模型选择。可先用 `install --dry-run` 检查冲突。
- 安装器只管理 Vibe 目录下的 `plugins/omv/`、可选的 `agents/omv.toml` 和安装记录 `.omv-slim.json`。不会改动用户的 `config.toml`、凭据、批准策略和其他插件。遇到本地修改会停止，请先备份改动并恢复原安装文件。迁移时请保留安装记录。
- `doctor` 校验本地文件，不启动 Vibe。若安装被强制打断，请先确认没有其他安装进程，检查 `.omv-stage-*` 目录中的备份，必要时恢复文件，再移除空的 `.omv-slim.lock` 目录。

## 工作方式与限制

内置 `explore` 查找仓库证据，`omv:fixer` 可读写和编辑文件，`omv:oracle` 只允许读取文件。主会话负责测试、外部工具和最终验收。单写入者、指定文件范围和只读工作流由提示词引导，关键限制应通过 Vibe 权限和 CI 落实。

项目参考 [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) 的工作方式，使用 Vibe 原生[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[代理](https://docs.mistral.ai/vibe/code/cli/agents)和[技能](https://docs.mistral.ai/vibe/code/cli/skills)。插件接口仍在实验阶段，本版只针对 Vibe CLI 3.2.7。开发及测试命令见 [英文说明](README.md#development)。集成测试使用本地模拟模型，验证接口和调度，不衡量真实模型的分工质量或成本。
