# OMyAIPC，中文主入口

> OMyAIPC 是面向 Linux AI mini-PC 的本地工具工作区。当前版本提供只读 Doctor 事实报告、`--recommend` 下的确定性 assessment/recommendations，以及只管理 OpenCode CLI 二进制的四命令生命周期。通用计划与执行引擎、GUI 和 Agent 仍按路线图推进。

**平台边界已经锁定：Linux only forever。** OMyAIPC 永远不支持 macOS 或 Windows，也不建立跨平台 CI。本文是中文主入口，完整英文版见 [`README.en.md`](README.en.md)。

## 为什么选择 OMyAIPC

管理多台 Linux AI mini-PC 上的 AI 工具链，通常意味着一堆分散的手工命令、配置散落在不同目录、关键事实只留在脑子里，难复现也难回滚。OMyAIPC 把这些动作收敛到同一个本地工作区，并把范围刻意做小：

- **真实主机事实保留在本机**。架构、发行版、磁盘、GPU、工具可见性等只在本机采集，不上传、不入库；公开导出只允许合成数据、抽象路径和审阅后的产品文档。
- **每一步都是显式用户命令，没有静默修改**。当前写路径只有 Doctor 报告和 OpenCode CLI 的四个生命周期命令，没有后台守护进程、没有无人值守升级。
- **状态可校验、可回滚**。下载会核对大小和 SHA-256，归档只允许单一的 `opencode` 可执行文件，二进制在激活前先在暂存目录里报回精确版本；`rollback` 在 current 与上一个 previous 二进制之间切换。
- **能力边界用文字写清**。路线图里没说能做的就一定不能靠措辞暗示实现，也不会悄悄长成通用执行引擎、GUI 或 Agent。

## 现在的三步工作流

1. **用 Doctor 拿事实与建议**。在 Linux 主机上跑 `./scripts/doctor.sh` 或 `./scripts/doctor.sh --recommend`，得到只读快照和确定性 assessment/recommendations。Doctor 不会写、不会装、不会请求凭据。
2. **用显式 OpenCode CLI 命令管理二进制**（可选）。在同一主机上直接运行 `go run ./cmd/omyaipc install|upgrade|rollback|uninstall [--version x.y.z]`。省略 `--version` 走 latest，传入参数则固定精确版本；每一步先做 SHA-256 校验，再激活。
3. **重跑 Doctor 验证，必要时回滚**。生命周期完成后重跑 `./scripts/doctor.sh`，确认事实变化符合预期；跑 `go test ./...` 等共享 Go 门禁确认仍绿。如果结果不满意，对二进制用 `rollback` 切回 previous；对文档或导出问题，只回滚对应提交或导出结果。

## 快速导航

- 产品范围与治理：[PROJECT.md](PROJECT.md)
- 架构与公开、私有数据边界：[docs/architecture.md](docs/architecture.md)
- 分阶段路线图：[docs/roadmap.md](docs/roadmap.md)
- Doctor 契约：[docs/doctor-contract.md](docs/doctor-contract.md)
- 合并来源与出处：[docs/provenance.md](docs/provenance.md)
- 贡献方式：[CONTRIBUTING.md](CONTRIBUTING.md)
- 数据分类：[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)
- 安全政策：[SECURITY.md](SECURITY.md)

## OMyAIPC 是什么

OMyAIPC 是一个 Linux 本地工具工作区和管理契约。长期设计把期望状态、机器事实、确定性计划和执行证据分成可审阅的数据形状，目标是让 AI 工具管理有清楚的隐私边界、用户批准、可验证收据和可回滚记录。当前写路径只限于 OpenCode CLI 二进制的最小生命周期；通用计划、批准、收据和锁定流程尚未实现。

根工作区是 canonical root。公开核心保存可审阅的 Go 校验器、扫描器、Schema、合成夹具和产品文档。私有本地管理保存真实设备观测、工具状态、运行证据和凭据引用。公开导出以 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 为显式边界。`tests/export-allowlist-test.sh` 已经覆盖 dry-run、poison allowlist、私有目录拒绝与导出后 publicscan 通过四个 EXP 案例；最终发布 QA 必须仍然重新跑一次并留下 receipt。

## 现在能做什么

当前实现已经包含：

