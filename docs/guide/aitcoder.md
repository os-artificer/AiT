# aitcoder

本机编码与格式化。覆盖 Base2、Base8、Base16、Base32、Base64、Base64url、URL、JSON、YAML。`bin` 是 `base2` 的别名，`oct` 是 `base8` 的别名，`hex` 是 `base16` 的别名。

发布的二进制是 `aitcoder`。工具箱插件命令是 `coder`（`ait coder …`）。

## 构建

```bash
make build   # → bin/aitcoder
./bin/aitcoder --help
```

## 用法

```text
aitcoder [command]
aitcoder base2 encode [text]
aitcoder base2 decode [text]
aitcoder bin encode [text]
aitcoder bin decode [text]
aitcoder base8 encode [text]
aitcoder base8 decode [text]
aitcoder oct encode [text]
aitcoder oct decode [text]
aitcoder hex encode [text]
aitcoder hex decode [text]
aitcoder base16 encode [text]
aitcoder base16 decode [text]
aitcoder base32 encode [text]
aitcoder base32 decode [text]
aitcoder base64 encode [text]
aitcoder base64 decode [text]
aitcoder base64url encode [text]
aitcoder base64url decode [text]
aitcoder url encode [flags] [text]
aitcoder url encode --keep-reserved [text]
aitcoder url encode --form [text]
aitcoder url decode [flags] [text]
aitcoder url decode --form [text]
aitcoder json format [--minify] [text]
aitcoder yaml format [text]
aitcoder version
```

无参数时打印帮助。`aitcoder` 没有默认编码动作。父命令 `base2` / `bin` / `base8` / `oct` / `hex` / `base16` / `base32` / `base64` / `base64url` / `url` / `json` / `yaml` 在没有子命令时打印该命令帮助。`-V` / `--version` 在进入 Cobra 前打印版本行。`version` 是已注册子命令。帮助用 `--help`。不支持 `help <cmd>`。叶子命令上的位置参数 `help` 按普通文本处理。

## 输入

`base2 encode`、`base2 decode`、`bin encode`、`bin decode`、`base8 encode`、`base8 decode`、`oct encode`、`oct decode`、`hex encode`、`hex decode`、`base16 encode`、`base16 decode`、`base32 encode`、`base32 decode`、`base64 encode`、`base64 decode`、`base64url encode`、`base64url decode`、`url encode`、`url decode`、`json format`、`yaml format` 都不要求文件参数。有位置参数时使用该参数。以 `-` 开头的文本也可以作为位置参数，例如 `aitcoder yaml format '- a'` 和 `aitcoder json format '-1'`。未知的 `--` 旗标返回错误。`--` 结束旗标解析，其后的 `--` 可作为文本，例如 `aitcoder base64 encode -- --`。没有位置参数且 stdin 不是终端时读取 stdin，包括管道和文件重定向。`< file` 只是可选的 stdin 来源，不是必需的文件参数。管道会保留 stdin 中的换行，因此 `echo hello | aitcoder base64 encode` 编码的是 `hello\n`，与参数 `hello` 的结果不同；`echo hello | aitcoder base2 encode` 同样编码 `hello\n`。没有位置参数且 stdin 是终端时返回错误，避免交互终端挂起等待输入。空输入非法。

`base2` / `base8` 的 encode 输出含空格。decode 的位置参数必须把整段文本当作一个参数，因此要加引号。管道和 `< file` 不需要按字节拆参数。

```text
aitcoder json format '{"b":1,"a":2}'
echo '{"a":1}' | aitcoder json format --minify
aitcoder json format < data.json
aitcoder yaml format 'a: 1'
echo 'a: 1' | aitcoder yaml format
aitcoder yaml format < data.yaml
aitcoder base2 encode hello
echo hello | aitcoder base2 encode
aitcoder base2 encode < notes.txt
aitcoder base2 decode '01101000 01100101 01101100 01101100 01101111'
echo '01101000 01100101 01101100 01101100 01101111' | aitcoder base2 decode
aitcoder base2 decode < encoded.txt
aitcoder bin encode hello
aitcoder base8 encode hello
aitcoder base8 decode '150 145 154 154 157'
echo '150 145 154 154 157' | aitcoder base8 decode
aitcoder oct encode hello
aitcoder hex encode hello
echo hello | aitcoder hex encode
aitcoder hex encode < notes.txt
aitcoder hex decode 68656c6c6f
aitcoder hex decode 0xfa
echo 68656c6c6f | aitcoder hex decode
aitcoder hex decode < encoded.txt
aitcoder base16 encode hello
echo hello | aitcoder base16 encode
aitcoder base16 encode < notes.txt
aitcoder base16 decode 68656c6c6f
echo 68656c6c6f | aitcoder base16 decode
aitcoder base16 decode < encoded.txt
aitcoder base32 encode hello
echo hello | aitcoder base32 encode
aitcoder base32 encode < notes.txt
aitcoder base32 decode NBSWY3DP
echo NBSWY3DP | aitcoder base32 decode
aitcoder base32 decode < encoded.txt
aitcoder base64 encode hello
echo hello | aitcoder base64 encode
aitcoder base64 encode < notes.txt
aitcoder base64 decode aGVsbG8=
echo aGVsbG8= | aitcoder base64 decode
aitcoder base64 decode < encoded.txt
aitcoder base64url encode 'https://example.com/?q=hello world'
echo 'https://example.com/?q=hello world' | aitcoder base64url encode
aitcoder base64url encode < notes.txt
aitcoder base64url decode aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA==
echo aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA== | aitcoder base64url decode
aitcoder base64url decode < encoded.txt
aitcoder url encode 'hello?'
echo 'hello?' | aitcoder url encode
aitcoder url encode < notes.txt
aitcoder url encode --keep-reserved 'https://example.com/a b'
aitcoder url encode --form 'hello world'
aitcoder url decode 'hello%3F'
echo 'hello%3F' | aitcoder url decode
aitcoder url decode < encoded.txt
aitcoder url decode --form 'hello+world'
```

