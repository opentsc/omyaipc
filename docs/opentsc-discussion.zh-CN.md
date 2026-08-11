# OpenTSC 孵化提案讨论稿：OMyAIPC

> 这是一份面向 OpenTSC 社区的讨论稿，说明 OMyAIPC 想解决的问题、当前阶段的交付物、推荐起点与社区协作方式。请把意见留在 OpenTSC 的 Discussion 评论区，重要分歧另起一份 Decision Record。本稿对应的初始决议见 [0001-lightweight-incubator](decisions/0001-lightweight-incubator.md)；不可逆的 Linux-only 平台范围见 [0002-linux-only-platform-scope](decisions/0002-linux-only-platform-scope.md)。

```text
<!-- OPENTSC_DISCUSSION_HASH:0000000000000000000000000000000000000000000000000000000000000000 -->
```

> 上方 HTML 注释保留给发布脚本使用。讨论稿定稿后，发布脚本会按 `OPENTSC_DISCUSSION_HASH:` 前缀定位这一行，把后面的 64 位 0 替换成该文档正文（不含本注释）的 `sha256:<hex64>` 摘要。读者无需关注，也请不要手填具体值。

## 用户在解决什么

很多个人开发者在本地同时使用多个 AI 编程与协作工具：OpenCode、Codex、Claude 桌面端、Ollama、ComfyUI 等。每多装一个，就多出一份配置目录、凭据引用、版本号和回滚焦虑：

- 我到底装了哪些 AI 工具？版本是多少？谁在用？
- 哪一份 manifest 才算"现状"？是 README、是 memory，还是 IDE 缓存里的快照？
- 这台机器上的工具状态，怎么让另一个人或另一台机器复现？
- 一旦模型端点涨价、改条款或下线，怎么平滑切换？
- 我怎么向同事证明我没在本地留凭据？

现有工具大多把"安装器"和"AI 助手"绑在一起。要么是某个厂家的桌面客户端自带升级逻辑，要么是 shell 脚本东拼西凑。它们有一个共同点：没有可被外部审计的数据契约，也没有公开可复现的证据。开发者很难回答"今天的状态是从哪一份计划得到的"。

OMyAIPC 想把这件事拆成三份可独立检查的契约：

1. 我想要什么（desired-manifest，纯公开声明）。
2. 机器实际是什么（observed-report，只在本机私有证据根生成）。
3. 这两者如何被对齐、执行、回滚（canonical-plan、install-receipt、install-lock，仍是只读契约；执行细节留给阶段 3 的共享 Go 引擎；阶段 2 已落地的窄范围 OpenCode CLI 生命周期不替代这条链路）。

这三层把"想装什么"和"实际装了什么"分开，"执行了什么"和"如何验证它"分开。后续只要每个工具都按这一份契约登记，开发者就能在不暴露凭据和主机信息的前提下，把自己的 AI 工具状态讲清楚、移交出去、回滚回来。

## 为什么是 OMyAIPC

已经有一些相邻项目在做"AI 工具编排"或"开发环境即代码"。我们提议以 OMyAIPC 的方式加入这一片空白，理由只有三条：

1. 数据契约要严格到能上 CI。Schema 不接受未知字段、重复键、弱化信任、内联执行字段；secret-like 字面量直接被正则拒绝；秘密只能以 `env:<NAME>`、`keychain:<NAME>`、`secret:<NAME>` 形式进入。这样成员页和 manifest 才能在公开仓库里被审阅，而不是只能口头承诺。
2. 公开仓库与私有证据根要有明确边界。README、Schema、扫描器、合成夹具可以公开；observed-report、install-receipt、install-lock、真实凭据只能留在用户本机的私有证据根，由 `OMYAIPC_EVIDENCE_DIR` 指向，绝不进入公开 Git 历史。这一边界由 `.gitignore`、`cmd/publicscan`、`scripts/scan-all-commit-trees.sh` 三层共同把守。
3. 执行阶段必须是确定性的。同一份 manifest 与 observed-report 跑出来的 plan 必须可重放；同一份 plan 在同一台机器上多次执行必须产出可对账的 receipt 与 lock。这件事由后续 Go 引擎承担，而不是临时拼凑的脚本。

