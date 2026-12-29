# 未发布

## platform

- 【Added】全仓 PAL：`internal/pkg/osport` + `appinit.MustInit`（`cmd/*/main`）。领域 Backend（LoginList/LoginClear/Logs/HostMetrics/Supervisor/Limiter）与 Paths/Terminal/Deps 叶子；Linux/macOS 一等，Windows 按矩阵收缩。见 [docs/architecture/osport.md](../architecture/osport.md)。
- 【Changed】四门面 PAL 收尾：OS 实装仅在 `osport/os/*`（含 logsrc chains/kmsg、hoststats proto/conn_age、keepalive Supervisor→`os/unix` / Limiter→`os/linux`）；门面生产文件零 OS tag（PL7）；缺席 → `ErrLogsUnsupported` / `ErrHostMetricsUnsupported` 等 + CLI Try；删除 Darwin 空 stub。
- 【Removed】Windows EvtAPI / wevtutil 链（AH60 退役）；keepalive Windows Job Object / named pipe（KP5 Windows 部分退役）。
- 【Changed】`aithost users` 在不支持的 OS 上对 list 返回专用 Try（`ErrListUnsupported` 短路，不升为 `ErrAllSourcesFailed`）。
- 【Note】链接面：`appinit` 引入当前 OS 全部领域后端；阶段 0→5 体积基线（linux amd64 `make build`）：`ait` ≈39.5MiB、`aitssh` ≈19.1MiB、`aithost` ≈10.1MiB。

## ait

- 【Changed】裸 `ait`（以及剥离 `--ai-experimental` 后无剩余 argv）打开工具箱 shell（`ait>`），与 `ait shell` 相同。Agent Loop 仅经 `ait agent` 进入。顶层自由文本（例如 `ait list files`）以及不带 `agent` 的前导 `--plain` 返回未知命令提示，并带 `Try: ait agent`。
- 【Changed】AI API key 改为读写 `config.yaml` 的 `ai.providers.<id>.api_key`；不再使用 OS keyring / macOS Keychain。已有 keyring 中的密钥需重新 `ait agent config set ai.<provider>.api_key`。
- 【Fixed】`ai.default` 未配置 API key、但其他已启用云提供商已配置 key 时，`ait agent` 可启动并走该云提供商，不再误报 `AI not configured`。
- 【Changed】SSH 会话解锁口令改为 `<AppRoot>/session_unlock.yaml`。

## aitvid

- 【Removed】移除官方插件 `aitvid`（`vid`）及 `internal/vid`、`internal/pkg/vidsearch`。

## aitcoder

- 【Added】`aitcoder` 提供 `base64 encode` / `decode`、`json format`（含 `--minify`）和 `yaml format`。有参数时用参数，否则在非终端 stdin 上读入；`base64 decode` 按原始字节输出。未知子命令返回带 `Try:` 的错误。
- 【Changed】`aitcoder json --help` 与 `json format --help` 的 Examples 同时给出命令行参数、管道和文件重定向。
- 【Changed】`aitcoder` 的未知旗标和多余参数不再标成未知命令；嵌套错误的 Try 指向当前命令。yaml / base64 帮助补上参数和管道示例。`yaml format` 拒绝多余文档。
- 【Changed】`yaml format` 接受 `null` 与 `~`。叶子命令把以 `-` 开头的文本当作位置参数。根帮助补上 json / base64 的文件重定向示例。`version` 后的多余参数按参数错误提示。
- 【Fixed】叶子命令拒绝未知的 `--` 旗标。`--` 之后的字面量 `--` 可作为输入。`json format --minify=true` 输出紧凑 JSON。`version` 后的多余参数首行改为 `too many arguments`。
- 【Changed】`aitcoder` 帮助和缺输入说明写明可用命令行参数或管道/重定向，结果写 stdout；根帮助和 `base64 --help` 补上 decode 与 `< file` 示例。
- 【Added】`aitcoder` 提供 `base16`、`base32`、`base64url` 的 `encode` / `decode`。输入规则与现有 `base64` 相同；decode 按原始字节输出。
- 【Added】`aitcoder` 提供 `base2`、`base8` 的 `encode` / `decode`，以及别名 `bin`、`oct`、`hex`。`base2` / `base8` encode 按字节输出带空格文本；decode 去掉空白后还原原始字节。`hex` 与 `base16` 一样输出紧凑 hex。
- 【Added】`aitcoder` 提供 `url encode` / `url decode`。默认按 RFC 3986 编码组件数据；`--keep-reserved` 保留 URI 分隔符；`--form` 编码单个表单字段。decode 按原始字节输出。
- 【Changed】`aitcoder base64url` 帮助写明这是 URL 安全 Base64，示例改为带 `-` / `_` 的 URL 文本。
- 【Changed】`aitcoder` 的 `base2` / `bin`、`base8` / `oct`、`base16` / `hex` decode 接受 `0b`、`0o`、`0x` 前缀。

## aitui

