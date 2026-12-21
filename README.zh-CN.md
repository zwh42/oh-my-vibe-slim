# Oh My Vibe Slim 中文指南

[English](README.md) · [下载离线包](https://github.com/zwh42/oh-my-vibe-slim/releases/latest) · [版本记录](CHANGELOG.md)

OMV 为 **Mistral Vibe CLI 3.2.7** 提供三个工作流。可以单独使用命令，也可以启动 `omv` 主代理，让模型根据任务选择分工方式。

| 在 Vibe 中输入 | 预期行为 |
| --- | --- |
| `/omv:plan 梳理会话存储迁移方案` | 只做分析，列出文件、依赖、风险和验收条件 |
| `/omv:deepwork 实现迁移并补充回滚测试` | 分阶段实现，每次只安排一个写入者，执行检查并独立复核 |
| `/omv:review 检查当前改动是否会丢失数据` | 只做审查，给出缺陷位置、触发条件、影响和验证方法 |

## 离线安装

从 Releases 下载 `oh-my-vibe-slim-1.0.0-offline.zip` 及配套的 `.sha256` 文件，传到目标机。GitHub 自动生成的源码压缩包不含安装器。macOS 可在解压前运行以下命令。Linux 可使用 `sha256sum -c`，Windows 可用 `Get-FileHash` 对照校验值。

```sh
shasum -a 256 -c oh-my-vibe-slim-1.0.0-offline.zip.sha256
unzip oh-my-vibe-slim-1.0.0-offline.zip
cd oh-my-vibe-slim-1.0.0-offline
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

**离线范围**。每个安装器都内嵌全部 7 个插件和代理文件。安装不联网，无需运行时、包管理器、MCP 服务或密钥。Vibe CLI、推理服务与模型权重单独准备。如需断网运行模型，请在 Vibe 中配置支持工具调用的本地模型，并检查宿主的网络设置。插件不会替宿主禁用网络。

### 不运行安装器

将 `payload/plugins/omv/` 整个目录复制到项目的 `.vibe/plugins/omv/`。需要主代理时，再将 `payload/agents/omv.toml` 复制到 `.vibe/agents/omv.toml`。先创建缺失的父目录，遇到重名文件时停止。手动安装没有安装记录，后续更新和卸载也需手动完成，卸载时只移除这两份副本。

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

项目参考 [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim) 的工作方式，使用 Vibe 原生[插件](https://docs.mistral.ai/vibe/code/cli/plugins)、[代理](https://docs.mistral.ai/vibe/code/cli/agents)和[技能](https://docs.mistral.ai/vibe/code/cli/skills)。插件接口仍在实验阶段，首版只针对 Vibe CLI 3.2.7。开发及测试命令见 [英文说明](README.md#development)。集成测试使用本地模拟模型，验证接口和调度，不衡量真实模型的分工质量或成本。
