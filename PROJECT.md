# OMyAIPC 项目说明（OpenTSC 孵化草案）

> 本文件按照 OpenTSC 孵化提案的常用结构组织。内容只覆盖已被合成夹具或单测覆盖的部分；路线图、未实现能力与社区决议放在 [docs/roadmap.md](docs/roadmap.md) 与 [docs/opentsc-discussion.zh-CN.md](docs/opentsc-discussion.zh-CN.md) 里。

## 项目陈述

OMyAIPC 是一个中文优先的 AI PC 工具管理孵化项目。它把"我想要什么"、"机器实际是什么"、"如何对齐并执行"拆成三份可独立审计的数据契约，使个人开发者在不暴露凭据与主机信息的前提下，能够记录、对账与回滚本机的 AI 工具状态。当前迭代（路线图阶段 0）只交付公开安全的文档、JSON Schema 与扫描器，生产级安装、跨平台支持、永久免费令牌都不在本阶段承诺范围。

## 使命

- 让"AI 工具的安装状态"成为可以被外部审阅的公开契约，而不是厂商客户端的私有缓存。
- 把"想装什么"与"实际装了什么"分开，把"执行了什么"与"如何验证它"分开，让回滚与对账成为契约里写明的能力，而不是事后追补的脚本。
- 在中文优先的协作语境下推进这套契约，让 OpenTSC 社区能在不破坏公开安全边界的前提下贡献成员、平台差异与决策记录。

## 目标

1. 把期望状态、观测结果、确定性计划与操作证据分别用六类 JSON Schema 文档（catalog、desired-manifest、observed-report、canonical-plan、install-receipt、install-lock）固化下来，附合成夹具与单测覆盖。
2. 在公开发布前阻断凭据、身份、机器路径、原始日志与禁止目录，由 `cmd/publicscan`、`scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh` 三层共同把守。
3. 先以可复现测试证明单一能力，再扩展工具目录与平台矩阵；每一阶段都有显式的进入条件、交付物与退出条件。

## 非目标

- 批量安装 AI 工具、接管云端凭据、运行后台服务。
- 声明跨平台支持、提供 SLA，或对第三方模型端点的可用性、配额、计费与隐私政策提供担保。
- 发布当前机器资料、真实路径、真实日志或真实凭据。
- 把私有 `observed-report.json`、`install-receipt.json`、`install-lock.json` 写入公开仓库，或把内联 shell、远程拉取脚本、弱化信任引入 Schema。

## 当前范围（已通过测试验证）

以下条目都已经由 `go test ./...`、[`scripts/qa-public-safety.sh`](scripts/qa-public-safety.sh)、[`scripts/scan-all-commit-trees.sh`](scripts/scan-all-commit-trees.sh)、[`scripts/verify-kb.sh`](scripts/verify-kb.sh) 在仓库内跑通，且只针对合成夹具：

- 严格 JSON Schema（`schema_version=1`）覆盖六类文档，未知字段、重复键、弱化信任、内联执行字段、secret-like 字面量在解码阶段被拒绝。
- 公开安全扫描器 [`cmd/publicscan`](cmd/publicscan/) 与 [`internal/publicscan`](internal/publicscan/) 对当前工作树与全部可达 Git 提交执行凭据、身份、IP、机器路径、原始日志与禁止目录扫描；对 [`fixtures/public-unsafe`](fixtures/public-unsafe/) 与 [`fixtures/repo-unsafe-history`](fixtures/repo-unsafe-history/) 必须报错。
- Schema 校验器 [`cmd/schema-check`](cmd/schema-check/) 在提交前对每份 JSON 文档执行结构、安全与依赖校验。
- 治理与流程文件：[CONTRIBUTING.md](CONTRIBUTING.md)、[SECURITY.md](SECURITY.md)、[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)、[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)、[CHANGELOG.md](CHANGELOG.md)。
- 架构说明 [docs/architecture.md](docs/architecture.md) 与路线图 [docs/roadmap.md](docs/roadmap.md)。
- OpenTSC 讨论稿 [docs/opentsc-discussion.zh-CN.md](docs/opentsc-discussion.zh-CN.md)，作为社区实验窗口的入口。
- 维护者脚本集：[`scripts/doctor.sh`](scripts/doctor.sh)、[`scripts/check-updates.sh`](scripts/check-updates.sh) 与 [`scripts/inject-discussion-hash.sh`](scripts/inject-discussion-hash.sh)（只读探测或生成发布副本，本仓库不写入任何用户机器数据）。
- 十位成员目录：[`members/README.md`](members/README.md) 汇总，状态分 cataloged / detectable / guided / managed / recommended 五级，分发分 official / local / experimental 三类，顺序由 [`internal/schema/members.go`](internal/schema/members.go) 冻结。

当前迭代的明确"不交付"清单同样写进 [`README.md`](README.md) 与 [`docs/architecture.md`](docs/architecture.md)，方便读者交叉核对。

## 技术方案概述

公开仓库只提供校验与计划生成，不直接执行修改。执行由本机 Go 引擎承担（路线图阶段 2），保证：

- 所有步骤来自已签名的 `canonical-plan.json`，顺序、依赖、`manifest_digest`、`observed_digest` 在 Schema 层固定。
- 每一步产出 `install-receipt.json`，记录 `plan_digest`、动作、状态、`secret_refs`，便于跨机器对账与回滚。
- `install-lock.json` 锁定最终成员版本与摘要，回滚时按锁定值反向比对。
- 引擎只调用本机命名引用形式的凭据来源（`env:<NAME>`、`keychain:<NAME>`、`secret:<NAME>` 三种前缀），不接触也不保存任何明文。

