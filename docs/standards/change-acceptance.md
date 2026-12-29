# 代码改动验收规范

所有 Go/CLI 改动合并前**必须**满足本规则。与 [`go.md`](go.md) 冲突时以 `go.md` 为准。

## 合并前门禁（全部通过）

```bash
make fmt && make vet && make test && make build && make test-cross && make check-generate
```

`aitui` 的 `uidisk` 构建另须通过：

```bash
make vet-ui-disk && make test-ui-disk && make build-ui-disk && make test-cross-ui-disk
```

Agent 完成实现后须实际运行上述命令；失败须修复后再交付，并在回复中说明失败项。

## 总原则

| 原则 | 要求 |
|------|------|
| **语义不变** | 未改动路径：参数解析、拨号、SFTP、会话状态机、错误文案、退出码、提示符与改动前一致；**errhint 多行模板**路径首行 sentinel/`errors.Is` 须保持，排版与 `Try:` 块为预期变更（非回退） |
| **范围最小** | 禁止 drive-by 重构、顺手改默认值或无关文件 |
| **已修复不回退** | 全库 **R1–R14**、**R16–R17**、**OA\***、**AG-1…13**、**AC-V4\***、**EX\***（见下）须保持；相关测试不得删除或弱化断言 |
| **跨平台** | 涉及 TTY/路径/exec 时须 `make test-cross` 通过 |

## 禁止

- 未授权向远程 PTY 写入命令（AI `run` 写操作须确认；只读命令自动放行）
- 提交密钥、`.env`、API key 明文
- `SilenceUsage` 掩盖业务错误语义
- 跳过 `make test` 或仅跑子包而不跑全量 `./...`

## 全库回归 R1–R19（摘要）

| 范围 | 关键项 |
|------|--------|
| SSH setup | R1 无 setup 泄漏；R2 无双提示符 |
| Meta/Shell I/O | R3 CRLF；R4 会话内阻断 login/load/suspend |
| 认证/会话 | R5–R9 密码、Switch、stale meta |
| 传输 | R10–R11 错误前缀、put 建父目录 |
| 其它 | R12 HostKey；R13 `aitssh session --list` 列对齐；R14 login 远程退出码 |
| Ops AI model list | **R15 → OA14**（见 **OA\***） |
| 配置 | R16 Save 无根级 `deepseek`；旧 YAML 可读；`deepseek.model` 别名仍有效 |
| AI CLI | R17 无顶层 `aitssh models` |
| AI ask | **R18a–b 删除**（负向 RO-1 / OA20–OA22） |
| Agent Loop | **v4：** Loop 经 `ait agent` → **AG-1…13** + **AC-V4\***（`agentcore`）；历史 A20–A22 **已退役** |

### OA* 明细（Ops AI Agent，`ait agent`）

#### 正向

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| OA1 | 无参 `ait agent` 管理命令打印 help + Try `ait agent` | `TestOpsAI_DefaultShowsHelp` |
| OA2 | 实验关时 `ait agent model list` 不被实验门禁拒绝 | `TestOpsAI_ExperimentalDisabled` |
| OA3 | toolbox → aihost | `TestToolbox_DispatchAIHost` |
| OA4 | ClassifyToolbox Read 自动放行 | `TestClassify_ToolboxRead` |
| OA5 | `ait agent connect` ScopeRemote | `TestOpsAI_ConnectRemoteAgent` |
| OA6 | 远程 Capture | `TestOpsAI_RemoteCapture` |
| OA7 | `DynamicRemote.SetLocal` API；connect teardown 关 Client | `TestDynamicRemote_SetLocal`（agentcore）；connect Run 测例 |
| OA8 | ops system prompt | `TestSystemPrompt_OpsDomain` |
| OA9 | OfficialPluginNames 含 `ssh`、`log`、`img`、`host`、`keep`、`ui`、`coder` | `TestOfficialPluginNames_ManifestsAligned` |
| OA10 | Tab：`ag`→`agent`；`ho`→`host` | `TestCompleteFirstToken_AgentPrefix`、`TestCompleteFirstToken_HoToHost` |
| OA11 | test-cross 含 cmd/ait | merge gate |
| OA12 | agentcore 不 import 产品包（v4） | `TestAgentcore_NoProductImports`（= AC-V4-1） |
| OA13 | `ait --ai-experimental` | `TestOpsAI_ExperimentalCLIFlag` |
| OA14 | `ait agent model list` 非 TTY 5s（原 R15） | `TestOpsAI_ModelListNoTTY` |
| OA15 | connect `-J` | `TestOpsAI_ConnectProxyJump` |
| OA16 | RunAgentSession 无 meta 拦截 `!!` | `TestRunAgentSession_NoMeta` |
| OA17 | `agent` / `ask` 等保留词不像 connect 目标 | `TestOpsAI_AgentNotConnect` |

#### 负向（aitssh 去 AI）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| OA20 | `aitssh ai` unknown | `TestAissh_AISubtreeRemoved` |
| OA21 | `!!ls` 转发 PTY（非 AI meta） | `TestMetaScanner_BangBangForwardsPTY` |
| OA22 | `!ait ai` unknown + Try | `TestExecute_AIMetaUnknownHint` |
| OA23 | shell 内 `ai` 非 REPL | `TestShell_AINotBuiltin` |
| OA24 | aitssh 无 agentcore/opsai/`ssh/ai` import | `TestAissh_NoAimodeImport`（名历史；断言无 aimode/opsai AI 包） |
| OA25 | aitssh 无 experimental strip | `TestAissh_NoExperimentalStrip` |

#### 迁移矩阵（原 ID）

| 原 ID | V3.1 处置 |
|-------|-----------|
| R15 | → OA14 |
| R18a–b | **删除**（one-shot ask/agent 移除；见 **RO-1…RO-2**） |
| R18c–f / R19 / RA* | **删除** + OA20–OA22 |
| EX1–EX3 | 保留 config 包 |
| EX4–EX13 | 见 **EX\***；aitssh 侧删旗测例 |
| A20–A22 | **退役** → **AG-1…13** + `agentcore` 风险/确认测例（见 **AG\***） |
| H3a | → **删除**（空 ask）；用 `ait agent` / ChatMessageRequired 仅内部 runner |

### R18 明细（历史 `aitssh ai ask` / `ai ask` — **已删除**）

> **迁移：** R18a–b one-shot ask **删除**（RO-1：`ai ask`/`ai agent` unknown + Try `ait agent`；RO-2：无 `aichat` / `agentcore.RunOnce`）。R18c–f 仍由 OA20–OA22 覆盖。

| ID | 状态 |
|----|------|
| R18a–b | **删除** |
| R18c–f | **删除** |

### AG* 明细（Agent Loop / `agentcore` — v4 SSOT；替代已退役的 A20–A22）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| AG-1 | Loop 仅经 `ait agent` | `TestExecuteWriters_AgentRoutesLoop`；ait agent 入口测例 | `./bin/ait agent` 进 Loop；裸 `./bin/ait` 进 shell |
| AG-2 | 只读命令自动放行（不提示） | `TestPolicy_ReadAutoRun` | Agent：「列出文件」→ `ls` 无确认 |
| AG-3 | 低危写命令需确认 | `TestPolicy_WriteConfirm` | Agent：`cp a b` → 确认 |
| AG-4 | 高危在 session trust 下仍确认 | `TestPolicy_HighAlwaysConfirm` | Agent：`rm -rf /tmp/x` 每次确认 |
| AG-5 | toolbox 只读子命令 Classify 为 Read | `TestToolbox_ReadAutoRun` | Agent：`aihost snapshot` 类只读自动执行 |
| AG-6 | step limit 事件 kind 稳定 | `TestLoop_StepLimitEvent` | — |
| AG-7 | 链式命令按最严 segment 判级：只读首词不掩盖后续破坏性/写命令 | `TestClassify_ChainedDestructiveNotRead`、`TestClassify_ChainedWriteNotRead`、`TestClassify_ChainedReadStaysRead` | Agent：`ls; rm -rf /tmp/x` 仍确认 |
| AG-8 | 只读命令带写重定向不自动放行；`2>&1` / `/dev/null` 仍 Read | `TestClassify_RedirectNotRead`、`TestClassify_BenignRedirectStaysRead`、`TestHasUnsafeReadMeta` | Agent：`cat a > b` 需确认；`ls 2>/dev/null` 自动执行 |
| AG-9 | 命令替换 / 后台化不 Read；任一 segment Interactive 优先 | `TestClassify_SubstitutionNotRead`、`TestClassify_ChainedInteractiveWins` | Agent：`ls && vim f` → 提示手动 |
| AG-10 | 引号内元字符不切分、不破坏 Read；denylist 仍扫引号内文本（保守升级） | `TestSplitSegments_QuotesAndOperators`、`TestSplitSegments_Blank`、`TestSplitSegments_Capped`、`TestClassify_QuotedMetaStaysRead`、`TestClassify_QuotedDestructiveEscalates` | Agent：`grep 'a > b' f` 自动执行 |
| AG-11 | 管道进 shell 为 High（跨 segment，整行匹配） | `TestClassify_PipeToShellHigh` | Agent：`curl … \| bash` 每次确认 |
| AG-12 | 工具执行有墙钟上限（忽略 ctx 的 runner 亦不挂起）；ctx 取消原样返回；本机子进程期间让出 raw TTY 并吸收 Interrupt；远程 capture 保持 raw；`ai.agent.command_timeout` 可配 | `TestRunBoundedCapture_TimeoutOnBlockedRunner`、`TestRunBoundedCapture_PassesDeadlineToRunner`、`TestRunBoundedCapture_CallerCancel`、`TestAgentCommandTimeout_Default`、`TestWithTTYHandoff_SuspendsAndResumes`、`TestWithTTYHandoff_NilResume`、`TestWithLocalChildTTY_RemoteScopeKeepsRawMode`、`TestWithLocalChildTTY_DynamicRemoteKeepsRawMode`、`TestWithAbsorbedInterrupt_ReturnsFnError`、`TestWithAbsorbedInterrupt_Nested`、`TestAgentCommandTimeout_ParseClampDefault`、`TestAgentConfigNormalize_CommandTimeout`、`TestSetGetKey_AgentCommandTimeout`、`TestValidate_BadAgentCommandTimeout` | Agent：`ping example.com` 超时后返回观察值；执行中 Ctrl+C 终止命令而非退出 Loop |
| AG-13 | step limit 提示经单一 line reader（raw TTY 回车不挂起）；continue 迭代不递归；空行重问、EOF 结束；TTY Loop 自绘提示符 | `TestParseContinueChoice`、`TestWaitContinueOrExit_CarriageReturnAnswer`、`TestWaitContinueOrExit_BlankThenEOF`、`TestWaitContinueOrExit_FreeFormGoal`、`TestWaitContinueOrExit_ExitEndsSession`、`TestWaitContinueOrExit_ContextCancelled`、`TestRunAgentTurn_ContinueIsIterative`、`TestLoopPrompt_ScopeAndHost` | `ait agent`：见 `AiT Agent>`；step limit 后回车即响应 |
| AC-V4-1 | agentcore 不 import 产品包 | `TestAgentcore_NoProductImports` | — |
| AC-V4-6 | 仓库无 `internal/pkg/aimode` | `TestRepo_NoAimodeImport` | — |

确认排版 / 首词信任 / CRLF 等能力由 `agentcore/approve` 测例覆盖（如 `TestConfirm_ReadAutoApproves`、`TestConfirm_HighRiskIgnoresSession`、`TestConfirmPromptCRLFConversion` 等价项）。

### A20–A22（Historical / deleted）

> v3 `aimode` Ask/Agent REPL 验收 ID。v4 起 **不再作为永久回归门禁**；行为由 **AG\*** / `agentcore` 继承。勿再引用 `TestSessionState_Defaults`、`TestSetMode_*`、`TestAskAI_NoRunCapture`、`TestPrompt_ShowsInteractionMode` 等已删测例。

### D* 明细（登录连接去重）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| D1 | `--save` 两次同连接仅 1 条 | `TestResolvePersistSessionID_ReusesConnection` |
| D2 | 复用同 `id` | `TestPersistLoginSessionSaveOnly`（二次 save） |
| D3 | `auth_expires_at` 延期 | `TestPersistLoginSession_ExtendsAuthExpiry` |
| D4 | 不同 user/port → 2 条 | `TestFindSessionByKey_DifferentUserOrPort` |
| D5 | port 0 与 22 同连接 | `TestFindSessionByKey_PortZeroEquals22` |
| D6 | 无匹配 → `ErrSessionNotFound` | `TestFindSessionByKey_NotFound` |
| D7 | 迁移 dedupe 同键重复行取最新 | `TestMigrate_DedupeConnectionKeyKeepsNewest` |
| D8 | `--save` 后再 `--alias prod` → **新 UUID**（不合并） | `TestResolvePersistSessionID_AliasOnExistingConnection` |
| D9 | 仅有 alias 时 `--save` → **新无 alias 行**，不 reuse alias 行 | `TestResolvePersistSessionID_SaveReusesAliasedRow` |
| D10 | alias 改 host 清 scrollback | `TestResolveLoginSessionIDClearsScrollbackOnHostChange` |
| D11 | interactive 路径复用 id | （`resolvePersistSessionID` 与 D1 同路径） |
| D12 | 无 save/alias 且连接不存在 → 不落库 | `TestShouldPersistLogin`、`TestLoginNoSaveNoExistingStillEphemeral` |
| D13 | 已有**无 alias** 行时无 flag login → 1 行、同 id、TTL 延长 | `TestLoginUpdateExistingWithoutSave` |
| D14 | 仅有 alias 会话时无 flag login → **不更新 alias 行** | `TestLoginUpdateExistingPreservesAlias` |
| D15 | 无 flag、新连接 → 0 行 | `TestLoginNoSaveNoExistingStillEphemeral` |
| D16 | 无 flag 更新已有连接 → meta 设置 | `TestLoginUpdateExistingSetsMeta`、`TestPlanLoginPersistenceExistingWithoutSave` |
| D17 | store 非 NotFound 错误向上传播 | `TestResolvePersistSessionID_StoreError` |
| D18 | one-shot `--save` 写 current session | `TestPersistLoginSessionSetsMeta`、`TestLoginRunOncePersistGating` |
| D19 | 无 flag 重登省略 `--tmux` 时清除 `tmux_enabled`（见 **TM10a**） | `TestLoginWithoutTmuxClearsTmuxEnabled` |

### E* 明细（会话四元组唯一键 username+host+port+alias）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| E1 | 同 u/h/p，`--alias prod` 与 `--alias staging` → 2 行 | `TestResolvePersistSessionID_SeparateAliasesSameHost` | `aitssh --alias prod user@host` + `aitssh --alias staging user@host` → `--list` 2 条 |
| E2 | 同 u/h/p，`--save` 与 `--alias prod` → 2 行 | `TestResolvePersistSessionID_SaveAndAliasSeparateRows` | `aitssh --save user@host` + `aitssh --alias prod user@host` → `--list` 2 条 |
| E3 | Store 按四元组查找；不同 alias 不互相命中 | `TestFindSessionByKey_DifferentAliasSameConnection` | — |
| E4 | 仅 alias 会话存在时无 flag login → ephemeral | `TestPlanLoginPersistence_NoFlagSkipsAliasedOnly` | 仅 prod 存在时 `aitssh user@h` 不写库 |
| E5 | 无 alias 行时无 flag 新连接 → ephemeral | `TestLoginNoSaveNoExistingStillEphemeral` | 未知 host 无 flag 不落库 |

### S* 明细（`aitssh session` flag CLI）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| S1 | 顶层 `list`/`load`/`suspend` unknown | `TestTopLevelListLoadSuspendRemoved` |
| S2 | `session switch`/`delete` 子命令 unknown | `TestSessionSubcommandsRemoved` |
| S3 | 无 action → 错误 | `TestSessionCmd_NoActionFails` |
| S4 | 互斥 flag | `TestSessionCmd_MutuallyExclusiveFlags` |
| S5 | `--list` 空库 / R13 列格式（含 `#` 列） | `TestSessionCmd_ListEmpty`、`TestListTableColumns`、`TestSessionCmd_ListNumberColumn` |
| S6 | `--load` 未知 id | `TestSessionCmd_LoadNotFound`、`TestSessionCmd_LoadDisplayIDNotFound` |
| S7 | `--load --tmux` 写 store | `TestLoad_SetsTmuxEnabledBeforeDial` |
| S8 | `--suspend` 无 current | `TestSessionCmd_SuspendNoCurrent` |
| S9 | `--switch` 未知 | `TestSessionCmd_SwitchNotFound` |
| S10 | `--switch` 非 TTY 无参 pick 失败 | `TestSessionCmd_SwitchPickNonTTY` |
| S11 | delete 语义 | `TestDeleteWithForce`（manager） |
| S12 | `--delete all --force` | `TestSessionCmd_DeleteAllForceEmptyStore` |
| S13 | `session --help` | `TestSessionCmdHelpExecute` |
| S14 | root help 无 list/load/suspend | `TestRootCmdHelpExecute` |
| S15 | `WriteSessionHelp` | `TestWriteSessionHelpSections` |
| S16 | REPL `list` | `TestExecuteLineList` |
| S17 | REPL `load` | `shellLoad` 路径保留 |
| S18 | Meta `!ait list` → `session --list` | `TestExecuteSubcommandUsesCRLFStdout` |

### B* 明细（session 列表序号与 load 交互）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| B1 | `--list` 含 `#` 列且从 1 递增 | `TestSessionCmd_ListNumberColumn`、`TestListTableColumns` |
| B2 | `--load <8-char-list-id>` → `ErrSessionNotFound` + 多行 hint（`display only` + `Try:`；见 **H1a**） | `TestSessionCmd_LoadDisplayIDNotFound`、`TestLoad_DisplayIDNotFound` |
| B3 | `PickSessionFrom` 序号 `2` → 第二条 UUID | `TestPickSession_SelectByNumber` |
| B4 | `--load <alias>` 在 dial 前解析成功 | `TestSessionCmd_LoadAliasFound` |
| B5 | `--list -v` 输出 `FULL_ID` 与完整 UUID | `TestSessionCmd_ListVerboseFullID`、`TestListVerbose_IncludesFullID` |
| B6 | 非 TTY `aitssh session --load` 快速失败 | `TestSessionCmd_LoadPickNonTTY` |
| B7 | REPL `load` 无参走 picker | `shellLoad` 无参分支（`TestPickSession_SelectByNumber` 覆盖 picker） |

