# aitui

本机 UI 入口。只在回环地址上提供浏览器页面和 JSON API。这一期用来调试已安装的 `aitcoder`。

`aitui` 不实现工具本身。这一期页面只展示已发现的 `coder` 操作。页面收集输入和旗标，服务把它们交给 `aitcoder`，再把命令输出格式化后显示出来。

发布的二进制是 `aitui`。工具箱插件命令是 `ui`（`ait ui …`）。

## 构建

```bash
make build   # → bin/aitui
./bin/aitui --help
```

## 用法

```text
aitui [command]
aitui serve [--listen addr]
aitui version
```

无参数时打印帮助，不会自动 `serve`。`version` / `-V` 在进入 Cobra 前处理。

默认监听 `127.0.0.1:8765`。`--listen` 只接受 `127.0.0.1:<port>` 或 `[::1]:<port>`。`localhost`、`0.0.0.0`、`::`、局域网地址或缺端口都会拒绝启动。

启动成功后按实际 bind 地址打印 URL：IPv4 为 `http://127.0.0.1:<port>`，IPv6 为 `http://[::1]:<port>`。

## 页面与 API

浏览器打开 `http://127.0.0.1:8765`。侧栏顶部是 `Tool` 和下拉框，下拉框左边与 `Tool` 的 `T` 对齐。下面的能力名称比下拉框左边靠右 2 个字符。工具列表只保留 `coder`。下面列出 `coder` 的能力，按常用程度排列，越常用越靠前：`json`、`yaml`、`base64`、`hex`、`url`、`base64url`、`base16`、`base32`、`bin`、`base2`、`oct`、`base8`。组内是 `encode` / `decode` 或 `format`。能力列表超出侧栏高度时出现滚动条。不显示 `external_ait` 这类 kind 标题。

选中能力后，右侧是专用表单：`Input` 写入 coder stdin。`json format` 可选 minify。`url encode` 可选 `default`、`keep-reserved`、`form`。`url decode` 可选 `default`、`form`。`base2` / `bin`、`base8` / `oct`、`base16` / `hex` 的 decode 接受 `0b`、`0o`、`0x` 前缀，例如 `0xfa`。

运行成功后，页面显示 stdout；输出被截断时再显示截断提示。decode 若得到非 UTF-8 字节，页面显示 hex。运行失败时，页面只显示一条可读错误。输入不合法时说明该格式无效；超时、未安装或这次没跑成时显示对应说明。不回显底层命令的 Try 说明或 plugin 失败原文。目录或运行请求失败时，页面给出可刷新或重试的提示。

| 路径 | 作用 |
|------|------|
| `GET /` | 共用壳；右侧提示从左侧选择命令 |
| `GET /tools/{id}` | 共用壳；右侧为该命令的参数表单 |
| `GET /api/v1/tools` | 已发现的 coder 操作及 Spec |
| `GET /api/v1/tools/{id}` | 单个 Spec |
| `POST /api/v1/tools/{id}/run` | 把页面输入交给对应 coder 操作 |
| `GET /healthz` | 存活检查，正文 `ok` |

目录来自插件发现，只登记已安装的 `coder`。`coder` 展开成专用能力。安装 `coder` 后，重启 `aitui serve` 即可出现在顶部工具列表中。

单次运行有超时。`SIGINT` 或 `SIGTERM` 会停止服务。

## 访问控制

服务只绑回环地址。所有路由校验 `Host`（去掉端口后只能是 `127.0.0.1`、`::1` 或 `localhost`）。若请求带 `Origin`，必须是回环 `http` 源；`https` 与 `null` 拒绝。`POST .../run` 只接受 `application/json`（允许 `charset`）。不返回 CORS 许可头。首期没有 token 或登录。

Agent Loop 不会自动执行 `ui`。`ui serve` 是常驻 HTTP 服务，不在 Agent 工具箱执行白名单中。
