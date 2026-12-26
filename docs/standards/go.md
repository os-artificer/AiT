# Go 约定

生成或重构 Go 代码时必须遵守。模块路径：`github.com/os-artificer/AiT`。

## 总则：可读性优先

本文件全部约定以可读性为最高优先级。与其它条款冲突时，默认选择更易读的写法。

仅在确有性能瓶颈、且优化会牺牲可读性时例外；须在改动处用简短注释说明性能理由。禁止为炫技牺牲清晰度。

## 1. import 顺序

三组，组间各空一行：

1. 标准库
2. 本项目包（`github.com/os-artificer/AiT/...`）
3. 第三方包

`make fmt` / `goimports` 后确认组间空行仍在。

```go
import (
	"context"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/store"

	"github.com/spf13/cobra"
)
```

## 2. 文件内声明顺序

自上而下：

1. 包注释（如有）
2. `package` 与 `import`（见 §1）
3. 文件级 **`var`**（本文件全部 `var`，先于 `const`）
4. 文件级 **`const`**（本文件全部 `const`）
5. **类型单元**（见下）
6. **包级函数**（无 receiver 的 `func`；见 §4 优先独立文件；可见性见 §3）

**类型单元**：

- **带方法的 type**：`type` 声明紧接其全部 methods（同一 receiver 上可见性见 §3）；同一文件可有多个此类单元，自上而下排列。
- **无方法的 `type`**（struct / interface / alias 等）：可单独成段，放在任一 method-bearing 单元之前或之后。
- **禁止**：在某一 struct 的 methods 之间插入无关 `type` 或包级 `func`；文件级 `var` / `const` 出现在任意 `func` 之后；`const` 块出现在 `var` 之前。

```go
var rootSubcommands = []rootSubcommand{ ... }

const (
	rootHelpIntroMain = "..."
	rootHelpUsage     = "ait [command]"
)

type rootSubcommand struct {
	name string
	desc string
}

func formatRootSubcommands() string { ... }

// WriteRootHelp prints ait --help to w.
func WriteRootHelp(w io.Writer) error { ... }
```

## 3. 函数按可见性排序

- **包级函数**：导出（大写开头）在前，未导出在后。
- **方法**：同一 receiver 上，导出方法在前，未导出在后。

## 4. 非 struct 函数独立文件

无 receiver 的包级函数放在独立文件中（如 `*_helpers.go`、`*_parse.go`），仍遵守第 3 条排序。

例外：`cmd/ssh/main.go`（及各 `cmd/<tool>/main.go`）仅保留极简 `main`。

## 5. 禁止硬编码

魔法字符串、数字、重复字面量须提为命名常量：

- **多文件共享**：包内统一文件（如 `constants.go`）或该子包约定的单一常量文件。
- **仅本文件使用**：放在该文件首部，先 `var` 后 `const`（§2 第 3–4 步），再类型单元与函数。

## 6. 单 struct 单文件

每个 `.go` 文件最多包含**一个**带方法定义的 struct。

纯数据结构（无方法，或仅作 JSON/SQL/配置字段承载）不受限；可集中在 `types.go` 或与相关逻辑同包分文件。

## 7. 导出函数注释

所有包级**导出**函数、方法须有完整 godoc：

- 功能说明
- 每个参数的含义与限制
- 返回值说明
- 若返回 `error`，注释中列出**可能**的错误条件（类型或场景）

```go
// Login starts an SSH session for dest.
// host is the SSH destination; alias, if non-empty, must be unique in the store.
// Returns store.ErrNotFound if alias is unknown, or a dial/auth error from ssh/client.
func Login(ctx context.Context, host, alias string) (*Session, error) { ... }
```