OpenTSC 社区的价值在于把"严肃的开源治理"和"中文优先的协作语境"结合起来。OMyAIPC 想借这个机会把这份契约公开化，而不是把它藏在某一家组织的私有仓库里。社区实验期欢迎任何对契约、边界、决定性提出质疑的读者，详见 [`docs/roadmap.md`](roadmap.md) 与 [`docs/architecture.md`](architecture.md)。

## 当前阶段的轻量交付物

本项目当前迭代以路线图阶段 0 的 canonical root 稳定化为基线，已实现阶段 1 Doctor 的确定性 assessment/recommendations，并已交付阶段 2 的 bundled public Mode B workspace 首次安装器与窄范围 OpenCode CLI 生命周期；永久锁定为 Linux-only。当前交付公开安全的文档、Schema、扫描器、导出门禁、只读 Doctor facts 与 `--recommend` 输出、可在缺少命令时引导安装 OpenCode CLI 与 Go 的 workspace installer，以及管理 OpenCode CLI 后续生命周期的四个命令。installer 不安装 OpenCode Desktop，不覆盖已有命令或 workspace，也不提供 workspace 升级或卸载；其余登记成员仍只走 README/knowledge 与官方源引导，`user-approved plan`、共享 Go 引擎、完整生命周期执行、管理 GUI、Agent 与永久免费令牌不在承诺范围。具体清单：

