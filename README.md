# OMyAIPC，中文主入口

> `cmd/installer` 可把 OMyAIPC 自身首次安装成一个干净、完整的公开 Mode B 工作区，再通过现有 OpenCode 打开它。也可以直接克隆项目并在 OpenCode 里打开，然后用中文（或英文）询问"检查一下我的 AI 工具环境"、"升级 OpenCode"、"排障 Codex"、"接入其中一个登记成员"。OpenCode 加载项目自己的 skill（`.opencode/skills/omyaipc-maintenance/SKILL.md`），由它读当前工作区可用的事实并在每一处状态变更前给出预览和明确确认。Claude Code 与 Codex 通过随公开导出发布的薄适配器接入同一个 skill。工作区 installer 与独立的 OpenCode CLI 生命周期互不耦合；后者由 `cmd/omyaipc` 提供 install、upgrade、rollback、uninstall 四个命令。没有通用多会员执行器、Phase 5 管理 GUI、daemon 或自主演进。

**平台边界已经锁定：Linux only forever。** OMyAIPC 永远不支持 macOS 或 Windows，也不建立跨平台 CI。本文是中文主入口，完整英文版见 [`README.en.md`](README.en.md)。

## 是什么

OMyAIPC 是一个 Linux 本地工作区，把"在项目根目录打开编辑器，让 AI 助手按自然语言管理本机登记过的 AI 工具"作为单一产品界面。

- **用户操作层**：natural-language。clone → 在 OpenCode 中打开项目根 → 用自然语言提问 → skill 路由 → 预览 → 用户确认 → 执行 → 验证 → 沉淀。
- **skill / adapter 层**：canonical playbook 在 `.opencode/skills/omyaipc-maintenance/SKILL.md`，由 OpenCode 直接加载；Claude Code 通过 `CLAUDE.md` + `.claude/skills/omyaipc-maintenance/SKILL.md` 适配；Codex 通过 `AGENTS.md` + `.agents/skills/omyaipc-maintenance/SKILL.md` 适配。三份 frontmatter 完全一致；两份适配器 body 只指向 canonical，绝不复制内容。
- **确定性执行层**：`scripts/`（Doctor、verify-kb、qa-public-safety、scan-all-commit-trees、export-public 等）和 `cmd/omyaipc`（OpenCode CLI 二进制生命周期的四个命令）。
- **数据分类层**：canonical root 内部的 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 把公开核心和私有本地管理分开；`go run ./cmd/publicscan [root]` 与 `go run ./cmd/schema-check <kind> <path>` 是公开检查门禁。

自然语言匹配由模型中介；只要客户端支持显式命名技能选择（OpenCode 的 `/omyaipc-maintenance` 或 skill 名称），就能以确定性回退方式直接进入 playbook，避免模型漏判。

## 三种宿主怎么读到同一个 skill

| 宿主 | 加载路径 | 角色 |
|---|---|---|
| OpenCode | `.opencode/skills/omyaipc-maintenance/SKILL.md` | canonical host：直接加载 canonical playbook |
| Claude Code | `CLAUDE.md`（`@AGENTS.md`）+ `.claude/skills/omyaipc-maintenance/SKILL.md` | 薄适配器：先 `@AGENTS.md`，再用薄指针指向 canonical |
| Codex | `AGENTS.md` + `.agents/skills/omyaipc-maintenance/SKILL.md` | 薄适配器：薄指针指向 canonical |

修改顺序：先改 canonical，再把 `name` 和 `description` 镜像回两份适配器。两份适配器 body 只引用 canonical 路径，绝不复制内容，也不带 `references/` 链接。

## 为什么选择 OMyAIPC

管理多台 Linux AI mini-PC 上的 AI 工具链，通常意味着一堆分散的手工命令、配置散落在不同目录、关键事实只留在脑子里，难复现也难回滚。OMyAIPC 把这些动作收敛到同一个本地工作区，并把范围刻意做小：