- `./scripts/doctor.sh`、`./scripts/doctor.sh --json`、`./scripts/doctor.sh --recommend` 和 `./scripts/doctor.sh --json --recommend`。它们只读采集 Linux 主机事实；`--recommend` 只在同一份事实之上附加确定性 assessment/recommendations，不写入机器状态，不安装工具，也不保存真实机器资料。
- 一个只管理 OpenCode CLI 二进制的直接命令入口：

```text
go run ./cmd/omyaipc install [--version x.y.z]
go run ./cmd/omyaipc upgrade [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

`install` 和 `upgrade` 默认从官方 `anomalyco/opencode` GitHub Releases API 解析 latest release；可选的 `--version x.y.z` 只接受对应的精确版本。生命周期只接受唯一的 `opencode-linux-x64.tar.gz` 资产，release 元数据必须包含有效大小和 SHA-256。下载后会同时核对大小和 SHA-256，归档必须严格只含根目录下一个名为 `opencode` 的普通可执行文件。二进制先在暂存目录中运行 `--version`，且报告版本必须与解析出的精确版本一致，之后才会激活。

四个命令都要求 Linux amd64、glibc 和非 root 用户。已安装 OpenCode Desktop、当前用户存在活动的 OpenCode 或 Desktop 进程、或 `$HOME/.local/bin/opencode` 不是 OMyAIPC 管理的激活链接时，操作会被安全门禁阻止。

受管根目录是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`，激活入口是 `$HOME/.local/bin/opencode`。升级只保留一个 previous 二进制；`rollback` 在 current 与 previous 之间切换，不提供多版本历史。`uninstall` 只删除受管根目录和受管激活链接，保留 OpenCode 自身的配置、数据、状态和缓存，也没有 purge 模式。

此外，当前实现还包含：

- `cmd/schema-check`，校验 catalog、desired-manifest、observed-report、canonical-plan、install-receipt 和 install-lock 六类 `schema_version=1` 文档。
- `cmd/publicscan` 和 `internal/publicscan`，检查凭据、身份、IP、绝对机器路径、原始日志和禁止目录。
- 合成夹具、反向夹具和 Go 测试，用于验证数据边界、Schema 约束、Doctor 事实采集和上述 OpenCode CLI 生命周期。
- OpenCode 作为第一 workspace manager，用于阅读、bootstrap 和运行公开检查。bootstrap 后，Codex 和 Claude Code 也可以打开同一 canonical root，阅读文档并运行门禁。

这四个命令是一个范围刻意受限的 OpenCode CLI 二进制管理器，不是已实现的通用 OMyAIPC 执行引擎。Doctor 仍然只读，且不会调用这些命令。

## 新手开始

只在 Linux 主机上执行下面的步骤。路径使用当前工作区，不需要写入真实机器资料。

1. 克隆仓库并进入 canonical root。
2. 先用 OpenCode 阅读本 README、[Doctor 契约](docs/doctor-contract.md)、[架构](docs/architecture.md) 和 [路线图](docs/roadmap.md)。OpenCode 是 OMyAIPC 规划中的第一前置工具和 bootstrap 入口。
3. 在 OpenCode 当时可用的模型中选择一个完成首次阅读或 bootstrap。免费模型可能可用，也可能不可用。可用性、费用、配额和隐私条款由第三方决定，OMyAIPC 不承诺免费、稳定或永久可用。
4. 在本地运行公开检查：

```text
go test ./...
go vet ./...
gofmt -l cmd internal
./scripts/doctor.sh
./scripts/doctor.sh --json
./scripts/doctor.sh --recommend
./scripts/doctor.sh --json --recommend
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/omyaipc-verify-kb.sh
```

5. 如需管理 OpenCode CLI 二进制，只能在满足上述平台和安全门禁的主机上直接运行四个 `go run ./cmd/omyaipc ...` 命令。省略 `--version` 使用 latest，传入参数则固定到精确版本。Doctor 不会生成或执行这些操作。
6. bootstrap 完成后，可以用 Codex 或 Claude Code 继续管理同一工作区。当前它们可用于阅读、审阅和运行检查；它们不能把这个窄范围 OpenCode CLI 管理器扩展成未实现的通用 `plan`、`apply`、Desktop、其他工具、GUI 或 Agent 流程。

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

