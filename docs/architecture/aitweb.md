# aitweb 实现说明

## 定位

`aitweb` 只提供本机回环上的 Web 交互入口。它不实现任何工具逻辑，只发现已安装的 AiT 插件，把页面上的参数和 stdin 交给对应命令，再把 stdout / stderr 格式化后显示在页面上。

新增 AiT 插件后，只要该插件能被 `aitplugin.Discover` 发现，重启 `aitweb serve` 即可出现在目录中。不必改 HTTP 路由、页面壳或 `tools.RegisterAll`。

## 包分层

```text
cmd/web/main.go
  → internal/web（包名 aiweb：Run、ExecuteWriters、help）
       → internal/web/serve
       → internal/web/server
       → internal/web/tools（RegisterAll：按发现结果登记插件）
       → internal/web/tools/plugin（通用命令适配器）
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

`RegisterAll` 遍历发现结果，跳过 `web` / `aitweb`，为其余插件登记同一个通用适配器。表单字段固定为 `args` 与 `stdin`。`args` 按 shell 引号规则拆成 argv，交给该插件二进制；不经过 shell。`aitrun` 允许除 `web` 以外的已发现插件，捕获输出时使用 `internal/web/outcap`。`aitrun` 把目标插件名写入 `AIT_PLUGIN_CMD`。

`syscmd` 仍拒绝白名单外的非 AiT 二进制，产品路径不调用它。

交互式或常驻命令（例如 SSH 会话、`host` 仪表盘、`log --follow`、`keep serve`）受单次请求超时限制，页面会显示超时或命令自己的错误输出。

`GET /` 与 `GET /tools/{id}` 返回同一份壳页面。左侧导航读取 `/api/v1/tools`，右侧按路径显示欢迎说明或通用参数表单。运行结果按 stdout、stderr、截断标记和错误文本拼接后显示。

## HTTP

回环 bind 校验只在 `server/listen.go`。请求 `Host` / `Origin` 校验只在 `server/guard.go`。页面失败返回 HTML；`/api/` 失败返回 `{"error":"..."}`。收到中断后 Shutdown。
