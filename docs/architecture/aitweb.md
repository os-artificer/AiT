# aitweb 实现说明

## 定位

`aitweb` 只提供本机回环上的 Web 交互入口。它不实现任何工具逻辑。这一期只发现 `coder`，把页面上的专用表单映射成 `aitcoder` argv 和 stdin，再把 stdout / stderr 格式化后显示在页面上。

`internal/web` 不得导入 `internal/coder`。执行走 `aitplugin.Discover` 与 `aitrun`。

## 包分层

```text
cmd/web/main.go
  → internal/web（包名 aiweb：Run、ExecuteWriters、help）
       → internal/web/serve
       → internal/web/server
       → internal/web/tools（RegisterAll：发现 coder 后登记工作台操作）
       → internal/web/tools/coder（coder 专用表单适配器）
       → internal/web/tools/plugin（通用命令适配器，这一期产品路径不用）
       → internal/web/tool
       → internal/web/aitrun
       → internal/web/syscmd
       → internal/web/outcap
       → internal/web/ui
       → helpdoc / errhint / aitplugin / toolname
```

插件命令名是 `web`（`toolname.Web`）。二进制名是 `aitweb`（`toolname.AITWeb`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitweb/plugin.json`。

`internal/web` 及其子包可以导入 `internal/pkg/*`，不得导入 `internal/ssh`、`internal/img`、`internal/log`、`internal/host`、`internal/ait`、`internal/coder`。外部 AiT 命令一律经插件发现执行。共享常量在叶子包 `internal/web/webconst`，避免 `server` / `serve` 反向导入 `aiweb`。

## 路由

| argv | 路由 |
|------|------|
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` / `version` | `version.Version()`（进入 Cobra 之前） |
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| `serve` | Cobra 命令，无 OCP registry |
| 其他 | errhint + Try |

`serve` 启动时调用 `tools.RegisterAll`，由它执行一次 `aitplugin.Discover`。之后新装的插件要重启服务才可见。`aitweb` 不得调用 `pluginbin.SetRunner`。

## 命令目录

每个目录项实现 `tool.Tool`：`Spec` 与 `Run`。产品路径上的 Kind 是 `external_ait`。`Kind` 仍只允许 `builtin`、`external_ait` 或 `external_sys`。重复 ID 或非法 Kind 注册失败。HTTP 路由按 ID 查找，不按命令名 `switch`。

`RegisterAll` 遍历发现结果，只登记 `coder`。`coder` 展开成专用能力，ID 形如 `base64.encode`、`url.decode`、`json.format`。`Spec.Tool` 是插件工具名，`Spec.Group` 是 coder 能力所属格式。coder 表单字段是 `input`，以及 `json` 的 `minify`、`url` 的 `mode`。`Run` 把 `input` 写入 coder stdin，argv 只含命令和旗标。`internal/web/tools/plugin` 仍保留通用 `Run` 适配器，这一期产品路径不用。`aitrun` 允许除 `web` 以外的已发现插件，捕获输出时使用 `internal/web/outcap`。`aitrun` 把目标插件名写入 `AIT_PLUGIN_CMD`。

`syscmd` 仍拒绝白名单外的非 AiT 二进制，产品路径不调用它。

单次请求有超时。运行失败时，coder 适配器把底层 stderr 和 plugin 失败原文收成一条可读错误，页面不回显 Try 说明或 `plugin "coder" failed`。`base2` / `bin`、`base8` / `oct`、`base16` / `hex` 的 decode 把输入原样交给 `aitcoder`，因此接受 `0b`、`0o`、`0x` 前缀。

`GET /` 与 `GET /tools/{id}` 返回同一份壳页面。左侧导航读取 `/api/v1/tools`。顶部下拉框只列出 `coder`。下面只列出该工具的能力，不显示 `kind`。能力按常用程度排列，越常用越靠前：`json`、`yaml`、`base64`、`hex`、`url`、`base64url`、`base16`、`base32`、`bin`、`base2`、`oct`、`base8`。侧栏里分组标题和能力名称共用同一条左边线。下拉框左边与 `Tool` 的 `T` 对齐。能力名称比下拉框左边靠右 2 个字符。能力列表在侧栏内滚动，`Tool` 和下拉框留在顶部。右侧按路径显示欢迎说明或 coder 专用表单。成功时显示 stdout 或 hex（非 UTF-8 stdout）以及截断标记；失败时只显示可读错误。

## HTTP

回环 bind 校验只在 `server/listen.go`。请求 `Host` / `Origin` 校验只在 `server/guard.go`。页面失败返回 HTML；`/api/` 失败返回 `{"error":"..."}`。收到中断后 Shutdown。
