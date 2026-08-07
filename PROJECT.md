# OMyAIPC 项目说明

> OMyAIPC 是本 canonical root 中的 Linux-only forever AI 工具工作区项目。中文 README 是主入口，完整英文说明见 [README.en.md](README.en.md)。本文件只把当前已验证范围写成当前能力，未实现内容统一放在 [docs/roadmap.md](docs/roadmap.md)。

## 项目陈述

OMyAIPC 面向 Linux AI mini-PC，提供一个公开核心和一个私有本地管理边界。公开核心保存可审阅的 Schema、Go 校验器、公开扫描器、合成夹具和文档。私有本地管理保存真实设备观测、工具状态、运行证据、回滚材料和凭据引用。两者属于同一个 canonical root，但不能混合导出。

**用户界面是"项目即 skill"**。克隆仓库并在 OpenCode 中打开项目根，OpenCode 加载 canonical skill（[.opencode/skills/omyaipc-maintenance/SKILL.md](.opencode/skills/omyaipc-maintenance/SKILL.md)）。从此用户可以用自然语言（中文或英文）提问，让 skill 路由到本仓库里的公开事实入口（按工作区形态：`inventory.md` + `.opencode/skills/aitools-maintenance/` 都存在的私有 canonical 工作区 / 两标记都缺且无私有残留的公开 clone / 其他中间或不一致形态）、对应的 `references/<topic>.md`，并按需调用 `scripts/` 与 `go run ./cmd/omyaipc ...`，在每次状态变更前给出预览与明确的用户确认。Claude Code 通过项目根的 `CLAUDE.md`（先 `@AGENTS.md`）与 `.claude/skills/omyaipc-maintenance/SKILL.md`（薄指针；进入公开导出）接入同一 skill；Codex 通过 `AGENTS.md` 与 `.agents/skills/omyaipc-maintenance/SKILL.md`（薄指针；进入公开导出）接入同一 skill。三份 frontmatter 字节级一致；两份适配器 body 必须精确等于各自的最小指针模板；`CLAUDE.md` 必须精确等于根入口契约。这些 machine-loaded 结构由 `internal/skillcheck` 检查。

**skill 不替你执行未实现的写路径**。当前写路径只有 `cmd/omyaipc` 的四个 OpenCode CLI 生命周期命令；其余九个登记成员（Claude、Codex、Paperclip、WorkBuddy、ULW、Pi、Ollama、ComfyUI、Paseo）由各会员 README/knowledge 与官方源引导用户自己跑。skill 会调用 `scripts/doctor.sh` 之类的只读探测、调用 `go run ./cmd/schema-check <kind> <path>` 与 `go run ./cmd/publicscan [root]` 做公开检查，但任何会改本机状态的动作都必须经过六项预览（精确命令、selector、managed targets、changes、rollback implications、preconditions）与用户确认。

公开仓库内**没有** `security/` 目录；凭据与安全问题归 [`SECURITY.md`](SECURITY.md) 与用户的私有证据根。

长期目标是让 AI 工具管理成为可检查、可批准、可验证、可回滚的本地契约，而不是由助手自由改写本机状态。OMyAIPC 永远只支持 Linux，不支持 macOS 或 Windows，也不建设跨平台 CI。

## 当前范围

当前已实现并由仓库测试覆盖的范围：

- **Canonical skill 与三宿主适配**：`.opencode/skills/omyaipc-maintenance/SKILL.md` 直接承载 playbook，`references/onboarding.md`、`references/member-lifecycle.md`、`references/safety.md`、`references/troubleshooting.md`、`references/sedimentation.md` 是 skill 的子页。`.claude/skills/omyaipc-maintenance/SKILL.md` 与 `.agents/skills/omyaipc-maintenance/SKILL.md` 是薄指针，三份都进入公开导出；`internal/skillcheck` 跑结构断言，保证 frontmatter 同步、references 不被复制、`CLAUDE.md` 引用 `AGENTS.md`。自然语言匹配由模型中介；客户端支持时可用 `/omyaipc-maintenance` 等显式命名选择作为确定性回退。`go test ./...` 只覆盖 `cmd/` 与 `internal/` 的结构契约；它**不能替代**公开扫描或运行期安全门禁。