- 一组严格的 JSON Schema（`schema_version=1`），覆盖六类文档：catalog、desired-manifest、observed-report、canonical-plan、install-receipt、install-lock。每类都有正向合成夹具与反向拒绝夹具，详见 [`fixtures/schema/`](../fixtures/schema/)。
- 一个公开安全扫描器 `cmd/publicscan` 与 `internal/publicscan`，对当前工作树与全部可达 Git 提交执行凭据、身份、IP、机器路径、原始日志与禁止目录扫描。
- 一个 Schema 校验器 [`cmd/schema-check`](../cmd/schema-check/)，提交前对每份 JSON 文档执行结构、安全与依赖校验。
- 一份治理文件集合：[`PROJECT.md`](../PROJECT.md)、[`CONTRIBUTING.md`](../CONTRIBUTING.md)、[`SECURITY.md`](../SECURITY.md)、[`DATA-CLASSIFICATION.md`](../DATA-CLASSIFICATION.md)、[`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md)、[`CHANGELOG.md`](../CHANGELOG.md)。
- 一份架构说明 [`docs/architecture.md`](architecture.md) 与路线图 [`docs/roadmap.md`](roadmap.md)。
- 一份发布前可执行的脚本集：[`scripts/qa-public-safety.sh`](../scripts/qa-public-safety.sh)、[`scripts/scan-all-commit-trees.sh`](../scripts/scan-all-commit-trees.sh)、[`scripts/omyaipc-verify-kb.sh`](../scripts/omyaipc-verify-kb.sh)、[`scripts/doctor.sh`](../scripts/doctor.sh)、[`scripts/omyaipc-check-updates.sh`](../scripts/omyaipc-check-updates.sh)、[`scripts/inject-discussion-hash.sh`](../scripts/inject-discussion-hash.sh)。
- 一个窄范围 CLI 入口 [`cmd/omyaipc`](../cmd/omyaipc/) 与 [`internal/opencode`](../internal/opencode/)，只管理 OpenCode CLI Linux amd64 二进制的 `install`、`upgrade`、`rollback`、`uninstall` 四个命令；OpenCode Desktop、其他成员、配置、数据、状态、缓存、日志、凭据、插件与模型端点不在切片内。

以上每一项都已经有对应的合成夹具与单测覆盖。`go test ./...`、各 `cmd/publicscan` 与 `cmd/schema-check` 命令都可以在克隆后立即跑通，不需要任何真实机器数据。当前迭代的明确"不交付"清单：

- 不交付跨成员 `check`/`discover`/`plan`/`apply`/`verify`/`rollback` 共享 Go 引擎、不接管凭据、不运行后台守护、不声明跨平台支持、不管理 OpenCode Desktop 与其他登记成员。
- 不发布真实机器清单、真实日志、真实凭据、真实路径。
- 不承诺任何第三方"永久免费"模型或令牌。

## OpenCode 作为推荐起点

OpenCode 是本项目当前唯一被标记为 `recommended` 的成员。原因很朴素：它能直接读这个仓库，能写 JSON 草稿，能解释扫描告警，运行形态由用户自选。这意味着审阅者只要装好 OpenCode，就可以一边读 [`docs/architecture.md`](architecture.md)，一边对照 [`fixtures/schema/`](../fixtures/schema/) 下的 JSON，一边让 OpenCode 协助起草 `desired-manifest.json` 草稿，再让 [`cmd/schema-check`](../cmd/schema-check/) 校验。

但 OpenCode 本身要接第三方模型端点。这件事必须诚实写清楚，否则会把读者引向错误的预期：

- 任何"免费模型"的可用性、配额、计费与隐私政策都由第三方决定，OMyAIPC 不为这些方面提供担保。
- 第三方测试期或试用期的免费端点不构成本项目的服务承诺；当第三方停止免费提供、要求付费或改变条款时，本仓库不承诺兼容、不承诺迁移、不提供替代实现。
- 本仓库不保存任何真实模型令牌；模型接入只用 `env:<redacted>` 这类命名引用，真实值留在用户私有 manifest。
- 公开演示或本地预览可以选择"完全离线只读仓库"模式，也可以选择"按需接模型"，两种用法都不构成对读者的部署建议。

换句话说：OpenCode 是阅读与起草工具，不是通用执行引擎。OMyAIPC 已经在 `cmd/omyaipc` 里为 OpenCode CLI 二进制本身提供一个窄范围的 install、upgrade、rollback、uninstall 切片，但 verify、跨成员共享 Go 引擎、user-approved plan 与受治理回滚仍是下一阶段的事。把 OpenCode 当作推荐起点，不等于把 OpenCode 的任何接入方式或它自身的升级流程当作 OpenCode 自带或上游升级的承诺。OpenCode 自身的升级由本切片承担，必须按"退出 + 换终端"交接：先在旧终端里退出当前 OpenCode，再打开一个新终端，在新终端里跑 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，在新终端里通过受管激活入口（`$HOME/.local/bin/opencode`）运行 `--version` 校验精确版本号，最后在新终端里启动新 OpenCode；这一步不要走 OpenCode 自带的升级入口或上游更新器。

## 十位登记成员目录

`internal/schema/members.go` 中冻结了十位登记成员 ID：opencode、claude、codex、paperclip、workbuddy、ulw、pi、ollama、comfyui、paseo。每一行都有公开说明（[`members/<id>/README.md`](../members/)）、凭据边界与生命周期检查清单。两个维度互相独立：

- Status（cataloged / detectable / guided / managed / recommended）表示本项目对成员的承诺深度，不是成员自己的属性。
- Distribution（official / local / experimental）表示成员在本目录中的来源类别。

冻结顺序为目录顺序的基础。本项目当前只对 OpenCode 标 `recommended`，对 Claude、Codex、Paperclip 标 `guided`（提供使用指导），对 Ollama 标 `detectable`（提供最小离线探测），其余标 `cataloged`。任何"managed"或"recommended"标记都只代表本项目态度，不代表成员官方对本项目的背书。

我们邀请社区在以下几处补全或纠正：

- 某位成员在受支持的 Linux 环境上是否成立？可观察字段、版本握手、回滚入口是什么？路径以占位符形式记录，例如 `<home>/<user>/state/<id>/`。
- 某位成员是否应被替换？比如有更主流的同类工具出现，本目录只能以替换方式登记，不允许插入或重排，详见 [`docs/roadmap.md`](roadmap.md) 阶段 3。
- 某位成员的"凭据边界"是否过窄或过宽？任何真实凭据都不应进入本目录，只能以命名引用形式出现。

请把建议直接提交为 Pull Request 到 `members/<id>/README.md`，并在 [`docs/decisions/`](../docs/decisions/) 中留下替换或扩展决策的记录。

## 公开数据与私有数据的边界

OMyAIPC 把数据分成四类，按 [`DATA-CLASSIFICATION.md`](../DATA-CLASSIFICATION.md) 的规则处理：

- Public：源代码、合成夹具、经过审阅的文档。可提交，仍需扫描全部提交树。
- Redacted：去除身份、凭据和机器路径的摘要。仅在审阅后提交。
- Private：设备状态、安装清单、主机名、私有地址、原始运行记录。不得提交。
- Secret：密钥、令牌、密码、私钥和认证响应。永不得提交；泄露后立即轮换。

公开仓库内的硬约束：

- 不允许凭据、令牌、私钥、认证响应出现在任何文本里。
- 不允许真实用户名、主机名、私有 IP、本地绝对路径；占位符只接受 `<redacted>`、`<user>`、`<hostname>`、`<home>`、`<private-ip>`、`<placeholder>` 这类抽象形式，或者 `example-user`、`fixture-host`、`example.invalid` 这类合成值。
- 不允许 `.git`、`.omo`、`.evidence`、`logs`、`inventory.md`、`backups`、`runtime`、`local-state` 等私有目录，以及 `.log`、`.jsonl` 形式的原始日志进入提交树。
- 不允许内联 shell、远程拉取脚本、未审计命令进入 Schema。
- Schema 内任何 `command`、`exec`、`script`、`install_command` 等执行类字段在解码阶段会被直接拒绝。

私有证据根由环境变量 `OMYAIPC_EVIDENCE_DIR` 接入扫描与集成测试。该目录不进入任何提交，本仓库也无法假设它的位置或内容。

## 走向 Go 引擎的路线图

当前阶段映射与正式路线图一致，每一步都有显式进入条件、交付物与退出条件：

- 阶段 0（当前迭代）：交付公开文档、Schema、扫描器、合成夹具与导出门禁。
- 阶段 1（当前已实现）：Doctor 的 `--recommend` 在 facts 上产生确定性的 assessment/recommendations；仍不生成 user-approved plan，也不执行写入。
- 阶段 2（当前已实现的窄范围切片，2026-08-07）：在 `cmd/omyaipc` 落地 OpenCode-first 的 Linux-only CLI 二进制生命周期入口，仅 `install`、`upgrade`、`rollback`、`uninstall` 四个显式命令；保留用户预览加确认、非 root、Linux amd64、glibc 与 Desktop/活动进程门禁；OpenCode 自升级走"退出 + 换终端"交接，不调用 OpenCode 自带或上游升级入口；install 与 upgrade 唯一的成功证据是 stdout 上的 `installed <v> sha256:<64hex>` 与 `upgraded <v> sha256:<64hex>` 两行，本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执；不替代阶段 3 的通用引擎，也不覆盖 OpenCode Desktop 与其他登记成员。
- 阶段 3（路线图）：实现共享 Go engine 的 `check`、`discover`、`plan`、`apply`、`verify`、`rollback`；全部能力仍只面向 Linux，不能扩展平台范围。阶段 3 的范围要明显大于阶段 2 的窄范围切片，且必须经过 Schema、用户批准、receipt 与 install-lock 门禁才能进入。
- 不在路线图上的事项明确写出来：永久免费模型或令牌、跨组织同步、远程协调、自动后台守护、把私有 `observed-report.json`、`install-receipt.json`、`install-lock.json` 写入公开仓库、把内联 shell 或弱化信任引入 Schema。

任何对路线图的修改必须先在 [`docs/decisions/`](../docs/decisions/) 留记录，再合并到 [`docs/roadmap.md`](roadmap.md)，不接受口头承诺。

## 两周社区实验

为了在 OpenTSC 框架下收集第一批外部意见，我们提议从本讨论稿合并之日起，开设一个为期两周的社区实验窗口。窗口期内，社区可以做这些事：

1. 克隆本仓库后，按 [`README.md`](../README.md) 的快速预览段跑 `go test ./...`、各 `cmd/publicscan` 与 [`cmd/schema-check`](../cmd/schema-check/) 命令；任何失败请附完整日志与最小复现夹具。
2. 阅读 [`members/<id>/README.md`](../members/)，对照自己手上的机器和官方源，给出本页"成立 / 不成立 / 待核实"的判断。
3. 对十位登记成员的取舍发表意见：是否替换、是否补充分布式元数据、是否在本目录外另起分支。
4. 对数据边界提质疑：哪些占位符不够抽象？哪些边界容易被绕开？哪些场景需要新增一种数据分类？
5. 对路线图提质疑：阶段 1 Doctor assessment/recommendations 的边界是否清楚？阶段 2 窄范围切片的 Linux amd64 / glibc / 非 root / Desktop / 活动进程 / 受管激活链接门禁是否覆盖到位？阶段 3 的 Go lifecycle engine 证据门禁（receipt、install-lock、可对账）是否完整？

窗口期内的所有讨论都会汇总到 [`docs/decisions/`](../docs/decisions/)，并在两周后形成一份社区决议摘要，挂在 [`docs/evidence/`](../docs/evidence/) 下。

## 风险

任何严肃的提案都要把风险摆出来。我们目前能识别到的风险：

- 第三方模型端点不稳定。"免费模型"在演示期消失、涨价、改条款的情况已经多次发生。如果读者把 OpenCode 接入方式当成 OMyAIPC 的承诺，会造成预期偏差。我们的对策是 [`README.md`](../README.md)、本讨论稿、[`members/<id>/README.md`](../members/) 都明确标注第三方条款，并禁止在 Schema 与文档中保存真实凭据。
- 范围蔓延。本项目很容易被读成"AI 工具一键装机"，从而越过当前边界把 install、upgrade、uninstall 推广到其他成员或越出 Linux-only 范围。我们的对策是 [`cmd/schema-check`](../cmd/schema-check/) 在解码阶段拒绝任何内联执行字段；`.opencode/skills/omyaipc-maintenance/SKILL.md` 把"假装能装"列入禁止项；已交付的阶段 2 切片在安全门禁里强制要求 Linux amd64、glibc、非 root 用户、没有 OpenCode Desktop、没有活动 OpenCode 进程、激活入口必须是受管链接。
- 数据泄漏风险。即便 Schema 严格，仍可能有人在 PR 里贴出真实的本机路径、用户名、IP。[`cmd/publicscan`](../cmd/publicscan/) 与 [`scripts/scan-all-commit-trees.sh`](../scripts/scan-all-commit-trees.sh) 是两道关卡，但仍需要审阅者人工复核。我们建议在 [`CONTRIBUTING.md`](../CONTRIBUTING.md) 中把这条作为合入前必须勾选的一项。
- 治理单点。当前只有一个维护者账号，PR 与 issue 都依赖这一个人或少数人。建议在 OpenTSC 孵化期内引入第二位导师并公开治理流程。
- 平台范围不可逆。本仓库永久只支持 Linux，不支持 macOS 或 Windows，也不增加跨平台 CI；社区实验期请在 issue 中明确报告 Linux 发行版与版本。
- 维护者失联。社区实验期内如果当前维护者长时间不响应，OpenTSC 应有机制接管 issue 列表与 PR 队列。当前我们把这一点写入 [`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md) 与 [`SECURITY.md`](../SECURITY.md)，并请求 OpenTSC 在孵化协议中明确这一点。