### Hint 模板规范（用户可见校验错误）

| 规则 | 要求 |
|------|------|
| 格式 | 首行 sentinel → 空行 → 一句说明 → `Try:` → 2 空格缩进命令行 |
| `errors.Is` | 首行 sentinel 不变；用 `errhint.WithTry` / `%w` |
| 前缀 | 错误字符串不含 `AiT:`；CLI 用 `errhint.Print(SurfaceCLI)` |
| REPL/SSH | 多行不压扁；TTY 首行 `AiT:` |
| Cobra | 保持 `SilenceUsage`（R3）；hint 替代 inline usage |
| 排除 | dial/IO/远程 exit 码等纯技术错误不在此模板范围 |

实现约定见 [`cli.md`](cli.md) 与 [`internal/pkg/errhint`](../../internal/pkg/errhint)。

### H* 明细（多行 Hint 模板）

#### H0（基础设施）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| H0a | `WithTry` 保留 `errors.Is` | `TestWithTry_PreservesIs` |
| H0b | `FormatTryBlock` 2 空格缩进 | `TestFormatTryBlock_Lines` |
| H0c | CLI stderr 无 `AiT:` | `TestPrint_CLI_NoPrefix` |
| H0d | TTY 多行不压扁、单 `AiT:` | `TestPrint_TTY_Multiline`、`TestShellPrintErrMultiline` |

#### H1（session + CLI flag）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| H1a | 8 位 list ID → `ErrSessionNotFound` + `display only` + `Try:` | `TestWrapLoadNotFound_DisplayIDHint`、`TestSessionCmd_LoadDisplayIDNotFound`、`TestLoad_DisplayIDNotFound` |
| H1b | 非 TTY `--load` → `ErrNonInteractivePick` + `Try:` | `TestSessionCmd_LoadPickNonTTY` |
| H1c | 无 session action → 多行 + `Try:` | `TestSessionCmd_NoActionFails` |
| H1d | 互斥 flag → 多行 + `Try:` | `TestSessionCmd_MutuallyExclusiveFlags` |
| H1e | `#` / `-v` FULL_ID（与 B1/B5 同行为） | `TestSessionCmd_ListNumberColumn`、`TestListVerbose_IncludesFullID` 等 B* |

#### H2（login / get / put argv）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| H2a | 无 destination（如 `aitssh --save`）→ `Try:` + `aitssh --help`；**无参** `aitssh` → root help | `TestDestinationRequiredErr_Format`、`TestExecuteWriters_EmptyShowsRootHelp` |
| H2b | `--tmux` + remote cmd 冲突 → `Try:` | `TestTmuxWithRemoteCommandErr_Format` |
| H2c | transfer 路径个数不足 → `Try:` | `TestTransferPathCountErr_Format` |
| H2d | meta get/put 参数不足（SSH） | `TestTransferUsageHint_Format` |

#### H3（AI / config / ollama）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| H3a | ~~空 `ai ask`~~ **删除**；负向 RO-1 | `TestOpsAI_AskAgentRemoved` |
| H3b | unknown config key + `Try:` | `TestUnknownConfigKeyErr_Format` |
| H3c | AI not configured 统一文案 + `Try:` | `TestSetModel_ErrNoAI` |
| H3d | ollama 非交互 install hint | `ollama` 包测试通过（`setup_confirm` 路径） |

#### H4（REPL / meta / Agent）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| H4a | meta `!ait login` → unknown command | `TestExecute_LoginUnknown` |
| H4b | meta blocked ai 多行 + `Try:` | `TestExecuteBlockedAI` |
| H4c | REPL 单行 err 仍单 `AiT:` | `TestShellPrintErr` |
| H4d | ~~`aichat` / ask 空消息~~ **删除** | RO-1 / `TestOpsAI_AskAgentRemoved` |

### K* 明细（REPL 行编辑与历史）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| K1 | Ctrl+A / Ctrl+E 移动光标 | `TestReadLine_CtrlAE` |
| K2 | Left / Right 箭头（宽字符） | `TestReadLine_ArrowKeysUTF8` |
| K3 | Up / Down 召回历史 | `TestReadLine_HistoryUpDown` |
| K4 | 连续重复提交去重 | `TestLineHistory_Dedup` |
| K5 | 空行 / Ctrl+C 不入历史 | `TestReadLine_HistorySkipEmpty` |
| K6 | 确认读行不污染主历史 | `TestAIMode_ConfirmNoHistory` |
| K7 | Ctrl+U / Ctrl+W / Ctrl+K | `TestReadLine_KillKeys` |
| K8 | Ctrl+L 保留缓冲并重绘（A* 不回退） | `TestReadLineRawCtrlLRedrawsLine` |
| K9 | help 含 Keys 段 | `TestWriteShellHelpSections`、`TestWriteShellREPLHelpSections`、`TestWriteAIHelpSections` |

#### history 命令（K10–K14）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| K10 | `history` 输出带 1-based 序号（`%5d` 格式） | `TestHistoryCommand_List` |
| K11 | `history n` 仅最近 n 条 | `TestHistoryCommand_LastN` |
| K12 | `history -c` 清空内存；Up 无条目 | `TestHistoryCommand_Clear` |
| K13 | `history -d offset` 删除指定序号 | `TestHistoryCommand_Delete` |
| K14 | `history -s` 添加行；`-a/-r/-w` 文件同步 | `TestHistoryCommand_SetLine`、`TestLineHistory_FileSync` |

#### Ctrl+R 反向搜索（K15–K17）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| K15 | Ctrl+R 空 query 显示最新匹配 | `TestReadLine_CtrlRSearch` |
| K16 | 连续 Ctrl+R 更旧匹配 | `TestReadLine_CtrlRCycle` |
| K17 | Ctrl+G 取消恢复原行；Right 接受并继续编辑 | `TestReadLine_CtrlRAbort`、`TestReadLine_CtrlRAcceptRight` |

#### REPL 集成与隔离（K18–K20）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| K18 | `aitssh shell` `history` 内置命令 | `TestExecuteLineHistory_Shell` |
| K19 | `ai` REPL `history` 与 `clear` 分离（chat vs 输入历史） | `TestExecuteLineHistory_AIMode` |
| K20 | 确认 `[y/N]` / pick 仍不污染历史（K6 不回退） | `TestAIMode_ConfirmNoHistory`、`TestReadLine_NoHistoryOnPick` |

#### 持久化与路径（K21–K22）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| K21 | `platform.HistoryPath` 位于 DataDir、`repl_history` | `TestHistoryPath_UnderDataDir` |
| K22 | REPL 启动 `LoadFromFile` 失败不阻断；文件权限 0600 | `TestLineHistory_LoadMissingOK`、`TestLineHistory_FileMode` |

#### Raw-TTY 输出 CRLF（K23–K24）

raw 模式 TTY（`term.MakeRaw` 期间）下 `OPOST/ONLCR` 关闭，bare `\n` 不再自动转 `\r\n`，会产生"阶梯排版"。任何在 raw TTY 上输出多行的代码路径**必须**经由 `aimWrite` / `shellWriteTTY` / `terminal.NewCRLFWriter` 转 CRLF；新增 raw-TTY 输出入口须先确认所用 writer 是 CRLF 安全（直接写 `os.Stdout` 触发回归）。

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| K23 | raw TTY 多行输出 CRLF 幂等；Agent Loop / shell 经 CRLF writer | `TestCRLFWriter_IdempotentOnCRLF`、`TestCRLFWriter_KeepsLoneCR`、`TestCRLFWriter_IdempotentAcrossWrites`；（历史 AIMode history 测例已随 aimode 删除） | `ait agent` / `aitssh shell` 多行输出起于列 0 |
| K24 | `aitssh shell` `load` 无参 picker 的编号列表与 `Select session …: ` 提示走 `shellCLIOut`（raw TTY 下为 `terminal.NewCRLFWriter(os.Stdout)`） | `TestExecuteLineLoad_PickerCRLF` | `./bin/aitssh shell` → `load`；列表每行起于列 0 |

### P* 明细（AppRoot / AIT_HOME）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| P1 | `AIT_HOME` 覆盖后 DB/config/history 均在同一目录 | `TestAppRoot_AITHomeOverride` |
| P2 | Linux 默认 `ConfigDir()==DataDir()` | `TestConfigDir_EqualsDataDir` |
| P3 | legacy `~/.config/ait/config.yaml` 自动迁移 | `TestConfigLoad_MigratesLegacyConfig` |
| P4 | `HistoryPath`/`DBPath`/`SessionUnlockPath` 均在 AppRoot 下 | `TestHistoryPath_UnderDataDir`、`TestSessionUnlockPath_UnderDataDir` |
| P5 | 空 `AIT_HOME` 回退 OS 默认 | `TestAppRoot_EmptyIgnores` |
| P6 | 迁移后 `Save` 写入 AppRoot | `TestConfigSave_AfterMigration` |

### G* 明细（`aitssh config init` / `view` / `edit` / `validate`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| G1 | 无文件时创建 `config.yaml`，含 session + cloud providers | `TestConfigEnsureFile_Creates` |
| G2 | 部分 YAML 保留用户值，补全缺失 provider | `TestConfigEnsureFile_MergesPartial` |
| G3 | 已完整配置第二次 init 无写盘 | `TestConfigEnsureFile_NoOp` |
| G4 | Save 无根级 `deepseek`（R16） | `TestConfigEnsureFile_NoRootDeepseek` |
| G5 | CLI `aitssh config init` 与 help | `TestConfigInitCmd`、config `--help` 含 `init` |
| G6 | `--dry-run` 不写盘，输出 Would create/update | `TestConfigEnsureFile_DryRun`、`TestConfigInitCmd_DryRun` |
| G7 | 无文件时 `view` 自动 init 并输出 YAML | `TestConfigViewCmd` |
| G8 | 有文件时 `view` 输出原文 | `TestConfigViewCmd_Existing` |
| G9 | `edit` 调用编辑器且路径正确 | `TestConfigEditCmd` |
| G10 | `config --help` 含 view/edit/validate | `TestWriteConfigHelpSections` |
| G11 | Unix `OpenEditor` 路径含空格 | `TestOpenEditor_Unix`、`TestShellQuote` |
| G12 | **`make test-cross`** 含 editor 文件编译通过 | merge gate |
| G13 | `validate` 合法配置 exit 0 + `config OK` | `TestConfigValidateCmd_OK`、`TestValidate_OK` |
| G14 | 缺文件 → errhint（不 init） | `TestConfigValidateCmd_MissingFile`、`TestValidate_MissingFile` |
| G15 | 坏 YAML / TTL / URL → 字段路径 + 原因 | `TestConfigValidateCmd_Bad*`、`TestValidate_Bad*` |
| G16 | `edit` 后非法 YAML → exit 1 且打印 Issues | `TestConfigEditCmd_InvalidYAML` |

### Z* 明细（链式 ZMODEM `!ait get/put`）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| Z1 | 本地 ZMODEM 接收会话可 Feed 远端输出 | `TestNewReceiveSession_FeedIdle` | — |
| Z2 | 本地 ZMODEM 发送会话可打开本地文件 | `TestNewSendSession_OpensLocalFile`、`TestSession_AbortWritesCancelSeq` | — |
| Z3 | 链式远端无 `sz`/`rz` 时 errhint / 安装流 | `TestRoute_ChainDeclinedInstall`、`TestPTYZModemErrHint_IncludesLrzsz` | 链式 `!ait get`（无 lrzsz）→ Try 或 `[y/N]` |
| Z4 | 传输期间 remote 输出进 ZMODEM tap、不进 scrollback | `TestZModemSession_ExclusiveIO` | — |
| Z5 | 传输后 scrollback strip ZMODEM 协议残留（含 **F2** 扩展片段） | `TestZModemSession_StripProtocolNoise` | — |
| Z6 | `handleTransferPTY` 走 `ZModemTransfer` | `TestHandleTransferPTY_UsesZModem` | — |
| Z7 | 进度定稿行 CRLF 安全；TTY 上 `copying…` 行内 `\r` 刷新 | `TestZModemTransfer_ProgressCRLF`、`TestTransferProgress_InlineDoneCRLF` | SSH 内 `!ait get/put`：单行百分比更新，done 起于列 0 |
| Z8 | `sz`/`rz` 命令无 shell 重定向至目标路径；chain resolve 不回退 U12–U20 | `TestBuildSzCmd_Heredoc`、`TestBuildRzCmd_NoRemoteRedirect`、`TestResolveTransferMode_*` | — |
| Z9 | ZMODEM 包与 `transfer_zmodem` 无 Unix-only 编译标签 | `make test-cross` | — |
| Z10 | Windows 客户端链式 get/put（可选） | — | Windows Terminal：`aitssh user@host` → 嵌套 ssh → `!ait get/put` |

### F* 明细（ZMODEM teardown 尾部 drain / strip）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| F1 | drain 期间 `pauseRemoteOut=true`，尾部不进 stdout | `TestDrainZModemTail_SuppressesStdout` | — |
| F2 | drain 后 scrollback 不含 `**\x18B0` / `\x18B01` 等 | `TestZModemSession_StripProtocolNoise` | — |
| F3 | `handleTransferPTY` 返回后 `pauseRemoteOut` 已恢复 | `TestHandleTransferPTY_PausesRemoteOut` | — |
| F4 | post-teardown 尾部字节经 drain 后不写入 fake stdout | `TestHandleRemoteOutput_AfterZModemDrain` | 链式 `!ait get` done 后 stdout 无 `*…乱码…#` |

### X* 明细（`aitssh shell` bin 扩展与 PATH 回退）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| X1 | 内置 `list` 优先于 bin 同名文件 | `TestExecuteLine_BuiltinWinsOverBin` | `aitssh shell` → `list` 仍为 session 列表 |
| X2 | `<AppRoot>/bin/foo` 可解析并传 argv | `TestResolveAppBin_Found`、`TestDispatchShellCommand_RunsBin` | `AIT_HOME=…/bin/hello` → `hello world` |
| X3 | bin 未命中时 `config` 仍走 Cobra | `TestDispatchShellCommand_AitCLIBeforePATH` | `config view` 仍输出 YAML |
| X4 | Cobra unknown 后 PATH 回退 | `TestDispatchShellCommand_PATHFallback` | 未知 aitssh 子命令但 PATH 有 `true`/`ls` |
| X5 | Cobra 业务错误不回退 PATH | `TestDispatchShellCommand_PATHSkipsCLIError` | `session` 无 flag → usage，不执行 PATH |
| X6 | `AIT_HOME` 下 `BinDir` 为 `<root>/bin` | `TestBinDir_UnderAppRoot` | — |
| X7 | 非法名（含 `/`）不解析 | `TestResolveAppBin_RejectsUnsafeName` | — |
| X8 | 全未命中多行 errhint + `errors.Is` | `TestDispatchShellCommand_NotFoundHint` | `nosuchcmd` → Try 块 |

### Y* 明细（`aitssh shell` 内置 `ll`，仅 shell 模式）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| Y1 | 无参 `ll` 含 `total`、`.`、`..`、文件行 | `TestShellLL_CurrentDir` | `aitssh shell` → `ll` |
| Y2 | `ll <subdir>` 列出目标目录 | `TestShellLL_TargetPath` | `ll ..` |
| Y3 | builtin `ll` 优先于 `bin/ll` | `TestExecuteLine_LLWinsOverBin` | — |
| Y4 | 目录 `d`、文件 `-` 权限前缀 | `TestDirlist_FormatMode` | — |
| Y5 | 符号链接行含 ` -> ` | `TestDirlist_SymlinkSuffix` | — |
| Y6 | 不存在路径 → errhint + `Try:` | `TestShellLL_NotFoundHint` | `ll /nope` |
| Y7 | 多余参数 → usage errhint | `TestShellLL_TooManyArgs` | `ll a b` |
| Y8 | `make test-cross` 编译 `dirlist` | merge gate | — |
| Y9 | `ait` / `ait agent` 均无 `ll` builtin（`ll` 仅 `aitssh shell`） | shell 侧 Y1–Y8 | `./bin/ait` 与 `./bin/ait agent` 无 `ll`；`aitssh shell` → `ll` 仍可用 |
| Y10 | 顶层 `aitssh ll` → unknown command | `TestTopLevelLLUnknown` | `./bin/aitssh ll` 报错 |

### T* 明细（统一 get/put 路由 + lrzsz 安装）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| T1 | 直连 + 有 lrzsz → **SFTP**（ZMODEM 仅链式） | `TestRoute_DirectUsesSFTPWhenLrzszPresent` | `!ait get`（直连）→ SFTP，不卡 handshake |
| T2 | 直连 + 无 lrzsz → SFTP 回退 | `TestRoute_FallsBackSFTPDirect` | 无 lrzsz → notice + SFTP |
| T3 | 链式 + 拒绝安装 → errhint | `TestRoute_ChainDeclinedInstall` | 链式无 lrzsz → n → Try |
| T4 | 链式 + 授权安装 → 重 probe ZMODEM | `TestRoute_ChainInstallThenZModem` | y → install → transfer |
| T5 | 非 TTY 链式缺 lrzsz → 仅手动指引 | `TestLrzszResolveInstall_NonTTY` | — |
| T6 | 各平台 InstallCommand golden | `TestInstallCommand_*`、`TestParseTarget` | — |
| T7 | Z* 回归不回退 | 保留 Z1–Z10 | — |
| T8 | `InjectZModemCommand` 不含 stty、不 quiet-wait | `TestInjectZModem_NoSttyNoQuietWait` | — |
| T9 | 握手超时 ≤30s 且 `started==false` 报错 | `TestSession_WaitHandshakeTimeout` | — |
| T10 | 直连 ZMODEM 失败 → SFTP 回退 | `TestHandleTransfer_ZModemFallbackSFTP` | — |
| T11 | 链式 ZMODEM 失败 → 不回退 SFTP | `TestHandleTransfer_ChainNoSFTpfFallback` | — |
| T12 | 链式 + 有 lrzsz → ZMODEM | `TestRoute_ChainPrefersZModemWhenLrzszPresent` | 链式 `!ait get` → handshake/transfer |

