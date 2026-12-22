# 给 Agent 的 Oh My Vibe Slim 安装指南

仅在用户要求安装、升级、配置、停用、恢复或卸载 OMV 时执行。停用、恢复或卸载时只需核对目标，按文末操作，跳过安装访谈。使用用户的语言沟通，已提供的信息无需重复询问。仅阅读本文件不代表用户要求安装。

**用户直接操作终端时**，可运行 `omv setup --lang zh-CN` 启动交互向导。输入已有项目的根目录或 `user`。回车保留建议值，输入 `256k oracle=128k` 等限制可调整窗口，输入 `auto` 会清除所有旧的 token 限制。核对后再确认安装。只想预览时加 `--dry-run`。由 Agent 在对话里协助时，按以下步骤使用非交互命令。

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

## 3. 先预览，再问缺失的模型信息

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
```

用户级安装时，以下每条命令都将 `--project "$PROJECT"` 替换成 `--user`。在 PowerShell 中用 `& $OMV` 调用程序。成功时标准输出为一个 JSON 对象。失败时停止，解释诊断信息，保留已有文件。

- `vibe_cli` 表示 OMV 支持的最低版本。查看 `directory`、`previous_version`、`mode`、`plugin_only`、`packs`、`model_overrides`、`context_overrides`、`context_bytes`、`roles` 和 `would_change`。若 `settings_unreadable` 为真，说明本机设置未能正常读取。不要把完整配置、环境变量或对话日志贴到聊天里。
- 一个支持工具调用的会话模型即可供所有角色使用。全新安装默认省略 `--model`，每轮自动调整预算。只有明确要求分别选模时，才问对应角色在 Vibe 中的模型别名。按需加入 `--model omv=lead`、`--model fixer=code` 或 `--model oracle=review`，替换示例别名后重新预览。传入 `--model oracle=` 可恢复继承。
- 对 `unknown: true` 的不同模型各询问一次，继承角色无需重复提问。**“这个模型实际可用的上下文窗口是多少 token？可填 256k、262144、1m 等。如果不确定，可以继续自动识别，暂用 128K 保守档。”** 不能把保守档说成已检测到的上限。接受自动识别时省略 `--context`。升级时省略选项会保留原设置。
- 用户主动指定限制时，主代理用 `--context 256k`，其他角色可追加 `--context oracle=128k`、`--context fixer=64k`。已知的更小窗口优先。支持 16,000 至 100,000,000 的整数，K 和 M 为十进制。仅在用户要清除全部旧 token 限制时用 `--context auto`，单独清除某个角色可用 `--context oracle=auto`。
- 已知窗口为 200,000 token 时用 `--context 200k`，所有角色可共用一个模型。仅在用户另有文本字节限制时追加 `--context-bytes 200KiB`。向导同一行可输入 `200k bytes=200KiB`。每份摘录、简报和结果各限 204,800 个 UTF-8 字节，预算由提示引导。字节数不能直接换算成 token，字节限制不会修改服务端窗口或 Vibe 压缩阈值。预览中 `context_bytes` 为 0 表示未设置。升级默认保留，用 `--context-bytes auto` 或向导中的 `bytes=auto` 单独清除。
- 自动模式为 `--mode auto`，无法运行钩子时可选 `--mode static`。全新安装加 `--plugin-only` 不安装两个 OMV 主代理。不要擅自改变安装范围或卸载旧版。
- 核心版无需其他技能。如果旧版启用过 OMV 适配包，可用 with-packs 版保留。只有用户明确需要移除这些副本时，才加 `--with none`。用户自行安装的技能保持不变。

## 4. 执行并验证

带完整选项重新运行 JSON 预览。告知实际目录、安装范围、模式、模型选择、窗口预算和变更，存在分歧或用户要求确认时，等待用户答复。用户只要预览时到此为止。已经授权安装且信息齐全时，移除 `--dry-run --json` 执行安装，再用相同目标运行 `doctor`。若 `would_change` 为假，可直接运行检查。

以下示例使用会话模型和自动预算，安装到指定项目。

```sh
"$OMV" install --project "$PROJECT" --dry-run --json
"$OMV" install --project "$PROJECT"
"$OMV" doctor --project "$PROJECT"
```

报告已验证的目录、版本类型、可用命令、角色预算及限制。完整安装后，在项目中用 `vibe --agent omv` 开启新会话。受限审阅文件或补丁时，用 `vibe --agent omv-inspect` 开启新会话，沿用 omv 的模型设置。核对预览里的 `inspect_agent`，升级遇到同名代理冲突时停止。仅安装插件时沿用原主代理。用户授权会话测试后，可查看 `/plugins`、自动模式下的 `/hooks`，并试用 `/omv:auto 解释这个项目的测试入口，不修改文件`。`doctor` 只检查本地文件，不能据此宣称真实模型测试通过。

推荐入口仍为 `/omv:auto`。仅当用户明确以 `/omv:swarm` 开头发出任务时才使用 Swarm，安装和检查时不要自行启用。用新版安装器对原目标执行 `install` 后新开会话，10 秒钩子上限才会生效。

## 停用、恢复与卸载

使用原安装器，按用户请求选用 `disable`、`enable` 或 `uninstall`，加上原目标 `--project DIR` 或 `--user`。先加 `--dry-run` 预览，确认目标正确后去掉该参数执行。仅预览的请求到此停止，不执行写入。停用和恢复后可用同目标的 `doctor` 查状态。停用时可直接卸载，升级前先恢复。遇到冲突请保留用户文件并报告路径。

退出使用该安装的会话，再执行操作。新开普通 Vibe 会话检查 `/plugins` 和 `/hooks`。其他范围的同名安装可能生效。安装器不会更改 Vibe 的信任或禁用策略。卸载移除经过校验的安装文件、停用副本、安装记录和有创建记录的空目录，保留用户内容、来源不明的旧目录及 Vibe 管理的共享快照和会话历史。
