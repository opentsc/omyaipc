# AI 工具链与 OMyAIPC 共用约定

## 目录用途

本目录同时承担两件事，二者必须使用同一份约束：

1. **本机 AI 工具运维底座**：opencode / claude / codex / paperclip / workbuddy / ulw / pi / ollama / comfyui / paseo 等本地工具的安装、维护、优化与长期知识沉淀。
2. **OMyAIPC 共享工作区**：本根目录是 OMyAIPC 的 canonical product，中文 README 是主入口，`README.en.md` 是完整英文入口。根目录公开核心与本机私有管理必须分开维护。

收到与上述两条都无关的请求（通用编码、其他项目开发、与本机 AI 工具无关的写作等），先提示用户切换到合适的工作目录，不要在本目录展开无关任务。

## 运维启动协议：先本地后外部

本文件同时被 canonical 私有工作区和公开 clone 加载，两种形态的可用文件不同。接到运维、排障或安装任务后，按序执行，**先本地后外部**：

0. **总是先加载 canonical playbook**：`skill("omyaipc-maintenance")`。OMyAIPC 与自然语言工具管理的唯一 owner 是 `.opencode/skills/omyaipc-maintenance/SKILL.md`，子页在同目录 `references/`，按任务类型选读。
1. 本文件，先读约定摘要与速查表。
2. **判断当前形态**——workspace 实际有三种状态，分别落到不同的读取与门禁规则：

**A. 私有 canonical 工作区**（**两个** canonical-private 标记**都**存在：`inventory.md` 与 `.opencode/skills/aitools-maintenance/`）：在 canonical skill 之外**追加**加载私有运维 playbook `skill("aitools-maintenance")`，完整约定与 runbook 在 `.opencode/skills/aitools-maintenance/references/`。然后按 local-first 顺序读：

1. `inventory.md`，它是版本、路径、端口的唯一事实源。
2. 相关会员的 `<member>/README.md` 与 `<member>/knowledge.md`，安装记录与知识索引在这里，具体故障进入 `<member>/knowledge/`。
3. `logs/` 近期记录，确认同类问题是否已经出现。

**B. 公开 clone**（`inventory.md` 与 `.opencode/skills/aitools-maintenance/` **都**不存在，**且**没有私有残留：没有 `logs/`、`.omo/`、`.evidence/`、`private-state/`，没有 `members/<id>/knowledge.md` 或 `members/<id>/knowledge/`，没有私有 `.opencode` sibling，也没有 `backups`/`runtime` 或私有顶层会员子树）：普通 `.git/` 仓库元数据可以存在，但不会进入公开导出。私有运维 playbook、`inventory.md`、会员私有知识、`logs/`、私有脚本都**不存在**，绝不假设、绝不编造它们的内容。改为：

1. `members/<id>/README.md`，公开会员页是已登记工具的公开事实入口。
2. 用户自己的**私有证据根**（在本 checkout 之外，例如 `<placeholder>/evidence`）承载 observed-report、日志与收据；任何私有记录都写到那里，不写进仓库。

**C. 中间或不一致**：仓库既不是完整的私有 canonical，也不是干净的公开 clone（例如零散 `logs/` 与残缺 `inventory.md` 共存，或意外混入的私有目录，或两个标记中只有一个存在）。skill 应当**停下**询问，按只读门禁（`go test ./...`、`go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`、`scripts/doctor.sh --json`）核实，直到用户确认形态为止。在用户明确之前不写入、不假定任何私有文件存在。`scripts/omyaipc-verify-kb.sh` 自身在两个标记都缺或只缺其一时会先报"incomplete private root"或"unknown project root"，作为本工作区的二次确认。

确认本地没有答案后再查外部资料，官方来源见 `official-sources.md`（形态 B 中若不存在，改用各 `members/<id>/README.md` 链接的官方来源）。禁止跳过本地记录直接求助外部。

## 产品契约（OMyAIPC 简短摘要）

完整契约归 `README.md`、`docs/architecture.md`、`docs/roadmap.md`、`docs/doctor-contract.md`。本文件只保留必须随时可见的硬约束：

