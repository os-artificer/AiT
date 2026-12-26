# aihost 实现说明

## 包分层

```text
cmd/host/main.go
  → internal/host（包名 aihost：Run、Execute、WriteRootHelp）
       → registry（包装 internal/pkg/subregistry）← OCP 注册
       → top（默认空 argv 路由，且已注册）
       → info / cpu / mem / disk / net / proto / proc / users / snapshot / sources / version
       → shared（旗标门面；不注册）
  → internal/pkg/hoststats   （Collector、Section、进程排序 / 限制、ListConnections）
  → internal/pkg/hostlogin   （List/Query：session/login/failed；平台 utmp 或命令回退）
  → internal/pkg/hostdash    （Panel + sparkline；不依赖 Bubble Tea 的原语）
  → internal/pkg/buildinfo
```

导入方向：`cmd` → `internal/host` → `internal/pkg/*`。  
`hoststats`、`hostlogin` 与 `hostdash` 不得导入 `internal/host` 或 `cobra`。

### 注册（OCP）

与 [ailog](ailog.md) 相同：包装 `internal/pkg/subregistry`，没有 Deps。

新增顶层命令：

1. 增加 `internal/host/<cmd>/{register,cmd,help,run?}.go`，在 `init` 里调用 `registry.Register`
2. 在 [`registry/all/imports.go`](../../internal/host/registry/all/imports.go) 中 blank-import
3. **不要**手改 `AddCommand` 列表，也不要在 `cli_root.go` 里按名称分支
4. 命令包**不得**导入兄弟命令包（AH15）

### 路由

| argv | 路由 |
|------|------|
| `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` | 打印 `version.Version()` |
| 空 | `top.Run`（实时仪表盘） |
| 已注册名称 | 经 `registry.AttachRoot` 走 Cobra |
| 其他 | errhint + Try |

### hoststats

