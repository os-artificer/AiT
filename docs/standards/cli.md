# CLI 与包分层

如何组织命令包、注册与 `--help`。实现细节以各工具 [`docs/architecture/`](../architecture/) 为准；本文件与对应架构文档冲突时，先停下来问用户。

## 工具箱调用链

`cmd/<tool>` → `internal/<app>`（或 `aitkeep` 的 `internal/pkg/keepalive`）→ 子命令包 → `internal/pkg/*`（共享，不拥有产品子命令）。

- `internal/pkg` **不得**导入应用包。
- `internal/ait` **不得**导入 `internal/ssh`、`internal/log`、`internal/host` 或 `internal/img`（插件执行走 `internal/pkg/tooldispatch`）。
- 各工具分层细节见 [`docs/architecture/overview.md`](../architecture/overview.md) 与对应 `docs/architecture/<tool>.md`。

## aissh

权威细节：[docs/architecture/aissh.md#package-layering](../architecture/aissh.md#package-layering)。该节变更时同步本文件。

### 调用链

`cmd/ssh` → `internal/ssh`（包 **`aissh`**：`Run`、`Execute`、`NewManager`）→ `internal/ssh/<cmd>`（每个子命令闭环）→ `internal/pkg/*`。

**目录与包名：** `internal/ssh/` 使用 Go 包 `aissh`（二进制 `aitssh`，插件命令 `ssh`，`cmd/ssh`；目录短名 `ssh`）。已注册子命令目录的包名与 Cobra 一致（`shell`、`session`、…）。**`internal/ssh/connect/`** 是 SSH connect 路由包（不注册为 Cobra 子命令）。

### 子命令包（`internal/ssh/<cmd>/`）

每个顶层命令一个包，拥有：`Name`、`flags.go`、`parse.go`、`cmd.go`（`New`）、`help.go`、`run.go`、**`register.go`**（`init` → `registry.Register`）。

- **不要**新建 `internal/pkg/aitcmd` 或仅含名称的常量包。
- **不要**做薄封装、把 parse 放在别处（每个命令一个闭环包）。

### Registry（OCP）

- 根：`registry.AttachRoot` 在 `internal/ssh/cli_root.go`；根 help 经 `registry.RootHelpEntries()` / `pkg/helpdoc.WriteRootHelp`（[`registry/root_help.go`](../../internal/ssh/registry/root_help.go)）。
- **不要**为新顶层或嵌套命令手改 `AddCommand` 列表。
- 新顶层：`internal/ssh/<cmd>/` + `_ "…/registry/all/imports.go"`。
- 嵌套（`aitssh config` / `ssh config`，…）：父级 `<parent>/subregistry` + 子级 `register.go` + `<parent>/registry/all/imports.go`。Ops AI 管理命令在 **`internal/ait/agent`**（不在 `internal/ssh`）。

### 包名 = 命令名

**例外：** `internal/ssh/` 根包为 **`aissh`**（目录 `ssh`，二进制 `aitssh`，插件 `ssh`）。其余目录/包 = Cobra 名（`shell`、`session`、`config/set`）。**`internal/ssh/connect/`** 是 connect 路由（不 `registry.Register`）。无 `*cmd` 包后缀。Agent Loop 内核：**`internal/pkg/agentcore`** + **`internal/pkg/agentui`** + **`internal/pkg/agentops`** + **`internal/pkg/agentwire`**；**`internal/ait/agent`** 接线管理 CLI + connect；交互 Loop：**`internal/ait/loop`**，经 **`internal/ait/router`**。插件执行：**`internal/pkg/tooldispatch`**。CLI `session`：`internal/ssh/session`（引用 pkg session 时别名 `pkgsession`）。

## 平台抽象（`osport` / `appinit`）

- 客户端本地 OS 实现收敛到 `internal/pkg/osport`（`os/<goos>/Backends()`，叶子按优先级注册，`backends.Set`）。
- `appinit.MustInit`（仅由 `cmd/*/main.go` 在 `Run` 前调用）绑定门面；nil 字段安装门面不支持实现。
- 门面（`hostlogin`、`logsrc`、`hoststats`、`keepalive`）不得导入 `osport/os/*`、`osport/backends` 或 `appinit`。见 [`docs/architecture/osport.md`](../architecture/osport.md)。

## `ait` 工具箱入口（`internal/ait/`）

- **`router/`** — 顶层 argv 路由（Loop、`agent` 管理、插件别名、`shell` REPL）。
- **`loop/`** — 启动 Agent Loop（`agent.RunLoop` 包装）。
- **`dispatch/`** — 顶层插件执行（`tooldispatch`）。
- **`agent/`** — `ait agent` Cobra 管理子树（`connect`、`model`、`provider`、`ollama`、`config`）。
- 根包 **`ait`** — `Run`、`Execute`、shell REPL（裸 `ait` / `ait shell`）、help；Agent Loop 经 `ait agent`（**无**独立 `cmd/ai` 二进制）。

## `helpdoc`

- 共享：`internal/pkg/helpdoc`。
- 各命令正文：该工具命令包内的 `help.go`（嵌套：`<parent>/<sub>/help.go`）。`aitssh` 为 `internal/ssh/<cmd>/help.go`；`aitimg` / `aitlog` / `aithost` 为 `internal/img`、`internal/log`、`internal/host` 下对应命令包。

## `clihints`（Try SSOT）

- 共享 errhint Try 示例行：[`internal/pkg/clihints`](../../internal/pkg/clihints/try_lines.go)。
- `internal/ssh` 与 `internal/pkg/ssh/*` 引用 `clihints` 常量；不要重复字面量，例如 `aitssh session --list`。

## `internal/pkg`

- 共享 OpenSSH argv：`internal/pkg/ssh/openssh`。
- **不得**导入 `internal/ssh`。
- Meta `!ait get`/`put`：协议名在 `internal/pkg/ssh/client/transfer`（`CmdGet`/`CmdPut`）；测试与 `internal/ssh` 中 `get.Name` / `put.Name` 对齐。

## 重构

语义不变；回归 ID 与门禁见 [`change-acceptance.md`](change-acceptance.md)。门禁命令：

```bash
make fmt && make vet && make test && make build && make test-cross && make check-generate
```

## CLI 帮助版式

须同时遵守 [`go.md`](go.md)。

### 禁止

- 仅依赖 Cobra 默认 `-h` 模板
- 在 `cli/*.go` 内联大段 help 字符串
- get/put 各一份重复 OpenSSH 全文；每个 `newXxxCmd` 复制 `SetHelpFunc` 样板

### 必须

- 共用排版在 [`internal/pkg/helpdoc`](../../internal/pkg/helpdoc)（`Body`、`Bind`、`WriteTransferHelp`、OpenSSH 块）
- 各命令正文在对应命令包的 **`help.go`**（嵌套子命令在 **`<parent>/<sub>/help.go`**）
- OpenSSH / Not supported **只**在 [`internal/pkg/helpdoc`](../../internal/pkg/helpdoc)（`common.go` / helpers）
- Cobra 绑定：`pkghelpdoc.Bind(cmd, WriteHelp)`（见 [`bind.go`](../../internal/pkg/helpdoc/bind.go)）
- get/put：**一个** `WriteTransferHelp(w, cmdName)`
- `Long`: `Run 'aissh <cmd> --help' for usage and examples.`（或 `pkghelpdoc.LongHint`；其他工具用对应二进制名）
- `SilenceUsage: true`

### 用户可见报错（Hint 模板）

- 参数/校验/可恢复操作类错误使用 [`internal/pkg/errhint`](../../internal/pkg/errhint)：`errhint.WithTry(cause, explanation, tries...)`。
- 首行保留 sentinel（供 `errors.Is`）；空行 + 一句说明 + `Try:` + 每行 2 空格缩进的命令；**错误字符串不含 `AiT:`**（由 `errhint.Print` 按 CLI/REPL/SSH 加前缀）。
- 禁止 `; use ...` 单行堆叠长 hint；不把 hint 正文写进 `--help`（仍用 `pkghelpdoc`）。

### 章节顺序

首行说明 →（可选）说明段 → `Usage:` → `Arguments:` →（可选）`Flag order:` → 标志段 →（SSH 类）`Not supported:` → `Examples:` → 尾注 `  -h, --help      help for <cmd>`

### 自定义 argv（SSH connect / get / put）

- `DisableFlagParsing: true`
- `RunE`: `pkghelpdoc.HelpRequested(argv)` 早退
- `MarkHidden("help")`

### 新命令 checklist

1. 在命令包增加 `WriteHelp` + 测试（`Usage:`、`Examples:`、尾注）
2. `New()` 内 `pkghelpdoc.Bind(cmd, WriteHelp)`
3. 顶层：该工具 `registry.Register` + `registry/all/imports.go`；父命令子节点：`<parent>/subregistry` + `<parent>/registry/all/imports.go`
4. 父级 `--help` 子命令表从 `subregistry.Entries()` 生成，勿手写 growing `AddCommand` 列表
5. REPL/meta 若暴露则更新 shell/meta 帮助索引

### 回归

仅改 help 展示；不得改 `Run`/`RunE` 业务逻辑。`aitssh` 参考 [`connect/help.go`](../../internal/ssh/connect/help.go)（`HelpFull` golden）与 [`internal/pkg/helpdoc`](../../internal/pkg/helpdoc) 共用块。
