# aitcoder 实现说明

## 定位

`aitcoder` 是本机编码与格式化 CLI。编码逻辑留在 `internal/coder`。`aitweb` 不导入该包，只通过插件发现调用 `aitcoder`。

## 包分层

```text
cmd/coder/main.go
  → internal/coder（包名 aicoder：Run、ExecuteWriters、help）
       → internal/coder/registry
       → internal/coder/cmdkit
       → internal/coder/input
       → internal/coder/version
       → internal/coder/base16（subregistry、encode、decode）
       → internal/coder/base32（subregistry、encode、decode）
       → internal/coder/base64（subregistry、encode、decode）
       → internal/coder/base64url（subregistry、encode、decode）
       → internal/coder/json（subregistry、format）
       → internal/coder/yaml（subregistry、format）
       → helpdoc / errhint / aitplugin / toolname / terminal
```

导入方向：`cmd/coder` → `internal/coder` → `internal/pkg/*`。`internal/coder` 不得导入 `internal/web`、`internal/ait` 或其他产品包。`internal/web` 与 `internal/ait` 不得导入 `internal/coder`。

插件命令名是 `coder`（`toolname.Coder`）。二进制名是 `aitcoder`（`toolname.AITCoder`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitcoder/plugin.json`。

编码实现不放进 `internal/pkg`。JSON 用标准库 `encoding/json`，YAML 用 `gopkg.in/yaml.v3`。Base16 用 `encoding/hex`，Base32 用 `encoding/base32`，Base64 用 `encoding/base64.StdEncoding`，Base64url 用 `encoding/base64.URLEncoding`。

## 路由

| argv | 路由 |
|------|------|
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` | `version.Version()`（进入 Cobra 之前） |
| 已注册顶层名（含 `version`、`base16`、`base32`、`base64`、`base64url`、`json`、`yaml`） | Cobra |
| 其他 | errhint + Try |

不支持 `help <cmd>`，用 `aitcoder base64 --help`。父命令上的 `help` 因 `NoArgs` 成为未知命令。叶子命令把位置参数 `help` 当作输入文本。叶子命令关闭 Cobra 旗标解析，因此以 `-` 开头的文本仍是位置参数；`-h` / `--help` 仍打印该叶子帮助。叶子命令自行识别第一个 `--` 分隔符，其后的 `--` 仍是文本；未知的 `--` 旗标仍报错。YAML 文档标记 `---` 仍是位置参数。`json format` 自行识别 `--minify` 与 `--minify=true`。根帮助的 Commands 表来自 `registry.RootHelpEntries()`。父命令帮助的子命令表来自该格式的 `subregistry.Entries()`。嵌套未知命令、未知旗标和多余参数由 `wrapCobraError` 补 Try，Try 按当前顶层命令给出。`version` 后的多余参数返回 `too many arguments`。

## 开闭

新增一种格式时：新建 `internal/coder/<format>/`、`<format>/subregistry`、`<format>/registry/all` 及嵌套子命令包；在该包 `init` 里 `registry.Register`；在 `internal/coder/registry/all/imports.go` blank-import；嵌套子命令在 `<format>/registry/all/imports.go` blank-import。挂载走 `internal/coder/new_root.go` 的 `registry.AttachRoot`，不改已有格式包，不改 `aitweb`。

`internal/coder/input` 只负责输入来源和空输入错误。各格式包自己做编解码。`base16` / `base32` / `base64` / `base64url` 的 `encode` / `decode`、`json format`、`yaml format` 从位置参数或非 TTY stdin 读入，结果写 stdout。管道和 `< file` 都是 stdin；命令不接受文件路径参数，也不写输出文件。

Agent `ExecToolbox` 首期不加入 `coder`。