确定性指：给定同一份 `desired-manifest.json` 与 `observed-report.json`，多次产出同一份 `canonical-plan.json`；给定同一份 `canonical-plan.json` 与相同的本地环境，多次执行得到可对账的 receipt 与 lock；不引入不可重现的随机、隐式远程拉取或后台守护。完整数据流见 [`docs/architecture.md`](docs/architecture.md)。

## 治理模式

- 维护者账号：`OMyAIPC Maintainers <omyaipc@users.noreply.github.com>`，对应本仓库当前唯一的提交者身份。
- 决策记录：[docs/decisions/](docs/decisions/) 目录中的初始孵化决议；任何对 Schema、成员冻结顺序、路线图、命名约定的修改必须先在该目录留 Decision Record，再合并到相关文件。
- 冲突处理：[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) 与 [SECURITY.md](SECURITY.md)；无法在公开渠道解决的冲突请私下联系维护者。
- 沟通渠道：OpenTSC Discussion 评论区与本仓库 Issue 列表；治理层面接管流程写入孵化协议时由 OpenTSC 维护。
- 导师：在 OpenTSC 框架下申请至少一位导师担任阶段 1 的复核人；社区实验窗口期内确定人选。

## 知识产权与许可

本项目以 Apache License 2.0 发布，详见 [`LICENSE`](LICENSE)。贡献者通过 Pull Request 提交的内容默认遵循 Apache 2.0 与项目现有的 [`CONTRIBUTING.md`](CONTRIBUTING.md)。本项目不引入任何强 copyleft 依赖；Schema、扫描器、文档可被独立引用，但需保留归属与许可声明。

## 路线图概览

完整路线图见 [`docs/roadmap.md`](docs/roadmap.md)。简要复述：

- 阶段 0（当前）：文档、Schema、扫描器与合成夹具；不执行任何安装、升级或卸载。
- 阶段 1：只读 `discover`、`plan`、`check` 子命令；仍然不修改本机状态。
- 阶段 2：Go 引擎承载 `apply`、`verify`、`rollback`，与 `check`、`discover`、`plan` 一起组成单一二进制入口（暂名 `omyaipc`）。
- 阶段 3：在保持十位封顶约束的前提下以替换方式追加成员；增加跨平台 CI；补齐 macOS、Windows、各 Linux 发行版的安装、升级、卸载路径。
- 不在路线图上的事项：永久免费模型或令牌、跨组织同步、远程协调、自动后台守护、把私有证据根内容写入公开仓库、把内联 shell 或弱化信任引入 Schema。

## 继续 / 停止标准

完整标准见 [`docs/opentsc-discussion.zh-CN.md`](docs/opentsc-discussion.zh-CN.md)。简要复述：

- 继续：至少三位外部贡献者在两周社区实验窗口内提交被合并的 PR；至少两条平台差异或成员差异被记录到 [`docs/decisions/`](docs/decisions/)；`go test ./...`、公开扫描器与扫描历史继续通过；至少一位 OpenTSC 导师同意担任阶段 1 的复核人。
- 停止：窗口期内无外部贡献被合并；社区一致认为 Schema 契约对"observed 与 desired 的差距"建模不足且重构超出阶段 1 预算；出现无法在不破坏公开安全边界的前提下表达的真实场景；治理层面无法引入第二位维护者或 OpenTSC 导师。

## 风险与缓解

- 第三方模型端点不稳定：README、讨论稿、成员页都明确标注第三方条款，禁止在 Schema 与文档中保存真实凭据。
- 范围蔓延：[`cmd/schema-check`](cmd/schema-check/) 在解码阶段拒绝任何内联执行字段；`.opencode/skills/omyaipc-maintenance/SKILL.md` 明确把"假装能装"列入禁止项。
- 数据泄漏：[`cmd/publicscan`](cmd/publicscan/) 与 [`scripts/scan-all-commit-trees.sh`](scripts/scan-all-commit-trees.sh) 是两道关卡；审阅者人工复核作为最后一道防线。
- 治理单点：在 OpenTSC 孵化期内引入第二位导师并公开治理流程。
- 跨平台偏差：阶段 3 才补齐跨平台 CI；社区实验期请在 Issue 中明确报告平台与版本。
- 维护者失联：在 OpenTSC 孵化协议中请求明确接管机制；当前由 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) 与 [SECURITY.md](SECURITY.md) 提供私下联系入口。

## 引用

- 顶层入口：[README.md](README.md)
- 架构说明：[docs/architecture.md](docs/architecture.md)
- 路线图：[docs/roadmap.md](docs/roadmap.md)
- OpenTSC 讨论稿：[docs/opentsc-discussion.zh-CN.md](docs/opentsc-discussion.zh-CN.md)
- 数据分类：[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)
- 安全政策：[SECURITY.md](SECURITY.md)
- 行为准则：[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
- 成员目录：[members/README.md](members/README.md)
- 同步 OpenTSC 讨论稿 [`docs/opentsc-discussion.zh-CN.md`](docs/opentsc-discussion.zh-CN.md) 中的发布脚本约定：合并前由发布脚本按 `OPENTSC_DISCUSSION_HASH:` 前缀定位行，并把后面的 64 位占位字符替换为该文档正文的 `sha256:<hex64>` 摘要。
- 发布副本由 [`scripts/inject-discussion-hash.sh`](scripts/inject-discussion-hash.sh) 生成；源讨论稿保留全零占位符，发布校验拒绝全零或与正文不匹配的摘要。
