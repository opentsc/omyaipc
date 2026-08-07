# OMyAIPC，中文主入口

> OMyAIPC 是面向 Linux AI mini-PC 的本地工具工作区。当前版本提供只读 Doctor 事实报告，以及在 `--recommend` 下的确定性 assessment/recommendations、公开安全扫描、严格 Schema 校验和合成夹具。安装、计划、执行、GUI 与 Agent 仍按路线图推进。

**平台边界已经锁定：Linux only forever。** OMyAIPC 永远不支持 macOS 或 Windows，也不建立跨平台 CI。本文是中文主入口，完整英文版见 [`README.en.md`](README.en.md)。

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

OMyAIPC 是一个 Linux 本地工具工作区和管理契约。它把期望状态、机器事实、确定性计划和执行证据分成可审阅的数据形状，目标是让 AI 工具管理有清楚的隐私边界、用户批准、可验证收据和可回滚记录。

根工作区是 canonical root。公开核心保存可审阅的 Go 校验器、扫描器、Schema、合成夹具和产品文档。私有本地管理保存真实设备观测、工具状态、运行证据和凭据引用。公开导出以 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 为显式边界。`tests/export-allowlist-test.sh` 已经覆盖 dry-run、poison allowlist、私有目录拒绝与导出后 publicscan 通过四个 EXP 案例；最终发布 QA 必须仍然重新跑一次并留下 receipt。

## 现在能做什么

当前实现已经包含：

- `./scripts/doctor.sh`、`./scripts/doctor.sh --json`、`./scripts/doctor.sh --recommend` 和 `./scripts/doctor.sh --json --recommend`。它们只读采集 Linux 主机事实；`--recommend` 只在同一份事实之上附加确定性 assessment/recommendations，不写入机器状态，不安装工具，也不保存真实机器资料。
- `cmd/schema-check`，校验 catalog、desired-manifest、observed-report、canonical-plan、install-receipt 和 install-lock 六类 `schema_version=1` 文档。
- `cmd/publicscan` 和 `internal/publicscan`，检查凭据、身份、IP、绝对机器路径、原始日志和禁止目录。
- 合成夹具、反向夹具和 Go 测试，用于验证数据边界、Schema 约束和 Doctor 事实采集。
- OpenCode 作为第一 workspace manager，用于阅读、bootstrap 和运行公开检查。bootstrap 后，Codex 和 Claude Code 也可以打开同一 canonical root，阅读文档并运行门禁。

当前版本没有执行安装、升级、卸载或配置工具的 OMyAIPC 引擎。OpenCode、Codex 和 Claude Code 的 workspace manager 角色不等于它们可以绕过 Schema 或替代未来的 Go engine。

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

5. bootstrap 完成后，可以用 Codex 或 Claude Code 继续管理同一工作区。当前它们可用于阅读、审阅和运行检查，不可执行 OMyAIPC 尚未实现的 install、apply、upgrade、uninstall、GUI 或 Agent 流程。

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

Doctor 默认不会把 facts 变成计划，不会请求、读取或保存凭据，也不会修改本机；`--recommend` 只输出确定性 assessment/recommendations，`user-approved plan` 仍然是未来阶段。

## 推荐模型顺序

管理模型顺序必须可配置。用户意图定义的推荐是：首选管理模型为 **GPT-5.6 Terra Fast 或 Kimi K3**，**GLM-5.2** 作为 fallback。这个顺序只表达配置建议，不表示仓库捆绑访问、免费额度或永久可用性。

首次 bootstrap 可以使用 OpenCode 当时可用的免费模型。第三方可以随时改变可用性、费用、配额、地区和隐私条款，项目对此不作保证。任何凭据都只能保留在本机工具配置中，公开文档只使用抽象占位符。

## 现在还不会做什么

- 不会安装、升级、卸载或配置 AI 工具。
- 不会执行 `apply`、`verify` 或 `rollback`，也没有 unattended upgrade。
- 不会提供 `user-approved plan` 生成。
- 不会提供 standalone Linux GUI、embedded Agent 或独立 installer。它们全部是未来阶段。
- 不会提供云端控制面、远程协调、跨组织同步或后台守护。
- 不会承诺第三方模型免费、可用、兼容或永久存在。
- 不会支持 macOS、Windows 或任何跨平台 CI。

## 隐私、公开导出与回滚

公开核心和私有本地管理属于同一 canonical root 的两个边界。公开核心只允许可公开复现的源代码、Schema、合成数据、扫描器和审阅后的文档。真实 observed report、工具版本和路径、原始日志、会话、凭据、代理值与回滚证据留在私有本地管理，不进入公开导出。

`governance/public-export-allowlist.txt` 与 `scripts/export-public.sh` 是当前公开导出的显式边界，并由 `tests/export-allowlist-test.sh` 覆盖。最终发布 QA 必须再次跑 EXP-001 到 EXP-004 并把 receipt 留在私有证据根。

当前没有可执行变更，因此没有可使用的 OMyAIPC rollback。长期执行流程必须先通过 Schema，再取得用户批准，然后为每一步写 receipts，完成 verify，失败时依据 install-lock 和依赖逆序 rollback。文档或导出变更发生问题时，只回滚对应提交或导出结果，不改写历史，不使用破坏性的 reset。

运维经验必须按 `logs/` 只增不改的规则记录。可复用内容按 logs -> knowledge -> declarative proposal 晋升。提案必须人工审阅并签名，永远不允许自治代码变更。

## 贡献

先读 [PROJECT.md](PROJECT.md)、[SECURITY.md](SECURITY.md) 和 [CONTRIBUTING.md](CONTRIBUTING.md)。贡献只使用合成数据、抽象路径和可公开复现的测试，不提交凭据、身份、真实主机事实、原始日志或私有目录。

文档改动属于 docs-only TDD 豁免，因为它没有生产行为变化。贡献者仍需用确定性的内容断言检查必需标题、状态边界、Linux-only 约束、模型说明和链接，并运行 publicscan、知识库检查以及共享 Go 门禁。未实现能力必须标成 roadmap，不能靠文字暗示为当前支持。

## 路线图

路线图按进入条件、交付物、退出条件和依赖关系组织，见 [docs/roadmap.md](docs/roadmap.md)。大方向是：先稳定 canonical root 与 public export，再让 Doctor 提供确定性 assessment/recommendations，接着实现 OpenCode-first 生命周期和同一 Go engine 的 check、discover、plan、apply、verify、rollback，之后才考虑沉淀、自演进、Linux GUI、受治理的 embedded Agent 和社区发布。

OMyAIPC 是 Linux-only forever 的本地项目。它不承诺跨平台版本，也不承诺模型、云服务或无人值守升级。