## 我们邀请社区做的事

为了把这次实验跑出成果，我们邀请社区做以下事情，不分先后：

- 用 [`tests/scan.sh`](../tests/scan.sh)、[`tests/test_members.sh`](../tests/test_members.sh)、[`tests/history_scan.sh`](../tests/history_scan.sh) 在自己机器上跑一遍，回贴输出。
- 帮我们补一份 [`README.md`](../README.md) 英文版（仍以中文优先），或补一份英文版的成员页摘要。
- 在 [`members/<id>/README.md`](../members/) 提交你认为需要修正的占位符或措辞，按 [`CONTRIBUTING.md`](../CONTRIBUTING.md) 的流程操作。
- 在 [`docs/decisions/`](../docs/decisions/) 中留下任何对路线图、Schema 或成员冻结顺序的修改建议。
- 报 bug 时附合成夹具或 `go test` 用例名，方便回归。

我们暂时不需要：

- 真实的本机清单、真实日志、真实凭据、真实路径。任何带有这类内容的 PR 会被 [`cmd/publicscan`](../cmd/publicscan/) 直接拒绝，事后我们也不会回收，请勿提交。
- 任何把未经实现的安装命令塞进文档的修改。当前只有 [`README.md`](../README.md)、OpenCode 成员页和 canonical lifecycle runbook 可以引用下列四个 `cmd/omyaipc` 显式子命令；其他九位成员页不得嵌入安装/升级/回滚/卸载命令：

  ```text
  go run ./cmd/omyaipc install [--version x.y.z]
  go run ./cmd/omyaipc upgrade [--version x.y.z]
  go run ./cmd/omyaipc rollback
  go run ./cmd/omyaipc uninstall
  ```
