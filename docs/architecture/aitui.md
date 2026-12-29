# aitui 实现说明

## 定位

`aitui` 只提供本机回环上的 UI 交互入口。它不实现任何工具逻辑。这一期只发现 `coder`，把页面上的专用表单映射成 `aitcoder` argv 和 stdin，再把 stdout / stderr 格式化后显示在页面上。

`internal/ui` 不得导入 `internal/coder`。执行走 `aitplugin.Discover` 与 `aitrun`。

## 包分层

```text
cmd/ui/main.go
  → internal/ui（包名 aiui：Run、ExecuteWriters、help）
       → internal/ui/serve（serve 命令、Gin 路由、监听、回环、JSON 解码、页面放行、错误响应）
       → internal/ui/assets（默认嵌入 static/；uidisk 读磁盘）
       → internal/ui/tools（Tool、Spec、Registry、RegisterAll、coder 表单适配）
       → internal/ui/aitrun
       → internal/ui/outcap
       → helpdoc / errhint / aitplugin / toolname / coderfail
```

插件命令名是 `ui`（`toolname.UI`）。二进制名是 `aitui`（`toolname.AITUI`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitui/plugin.json`。

`internal/ui` 及其子包可以导入 `internal/pkg/*`，不得导入 `internal/ssh`、`internal/img`、`internal/log`、`internal/host`、`internal/ait`、`internal/coder`。外部 AiT 命令一律经插件发现执行。共享常量在叶子包 `internal/ui/uiconst`，避免 `serve` 反向导入 `aiui`。

HTTP 层使用 Gin。`gin.New()` 挂 `Recovery`，不使用 `Default` 的访问日志，模式为 `ReleaseMode`。监听校验、`Host` / `Origin` 判断、运行请求的 JSON 解码和壳页面放行都在 `internal/ui/serve`。默认构建在包 `assets` 内 `go:embed` `static/index.html`、`static/app.js`、`static/app.css`。`uidisk` 构建不编译嵌入实现，启动时从磁盘读取这三份文件。

## 路由

| argv | 路由 |
|------|------|
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` / `version` | `version.Version()`（进入 Cobra 之前） |
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| `serve` | Cobra 命令，无 OCP registry |
| 其他 | errhint + Try |

`serve` 启动时调用 `tools.RegisterAll`，由它经 `aitplugin.Lookup("coder")` 查找插件（内部仍触发一次 `Discover`）。之后新装的插件要重启服务才可见。`aitui` 不得调用 `pluginbin.SetRunner`。捕获输出走 `pluginbin.ExecCaptured`，不经过 `ait>` 的 TTY runner。

## 命令目录

每个目录项实现 `tools.Tool`：`Spec` 与 `Run`。`Kind` 只允许 `external_ait`。重复 ID 或非法 Kind 注册失败。HTTP 路由按 ID 查找，不按命令名 `switch`。

`RegisterAll` 经 `Lookup("coder")` 查找已发现插件。命中且 `aitrun` 允许其 name 与 binary 时，把 `coder` 展开成专用能力，ID 形如 `base64.encode`、`url.decode`、`json.format`。未命中或 binary 不在白名单时目录为空。`Spec.Tool` 是插件工具名，`Spec.Group` 是 coder 能力所属格式。coder 表单字段是 `input`，以及 `json` 的 `minify`、`url` 的 `mode`。`Run` 把 `input` 写入 coder stdin，argv 只含命令和旗标。产品路径上适配器返回 nil error，失败写在 `Result["error"]`，HTTP 仍是 200。`t.Run` 返回非 nil error 时按意外失败返回 400。`aitrun` 只允许 `coder`，并在执行前再检查 manifest name 与 binary，捕获输出时使用 `internal/ui/outcap`。`aitrun` 把目标插件名写入 `AIT_PLUGIN_CMD`。

单次请求有超时。运行失败时，coder 适配器把底层 stderr 和 plugin 失败原文收成一条可读错误，页面不回显 Try 说明或 `plugin "coder" failed`。decode 只有在 coder 报出 `internal/pkg/coderfail` 里的对应首行时才显示输入不合法；超时、未安装和其他失败分别显示超时、未安装或这次没跑成。`aitcoder` 与 `aitui` 共用这些首行常量。`base2` / `bin`、`base8` / `oct`、`base16` / `hex` 的 decode 把输入原样交给 `aitcoder`，因此接受 `0b`、`0o`、`0x` 前缀。

`GET /` 与 `GET /tools/{tool}/{id}` 返回同一份壳页面。`tool` 必须与 Spec.Tool 一致。`id` 可以是能力 ID（例如 `/tools/coder/yaml.format`），也可以是同时登记了 `encode` 与 `decode` 的格式名（例如 `/tools/coder/base64`）。打开 `/tools/coder/base64.encode` 或 `/tools/coder/base64.decode` 时，页面改写到对应格式页。旧路径 `/tools/{id}` 返回 404。左侧导航读取 `/api/v1/tools`，页面用这份 list 里的 Spec 打开能力，不再按 ID 再取一次。顶部下拉框只列出 `coder`。下面只列出该工具的能力，不显示 `kind`。侧栏按动作分成 `Format` 与 `Encode / Decode`。`Format` 列出 `JSON`、`YAML`。`Encode / Decode` 依次列出 `Hex`、`Binary`、`Octal`、`URL`、`Base64`、`Base32`、`Base16`、`Base8`、`Base2`、`Base64URL`。每项只显示格式名。`JSON`、`YAML`、`URL` 全大写；其余格式名使用规范专名写法。路径和 API ID 仍用小写。编码类格式在侧栏合成一个入口。下拉框左边与 `Tool` 的 `T` 对齐。能力列表在侧栏内滚动，`Tool` 和下拉框留在顶部。右侧按路径显示欢迎说明、format 表单，或编码页的左右对照与 Encode / Decode / Swap / Clear。Clear 清空两侧文本和错误提示。成功时显示 stdout 或 hex（非 UTF-8 stdout）以及截断标记；失败时只显示可读错误。结果框和输入框自动换行，超长无空格字符串也会折行。

## HTTP

回环 bind 校验和请求 `Host` / `Origin` 校验都在 `internal/ui/serve`。Gin 中间件调用这两处，不另写一份判断。响应带 `X-Content-Type-Options`、`X-Frame-Options`，以及 `default-src 'self'`、`script-src 'self'` 和 `frame-ancestors 'none'`。页面用 `/static/app.js` 启动，不使用内联脚本。页面失败返回 HTML，错误文本会转义；`/api/` 失败返回 `{"error":"..."}`。请求体超过上限返回 413。JSON 体不得带尾随内容。HTTP 服务设置读头、读、写和空闲超时。收到 `SIGINT` 或 `SIGTERM` 后 Shutdown。

默认构建从嵌入文件提供 `/`、`/tools/{tool}/{id}`、`/static/app.js` 和 `/static/app.css`。`uidisk` 构建每次请求重新读取磁盘文件。默认目录是解析符号链接后的可执行文件所在目录下的 `static/`，因此 `bin/aitui` 和指向它的 `bin/plugins/ui/aitui` 都读取 `bin/static/`。`--static-dir` 覆盖该目录。目录或文件缺失时启动失败，不回退到嵌入资源。