- **确定性执行层**：`scripts/doctor.sh`、`scripts/omyaipc-verify-kb.sh`、`scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh`、`scripts/export-public.sh`，以及 `cmd/omyaipc` 与 `internal/opencode` 提供的窄范围 OpenCode CLI 二进制生命周期。`cmd/omyaipc` 解析**四个独立子命令**（**禁止凭文字压缩**为 `install|upgrade|rollback|uninstall` 这种合并形式；每个都要单独列出）：

```text
go run ./cmd/omyaipc install   [--version x.y.z]
go run ./cmd/omyaipc upgrade   [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

四个独立子命令，是 skill 唯一触发的写路径。skill 在调用前给出六项预览（精确命令、selector、managed targets、changes、rollback implications、preconditions）；预览只展示用户填的 `--version x.y.z` 或字面占位符 `latest`，**绝不预解析** `latest` 到具体版本，**绝不展示** digest。`latest` 版本、精确 `--version`（省略时）与上游 SHA-256 digest 都是**执行时**从 release 元数据解析并校验的；二进制把它们打印在 stdout 上：`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`，其中 digest 只在 install 与 upgrade 报，因为 rollback 与 uninstall 不重新下载资产。`install` 和 `upgrade` 省略 `--version` 时通过官方 `anomalyco/opencode` GitHub Releases API 选择 latest；传入 `--version x.y.z` 时只接受精确版本。release 必须提供唯一的 `opencode-linux-x64.tar.gz`、有效大小和 SHA-256。下载会校验大小与 SHA-256，严格归档只能包含根目录下一个普通可执行 `opencode` 文件。暂存二进制在隔离目录中执行 `--version`，且必须报告精确版本后才能激活。stdout 是 emitted success evidence 并且**始终保持纯证据**——它不通过手工转写变成 `install-receipt.json` 或 `install-lock.json`；那些结构化产物由 Phase 3 Go engine 的 receipt/lock 写入器在未来的 phase 才会出现，今天没有。

所有生命周期命令要求 Linux amd64、glibc、非 root 用户，并且 `$HOME/.local/bin/opencode` 要么不存在要么指向 OMyAIPC 管理的 `current`。已安装 OpenCode Desktop、活动的同用户 OpenCode 或 Desktop 进程、或激活链接不属于 OMyAIPC 时，二进制立即拒绝——skill 不替用户卸载 Desktop、也不重新链接入口。`install` 还会在预览/恢复路径里以 `ErrSafety` 拒绝**残留的** `current`、`previous`、`state`、`activation`：恢复方式是 `go run ./cmd/omyaipc uninstall`（清空整个受管根目录）或完成未决的 `upgrade` / `rollback`；skill 不会替用户做这些清理。安全门禁在 staging 之前**只跑一次**，不是"每次写入前重新校验"。**OpenCode 自升级需要在退出当前 OpenCode 后从新终端运行**：由 skill 在 [`.opencode/skills/omyaipc-maintenance/references/safety.md`](.opencode/skills/omyaipc-maintenance/references/safety.md) 中明确交接——quit OpenCode → 在新终端里跑 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，该命令在 stdout 打印 `upgraded <v> sha256:<64hex>`（执行成功的 stdout 是 **emitted success evidence**，不是 receipt）→ 在新终端里验证 `<new-path> --version`（这一**只**回报 OpenCode 版本，例如 `opencode <v>`，不重复 digest）→ 在新终端里启动新 OpenCode；OMyAIPC 不把自升级交给上游。受管根目录是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`。升级保留一个 previous 二进制，`rollback` 只交换 current 与 previous。`uninstall` 删除受管根目录与受管激活链接，但保留 OpenCode 配置、数据、状态和缓存；当前没有 purge。`cmd/omyaipc` 在执行成功的 stdout 上报 `installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`，这是 emitted success evidence，不是结构化收据；其中 digest 只在 install 与 upgrade 报，因为 rollback 与 uninstall 不重新下载资产。

