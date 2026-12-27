# AiT 编码导读

本文件约束**编码 Agent**如何改这个仓库。产品功能 `ait agent` 是 Agent Loop，不是本文件的读者。

## Scope and precedence

本文件适用于整个仓库。

文档角色：

- [`docs/standards/`](docs/standards/)：如何改仓库
- [`docs/guide/`](docs/guide/)：当前用户可见行为
- [`docs/architecture/`](docs/architecture/)：实现

优先级：当前用户请求 > [`docs/standards/`](docs/standards/) > 本文件 > `docs/guide/` 与 `docs/architecture/`。

规范与说明冲突时：不要用过期说明覆盖规范，也不要擅自改产品行为去迁就过期文档。先停下来问用户。

「Agent」在本文件中指编码 Agent。`ait agent` 是产品功能。远端 PTY 确认规则约束的是产品 Agent Loop，不是让编码 Agent 去操作远程主机。

## Requirement language

- `must` / `must not` / `only` / `never`，以及中文「必须」「不得」「禁止」「仅」，均为强制。只有当前用户请求或已链接的验收标准可以声明例外；编码 Agent 不得自行推断例外。
- `Task scope`：点名的文件与行为，加上编译器或必做验收证明必要的依赖、测试或构建改动。其余改动超出范围。
- `Changed behavior`：直接效果，以及经调用方、消费者、存储、CLI、配置产生的构建期或运行期下游效果。
- 行为仅在点名检查于当前工作树通过后才算 `verified`。否则列出未跑检查与阻塞原因，不得称为已验证。

## Task scope and baseline

- 现有代码表示当前行为，不是重复违规模式的许可。
- 新声明与变更行为必须符合适用规范。复用辅助函数或模式前先检查。测试只证明其断言。
- 不要顺手修复无关违规。若任务改动的执行路径上留下违规，在同一分支修复；若会改变范围外行为，先请求批准。
- 用户未要求时：不提交、不新增 markdown、不做 drive-by 重构。
- 按任务阅读，不要求每次先读完全部文档。
- 提交必须使用 [`docs/standards/project.md`](docs/standards/project.md) 的 `issue: #N` 格式。功能分支名为 `<feature>-<n>`；自动写 commit message 时从当前分支名提取编号。

## Build and validation

需要 Go 1.25+（见 `go.mod`）。页面行为测试需要 Node；CI 会安装 Node 22。

```bash
make build
make fmt
make vet
make test
make test-cross
make check-generate
```

按改动类型选择验收。未跑的检查必须在交付说明中标为 `Not run`，并写明原因。

| 改动 | 必做 |
|------|------|
| 仅文档 / 注释 / 帮助文案且无代码 | `git diff --check`；残留链接扫描 |
| Go / CLI | `make fmt && make vet && make test && make build && make test-cross && make check-generate` |
| TTY / 路径 / exec / 平台工具 | 上表 Go 门禁；`make test-cross` 已含于门禁 |
| 用户可见 CLI 行为 | 同步对应 `docs/guide/`；回归 ID 见 [`docs/standards/change-acceptance.md`](docs/standards/change-acceptance.md) |

文档变更不以 `make test` 为必跑项。若改了脚本注释以外的代码，按 Go 门禁跑。

## Read by task

| 任务 | 先读 |
|------|------|
| 任意改动 | 本文件；相关 [`docs/standards/`](docs/standards/) |
| Go 生成或重构 | [`docs/standards/go.md`](docs/standards/go.md) |
| 包分层、注册、`--help` | [`docs/standards/cli.md`](docs/standards/cli.md) |
| 合并、回归、新功能验收 ID | [`docs/standards/change-acceptance.md`](docs/standards/change-acceptance.md) |
| 提交、密钥测试、方案归档 | [`docs/standards/project.md`](docs/standards/project.md) |
| 用户可见行为 | 对应 [`docs/guide/`](docs/guide/) |
| 实现与分层 | 对应 [`docs/architecture/`](docs/architecture/)；总览 [`docs/architecture/overview.md`](docs/architecture/overview.md) |
| 文档索引 | [`docs/README.md`](docs/README.md) |

入口事实：裸 `ait` 与 `ait shell` 进入工具箱 shell（`ait>`）。Agent Loop **仅**经 `ait agent`（远程为 `ait agent connect`）。

## Hard prohibitions

- `aitssh` **无 AI**：无 `aitssh ai`，无会话内 AI meta。
- `internal/ait` **不得**直接 import `internal/ssh`、`internal/log`、`internal/host`、`internal/img`；插件执行走 `internal/pkg/tooldispatch`。
- 产品 Agent Loop：未确认不得向远程 PTY 写入命令；只读命令自动放行。
- 不得提交密钥、`.env`、带真实 API key 的 `config.yaml`、或 `session_unlock.yaml`。API key 在 `config.yaml`（`ai.providers.<id>.api_key`）；SSH 会话解锁口令在 `<AppRoot>/session_unlock.yaml`。密码不得存进 SQLite。
- 不得把真实个人主机名、FQDN、SSH 端口或 IP 写入仓库。使用 `*.example.com`、`devhost`、端口 `2222`。
- 需要真实 API key 的测试必须 `t.Skip`（或 `creds.SkipIfNeedsSecrets`）。
- 用户未要求时不得提交。提交格式见 [`docs/standards/project.md`](docs/standards/project.md)。无 `os-artificer/AiT` issue 编号不得提交。优先从当前分支名 `<feature>-<n>` 提取编号；提取不到时先问用户，并确认该 issue 存在。