- 任何声称"我们已经发布到 X 平台"的表述。本仓库当前没有公开镜像，发布动作属于 OpenTSC 框架下的官方动作。
- 把这份讨论稿当作产品白皮书来引用。它是孵化讨论稿，不是营销稿。

## 继续 / 停止标准

社区实验窗口结束后，我们按以下标准决定本项目是否继续推进阶段 2 及后续路线图。

**继续条件（须全部满足）：**

- 至少三位社区贡献者在窗口期内提交了被合并的 PR（不限于代码，可以是成员页或决策记录）。
- 至少两条平台差异或成员差异被记录到 [`docs/decisions/`](../docs/decisions/)，并附合成夹具或测试名。
- `go test ./...`、[`scripts/qa-public-safety.sh`](../scripts/qa-public-safety.sh) `fixtures/public-safe`、[`scripts/scan-all-commit-trees.sh`](../scripts/scan-all-commit-trees.sh) 全部继续通过。
- 公开扫描器在窗口期内没有发现新的凭据、身份、路径或日志漏报模式。
- 至少有一位 OpenTSC 导师同意担任阶段 1 的复核人。

**停止条件（任一满足即触发）：**

- 窗口期结束前没有任何外部贡献被合并。
- 社区一致认为 Schema 契约对"observed 与 desired 的差距"建模不足，且重构工作量超出阶段 1 的预算。
- 出现无法在不破坏公开安全边界的前提下表达的真实场景（例如必须保留真实主机名才能定位 bug）。
- 治理层面无法再引入第二位维护者或 OpenTSC 导师。

无论继续还是停止，结果都会以 Decision Record 形式记录在 [`docs/decisions/`](../docs/decisions/)，并在本 Discussion 评论区公告。

## 附：发布脚本约定的占位符

```text
<!-- OPENTSC_DISCUSSION_HASH:0000000000000000000000000000000000000000000000000000000000000000 -->
```

上方 HTML 注释保留给发布脚本使用。本讨论稿进入 OpenTSC 实际发布流程前，发布脚本会按 `OPENTSC_DISCUSSION_HASH:` 前缀定位这一行，并把后面的 64 位 0 替换成该文档正文（不含本注释）的 `sha256:<hex64>` 摘要。读者无需关注，也不要手填具体值。脚本应忽略一切不含此前缀的注释，避免误替换。