- 只读 `scripts/doctor.sh`，支持文本、`--json` 输出，以及在 `--recommend` 下附加 deterministic assessment/recommendations。它报告 Linux 支持状态、系统、CPU、内存、swap、存储、GPU、登记工具命令可见性、Git、Go、网络、代理存在状态和整体采集状态。
- Doctor 默认不写机器状态、不保存真实主机资料、不读取或保存凭据、不安装工具；`--recommend` 只在同一份 facts 上附加 deterministic assessment/recommendations，`user-approved plan` 仍未实现。`tests/doctor-test.sh` 用合成夹具验证 Linux、非 Linux、offline、无 GPU 和 NVIDIA、AMD、Intel GPU 情况。
- `schema_version=1` 的六类严格 JSON 文档：`catalog.json`、`desired-manifest.json`、`observed-report.json`、`canonical-plan.json`、`install-receipt.json`、`install-lock.json`。CLI 的 short kinds 是 `catalog|manifest|observed|plan|receipt|lock`；其它输入会被 `unknown schema kind` 拒绝。未知字段、重复键、弱化信任、内联执行字段和 secret-like 字面量由 Schema 层拒绝。
- `go run ./cmd/schema-check <kind> <path>` 与 `internal/schema`、`internal/config`、`internal/catalog` 的结构、安全和依赖检查；输出是暂态的 stdout（`valid schema=<kind> path=<path>`），不写结构化收据文件。
- `go run ./cmd/publicscan [root]` 与 `internal/publicscan` 对凭据、身份、IP、绝对机器路径、原始日志和禁止根目录执行检查；同样是暂态 stdout，不存为结构化收据。
- 合成正向与反向夹具、Go 测试、公开安全脚本、知识库检查、架构说明、Doctor 契约、路线图和 provenance 记录。
- OpenCode 是第一 workspace manager，也是 canonical skill 的 host；Claude Code 与 Codex 通过薄适配器接入同一 skill，可审阅同一 canonical root 并运行门禁。它们没有等价的执行权限：当前唯一被实现的执行入口是 `cmd/omyaipc` 的四个 OpenCode CLI 生命周期命令，由 skill 在六项预览与用户确认后调用。

当前没有通用 `plan`、`apply`、approval、receipts、install-lock 执行、journal、daemon、crash-transaction guarantee、standalone GUI、embedded Agent、独立 installer、MCP 服务或自主演进系统。最小 CLI 不管理 Desktop 或其他工具，不提供通用 `verify`、配置或数据回滚、unattended upgrade，也不是未来 Schema 驱动的多会员 Go engine。公开仓库内**没有** `security/` 目录；凭据与安全问题归 `SECURITY.md` 与用户的私有证据根。

## 使命

- 把期望状态、机器事实、计划和证据分开，让每一层都能被审阅。
- 用公开 Schema 和扫描器阻断凭据、身份、真实路径、原始日志和禁止目录进入 public export。
- 先用合成数据证明规则，再在 Linux-only 边界内实现本地生命周期管理。
- 把 OpenCode first bootstrap、Codex 和 Claude Code 的 workspace manager 角色放在清楚的治理边界内。
- 让长期沉淀沿着 `logs -> knowledge -> declarative proposal -> human review/signing` 发展，**当前是手动、人工审阅**——禁止自治代码变更。

## Doctor 契约

Doctor 长期采用四层顺序：

```text
facts -> deterministic assessment -> recommendations -> user-approved plan
```