- **Linux only forever**。OMyAIPC 永远不支持 macOS/Windows，也不开跨平台 CI。standalone GUI、embedded Agent、通用 installer 全部明确属于未来阶段；当前项目级 Agent Skill 已实现。
- **公开核心与本机私有管理必须分开**。私有日志、observed report、凭据、IP、绝对路径、`logs/`、`.omo/`、`.evidence/`、`private-state/` 等私有根绝不入公开导出；普通 clone 的 `.git/` 也属于导出排除项，但不是判断 Mode B 的私有残留。公开仓库**没有** `security/` 目录——凭据与安全问题一律归 [`SECURITY.md`](SECURITY.md) 与用户私有证据根，skill 不得自行编造 `security/` 路径。
- **可执行写路径目前只有 OpenCode CLI 生命周期**，**四个独立子命令**，**禁止凭文字压缩**（不要写成 `install|upgrade|rollback|uninstall` 这种合并形式；每个都要单独列出）：每个都是独立子命令，由 `cmd/omyaipc/main.go` 解析，参数与默认值如下：
  - `go run ./cmd/omyaipc install [--version x.y.z]`：可省略 `--version`，省略时 latest 在执行时解析并打印到 stdout。
  - `go run ./cmd/omyaipc upgrade [--version x.y.z]`：同 install，省略时 latest 在执行时解析。
  - `go run ./cmd/omyaipc rollback`：在受管根目录里交换 current 与唯一的 previous，没有多版本历史。
  - `go run ./cmd/omyaipc uninstall`：只删除受管根目录与受管激活链接，保留 OpenCode 自身的配置、数据、状态和缓存；没有 purge 模式。

  其余会员的安装/升级/回滚/卸载只走本地已验证的 runbook + 脚本 + 官方来源，不许凭文字暗示存在通用执行器。`latest` 版本、精确 `--version`（省略时）与上游 SHA-256 digest 都是**执行时**解析与校验的，**预览不得提前固化**——预览只展示用户填的 `--version x.y.z` 或字面占位符 `latest`，绝不预解析 `latest` 到具体版本，也绝不展示 digest；预览内容是六项固定字段（精确命令、selector、managed targets、changes、rollback implications、preconditions），见 `.opencode/skills/omyaipc-maintenance/references/safety.md`。执行成功的 stdout 是**emitted success evidence**：`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`（digest 只在 install/upgrade 报，因为 rollback/uninstall 不重新下载资产），stdout 是**纯证据**并且**始终保持纯证据**——不通过手工转写变成 `install-receipt.json`、`install-lock.json` 或执行 journal；这些结构化产物由 Phase 3 Go engine 的 receipt/lock 写入器在未来的 phase 才会出现，今天没有。`install` 还会以 `ErrSafety` 拒绝残留的 `current`/`previous`/`state`/`activation`，恢复路径是 `go run ./cmd/omyaipc uninstall` 或完成未决的 `upgrade`/`rollback`。安全门禁只跑一次（在 staging 之前），不写成"每次写入前重新校验"。

- **OpenCode 自升级是退出 + 换终端交接**：`cmd/omyaipc upgrade` 不能替换正在跑的 OpenCode 自身。流程是 quit OpenCode → 在新终端里跑 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，该命令在 stdout 打印 `upgraded <v> sha256:<64hex>` → 在新终端里验证 `<new-path> --version`（这一**只**回报 OpenCode 版本，例如 `opencode <v>`，不重复 digest）→ 在新终端里启动新 OpenCode；OMyAIPC 不把自升级交接给上游，也不让任何外部工具或 Agent 替代这一步。详细交接写于 [`.opencode/skills/omyaipc-maintenance/references/safety.md`](.opencode/skills/omyaipc-maintenance/references/safety.md)。

- **Doctor 契约顺序**：facts → 确定性 assessment → recommendations → user-approved plan。当前实现 facts 与 `--recommend` 下的 assessment/recommendations；user-approved plan 与通用多会员生命周期执行仍是未来阶段，窄范围 OpenCode CLI 生命周期已实现。

- **Go 门禁**：`go test ./...`、`go vet ./...`、`gofmt -l cmd internal`、`go run ./cmd/schema-check <kind> <path>`（六类 kind：`catalog|manifest|observed|plan|receipt|lock`，对应六类 `schema_version=1` 文档：`catalog.json`、`desired-manifest.json`、`observed-report.json`、`canonical-plan.json`、`install-receipt.json`、`install-lock.json`，其它 kind 会被 `unknown schema kind` 拒绝）、`go run ./cmd/publicscan [root]`、`scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh`、`scripts/omyaipc-verify-kb.sh`、`bash tests/export-allowlist-test.sh`；文档任务没有生产行为变化，改用确定性的内容断言验证。`go test ./...` 只覆盖 `cmd/` 与 `internal/` 的结构契约，不替代公开扫描或运行期安全门禁。

