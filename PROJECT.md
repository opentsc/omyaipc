# OMyAIPC 项目说明

> OMyAIPC 是本 canonical root 中的 Linux-only forever AI 工具工作区项目。中文 README 是主入口，完整英文说明见 [README.en.md](README.en.md)。本文件只把当前已验证范围写成当前能力，未实现内容统一放在 [docs/roadmap.md](docs/roadmap.md)。

## 项目陈述

OMyAIPC 面向 Linux AI mini-PC，提供一个公开核心和一个私有本地管理边界。公开核心保存可审阅的 Schema、Go 校验器、公开扫描器、合成夹具和文档。私有本地管理保存真实设备观测、工具状态、运行证据、回滚材料和凭据引用。两者属于同一个 canonical root，但不能混合导出。

长期目标是让 AI 工具管理成为可检查、可批准、可验证、可回滚的本地契约，而不是由助手自由改写本机状态。OMyAIPC 永远只支持 Linux，不支持 macOS 或 Windows，也不建设跨平台 CI。

## 当前范围

当前已实现并由仓库测试覆盖的范围：

- 只读 `scripts/doctor.sh`，支持文本、`--json` 输出，以及在 `--recommend` 下附加 deterministic assessment/recommendations。它报告 Linux 支持状态、系统、CPU、内存、swap、存储、GPU、登记工具命令可见性、Git、Go、网络、代理存在状态和整体采集状态。
- Doctor 默认不写机器状态、不保存真实主机资料、不读取或保存凭据、不安装工具；`--recommend` 只在同一份 facts 上附加 deterministic assessment/recommendations，`user-approved plan` 仍未实现。`tests/doctor-test.sh` 用合成夹具验证 Linux、非 Linux、offline、无 GPU 和 NVIDIA、AMD、Intel GPU 情况。
- `cmd/omyaipc` 和 `internal/opencode` 提供一个只管理 OpenCode CLI 二进制的最小生命周期：

```text
go run ./cmd/omyaipc install [--version x.y.z]
go run ./cmd/omyaipc upgrade [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

省略 `--version` 时，`install` 和 `upgrade` 通过官方 `anomalyco/opencode` GitHub Releases API 选择 latest；传入 `--version x.y.z` 时只接受精确版本。release 必须提供唯一的 `opencode-linux-x64.tar.gz`、有效大小和 SHA-256。下载会校验大小与 SHA-256，严格归档只能包含根目录下一个普通可执行 `opencode` 文件。暂存二进制在隔离目录中执行 `--version`，且必须报告精确版本后才能激活。

所有生命周期命令要求 Linux amd64、glibc 和非 root 用户。已安装 OpenCode Desktop、活动的同用户 OpenCode 或 Desktop 进程、以及不受管的 `$HOME/.local/bin/opencode` 激活入口都会阻止操作。受管根目录是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`。升级保留一个 previous 二进制，`rollback` 只交换 current 与 previous。`uninstall` 删除受管根目录与受管激活链接，但保留 OpenCode 配置、数据、状态和缓存；当前没有 purge。

当前范围还包括：

- `schema_version=1` 的六类严格 JSON 文档：catalog、desired-manifest、observed-report、canonical-plan、install-receipt、install-lock。未知字段、重复键、弱化信任、内联执行字段和 secret-like 字面量由 Schema 层拒绝。
- `cmd/schema-check` 与 `internal/schema`、`internal/config`、`internal/catalog` 的结构、安全和依赖检查。
- `cmd/publicscan` 与 `internal/publicscan` 对凭据、身份、IP、绝对机器路径、原始日志和禁止根目录执行检查。
- 合成正向与反向夹具、Go 测试、公开安全脚本、知识库检查、架构说明、Doctor 契约、路线图和 provenance 记录。
- OpenCode 是第一 workspace manager，用于阅读、bootstrap 和公开检查。bootstrap 后，Codex 与 Claude Code 是受支持的 workspace manager，可审阅同一 canonical root 并运行门禁。它们不是当前的 OMyAIPC 执行引擎。

当前没有通用 `plan`、`apply`、approval、receipts、install-lock 执行、journal、daemon 或 crash-transaction guarantee。最小 CLI 不管理 Desktop 或其他工具，不提供通用 `verify`、配置或数据回滚、unattended upgrade，也不是未来 Schema 驱动的多会员 Go engine。

