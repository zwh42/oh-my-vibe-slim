# OMV 1.9.2 草稿审核

此版本未单独发布。分发改动并入 [1.10.0](vibe-review-1.10.0.md)。

审核日期为 2026-12-23 UTC。最低支持 Mistral Vibe CLI 3.2.7，最新稳定版升级至 **3.2.8**。本版本新增根目录 MIT `LICENSE`、Go Module Proxy / `pkg.go.dev` 自动预热，并通过无 token PyPI OIDC Trusted Publishing 发布 6 平台静态二进制 Wheel（`oh-my-vibe-slim`），同时在原生 Linux `amd64`/`arm64` 上对 Vibe 3.2.7 与 3.2.8 双版本执行完整集成回归。

## Documentation

| 复读资料 | 影响 |
| --- | --- |
| [Configuration](https://docs.mistral.ai/vibe/code/cli/configuration) 与 [Offline models](https://docs.mistral.ai/vibe/code/cli/offline-models) | 3.2.8 改进了自托管服务端行为（不再请求 Mistral 控制台账户/计费信息），并修复非表类型 `tools` 配置及异常 keyring 启动崩溃；与 OMV 离线读取本地 `config.toml` 完全兼容。 |
| [Hooks](https://docs.mistral.ai/vibe/code/cli/hooks) 与 [Agents](https://docs.mistral.ai/vibe/code/cli/agents) | 3.2.8 保留 `pre_agent` / `post_tool` 接口、`omitFromCut` 压缩钩子上下文行为和受限主代理工具过滤；所有批准策略下禁止无交互提权口令提示，不影响 OMV。 |
| [Skills](https://docs.mistral.ai/vibe/code/cli/skills) 与 [Plugins](https://docs.mistral.ai/vibe/code/cli/plugins) | 超过 8 MiB 的工具输出改为落盘并返回路径与摘录，与 OMV 要求不把截断/摘录输出直接判为已验证的规则一致。 |

## Source

Vibe stable [v3.2.8](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.8) ([d2fb53228473fdce43f012b7ceb4a2249a4aa32d](https://github.com/mistralai/mistral-vibe/tree/d2fb53228473fdce43f012b7ceb4a2249a4aa32d))。

通过 `python3 scripts/vibe_versions.py --tag v1.9.2` 核对 GitHub 最新稳定版与 PyPI 均为 `3.2.8`（默认分支 `main` 同步指向 `d2fb53228473fdce43f012b7ceb4a2249a4aa32d`）。对比 `v3.2.7...v3.2.8` 文件清单与发布说明，涉及压缩、大输出落盘（>8 MiB）、自托管服务端修复、`/login` 与 OTel 跟踪，无破坏性插件/钩子/代理配置变更。

## Changelog

复核 [GitHub v3.2.8 发布说明](https://github.com/mistralai/mistral-vibe/releases/tag/v3.2.8)：新增 `/login`、Vim 动作、可选 OTel 跟踪；改进压缩摘要选模、超大工具输出落盘（>8 MiB）及自托管离线体验；修复 `tools` 配置解析、keyring 异常、Linux 6.5+ 共享服务与无交互 sudo 拒绝。无破坏性变更或弃用影响 OMV。

## Impact

1. 新增根目录 MIT `LICENSE`，并同步打包进离线 `.zip`、Linux `.tar.gz`、npm `.tgz` 和 PyPI `.whl`。
2. 新增纯标准库 PyPI 二进制 Wheel 构建器 `scripts/pypi_wheels.py`，在 CI `release` 中通过 `pypa/gh-action-pypi-publish@release/v1`（无 token OIDC）发布 6 平台静态二进制 Wheel。
3. CI `release` 新增 `curl` 触发 Go Module Proxy（`proxy.golang.org`），发布后立即索引。
4. CI 矩阵自动覆盖 Mistral Vibe `3.2.7` 与 `3.2.8` 两个版本 × `core`/`with-packs` × Linux `amd64`/`arm64`（共 8 组原生 Linux 集成测试）。

## Verification

- 本地运行 `python3 scripts/vibe_versions.py --tag v1.9.2`（返回 `["3.2.7", "3.2.8"]`）、`gofmt -l *.go`、`go vet ./...`、核心与扩展两版 `go test -race -count=1 ./...` 均通过。
- 本地验证 `scripts/pypi_wheels.py` 生成的 6 个平台 Wheel 在断网虚拟环境中可通过 `pip install --no-index --no-deps` 安装并正常运行 `omv` / `oh-my-vibe-slim` / `python -m oh_my_vibe_slim`。
- GitHub Actions 流水线将在原生 Linux `amd64` 和 `arm64` 上对 `core` 和 `with-packs` 两版分别用 Vibe `3.2.7` 与 `3.2.8` 运行静态链接检查、断网安装和真实 CLI 集成测试，并端到端发布 GitHub Release、GitHub Packages、npmjs.org（OIDC）、PyPI（OIDC）及 Go Proxy。

## Limitations

- 与 1.9.1 一致；PyPI 与 npmjs.org 自动发布依赖各自平台绑定的 `zwh42/oh-my-vibe-slim` + `ci.yml` OIDC 信任关系。

## References

沿用 [2026-12-22 参考项目复查](2026-12-22-references.md)，本次补丁未变更上游参考基线：

- [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim/releases/tag/v3.0.9)（[2788e9b](https://github.com/alvinunreal/oh-my-opencode-slim/commit/2788e9b7f0584195d38100a397817ae1162dfcb6)）
- [Oh My ClaudeCode](https://github.com/Yeachan-Heo/oh-my-claudecode/releases/tag/v5.29.0)（[6c8b573](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/6c8b573ac5ce7a338b16363cd9d90245138b3f27)）
- [Oh My Codex](https://github.com/Yeachan-Heo/oh-my-codex/releases/tag/v0.27.6)（[7715a53](https://github.com/Yeachan-Heo/oh-my-codex/tree/7715a53f844a8dd2fe3f9b777540cd89cfe7cc76)）
- [Oh My Pi](https://github.com/can1357/oh-my-pi/releases/tag/v19.8.9)（[411bede](https://github.com/can1357/oh-my-pi/tree/411bede3499f8a7489fe8ee64a29dd2a473b1496)）
- [Kimi Code CLI](https://github.com/MoonshotAI/kimi-code/releases/tag/%40moonshot-ai%2Fkimi-code%402.10.2)（[29aa5a3](https://github.com/MoonshotAI/kimi-code/commit/29aa5a365cdee09a6516398da615a9dd1d59b193)）
- [Superpowers](https://github.com/obra/superpowers/releases/tag/v7.1.0)（[522986d](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195)）
- [GSD Core](https://github.com/open-gsd/gsd-core/releases/tag/v1.25.0)（[8360464](https://github.com/open-gsd/gsd-core/tree/83604648bcfb09ff7258d214ba37ced47e0df9)）
- [Cursor pstack](https://github.com/cursor/plugins/tree/6e5454d3122958dd6a90e7299668a37cf2440ec3/pstack)
- [Matt Pocock’s skills](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb)
- [Ponytail](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67)
