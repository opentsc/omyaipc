# OMyAIPC（中文优先 AI PC 工具管理孵化项目）

> 当前迭代只交付公开安全的文档、扫描器与合成夹具。生产级安装、跨平台支持、永久免费令牌都不在本阶段承诺范围。

OMyAIPC 的目标是检查 AI PC 环境的期望状态与观测状态，形成可审阅、可回滚的确定性计划，并以可重复的方式管理明确声明的工具配置。首个公开迭代只验证数据边界、贡献流程、Schema 与扫描器，再逐步增加能力。

## 当前范围

当前迭代对外提供的内容：

- 严格 JSON Schema（`schema_version=1`）：catalog、desired-manifest、observed-report、canonical-plan、install-receipt、install-lock 六类文档，附合成与反向测试夹具。
- 公开安全扫描器 `cmd/publicscan` 与 `internal/publicscan`，自动阻断凭据、身份、机器路径、原始日志与禁止目录。
- `cmd/schema-check` 用于在提交前对每份 JSON 文档执行结构、安全与依赖校验。
- 治理与流程文件：`PROJECT.md`、`CONTRIBUTING.md`、`SECURITY.md`、`DATA-CLASSIFICATION.md`、`CODE_OF_CONDUCT.md`、`CHANGELOG.md`。
- 架构说明 [`docs/architecture.md`](docs/architecture.md) 与路线图 [`docs/roadmap.md`](docs/roadmap.md)。

当前迭代不提供的内容：

- 真实机器清单、原始日志、凭据、远程服务、无人值守安装。
- 永久免费模型或令牌、跨组织同步、后台守护、跨平台适配承诺。

## 克隆后立即可做的 OpenCode 快速预览

本仓库克隆后不安装任何运行时依赖即可离线预览文档、跑通 Schema 与扫描器。OpenCode 或其它本地 IDE / LLM 助手可以承担文档阅读与 JSON 检查辅助，但本仓库内没有任何 LLM 接入，OpenCode 只作为阅读与起草工具被使用。

```text
go test ./...
go run ./cmd/publicscan README.md
go run ./cmd/publicscan docs/architecture.md
go run ./cmd/publicscan docs/roadmap.md
go run ./cmd/schema-check manifest  fixtures/schema/desired-manifest.json
go run ./cmd/schema-check observed fixtures/schema/observed-report.json
go run ./cmd/schema-check plan     fixtures/schema/canonical-plan.json
go run ./cmd/schema-check receipt  fixtures/schema/install-receipt.json
go run ./cmd/schema-check lock     fixtures/schema/install-lock.json
go run ./cmd/schema-check catalog  fixtures/schema/catalog.json
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
./scripts/verify-kb.sh --release
```

OpenCode 在本仓库内允许做的事情：

- 阅读 `README.md`、`docs/architecture.md`、`docs/roadmap.md`、`fixtures/schema/*.json`，理解数据形状与目录。
- 起草 `desired-manifest.json` 草稿，但草稿仍需 `cmd/schema-check` 校验后才进入计划阶段。
- 解释 `cmd/publicscan` 的告警，定位违规文件与字段。

OpenCode 不被允许做的事情：

- 代替 Go 引擎直接执行 install、upgrade、uninstall。
- 生成或保存真实 `observed-report.json` 到公开仓库。
- 写入真实凭据、私有路径或本机绝对路径。

## 临时与可选的免费模型说明

公开演示可能在受限场景下借用第三方测试期或试用期的免费模型端点，仅服务于当前克隆的离线预览，不构成本项目的服务承诺：

- 任何端点的可用性、配额、计费与隐私策略由第三方决定，OMyAIPC 不为其提供担保。
- 不在文档、Schema、夹具中保存真实令牌；模型接入只用 `env:<NAME>` 形式的占位引用，例如 `env:<redacted>`。
- 当第三方停止免费提供、要求付费或改变条款时，OMyAIPC 的公开仓库不承诺保持兼容、不承诺迁移路径，也不提供替代实现。

## 安全的工具管理做法

工具管理全部基于公开 Schema 与本地校验，而不是后台守护或远程命令：

1. 用 `desired-manifest.json` 表达期望状态：`state` 取 `present` 或 `absent`、`trust` 限制为 `reference-only` 或 `verified`、能力列表来自固定集合、`secret_refs` 只写 `env:NAME`、`keychain:NAME`、`secret:NAME` 这类命名引用。
2. 用 `observed-report.json` 描述本机观测；它由本机 agent 离线生成并写入私有证据根，绝不复制到公开仓库。
3. 用 `canonical-plan.json` 把期望与观测对齐成确定性步骤，依赖关系与 `manifest_digest`、`observed_digest` 在 Schema 层固定。
4. 用 `install-receipt.json` 与 `install-lock.json` 记录执行结果、版本与摘要锁，作为回滚依据。
5. 提交前对每个文档跑 `cmd/schema-check`，对工作树与历史提交跑 `cmd/publicscan` 与 `scripts/scan-all-commit-trees.sh`。

Schema 强制约束：

- 未知字段、重复键、重复 ID、未知能力、未知动作都会被拒绝。
- 信任等级只接受 `reference-only` 与 `verified`；`allow-all`、`admin`、`trusted`、`unsafe`、`unrestricted`、`untrusted` 等弱化写法被禁止。
- `command`、`commands`、`exec`、`execute`、`hook`、`hooks`、`install_command`、`postinstall`、`preinstall`、`run`、`script`、`shell` 等内联执行字段被禁止出现在 Schema 中。
- secret-like 字面量会被正则识别并拒绝；秘密只能以命名引用形式进入。

## 当前已验证的 Schema 与扫描器

以下断言由仓库内 `go test ./...` 覆盖，且只针对合成夹具：

- `desired-manifest`、`observed-report`、`canonical-plan`、`install-receipt`、`install-lock`、`catalog` 六类文档支持 `schema_version=1`。
- Provenance 摘要必须为 `sha256:<hex64>`，引用必须使用 `builtin:`、`reference:` 或 `https://` 前缀，不允许本地绝对路径或 `file:`。
- 公开扫描器把凭据、身份、IP、机器路径、原始日志与 `.git`、`.omo`、`.evidence`、`logs`、`inventory.md`、`backups`、`runtime`、`local-state` 等目录列入禁止类别；对 `fixtures/public-unsafe` 与 `fixtures/repo-unsafe-history` 必须报错。

完整决策见 [`docs/architecture.md`](docs/architecture.md)，后续计划见 [`docs/roadmap.md`](docs/roadmap.md)。

## 安全边界

公开仓库只接受可公开复现的源代码、测试与经过审阅的文档。设备状态、认证材料和运行证据属于私有数据，详见 [`DATA-CLASSIFICATION.md`](DATA-CLASSIFICATION.md)。提交前请运行：

```text
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
```

如果扫描发现凭据、身份、机器路径、原始日志或禁止目录，提交必须停止。OMyAIPC 处于孵化阶段，安全扫描只是发布门槛之一，不等于无人值守安全保证，也不代表 OpenTSC 的背书。