- **真实主机事实保留在本机**。架构、发行版、磁盘、GPU、工具可见性等只在本机采集，不上传、不入库；公开导出只允许合成数据、抽象路径和审阅后的产品文档。
- **每一步都需要显式确认，没有静默修改**。Phase 2 installer 只在用户阅读六项预览、点击预览确认并在最终 modal 再次确认后首次写入 OMyAIPC 工作区；`cmd/omyaipc` 的四个独立 OpenCode CLI 生命周期命令也各自要求预览确认。没有后台守护进程或无人值守升级。
- **状态可校验、可回滚**。下载会核对大小和 SHA-256，归档只允许单一的 `opencode` 可执行文件，二进制在激活前先在暂存目录里报回精确版本；`rollback` 在 current 与上一个 previous 二进制之间切换。
- **能力边界用文字写清**。路线图里没说能做的就一定不能靠措辞暗示实现，也不会悄悄长成通用执行引擎、GUI、daemon、MCP 服务或自主演进系统。

## 快速导航

- 项目范围与治理：[PROJECT.md](PROJECT.md)
- 架构与公开、私有数据边界：[docs/architecture.md](docs/architecture.md)
- 分阶段路线图：[docs/roadmap.md](docs/roadmap.md)
- Doctor 契约：[docs/doctor-contract.md](docs/doctor-contract.md)
- Linux 安装器契约：[docs/installer-contract.md](docs/installer-contract.md)
- 合并来源与出处：[docs/provenance.md](docs/provenance.md)
- 贡献方式：[CONTRIBUTING.md](CONTRIBUTING.md)
- 数据分类：[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)
- 安全政策：[SECURITY.md](SECURITY.md)
- Canonical skill：[.opencode/skills/omyaipc-maintenance/SKILL.md](.opencode/skills/omyaipc-maintenance/SKILL.md)
- Claude Code 适配器：[.claude/skills/omyaipc-maintenance/SKILL.md](.claude/skills/omyaipc-maintenance/SKILL.md)（薄指针；进入公开导出）
- Codex 适配器：[.agents/skills/omyaipc-maintenance/SKILL.md](.agents/skills/omyaipc-maintenance/SKILL.md)（薄指针；进入公开导出）

## 现在能做什么

当前实现已经包含：