`aitweb` 调用时 stdin 是管道，走读取 stdin 的路径。二进制内容走 stdin，不走位置参数。

## 输出

`base2 encode`、`bin encode`、`base8 encode`、`oct encode`、`hex encode`、`base16 encode`、`base32 encode`、`base64 encode`、`base64url encode`、`url encode`、`json format`、`yaml format` 写文本，末尾换行。`base2 decode`、`bin decode`、`base8 decode`、`oct decode`、`hex decode`、`base16 decode`、`base32 decode`、`base64 decode`、`base64url decode`、`url decode` 按原始字节写 stdout，不追加换行。结果写到 stdout，因此可以再 `|` 或 `>`。非法输入和未知子命令返回错误，并带 `Try:` 提示，不写半截结果。

`base2` / `bin` 按字节输出 8 位二进制，字节之间一个空格，例如 `hello` 得到 `01101000 01100101 01101100 01101100 01101111`。`base8` / `oct` 按字节输出三位八进制，不足补零，例如 `hello` 得到 `150 145 154 154 157`。decode 先去掉全部空白和可选的 `0b` / `0B`、`0o` / `0O` 前缀，再按固定位宽还原；同时接受带空格和不带空格的文本。去掉空白和前缀后，二进制长度必须是 8 的倍数，八进制长度必须是 3 的倍数且每组不超过 `377`。不接受省略前导零的 `1101000` 或 `77`。

`hex` / `base16` 使用小写 hex；decode 接受大小写，也接受 `0x` / `0X` 前缀，例如 `hex decode 0xfa`。单个值可以整段带一个前缀。多个值可以用空格分开，但每个值都要带 `0x` 前缀，例如 `hex decode '0x68 0x65'`。拒绝奇数长度，也拒绝不带前缀的内部空格，因此 `hex decode '68 65 6c 6c 6f'` 失败。`base2` / `bin` decode 接受 `0b` / `0B` 前缀，`base8` / `oct` decode 接受 `0o` / `0O` 前缀；前缀可以加在整段文本或每个空白分隔的字节组上。`base32` 使用 RFC 4648 大写字母表并带 padding；decode 不接受小写或缺 padding。`base64` 使用标准字母表 `+/` 并带 padding。`base64url` 使用 URL 安全字母表 `-_` 并带 padding，适合 JWT，以及要放进 URL 的 token。百分号编码用 `url encode` / `url decode`。

`url encode` / `url decode` 做百分号编解码，不解析 URI，不拆 query，不拆表单 name/value。默认 encode 按 RFC 3986 编码组件数据，只保留 `A-Z a-z 0-9 - . _ ~`，空格写成 `%20`，输出大写 hex。`!'()*`、`/`、`?`、`:`、`&`、`=`、`+` 都会编码。`--keep-reserved` 假定输入里的 reserved 是分隔符，额外保留 `: / ? # [ ] @ ! $ & ' ( ) * + , ; =`；空格仍是 `%20`，`%` 编成 `%25`。`--form` 按 WHATWG 编码单个表单字段，只保留 `A-Z a-z 0-9 * - . _`，空格写成 `+`，`~` 编成 `%7E`。`--form` 与 `--keep-reserved` 仅在两者都为 true 时互斥。已含 `%XX` 的文本再 encode 会二次编码。UTF-8 文本按字节编码，例如 `你好` 变成 `%E4%BD%A0%E5%A5%BD`。

默认 decode 还原全部 `%XX`，`+` 保持为 `+`。`--form` decode 先把字面 `+` 换成空格，再还原 `%XX`，因此 `%2B` 得到 `+`。decode 接受大小写 hex，不去掉输入空白。非法 `%`、`%2`、`%GG` 返回错误。同模式 encode 后再 decode 得到原文。因为 decode 不去掉换行，`url encode 'hello?' | url decode` 会得到 `hello?` 加上 encode 写出的换行。查询值若含 `&` 或 `=`，先对单个值做默认 encode，再自行拼接。整段表单 body 由调用方逐值 `--form` 编码后拼接 `=` 与 `&`。不做 IDNA / punycode，也不实现 decodeURI。

`json format --minify` 与 `json format --minify=true` 输出紧凑 JSON。JSON 会拒绝多余 trailing token。YAML format 会重新编码，注释和原有键顺序不保证保留；`null`、`~` 与 `---` 是合法文档；多余 YAML 文档会被拒绝。首期没有 YAML minify 旗标。`json` / `yaml` 首期只做 format。

Agent Loop 不会自动执行 `coder`。
