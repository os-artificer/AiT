# aitcoder

本机编码与格式化。首期覆盖 Base64、JSON、YAML。

发布的二进制是 `aitcoder`。工具箱插件命令是 `coder`（`ait coder …`）。

## 构建

```bash
make build   # → bin/aitcoder
./bin/aitcoder --help
```

## 用法

```text
aitcoder [command]
aitcoder base64 encode [text]
aitcoder base64 decode [text]
aitcoder json format [--minify] [text]
aitcoder yaml format [text]
aitcoder version
```

无参数时打印帮助。`aitcoder` 没有默认编码动作。父命令 `base64` / `json` / `yaml` 在没有子命令时打印该命令帮助。`-V` / `--version` 在进入 Cobra 前打印版本行。`version` 是已注册子命令。帮助用 `--help`。不支持 `help <cmd>`。叶子命令上的位置参数 `help` 按普通文本处理。

## 输入

有位置参数时使用该参数。以 `-` 开头的文本也可以作为位置参数，例如 `aitcoder yaml format '- a'` 和 `aitcoder json format '-1'`。未知的 `--` 旗标返回错误。`--` 结束旗标解析，其后的 `--` 可作为文本，例如 `aitcoder base64 encode -- --`。没有位置参数且 stdin 不是终端时读取 stdin，包括管道和文件重定向。管道会保留 stdin 中的换行，因此 `echo hello | aitcoder base64 encode` 编码的是 `hello\n`，与参数 `hello` 的结果不同。没有位置参数且 stdin 是终端时返回错误，避免交互终端挂起等待输入。空输入非法。

```text
aitcoder json format '{"b":1,"a":2}'
echo '{"a":1}' | aitcoder json format --minify
aitcoder json format < data.json
aitcoder yaml format 'a: 1'
echo 'a: 1' | aitcoder yaml format
aitcoder base64 encode hello
echo hello | aitcoder base64 encode
```

`aitweb` 调用时 stdin 是管道，走读取 stdin 的路径。二进制内容走 stdin，不走位置参数。

## 输出

`base64 encode`、`json format`、`yaml format` 写文本，末尾换行。`base64 decode` 按原始字节写 stdout，不追加换行。非法输入和未知子命令返回错误，并带 `Try:` 提示，不写半截结果。

`json format --minify` 与 `json format --minify=true` 输出紧凑 JSON。JSON 会拒绝多余 trailing token。YAML format 会重新编码，注释和原有键顺序不保证保留；`null`、`~` 与 `---` 是合法文档；多余 YAML 文档会被拒绝。首期没有 YAML minify 旗标。`json` / `yaml` 首期只做 format。

Agent Loop 不会自动执行 `coder`。
