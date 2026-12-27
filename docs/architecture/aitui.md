# aitui 实现说明

## 定位

`aitui` 只提供本机回环上的 UI 交互入口。它不实现任何工具逻辑。这一期只发现 `coder`，把页面上的专用表单映射成 `aitcoder` argv 和 stdin，再把 stdout / stderr 格式化后显示在页面上。

`internal/ui` 不得导入 `internal/coder`。执行走 `aitplugin.Discover` 与 `aitrun`。

## 包分层

```text
cmd/ui/main.go
  → internal/ui（包名 aiui：Run、ExecuteWriters、help）
       → internal/ui/serve
       → internal/ui/server
       → internal/ui/tools（RegisterAll：发现 coder 后登记工作台操作）
       → internal/ui/tools/coder（coder 专用表单适配器）
       → internal/ui/tool
       → internal/ui/aitrun
       → internal/ui/outcap
       → internal/ui/ui
       → helpdoc / errhint / aitplugin / toolname / coderfail
```

插件命令名是 `ui`（`toolname.UI`）。二进制名是 `aitui`（`toolname.AITUI`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitui/plugin.json`。

`internal/ui` 及其子包可以导入 `internal/pkg/*`，不得导入 `internal/ssh`、`internal/img`、`internal/log`、`internal/host`、`internal/ait`、`internal/coder`。外部 AiT 命令一律经插件发现执行。共享常量在叶子包 `internal/ui/uiconst`，避免 `server` / `serve` 反向导入 `aiui`。

## 路由

| argv | 路由 |
|------|------|
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` / `version` | `version.Version()`（进入 Cobra 之前） |
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| `serve` | Cobra 命令，无 OCP registry |
| 其他 | errhint + Try |

`serve` 启动时调用 `tools.RegisterAll`，由它执行一次 `aitplugin.Discover`。之后新装的插件要重启服务才可见。`aitui` 不得调用 `pluginbin.SetRunner`。捕获输出走 `pluginbin.ExecCaptured`，不经过 `ait>` 的 TTY runner。

## 命令目录

每个目录项实现 `tool.Tool`：`Spec` 与 `Run`。`Kind` 只允许 `external_ait`。重复 ID 或非法 Kind 注册失败。HTTP 路由按 ID 查找，不按命令名 `switch`。

`RegisterAll` 遍历发现结果，只登记 `coder`。`coder` 展开成专用能力，ID 形如 `base64.encode`、`url.decode`、`json.format`。`Spec.Tool` 是插件工具名，`Spec.Group` 是 coder 能力所属格式。coder 表单字段是 `input`，以及 `json` 的 `minify`、`url` 的 `mode`。`Run` 把 `input` 写入 coder stdin，argv 只含命令和旗标。`aitrun` 只允许 `coder`，捕获输出时使用 `internal/ui/outcap`。`aitrun` 把目标插件名写入 `AIT_PLUGIN_CMD`。

单次请求有超时。运行失败时，coder 适配器把底层 stderr 和 plugin 失败原文收成一条可读错误，页面不回显 Try 说明或 `plugin "coder" failed`。decode 只有在 coder 报出 `internal/pkg/coderfail` 里的对应首行时才显示输入不合法；超时、未安装和其他失败分别显示超时、未安装或这次没跑成。`aitcoder` 与 `aitui` 共用这些首行常量。`base2` / `bin`、`base8` / `oct`、`base16` / `hex` 的 decode 把输入原样交给 `aitcoder`，因此接受 `0b`、`0o`、`0x` 前缀。

`GET /` 与 `GET /tools/{id}` 返回同一份壳页面。左侧导航读取 `/api/v1/tools`。顶部下拉框只列出 `coder`。下面只列出该工具的能力，不显示 `kind`。能力按常用程度排列，越常用越靠前：`json`、`yaml`、`base64`、`hex`、`url`、`base64url`、`base16`、`base32`、`bin`、`base2`、`oct`、`base8`。侧栏里分组标题和能力名称共用同一条左边线。下拉框左边与 `Tool` 的 `T` 对齐。能力名称比下拉框左边靠右 2 个字符。能力列表在侧栏内滚动，`Tool` 和下拉框留在顶部。右侧按路径显示欢迎说明或 coder 专用表单。成功时显示 stdout 或 hex（非 UTF-8 stdout）以及截断标记；失败时只显示可读错误。

## HTTP

回环 bind 校验只在 `server/listen.go`。请求 `Host` / `Origin` 校验只在 `server/guard.go`。响应带 `X-Content-Type-Options`、`X-Frame-Options`，以及 `default-src 'self'`、`script-src 'self'` 和 `frame-ancestors 'none'`。页面用 `/static/app.js` 启动，不使用内联脚本。页面失败返回 HTML，错误文本会转义；`/api/` 失败返回 `{"error":"..."}`。请求体超过上限返回 413。JSON 体不得带尾随内容。HTTP 服务设置读头、读、写和空闲超时。收到 `SIGINT` 或 `SIGTERM` 后 Shutdown。