## 使命

- 把期望状态、机器事实、计划和证据分开，让每一层都能被审阅。
- 用公开 Schema 和扫描器阻断凭据、身份、真实路径、原始日志和禁止目录进入 public export。
- 先用合成数据证明规则，再在 Linux-only 边界内实现本地生命周期管理。
- 把 OpenCode first bootstrap、Codex 和 Claude Code 的 workspace manager 角色放在清楚的治理边界内。
- 让长期沉淀沿着 `logs -> knowledge -> declarative proposal -> human review/signing` 发展，禁止自治代码变更。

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

当前 Go 表面包含 Schema checker、public scanner、测试，以及 `cmd/omyaipc` 与 `internal/opencode` 的最小 OpenCode CLI 二进制生命周期。后者是四个直接命令，不消费 canonical plan，也不产生 approval、receipts、install-lock 或 journal。Doctor 仍是独立的只读 shell 事实采集器。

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

canonical root 的 public core 与 private local management 由 allowlist 分隔。当前公开导出使用 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh`，由 `tests/export-allowlist-test.sh` 覆盖 EXP-001 到 EXP-004。最终发布 QA 必须再次跑同一个测试并把 receipt 留在私有证据根。

真实 observed report、工具版本、机器路径、原始日志、会话、代理值、凭据和执行证据只留在私有本地管理。公开导出只能包含经过审阅的源代码、Schema、合成夹具和文档。详细分类见 [DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)，来源与合并记录见 [docs/provenance.md](docs/provenance.md)。

## 治理、沉淀与回滚

canonical private root 继续遵守本地 AGENTS 与 aitools-maintenance 私有根约定：版本、路径、端口只认 `inventory.md`，同一事实只有一个 owner，`logs/` 只增不改，凭据绝不入库，结构变更后运行知识库检查；公开读者只需要遵循 [docs/architecture.md](docs/architecture.md) 与 [CONTRIBUTING.md](CONTRIBUTING.md) 中的公开边界和贡献门禁。

可复用经验按 `logs -> knowledge -> declarative proposal` 晋升。提案必须人工审阅并签名，永远不允许自治代码变更。当前可执行的 `rollback` 只在 OpenCode CLI 的 current 与一个 previous 二进制之间切换，不回滚配置、数据、状态或缓存，也不代表通用 receipt、verify、lock 回滚已经实现。未来通用变更必须留下 receipt、verify 和 rollback 依据；坏的导出或提交优先在提交前停止，已经提交的坏变更只回滚相关提交，不改写历史，不用破坏性的 reset。

## 贡献

贡献前先读 [README.md](README.md)、[SECURITY.md](SECURITY.md)、[DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md) 和 [CONTRIBUTING.md](CONTRIBUTING.md)。只使用合成数据、抽象路径和可公开复现的测试。不要提交凭据、身份、真实主机事实、原始日志、私有目录或未经 allowlist 审阅的导出内容。

文档改动属于 docs-only TDD 豁免，因为没有生产行为变化。文档贡献仍需用确定性的内容断言验证状态边界、Linux-only 规则、模型说明、Doctor 当前事实和链接，并运行 publicscan、知识库检查与共享 Go 门禁。

## 路线图

完整的阶段进入条件、交付物、退出条件和依赖关系见 [docs/roadmap.md](docs/roadmap.md)：

- 阶段 0：root 与 public export stabilization，当前文档和最终导出 QA 门禁。
- 阶段 1：Doctor deterministic assessment 和 recommendations（`--recommend`）。
- 阶段 2：仅最小 OpenCode CLI 四命令二进制生命周期切片已完成；更广的 OpenCode-first bootstrap 与 declared-tools 生命周期仍待完成。
- 阶段 3：未来的多会员 Go engine 实现 check、discover、plan、apply、verify、基于 receipts/install-lock 的 rollback。
- 阶段 4：治理化沉淀与自演进，只能从 logs 产生声明式提案，必须人工审阅和签名。
- 阶段 5：使用同一 Go core 的 standalone Linux GUI。
- 阶段 6：不能绕过 Schema、approval、receipts、verify、rollback 的 embedded Agent。
- 阶段 7：Linux-only community release。

## 许可和出处

项目许可见 [LICENSE](LICENSE)。公开来源、合并范围和 canonical root 的权威关系见 [docs/provenance.md](docs/provenance.md)。