### TR* 明细（get/put 路径解析与默认目标名）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| TR1 | 相对 remote `./bin/f` 在 shell cwd `/data/dev` 下解析为 `/data/dev/bin/f` | `TestJoinRemotePath_RelativeUnderCwd` | — |
| TR2 | 会话内 get 对相对 remote 先 probe pwd 再 SFTP stat | `TestResolveTransferArgs_SFTPRelativeRemote` | `cd …/bin` 后 `!ait get ./ait-darwin-arm64` 成功 |
| TR3 | `!ait get <remote>` 单参数 → 本地 `./<basename>` | `TestNormalizeMetaTransferArgs_GetDefaultLocal` | `!ait get ./bin/ait-darwin-arm64` → `./ait-darwin-arm64` |
| TR4 | `!ait get <remote> <dir/>` 且 local 为目录 → `<dir>/<basename>` | `TestNormalizeMetaTransferArgs_GetDirTarget` | `!ait get ./file ./out/` → `./out/file` |
| TR5 | standalone `aitssh get <remote>` 单参数与 TR3 一致 | `TestParseTransfer_GetSinglePath`、`TestDefaultLocalPathForGet` | `aitssh get user@h:/remote/file` → `./file` |
| TR6 | active host 与 dial 一致时 SFTP 404 不包装 wrong-hop / 不误推 chain | `TestWrapTransferWrongHop_SkipsSameHostAfterResolve` | 错误相对路径 → 原始 not found，无 chain 误导 |
| TR7 | `!ait put <local>` 单参数 → remote `./<basename(local)>` | `TestNormalizeMetaTransferArgs_PutDefaultRemote` | `!ait put ./bin/app` → remote `./app` |
| TR8 | `!ait put <local> <remote/>` 且 remote 为目录 → `<remote>/<basename>` | `TestNormalizeMetaTransferArgs_PutDirTarget` | `!ait put ./file ./remote-dir/` → `./remote-dir/file` |
| TR9 | standalone `aitssh put` 单参数（local 或 `user@host:/path`）与 meta 一致 | `TestParseTransfer_PutSinglePath`、`TestDefaultRemotePathForPut` | `aitssh put user@host:/opt/app` → local `./app` |

### U26–U29 明细（传输进度行内更新）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| U26 | TTY 下 SFTP **get** 百分比 `\r` 行内刷新、不刷屏 | `TestTransferProgress_SFTPInlineTTY_Get` | `!ait get` 大文件：单行 `copying… N%` |
| U27 | TTY 下 SFTP **put** 与 get 相同 inline 行为 | `TestTransferProgress_SFTPInlineTTY_Put` | `!ait put` 大文件：单行 `copying… N%` |
| U28 | inline 后 `Done` 以 CRLF 定稿 | `TestTransferProgress_InlineDoneCRLF` | done 行起于列 0 |
| U29 | ZMODEM get/put 统一 `copying…`（非 `transferring…`） | `TestZModemTransfer_ProgressUnifiedCopying` | 链式 get/put 与 SFTP 文案一致 |

### U30–U32 明细（链式 ZMODEM 增量进度）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| U30 | ZMODEM receive 分块 copy 多次 progress | `TestCopyWithProgress_Incremental` | 链式 `!ait get` 大文件：`copying… N%` 持续变化 |
| U31 | ZMODEM send 分包 OnUploadProgress | `TestOnUploadProgress_ChunkLoop` | 链式 `!ait put` 大文件：`copying… N%` 持续变化 |
| U32 | handshake inline 后 copying 覆盖同一行 | `TestZModemTransfer_HandshakeInlineOverwritten` | handshake 不冻结；单行刷新至 done |

### W* 明细（远程提示符 cwd + Git + 目录显示模式）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| W1 | `RemoteFormat` 有/无 branch 格式正确 | `TestRemoteFormat_WithAndWithoutBranch` | — |
| W2 | `RemoteSetupMarker` 为 `AiT user@host:` 前缀 | `TestRemoteSetupMarker_Prefix` | — |
| W3 | 动态 PS1 含目录段 + `git rev-parse`（**默认 short** 含 `basename`） | `TestRemoteSetupLine_ContainsDirAndGit` | — |
| W4 | 重复 precmd：同前缀不同路径仍去重（R2） | `TestDuplicatePromptOutput_PrefixMatch` | meta 后无双提示符 |
| W5 | setup 泄漏过滤仍隐藏含新 PS1 的 export（R1） | `TestIsSetupLeakLine`、`TestSetupOutputFilterAcrossChunks` | login 无 setup 回显 |
| W6 | `finishRemoteSetup` 无静态占位符 stdout；无 marker 时 `\r` refresh | `TestFinishRemoteSetup_RefreshOnly`、`TestFinishRemoteSetupShowsPromptOnceWhenPaused` | `aitssh devhost` 后提示符含 `:路径`；git 目录含 `:分支` |
| W7 | 默认/缺省 `session.remote_prompt.path` 为 **short**，PS1 含 `basename` | `TestRemoteSetupLine_ShortDir`、`TestConfigRemotePromptPath_Default`、`TestConfigEnsureFile_RemotePromptPath` | 默认 connect：提示符 `…:末级目录名>` |
| W8 | `path: absolute` 时 PS1 含 `${PWD/#$HOME` | `TestRemoteSetupLine_AbsoluteDir` | `aitssh config set session.remote_prompt.path absolute` 后重连：`…:~/path>` |
| W9 | `session.remote_prompt.path` set/get/validate；非法值字段路径 | `TestSetGetKey_RemotePromptPath`、`TestValidate_BadRemotePromptPath` | `aitssh config get session.remote_prompt.path` |
| W10 | **connect 与 load** 共用 helper，`absolute` 时 PS1 一致 | `TestRemotePromptInitialCommands_LoginLoadSamePath` | `aitssh devhost` 与 `aitssh session --load` 同配置下 dir 表现一致 |
| W11 | 会话内 `ssh` 后 MOTD+quiet 注入内层 AiT PS1（short/absolute） | `TestForwardStdin_SSHTriggersNestedPrompt` | connect 经 proxy 后 `ssh final` → `AiT user@final:…>` |
| W12 | nested 后 R2 用 active host；单跳 active=dial 不变 | `TestDuplicatePromptOutput_ActiveHostAfterNested`、`TestDuplicatePromptOutput_SingleHopUnchanged`、`TestSingleHopPromptIdentityEqualsDial` | — |
| W13 | `parseSSHCommandLine` 解析 `-p`/`user@host`；`-J` 不挂钩 | `TestParseSSHCommandLine_PortAndUserHost`、`TestParseSSHCommandLine_SkipComplex` | — |
| W14 | nested 注入后 `chain on`；新 Client 默认 chain off | `TestForwardStdin_SSHEnablesChainMode`、`TestRunInteractive_SingleHopChainOff` | `!ait chain` 显示 on |
| W15 | setup pause 期间 prompt 仅入 scroll 时，`finishRemoteSetup` **立即**写 stdout；stdin 无 `\r`；无双 prompt | `TestFinishRemoteSetup_EmitsBufferedPromptStdout`、`TestFinishRemoteSetupShowsPromptOnceWhenPaused` | `aitssh devhost` 无需 Enter 即见 `AiT user@host:…>` |
| W16 | `\r` refresh 首条 prompt 不被 premature `remotePromptShown` 丢弃；emit 失败回退 refresh | `TestFinishRemoteSetup_RefreshPromptReachStdout`、`TestFinishRemoteSetup_EmitFailFallsBackRefresh` | 同 W15；无 marker 路径亦无需 Enter |

### NP* 明细（嵌套 SSH idle poll / chain·host）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| NP1 | prompt chunk + wall quiet 后无需额外 PTY chunk 即可 inject；`chain on` + active host 更新 | `TestNestedPrompt_QuietIdleInjectsWithoutExtraChunk` | nested `ssh` 后 idle 再 `!ait chain` → on |
| NP2 | CSI 包裹的 zsh 提示符算 shell-ready | `TestNestedPrompt_ANSIZshPromptReady` | — |
| NP3 | MOTD 后长期无 ready → fallback inject | `TestNestedPrompt_MOTDTimeoutFallback` | — |
| NP4 | `AIT_REMOTE_SYSTEM_PROMPT=1` 时仍 `chain on`/更新 host，stdin 无 AiT PS1 | `TestNestedPrompt_NativeModeChainWithoutPS1` | — |

### PJ* 明细（ProxyJump keep-alive / hop Resolve）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| PJ1 | jump client 在终跳握手前保持打开；`Client.Close` 再关 via | `TestDialProxyJumpChain_KeepsJumpAlive`、`TestClient_CloseClosesNestedViaChain` | `aitssh -J root@jump.example:2222 -p 2222 root@final.example hostname` |
| PJ2 | 每个 `-J` hop 经 `ssh -G` 解析 Host 别名/端口/用户 | `TestResolve_ProxyJumpHostAlias`、`TestDialChain_JumpUsesResolvedHostPort`、`TestResolveJumpDialOptions_UsesSSHG` | `aitssh -J jump -p 2222 root@final.example hostname` |

### P11 明细（meta 结束提示符 repaint）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| P11 | `remotePromptShown` 已设置时 `emitMetaPromptStdout` 优先 AiT 行/客户端绘制，**不回退**原生 shell 提示符 | `TestEmitMetaPromptStdout_NoNativeFallbackWhenPromptShown`、`TestFinishMetaInteraction_PaintsAITWhenManaged` | meta（`!ait get` 等）结束后仍见 `AiT user@host:…>`，非 `$`/`#` 原生提示符 |

### TM* 明细（connect `--tmux` / 提示符 CRLF / pre-attach）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| TM9a | attach 突发输出在 `pauseRemoteOut` 期间不写 stdout | `TestRunInteractive_TmuxAttachBurstSuppressed` | — |
| TM9b | grace 窗口内迟到的 setup echo 从 stdout 剔除 | `TestHandleRemoteOutput_TmuxLateSetupLeakFiltered` | `aitssh devhost --tmux` 无 stty/export PS1 泄漏 |
| TM9c | 仅 `\r` 结尾的 setup 行仍被过滤 | `TestSetupOutputFilter_CRLines` | — |
| TM9d | pre-attach `send-keys -l` 引号 golden（单引号 target + literal） | `TestBuildSendKeysLiteralCmd_Golden` | — |
| TM10a | 省略 `--tmux` 重登清除 `tmux_enabled` | `TestLoginWithoutTmuxClearsTmuxEnabled` | `aitssh devhost` 后再 `aitssh devhost` store 无 tmux |
| TM10b | `--tmux` 登录设置 `tmux_enabled` | `TestLoginWithTmuxSetsTmuxEnabled` | — |
| TM10c | tmux attach 失败含 sentinel + Try | `TestWrapTmuxAttachExitErr_Format`、`TestWrapTmuxPreAttachErr_Format` | — |
| TM10d | `TmuxEnabled` 以 CLI `--tmux` 为准 | `TestBuildSessionForLogin_TmuxFollowsCLI` | — |
| TM11a | 裸 `\n` 远程输出经 `writeInteractiveStdout` 转 CRLF | `TestHandleRemoteOutput_InteractiveStdoutCRLF`、`TestHandleRemoteOutput_GraceStripUsesCRLF` | `aitssh devhost` 提示符起于列 0、无阶梯 |
| TM11b | grace 期 `stripSetupLeakStdout` 保留 `\r`/`\r\n` | `TestStripSetupLeakStdout_PreservesCRLF`、`TestStripSetupLeakStdout_PreservesLoneLF` | — |
| TM11c | `crlf.NewWriter` 对已含 `\r\n` 幂等（与 K23 一致） | `TestCRLFWriter_IdempotentOnCRLF`、`TestCRLFWriter_IdempotentAcrossWrites` | — |
| TM11d | prompt 已 shown 后 duplicate 仍丢弃（W4 不回退） | `TestCopyOutDropsDuplicatePromptAfterShown` | — |
| TM12a | login 返回错误保留 errhint 文案（非空 `exitError`） | `TestLoginRun_PreservesTmuxAttachErrHint` | attach 失败时 stderr 有 Try，非静默 |
| TM12b | 保留文案后 `ExitCode` 仍可解析退出码 | `TestLoginExitCode_WrappedSSHExit`、`TestWrapTmuxAttachExitErr_PreservesCause` | — |
| TM12c | `errhint.Print(SurfaceCLI)` 写出非空 stderr | `TestLoginRun_ErrHintReachableCLI` | — |
| TM13a | `send-keys -l` 单引号包裹，`$(basename`/`git rev-parse` 字面保留 | `TestBuildSendKeysLiteralCmd_PreservesDollarLiterals`、`TestShSingleQuote_EscapesEmbeddedSingleQuotes` | — |
| TM13b | 完整 PS1 pre-attach golden（`send-keys -l` + Enter） | `TestTmuxPreAttachSetup_CommandGolden` | — |
| TM13c | `partitionInitialCommands` 与 TM9 时序不变 | `TestPartitionInitialCommands`、TM9a–d 仍过 | — |
| TM14a | pre-attach 经 `send-keys -l` + Enter 注入 pane shell | `TestBuildSendKeysLiteralCmd_Golden`、`TestTmuxPreAttachSetup_CommandGolden` | — |
| TM14b | attach 前 `clear-history` + `C-l` 清屏 | `TestTmuxPreAttachSetup_ClearPaneGolden`、`TestBuildSendKeyCmd_ClearGolden` | — |
| TM14c | 新建 `--tmux` connect 失败（pre-attach）删除 phantom 行 | `TestDeleteLoginSession_RemovesRow`、`TestLoginInteractiveFailure_NewRowDeletes` | `session --delete all` 后失败 connect 无 suspended 行 |
| TM14d | 新建 `--tmux` login `tmux.Ensure` 失败删除行；已有行仍 suspended | `TestCleanupOnTmuxFailure_NewRowDeletes`、`TestCleanupOnTmuxFailure_ExistingRowSuspends` | — |

### V* 明细（传输收尾 / 可取消 / ZEOF）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| V1 | 数据 `done` 后 teardown 在短超时内结束（mock Idle） | `TestSession_Wait_TeardownAfterDone` | 链式 `!ait get` 大文件：100% → `finishing…` → `done` 数秒内 |
| V2 | teardown 超时返回可 `errors.Is` 的错误（`ErrTeardownTimeout`） | `TestSession_Wait_TeardownTimeout` | — |
| V3 | ZEOF 偏移不匹配快速失败（非长时间挂起） | `TestZModemReceive_ZEOFOffsetMismatch` | — |
| V4 | `BlockBuffer.Close` 大文件末尾无 `close timeout` | `TestBlockBuffer_CloseLargeSlowReader` | — |
| V5 | ZMODEM get 在 100% 后输出 `finishing…` 再 `done:` | `TestZModemTransfer_FinishingPhase` | 链式 get：`copying…` → `finishing…` → done |
| V6 | SFTP get 在 100% 后、`Done` 前有 `closing…` | `TestTransferProgress_SFTPClosingPhase` | 直连 `!ait get`：100% → `closing…` → done |
| V7 | 传输 active 时 `0x03` 触发 `transferCancel`，不写入远端 stdin | `TestProcessForwardStdin_TransferCtrlC`、`TestProcessForwardStdin_CtrlCFwdWhenInactive` | SSH 内传输中 Ctrl+C → 数秒内 cancelled |
| V8 | `Session.Wait` 在已取消 ctx 下调用 `Abort` 并快速返回 | `TestSession_Wait_ContextCancelAborts` | — |
| V9 | SFTP `copyWithContext` 在 ctx 取消后 2s 内退出（`ctxReader` 打断阻塞 Read） | `TestCopyWithContext_CancelDuringBlockedRead` | 独立 `aitssh get` 传输中 Ctrl+C → 非 0 退出 |
| V10 | `dataDone` 后 Feed「可打印垃圾 + ZEOF + ZFIN」→ `Wait` 成功 | `TestSession_Wait_TeardownAfterZFINWithPrefix` | 嵌套 SSH 链式 `!ait get` 大文件：100% → `finishing…` → `done`（数秒内） |
| V11 | 队首 PTY 垃圾后 resync 可解析 ZFIN 并回到 Idle | `TestZModem_ResyncSkipsPrefix` | — |
| V12 | `SetChainTeardown(true)` 使用 30s teardown 常量（非默认 15s） | `TestSession_Wait_TeardownChainTimeout` | — |
| V13 | Send 会话 upload 100% 后 `finish` 触发，`Wait` 在 ZFIN 后返回 | `TestSession_Wait_SendTeardownAfterUpload` | 链式 `!ait put`：100% → `finishing…` → `done` 数秒内 |
| V14 | ZMODEM put `waitTransfer` 在 100% 后进入 finishing 并完成 Wait | `TestZModemTransfer_PutWaitAfterProgress100` | 同 V13 |

### N* 明细（SSH 会话内 login/load/switch 链式切换 + auto-persist）

| ID | 验收行为 | 自动化测试 | 手动烟雾（无 mock 时） |
|----|----------|------------|------------------------|
| N1 | `!ait dest` suspend 当前 persisted 会话并进入新 host | `TestHandleMetaLine_ChainLogin` | SSH：`!ait user@hostB` 进入 hostB |
| N2 | ephemeral 当前会话 `!ait user@hostB` → auto-persist + suspend + 进入新 host | `TestEnsureSessionPersisted_ChainLogin` | `aitssh hostA`（无 save）→ `!ait user@hostB` |
| N3 | `!ait load id` 链式 load | `TestRunInteractive_ChainLoad` | SSH：`!ait load <alias>` |
| N4 | `!ait session --switch alias` auto-suspend + switch | `TestRunInteractive_ChainSwitch` | SSH：`!ait session --switch hostA` |
| N5 | 链式 login 后 DB：旧 session `suspended`，新 `active` + current meta | `TestChainLogin_DBSessionStates` | `!ait session --list` 见两行状态 |
| N6 | `login` 首词 → unknown / not-found（非专用 Try；shell 不回落 PATH `login`） | `TestExecuteWriters_LoginUnknown`、`TestExecuteLine_LoginUnknown`、`TestExecute_LoginUnknown`、`TestDispatchShellCommand_LoginSkipsPATH` | — |
| N7 | 本机 shell active 时 ssh 形 argv 仍 blocked（R4 不回退） | shell dispatch tests | `aitssh shell` 内 active 时 `devhost` → Try |
| N8 | `!ait suspend`/`get`/`put` 路径不变（无 AI meta） | 现有 Z*/H4* 仍过；OA20–OA22 | `!ait get` 烟雾 |
| N9 | ephemeral 会话 `!ait suspend` → auto-persist + suspended + scrollback | `TestEnsureSessionPersisted_Suspend` | ephemeral connect 后 `!ait suspend` → `session --list` 可见 |
| N10 | auto-persist 同连接键 dedupe（D1 不回退） | `TestEnsureSessionPersisted_DedupeConnectionKey` | — |