- `Collector.Sample` 填充 `Host`（用户、主机名、OS / arch、内核、CPU 数）、系统 CPU / Mem / Disk / Net / Proto，以及排序后的 `Processes`。
- `CollectHostInfo` 支撑 `aithost info`：身份来自 `CollectHostIdent`，另采 CPU 型号 / 厂商 / MHz / cache / 物理核、内存 / 交换总量、磁盘挂载与网卡地址。Darwin `cpu.Info()` 返回一条记录；Linux 按逻辑 CPU 返回多条，采集时遍历全部记录并各自保留第一个非空型号、厂商、MHz 与 cache。逻辑核沿用身份里的 `CPUCores`；物理核来自 `cpu.Counts(..., false)`。cache 字节与伪文件系统跳过名单经 `osport.ActiveLeaf()`：`CPUCacheBytes` 与 `SkipInfoFS`。主网卡优先默认路由接口，否则取第一块已启用且非回环、带地址的网卡。人类默认输出是按终端宽度排版的两列或堆叠卡片；`--cpu` / `--mem` / `--disk` / `--net` / `--all` 在卡片后按固定顺序追加分段；`--json` 输出完整清单并忽略分段旗标。磁盘清单跳过叶子上的伪文件系统；默认挂载即使 fstype 被跳过仍保留。
- `FormatHostHeader` / `WrapHostHeader` 构建仪表盘与全量快照页眉（`USER` / `OS` / `CPU` / `MEM` / `KERNEL` + 日期时间；不含主机名；窄屏换行）。
- 默认进程排序：CPU% → Mem% → NetRate → DiskIORate；`--sort` 设置主键。
- `proc` / `snapshot` 的默认 `--limit` 为 10（上限 500）；`top` 默认 `ProcessQuery.All`（全部进程排序），使 `/` 搜索覆盖全表；可选 `--limit` 限制采样（最大 500）。列表模式仍只渲染窗口能容纳的行；搜索 / 详情传 `KeepPIDs`，使冻结行与详情焦点在 live top-N 排序之外仍刷新。
- PROC 表列：PID、NAME、CPU%、MEM%、DISK/s、PEER（监听为 `:port×N`，否则为远端 `host:port`）、LOG（最新匹配的系统日志行）。
- 进程日志来自 `internal/pkg/logsrc`（与 `ailog` 相同后端）；先按 PID 匹配，再按精确进程名；采集在后台刷新，以免拖慢 `Sample`。PID 分别来自 journalctl `_PID`（Linux）、`log show` 的 `processID`（macOS）。Windows EvtAPI / wevtutil LOG 已退役。
- 协议采样（HostMetrics Backend，实装在 `osport/os/{linux,darwin}`）：Linux `/proc`；macOS `netstat -s`（加上 `netstat -an` 取当前 TCP ESTABLISHED）与 `arp -an`。Windows HostMetrics 缺席 → `ErrHostMetricsUnsupported`（`aithost proto` Try）。ARP lookup 速率仅 Linux 有。连接 AGE 经可选 `ConnAgeEnricher`（仅 Linux 实现；Darwin 不实现、无 no-op stub）。
- `ProcStat` 含 `PPID`、截断后的 `Cmdline`、`LogLine`、用于匹配 / 详情的 `Logs`。
- 模糊匹配：`MatchProc` / `FilterProcs`；树：`ProcAncestors` / `ProcChildren`。
- `KillProc(pid, force)` 发送 SIGTERM 或 SIGKILL（Windows：Terminate / Kill）。
- `Section` 策略：CPU / Mem / Disk / Net / Proto / Proc 的 Human + JSON。
- `ListConnections` / `ConnQuery` 支撑 `aithost net --conn`（gopsutil 的 tcp / udp / inet；先排序再限制；`--listen` 仅为 TCP LISTEN；`--port` 匹配本地或远端，默认 proto 为 tcp）。Linux 的 AGE / CREATED 优先用 `/proc/<pid>/fd` 的 Ctim；失败时可用 nf_conntrack 的 `delta-time`（CREATED ≈ now−delta）。非 Linux AGE 为空（AH76）。状态别名归一到 Linux 规范名；`DELETE` 与 `CLOSE` 保持区分。不嵌入 `Snapshot` 或 `top`。
- `hostlogin.List` / `Query` 支撑 `aithost users`：`session` / `login` / `failed`（及 `all` 合并后按时间降序再 `--limit`）。Login 实装在 `osport`；Windows LoginList 缺席 → `ErrListUnsupported`。JSON 信封 `{time,records}`。不进入 `sources` 指标列表，也不进 `top`。
- `hostlogin.Clear` 支撑 `aithost users --clear`：仅 Linux 对已存在的 classic `/var/log/wtmp`、`/var/log/btmp` 先全部 `OpenFile(O_WRONLY)` 预检再 `Truncate(0)`（无 `O_CREATE`，不做 wtmpdb）。`session` 拒绝；Darwin/Windows 返回 `ErrClearUnsupported`。CLI 须显式 `--kind`；与 list 过滤旗标互斥；TTY 确认或 `--force`。Agent 对含 `--clear` 的 argv 分级为 High。
- `shared.WatchEvery` / `shared.WatchSeparator` 支撑分段 watch 与 `net --conn --watch`（人类可读样本用 `---`；JSON 无分隔符）。`snapshot` 也绑定了 `--watch` / `--interval`。

### hostdash

- `Panel` 接口：Title / Update / View。
- `ProcPanel`：主列表只处理 `/` 进入搜索（搜索时行顺序冻结，数值仍刷新）。搜索态可用方向键 / `j` / `k`、Enter 打开详情（资源、每条完整 peer 一行，窗口不够时 `… +N more`、祖先、子进程、匹配系统日志）、`x` 杀进程（先 SIGTERM 确认，失败后再问 SIGKILL）。搜索态的 `q` 与 Esc 退出搜索。`HandleKey` 由 `top.Update` 接入。
- `DefaultPanels()`：CPU、MEM、DISK、NET、TCP、UDP、ARP、ICMP、PROC。
- Sparkline 是带淡色 `HH:MM:SS` X 轴的 Braille 折线；Y 刻度、图例与同色数值共享系列色。CPU / MEM 用专用百分比色。DISK / NET / TCP / UDP / ARP / ICMP 用青色入、橙色出，左右独立 Y 轴（`r` / `w` 或 `↓` / `↑`，NET 另含 errs / drops）。

### 验收 ID

见 [change-acceptance.md](../standards/change-acceptance.md)：**AH1–AH100**、**HU1–HU20**（`users` / `hostlogin`，含 `--clear`）。
