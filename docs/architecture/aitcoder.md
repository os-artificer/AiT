# aitcoder 实现说明

## 定位

`aitcoder` 是本机编码与格式化 CLI。编码逻辑留在 `internal/coder`。`aitui` 不导入该包，只通过插件发现调用 `aitcoder`。

## 包分层

```text
cmd/coder/main.go
  → internal/coder（包名 aicoder：Run、ExecuteWriters、help）
       → internal/coder/registry
       → internal/coder/cmdkit
       → internal/coder/input
       → internal/coder/version
       → internal/coder/base2（subregistry、encode、decode）
       → internal/coder/bin（subregistry、encode、decode；复用 base2 的 Encode/Decode）
       → internal/coder/base8（subregistry、encode、decode）
       → internal/coder/oct（subregistry、encode、decode；复用 base8 的 Encode/Decode）
       → internal/coder/hex（subregistry、encode、decode；复用 base16 的 Encode/Decode）
       → internal/coder/base16（subregistry、encode、decode）
       → internal/coder/base32（subregistry、encode、decode）
       → internal/coder/base64（subregistry、encode、decode）
       → internal/coder/base64url（subregistry、encode、decode）
       → internal/coder/url（subregistry、encode、decode）
       → internal/coder/json（subregistry、format）
       → internal/coder/yaml（subregistry、format）
       → helpdoc / errhint / aitplugin / toolname / terminal / coderfail
```

导入方向：`cmd/coder` → `internal/coder` → `internal/pkg/*`。`internal/coder` 不得导入 `internal/ui`、`internal/ait` 或其他产品包。`internal/ui` 与 `internal/ait` 不得导入 `internal/coder`。

插件命令名是 `coder`（`toolname.Coder`）。二进制名是 `aitcoder`（`toolname.AITCoder`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitcoder/plugin.json`。

编码实现不放进 `internal/pkg`。JSON 用标准库 `encoding/json`，YAML 用 `gopkg.in/yaml.v3`。Base16 用 `encoding/hex`，Base32 用 `encoding/base32`，Base64 用 `encoding/base64.StdEncoding`，Base64url 用 `encoding/base64.URLEncoding`。Base2 / Base8 按字节编码，encode 输出带空格文本。decode 接受 `0b` / `0B`、`0o` / `0O` 前缀。Base16 / hex decode 接受 `0x` / `0X` 前缀；多个带前缀的值可以用空格分开。URL 百分号编码按字节扫描；默认 decode 用 `net/url.PathUnescape`，`--form` decode 用 `net/url.QueryUnescape`。encode 不调用 `PathEscape` / `QueryEscape`。

## 路由

| argv | 路由 |
|------|------|
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` | `version.Version()`（进入 Cobra 之前） |
| 已注册顶层名（含 `version`、`base2`、`bin`、`base8`、`oct`、`hex`、`base16`、`base32`、`base64`、`base64url`、`url`、`json`、`yaml`） | Cobra |
| 其他 | errhint + Try |

不支持 `help <cmd>`，用 `aitcoder base64 --help`。父命令上的 `help` 因 `NoArgs` 成为未知命令。叶子命令把位置参数 `help` 当作输入文本。叶子命令关闭 Cobra 旗标解析，因此以 `-` 开头的文本仍是位置参数；`-h` / `--help` 仍打印该叶子帮助。叶子命令自行识别第一个 `--` 分隔符，其后的 `--` 仍是文本；未知的 `--` 旗标仍报错。YAML 文档标记 `---` 仍是位置参数。`json format` 自行识别 `--minify` 与 `--minify=true`。`url encode` 自行识别 `--keep-reserved`、`--form` 及其 `=true|false` 形式。`url decode` 自行识别 `--form`。根帮助的 Commands 表来自 `registry.RootHelpEntries()`。父命令帮助的子命令表来自该格式的 `subregistry.Entries()`。嵌套未知命令、未知旗标和多余参数由 `wrapCobraError` 补 Try，Try 按当前顶层命令给出。`version` 后的多余参数返回 `too many arguments`。

## 开闭

新增一种格式时：新建 `internal/coder/<format>/`、`<format>/subregistry`、`<format>/registry/all` 及嵌套子命令包；在该包 `init` 里 `registry.Register`；在 `internal/coder/registry/all/imports.go` blank-import；嵌套子命令在 `<format>/registry/all/imports.go` blank-import。挂载走 `internal/coder/new_root.go` 的 `registry.AttachRoot`，不改已有格式包，不改 `aitui`。

别名命令同样各自注册顶层名，并自建 Cobra 命令树。`bin` / `oct` / `hex` 的 encode / decode 分别调用 `base2` / `base8` / `base16` 的 `Encode` / `Decode`。禁止把主命令的同一个 `*cobra.Command` 再挂到别名父命令下。主命令包不导入别名包。`execute_writers.go` 在进 Cobra 前检查 `registry.IsRegistered`，因此别名必须各自注册。用别名调用时，`--help` 与 Try 使用该别名。

`internal/coder/input` 只负责输入来源和空输入错误。各格式包自己做编解码。`base2` / `bin` / `base8` / `oct` / `hex` / `base16` / `base32` / `base64` / `base64url` / `url` 的 `encode` / `decode`、`json format`、`yaml format` 从位置参数或非 TTY stdin 读入，结果写 stdout。管道和 `< file` 都是 stdin；命令不接受文件路径参数，也不写输出文件。

Agent `ExecToolbox` 首期不加入 `coder`。