- **导出收据**：发布 QA 每次必须重跑 `tests/export-allowlist-test.sh` 的**完整测试套件**并把 receipt 留在私有证据根；不要把它简写为某个 brittle EXP 范围，因为新回归随时会让旧范围过时报或漏报。

- **沉淀与审阅**：`logs/` 只增不改；可复用经验按 logs → knowledge → declarative proposal 晋升，**当前是手动、人工审阅**——skill 不会写代码也不会自动晋升，提案是文本、必须人工审阅并签名。即便签了名，进入新会话或新执行步骤仍要走六项预览与同会话确认：签名批准规则改动，不预授权实现步骤。任何未来修改都必须保留审阅记录、receipt、verify 和 rollback 依据。

## 加载地图：OpenCode / Claude / Codex 怎么读到 OMyAIPC 入口

OMyAIPC 的自然语言入口只有一个，但三个工作区管理器都要能加载它：

| 工作区管理器 | 加载路径 | 角色 |
|---|---|---|
| OpenCode | `.opencode/skills/omyaipc-maintenance/SKILL.md` | canonical host：第一前置工具 + bootstrap workspace manager，直接加载 canonical 文件 |
| Claude Code | `.claude/skills/omyaipc-maintenance/SKILL.md` | 薄适配器：`@AGENTS.md` + Claude project 自带的 `.claude/skills/` 扫描；adapter body 只指向 canonical，不复制内容 |
| Codex | `.agents/skills/omyaipc-maintenance/SKILL.md` | 薄适配器：Codex 扫描 `.agents/skills/`；adapter body 只指向 canonical，不复制内容 |

三份前置扫描：`AGENTS.md` 是 OpenCode 的薄层摘要；`CLAUDE.md` 是 Claude 的入口，`@AGENTS.md` 后追加一句"以 `.claude/skills/omyaipc-maintenance/SKILL.md` 为本会话的唯一 OMyAIPC playbook"；Codex 通过 `.agents/skills/` 自动发现薄适配器。三个 adapter 必须 frontmatter 与 canonical 完全一致，body 仅指向 canonical，且不含 `references/` 链接。

## 执行原则（保持本目录稳定）

- **最小方案**：只解决当前 AI 工具运维问题，禁止预留抽象、顺手重构或无关格式化。
- **精准修改**：只碰任务必须碰的文件，临时文件、后台进程、调试工件必须收尾清理。
- **脚本和代码禁止补丁修改**：修改脚本或代码时不得使用 `apply_patch` 或补丁方式，必须直接编辑源文件。
- **默认不用 Team Mode**：本目录运维优先用本地 KB、脚本和直接工具，确需并行时才启用，并在任务结束立即关闭。
- **达标即停**：完成标准以可复现验证为准，验证通过后记录沉淀，不继续扩范围润色。
- **root 授权**：sudo 无免密，非交互调用直接失败；系统级修改用 `pkexec`，需用户在场。批量任务把需授权步骤合并成一次 pkexec 调用，减少弹窗次数。
- **代理 scheme**：外部下载和查询走本机 loopback 代理 `<private-ip>:10808`；node、electron 系工具不认 `socks5://` 环境变量，npm、undici、`opencode upgrade` 均改用 `http://<private-ip>:10808` 或 proxychains4。

## 长期沉淀与命名（形态 A 适用）

形态 B（公开 clone）没有 `logs/` 与 `<member>/knowledge/`，相关记录必须写在私有证据根，不要复制到公开仓库：

- **日期归档**：形态 A 运维实录写入 `logs/YYYY/MM/YYYY-MM-DD-<tool>-<type>-topic.md`，旧平铺日志不强迁移；形态 B 写 `<placeholder>/evidence/logs/`。
- **类型沉淀**：形态 A 可复用知识按工具与问题类型进入 `<member>/knowledge/`，`knowledge.md` 只做索引和最高频 runbook 摘要，避免变成大文件；形态 B 沉淀留在私有证据根。
- **文件名可检索**：文件名必须同时表达日期或 owner、工具名、问题类型、短主题，禁止 `fix.md`、`notes.md`、`new.md` 这类不可搜索主题。
- **日志与知识分流**：形态 A `logs/` 记录历史证据和操作流水，`knowledge/` 记录下次怎么处理；形态 B 同样分流但都在私有证据根。同一事实只写一个 owner，其余位置只链接。

