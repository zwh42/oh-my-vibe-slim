# Oh My Vibe Slim 中文指南

[English](README.md) · [下载离线包](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [版本记录](CHANGELOG.md)

OMV 为 **Mistral Vibe CLI 3.2.7** 提供三个工作流。可以单独使用命令，也可以启动 `omv` 主代理，让模型根据任务选择分工方式。

| 在 Vibe 中输入 | 预期行为 |
| --- | --- |
| `/omv:plan 梳理会话存储迁移方案` | 只做分析，列出文件、依赖、风险和验收条件 |
| `/omv:deepwork 实现迁移并补充回滚测试` | 分阶段实现，每次只安排一个写入者，执行检查并独立复核 |
| `/omv:review 检查当前改动是否会丢失数据` | 只做审查，给出缺陷位置、触发条件、影响和验证方法 |

## 离线安装

从 Releases 下载 `oh-my-vibe-slim-1.2.0-offline.zip` 及配套的 `.sha256` 文件，传到目标机。GitHub 自动生成的源码压缩包不含安装器。macOS 可在解压前运行以下命令。Linux 可使用 `sha256sum -c`，Windows 可用 `Get-FileHash` 对照校验值。

```sh
shasum -a 256 -c oh-my-vibe-slim-1.2.0-offline.zip.sha256
unzip oh-my-vibe-slim-1.2.0-offline.zip
cd oh-my-vibe-slim-1.2.0-offline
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

**离线范围**。每个安装器都内嵌 7 个核心文件和全部可选技能包。安装不联网，无需运行时、包管理器、MCP 服务或密钥。Vibe CLI、推理服务与模型权重单独准备。如需断网运行模型，请在 Vibe 中配置支持工具调用的本地模型，并检查宿主的网络设置。插件不会替宿主禁用网络。

## 配合其他技能使用

**已有技能可以继续用。** 在同一条消息中用空格分隔命令，Vibe 会加载对应技能。请以当前会话的斜杠菜单为准。例如，已加载原生 pstack 和本地 Ponytail 时，可以输入 `/omv:deepwork /pstack:tdd /ponytail 修复空筛选条件的回归问题`。如果你的命令名是 `/pstack-tdd`，就写这个全名。裸命令 `/tdd` 可能属于另一个作者。OMV 不会改写共享目录，也不要求重复安装外部技能。

**在没有外部技能的离线机器上**，可从安装器直接启用精选适配版。升级 1.0.0 时使用与上次相同的安装位置。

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

- 默认只安装核心功能。`--with pstack,matt` 会将选择替换为指定的两个包，`--with all` 启用三个，`--with none` 移除可选包。升级省略该参数时保留上次选择。`doctor` 可列出已安装的 OMV 命令。
- 九个适配技能都需要用户显式调用。一个任务建议只选一种 TDD 方法。输入「停止 Ponytail」可结束该模式。主代理沿用选定的工作流，把约束传给子代理，自己运行检查。组合命令不扩大权限，原有只读要求仍然适用。
- 三个精选包只含适配过的 Markdown、参考资料和许可文件。命令已加命名空间，依赖本地资料。未引入其他宿主专属的安装器、云端代理或会话钩子。原始版本和 MIT 许可见 [pstack](extras/pstack/licenses/pstack.txt)、[Matt Pocock](extras/matt/licenses/matt.txt) 和 [Ponytail](extras/ponytail/licenses/ponytail.txt)。已有的外部技能可能有自己的运行要求。

### 不运行安装器

将 `payload/plugins/omv/` 整个目录复制到项目的 `.vibe/plugins/omv/`。需要主代理时，再将 `payload/agents/omv.toml` 复制到 `.vibe/agents/omv.toml`。先创建缺失的父目录，遇到重名文件时停止。使用可选包时，还需将相应 `extras/<包名>/` 下的 `skills` 和 `licenses` 合并到 `.vibe/plugins/omv/` 中，保留已有文件。手动安装没有安装记录，后续更新和卸载也需手动完成，卸载时只移除这两份副本。

## 上下文窗口

安装时按主代理、Fixer 和 Oracle 各自的模型计算预算。通常直接运行 `install` 即可。只有 256K 窗口或希望主动节省上下文时，可在目标项目根目录执行以下命令。首次试用可以给第一行加上 `--dry-run`。

```sh
"$OMV" install --context 256k
"$OMV" doctor
vibe --agent omv
```

主模型有 1M 窗口、审查模型只有 128K 时，可以这样配置。请换成自己的模型别名。

```sh
"$OMV" install --model omv=lead --model oracle=review --context 1m --context oracle=128k
```

| 可用窗口（token） | 同时只读调查数上限 | 每份任务简报目标 | 每份返回摘要目标 |
| --- | ---: | ---: | ---: |
| 小于 128K | 1 | 512 | 320 |
| 128K 至不足 256K | 1 | 1,024 | 512 |
| 256K 至不足 512K | 2 | 2,048 | 1,024 |
| 512K 至不足 1M | 3 | 4,096 | 1,536 |
| 1M 及以上 | 4 | 6,144 | 2,048 |

**如何使用预算**　主代理和三个核心技能提示模型分批调查、按需交接片段和路径、分阶段保留决策与失败证据。每次交接取双方较小的预算。并行数和长度由提示词引导，没有强制截断输出。各档都保持单写入者，可选技能包仍按需启用。手动复制文件时使用 128K 档。

**配置优先级**　`--context 256k` 等价于 `--context omv=256000`，也支持 `262144` 等精确值。K 和 M 为十进制，可手动指定 16K 至 100M。手动值受已知模型上限约束，不会扩大模型窗口。使用相同模型的子代理默认继承主代理预算。切换某个角色的模型别名会清除该角色上次的手动值。其余手动值在升级时保留。运行 `install --context oracle=auto` 重置单个角色，或 `install --context auto` 全部重置。

**自动识别**　安装器按顺序读取 Vibe 用户目录的 `config.d/*.toml`、`config.toml`，项目安装还读取目标的 `.vibe/config.toml`。根据 `--model`、`VIBE_ACTIVE_MODEL` 或 `active_model` 匹配模型的 `max_context_length`。缺失时可识别部分固定版本的 Mistral 模型，例如 `mistral-large-4-0`。其他未知窗口采用 128K 档。不会联网查询模型目录。运行时选模、组织策略、会话剩余空间和远程端点的真实上限可能不同。更换模型或窗口后，重新运行 `install` 并开启新会话。可先用 `doctor` 查看预算和是否需要更新。

**自动压缩**　在 `omv` 主代理中，对本地明确配置了名称、非 mistral 提供商和窗口（至少 16K）的自定义模型，安装器可以按别名写入 [Vibe 自动压缩阈值](https://docs.mistral.ai/vibe/code/cli/configuration-reference)。默认取预算窗口的 62.5%，最高 400,000，遵守 Vibe 下限。同一别名取较小阈值。256,000 和 262,144 分别对应 160,000 和 163,840。项目安装只写入项目已定义或 `--model` 明确指定的别名。已有全局或单模型阈值、内置模型、未知窗口及 `--plugin-only` 模式下，相应压缩设置由 Vibe 管理，显示为 `compact Vibe`。安装器不改写原配置。

## 模型与维护

默认继承会话模型。下例在项目根目录执行，请将别名换成已在 Vibe 中配置的模型。主代理对应 `omv`，实现代理对应 `fixer`，审查代理对应 `oracle`。别名留空时恢复继承，Vibe 在会话启动时校验模型是否可用。

```sh
"$OMV" install --model oracle=review-model --model fixer=code-model
"$OMV" install --model oracle=
"$OMV" doctor
"$OMV" uninstall --dry-run
"$OMV" uninstall
```

- 首次安装加 `--plugin-only` 可保留原主代理，只安装插件。切换安装模式前先卸载。升级时直接运行新版的 `install`，会保留模型选择。可先用 `install --dry-run` 检查冲突。
- 安装器只管理 Vibe 目录下的 `plugins/omv/`、可选的 `agents/omv.toml` 和安装记录 `.omv-slim.json`。不会改动用户的 `config.toml`、凭据、批准策略和其他插件。遇到本地修改会停止，请先备份改动并恢复原安装文件。迁移时请保留安装记录。
- `doctor` 校验本地文件，不启动 Vibe。若安装被强制打断，请先确认没有其他安装进程，检查 `.omv-stage-*` 目录中的备份，必要时恢复文件，再移除空的 `.omv-slim.lock` 目录。

## 工作方式与限制

内置 `explore` 查找仓库证据，`omv:fixer` 可读写和编辑文件，`omv:oracle` 只允许读取文件。主会话负责测试、外部工具和最终验收。单写入者、指定文件范围和只读工作流由提示词引导，关键限制应通过 Vibe 权限和 CI 落实。

项目参考 [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) 的工作方式，使用 Vibe 原生[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[代理](https://docs.mistral.ai/vibe/code/cli/agents)和[技能](https://docs.mistral.ai/vibe/code/cli/skills)。插件接口仍在实验阶段，本版只针对 Vibe CLI 3.2.7。开发及测试命令见 [英文说明](README.md#development)。集成测试使用本地模拟模型，验证接口和调度，不衡量真实模型的分工质量或成本。