- 【Added】`aitui` 编码页增加 `Clear`，一键清空 `Plain Text` 与 `Encoded`。
- 【Changed】`aitui` 侧栏和能力页按规范专名显示格式名：`JSON`、`YAML`、`URL` 全大写，其余为 `Hex`、`Binary`、`Octal`、`Base64`、`Base32`、`Base16`、`Base8`、`Base2`、`Base64URL`。路径仍用小写 ID。
- 【Changed】`aitui` 表单标签改为每个单词首字母大写，例如 `Plain Text`、`Encode Mode`、`Decode Mode`。
- 【Changed】`aitui` 侧栏 `Encode / Decode` 依次列出 `Hex`、`Binary`、`Octal`、`URL`、`Base64`、`Base32`、`Base16`、`Base8`、`Base2`、`Base64URL`。
- 【Changed】`aitui` HTTP 层改为 Gin。默认构建仍把页面资源打进二进制。`uidisk` 构建从解析后的可执行文件旁 `static/` 或 `--static-dir` 读取页面文件。
- 【Changed】`aitui` 侧栏按 `Format` 与 `Encode / Decode` 分组，每项只显示格式名。
- 【Changed】`aitui` 的结果框和输入框会自动换行，超长无空格字符串也会折行显示。
- 【Changed】`aitui` 的 encode / decode 改到同一页，左右对照并可互相转换。
- 【Changed】`aitui` 页面改用清新的薄荷绿配色。
- 【Changed】`aitui` 能力页路径改为 `/tools/{tool}/{id}`，例如 `/tools/coder/yaml.format`。
- 【Changed】`aitui` 侧栏能力列表改用浏览器原生滚动条。
- 【Changed】本机 UI 二进制更名为 `aitui`，插件命令改为 `ui`。
- 【Changed】`aitui` 顶部工具列表只保留 `coder`。下面列出 `coder` 的能力，并使用专用表单。
- 【Changed】`aitui` 侧栏的下拉框、分组标题和能力项共用同一条左边线。`Tool` 比这条线靠左 3 个字符。侧栏不再显示 `Loopback`。
- 【Changed】`aitui` 运行失败时只显示可读错误，不再把底层命令的 Try 说明或 plugin 失败原文贴到页面上。
- 【Changed】`aitui` 的 `base2` / `bin`、`base8` / `oct`、`base16` / `hex` decode 接受 `0b`、`0o`、`0x` 前缀，例如 `0xfa`。
- 【Changed】`aitui` 侧栏下拉框左边与 `Tool` 的 `T` 对齐，并比能力列表宽 3 个字符。
- 【Changed】`aitui` 侧栏能力名称比下拉框左边靠右 2 个字符。
- 【Changed】`aitui` 侧栏能力列表超出高度时出现滚动条。
- 【Changed】`aitui` 侧栏能力按常用程度排列，越常用越靠前。
- 【Fixed】从 `ait>` 启动 `ui serve` 后，页面仍能拿到 coder 输出。
- 【Changed】`aitui` decode 失败时区分输入不合法和这次没跑成。
- 【Changed】`aitui serve` 处理 `SIGTERM`，并限制请求读写与空闲连接时间。
- 【Added】`aitui serve` 在回环地址提供 UI 页面和 JSON API，作为 AiT 命令的交互入口。
- 【Changed】`aitui` 不再内置 `time.convert`、`json.format`、`codec.base64`、`hash.sha256`。目录改为发现已安装的 `coder`，页面把输入和旗标交给对应 coder 操作，并格式化显示 stdout / stderr。
- 【Changed】安装 `coder` 后，重启 `aitui serve` 即可出现在目录中，不必改 `aitui` 已有登记代码。

## aitkeep

- 【Added】`aitkeep serve` 按 `keepalive.yaml` 监管进程，`GET /ping` 的响应正文是 `pong`。

## aihost

- 【Added】`aithost info` / `ait host info`：打印静态主机配置（身份、OS、CPU、内存容量、主磁盘与主网卡）。宽 TTY 为两列卡片；窄屏堆叠并折行。`--json` 输出完整清单。
- 【Changed】`info` 两列卡片右侧字段缩进到 `Resources` 下，与左侧同一对齐规则。
- 【Changed】`info` 增加可组合的 `--cpu` / `--mem` / `--disk` / `--net`；`--all` 现在展开 CPU、Memory、Disks、Network 四段。`--json` 仍输出完整清单并忽略分段旗标。
- 【Added】`aithost users`：当前会话、成功登录与失败登录（`--kind session|login|failed|all`；`--user` / `--since` / `--limit` / `--json`）。共享库 `internal/pkg/hostlogin`。读 btmp/Security 常需提权；不打印口令。
- 【Added】`aithost users --clear`：仅 Linux 截断已存在的 classic wtmp/btmp（须显式 `--kind login|failed|all`；`--force`；禁 session；macOS unsupported；不做 wtmpdb）。
- 【Added】`aithost net --conn` 列出连接。表上有 PROTO、STATE、LOCAL、REMOTE、PID、PROCESS、AGE 和 CREATED。