当前默认只实现 facts 和采集状态；`--recommend` 会在同一份 facts 上附加 deterministic assessment/recommendations。`status`、`support` 和网络状态不等于完整 assessment，不代表工具兼容性，也不代表安装建议。Doctor 仍然只读，不会调用 `cmd/omyaipc`、生成生命周期命令或把建议转成执行。完整字段、退出语义、隐私边界和未来层要求见 [docs/doctor-contract.md](docs/doctor-contract.md)。

## 模型和 bootstrap 边界

管理模型推荐顺序必须可配置。用户意图定义的推荐是 **GPT-5.6 Terra Fast 或 Kimi K3** 作为 preferred management model，**GLM-5.2** 作为 fallback。

首次 bootstrap 可以使用 OpenCode 当时可用的免费模型，但第三方决定模型的可用性、费用、配额和隐私条款。OMyAIPC 不承诺捆绑访问、不承诺永久免费，也不把任何第三方模型写成项目能力。凭据只留在本机工具配置中，公开文件只使用抽象占位符。

## 技术边界

当前 Go 表面包含 Schema checker、public scanner、测试，以及 `cmd/omyaipc` 与 `internal/opencode` 的最小 OpenCode CLI 二进制生命周期。后者是四个独立命令，不消费 canonical plan，也不产生 approval、receipts、install-lock 或 journal。Doctor 仍是独立的只读 shell 事实采集器。

长期架构目标是一个共享的多会员 Go engine，承担 `check`、`discover`、`plan`、`apply`、`verify` 和基于锁定证据的 `rollback`。这个通用 engine 仍是路线图目标，不能从当前 OpenCode CLI 的 `install` 或 `rollback` 推断为已实现。完整边界见 [docs/architecture.md](docs/architecture.md)。

未来通用执行必须遵守：

1. 先通过 Schema。
2. 取得明确的用户批准。
3. 每一步写 receipts，最终状态写 install-lock。
4. 用 verify 对账。
5. 失败时按锁定状态和依赖逆序 rollback。
6. 任何客户端、GUI 或 Agent 都不能跳过上述步骤。

当前四命令 CLI 不实现这套通用执行步骤，也没有 daemon、Desktop 管理、其他工具支持、purge 或崩溃事务保证。

## 公开导出与隐私

