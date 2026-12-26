# 项目约定

如何改这个仓库。用户可见行为见 [`docs/guide/`](../guide/)；实现见 [`docs/architecture/`](../architecture/)。

Go CLI 工具箱 **AiT**。二进制：`ait`、`aitssh`、`aitimg`、`aitlog`、`aithost`、`aitkeep`、`aitweb`、`aitcoder`。插件命令：`ssh`、`img`、`log`、`host`、`keep`、`web`、`coder`。模块：`github.com/os-artificer/AiT`。

## 命令

- `make build` → `bin/ait`、`bin/aitssh`、`bin/aitimg`、`bin/aitlog`、`bin/aithost`、`bin/aitkeep`、`bin/aitweb`、`bin/aitcoder`，以及 `bin/plugins/<cmd>/`（来自 `./cmd/<tool>`）
- `make test` / `make vet` / `make fmt` — Go 改动后运行
- 合并前门禁见 [`change-acceptance.md`](change-acceptance.md)

## 布局

- `cmd/ait`：极简 `main`（`appinit.MustInit` 后 `ait.Run`）
- `cmd/ssh`：极简 `main`（`appinit.MustInit` 后 `aissh.Run`；二进制 `aitssh`）
- `cmd/img`：极简 `main`（`appinit.MustInit` 后 `aiimg.Run`；二进制 `aitimg`）
- `cmd/log`：极简 `main`（`appinit.MustInit` 后 `ailog.Run`；二进制 `aitlog`）
- `cmd/host`：极简 `main`（`appinit.MustInit` 后 `aihost.Run`；二进制 `aithost`）
- `cmd/keep`：极简 `main`（`appinit.MustInit` 后 `keepalive.Run`；二进制 `aitkeep`）
- `cmd/web`：极简 `main`（`appinit.MustInit` 后 `aiweb.Run`；二进制 `aitweb`）
- `cmd/coder`：极简 `main`（`appinit.MustInit` 后 `aicoder.Run`；二进制 `aitcoder`）
- `internal/ait`：工具箱 REPL（Go 包 `ait`）；插件发现经 `internal/pkg/aitplugin`；交互式 Agent Loop 经 `internal/ait/agent`
- `internal/ssh`：应用入口（Go 包 `aissh`；**无 AI 子树**）
- `pkg/`：仅供外部导入的代码
- 产品文档：[`AGENTS.md`](../../AGENTS.md)、[`docs/README.md`](../README.md)、[`docs/architecture/overview.md`](../architecture/overview.md)、[`docs/guide/ait.md`](../guide/ait.md)、[`docs/architecture/ait.md`](../architecture/ait.md)、[`docs/guide/aissh.md`](../guide/aissh.md)、[`docs/architecture/aissh.md`](../architecture/aissh.md)

## 范围

- Go 生成/重构：遵循 [`go.md`](go.md)
- 新改 CLI 命令：遵循 [`cli.md`](cli.md)
- 合并门禁与回归：遵循 [`change-acceptance.md`](change-acceptance.md)
- 匹配现有风格（Go 用 tab，`.editorconfig`）
- 禁止 drive-by 重构；用户未要求时不新增 markdown
- 用户未要求时不提交
- 不编辑 `.git/`，不添加机密
- Git 提交格式见下文；不写 `Co-authored-by: Cursor` / `Made-with: Cursor`；每个 clone 运行一次 `make install-git-hooks` 以去掉归属 trailer 并强制消息格式
- **仓库内禁止个人基础设施**：代码、测试、文档、本目录规范不得写入真实个人主机名、FQDN、SSH 端口或 IP。使用虚构占位（`*.example.com`、Host 别名 `devhost`、端口 `2222`）。真实沙箱/E2E 主机只放在本机未跟踪配置或本地笔记中，不得进入 AiT 树。

## 提交消息

用户要求提交时，消息格式：

```text
<type>: <one short English sentence>.  issue: #<n>

- <what changed>
- <what changed>
```