参考：[Go Doc Comments](https://go.dev/doc/comment)

## 8. 行宽

- 单行（含注释）不超过 **150** 个字符。
- 超长时：拆行、提取变量或辅助函数、缩短命名；避免无意义换行。
- `go fmt` 不检查行宽；生成/重构后需目视或 IDE 标尺（`.editorconfig` 中 `max_line_length = 150`）确认。

## 9. 嵌套层级

- 控制流（`if` / `for` / `switch` / `select`）嵌套**最多 2 层**；第 3 层及以上须重构。
- **如非必要**不超 2 层：协议解析、状态机等确实需要更深嵌套时允许，须加一行注释说明为何不能扁平化。
- 优先：提前 `return` / `continue` / `break`、卫语句、提取未导出函数（遵守 §4 独立文件约定）。

```go
// 不推荐：3 层嵌套
for _, s := range sessions {
	if s.Active {
		if s.Tmux {
			attach(s)
		}
	}
}

// 推荐：卫语句，至多 2 层
for _, s := range sessions {
	if !s.Active || !s.Tmux {
		continue
	}
	attach(s)
}
```

## 10. 可读性优先（细则）

- 与其它条款冲突时，默认选更易读的写法（见总则）。
- 性能优化（内联、减少分配、合并循环等）仅在 profiling 或明确热点路径上采用；改动处注释性能理由。
- 禁止：过度一行写法、晦涩缩写、无注释的深嵌套。

## 11. 函数内职责块空行

同一函数内，按**职责阶段**分块，块与块之间保留**恰好一行**空行，便于扫读。

**典型分块**：

- 入参校验 / 默认值
- 资源获取（open、dial、NewSession）
- 核心业务逻辑
- 清理（defer、关闭连接）

**不必**额外空行：

- 紧密相关的 2–3 行（如 `err := f(); if err != nil { return err }`）
- 同一 `switch` / `case` 内连续赋值
- 函数体极短（约 ≤5 行）且仅单一职责

`go fmt` 不会自动插入职责空行；生成/重构后需目视检查。

```go
func Load(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("empty id")
	}

	sess, err := m.store.GetSession(id)
	if err != nil {
		return err
	}

	client, err := m.dial(sess)
	if err != nil {
		return err
	}
	defer client.Close()

	return m.attach(ctx, client, sess)
}
```

## 格式与测试

- 缩进用 **tab**；对触及的包运行 `make fmt`（或 `go fmt ./...`）
- 测试：`*_test.go` 与实现同目录；保持 `make test` 通过
- `internal/` 包为模块私有 — 应用代码放在对应 `internal/<app>`，不要在 `cmd/` 重复
- 优先标准库；仅在需要时添加依赖
- 错误处理：从 `Run` 与调用方返回 error；避免静默吞掉错误

```go
// cmd/ssh — keep thin (binary aitssh; package aissh.Run)
func main() {
    if err := aissh.Run(os.Args[1:]); err != nil {
        os.Exit(1)
    }
}
```

## 复用、可读性与避免重复

与上文冲突时以本文件为准（可读性优先）。

### 优先级

1. **可读性 / 可维护性** — 扫读即可理解控制流与职责。
2. **合理复用与扩展** — 单一事实来源、对称命令共用实现。
3. **行数最少** — 不得为少几行牺牲清晰度。

### 必须先复用

加功能前在仓库内搜索已有实现：

- 同包 `*_helpers.go`、已有导出函数
- 共享包：`internal/pkg/helpdoc`、`internal/pkg/ssh/stricthostkey`、`internal/pkg/terminal` 等
- Cobra 接线：`pkghelpdoc.Bind`（[`internal/pkg/helpdoc/bind.go`](../../internal/pkg/helpdoc/bind.go)）；顶层 `registry.AttachRoot`、嵌套 `subregistry`

能委托或提取共享则**不得**复制粘贴第二份 10+ 行逻辑。

### 允许的设计模式（克制使用）

| 模式 | 适用场景 |
|------|----------|
| **DRY** | OpenSSH 帮助段、HostKey 规范化、CRLF writer 等只维护一处 |
| **Builder / Template** | 帮助章节拼装（`helpBody`）、可变步骤管道 |
| **Strategy** | 对称命令（get/put、`WriteTransferHelp(cmdName)`） |
| **Facade** | 集中 Cobra 接线（`bindHelp`、`bindCustomArgvHelp`） |
| **Extract Method** | 两处以上相同语义的真实重复块 |

### 禁止

- 两处各写一份相同大段逻辑（镜像 `WriteGetHelp` / `WritePutHelp`）
- 为「模式」增加 ≥3 层间接、无可读性收益的抽象
- 仅改字符串却复制整文件
- 重构时顺手改业务分支、错误文案或默认值

### 何时提取 / 何时不提取

**提取**：≥2 处真实调用、语义相同、今后还会加同类（如新子命令 help）。

**不提取**：仅用一次；提取后需跳转过多才能读懂；未 profile 前的性能向抽象。

### 重构约束

- **语义不变**；已修复行为不得回退（全量 `make test`）
- 重构 = 搬迁 + 合并，非顺带改业务

### 领域规则索引

- CLI `--help` 版式 → [`cli.md`](cli.md)

### 示例

```go
// 推荐
helpdoc.WriteTransferHelp(w, "get")

// 不推荐：两份各粘贴 OpenSSH 列表
func WriteGetHelp(...) { /* 大段重复 */ }
func WritePutHelp(...) { /* 大段重复 */ }
```