### E* 明细（Eino AI 重构 E1–E12）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| E1 | Chat tiered 简单 prompt → Ollama（eino） | `TestTiered_SimpleUsesOllamaT1` |
| E1b | Agent tiered → legacy 单步（策略 A） | `TestTiered_AgentLegacy` |
| E2 | Ollama 失败 → 云端 failover | `TestTiered_OllamaFailoverT3` |
| E3 | FC + OpenAI content XML + Anthropic XML | `eino/spike_test.go` M4/M6 |
| E5 | prompt 含 provider/model/mode | `TestPromptBuilder_InjectsMeta` |
| E6 | 无 `go-openai`；`test-cross` | `TestGoMod_NoGoOpenAI`、`make test-cross` |
| E7 | 首条 user 含 scrollback/cwd | `TestBuildChatMessages_FirstTurnPrependsEnv`、`TestPrependEnvContext_RemoteHost` |
| E9 | thinking 不入 history | `Chat`/`ChatAgent` 现有测试 |
| E11 | `StatusLine` 正确 | `TestClient_StatusLine` |
| E12 | maxSteps 超限文案 | `TestRunAgentOnce_StepLimit` |

### M* 明细（`go install` / 第三方内嵌）

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| M1 | `go.mod`/`go.sum` 无外部 `github.com/xiwh/zmodem`；空 cache 可 build | `TestGoMod_NoExternalXiwhZmodem`、`TestBuild_FreshModCache`（`cmd/ssh/build_gate_test.go`） | macOS：`go install github.com/os-artificer/AiT/cmd/ssh@latest` |

### MS* 明细（in-repo testenv-mock：SSH+SFTP / HTTP）

Loopback mocks for required external services (no real hosts or personal infra). See [`../architecture/testenv-mock.md`](../architecture/testenv-mock.md). GitHub Releases stay on `mock/testrelease`.

| ID | 验收行为 | 自动化测试 | 手动烟雾 |
|----|----------|------------|----------|
| MS1 | mock sshd `echo` 成功 | `TestSSH_ExecEcho` | — |
| MS2 | 错误密码 / `-reject-password` 拒绝 | `TestSSH_BadPassword`、`TestSSH_RejectPassword`、`TestDial_BadPassword` | pytest `test_bad_password` |
| MS3 | 未知命令 exit 127 | `TestSSH_UnknownCommand`、`TestDial_UnknownCommandExit` | `test_oneshot_unknown_command` |
| MS4 | `false` exit 1 | `TestSSH_FalseExit` | — |
| MS5 | SFTP get 种子文件成功 | `TestSSH_SFTPGet`、`TestGetPut_MockRoundtrip` | `test_get_welcome` |
| MS6 | SFTP / get 缺失文件报错 | `TestSSH_SFTPGetMissing`、`TestGet_MockMissing` | `test_get_missing` |
| MS7 | SFTP put 后磁盘可读；get/put 往返 | `TestSSH_SFTPPutGet`、`TestGetPut_MockRoundtrip` | `test_put_then_get_roundtrip` |
| MS8 | `client.Dial` oneshot `echo` | `TestDial_OneShotEcho` | `test_oneshot_echo` |
| MS9 | `client.Dial` 错误密码 | `TestDial_BadPassword` | `test_bad_password` |
| MS10 | Nominatim OK + Unable to geocode + HTTP 500 | `TestReverse_MockOK`、`TestReverse_MockUnableToGeocode`、`TestReverse_MockServerError` | `test_nominatim_ok` |
| MS11 | Ollama `/api/tags` OK + 500 + malformed JSON | `TestFetchTags_MockOK`、`TestFetchTags_MockServerError`、`TestFetchTags_MockMalformed` | `test_ollama_tags_ok`、`test_http_server_error` |
| MS12 | OpenAI chat OK + 401 + 429 | `TestHTTP_OpenAIChatOK`、`TestHTTP_OpenAIUnauthorized`、`TestHTTP_OpenAIRateLimited`、`TestAssist_MockHTTP_*` | `test_openai_chat_ok`、`test_http_unauthorized_chat` |
| MS13 | CLI oneshot 远程 `echo` | `TestDial_OneShotEcho` | `test_oneshot_echo` |
| MS14 | CLI `get`/`put` 经 mock SFTP | `TestGetPut_MockRoundtrip` | `test_get_welcome`、`test_put_then_get_roundtrip` |
| MS15 | CLI 错误密码非 0 且无远端命令输出 | `TestSSH_RejectPassword` | `test_bad_password` |
| MS16 | 连接拒绝 | `TestDial_ConnectionRefused` | `test_connection_refused` |
| MS17 | HTTP hang 客户端超时 | `TestHTTP_HangTimesOut` | — |
| MS18 | 公钥认证成功 | `TestSSH_PublicKeyAuth` | — |
| MS19 | `Listen` 要求 `RootDir` | `TestListen_RootDirRequired` | — |
| MS20 | GitHub CI `make test-e2e-mock`：注入 mock 为 `ssh.primary`，跑 `@ssh` 登录/会话/传输/meta | `tests/conftest.py` `testenv_mock`；CI `e2e-smoke` 调 `make test-e2e-mock` | `make test-e2e-mock` |
| MS21 | mock 交互 shell 执行 `echo`；吞掉 PS1 setup 行 | `TestSSH_InteractiveEcho` | `test_login_shows_ait_prompt`、`test_remote_pwd_then_prompt` |
| MS22 | `login_argv` / `connect_flags` 含 `-p` 与 `--password` | `test_login_argv_includes_password_and_port` | — |
| MS23 | `AIT_TEST_USE_MOCK=1` 时 CI **不** skip `@ssh` | `pytest_collection_modifyitems` + `use_testenv_mock` | CI e2e-mock 日志含 login/get/put |

### EX* 明细（AI 公共能力剥离 + 实验门禁）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| EX1 | 默认（无 CLI/env/config）AI 开启 | `TestAIExperimental_DefaultOn`（config 包） |
| EX2 | `AIT_AI_EXPERIMENTAL=1` 开启 | `TestAIExperimental_EnvOn`（config 包） |
| EX3 | `ai.experimental.enabled: true` 开启（配置默认） | `TestAIExperimental_DefaultOn`（config 包） |
| EX4 | 实验关闭时 `ait agent model list` 不被该门禁拒绝；`ai ask` / 裸 `ai agent` 仍 unknown | `TestOpsAI_ExperimentalDisabled`、`TestOpsAI_AskAgentRemoved` |
| EX4b | 实验关时 `ait agent model list` 不因实验门禁拒绝（与是否已配置 API key 无关） | `TestOpsAI_ExperimentalDisabled` |
| EX5–EX6 | ~~`!!`/`!ait ai` / shell `ai`~~ | **删除** → OA20–OA23 |
| EX7 | `config set/get ai.experimental.enabled` | `TestSetGetKey_AIExperimental` |
| EX8 | `agentcore` 不 import 产品包 / 无 aimode | `TestAgentcore_NoProductImports`、`TestRepo_NoAimodeImport`（AC-V4） |
| EX9 | 开启后门禁不回退 OA* / AG* | 现有套件 + `internal/ait/agent` `TestMain` 默认 `AIT_AI_EXPERIMENTAL=1` |
| EX10 | 进程入口 `ait --ai-experimental` 剥离且开启；不写 config | `TestOpsAI_ExperimentalCLIFlag` 等（OA13） |
| EX11–EX12 | ~~aitssh `!!` / ExecuteCobraOnly 旗~~ | **删除** → OA25 |
| EX13 | admin 子命令注册在 `internal/ait/agent/subregistry`（`connect`、`model`、`provider`、`ollama`、`config`） | `TestIsAdminVerb_MatchesRegistry` |

### 测试名等价说明（规则名与仓库实现）

部分验收 ID 在规则中使用历史名称；下列实现视为等价，不得因名称不同判定回归缺失：

| 规则引用名 | 仓库等价测试 |
|------------|----------------|
| `TestClassifyRisk_*` | `TestClassify_*`（`internal/pkg/agentcore/risk/risk_test.go`） |
| `TestConfirmPrompt_UsesCRLF` | `TestConfirmPromptCRLFConversion`（`mode_test.go`） |
| `TestApproveSession_LowRiskSkipsSecond` | `TestConfirm_ApproveSessionLowRiskSkipsSecond` |
| `TestConfirm_PatternTrustSkipsSamePrefix` | `TestConfirm_PatternTrustFirstToken` |
| `TestConfirm_HighRiskNoSessionOption` | `TestRenderPrompt_HighRiskOmitsPatternSession` |
| `TestAIPromptFromMetaLine` | **已删除**（aitssh AI meta）；负向见 OA20–OA22 |

### C17–C22 明细（`internal/pkg` 字面量常量化，除 `ai/` 外）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| C17 | `config` 与 `platform` 共用 `ConfigFileName` | `TestConfigFileName_FromPlatform`；`config_load`/`P*` 测试仍过 |
| C18 | scrollback 侧车仍为 `id.log` | `TestScrollbackFileName_Suffix`；`TestHistoryPath_UnderDataDir`、session suspend 相关测试 |
| C19 | 传输 `done:` 格式不变 | `TestFormatTransferDone_GetPut`、`TestTransferProgress_*`、`TestZModemTransfer_FinishingPhase` |
| C20 | 确认 `y` 与 `!ait suspend` try 行不变 | `setup_confirm_test`、session delete confirm 测试 |
| C21 | `transfer/argv` 与 meta 前缀一致 | `TestArgsFromMetaLine_UsesMetaPrefix`（H2d） |
| C22 | lrzsz install 空 host 标签不变 | `TestInstallPrompt_ActiveShellHostLabel` |

### C23–C28 明细（`internal/ssh` 字面量常量化）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| C23 | REPL help argv 与 `helpdoc` 一致 | `TestHelpRequested`、`TestREPLHelpArgs_FromHelpdoc` |
| C24 | shell/mode 共享 REPL 核心动词不变 | `TestIsMetaREPLCommand_*`、`TestExecuteLineHistory_*` |
| C25 | meta `list` → `session --list` 与 blocked 键不变 | `TestExecuteBlocked*`、`TestMetaCLIArgs_ListUsesSessionFlag` |
| C26 | Loop meta 动词（无 ask/agent one-shot 标签） | Loop meta `exit/clear/history/model`（AG-1）；RO-1 |
| C27 | mode 内 ollama 字面量对齐 config | mode exec / `setModel` 相关测试 |
| C28 | provider enable/disable 输出格式不变 | `TestProviderEnableDisable_MsgFormat` |

### LG* 明细（`ailog` CLI）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| LG1 | root help 含 Usage/Commands/Examples | `TestWriteRootHelp` |
| LG2 | 无参打印 root help | `TestCLI_NoArgs` |
| LG3 | 关键字 AND 匹配 | `TestCLI_BuiltinFileSearch` |
| LG4 | `--json` NDJSON | `TestCLI_JSON` |
| LG5 | `search` 需关键字 | `TestCLI_SearchRequiresKeyword` |
| LG6 | `ailog search version` 逃逸子命令名 | `TestCLI_SearchVersionEscape` |
| LG7 | `sources` 列出 system | `TestCLI_Sources` |
| LG8 | `version` / `-V` | `TestCLI_Version`、`TestCLI_VersionFlag` |
| LG9 | 坏 `--since` Try hint | `TestCLI_BadSince` |
| LG10 | `--head -n` 取前 N | `TestCLI_Head` |
| LG11–LG18 | regex/case/utc/raw/quiet/limit 语义 | `logsrc` + `cli_test` 覆盖；见 docs/architecture/ailog.md |
| LG19 | 稀有关键字不挂起（macOS `--predicate` + 过滤窗口 ≤1h；墙钟 ≤45s） | `TestCLI_NativeRareKeywordBounded`、`TestBuildLogShowArgs_IncludesPredicateAndLast`、`TestLogShowWindowsFiltered_CapsAtOneHour` |
| LG20a | `--expr` 解析 `&\|!` / `AND OR NOT` / 括号 / 短语 / `"AND"` 字面量 | `TestParseExpr_*` |
| LG20b | `--expr` Eval 与大小写 | `TestParseExpr_CaseSensitiveEval`、`TestParseExpr_WordOps` |
| LG20c | `-f --expr` builtin 文件仅输出匹配行 | `TestCLI_FollowExpr` |
| LG20d | `--expr` 与关键字/`-e` 互斥 + Try | `TestCLI_ExprExclusive` |
| LG20e | Expr → macOS predicate golden | `TestBuildLogShowPredicate_ExprBoolean` |
| LG20f | `search --expr` 无需位置关键字 | `TestCLI_SearchExprOnly` |
| LG21 | 人类可读输出每条记录单行（嵌入换行展平；JSON 保留原文） | `TestFormatHuman_CollapsesNewlines`、`TestFormatJSON_KeepsNewlines` |
| LG22 | macOS `log show`/`stream` 不用非法 `--level`；`-p info/debug` 用 `--info`/`--debug` | `TestBuildLogShowArgs_PriorityUsesInfoDebugNotLevel` |

### PG* 明细（`internal/pkg/pager`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| PG1 | 非 TTY / Disabled 直通 | `TestPage_Passthrough` |
| PG2 | viewport 滚动/percent | `TestViewport_Scroll` |
| PG3 | `/` 搜索 | `TestViewport_Search` |

### FB* 明细（`ailog` 兜底）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| FB1 | `--backend builtin` + `-S` 文件不调 LookPath | `TestResolver_BuiltinNoLookPath` |
| FB2 | 内置文件源可读 | `TestFileSource_Builtin` |
| FB3 | journalctl argv 无记录上限 | `TestBuildJournalctlArgs` |
| FB4 | kmsg 行解析 | `TestParseKmsgLine` |

### BI* 明细（`internal/pkg/buildinfo`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| BI1 | Format ldflags 优先 | `TestFormat_LdflagsWin` |
| BI2 | Short 无值 → `dev` | `TestShort_DevFallback` |
| BI3 | Short 用 embedded | `TestShort_Embedded` |
| BI4 | aitssh/aiimg/ailog/aihost version 仍可用 | `internal/img` / `internal/ssh/version` / `internal/host` 测试 |

