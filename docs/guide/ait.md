# ait — 工具箱入口与 Ops AI Agent

无参 `ait` 或 `ait shell` 打开工具箱 REPL（提示符 `ait>`）。Agent Loop 仅经 `ait agent` 进入。未配置 AI 时，`ait agent` 退出并在 stderr 打印 `AI not configured` 与 `Try:`（DeepSeek、Minimax、Ollama、`ait agent --help`）。

顶层可分发插件：`ait ssh`、`ait log`、`ait img`、`ait host`、`ait keep`、`ait web`、`ait coder`。`install` / `update` / `upgrade` 仅在工具箱 REPL 内置，不在顶层 argv。顶层自由文本（如 `ait list files`）为未知命令，并提示 `Try: ait agent`。

## 用法

```bash
ait                              # 工具箱 shell（ait>）
ait shell                        # 同一工具箱 REPL
ait agent [goal...]              # Agent Loop；可带初始目标
ait agent --plain [goal...]      # 纯文本界面（仅 ait agent）
ait agent connect user@host      # 远程 Agent Loop
ait agent user@host              # 同上（裸 destination）
ait agent model list             # 列出已配置模型
ait agent --model minimax …      # 本会话覆盖默认提供商
ait agent provider enable deepseek
ait agent ollama status|setup|start|stop|disable
ait agent config init|view|edit|validate|set|get
ait --ai-experimental …          # 进程内开启实验门禁（不写 config）
ait ssh user@host.example.com    # 插件分发（不进 REPL）
ait log search error
ait version / ait -V             # 版本
ait -h                           # 根帮助（仅单独 help/-h/--help）
ait shell -h                     # 工具箱 REPL 帮助
```

自然语言目标写在 `ait agent` 之后（如 `ait agent list files`）。

## Agent Loop

- TTY 默认 TUI；`ait agent --plain` 为纯文本。
- 只读命令自动执行；写操作与高危命令需确认（`y` / `n` 等）。
- 无 one-shot `ask` / `agent` 子命令；多轮任务用 Loop。
- 远程：`ait agent connect <destination>` 或 `ait agent <destination>`。

关闭实验能力：`ait agent config set ai.experimental.enabled false` 或 `AIT_AI_EXPERIMENTAL=0`。云提供商需 API key（`ait agent config set ai.<provider>.api_key`，写入 `config.yaml`）。任一已启用云提供商配置了 API key 即可启动 `ait agent`；`ai.default` 未配置 key 时，请求走其他已配置 key 的云提供商。`ai.tiered.enabled` 时短提示可走本机 Ollama（仍需 Ollama 可达）。

## 工具箱 shell（`ait` / `ait shell`）

```text
ait> help
ait> install
ait> update
ait> upgrade
ait> ssh user@host.example.com
ait> log search error
ait> exit
```

内置：`help`、`exit` / `quit`、`version`、`history`、`clear`、`install`、`update`、`upgrade`。Agent Loop 不从 shell REPL 启动。

## 插件命令与二进制

| 命令 | 二进制 |
|------|--------|
| `ssh` | `aitssh` |
| `log` | `aitlog` |
| `img` | `aitimg` |
| `host` | `aithost` |
| `keep` | `aitkeep` |
| `web` | `aitweb` |
| `coder` | `aitcoder` |

遗留名仍映射：`aissh`→`ssh`，`ailog`→`log`，`aiimg`→`img`，`aihost`→`host`；以及二进制名 `aitssh` / `aitlog` / `aitimg` / `aithost` / `aitkeep` / `aitweb` / `aitcoder`。

## install / update / upgrade

在工具箱 shell（`ait` 或 `ait shell`）中从 [GitHub Release](https://github.com/os-artificer/AiT/releases) 拉取官方二进制。官方插件：`ssh`、`log`、`img`、`host`、`keep`、`web`、`coder`。

`upgrade` 不接受插件名。无参时更新 `ait` 与已装官方插件。`update` 可带插件名，只更新已装官方插件。

路由与包布局见 [../architecture/ait.md](../architecture/ait.md)。
