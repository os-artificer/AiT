# osport — 平台抽象层（PAL）

客户端本机 OS 实装的单一收敛点。产品 OS：Linux 与 macOS 为一等支持；Windows 按能力矩阵收缩（叶子 Paths/Terminal 仍实现；领域 Backend 缺席即不支持）。

## 包布局

```text
internal/pkg/osport/          # 叶子原语 + ErrUnsupported
internal/pkg/osport/backends/ # Set{LoginList,LoginClear,Logs,HostMetrics,Supervisor,Limiter}
internal/pkg/osport/os/unix/  # Unix 共享 Supervisor（lock/ipc/process/disk；//go:build unix）
internal/pkg/osport/os/linux/ # Backends() + Logs/Login/HostMetrics/Limiter/kmsg
internal/pkg/osport/os/darwin/ # Backends() + Logs/Login/HostMetrics
internal/pkg/appinit/         # MustInit（cmd/*/main 调用）
```

OS 行为实现位于 `osport/os/*`；四门面（`hostlogin` / `logsrc` / `hoststats` / `keepalive`）生产文件无 GOOS/unix build tag。

## 机制

1. **每 OS 一个目录**：`os/<os>/Backends() backends.Set`；缺席字段为 nil；装配本包类型（不引用门面里的 `Linux*`/`Unix*` 实装类型）。
2. **Unix 共享层**：`osport/os/unix.Supervisor` 实现 `keepalive.OSPort`（lock/ipc/process/disk；`AttachDeviceIO` 一份 best-effort，无设备信息则跳过）；Linux/Darwin `Backends().Supervisor` 共用。Limiter（cgroup）仅在 `os/linux`。
3. **appinit**：`select_<os>.go` 覆盖 `selected`；`MustInit` 逐字段 `Use*`（nil → 门面 unsupported → 领域哨兵）。
4. **叶子优先级**：`registerLeaf(priority, leaf)`；Unix=1、具体 GOOS=2；与文件顺序无关。
5. **门面**：只经 Backend / 可选接口（如 `ConnAgeEnricher`）或 `osport.ActiveLeaf()`；不 import `osport/os/*`、`backends`、`appinit`。
6. **叶子公式**：`DefaultMount` 给出默认磁盘挂载（Unix `/`，Windows `C:\`）。`CPUCacheBytes` 把 gopsutil `CacheSize` 换成字节：Linux / Unix 回退乘 1024，Darwin 按字节，Windows 返回 0。`SkipInfoFS` 判断 `aithost info` 是否跳过该 fstype：Unix 共用 `devfs` / `autofs` / `proc` / `sysfs` / `tmpfs` / `devtmpfs`；Linux 在克隆后再加 `cgroup` / `overlay` 等；Windows 为空。

## 能力矩阵与缺席哨兵

| 能力 | Linux | Darwin | Windows | 缺席哨兵 |
|------|-------|--------|---------|----------|
| Paths / Terminal 叶子 | 是 | 是 | 是（公式；Deps 安装执行否） | — |
| LoginList | 是 | 是 | 缺席 | `ErrListUnsupported` |
| LoginClear | 是 | 缺席 | 缺席 | `ErrClearUnsupported` |
| Logs | 是 | 是 | 缺席（EvtAPI 已移除） | `ErrLogsUnsupported` |
| HostMetrics | 是 | 是（无 ConnAge） | 缺席 | `ErrHostMetricsUnsupported` |
| Supervisor | 是（unix） | 是（unix） | 缺席 | `ErrOSPortUnsupported` |
| Limiter | 是（cgroup） | 缺席 | 缺席 | `ErrLimiterUnsupported` / no-op |

CLI 对领域哨兵使用 `errhint.WithTry`（对齐 `aithost users`）。

## 新增 OS

1. 新建 `osport/os/<os>/`（类 Unix 复用 `os/unix.Supervisor` + 差异能力）
2. 新建 `appinit/select_<os>.go`
3. 叶子有差异时加 `leaf_<os>.go`
4. 更新 Makefile test-cross 与本文能力表

## 新增能力

门面 `Backend` + 不支持实现 → `Set` 字段 → `os/unix` 或各 `os/<os>` → appinit 一行。不支持的 OS 零改动。可选能力用接口断言（如 `ConnAgeEnricher`），不新增 `Set` 字段。

## 禁止

门面生产文件 OS tag 实装；门面 import `osport/os/*`；osport 根 import 产品包；否定式 GOOS build tag；空 stub 文件（做不到的能力拆接口或不实现）；同一变量多个 init 覆盖；远端 guest（lrzsz/tmux）进 osport；`Run` 内调用 `MustInit`；恢复 Windows EvtAPI / Job Object / named-pipe。