- **类型：** 仅 `feat`、`fix`、`docs`、`refactor`、`test`、`chore`。
- **主题：** 类型后一句短英文，短句本身以句号结束，然后两个空格，再写 `issue: #` 加十进制编号。整行主题不得在 `#N` 之后再加句号。
- **Issue：** `#N` 必须是 [`os-artificer/AiT`](https://github.com/os-artificer/AiT) 上已有 issue；一条提交只写一个编号。open 与 closed 均可引用。用 `gh issue view N -R os-artificer/AiT` 确认该 issue 存在。
- **分支名：** 功能分支命名为 `<feature>-<n>`，例如 `aitweb-62`。`<feature>` 为功能名，`<n>` 为末尾十进制 issue 编号。自动写 commit message 时，从当前分支名提取 `#N`。分支名不符合该格式、或提取不到编号时，先问用户；不得自行编号、自行建 issue 或省略。
- **关联写法：** 主题行只用 `issue: #N`，不用 `Fixes` / `Closes` / `Resolves`。不得用 issue 评论代替主题行。
- **正文：** 一行或多行，以 `- `（短横线加空格）开头。
- **Merge** 提交（`Merge …`）除外。
- **禁止** Cursor 归属 trailer。
- GitHub 的 `#N` 自动链接只作用于当前仓库；编号语义仍是 `os-artificer/AiT` 的 issue。

本地 hook（`make install-git-hooks` 之后）：`scripts/git-hooks/commit-msg` 拒绝不符合此形状的消息。hook 只检查形状，不验证 issue 是否存在。

用 HEREDOC 传入消息：

```bash
git commit -m "$(cat <<'EOF'
feat: add session list number column.  issue: #62

- Show a 1-based # column in aitssh session --list.
- Accept pick-by-number in session --load when TTY.

EOF
)"
```

## 提交归属

创建或改写 git 提交时：

- **禁止**添加 `Co-authored-by: Cursor <cursoragent@cursor.com>`、`Made-with: Cursor`，或任何 Cursor 归属 trailer。
- **禁止**为 Cursor 归属传入 `--trailer`。
- **禁止**在提交正文写以 `Co-authored-by:` 或 `Made-with:` 开头的行（即使作为散文）；改用 “Cursor attribution trailers” 这类措辞。
- 若环境仍在 `git commit` 后注入 Cursor trailer，`post-commit` 会改写 HEAD（见 `scripts/git-hooks/post-commit`）。

本地仓库 hook（每个 clone 运行一次）：`make install-git-hooks`

| Hook | 作用 |
|------|------|
| `prepare-commit-msg` / `commit-msg` | 从消息文件去掉 trailer；`commit-msg` 同时强制上文提交格式 |
| `post-commit` | Cursor 使用 `git commit --trailer` 时改写提交（在 `commit-msg` 之后运行） |

需要时手动改写：

```bash
git log -1 --format=%B | scripts/git-hooks/strip-cursor-trailers-lib.sh  # 或在 hook 已安装后 amend
```

## 密钥测试

**不要**编写或运行需要真实 API key 或交互式机密提示的测试。

1. **需要真实机密 → `t.Skip`。** 会调用真实提供商的集成 / 烟雾测试必须 `t.Skip`（或 `creds.SkipIfNeedsSecrets`），不得向用户提示。
2. **机密单测 → 仅临时 AppRoot。** 固定临时 `AIT_HOME`（见 `creds.UseFileBackend` 或 `t.Setenv("AIT_HOME", t.TempDir())`），使测试读写该目录下的 `config.yaml` / `session_unlock.yaml`，而不是真实 AppRoot。
3. **优先 mock。** HTTP 夹具（`mock/testhttp`）、假 runner、注入客户端优于对宿主配置调用真实 `GetProviderAPIKey`。
4. **Agent / CLI 包测试。** 测试可能加载 AI 配置并探测密钥的包必须隔离 `AIT_HOME`（每个测试或 `TestMain`）。

## 方案归档

当用户要求**归档**方案，或已确认的计划实施完毕且用户需要保留文档时：

1. 将方案正文写入 `docs/<name>.md`（仓库内副本，docs 根目录）。
2. 文件名使用清晰的 `kebab-case` 英文；可选 `YYYY-MM-DD-topic.md`；避免与现有文件重名。
3. 归档内容为可读的方案说明（目标、步骤、验收）；可省略 plan frontmatter 中的 `todos` 状态块。
4. **不要**修改用户附件或编辑器本地 plan 文件路径；仅在 `docs/` 根目录新建或更新归档文件。
5. 用户未要求归档时，**不要**主动向 `docs/` 添加方案文件。

**禁止覆盖的保留文件名**（不得用作归档目标）：

- `README.md`
- `architecture/overview.md`
- `architecture/ait.md`
- `architecture/aissh.md`
- `architecture/aihost.md`
- `architecture/aiimg.md`
- `architecture/ailog.md`
- `architecture/aitkeep.md`
- `architecture/aitweb.md`
- `architecture/aitcoder.md`
- `architecture/testenv-mock.md`
- `guide/ait.md`
- `guide/aissh.md`
- `guide/aihost.md`
- `guide/aiimg.md`
- `guide/ailog.md`
- `guide/aitkeep.md`
- `guide/aitweb.md`
- `guide/aitcoder.md`
- `changelog/unreleased.md`
- `changelog/v*.md`
- `standards/project.md`
- `standards/go.md`
- `standards/cli.md`
- `standards/change-acceptance.md`

更新 `architecture/overview.md`、`guide/aissh.md`、`architecture/aissh.md`、`guide/ait.md` 或 `architecture/ait.md` 时仍视为产品文档变更，同步检查 [`README.md`](../../README.md)、[`AGENTS.md`](../../AGENTS.md) 中的相关链接。

## 中文产品文档文风

改写、精简或去掉 `docs/` 下中文产品文档的套话时：

1. 言简意赅：删元叙述（「本文说明…」「面向…」）、一句一事、少空壳过渡词。
2. **不改**：命令/旗标/路径等事实、相对链接目标、`docs/changelog/` 发版条目。
3. 产品 CLI 文档按上述短句准则改写，不套用面向公众号的排版约束。