## 症状到入口速查

| 症状或任务 | 第一落点 |
|---|---|
| codex 报错或更新异常 | 形态 A：`codex/knowledge.md` + `~/.local/state/codex-update/`（state.json / update.log）+ `codex/*.sh`；形态 B：`members/codex/README.md` 与用户私有证据根 |
| opencode 启动、配置或 MCP | 形态 A：`opencode/knowledge.md` + `opencode/official-docs.md` + `opencode mcp list`；形态 B：`members/opencode/README.md` |
| claude、paperclip、workbuddy、ulw 或 pi 问题 | 形态 A：对应 `<member>/knowledge.md` + `<member>/README.md`；形态 B：对应 `members/<id>/README.md` |
| 版本、路径、端口或数据目录 | 形态 A：`inventory.md`，唯一事实源，其他页面只链接；形态 B：用户私有证据根 |
| 版本核对或升级 | 形态 A：核对跑 `scripts/check-updates.sh`（只读，周一 10:00 定时 + 桌面提醒，timer：`aitools-check-updates.timer`）；升级按 `inventory.md` 逐工具执行各会员 README 的升级条目。门禁：opencode CLI/Desktop 同窗对齐、paperclip 先 `db:backup`、ollama 解包用 `tar --zstd -xf`。升级后必做可复现验证，核对运行配置与 KB 记录一致，防止 override 或环境变量漂移，并更新 inventory 与 logs。升级当前会话所在工具时旧进程仍跑旧版，**重启后生效**；opencode 自升级更要走 `.opencode/skills/omyaipc-maintenance/references/safety.md` 的退出换终端交接。形态 B：本地无私有脚本与 inventory，路径见各 `members/<id>/README.md`，运行在私有证据根内 |
| 新工具入驻或卸载 | 形态 A：skill references/conventions.md 的「入驻/卸载流程」+ `workflows/new-tool-onboarding.md`；形态 B：会员清单在 `internal/schema/members.go` 中冻结为十个 ID，公开 clone 不会接新成员 |
| 官方文档刷新 | 形态 A：skill references/docs-refresh.md + `official-sources.md`；形态 B：各 `members/<id>/README.md` 链接的官方来源 |
| 数据膨胀或清理 | 形态 A：对应会员 `knowledge.md` 索引、`knowledge/` 类型页 + `scripts/`，全部带 dry-run；形态 B：去用户私有证据根处理 |
| 凭据、代理或安全问题 | 公开层归 [`SECURITY.md`](SECURITY.md) + 本文件的「记录原则」（**没有 `security/` 目录**）；私有层由用户自行在本机工具配置（`mode 600`）和私有证据根中处理，凭据绝不入库 |
| OMyAIPC 自然语言入口 / 排障 / 安装 / 升级 | `.opencode/skills/omyaipc-maintenance/SKILL.md`（canonical playbook 与 references/ 子页） |

## 知识库组织约定（形态 A 摘要）

完整约定的唯一 owner 是 `.opencode/skills/aitools-maintenance/references/conventions.md`。`AGENTS.md` 只留摘要和指针，不复制完整内容。形态 B（公开 clone）没有这些私有目录，凭据绝不入库这条仍然适用，但其它条目仅适用于形态 A：

- **会员制**：每个 AI 应用一个文件夹（`README.md` 安装记录 + `knowledge.md` 索引、摘要 + `knowledge/` 类型化 runbook + `official-docs.md` 可选 + 专属脚本）；当前会员：`opencode/`、`claude/`、`codex/`、`paperclip/`、`workbuddy/`、`ulw/`、`pi/`、`ollama/`、`comfyui/`、`paseo/`。
- **唯一事实源**：版本、路径、端口只认 `inventory.md`；官方来源登记只认 `official-sources.md`；全局导航 `catalog.md`。
- **单一 owner**：同一事实只允许一个 owner，其余页面只链接不复制。
- **状态标签**：`active` / `configured` / `observed` / `reference-only`；未验证不标 active。
- **凭据绝不入库**（任何形态）；`logs/` 只增不改；全局脚本必须带 dry-run。
- 更新后跑 `scripts/health-check.sh`；结构变更后跑 `scripts/verify-kb.sh`；共享 DB 的客户端版本必须对齐。