canonical root 的 public core 与 private local management 由 allowlist 分隔。当前公开导出使用 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh`，由 `tests/export-allowlist-test.sh` 覆盖。`tests/export-allowlist-test.sh` 是公开导出的**完整测试套件**——不要把它简写为某个 brittle EXP 范围或具体 case 数。最终发布 QA 必须跑完整套测试并把 receipt 留在私有证据根——这里的 receipt 是用户从脚本暂态 stdout 复制到私有证据根的内容，今天没有自动写入的结构化 `install-receipt.json` / `install-lock.json`。A normal `.git` directory is allowed in any workspace state (it is repository metadata, not private residue); the export boundary excludes `.git/` even from Mode B — that exclusion is enforced by `tests/export-allowlist-test.sh`, not by `cmd/publicscan`. Mode B's private residue includes `.omo/`, `.evidence/`, a `private-state/` segment, a `logs/` segment, `<member>/knowledge/` private directories, sibling `.opencode/` directories that the canonical skill did not author (i.e. anything other than `.opencode/skills/omyaipc-maintenance/`, `.agents/skills/`, `.claude/skills/`), per-member `backups/` or `runtime/` segments, and `<member>/README.md`以外的其他私有 `<member>/` 子树。

真实 observed report、工具版本、机器路径、原始日志、会话、代理值、凭据和执行证据只留在私有本地管理。公开导出只能包含经过审阅的源代码、Schema、合成夹具和文档。详细分类见 [DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)，来源与合并记录见 [docs/provenance.md](docs/provenance.md)。公开仓库内**没有** `security/` 目录；凭据与安全问题归 `SECURITY.md` 与用户的私有证据根。

## 治理、沉淀与回滚

canonical private root 继续遵守本地 AGENTS 与 aitools-maintenance 私有根约定：版本、路径、端口只认 `inventory.md`，同一事实只有一个 owner，`logs/` 只增不改，凭据绝不入库，结构变更后运行知识库检查；公开读者只需要遵循 [docs/architecture.md](docs/architecture.md) 与 [CONTRIBUTING.md](CONTRIBUTING.md) 中的公开边界和贡献门禁。

可复用经验按 `logs -> knowledge -> declarative proposal` 晋升。**当前是手动、人工审阅**：skill 不会写代码也不会自动晋升，提案是文本、必须**人工审阅并签名**；人类签名、人类编辑。Agent 只**起草**每一步——起草五节记录、起草 typed knowledge 页面、起草 declarative proposal——然后**用户**author（写 logs/、编辑 typed pages、编辑 declarative proposal）和 promote。即便签了名，进入新会话或新执行步骤仍要走六项预览与同会话确认——签名批准规则改动，不预授权实现步骤。当前可执行的 `rollback` 只在 OpenCode CLI 的 current 与一个 previous 二进制之间切换，不回滚配置、数据、状态或缓存，也不代表通用 receipt、verify、lock 回滚已经实现。验收 / 验证脚本（`go run ./cmd/schema-check <kind> <path>`、`go run ./cmd/publicscan [root]`、`scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh`、`scripts/omyaipc-verify-kb.sh`、`bash tests/export-allowlist-test.sh`）输出都是**暂态 stdout**，是 **emitted success evidence** 并始终保持纯证据；今天没有任何脚本自动写入结构化的 `install-receipt.json` 或 `install-lock.json`（由 Phase 3 Go engine 的 receipt/lock 写入器在未来的 phase 才会出现）。未来通用变更必须留下 receipt、verify 和 rollback 依据；坏的导出或提交优先在提交前停止，已经提交的坏变更只回滚相关提交，不改写历史，不用破坏性的 reset。

## 贡献

贡献前先读 [README.md](README.md)、[SECURITY.md](SECURITY.md)、[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md) 和 [CONTRIBUTING.md](CONTRIBUTING.md)。只使用合成数据、抽象路径和可公开复现的测试。不要提交凭据、身份、真实主机事实、原始日志、私有目录或未经 allowlist 审阅的导出内容。

文档改动属于 docs-only TDD 豁免，因为没有生产行为变化。文档贡献仍需用确定性的内容断言验证状态边界、Linux-only 规则、模型说明、Doctor 当前事实和链接，并运行 publicscan、知识库检查与共享 Go 门禁。

## 路线图

完整的阶段进入条件、交付物、退出条件和依赖关系见 [docs/roadmap.md](docs/roadmap.md)：

- 阶段 0：root 与 public export stabilization，当前文档和最终导出 QA 门禁。
- 阶段 1：Doctor deterministic assessment 和 recommendations（`--recommend`）。
- 阶段 2：仅最小 OpenCode CLI 四命令二进制生命周期切片已完成；更广的 OpenCode-first bootstrap 与 declared-tools 生命周期仍待完成。
- 阶段 3：未来的多会员 Go engine 实现 check、discover、plan、apply、verify、基于 receipts/install-lock 的 rollback。
- 阶段 4：治理化沉淀与自演进，只能从 logs 产生声明式提案，必须人工审阅和签名；当前是手动、人工审阅，自动化是未来阶段。
- 阶段 5：使用同一 Go core 的 standalone Linux GUI。
- 阶段 6：不能绕过 Schema、approval、receipts、verify、rollback 的 embedded Agent。
- 阶段 7：Linux-only community release。

## 许可和出处

项目许可见 [LICENSE](LICENSE)。公开来源、合并范围和 canonical root 的权威关系见 [docs/provenance.md](docs/provenance.md)。