### AH* 明细（`aihost` CLI）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| AH1 | root help 含 Usage/Commands/Examples | `TestWriteRootHelp` |
| AH2 | `-h` 仍 help | `TestCLI_HelpFlag` |
| AH3 | `version` / `-V` | `TestCLI_Version`、`TestCLI_VersionFlag` |
| AH4 | `snapshot` human 含 cpu/mem/disk/net | `TestCLI_Snapshot` |
| AH5 | `snapshot --json` 可解析 | `TestCLI_SnapshotJSON` |
| AH6–AH9 | `cpu`/`mem`/`disk`/`net` 与 `--json` | `TestCLI_CPU`、`TestCLI_MemJSON`、`TestCLI_Disk`、`TestCLI_Net` |
| AH10 | `sources` 列出 cpu/mem/disk/net/proto/proc | `TestCLI_Sources` |
| AH11 | 非 TTY `top` → errhint | `TestCLI_TopNonTTY` |
| AH12 | hoststats 进程排序/limit | `TestProcessQuery_DefaultSortLimit` |
| AH13 | `make test-cross` 含 aihost | merge gate |
| AH14 | 各命令 help 可用 | `pkghelpdoc.Bind` + WriteHelp |
| AH15 | 命令包互不 import；仅 `registry/all` blank-import | `TestCommandPackages_NoSiblingImports`、`TestRegistryAll_BlankImportsCommands` |
| AH16 | registry Entries 含 top/cpu/proc/version | `TestRegistry_EntriesIncludeTop` |
| AH17 | 默认排序 CPU→MEM→NET→DISK，Limit=10 | `TestProcessQuery_DefaultSortLimit` |
| AH18 | `aihost proc` human / `--json` | `TestCLI_Proc`、`TestCLI_ProcJSON` |
| AH19 | `--sort mem` / `--limit 5` | `TestCLI_ProcSortLimit`、`TestProcessQuery_SortMemLimit` |
| AH20 | top/hostdash 含 ProcPanel | `TestTopModel_IncludesProcPanel`、`TestDefaultPanels_IncludesProc` |
| AH21 | `FormatHostHeader` 含 USER/OS/CPU/MEM/KERNEL，无 HOST | `TestFormatHostHeader_IncludesUserAndHost`、`TestFormatHostHeader_SkipsEmpty` |
| AH22 | `CollectHostIdent` 有 OS/arch/CPUs | `TestCollectHostIdent_HasOSArch` |
| AH23 | `Sample` 填充 `Host` | `TestSample_FillsHost` |
| AH24 | top View 首部含本机与登录账号 | `TestView_IncludesHostHeader` |
| AH25 | snapshot human/JSON 含 host | `TestCLI_Snapshot`、`TestCLI_SnapshotJSON` |
| AH26 | 窄屏 header 换行且左对齐；宽屏时间右对齐 | `TestWrapHostHeader_Narrow`、`TestView_HeaderWrapsNarrow`、`TestRenderHostHeader_ClockRight` |
| AH27 | CPU/MEM/DISK/NET sparkline 为 Braille 曲线 | `TestRenderSparkCurve`、`TestRenderSparkCurve_Empty`、`TestSparklinePanel_CPUView` |
| AH28 | 曲线图含 Y 刻度与 X 时间轴 | `TestRenderSparkChart_Axes`、`TestSparklinePanel_CPUView` |
| AH29 | 面板标题 `TYPE   value` 同行居中 | `TestFormatPanelHeadline`、`TestCenterPanelLine`、`TestSparklinePanel_CPUView`、`TestMemDiskNet_Headlines` |
| AH30 | X 轴 HH:MM:SS 淡色；Y 刻度与曲线/同类数值同色 | `TestRenderSparkChart_Axes`、`TestFormatXAxis_HHMMSS`、`TestSparklinePanel_CPUView`、`TestMemDiskNet_Headlines` |
| AH31 | top PROC 行数随窗口高度填满（默认不限 10） | `TestProcPanel_FillsAvailableRows`、`TestProcSampleLimit_AllByDefault`、`TestView_ProcFillsTallWindow` |
| AH32 | `Sample` 填充 `Proto` | `TestSample_FillsProto`、`TestProtoStatsFromRaw_Rates` |
| AH33 | `aihost proto` / snapshot 含协议段 | `TestCLI_Proto`、`TestCLI_ProtoJSON`、`TestCLI_Snapshot` |
| AH34 | top 含 TCP/UDP/ARP/ICMP 四协议面板 | `TestDefaultPanels_IncludesProto`、`TestView_NoVerticalOverflow` |
| AH35 | 各协议 detail 含特征字段 | `TestProtoPanel_Details` |
| AH36 | PROC PEER 列：服务器 `:port×N`、客户端 remote | `TestFormatProcPeer_*`、`TestFormatProcRow` |
| AH37 | TCP 连接聚合 LISTEN/ESTABLISHED | `TestAggregateProcPeers_*` |
| AH38 | `aihost proc` 表头含 PEER、无 NET/s | `TestCLI_Proc` |
| AH39 | `MatchProc` / `FilterProcs`（子串、子序列、PID、大小写） | `TestMatchProc_*`、`TestFilterProcs_PreservesOrder` |
| AH40 | 祖先/子进程聚合 | `TestProcAncestors_*`、`TestProcChildren_*` |
| AH41 | ProcPanel 搜索过滤与 Esc 回到列表 | `TestProcPanel_SearchFilter` |
| AH42 | 详情含资源 + 树片段；top 页脚含 search 提示 | `TestProcPanel_DetailTree`、`TestView_FooterSearchHint` |
| AH43 | `KillProc` 非法 pid / 缺失进程报错 | `TestKillProc_InvalidPID`、`TestKillProc_MissingProcess` |
| AH44 | search/detail `x` 进确认；`n`/`esc` 取消；`y` 发 SIGTERM | `TestProcPanel_KillConfirmSearch`、`TestProcPanel_KillConfirmDetail` |
| AH45 | TERM 失败后询问 SIGKILL；页脚含 `x kill` | `TestProcPanel_KillForcePrompt`、`TestView_FooterSearchHint` |
| AH46 | 搜索/详情态刷新不重排进程，仅更新数值 | `TestProcPanel_SearchPreservesOrder` |
| AH47 | DISK 曲线为读写速率；标题仍为使用率 | `TestDiskPanel_ReadWriteCurves`、`TestMemDiskNet_Headlines` |
| AH48 | DISK 读写分色 + 左右独立 Y 轴（刻度色同 r/w） | `TestRenderSparkChartDual_IndependentAxes`、`TestRenderSparkChartDual_AxisMatchesRWColors`、`TestDiskPanel_ReadWriteCurves` |
| AH49 | 搜索/详情态 KeepPIDs 持续刷新焦点进程数值 | `TestProcessQuery_KeepPIDsOutsideTopN`、`TestProcPanel_DetailRefreshesStats` |
| AH50 | top PROC 默认采集全部进程（`--limit` 可选封顶） | `TestProcessQuery_AllReturnsEveryProcess`、`TestProcSampleLimit_AllByDefault` |
| AH51 | PROC 表头含 LOG；行含最新日志 | `TestFormatProcRow_IncludesLog`、`TestFormatProcRow` |
| AH52 | 按 PID 关联系统日志；无 PID 时精确进程名回退；PID 优先于同名 | `TestAttachProcLogs_PIDMatch`、`TestAttachProcLogs_NameFallback`、`TestAttachProcLogs_PIDBeatsName` |
| AH53 | 详情浮窗展示该进程多条匹配日志 | `TestProcPanel_DetailLogs`、`TestProcPanel_DetailTree` |
| AH54 | macOS `log show` ndjson 解析 processID / 进程名 | `TestParseLogShowNDJSON_ProcessID` |
| AH55 | `aihost proc` 表头含 LOG | `TestCLI_Proc` |
| AH56 | 日志消息展平换行后写入 LOG 列 | `TestFlattenLogMessage_Newlines` |
| AH57 | 详情 peer 一行一条完整记录；窗口不足时 `… +N more` | `TestFormatProcPeerLines_OnePerRecord`、`TestProcPanel_DetailPeers`、`TestProcPanel_DetailPeers_TruncatesToWindow` |
| AH58 | NET 入/出双曲线 + 左右独立 Y 轴（色同 ↓/↑） | `TestNetPanel_RxTxCurves`、`TestMemDiskNet_Headlines` |
| AH59 | 同类数值与曲线同色（DISK 速率、NET errs/drops、协议 ↓↑、CPU/MEM） | `TestSparklinePanel_CPUView`、`TestMemDiskNet_Headlines`、`TestProtoPanel_Details`、`TestProtoPanel_InOutCurves` |
| AH60 | **退役（Windows 收缩）**：Windows Event XML / EvtAPI 已移除 | `TestParseEventXML_ProcessID_Retired`（Skip） |
| AH61 | macOS `netstat -s` 单复数行 + `netstat -an` ESTABLISHED | `TestFillDarwinNetstat`、`TestFillDarwinNetstat_Singular`、`TestCountEstablishedTCP` |
| AH62 | Linux proto counters 映射 InSegs/OutSegs 等 | `TestApplyLinuxProtoStat` |
| AH63 | 默认磁盘挂载：Unix `/`、Windows `C:\` | `TestDefaultMount_Platform`、`TestSample_DiskMountMatchesPlatform` |
| AH64 | 默认 `net` 仍为流量行（无 PROTO 表头） | `TestCLI_Net`、`TestCLI_NetTrafficNoConnHeader` |
| AH65 | `net --conn` 表头含 PROTO/STATE/LOCAL/REMOTE/PID/PROCESS/AGE/CREATED | `TestCLI_NetConn`、net cmd table header tests |
| AH66 | `net --conn --json` 为 `{time,connections}` 信封 | `TestCLI_NetConnJSON` |
| AH67 | `--proto udp` 过滤；`--proto all`→inet（无 unix） | `TestNormalizeConnQuery_AllMapsInternally`、`TestCLI_NetConnProtoUDP` |
| AH68 | `--state` / `--listen` 过滤 | `TestRunConnections_ListenFilter`、`TestConnMatchesQuery_ListenOnly` |
| AH69 | `--port` 匹配本地或远端；`--pid` 过滤；非法 port/pid | `TestConnMatchesQuery_PortAndState`、`TestValidate_BadPort` |
| AH70 | 无 `--conn` 时 Changed 的连接过滤器/`--limit` → errhint Try | `TestCLI_NetFiltersRequireConn` |
| AH71 | Linux fd create time；`Pid<=0` nil；`Pid>0`+Fd=0 可；conntrack 解析；非 Linux nil | `TestCreatedAtFromFD_*`、`TestParseConntrackLine_*` |
| AH72 | `net --help` 含 `--conn`、AGE 双时钟与 TCP LISTEN 说明 | `TestCLI_NetHelp`、`TestWriteHelp_IncludesConn` |
| AH73 | `--listen`+`--state` 互斥 errhint | `TestValidate_ListenStateExclusive` |
| AH74 | `net --conn --watch` human 含 `---`；JSON watch 无 `---` | `TestRunConnections_WatchHumanSeparator`、`TestRunConnections_WatchJSONNoSeparator` |
| AH75 | 默认 limit 100；超 MaxConnLimit 截断 | `TestNormalizeConnQuery_Defaults`、`TestNormalizeConnQuery_AllMapsInternally` |
| AH76 | 未知 → JSON `age_seconds` 与 `created_at` 均为 null | `TestWriteConnectionsJSON_NullAge` |
| AH77 | 流量 `net --json` 仍为 `{time,net:...}` | `TestCLI_NetJSON` |
| AH78 | enrichment 同时设置 CreatedAt + AgeSeconds（fd 与 conntrack 推导） | `TestEnrichConnAge_FDAndConntrackDerived` |
| AH79 | help/docs 含 `--port` 示例、CREATED/created_at、默认 TCP | `TestCLI_NetHelp`、`TestWriteHelp_IncludesConn` |
| AH80 | 进程名 Name 空时 cmdline basename 回退 | `TestProcessDisplayName_Fallback` |
| AH81 | `net --conn --port` 表头含 CREATED | `TestCLI_NetConnPort` |
| AH82 | 根 help 列出 `info` | `TestWriteRootHelp`、`TestRegistry_EntriesIncludeTop` |
| AH83 | 宽 TTY 两列网格两侧字段都缩进在标题下；`Resources` 留在右列原点；六空格间距在该原点之前 | `TestFormatHostInfo_WideTwoColumn` |
| AH84 | 两列网格放不下时改为堆叠 | `TestFormatHostInfo_Width80` |
| AH85 | 40 列 TTY 堆叠并折行，且不超过给定宽度 | `TestFormatHostInfo_Width40Wraps` |
| AH86 | 非 TTY 堆叠且不折行 | `TestFormatHostInfo_NonTTYStackedNoWrap` |
| AH87 | `--all` 列出 CPU、Memory、Disks、Network，并仍打印摘要卡片 | `TestFormatHostInfo_AllTables`、`TestCLI_InfoAll` |
| AH88 | `--json` 可解析完整清单，含已采集的新 CPU 字段 | `TestCLI_InfoJSON`、`TestWriteHostInfoJSON_FullInventory` |
| AH89 | `info --help` 列出 `--cpu` / `--mem` / `--disk` / `--net` / `--all` / `--json` | `TestCLI_InfoHelp` |
| AH90 | 格式化跳过空字段 | `TestFormatHostInfo_SkipsEmptyFields` |
| AH91 | `--cpu` 追加 CPU 段并保留摘要卡片 | `TestFormatHostInfo_SectionFlags`、`TestCLI_InfoCPU` |
| AH92 | `--mem` 追加 RAM，交换总量非零时追加 Swap | `TestFormatHostInfo_SectionFlags`、`TestCLI_InfoMem` |
| AH93 | `--disk` 追加 Disks，不追加 Network | `TestFormatHostInfo_SectionFlags`、`TestCLI_InfoDisk` |
| AH94 | `--net` 追加 Network，不追加 Disks | `TestFormatHostInfo_SectionFlags`、`TestCLI_InfoNet` |
| AH95 | 默认 `info` 仍省略 `RAM`、`Disks`、`Network` | `TestFormatHostInfo_WideTwoColumn`、`TestCLI_Info` |
| AH96 | `info --help` 说明 `--json` 忽略分段旗标 | `TestCLI_InfoHelp` |
| AH97 | `--json --disk` 仍解析完整清单 | `TestCLI_InfoJSONDisk` |
| AH98 | `--cpu --disk` 显示这两段并隐藏 Memory 与 Network | `TestFormatHostInfo_SectionFlags`、`TestCLI_InfoCPUDisk` |
| AH99 | 当前 OS 的 `CPUCacheBytes` 符合叶子公式；`make test-cross` 编译 linux 与 darwin 叶子 | `TestLeaf_CPUCacheBytes`、merge gate |
| AH100 | 当前 OS 的 `SkipInfoFS` 跳过该 OS 的伪文件系统；hoststats 在 fstype 为 `proc` 时仍保留 `/` | `TestLeaf_SkipInfoFS`、`TestKeepInfoMount_DefaultProc` |

### HU* 明细（`aithost users` / `hostlogin`）

| ID | 验收行为 | 自动化测试 |
|----|----------|---|
| HU1 | 根 help / `users --help` 含 Usage/Flags/Examples | `TestWriteRootHelp`、`TestCLI_UsersHelp` |
| HU2 | `--kind session` 可空表（无会话）exit 0 | `TestCLI_UsersSessionEmptyOK`、`TestList_SessionKindOK` |
| HU3 | `--kind failed`：无权限/无源 → sentinel + Try 或 notice+空 | `TestListWith_AllSourcesFailed`、CLI notices |
| HU4 | `--user` / `--limit` 作用于 login（及 all 合并后） | `TestFilterSortLimit_UserAndSince`、`TestCLI_UsersLoginLimitUser` |
| HU5 | `--json` 信封 `{time,records}` | `TestCLI_UsersJSON`、`TestWriteRecordsJSON_Envelope` |
| HU6 | `make test-cross` 编译 hostlogin | merge gate |
| HU7 | users 包无兄弟 import；仅 all blank-import | `TestCommandPackages_NoSiblingImports`、`TestRegistryAll_BlankImportsCommands` |
| HU8 | `host users` / `aithost users` Classify = Read | `TestClassify_ToolboxRead` |
| HU9 | 非法 `--kind`、坏 `--since` → errhint Try | `TestCLI_UsersBadKind`、`TestCLI_UsersBadSince` |
| HU10 | `--kind all`：合并按时间降序后截断 limit | `TestFilterSortLimit_AllMergeDescThenLimit`、`TestListWith_PartialFailureNotice` |
| HU11 | login 不含 BOOT/runlevel 行 | `TestParseLastLines_SkipsBoot`、`TestParseUtmpFile_SkipsBootKeepsUser`、`TestList_LoginExcludesBoot` |
| HU12 | guide 含权限/提权说明 | `TestGuide_UsersPrivilege` |
| HU13 | 夹具 clear failed → 文件 size 0 | `TestClearWith_LoginFailed`、`TestCLI_UsersClearForceMock` |
| HU14 | 夹具 clear login → 文件 size 0 | `TestClearWith_LoginFailed` |
| HU15 | 无 Changed(kind) / session → errhint | `TestCLI_UsersClearRequiresKind`、`TestCLI_UsersClearSessionRejected`、`TestClearWith_SessionRejected` |
| HU16 | `--kind all`：确认含两路径；预检失败则两文件均未改 | `TestClearWith_AllPreflightNoPartial`、`TestClearWith_AllOK` |
| HU17 | TTY `n` 不改文件 | confirm 路径经 `DefaultConfirm`（取消返回 nil） |
| HU18 | 非 TTY 无 `--force` → Try | `runClear` 非 TTY 分支 + errhint |
| HU19 | Changed(json/user/…) 与 clear 互斥 | `TestCLI_UsersClearRejectsJSON` |
| HU20 | Classify clear=High；无 clear=Read；Darwin/ENOENT | `TestClassify_ToolboxRead`、`TestClear_UnsupportedOffLinux`、`TestClearWith_ENOENT` |

### AT* / AP* 明细（`ait` toolbox REPL + 插件发现）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| AT1 | 无参进 REPL（与 `ait shell` 相同）；非 TTY EOF/`exit` 结束 | `TestRoute_EmptyArgsRunsShell`、`TestExecuteWriters_BareAitRoutesShell`、`TestRunREPL_Exit` |
| AT2 | OS help：Usage/Commands/Examples；无 SSH connect 段 | `TestExecuteWriters_Help` |
| AT3 | `-V`/`version` 打 ait 版本 | `TestExecuteWriters_Version`、`TestExecuteLine_VersionBuiltin` |
| AT4 | OS `ait ssh …` → interactive only | `TestExecuteWriters_InteractiveOnly` |
| AT5 | REPL 插件名走 Discover Path | `TestExecuteLine_RunPluginUsesPath` |
| AT8 | 未知命令 → errhint | `TestExecuteLine_UnknownCommand` |
| AT11 | test-cross 含 cmd/aitt | merge gate |
| AT14 | ExitError 吞掉；Join/wrap ExitError 不吞 | `TestExecuteLine_RunPluginSwallowsExitError`、`TestExecuteLine_JoinedExitErrorNotSwallowed`、`TestExecuteLine_WrappedExitErrorNotSwallowed` |
| AT15 | 历史文件 `ait_repl_history`（≠ `repl_history`） | `TestHistoryPath_NotReplHistory`、`TestNewAITHistory_Basename` |
| AT19 | REPL `version` 不 exec 插件 | `TestExecuteLine_VersionBuiltin` |
| AT24 | `help ssh` 含 flags | `TestExecuteLine_HelpPlugin` |
| AT27 | `help nosuch` errhint | `TestExecuteLine_HelpUnknown` |
| AT28 | 未闭合引号 → errhint Try；双引号参数保留空格 | `TestExecuteLine_UnclosedQuoteHint`、`TestExecuteLine_DoubleQuotedArg` |
| AT29a | 插件执行期间父进程吸收 Interrupt，不退出 REPL | `TestWithAbsorbedInterrupt_Survives` |
| AT29b | absorb 下真实 exec 子进程仍可被 SIGINT 终止（非 SIG_IGN 继承） | `TestWithAbsorbedInterrupt_ChildReceivesSIGINT` |
| AT29c | 插件 ExitError 不结束 REPL；提示符 Ctrl+C 不退出 | AT14 + `TestReadLine_HistorySkipEmpty`（Ctrl+C）；烟雾 |
| AT30a | 唯一前缀 `ais` + Tab → `aitssh`（无后续参数则带尾随空格） | `TestCompleteFirstToken_UniquePlugin` |
| AT30b | `ai` + Tab → 列出注入的 `aihost`/`aiimg`/`ailog`/`aitssh`（LCP 仍为 `ai`，行不变） | `TestCompleteFirstToken_AIPrefixListsFour` |
| AT30c | Completer nil 仍插入 Tab | `TestReadLine_NilCompleterInsertsTab` |
| AT30d | `aitssh ` 行尾（第二词）Tab 无操作 | `TestCompleteFirstToken_SecondTokenNoop` |
| AT30e | `he` + Tab → `help`（可带尾随空格） | `TestCompleteFirstToken_UniqueHelp` |
| AT30f | `h` + Tab → 列出 `help`/`history`，行不变 | `TestCompleteFirstToken_HListsHelpHistory` |
| AT31 | `install` 无参 plan 四官方插件 | `TestPlanInstall_AllOfficial` |
| AT32 | `update` 无参 plan 仅已装官方 | `TestPlanUpdate_InstalledOnly` |
| AT33 | `update` 零已装 → `ErrNothingToUpdate` | `TestPlanUpdate_NothingInstalled`、`TestExecuteLine_UpdateNothingInstalled` |
| AT34 | `Execute` install 单插件 + 进度 | `TestExecute_InstallOne`、`TestExecuteLine_InstallOneIntegration` |
| AT35 | Apply 后 `InvalidateDiscover` | `TestExecute_RefreshesDiscover` |
| AT36 | `upgrade` 含 ait + 已装插件 | `TestPlanUpgrade`、`TestExecuteLine_UpgradeIncludesAIT` |
| AT37 | fetch latest 404 → `ErrNoRelease` | `TestFetchLatestRelease_Errors` |
| AT38 | flat root tar 解压 | `TestExtract_FlatRootBundle` |
| AT39 | zip slip 拒绝 | `TestExtract_RejectsTraversal` |
| AT40 | partial apply 仅选中 tool | `TestApplyBundle_PartialInstall` |
| AT41 | `update` 有参跳过未装 + 非空 plan 成功 | `TestPlanUpdate_WithArgsSkipsNotInstalled`、`TestExecuteLine_UpdateSkipsMissing` |
| AT42 | `PrimaryInstallDir` 取 resolved 路径 | `TestPrimaryInstallDir_ResolvedSymlink` |
| AT43 | manage 动词 reserved + `IsManageCommand` | `TestIsManageCommand`、`TestIsReservedName_ManageCommands` |
| AT44 | 未知插件 install → `ErrUnknownPlugin` | `TestExecuteLine_InstallUnknownPlugin` |
| AT45 | `upgrade` 拒参 | `TestExecuteLine_UpgradeRejectsArgs`、`TestPlanUpgrade_RejectsExtraArgs` |
| AT46 | root/help install 文案 | `TestWriteRootHelp_IncludesManageCmds`、`TestWriteManageHelp_Install` |
| AT47 | `OfficialPluginNames` == embed manifests | `TestOfficialPluginNames_ManifestsAligned` |
| AT48 | release sentinel `errors.Is` | `TestReleaseErr_IsSentinel` |
| AT49 | `ait agent` 进 Loop（未配置 AI → `ErrNotConfigured`） | `TestExecuteWriters_AgentRoutesLoop` |
| AT57 | 顶层非插件首词 → unknown + Try（含自由文本与 `--plain`） | `TestRoute_UnknownFirstToken`、`TestExecuteWriters_FreeFormUnknown` |
| AP1–AP5 | Validate / Discover json·manifest·bad·reserved·dedupe | `internal/pkg/aitplugin` tests |
| AP6 | 分层无违规 import | 包边界 + 编译 |
| AP8 | plugins 根散落文件不发现 | `TestDiscover_ScatterFileIgnored` |
| AP9 | 零插件根帮助仍可用 + Try（含 make install） | `TestWriteRootHelp_NoPlugins` |
| AP10 | 有 json 无二进制不注册 | `TestDiscover_JSONWithoutBinarySkipped` |
| AP11 | 四工具 `ait-plugin-manifest` 早于默认 | `TestCLI_PluginManifest`（aitssh/aiimg/ailog/aihost） |
| AP12 | Discover `sync.Once`；取消 ctx 不污染缓存 | `TestDiscover_OnceCached`、`TestDiscover_IgnoresCancelledContext` |
| AP13 | `toolname.AIT == "ait"` | `TestToolnameAIT` |
| AP14 | InstallDirs 解析后去重 | `TestUniqueInstallDirs_DedupesResolved` |
| AP15 | PATH fill / manifest-cmd 校验 name·binary 身份 | `TestDiscover_PATHFill_RejectsNameMismatch`、`TestDiscover_ManifestFallback_RejectsBinaryMismatch` |

### PL* 明细（全仓 PAL / osport / appinit）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| PL1 | 当前 GOOS 的选择文件生效；Set 字段与能力矩阵一致 | `TestAppinit_SelectedSetMatchesMatrix` |
| PL2 | 门面不 import `osport/os/*`、`osport/backends`、appinit | `TestFacades_ImportBoundaries` |
| PL3 | `MustInit` Once；8 个 main 调用 | `TestAppinit_MustInitIdempotent`、`TestAppinit_MainsCallMustInit` |
| PL4–PL6 | UseBackend 注入 / unbound / nil→领域哨兵 | `TestUseBackend_NilIsUnsupported`、`TestList_UnboundBackend` |
| PL7 | 已迁门面无否定式 OS tag 实装（Login OS 文件已删） | hostlogin 无 `list_linux.go` 等 |
| PL8 | 远端 guest 包不在 osport | `TestOsport_NoRemoteGuestPackages` |
| PL9 | `ErrListUnsupported` 短路 + CLI 专用 Try | `TestListWith_ErrListUnsupportedShortCircuits`、`TestCLI_UsersListUnsupportedHint` |
| PL10 | osport 根不 import 产品包；keepalive 不 import appinit | `TestOsport_ImportBoundaries`、`TestKeepalive_RunNoAppinitImport` |
| PL11 | Windows 矩阵与文档一致；AH60/KP5 Windows 退役已标注 | 文档 + Skip 测例 |
| PL12 | Linux/Darwin 既有 HU/AH/LG/KP/P/K/AG 全绿 | `make test` |
| PL13 | osport 与 appinit 内无否定式 GOOS build tag | `TestOsport_NoNegativeGOOSTags` |
| PL14 | 叶子按优先级选择 | `TestLeaf_PriorityWins` |
| PL15 | Unix 共享目录存在 | `TestOsportUnix_NoDuplicateInOSDirs` |

## 验收勾选（PR / Agent 交付）

- [ ] `make fmt && make vet && make test && make build && make test-cross && make check-generate`
- [ ] `make vet-ui-disk && make test-ui-disk && make build-ui-disk && make test-cross-ui-disk`
- [ ] PL1–PL15：osport / appinit / 能力矩阵（见 **PL\***；AH60 / KP5 Windows 部分已退役）
- [ ] KP1–KP8：`aitkeep` ping、资源动作、重启预算、单实例、硬帽、CLI、官方插件 `keep`（见 **KP\***）
- [ ] MS1–MS23：in-repo testenv-mock SSH+HTTP 成功与错误路径 + CI 全量 mock e2e（见 **MS\*** 明细；`docs/architecture/testenv-mock.md`）
- [ ] AT* / AP*：`ait` toolbox REPL + 插件发现（见 **AT\*** / **AP\*** 明细；含 **AT30a–f** Tab 首词补全、**AT31–AT48** install/update/upgrade；**OA9–OA10**）
- [ ] AH1–AH100：`aihost` 主机监控（见 **AH\*** 明细；含 **AH64–AH81** `net --conn`、**AH82–AH100** `info`）
- [ ] HU1–HU20：`aithost users` / `hostlogin`（见 **HU\*** 明细；含 `--clear`）
- [ ] OA1–OA17：Ops AI Agent 正向（见 **OA\***）；OA14 替代原 R15
- [ ] OA20–OA25：aitssh 去 AI 负向（`aitssh ai` / `!!` AI / `!ait ai` 移除）
- [ ] EX1–EX3：config 包实验门禁 SSOT；EX4+ 见 **EX\***；agentcore 边界（EX8/AC-V4）
- [ ] R16 未回退（Save 无根级 `deepseek`；`TestSaveYAML_NoRootDeepseek` 等通过）
- [ ] R17 未回退（`aitssh models` unknown；`TestTopLevelModelsRemoved`；`models_dir`/`OLLAMA_MODELS` 测试通过）
- [ ] RO-1…RO-2：`ai ask`/`ai agent` unknown + Try `ait agent`；无 `aichat` / `agentcore.RunOnce`
- [ ] R18a–b / R18c–f / R19 / RA*：**已删除**；由 RO-1 / OA20–OA22 覆盖负向
- [ ] AG-1：Loop 仅经 `ait agent`（`TestExecuteWriters_AgentRoutesLoop`）；裸 `ait` 进 shell（AT1）
- [ ] AT49 / AT57：`ait agent`→Loop；顶层自由文本/`--plain`→errhint
- [ ] AG-2：只读自动放行（`TestPolicy_ReadAutoRun`）
- [ ] AG-3：低危写需确认（`TestPolicy_WriteConfirm`）
- [ ] AG-4：高危始终确认（`TestPolicy_HighAlwaysConfirm`）
- [ ] AG-5：toolbox 只读 Read（`TestToolbox_ReadAutoRun`）
- [ ] AG-6：step limit 事件（`TestLoop_StepLimitEvent`）
- [ ] AG-7：链式命令按最严 segment 判级（`TestClassify_ChainedDestructiveNotRead`、`TestClassify_ChainedWriteNotRead`、`TestClassify_ChainedReadStaysRead`）
- [ ] AG-8：写重定向不 Read；benign 重定向仍 Read（`TestClassify_RedirectNotRead`、`TestClassify_BenignRedirectStaysRead`、`TestHasUnsafeReadMeta`）
- [ ] AG-9：替换/后台化不 Read；Interactive 优先（`TestClassify_SubstitutionNotRead`、`TestClassify_ChainedInteractiveWins`）
- [ ] AG-10：引号语义与 segment 上限（`TestSplitSegments_*`、`TestClassify_QuotedMetaStaysRead`、`TestClassify_QuotedDestructiveEscalates`）
- [ ] AG-11：管道进 shell 为 High（`TestClassify_PipeToShellHigh`）
- [ ] AG-12：命令超时 + TTY 让出 + `ai.agent.command_timeout`（`TestRunBoundedCapture_*`、`TestWithTTYHandoff_*`、`TestWithLocalChildTTY_*`、`TestWithAbsorbedInterrupt_*`、`TestAgentCommandTimeout_*`、`TestAgentConfigNormalize_CommandTimeout`、`TestSetGetKey_AgentCommandTimeout`、`TestValidate_BadAgentCommandTimeout`）
- [ ] AG-13：continue 提示不挂起、不递归；TTY 提示符可见（`TestWaitContinueOrExit_*`、`TestParseContinueChoice`、`TestRunAgentTurn_ContinueIsIterative`、`TestLoopPrompt_ScopeAndHost`）
- [ ] AC-V4-1 / AC-V4-6：agentcore 边界 + 无 aimode（`TestAgentcore_NoProductImports`、`TestRepo_NoAimodeImport`）
- [ ] Confirm/Classify 回归：`TestConfirm_ReadAutoApproves`、`TestClassify_Read`、`TestClassify_Low`、`TestClassify_HighPatterns`、`TestConfirm_HighRiskIgnoresSession`
- [ ] D1–D19：登录连接去重与已有连接更新（见 **D* 明细**）
- [ ] E1–E5：会话四元组唯一键 username+host+port+alias（见 **E* 明细**）
- [ ] S1–S18：`aitssh session` flag CLI（见 **S* 明细**）
- [ ] B1–B7：session 列表 `#` 与 load 交互（见 **B* 明细**）
- [ ] H0a–H0d：errhint 基础设施（见 **H0**）
- [ ] H1a–H1e：session hint + `#`/`-v`（见 **H1**、**B\***）
- [ ] H2a–H2d：login/get/put argv hint（见 **H2**）
- [ ] H3a–H3d：AI/config/ollama hint（见 **H3**；H3a 已删，负向 RO-1）
- [ ] H4a–H4d：REPL/meta/Agent hint（见 **H4**）
- [ ] K1–K9：REPL 行编辑与历史（见 **K\***）
- [ ] K10–K22：history 命令、Ctrl+R、持久化（见 **K\*** 明细 K10–K22）
- [ ] K23–K24：raw-TTY 输出 CRLF（Agent Loop / shell `load` picker；见 **K\*** 明细 K23–K24）
- [ ] P1–P6：AppRoot / AIT_HOME 单目录（见 **P\***）
- [ ] G1–G16：`aitssh config init` / `view` / `edit` / `validate`（见 **G\***）
- [ ] Z1–Z10：链式 ZMODEM `!ait get/put`（见 **Z\*** 明细）
- [ ] F1–F4：ZMODEM teardown 尾部 drain / strip（见 **F\*** 明细）
- [ ] X1–X8：`aitssh shell` bin 扩展与 PATH 回退（见 **X\*** 明细）
- [ ] Y1–Y10：`aitssh shell` 内置 `ll`（仅 shell 模式；见 **Y\*** 明细）
- [ ] T1–T12：统一 get/put 路由 + lrzsz 安装 + ZMODEM 握手修复（见 **T\*** 明细）
- [ ] TR1–TR9：get/put 相对 remote cwd 解析 + 默认目标 basename（见 **TR\*** 明细）
- [ ] U26–U29：传输进度行内更新（见 **U26–U29** 明细）
- [ ] U30–U32：链式 ZMODEM 增量进度（见 **U30–U32** 明细）
- [ ] W1–W16：远程提示符 cwd + Git + 目录显示模式 + nested ssh + login stdout flush（见 **W\*** 明细）；触及 prompt/session/login/load/config/链式拨号时 R1/R2/W4/W5/W6 未回退
- [ ] W15：`finishRemoteSetup` 缓冲 prompt 刷 stdout、stdin 无 `\r`（`TestFinishRemoteSetup_EmitsBufferedPromptStdout`、`TestFinishRemoteSetupShowsPromptOnceWhenPaused`）
- [ ] W16：refresh 首条 prompt 可达 stdout、emit 失败回退（`TestFinishRemoteSetup_RefreshPromptReachStdout`、`TestFinishRemoteSetup_EmitFailFallsBackRefresh`）
- [ ] NP1–NP4：嵌套 idle poll / MOTD fallback / ANSI ready / native-mode chain（见 **NP\*** 明细）
- [ ] PJ1–PJ2：ProxyJump keep-alive + hop `ssh -G` Resolve（见 **PJ\*** 明细）
- [ ] P11：meta 结束不回退原生提示符（`TestEmitMetaPromptStdout_NoNativeFallbackWhenPromptShown`、`TestFinishMetaInteraction_PaintsAITWhenManaged`）
- [ ] TM9a–d：connect `--tmux` setup 无泄漏、pre-attach 时序与过滤（见 **TM\*** 明细）
- [ ] TM10a–d：`TmuxEnabled` 跟随 CLI、tmux 失败多行 Try（`TestLoginWithoutTmuxClearsTmuxEnabled`、`TestLoginWithTmuxSetsTmuxEnabled`、`TestWrapTmuxAttachExitErr_Format`、`TestBuildSessionForLogin_TmuxFollowsCLI`）
- [ ] TM11a–d：登录提示符 CRLF（`TestHandleRemoteOutput_InteractiveStdoutCRLF`、`TestStripSetupLeakStdout_*`、`TestCopyOutDropsDuplicatePromptAfterShown`）；W4/W15/K23 不回退
- [ ] TM12a–c：`login` 错误不吞 errhint（`TestLoginRun_PreservesTmuxAttachErrHint`、`TestLoginExitCode_WrappedSSHExit`、`TestLoginRun_ErrHintReachableCLI`）
- [ ] TM13a–c：`--tmux` pre-attach `send-keys -l` 单引号引号、`$(…)` 字面传递（`TestBuildSendKeysLiteralCmd_PreservesDollarLiterals`、`TestTmuxPreAttachSetup_CommandGolden`）；非 tmux `login` stdin inject 不变
- [ ] TM14a–d：`send-keys` pre-attach + 清屏；新建 `--tmux` 失败删 phantom 行（`TestTmuxPreAttachSetup_ClearPaneGolden`、`TestCleanupOnTmuxFailure_NewRowDeletes`、`TestDeleteLoginSession_RemovesRow`）
- [ ] V1–V14：传输收尾 / 可取消 / ZEOF / ZFIN resync / send put 100% 收尾（见 **V\*** 明细）；T1–T12 / U26–U32 / Z1–Z10 / F1–F4 / R10–R11 / H2 / K23–K24 未回退
- [ ] N1–N10：SSH 会话内 login/load/switch 链式切换 + auto-persist（见 **N\*** 明细）；R4/H4a/D1 未回退
- [ ] E1–E12：Eino AI 重构（见 **E\*** 明细）；`TestGoMod_NoGoOpenAI` 通过
- [ ] M1：`go install` 无外部 xiwh/zmodem（见 **M\*** 明细）
- [ ] 相关自动化测试未删除或弱化

手动烟雾（涉及 AI/config 时）：`timeout 5 ./bin/ait agent model list`、`timeout 5 ./bin/ait agent --help`、`timeout 5 ./bin/ait agent ask ping`（unknown + Try）、`./bin/aitssh config view`、`./bin/aitssh config validate && echo OK`、`./bin/aitssh config --help | grep -E 'view|edit|validate'`。

手动烟雾（多行 Hint，H*）：

```bash
./bin/aitssh session --load 621b71ac    # H1a：多行 Try
./bin/aitssh session                    # H1c：无 flag → Try
./bin/aitssh --save                   # H2a：destination required → Try
./bin/aitssh                          # LC8：无参 → root help（非 Try）
./bin/aitssh config get bad.key         # H3b：unknown config key → Try
./bin/ait agent ask ping                      # RO-1：unknown + Try ait agent
```

手动烟雾（REPL 快捷键，K*）：

```bash
./bin/aitssh shell   # list → Up/Down；Ctrl+A/E；Left 编辑
./bin/ait agent      # Agent Loop；确认后 Up 不应出现 y/n
./bin/ait            # toolbox shell（ait>）
```

手动烟雾（history / Ctrl+R，K10–K22）：

```bash
./bin/aitssh shell
# list → history → history 2 → history -d 1 → history -c
# Ctrl+R 搜 list；Ctrl+G 取消；双按 Ctrl+R 更旧匹配
# exit 再进 shell → Up 可见（K14 持久化）
./bin/ait agent
# run echo hi → 确认 y → history 不含 y（K20）
# Ctrl+R 搜 run；clear 后 history 仍有输入行（K19）
./bin/ait
# history         # toolbox shell 输入历史（ait_repl_history）
```

手动烟雾（raw-TTY CRLF，K23–K24）：

```bash
./bin/aitssh shell
# load            # K24：编号列表 + Select session 提示每行起于列 0
# exit
./bin/ait agent
# history         # Agent Loop；每条 entry 起于列 0
```

手动烟雾（负向 aitssh 去 AI，OA20–OA22）：

```bash
./bin/aitssh ai                      # OA20：unknown
# SSH 内：!!ls 应进远端；!ait ai → unknown + Try   # OA21/OA22
```

手动烟雾（Agent Loop，AG*）：

```bash
# 本机
./bin/ait                    # AT1：进 ait> shell（非 Loop）
./bin/ait agent             # AG-1 / AT49：进 Loop
# 自然语言：列出文件          # AG-2：ls 自动执行无确认
# 自然语言：查看进程          # AG-2
run cp a b                  # AG-3：写命令仍需确认
run rm -rf /tmp/test        # AG-4：高危仍每次确认
# AiT Agent>                # AG-13：进 Loop 即见提示符（TTY / --plain 均有）
# 自然语言：ls 后删除临时文件  # AG-7：`ls; rm -rf /tmp/x` 仍确认
# 自然语言：把配置备份到文件    # AG-8：`cat a > b` 需确认
# 自然语言：安装脚本一键执行    # AG-11：`curl … | bash` 每次确认
# 长命令（如 ping）执行中 Ctrl+C # AG-12：终止命令，Loop 不退出
# step limit 后回车            # AG-13：立即响应，不挂起

# 远程
./bin/ait agent connect user@host  # OA5：远程 Loop（AG-12：远程超时兜底，Ctrl+C 走远端）
```

手动烟雾（远程提示符，W*）：

```bash
# 默认 short（末级目录名）
aitssh user@host          # W15：连接后直接见 AiT user@host:…> ，无需 Enter
./bin/aitssh config get session.remote_prompt.path

aitssh config set session.remote_prompt.path absolute
aitssh session --load <id>      # W10：与 connect 相同 absolute 表现

# 链式（-J 或 !ait chain 传输）
aitssh -J jump user@final # 提示符 user@final:…
!ait chain on && !ait get …  # T* 仍绿；提示符不变

# local → remote（沿用 connect 时 PS1）
!ait local && !ait remote

# nested manual ssh（W11–W14）
aitssh root@proxy
ssh root@final -p2222         # W11：final 上 AiT 提示符；W14：!ait chain → on
```

对比：`aitssh -J proxy,final` 应直接在内层出现 AiT 提示符（无 proxy 提示符阶段）。

手动烟雾（connect `--tmux` / 提示符 CRLF，TM9–TM13）：

```bash
aitssh devhost
# TM11/W15：单行 AiT user@host:path> 起于列 0，无阶梯重复；无需 Enter
exit
aitssh devhost
exit
aitssh devhost --tmux
# TM13/TM9：成功进入 tmux；setup 无泄漏；提示符起于列 0
# TM12：若失败 stderr 多行 Try（tmux pane setup / attach failed），非静默
# TM10：先非 tmux 再 --tmux 可切换；省略 --tmux 重登清除 tmux_enabled（TM10a）
```

手动烟雾（链式 ZMODEM，Z*）：

```bash
# 需 nested SSH + active shell 安装 lrzsz（apt/brew install lrzsz）
aitssh devhost
ssh root@internal-host
echo remote > test
!ait get ./test ./test.local    # Z6/Z7/U26/U30/F4：handshake inline → copying… N%（单行刷新）→ done；stdout 无协议乱码
!ait put ./large ./large        # U27/U31/U32：大文件 put 同 SFTP 行内进度
!ait put ./test.local ./test
cat test                        # 仅含 remote，无 sz/rz 命令行
# 无 lrzsz 时：!ait get … → errhint 含 install lrzsz  # Z3
```

手动烟雾（传输收尾 / Ctrl+C，V*）：

```bash
# 直连 SFTP（会话内）
aitssh user@host
!ait get /remote/big.bin ./big.bin   # V6：100% → closing… → done

# 链式 ZMODEM（需 lrzsz）
ssh internal
!ait get /remote/big.bin ./big.bin   # V1/V5/V10：100% → finishing… → done（数秒内；嵌套 SSH 链式同）

# Ctrl+C（copying… 或 finishing…/closing…）
# 会话内：数秒内 cancelled，回到 AiT 提示符  # V7
# 独立：aitssh get … 传输中 Ctrl+C → 非 0  # V9
```

手动烟雾（SSH 会话内 login/load/switch，N*）：

```bash
# 需真实 SSH hostA/hostB
aitssh hostA                    # 无 --save
# 在 hostA：
!ait user@hostB            # N2：auto-persist + 切 hostB
!ait session --list              # N5
!ait session --switch hostA      # N4：回 hostA
!ait load <alias>                # N3
!ait suspend                     # N9：ephemeral 亦 auto-persist
```

自动化映射（AI）：OA* → `TestOpsAI_*` / `TestAissh_*` / connect 测例；AG* / AC-V4* / RO* → `internal/pkg/agentcore/*_test.go`；R15 → OA14。SSH / transfer / session / shell 映射见各 **字母前缀明细** 表。

## 新功能

- 须附专项验收项（如 A1–A19）并在 PR 中说明
- 用户可见行为变更须同步 [`../guide/aissh.md`](../guide/aissh.md) 或 [`../guide/ait.md`](../guide/ait.md)（按工具）
- package 分层/注册约定变更须同步 [`../architecture/aissh.md`](../architecture/aissh.md) / [`../architecture/ait.md`](../architecture/ait.md) 与 [`cli.md`](cli.md)
- CLI 新命令遵守 [`cli.md`](cli.md)

### 验收清单维护（新功能实现时强制）

**每当有新功能合入**，须在同一 PR / 交付中完成下列项；**后续任意改动**的回归仍须验证这些项（不得删除或弱化对应用例，除非经显式废弃并更新本规则与文档）。

| 步骤 | 要求 |
|------|------|
| 1. 定义专项 ID | 为本功能分配带前缀的验收 ID（如清屏 **A1–A12**、UTF-8 **U1–U10**、常量 **C1–C6**）；写入方案/PR 的验收表（行为 \| 自动化测试 \| 手动烟雾）。 |
| 2. 实现测试 | 每个 ID **至少一条** `*_test.go` 用例；测试名与 ID 在 PR 中可对照；禁止仅手测、零自动化的用户可见行为。 |
| 3. 纳入交付勾选 | PR / Agent 交付清单须列出本功能全部 ID；`make test` 须覆盖这些测试。 |
| 4. 纳入后续回归 | 合入后 ID 与测试并入**永久回归集**：此后每次 `make test`、合并前门禁及交付勾选均须仍通过；与 **OA\***、**AG\***、**AC-V4\***、**R1–R14** 同等。 |
| 5. 文档与 help | 用户可见行为同步 `docs/guide/aissh.md` / `docs/guide/ait.md`（按工具）；CLI 同步 `internal/pkg/helpdoc` 与各命令 `help.go`。 |

**示例（已登记专项，后续 PR 须继续验证）**

| 前缀 | 能力 | 代表性测试 |
|------|------|------------|
| U* | 本地 REPL UTF-8 输入 | `TestReadLineRawUTF8Chinese`、`TestReadLineRawBackspaceUTF8` |
| C* | internal 字符串常量化（语义不变） | `TestLoginHelpMatchesLegacyGolden`、`TestSaveYAML_NoRootDeepseek`、`TestHints_ConfigSetAPIKeyCmd`、`TestHints_NotConfiguredTryLines`、`TestConstants_TableHeaderGolden`；`internal/pkg/ai/agent/*_test.go`、`client/router_test.go` 仍过；**C17–C22**（`internal/pkg`）、**C23–C28**（`internal/ssh`）见上表 |
| A* | `aitssh shell` 清屏（`clear` / Ctrl+L） | `TestClearScreen`、`TestExecuteLineClear`、`TestReadLineRawCtrlLRedrawsLine` |
| L* | login 可选保存（`--save` / `--alias` 隐含保存） | `TestShouldPersistLogin`、`TestPersistLoginSessionSaveOnly`、`TestPersistLoginSessionAliasOnly`、`TestParseSave`、`TestLoginHelpMatchesLegacyGolden` |
| D* | login 连接键 dedupe 与 TTL（username+host+port+alias） | `TestResolvePersistSessionID_*`、`TestFindSessionByKey_*`、`TestMigrate_DedupeConnectionKeyKeepsNewest`、`TestPersistLoginSession_ExtendsAuthExpiry` |
| E* | 同主机多 alias 独立会话行 | `TestResolvePersistSessionID_SeparateAliasesSameHost`、`TestResolvePersistSessionID_SaveAndAliasSeparateRows`、`TestFindSessionByKey_DifferentAliasSameConnection`、`TestPlanLoginPersistence_NoFlagSkipsAliasedOnly` |
| S* | `aitssh session` 统一 flag | `TestTopLevelListLoadSuspendRemoved`、`TestSessionCmd_*`、`TestExecuteLineList`、`TestWriteSessionHelpSections` |
| B* | session 列表 `#` / load 交互 / `-v` FULL_ID | `TestSessionCmd_ListNumberColumn`、`TestSessionCmd_LoadPickNonTTY`、`TestPickSession_SelectByNumber`、`TestListVerbose_IncludesFullID` |
| H* | 多行 Hint（`errhint.WithTry` + `Print`） | `TestWithTry_PreservesIs`、`TestDestinationRequiredErr_Format`、`TestUnknownConfigKeyErr_Format`、`TestSessionCmd_NoActionFails`、`TestExecute_LoginUnknown`、`TestExecuteBlockedAI` |
| K* | REPL 行编辑与 history | `TestReadLine_HistoryUpDown`、`TestHistoryCommand_List`、`TestReadLine_CtrlRSearch`、`TestExecuteLineHistory_Shell` |
| K23–K24 | raw-TTY 输出 CRLF（Agent Loop / shell `load` picker） | `TestExecuteLineLoad_PickerCRLF`、`TestCRLFWriter_IdempotentOnCRLF`、`TestCRLFWriter_KeepsLoneCR`、`TestCRLFWriter_IdempotentAcrossWrites` |
| P* | AppRoot / AIT_HOME 单目录 | `TestAppRoot_AITHomeOverride`、`TestConfigDir_EqualsDataDir`、`TestConfigLoad_MigratesLegacyConfig` |
| G* | `aitssh config init/view/edit/validate` | `TestConfigEnsureFile_Creates`、`TestConfigInitCmd`、`TestConfigViewCmd`、`TestConfigEditCmd`、`TestConfigValidateCmd_*`、`TestValidate_*`、`TestOpenEditor_Unix` |
| OA* | Ops AI Agent（`ait agent`；正向 OA1–OA17；负向 OA20–OA25） | `TestOpsAI_*`、`TestAissh_AISubtreeRemoved`、`TestMetaScanner_BangBangForwardsPTY`、… |
| EX* | AI 实验门禁（EX1–EX3 config；EX4+；EX5–EX6/11–12 删） | `TestAIExperimental_*`、`TestOpsAI_ExperimentalDisabled`、`TestAgentcore_NoProductImports` |
| LG* | `ailog` CLI 查看/搜索系统日志 | `TestWriteRootHelp`、`TestCLI_BuiltinFileSearch`、`TestCLI_SearchRequiresKeyword`、`TestCLI_Sources`、`TestCLI_FollowExpr`、`TestCLI_SearchExprOnly` |
| AH* | `aihost` 主机监控 CLI / top 仪表盘（含 **AH64–AH81** `net --conn`、**AH82–AH100** `info`） | `TestWriteRootHelp`、`TestCLI_Snapshot`、`TestCLI_Proc`、`TestCLI_NetConn`、`TestCLI_Info`、… |
| HU* | `aithost users` / `hostlogin`（session/login/failed + `--clear`） | `TestCLI_UsersHelp`、`TestCLI_UsersClear*`、`TestClearWith_*`、`TestClassify_ToolboxRead`、`TestGuide_UsersPrivilege`、… |
| AT* / AP* | `ait` toolbox REPL + 插件发现 + install/update/upgrade | `TestExecuteWriters_*`、`TestExecuteLine_*`、`TestWithAbsorbedInterrupt_*`、`TestDiscover_*`、`TestWriteManifest_Builtin`、`TestCompleteFirstToken_*`、`TestReadLine_NilCompleterInsertsTab`、`TestPlan*`、`TestExecute_*`（aitrelease）、`TestExecuteLine_Install*`、`TestWriteManageHelp_*`、`TestOfficialPluginNames_ManifestsAligned` |
| MS* | in-repo testenv-mock（SSH+SFTP / OpenAI / Ollama / Nominatim）+ CI `test-e2e-mock` | `TestSSH_*`、`TestDial_*`、`TestGetPut_MockRoundtrip`、`TestReverse_Mock*`、`TestFetchTags_Mock*`、`TestAssist_MockHTTP_*`、`TestHTTP_*`、`TestSSH_InteractiveEcho`；pytest `test_mock_ssh.py` / `test_mock_http.py` / `test_connect_flags.py` / `@ssh` against mock |
| PG* | `internal/pkg/pager` less-like 分页 | `TestPage_Passthrough`、`TestViewport_Scroll`、`TestViewport_Search` |
| FB* | `ailog` 无外部工具时 builtin 兜底 | `TestResolver_BuiltinNoLookPath`、`TestFileSource_Builtin`、`TestBuildJournalctlArgs` |
| BI* | `internal/pkg/buildinfo` 三工具 version 共用 | `TestFormat_LdflagsWin`、`TestShort_DevFallback` |
| KP* | `aitkeep` 常驻与资源限制 | `TestPing_PongAndNotFound`、`TestDecide_MemoryDoesNotThrottle`、`TestWatch_BudgetAndStableReset`、`TestReconcile_StaleGenerationKeepsRunning`、`TestCLI_Manifest` |
| WT* | `aitui` 本机 UI 入口 | `TestValidateListen_LoopbackOnly`、`TestGuard_HostAndOrigin`、`TestRun_JSONContentType`、`TestRegisterAll_DiscoveredPlugins`、`TestCLI_HelpExamplesFooter`、`TestRun_PassesArgsAndStdin`、`TestCLI_ServeSIGTERM`、`TestDirBeside_ResolvesPluginSymlink` |
| CD* | `aitcoder` 本机编码与格式化 | `TestCLI_HelpExamplesFooter`、`TestCLI_Manifest`、`TestCLI_Base64RoundTrip`、`TestCLI_Base2RoundTrip`、`TestCLI_Base8RoundTrip`、`TestCLI_AliasMatchesPrimary`、`TestCLI_Base16RoundTrip`、`TestCLI_Base32RoundTrip`、`TestCLI_Base64URLRoundTrip`、`TestCLI_JSONPrettyAndMinify`、`TestCLI_YAMLFormat`、`TestCLI_InvalidInput`、`TestCLI_UnknownNestedCommand`、`TestCLI_TTYRejectsMissingArg`、`TestCLI_PipeStdin`、`TestOfficialPluginNames_ManifestsAligned` |
| AG* | Agent Loop / agentcore（替代 A20–A22；含 AG-7…13 安全门） | `TestExecuteWriters_AgentRoutesLoop`、`TestPolicy_*`、`TestClassify_Chained*`、`TestRunBoundedCapture_*`、`TestWaitContinueOrExit_*`、`TestSetGetKey_AgentCommandTimeout` |
| AT49 / AT57 | `ait agent`→Loop；顶层自由文本/`--plain`→errhint | `TestExecuteWriters_AgentRoutesLoop`、`TestRoute_UnknownFirstToken`、`TestExecuteWriters_FreeFormUnknown` |
| AC-V4* | v4 边界（无 aimode；agentcore 无产品 import） | `TestRepo_NoAimodeImport`、`TestAgentcore_NoProductImports` |
| agentcore risk/approve | Classify / Confirm（AG-2…11 支撑） | `TestClassify_Read`、`TestClassify_GitRead`、`TestClassify_GitWrite`、`TestClassify_ChainedDestructiveNotRead`、`TestClassify_PipeToShellHigh`、`TestConfirm_ReadAutoApproves`、`TestClassify_Low` |
| W* | 远程提示符 cwd + Git + 目录显示模式 + nested ssh + login stdout flush | `TestRemoteFormat_WithAndWithoutBranch`、`TestFinishRemoteSetup_RefreshOnly`、`TestFinishRemoteSetup_EmitsBufferedPromptStdout`、`TestFinishRemoteSetup_RefreshPromptReachStdout`、`TestRemotePromptInitialCommands_LoginLoadSamePath`、`TestForwardStdin_SSHTriggersNestedPrompt`、`TestParseSSHCommandLine_PortAndUserHost`、`TestSingleHopPromptIdentityEqualsDial` |
| NP* | 嵌套 SSH idle poll / MOTD fallback / ANSI / native-mode chain | `TestNestedPrompt_QuietIdleInjectsWithoutExtraChunk`、`TestNestedPrompt_ANSIZshPromptReady`、`TestNestedPrompt_MOTDTimeoutFallback`、`TestNestedPrompt_NativeModeChainWithoutPS1` |
| PJ* | ProxyJump keep-alive + hop Resolve | `TestDialProxyJumpChain_KeepsJumpAlive`、`TestResolve_ProxyJumpHostAlias`、`TestDialChain_JumpUsesResolvedHostPort` |
| P11 | meta 结束 `emitMetaPromptStdout` 不回退原生提示符 | `TestEmitMetaPromptStdout_NoNativeFallbackWhenPromptShown`、`TestFinishMetaInteraction_PaintsAITWhenManaged` |
| TM9* | connect `--tmux` setup 抑制与 pre-attach 时序 | `TestRunInteractive_TmuxAttachBurstSuppressed`、`TestHandleRemoteOutput_TmuxLateSetupLeakFiltered`、`TestSetupOutputFilter_CRLines`、`TestBuildSendKeysLiteralCmd_Golden`、`TestPartitionInitialCommands` |
| TM10* | `--tmux` 模式跟随 CLI + attach/pre-attach errhint | `TestLoginWithoutTmuxClearsTmuxEnabled`、`TestLoginWithTmuxSetsTmuxEnabled`、`TestWrapTmuxAttachExitErr_Format`、`TestWrapTmuxPreAttachErr_Format`、`TestBuildSessionForLogin_TmuxFollowsCLI` |
| TM11* | 登录提示符 raw-TTY CRLF（`interactiveOut` + `stripSetupLeakStdout`） | `TestHandleRemoteOutput_InteractiveStdoutCRLF`、`TestStripSetupLeakStdout_PreservesCRLF`、`TestCRLFWriter_IdempotentOnCRLF`、`TestCopyOutDropsDuplicatePromptAfterShown` |
| TM12* | `login` 不吞 errhint（`connect/run.go` 原样返回 err） | `TestLoginRun_PreservesTmuxAttachErrHint`、`TestLoginExitCode_WrappedSSHExit`、`TestLoginRun_ErrHintReachableCLI`、`TestWrapTmuxAttachExitErr_PreservesCause` |
| TM13* | pre-attach `send-keys -l` 单引号引号（`$(…)` 字面传递） | `TestBuildSendKeysLiteralCmd_PreservesDollarLiterals`、`TestShSingleQuote_EscapesEmbeddedSingleQuotes`、`TestTmuxPreAttachSetup_CommandGolden` |
| TM14* | `send-keys` pre-attach + phantom 行清理 | `TestTmuxPreAttachSetup_ClearPaneGolden`、`TestCleanupOnTmuxFailure_NewRowDeletes`、`TestDeleteLoginSession_RemovesRow`、`TestCleanupOnTmuxFailure_ExistingRowSuspends` |
| Z* | 链式 ZMODEM `!ait get/put`（lrzsz over PTY） | `TestZModemSession_ExclusiveIO`、`TestHandleTransferPTY_UsesZModem`、`TestBuildSzCmd_Heredoc` |
| F* | ZMODEM teardown 尾部 drain / strip | `TestDrainZModemTail_SuppressesStdout`、`TestZModemSession_StripProtocolNoise`、`TestHandleTransferPTY_PausesRemoteOut`、`TestHandleRemoteOutput_AfterZModemDrain` |
| X* | `aitssh shell` bin 扩展与 PATH 回退 | `TestExecuteLine_BuiltinWinsOverBin`、`TestResolveAppBin_Found`、`TestDispatchShellCommand_RunsBin`、`TestDispatchShellCommand_AitCLIBeforePATH`、`TestDispatchShellCommand_PATHFallback`、`TestDispatchShellCommand_PATHSkipsCLIError`、`TestBinDir_UnderAppRoot`、`TestResolveAppBin_RejectsUnsafeName`、`TestDispatchShellCommand_NotFoundHint` |
| Y* | `aitssh shell` 内置 `ll`（仅 shell 模式） | `TestShellLL_CurrentDir`、`TestShellLL_TargetPath`、`TestExecuteLine_LLWinsOverBin`、`TestDirlist_FormatMode`、`TestDirlist_SymlinkSuffix`、`TestShellLL_NotFoundHint`、`TestShellLL_TooManyArgs`、`TestAIMode_LLNotBuiltin`、`TestTopLevelLLUnknown` |
| T* | 统一 get/put 路由（直连 SFTP / 链式 ZMODEM / 握手修复） | `TestRoute_DirectUsesSFTPWhenLrzszPresent`、`TestRoute_ChainPrefersZModemWhenLrzszPresent`、`TestInjectZModem_NoSttyNoQuietWait`、`TestSession_WaitHandshakeTimeout`、`TestHandleTransfer_ZModemFallbackSFTP` |
| TR* | get/put 相对 remote cwd 解析 + 默认目标 basename | `TestJoinRemotePath_RelativeUnderCwd`、`TestResolveTransferArgs_SFTPRelativeRemote`、`TestNormalizeMetaTransferArgs_GetDefaultLocal`、`TestNormalizeMetaTransferArgs_GetDirTarget`、`TestParseTransfer_GetSinglePath`、`TestDefaultLocalPathForGet`、`TestWrapTransferWrongHop_SkipsSameHostAfterResolve`、`TestNormalizeMetaTransferArgs_PutDefaultRemote`、`TestNormalizeMetaTransferArgs_PutDirTarget`、`TestParseTransfer_PutSinglePath`、`TestDefaultRemotePathForPut`、`TestRemotePathWithDirDefault` |
| N* | SSH 会话内 connect/load/switch 链式切换 + auto-persist | `TestHandleMetaLine_ChainLogin`、`TestEnsureSessionPersisted_*`、`TestRunInteractive_ChainLoad`、`TestRunInteractive_ChainSwitch`、`TestParseMetaChainLine_*` |
| LC* | 去掉 `login` 子命令 / SSH 默认路由 | `TestExecuteWriters_*`、`TestExecuteLine_*`、`TestParseMetaChainLine_*` | 见 plan LC1–LC11 |
| V* | 传输收尾 / 可取消 / ZEOF / ZFIN / send put 100% | `TestSession_Wait_TeardownAfterDone`、`TestSession_Wait_TeardownTimeout`、`TestSession_Wait_TeardownAfterZFINWithPrefix`、`TestSession_Wait_TeardownChainTimeout`、`TestSession_Wait_SendTeardownAfterUpload`、`TestZModem_ResyncSkipsPrefix`、`TestZModemReceive_ZEOFOffsetMismatch`、`TestBlockBuffer_CloseLargeSlowReader`、`TestZModemTransfer_FinishingPhase`、`TestZModemTransfer_PutWaitAfterProgress100`、`TestPTYZModemErrHint_TeardownTimeout`、`TestTransferProgress_SFTPClosingPhase`、`TestProcessForwardStdin_TransferCtrlC`、`TestSession_Wait_ContextCancelAborts`、`TestCopyWithContext_CancelDuringBlockedRead` |
| EX* | AI 实验门禁（EX1–EX3 config；EX4+） | `TestAIExperimental_*`、`TestOpsAI_ExperimentalDisabled`、`TestAgentcore_NoProductImports` |
| OA* | Ops AI Agent（`ait agent`） | `TestOpsAI_*`、`TestAissh_AISubtreeRemoved`、`TestMetaScanner_BangBangForwardsPTY`、`TestExecute_AIMetaUnknownHint` |

### KP* 明细（`aitkeep` / 包 `keepalive`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| KP1 | `GET /ping` 为 `pong`，其它请求 404 | `TestPing_PongAndNotFound` |
| KP2 | CPU/字节率在采样周期内按比例暂停，暂停不计入 sustain；内存软限制不暂停；设备 `%util` 在本进程无 IO 时不杀 | `TestThrottlePause_FitsSample`、`TestDecide_ThrottleThenKill`、`TestDecide_MemoryDoesNotThrottle`、`TestDecide_IOUtilIgnoresIdleProcess` |
| KP3 | 非 0 退出会重启，0 不重启；预算与稳定重置；磁盘仍超限不重启；遍历触顶视为超限；退避睡眠可取消 | `TestWatch_AbnormalRestartsCleanExitDoesNot`、`TestWatch_BudgetAndStableReset`、`TestWatch_DiskStillOverDoesNotRestart`、`TestWatch_DiskPercentStillOverDoesNotRestart`、`TestDirUsage_BudgetIsOver`、`TestWatch_SleepHonorsCancel` |
| KP4 | 同一 AppRoot 第二次 `serve` 返回 `ErrAlreadyRunning`；管道名随 AppRoot 变化 | `TestAcquire_SecondFails`、`TestPipeName_DependsOnRoot` |
| KP5 | `cpu.max` 允许大于 1 核；`memory.max` / `io.max` 写入；**Windows Job Object 部分退役**（`TestCPURateFromCores_AboveMachine` Skip） | `TestWriteCPUMax_AboveOneCore`、`TestWriteCPUMax_FakeSysfs`、`TestWriteIOMax_AndMemoryMax` |
| KP6 | 无参 help；`serve` 取消后退出；未运行 `status` 为 `ErrDaemonDown`；运行中的 status 含采样；监听失败返回错误 | `TestCLI_NoArgsHelp`、`TestServe_CancelReturns`、`TestCLI_StatusDaemonDown`、`TestFormatStatusLine_Samples`、`TestServe_StatusSample`、`TestServe_BadListen` |
| KP7 | manifest 含 `"binary": "aitkeep"`；官方插件名含 `keep`；release stub 含 `aitkeep` 且可安装 | `TestCLI_Manifest`、`TestDiscover_OnceCached`、`TestPlanInstall_AllOfficial`、`TestWriteBundleTree_IncludesKeep`、`TestExecute_InstallKeep` |
| KP8 | `add`/`remove` 读写 yaml；非法名字 `ErrBadName`；调和不重启未变更 unit；过期代际不能把新 unit 写成 stopped | `TestCLI_AddRemove`、`TestUpsert_RoundTrip`、`TestReconcile_LeavesUnchanged`、`TestReconcile_StaleGenerationKeepsRunning` |

### WT* 明细（`aitui` / 包 `aiui`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| WT1 | 默认只监听回环 | `TestValidateListen_LoopbackOnly` |
| WT2 | `--listen` 非回环、主机名或缺少端口时拒绝启动 | `TestValidateListen_LoopbackOnly`、`TestCLI_ServeRejectsNonLoopback` |
| WT2b | 非回环 `Host` 的请求被拒绝；带端口的回环 Host 可通过 | `TestGuard_HostAndOrigin` |
| WT2c | `POST .../run` 非 JSON Content-Type 被拒绝；`application/json; charset=utf-8` 可通过 | `TestRun_JSONContentType` |
| WT2d | 非回环、`https` 或 `null` 的 `Origin` 被拒绝 | `TestGuard_HostAndOrigin` |
| WT2e | 启动日志打印的 URL 与实际 bind 地址一致 | `TestServe_PrintsBoundURL` |
| WT3 | 目录 API 只返回已注册能力；这一期只登记 `coder`，并展开为专用能力 | `TestAPI_ListAndUnknown`、`TestRegisterAll_DiscoveredPlugins` |
| WT4 | 未注册命令 ID 被拒绝 | `TestAPI_ListAndUnknown` |
| WT5 | `aitrun` 只允许 `coder` | `TestAllowed_CoderOnly`、`TestRun_RejectsUIAndMissing` |
| WT5b | `aitrun` 拒绝 `ui` 自身或未发现插件 | `TestRun_RejectsUIAndMissing` |
| WT5c | 已注册工具的 Kind 只能是 `external_ait`；重复 ID 注册失败 | `TestRegistry_RejectsDuplicateAndBadKind` |
| WT5d | `aitrun` 把页面参数和 stdin 传给 coder | `TestRun_PassesArgsAndStdin` |
| WT5e | 外部执行输出超过上限时被截断 | `TestRun_TruncatesOutput` |
| WT6 | JSON 请求体拒绝尾随内容；超过上限返回 413 | `TestRun_RejectsTrailingJSONAndLargeBody` |
| WT9 | 共用壳能列出 coder 操作，并用 JSON 提交一次运行。能力页路径是 `/tools/{tool}/{id}`。编码格式页路径可以是 `/tools/{tool}/{group}`。结果框和输入框自动换行。侧栏按 `Format` 与 `Encode / Decode` 分组，每项只显示格式名。目录失败、目录 JSON 无法解析、以及 Run 进行中再次提交，页面分别给出失败提示且只发出一次运行请求 | `TestUI_CatalogAndToolPage`、`TestAPI_ListAndUnknown`、`TestUI_PageFailurePaths`、`TestUI_CodecGroupPage` |
| WT10 | 发现 `coder` 后登记专用能力；不必改 HTTP 路由表。未发现 `coder` 时目录为空 | `TestRegisterAll_DiscoveredPlugins`、`TestRegisterAll_MissingCoder` |
| WT11 | `cmd/ui/main.go` 调用 `appinit.MustInit` | `TestAppinit_MainsCallMustInit` |
| WT12 | Agent `ExecToolbox` 仍拒绝 `ui`；`ClassifyToolbox("ui serve")` 不是 Read | `TestExecToolbox_RejectsUI`、`TestClassify_ToolboxRead` |
| WT13 | `aitui --help` 与 `aitui serve --help` 含 `Usage:`、`Examples:` 与 help 尾注 | `TestCLI_HelpExamplesFooter` |
| WT14 | 运行失败时只返回可读错误，不回显底层命令的 Try 说明或 plugin 失败原文。真实 `aitcoder` 的非法 Base64 也显示格式错误 | `TestRun_HidesCLIError`、`TestRun_EmptyInputMessage`、`TestRun_RealCoderInvalidBase64` |
| WT15 | 即使进程里已有 TTY runner，UI 捕获仍拿到 coder 输出 | `TestRun_CapturesDespiteTTYRunner`、`TestExecCaptured_IgnoresRunner` |
| WT16 | `serve` 收到 `SIGTERM` 后退出；HTTP 服务设置读写和空闲超时 | `TestCLI_ServeSIGTERM`、`TestHTTPServer_Timeouts` |
| WT17 | decode 执行失败不显示成输入不合法 | `TestRun_DecodeCrashIsNotInvalidInput` |
| WT18 | 截断落在多字节字符中间时，合法 UTF-8 仍按文本返回 | `TestWriter_TruncatesAndKeepsUTF8` |
| WT19 | 真实 `aitcoder` 经页面适配器完成一次 JSON format | `TestRun_RealCoderJSONFormat` |
| WT20 | 默认构建把页面资源打进二进制；`uidisk` 构建不嵌入，从解析后的可执行文件旁 `static/` 或 `--static-dir` 读取。缺文件时启动失败 | `TestUI_CatalogAndToolPage`、`TestDirBeside_ResolvesPluginSymlink`、`TestOpen_RejectsMissingAndEscapedNames` |
| WT21 | 默认 `aitui serve --help` 不含 `--static-dir`；`uidisk` 构建的帮助含 `--static-dir` | `TestCLI_HelpExamplesFooter` |

### CD* 明细（`aitcoder` / 包 `aicoder`）

| ID | 验收行为 | 自动化测试 |
|----|----------|------------|
| CD1 | `aitcoder --help` 与嵌套 `--help` 含 `Usage:`、`Examples:` 与 help 尾注；数据处理命令帮助含参数或管道/重定向说明。覆盖 `base2` / `bin` / `base8` / `oct` / `hex` / `base16` / `base32` / `base64` / `base64url` / `url` / `json` / `yaml`。`url encode --help` 含 `--keep-reserved` 与 `--form`；`url decode --help` 含 `--form` | `TestCLI_HelpExamplesFooter` |
| CD2 | manifest 含 `"binary": "aitcoder"`；官方插件名含 `coder` | `TestCLI_Manifest`、`TestOfficialPluginNames_ManifestsAligned` |
| CD3 | Base64 encode 后再 decode 得到原文 | `TestCLI_Base64RoundTrip` |
| CD4 | `base64 decode` 不追加换行 | `TestCLI_Base64RoundTrip` |
| CD5 | `json format` pretty；`--minify` 紧凑 | `TestCLI_JSONPrettyAndMinify` |
| CD6 | `yaml format` 重新编码并带末尾换行 | `TestCLI_YAMLFormat` |
| CD7 | 非法 Base2 / Base8 / Base16 / Base32 / Base64 / Base64url / URL / JSON / YAML 返回 errhint，不写半截结果。`base2` 拒绝缺位宽；`base8` 拒绝 `77` 与 `400`；`hex` / `base16` 拒绝不带 `0x` 前缀的内部空格；`base64url` 拒绝 `/`；`base32` 拒绝小写或缺 padding。`url decode` 拒绝 `%`、`%2`、`%GG`；`url encode --form --keep-reserved` 报错 | `TestCLI_InvalidInput` |
| CD8 | 无位置参数且 stdin 是 TTY 时拒绝；缺输入说明含 argument 与 pipe/redirect | `TestCLI_TTYRejectsMissingArg`、`TestRead_TTYRejects` |
| CD9 | 无位置参数且 stdin 为管道时读取 stdin | `TestCLI_PipeStdin`、`TestRead_PipeStdin` |
| CD10 | `internal/ui` 与 `internal/ait` 不导入 `internal/coder`；`internal/coder` 不导入产品包 | `TestUI_NoProductAppImports`、`TestAit_NoDirectAppImports`、`TestCoder_NoProductAppImports` |
| CD11 | Agent `ExecToolbox` 仍拒绝 `coder` | `TestExecToolbox_RejectsCoder` |
| CD12 | `cmd/coder/main.go` 调用 `appinit.MustInit` | `TestAppinit_MainsCallMustInit` |
| CD13 | `base16` / `base32` / `base64url` encode 后再 decode 得到原文 | `TestCLI_Base16RoundTrip`、`TestCLI_Base32RoundTrip`、`TestCLI_Base64URLRoundTrip` |
| CD14 | `base16 decode` / `base32 decode` / `base64url decode` 不追加换行 | `TestCLI_Base16RoundTrip`、`TestCLI_Base32RoundTrip`、`TestCLI_Base64URLRoundTrip` |
| CD15 | 新编码的未知嵌套命令 Try 指向当前命令，不引用 `base64 encode`。覆盖 `base2` / `bin` / `base8` / `oct` / `hex` / `url` | `TestCLI_UnknownNestedCommand` |
| CD16 | `base2` / `base8` encode 后再 decode 得到原文；`bin` / `oct` / `hex` 分别与对应主命令结果相同 | `TestCLI_Base2RoundTrip`、`TestCLI_Base8RoundTrip`、`TestCLI_AliasMatchesPrimary` |
| CD17 | `base2 decode` / `base8 decode` / `hex decode` 不追加换行 | `TestCLI_Base2RoundTrip`、`TestCLI_Base8RoundTrip`、`TestCLI_AliasMatchesPrimary` |
| CD18 | 默认同模式 URL 往返得到原文；默认 encode 把 `!'()*` 编成 `%XX` 且保留 `~`；`--keep-reserved` 保留 `://`、`/` 与 `[]`；`--keep-reserved` 后再默认 decode 得到原文；默认 decode 不把 `+` 还原成空格；`--form` 把空格变成 `+`、把 `~` 编成 `%7E`、保留 `*`、把 `=` 编成 `%3D`；`--form` 同模式往返得到原文；decode `--form` 把 `%2B` 还原成 `+`；decode 还原 `%2F` 与小写 `%3f`；decode 不去掉输入末尾换行；decode 不追加换行 | `TestCLI_URLRoundTrip`、`TestCLI_URLKeepReserved`、`TestCLI_URLForm` |
| CD19 | `base2` / `bin` decode 接受 `0b` 前缀；`base8` / `oct` decode 接受 `0o` 前缀；`base16` / `hex` decode 接受 `0x` 前缀，包括 `0xfa` 和空格分隔的 `0x68 0x65` | `TestCLI_PrefixedDecode` |

## 索引

- Go 版式与复用 → [`go.md`](go.md)
- CLI help 与包分层 → [`cli.md`](cli.md)