- **canonical skill 与三宿主适配**：`.opencode/skills/omyaipc-maintenance/SKILL.md` 直接承载 playbook；`references/onboarding.md`、`references/member-lifecycle.md`、`references/safety.md`、`references/troubleshooting.md`、`references/sedimentation.md` 是 skill 的子页；`.claude/skills/` 与 `.agents/skills/` 各放一个薄指针（与 canonical 一起进入公开导出）；`internal/skillcheck` 跑结构断言，保证 frontmatter 同步、references 不被复制、CLAUDE.md 引用 AGENTS.md。`go test ./...` 只覆盖 `cmd/` 与 `internal/` 的结构契约，它**不能替代**公开扫描或运行期安全门禁。
- **`scripts/doctor.sh`** 及其 `--json`、`--recommend`、`--json --recommend` 形式。Doctor 只读采集 Linux 主机事实；`--recommend` 只在同一份事实之上附加确定性 assessment/recommendations，不写入机器状态，不安装工具，也不保存真实机器资料。
- **`cmd/installer` OMyAIPC 工作区双击安装器**：它把公开导出 allowlist 定义的 bundled payload 按 SHA-256 manifest 校验后，首次安装为干净完整的 Mode B 工作区。默认目标是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace`；用户也可以选择一个现存父目录，安装器会在其中无覆盖创建 `OMyAIPC` 子目录。所选完整路径会进入六项预览，并与 payload fingerprint 一起绑定到一次性确认 token；更换目录会让旧预览失效。它创建 `$HOME/.local/bin/omyaipc` 启动器（执行 `opencode <workspace>`）和 XDG desktop entry。它要求 Linux amd64、glibc、非 root；现有 OpenCode CLI 与 Go 原样复用，缺少时从官方来源下载并核对大小、SHA-256 后仅为当前用户安装。OpenCode Desktop 不安装。界面没有 version 字段，workspace selector 固定为 `bundled payload`；用户确认预览后还必须在最终 modal 再确认。workspace 只支持 first install：目标已存在时拒绝，不覆盖，也没有 workspace upgrade 或 uninstall。私有文件绝不进入 payload。它不是 Phase 5 管理 GUI。
- **`cmd/omyaipc`** 与 `internal/opencode` 提供一个只管理 OpenCode CLI 二进制的直接命令入口（由 skill 在预览确认后调用，不是用户日常要背的命令）。四个独立子命令：

```text
go run ./cmd/omyaipc install   [--version x.y.z]
go run ./cmd/omyaipc upgrade   [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

预览内容是六项固定字段（精确命令、selector、managed targets、changes、rollback implications、preconditions），由 skill 在调用前呈现。`install` 和 `upgrade` 默认从官方 `anomalyco/opencode` GitHub Releases API 解析 latest release；省略 `--version` 时 latest 在**执行时**解析而非预览时固化。可选的 `--version x.y.z` 只接受对应的精确版本。生命周期只接受唯一的 `opencode-linux-x64.tar.gz` 资产，release 元数据必须包含有效大小和 SHA-256 digest。下载后会同时核对大小和 SHA-256，归档必须严格只含根目录下一个名为 `opencode` 的普通可执行文件。二进制先在暂存目录中运行 `--version`，且报告版本必须与解析出的精确版本一致，之后才会激活。

`latest` 版本号、精确版本号（省略 `--version` 时）和 SHA-256 digest 都是**执行时**从 release 元数据解析并校验的；二进制把它们打印在 stdout 上作为 **emitted success evidence**：`installed <v> sha256:<64hex>`、`upgraded <v> sha256:<64hex>`、`rolled back to <v>`、`uninstalled`（`rollback` 与 `uninstall` 不重新下载资产，所以不报 digest；`uninstall` 也不报版本）。skill 把 stdout 行原样回传给用户。stdout 是**纯证据**并且**始终保持纯证据**——它不通过手工转写变成 `install-receipt.json`、`install-lock.json` 或执行 journal；这些结构化产物由 Phase 3 Go engine 的 receipt/lock 写入器在未来的 phase 才会出现，今天没有。预览只展示用户填的 `--version x.y.z` 或字面占位符 `latest`，**绝不预解析** `latest` 到具体版本，**绝不展示** digest；所有解析都在执行时发生。`install` 还会以 `ErrSafety` 拒绝残留的 `current`/`previous`/`state`/`activation`，恢复路径是 `go run ./cmd/omyaipc uninstall` 或完成未决的 `upgrade`/`rollback`。安全门禁在 staging 之前**只跑一次**，不是"每次写入前重新校验"。

四个命令都要求 Linux amd64、glibc、非 root 用户、并且 `$HOME/.local/bin/opencode` 要么不存在要么指向 OMyAIPC 管理的 `current`。OpenCode Desktop 已安装在 `/opt/OpenCode/ai.opencode.desktop`、当前用户存在活动的 OpenCode 或 Desktop 进程、或激活链接不属于 OMyAIPC 时，操作会被安全门禁立即拒绝——skill 不替用户卸载 Desktop，也不替用户重新链接。**OpenCode 自升级需要在退出当前 OpenCode 后从新终端运行**：quit OpenCode → 在新终端里跑 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，该命令在 stdout 打印 `upgraded <v> sha256:<64hex>` → 在新终端里验证 `<new-path> --version`（这一**只**回报 OpenCode 版本，例如 `opencode <v>`，不重复 digest）→ 在新终端里启动新 OpenCode；OMyAIPC 不把自升级交接给上游。详细交接写于 [`.opencode/skills/omyaipc-maintenance/references/safety.md`](.opencode/skills/omyaipc-maintenance/references/safety.md)。

受管根目录是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`，激活入口是 `$HOME/.local/bin/opencode`。升级只保留一个 previous 二进制；`rollback` 在 current 与 previous 之间切换，不提供多版本历史。`uninstall` 只删除受管根目录和受管激活链接，保留 OpenCode 自身的配置、数据、状态和缓存，也没有 purge 模式。

此外，当前实现还包含：

- `go run ./cmd/schema-check <kind> <path>`，对六类 `schema_version=1` 文档做严格解码：`catalog.json`、`desired-manifest.json`、`observed-report.json`、`canonical-plan.json`、`install-receipt.json`、`install-lock.json`。CLI 的 short kinds 是 `catalog|manifest|observed|plan|receipt|lock`，其它输入会被 `unknown schema kind` 拒绝。输出是暂态的 stdout（`valid schema=<kind> path=<path>`），不写入结构化收据文件。
- `go run ./cmd/publicscan [root]` 和 `internal/publicscan`，检查凭据、身份、IP、绝对机器路径、原始日志和禁止目录；同样是暂态 stdout，不存为结构化收据。
- `scripts/omyaipc-verify-kb.sh`、`scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh`、`scripts/export-public.sh`、`tests/export-allowlist-test.sh`（公开导出的**完整**测试套件——不要按 brittle EXP 范围说事；发布 QA 跑整套）。
- 合成夹具、反向夹具和 Go 测试，用于验证数据边界、Schema 约束、Doctor 事实采集、上述 OpenCode CLI 生命周期以及 skill 与适配器的结构契约。

这四个 `cmd/omyaipc` 命令是范围刻意受限的 OpenCode CLI 二进制管理器，不是已实现的通用 OMyAIPC 执行引擎。Doctor 仍然只读，且不会调用这些命令。公开仓库内**没有** `security/` 目录；凭据与安全问题归 [`SECURITY.md`](SECURITY.md) 与用户的私有证据根，skill 不得自行编造 `security/` 路径。

## 新手开始（自然语言流程）

只在 Linux 主机上执行。skill 进入后先判断你处在哪种 workspace 形态，三态都可能：

- **私有 canonical 工作区**：本仓库根**两个** canonical-private 标记**都**存在：`inventory.md` 与 `.opencode/skills/aitools-maintenance/`。本仓库根的私有 `aitools-maintenance` playbook 与此处的公开 canonical skill 同时生效；私有证据落到本仓库的 `logs/` 与各会员 `knowledge/`。
- **公开 clone**：两个 canonical-private 标记都**不存在**，并且仓库内没有 `logs/`、`.omo/`、`.evidence/`、`private-state/`、会员私有 knowledge、私有 `.opencode` sibling、`backups`/`runtime` 或私有顶层会员子树。普通 `.git/` 仓库元数据可以存在，但不会进入公开导出。skill 只能读 `members/<id>/README.md` 和本仓库的公开 runbook，并把证据写到 checkout 外的私有证据根（典型路径 `<placeholder>/evidence/...`）。
- **中间或不一致**：仓库既不是完整的私有 canonical，也不是干净的公开 clone（标记只有一个存在、标记都缺但有私有残留、或部分 inventory/`<member>/knowledge/`）。skill 应当停下询问，按只读门禁（`go test ./...`、`go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`、`scripts/doctor.sh --json`）核实，等你确认形态再继续。`scripts/omyaipc-verify-kb.sh` 自身会在两个标记都缺或只缺其一时先报"incomplete private root"或"unknown project root"，作为本工作区的二次确认。

你负责 clone、提问、看预览、确认。

1. **克隆并进入项目根**

   ```text
   git clone <repo-url> omyaipc
   cd omyaipc
   ```

2. **在 OpenCode 中打开项目根**。OpenCode 启动时会扫描 `.opencode/skills/`，自动加载 canonical skill。如果 OpenCode 已经在跑，退出后重启一次以确保新加的 skill 被识别。
3. **用自然语言提问**。模型会按 skill 描述中的触发词把请求路由到 canonical playbook；下面四个例子覆盖最常见的入口：

   - **检查我的 AI 工具环境**：`跑一遍 Doctor 看看本机 AI 工具状态。`
   - **升级 OpenCode**：`升级 OpenCode 到 latest。`（或带精确版本：`升级 OpenCode 到 1.2.3。`）—— 注意：OpenCode 自升级需要在退出当前 OpenCode 后从新终端运行，由 skill 在 `references/safety.md` 中明确交接。
   - **排障 Codex**：`Codex 启动报错，按运行手册排障。`
   - **接入其中一个登记成员**：`我要按 onboarding 把其中一个登记成员装好。`

4. **skill 路由到当前形态可用的事实**。按当前 workspace 形态选读：`members/<id>/README.md` 与 checkout 外的私有证据根（公开 clone）；存在 `inventory.md`、`logs/`、`<member>/knowledge/` 时再追加读取（私有 canonical）；中间或不一致的形态要先停下来确认。
5. **预览（六项）+ 明确确认**。任何会改本机状态的动作都会先以六项预览呈现：精确命令、selector（`--version x.y.z` 时固定；省略时为 latest，**在执行时解析**）、managed targets（含管理根目录、激活链接、previous 槽、state.json）、changes、rollback implications、preconditions。等你在同一会话里明确说"按预览执行"之后才动。模糊的"好的"、"go ahead"、"ok"不算确认；签名不能跨会话复用。
6. **执行 + 验证**。skill 调用对应脚本或 `cmd/omyaipc`；二进制把执行时解析到的版本与 digest 打印到 stdout（`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`），skill 把这行 stdout 回传给你。验证用 `scripts/doctor.sh`、`go test ./...`、`go run ./cmd/schema-check catalog fixtures/schema/catalog.json`、`go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance` 等共享门禁复核，确认事实与预期一致。
7. **沉淀**。把可复用经验按 `logs -> knowledge -> declarative proposal` 晋升，提案必须人工审阅并签名。当前是**手动、人工审阅**的沉淀流程：skill 不会写代码，也不会自动把日志升级为提案。即便签了名，进入新会话或新执行步骤仍要重新走预览与确认——签名只批准规则改动，不预授权实现步骤。

### 三个宿主都能跑这个流程

- **OpenCode**：canonical host，直接加载 `.opencode/skills/omyaipc-maintenance/SKILL.md`。自然语言触发由模型决定；用 `/omyaipc-maintenance` 是确定性回退。
- **Claude Code**：项目根的 `CLAUDE.md` 先 `@AGENTS.md`，再交给 `.claude/skills/omyaipc-maintenance/SKILL.md`（薄指针）指向 canonical；Claude Code 会先打开 canonical 再回答。
- **Codex**：项目根 `AGENTS.md` + `.agents/skills/omyaipc-maintenance/SKILL.md`（薄指针），同上一条。

修改先改 canonical，再把 `name` 与 `description` 镜像回两份适配器，body 保持纯指针。

### 本地公开门禁（手动验证，skill 不替你跑）

```text
go test ./...
go vet ./...
gofmt -l cmd internal
./scripts/doctor.sh
./scripts/doctor.sh --json
./scripts/doctor.sh --recommend
./scripts/doctor.sh --json --recommend
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
./scripts/omyaipc-verify-kb.sh
go run ./cmd/schema-check <kind> <path>
go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance
```

`go test ./...` 跑的是 `cmd/` 与 `internal/` 的 Go 测试；它只覆盖**结构契约**（skill 与适配器形状、Schema 解码、Scanner、OpenCode CLI 生命周期代码），不能替代 `cmd/publicscan` 在真实内容上的扫描、不能在用户的 host 上替代 `cmd/omyaipc` 的运行期安全门禁、不能替代 `tests/export-allowlist-test.sh` 检查公开导出。`schema-check` 与 `publicscan` 的输出是暂态 stdout，不是结构化收据文件。skill 在需要时会主动调用这些脚本；你也可以按需手工跑它们来复核。

## Doctor 报告什么

Doctor 的完整契约见 [docs/doctor-contract.md](docs/doctor-contract.md)。当前实现默认只负责 facts 和采集状态；`--recommend` 会在同一份 facts 上附加确定性 assessment/recommendations。契约中的 user-approved plan 还没有实现。

`--json` 输出包含这些稳定字段：

- 系统事实：操作系统、架构、发行版名称、版本和内核。
- CPU、内存、swap、存储和 GPU：可读取的值，读不到时为 `unavailable`；没有 GPU 时是空数组。
- 工具可见性：OpenCode、Codex、Claude、Paperclip、WorkBuddy、ULW、Pi、Ollama、ComfyUI、Paseo 等命令的 `present` 或 `absent` 状态。
- 基础工具：Git 和 Go 的状态与版本文本。
- 网络采集状态：可达性、离线原因和代理是否配置。Doctor 不记录代理值。
- 支持状态：Linux 标为 supported，非 Linux 标为 unsupported，并以稳定非零状态结束。
- `--recommend` 额外输出 `assessment` 和 `recommendations`，它们只使用已有 facts、稳定规则 id `builtin-v1` 和固定顺序，不执行任何写入。

Doctor 默认不会把 facts 变成计划，不会请求、读取或保存凭据，也不会修改本机；`--recommend` 只输出确定性 assessment/recommendations，`user-approved plan` 仍然是未来阶段。OpenCode CLI 的四个生命周期命令是独立的显式入口，不是 Doctor 的建议层或计划层。

## 推荐模型顺序

管理模型顺序必须可配置。用户意图定义的推荐是：首选管理模型为 **GPT-5.6 Terra Fast 或 Kimi K3**，**GLM-5.2** 作为 fallback。这个顺序只表达配置建议，不表示仓库捆绑访问、免费额度或永久可用性。

首次 bootstrap 可以使用 OpenCode 当时可用的免费模型。第三方可以随时改变可用性、费用、配额、地区和隐私条款，项目对此不作保证。任何凭据都只能保留在本机工具配置中，公开文档只使用抽象占位符。

## 现在还不会做什么

- skill 不会替你安装、升级、回滚、卸载或配置除 OpenCode CLI 之外的 AI 工具，也不会管理 OpenCode Desktop。它会把任务路由到对应会员的 README/knowledge 与官方源，引导你自己跑。
- 不会提供通用的 `Schema -> approval -> receipts/install-lock` 执行链。当前 CLI 没有 `plan`、`apply`、审批记录、receipts 或执行 journal；skill 只在 OpenCode CLI 生命周期的窄范围内给出预览与确认。
- 不会提供通用 `verify` 或数据回滚。当前 `rollback` 只切换一个 previous OpenCode 二进制，不回滚配置、数据、状态或缓存。
- 不会提供 purge、后台 daemon 或 unattended upgrade。每个生命周期操作都必须由用户直接运行命令。
- 当前操作会在可检测的失败路径上尝试保持或恢复二进制状态，但不承诺进程崩溃或断电后的事务恢复。
- 当前 installer 只实现 bundled OMyAIPC Mode B 工作区的首次安装；不覆盖已有目标，也没有 workspace upgrade 或 uninstall。独立 `cmd/omyaipc` 的四个命令只管理 OpenCode CLI，不是 workspace installer 的后续操作。standalone Linux 管理 GUI、embedded Agent、MCP 服务和自主演进 Agent 仍是未来工作，详见 [docs/roadmap.md](docs/roadmap.md)。
- 不会提供云端控制面、远程协调或跨组织同步。
- 不会承诺第三方模型免费、可用、兼容或永久存在。
- 不会支持 macOS、Windows 或任何跨平台 CI。
- 不会提供 `security/` 路径。公开仓库内没有这个目录，凭据与安全问题归 [`SECURITY.md`](SECURITY.md)。

## 隐私、公开导出与回滚

公开核心和私有本地管理属于同一 canonical root 的两个边界。公开核心只允许可公开复现的源代码、Schema、合成数据、扫描器和审阅后的文档。真实 observed report、工具版本和路径、原始日志、会话、凭据、代理值与回滚证据留在私有本地管理，不进入公开导出。

`governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 是当前公开导出的显式边界。`tests/export-allowlist-test.sh` 是公开导出的**完整测试套件**（具体 case 数随新回归随时增长，不要把它描述成某个固定范围）。最终发布 QA 必须再次跑完整套。测试脚本的 stdout 是**纯证据**——你可以把那份 stdout 复制到私有证据根保留备查，但它仍是一行纯文本，不会被任何脚本或 Agent 转写成结构化的 `install-receipt.json` / `install-lock.json`；这些结构化产物由 Phase 3 Go engine 的 receipt/lock 写入器在未来的 phase 才会出现，今天没有。

当前可用的 OMyAIPC `rollback` 仅属于 OpenCode CLI 二进制管理器。它在受管根目录里交换 current 与唯一的 previous 二进制，不是 Schema 驱动的计划回滚，也不回滚 OpenCode 的配置、数据、状态或缓存。当前 CLI 没有 approval、receipts、install-lock 或 journal，也不提供崩溃事务保证。

通用执行流程仍是未来工作。它必须先通过 Schema，再取得用户批准，然后为每一步写 receipts，完成 verify，失败时依据 install-lock 和依赖逆序 rollback。文档或导出变更发生问题时，只回滚对应提交或导出结果，不改写历史，不使用破坏性的 reset。

运维经验必须按 `logs/` 只增不改的规则记录。可复用内容按 logs -> knowledge -> declarative proposal 晋升。提案必须人工审阅并签名，永远不允许自治代码变更——即便签了名，进入新会话或新执行步骤仍要走一遍六项预览与同会话确认。

## 贡献

先读 [PROJECT.md](PROJECT.md)、[SECURITY.md](SECURITY.md) 和 [CONTRIBUTING.md](CONTRIBUTING.md)。贡献只使用合成数据、抽象路径和可公开复现的测试，不提交凭据、身份、真实主机事实、原始日志或私有目录。

文档改动属于 docs-only TDD 豁免，因为它没有生产行为变化。贡献者仍需用确定性的内容断言检查必需标题、状态边界、Linux-only 约束、模型说明和链接，并运行 publicscan、知识库检查以及共享 Go 门禁。未实现能力必须标成 roadmap，不能靠文字暗示为当前支持。

### 社区期待

- **在多种 Linux mini-PC 上实测**。不同发行版、内核、GPU、磁盘布局会暴露新的兼容性边界，欢迎在你自己的主机上跑 Doctor 和 OpenCode CLI 生命周期，把可复现的环境细节带上 issue 一起讨论。
- **报告可复现的兼容性发现**。合成主机快照、抽象路径和反例夹具是表达发现的语言，避免真实主机数据进入仓库；先讨论再按 Schema 与门禁提交。
- **贡献审阅过的工具适配或文档**。新工具适配用合成夹具和反例夹具验证边界；产品文档遵守 Linux-only 约束、事实边界与未来阶段的清晰区分，需要 reviewer 签字。
- **凭据、真实主机事实和私有目录绝不提交**。凭据留在本机工具配置（`mode 600`），observed report、原始日志、IP、绝对机器路径与会话内容都不进入仓库或公开导出，详见 [SECURITY.md](SECURITY.md) 与 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 路线图

路线图按进入条件、交付物、退出条件和依赖关系组织，见 [docs/roadmap.md](docs/roadmap.md)。

canonical root、public export、Doctor advice、OpenCode CLI 四命令生命周期切片、Phase 2 bundled Mode B 工作区 installer，以及项目即 skill 的自然语言入口与三宿主适配都已实现。installer 与 OpenCode CLI 生命周期相互独立；同一 Go engine 的多会员 `check`、`discover`、`plan`、`apply`、`verify`、基于收据与锁的 `rollback`，以及沉淀、自演进、Linux 管理 GUI、受治理的 embedded Agent、MCP 服务和社区发布仍是未来工作。

OMyAIPC 是 Linux-only forever 的本地项目。它不承诺跨平台版本，也不承诺模型、云服务或无人值守升级。