- 除 OpenCode CLI 二进制外，不会安装、升级、回滚、卸载或配置其他 AI 工具，也不管理 OpenCode Desktop。
- 不会提供通用的 `Schema -> approval -> receipts/install-lock` 执行链。当前 CLI 没有 `plan`、`apply`、审批记录、receipts 或执行 journal。
- 不会提供通用 `verify` 或数据回滚。当前 `rollback` 只切换一个 previous OpenCode 二进制，不回滚配置、数据、状态或缓存。
- 不会提供 purge、后台 daemon 或 unattended upgrade。每个生命周期操作都必须由用户直接运行命令。
- 当前操作会在可检测的失败路径上尝试保持或恢复二进制状态，但不承诺进程崩溃或断电后的事务恢复。
- 不会提供 standalone Linux GUI、embedded Agent 或独立 installer。它们全部是未来阶段。
- 不会提供云端控制面、远程协调或跨组织同步。
- 不会承诺第三方模型免费、可用、兼容或永久存在。
- 不会支持 macOS、Windows 或任何跨平台 CI。

## 隐私、公开导出与回滚

公开核心和私有本地管理属于同一 canonical root 的两个边界。公开核心只允许可公开复现的源代码、Schema、合成数据、扫描器和审阅后的文档。真实 observed report、工具版本和路径、原始日志、会话、凭据、代理值与回滚证据留在私有本地管理，不进入公开导出。

`governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 是当前公开导出的显式边界，并由 `tests/export-allowlist-test.sh` 覆盖。最终发布 QA 必须再次跑 EXP-001 到 EXP-004 并把 receipt 留在私有证据根。

当前可用的 OMyAIPC `rollback` 仅属于 OpenCode CLI 二进制管理器。它在受管根目录里交换 current 与唯一的 previous 二进制，不是 Schema 驱动的计划回滚，也不回滚 OpenCode 的配置、数据、状态或缓存。当前 CLI 没有 approval、receipts、install-lock 或 journal，也不提供崩溃事务保证。

通用执行流程仍是未来工作。它必须先通过 Schema，再取得用户批准，然后为每一步写 receipts，完成 verify，失败时依据 install-lock 和依赖逆序 rollback。文档或导出变更发生问题时，只回滚对应提交或导出结果，不改写历史，不使用破坏性的 reset。

运维经验必须按 `logs/` 只增不改的规则记录。可复用内容按 logs -> knowledge -> declarative proposal 晋升。提案必须人工审阅并签名，永远不允许自治代码变更。

## 贡献

先读 [PROJECT.md](PROJECT.md)、[SECURITY.md](SECURITY.md) 和 [CONTRIBUTING.md](CONTRIBUTING.md)。贡献只使用合成数据、抽象路径和可公开复现的测试，不提交凭据、身份、真实主机事实、原始日志或私有目录。

文档改动属于 docs-only TDD 豁免，因为它没有生产行为变化。贡献者仍需用确定性的内容断言检查必需标题、状态边界、Linux-only 约束、模型说明和链接，并运行 publicscan、知识库检查以及共享 Go 门禁。未实现能力必须标成 roadmap，不能靠文字暗示为当前支持。

### 社区期待

- **在多种 Linux mini-PC 上实测**。不同发行版、内核、GPU、磁盘布局会暴露新的兼容性边界，欢迎在你自己的主机上跑 Doctor 和 OpenCode CLI 生命周期，把可复现的环境细节带上 issue 一起讨论。
- **报告可复现的兼容性发现**。合成主机快照、抽象路径和反例夹具是表达发现的语言，避免真实主机数据进入仓库；先讨论再按 Schema 与门禁提交。
- **贡献审阅过的工具适配或文档**。新工具适配用合成夹具和反例夹具验证边界；产品文档遵守 Linux-only 约束、事实边界与未来阶段的清晰区分，需要 reviewer 签字。
- **凭据、真实主机事实和私有目录绝不提交**。凭据留在本机工具配置（`mode 600`），observed report、原始日志、IP、绝对机器路径与会话内容都不进入仓库或公开导出，详见 [SECURITY.md](SECURITY.md) 与 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 路线图

路线图按进入条件、交付物、退出条件和依赖关系组织，见 [docs/roadmap.md](docs/roadmap.md)。canonical root、public export、Doctor advice 和最小 OpenCode CLI 四命令生命周期已有实现。已完成的生命周期切片只管理一个工具的 Linux x64 二进制；同一 Go engine 的多会员 `check`、`discover`、`plan`、`apply`、`verify`、基于收据与锁的 `rollback`，以及沉淀、自演进、Linux GUI、受治理的 embedded Agent 和社区发布仍是未来工作。

OMyAIPC 是 Linux-only forever 的本地项目。它不承诺跨平台版本，也不承诺模型、云服务或无人值守升级。
