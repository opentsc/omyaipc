# OMyAIPC 架构说明

本文档说明 OMyAIPC 的两条数据边界：公开仓库中的框架，以及只在本机保留的本地状态。它也说明执行阶段为何由确定性 Go 引擎承担，而 OpenCode 只作为可选的辅助阅读与起草工具。

## 公开框架（Public Framework）

公开仓库是项目唯一可被外部审计的载体。它包含：

- Schema 契约：`schema_version=1`，覆盖 catalog、desired-manifest、observed-report、canonical-plan、install-receipt、install-lock 六类文档。
- 校验器：`internal/schema`、`internal/config`、`internal/catalog` 在解码时执行严格检查，拒绝未知字段、重复键、弱化信任、内联执行字段以及 secret-like 字面量。
- 扫描器：`internal/publicscan` 与 `cmd/publicscan`，对提交树与全部历史执行凭据、身份、IP、机器路径、原始日志与禁止目录扫描。
- 治理与流程文件：`PROJECT.md`、`CONTRIBUTING.md`、`SECURITY.md`、`DATA-CLASSIFICATION.md`、`CODE_OF_CONDUCT.md`、`CHANGELOG.md`。
- 合成夹具：`fixtures/schema/*`、`fixtures/public-safe`、`fixtures/public-unsafe`、`fixtures/repo-unsafe-history`，用于正向与反向回归。
- 文档：`README.md`、`docs/architecture.md`（本文档）、`docs/roadmap.md`，以及 `docs/decisions/`、`docs/evidence/` 的目录索引。

公开仓库的硬约束（任一违反都阻断提交）：

- 不允许凭据、令牌、私钥或认证响应进入任何文本。
- 不允许真实用户名、主机名、私有 IP 或本地绝对路径；占位符只接受 `<redacted>`、`<user>`、`<hostname>`、`<home>`、`<private-ip>`、`<placeholder>` 等抽象形式，或 `example-user`、`fixture-host`、`example.invalid` 这类合成值。
- 不允许 `.git`、`.omo`、`.evidence`、`logs`、`inventory.md`、`backups`、`runtime`、`local-state` 等私有目录，以及 `.log`、`.jsonl` 形式的原始日志进入提交树。
- 不允许内联 shell、远程拉取脚本、未审计命令进入 Schema。

## 私有本地状态（Private Local State）

以下内容只应保留在用户本机的私有证据根，不写入也不复制到公开仓库：

- 真实 `observed-report.json`：记录本机工具安装状态、版本、路径与能力。
- 真实工具清单、版本快照、回滚点与历史变更。
- 凭据、私有 API 令牌、密钥、SSH 配置、登录会话。
- 主机名、用户名、私有 IP、磁盘路径、代理配置、下载缓存目录。
- 运行日志、错误截图、调试工件、模型调用记录、IDE 缓存与会话历史。

`.gitignore` 已显式排除 `.env`、`.env.*`、`*.log`、`*.jsonl`、`.omo/`、`.evidence/`、`evidence/`、`logs/`、`inventory.md`、`backups/`、`runtime/`、`local-state/`、`dist/`、`tmp/`。`DATA-CLASSIFICATION.md` 把数据分为 Public、Redacted、Private、Secret 四类，公开仓库只接受 Public 与经过审阅的 Redacted。

私有证据根通过环境变量 `OMYAIPC_EVIDENCE_DIR` 接入扫描与集成测试；该目录不进入任何提交。

## 确定性执行（Deterministic Executor）

公开仓库只提供校验与计划生成，不直接执行修改。执行由本机 Go 引擎承担，保证：

- 所有步骤来自已签名的 `canonical-plan.json`，顺序、依赖、`manifest_digest`、`observed_digest` 在 Schema 层固定。
- 每一步产出 `install-receipt.json`，记录 `plan_digest`、动作、状态、`secret_refs`，便于跨机器对账与回滚。
- `install-lock.json` 锁定最终成员版本与摘要，回滚时按锁定值反向比对。
- 引擎只调用本机命名引用形式的凭据来源（`env:NAME`、`keychain:NAME`、`secret:NAME` 三种前缀），不接触也不保存任何明文。

确定性指：

- 给定同一份 `desired-manifest.json` 与 `observed-report.json`，多次产出同一份 `canonical-plan.json`。
- 给定同一份 `canonical-plan.json` 与相同的本地环境，多次执行得到可对账的 receipt 与 lock。
- 不引入不可重现的随机、隐式远程拉取或后台守护。

## 可选的 OpenCode 辅助（Optional OpenCode Guide）

OpenCode 或其它本地 IDE / LLM 助手只用于辅助阅读与起草，不参与执行：

- 阅读 `README.md`、`docs/architecture.md`、`docs/roadmap.md` 与 `fixtures/schema/*.json`，理解数据形状。
- 起草 `desired-manifest.json` 草稿，但仍需 `cmd/schema-check` 校验后才进入计划阶段。
- 解释 `cmd/publicscan` 的告警，定位违规文件与字段。

OpenCode 不被允许：

- 代替 Go 引擎直接执行 install、upgrade、uninstall。
- 生成或保存真实 `observed-report.json` 到公开仓库。
- 写入真实凭据、私有路径或本地绝对路径。

如果 OpenCode 或其它助手在起草时引入了 `command`、`commands`、`exec`、`execute`、`hook`、`hooks`、`install_command`、`postinstall`、`preinstall`、`run`、`script`、`shell` 等内联执行字段，Schema 解码阶段会立即拒绝。

## 数据流概览

```text
desired-manifest.json   observed-report.json
        │                       │
        └─────► Go plan ◄───────┘
                 │
                 ▼
        canonical-plan.json
                 │
                 ▼
        本机 Go 引擎执行（确定性）
                 │
                 ├─► install-receipt.json（每步）
                 └─► install-lock.json（最终）

公开仓库：Schema、校验器、扫描器、合成夹具、文档。
私有证据根：observed-report、receipt、lock、运行日志（不提交）。
```

## 与 OpenCode 的边界

- 公开仓库内 OpenCode 的可见产物只有文档与 Schema 夹具；它读取的内容已经被扫描器与 Schema 校验器约束。
- 当 OpenCode 用于本机离线预览时，其配置文件、缓存与对话历史不得复制到公开仓库，属于私有证据。
- 任何由 OpenCode 起草的 JSON 都必须再经过 `cmd/schema-check` 与 `cmd/publicscan`，否则不得视为可用计划。

## 后续演进

阶段 0（当前迭代）只交付文档、Schema 与扫描器；阶段 1 起将引入只读 `discover` 与 `plan`，阶段 2 接入完整 apply、verify、rollback 引擎，详见 [`docs/roadmap.md`](roadmap.md)。