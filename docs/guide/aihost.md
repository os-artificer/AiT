# aihost

> **名称：** 二进制 `aithost`，插件命令 `host`（`ait host …`），Go 包名 `aihost`。

主机监视：CPU、内存、磁盘、网络、协议、进程，以及用户登录会话/历史。二进制 `aithost`，插件 `host`。

```bash
make build   # → bin/aithost
./bin/aithost --help
```

## 用法

```text
aithost                         # 实时仪表盘（需要 TTY）
aithost top [flags]             # 同一仪表盘
aithost snapshot [--json] [--watch]  # 一次性全量指标；可持续刷新
aithost info [--json] [--all] [--cpu] [--mem] [--disk] [--net]   # 静态主机配置（不是实时占用）
aithost cpu|mem|disk|net|proto  # 单个类别
aithost net --conn [filters]    # 连接表（不是接口流量）
aithost proc [--limit 10] [--sort cpu|mem|net|disk]
aithost users [--kind all|session|login|failed] [--user NAME] [--since …] [--limit N]
aithost users --clear --kind login|failed|all [--force]   # Linux only
aithost sources [--json]
aithost version
```

无参数（或 `top`）时打开多面板 TUI：CPU、MEM、DISK、NET、TCP / UDP / ARP / ICMP，以及 PROC（排序为 CPU → MEM → NET → DISK）。PROC 默认采样**全部**进程，并按窗口高度填满面板（`--limit` 可限制采样数量）。

PROC 按键按状态分层：

- 主列表只处理 `/`，按名称、命令行或 PID 做模糊搜索。进入搜索后行顺序冻结，CPU / MEM 等数值仍会刷新。在主列表按 `j`、`k` 或 `x` 没有作用。
- 进入搜索之后，可用 ↑↓ / `j` / `k` 移动光标，Enter 打开详情浮层，`x` 进入杀进程确认。`q` 与 Esc 退出搜索，不退出整个界面；若搜索框里还有查询，会先清空查询。
- 详情浮层展示资源、命令行、每条 peer 一行、祖先链、子进程，以及匹配的系统日志；面板过短时多余 peer 收成 `… +N more`。详情层可按 `x`。详情层没有被面板处理的 `q` 会退出界面；主列表上的 `q` 也会退出界面。

杀进程时先确认后发 SIGTERM；失败后再询问是否强制 SIGKILL。PROC 表含 `PEER`（监听写成 `:port×conns`，否则写成远端 `host:port`）与 `LOG`（该进程最新一条系统日志）。页眉打印 `USER`、`OS`、`CPU`（核数）、`MEM`（总量）、`KERNEL` 与日期时间；窄屏时左对齐换行。指标面板用居中的 `TYPE   value` 标题行，以及带 `HH:MM:SS` X 轴的 Braille 曲线。Y 刻度与面板数值和曲线同色：CPU 与 MEM 为百分比；DISK 为 `r` / `w` 速率（标题仍显示使用率）；NET 与 TCP / UDP / ARP / ICMP 为 `↓` / `↑`，左右独立 Y 轴（NET 还会给 errs / drops 上色）。

无 TTY 时用 `snapshot` 或 `proc`，不要用 `top`。

## 常用旗标

部分旗标只适用于特定子命令：

* `top` 支持 `--interval`、`--limit`、`--sort`，但隐藏 `--json` / `--watch`。
* `sources` 只支持 `--json`。
* `info` 支持 `--json`、`--all`、`--cpu`、`--mem`、`--disk`、`--net`，没有 `--watch`。

| 旗标 | 含义 |
|------|------|
| `--json` | 机器可读 JSON（snapshot、info、cpu / mem / disk / net / proto / proc、users、sources；`top` 隐藏该旗标） |
| `--all` | 仅 `info`：在卡片后追加 CPU、Memory、Disks、Network |
| `--cpu` | 仅 `info`：在卡片后追加 CPU 详情 |
| `--mem` | 仅 `info`：在卡片后追加内存容量 |
| `--disk` | 仅 `info`：在卡片后追加磁盘表 |
| `--net` | 仅 `info`：在卡片后追加网卡表 |
| `--interval` | `--watch`（cpu / mem / disk / net / proto / proc / snapshot）与 `top` 的刷新间隔（默认 1s） |
| `--watch` | 持续刷新直到 Ctrl+C（cpu / mem / disk / net / proto / proc / snapshot） |
| `--limit` | 进程行数（`proc` / `snapshot` 默认 10，最大 500；`top` 默认全部进程，可选上限最大 500）。对 `net --conn` / `users` 限制行数（默认 100，最大 5000） |
| `--kind` | 仅 `users`：`all`（默认）、`session`、`login`、`failed`；与 `--clear` 同用时必须显式传入 |
| `--user` | 仅 `users`：按用户名过滤（不可与 `--clear` 同用） |
| `--since` / `--until` | 仅 `users` 的 login/failed：时间窗（如 `24h`、`today`、RFC3339；不可与 `--clear` 同用） |
| `--clear` | 仅 `users`：截断 classic Linux `wtmp`/`btmp`（须显式 `--kind login\|failed\|all`；禁 session；macOS 不支持） |
| `--force` | 仅 `users --clear`：跳过确认；非 TTY 时必填 |
| `--sort` | `top` / `proc` 的主排序键：`cpu`（默认）、`mem`、`net`、`disk` |
| `--conn` | 仅 `net`：列出连接，而不是接口流量 |
| `--proto` | 仅 `net --conn`：`tcp`（默认）、`udp`，或 `all`（inet 套接字，不含 unix）。与 `aithost proto` 无关 |
| `--state` | 仅 `net --conn`：逗号分隔的状态（与 `--listen` 互斥） |
| `--listen` | 仅 `net --conn`：TCP LISTEN 套接字（不含 UDP 绑定） |
| `--port` | 仅 `net --conn`：匹配本地或远端端口（1～65535）；默认 `--proto` 为 tcp（非 TCP 用 `udp` / `all`） |
| `--pid` | 仅 `net --conn`：按进程 id 过滤 |

