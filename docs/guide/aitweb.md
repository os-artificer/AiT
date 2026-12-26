# aitweb

本机 Web 入口。只在回环地址上提供浏览器页面和 JSON API，用来调用已安装的 AiT 命令。

`aitweb` 不实现工具本身。页面收集参数和 stdin，服务把它们交给对应的 AiT 插件，再把命令输出格式化后显示出来。

发布的二进制是 `aitweb`。工具箱插件命令是 `web`（`ait web …`）。

## 构建

```bash
make build   # → bin/aitweb
./bin/aitweb --help
```

## 用法

```text
aitweb [command]
aitweb serve [--listen addr]
aitweb version
```

无参数时打印帮助，不会自动 `serve`。`version` / `-V` 在进入 Cobra 前处理。

默认监听 `127.0.0.1:8765`。`--listen` 只接受 `127.0.0.1:<port>` 或 `[::1]:<port>`。`localhost`、`0.0.0.0`、`::`、局域网地址或缺端口都会拒绝启动。

启动成功后按实际 bind 地址打印 URL：IPv4 为 `http://127.0.0.1:<port>`，IPv6 为 `http://[::1]:<port>`。

## 页面与 API

浏览器打开 `http://127.0.0.1:8765`。页面左侧列出当前发现的 AiT 命令（不含 `web` 自身），可按标题或 ID 过滤；右侧是当前命令的工作区。每个命令使用同一套表单：`Arguments` 是传给该插件的参数，`Stdin` 是写入该命令标准输入的文本。切换命令时左侧导航保持不动。

运行后，页面按顺序显示 stdout、stderr、截断提示和错误文本。

| 路径 | 作用 |
|------|------|
| `GET /` | 共用壳；右侧提示从左侧选择命令 |
| `GET /tools/{id}` | 共用壳；右侧为该命令的参数表单 |
| `GET /api/v1/tools` | 已发现并可调用的 AiT 命令及 Spec |
| `GET /api/v1/tools/{id}` | 单个 Spec |
| `POST /api/v1/tools/{id}/run` | 把页面输入交给对应 AiT 命令 |
| `GET /healthz` | 存活检查，正文 `ok` |

目录来自插件发现。新安装一个 AiT 插件后，重启 `aitweb serve` 即可在页面上看到它，不必改 `aitweb` 代码。

单次运行有超时。需要 TTY 或会一直运行的命令（例如 SSH 会话、主机仪表盘、`log --follow`、`keep serve`）不适合在这个请求/响应页面里完成。

## 访问控制

服务只绑回环地址。所有路由校验 `Host`（去掉端口后只能是 `127.0.0.1`、`::1` 或 `localhost`）。若请求带 `Origin`，必须是回环 `http` 源；`https` 与 `null` 拒绝。`POST .../run` 只接受 `application/json`（允许 `charset`）。不返回 CORS 许可头。首期没有 token 或登录。

Agent Loop 不会自动执行 `web`。`web serve` 是常驻 HTTP 服务，不在 Agent 工具箱执行白名单中。