## 示例

```bash
aithost info
aithost info --all
aithost info --json
aithost info --cpu
aithost info --cpu --disk
aithost snapshot
aithost snapshot --json
aithost snapshot --watch
aithost proc --limit 5 --sort mem
aithost proto --json
aithost net --conn
aithost net --conn --port 8080
aithost net --conn --listen --json
aithost cpu --json
aithost users --kind session
aithost users --kind failed --limit 20
aithost users --user root --since 24h --json
sudo aithost users --clear --kind failed --force
sudo aithost users --clear --kind login --force
aithost sources
aithost top --interval 2s --limit 10   # --limit 可选封顶；省略则采样全部进程
```

宽终端上 `info` 用两列卡片：左侧 Host / System，右侧 Resources。两侧字段都缩进在标题下。默认只显示主磁盘挂载（Unix `/`，Windows `C:\`）和主网卡。摘要卡片始终打印。`--cpu` / `--mem` / `--disk` / `--net` 可组合，只在卡片后追加对应分段；未指定的分段保持隐藏。`--all` 展开这四段。`--json` 始终输出完整清单，并忽略分段旗标。Linux 打印该主机上的文件系统与网卡名。缺失的 CPU 字段会省略。

```text
Host                                 Resources
  Hostname  devhost.example.com        Memory  16.0GB
  User      alice                      Swap    2.0GB
  Uptime    2d 5h                      Disk    / apfs 494.4GB
                                       Net     en0 192.0.2.10 (3 up / 8)
System
  OS        darwin 25.6.0
  Arch      arm64
  Kernel    25.6.0
  CPU       Apple M2, 8 cores
```

布局跟随终端宽度：两列网格放得下就并排；放不下则先 Host / System，再 Resources；更窄的 TTY 把过长的值折到值列下方。非 TTY 使用堆叠布局，并且不折行。追加分段始终排在卡片下方，按 CPU、Memory、Disks、Network 的固定顺序。

## 说明

- `info` 打印静态配置，不是 CPU / 内存 / 磁盘 / 网络的实时速率。
- `users` 列出当前会话（≈ `who`）、成功登录（≈ `last`，不含 BOOT/runlevel）与失败尝试（≈ `lastb`）。`--kind all` 先按 kind 采集，合并后按时间降序，再截断到 `--limit`。JSON 信封为 `{time,records}`。
- **`users --clear`：** 仅 Linux，截断已存在的 classic `/var/log/wtmp`（login）与 `/var/log/btmp`（failed）；须显式 `--kind`；`all` 会先预检两个文件都可写再截断，避免半成功。不清 session/utmp；不做 wtmpdb / 压缩轮转。macOS 上 `--clear` 返回不支持（列表仍可用）。TTY 默认 `[y/N]` 确认；非 TTY 须 `--force`。
- **权限 / 隐私：** 读或清空 `btmp` / `wtmp` 常需提权（`sudo aithost users --kind failed` / `sudo aithost users --clear --kind failed --force`）。失败时 stderr 会提示改用可得 kind 或提权。不打印口令。部分 list 源失败时仍输出可得行，并在 stderr 写 notice。
- 单进程网络速率在部分平台上可能为 `0`。
- 磁盘 IO、网络与协议速率至少两次采样才有意义（`--watch` / `top`）。
- 协议计数（TCP / UDP / ARP / ICMP）在部分 OS 上可能不完整。
- `net --conn` 的 AGE / CREATED：Linux 优先 `/proc/<pid>/fd` 的 fd 寿命；Lstat 失败可回退 nf_conntrack `delta-time`（CREATED ≈ now−delta）。非 Linux、不可读 fd 或无匹配时，人类为 `-`，JSON 的 `age_seconds` / `created_at` 为 null。`--port` 默认 TCP（`--proto udp|all` 改范围）。
- `CGO_ENABLED=0`：Linux / macOS / Windows 共用 CLI 与仪表盘；采集因 OS 而异：

| 区域 | Linux | macOS | Windows |
|------|-------|-------|---------|
| CPU / mem / disk / net | gopsutil | gopsutil | gopsutil（磁盘挂载 `C:\`；HostMetrics 缺席） |
| TCP / UDP / ICMP / ARP（`proto`） | `/proc`（osport HostMetrics） | `netstat` / `arp`（osport） | unsupported（`ErrHostMetricsUnsupported`） |
| `net --conn` | gopsutil + fd/conntrack AGE | gopsutil；AGE `-` | gopsutil；AGE `-` |
| PROC PEER / LOG | `/proc` + journalctl | gopsutil + `log show` | 有限；无 Windows EvtAPI LOG |
| Kill | SIGTERM / SIGKILL | SIGTERM / SIGKILL | Terminate / Kill |
| `users` list | utmp/wtmp/btmp 或 `who`/`last`/`lastb` | `who` / `last`（failed 常不可用） | unsupported（`ErrListUnsupported`） |
| `users --clear` | truncate 已存在 wtmp/btmp | unsupported | unsupported |

实现说明：[../architecture/aihost.md](../architecture/aihost.md)。
