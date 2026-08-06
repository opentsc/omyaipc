# OMyAIPC 路线图

本文档列出 OMyAIPC 从占位项目到完整生命周期管理的演进计划。每一阶段都有明确的进入条件、交付物与退出条件；只有当前阶段的退出条件全部满足后，才进入下一阶段。路线图覆盖初始文档与发布技能、只读管理、Go 引擎完整生命周期、扩展成员与平台四个阶段。

## 阶段 0：初始文档与发布技能（当前迭代）

目标：建立可公开审计的项目骨架，让外部审阅者只通过克隆即可理解数据边界、目录形状与交付物。

进入条件：仓库为空或仅含最小治理文件。

交付物：

- `README.md`：当前范围、克隆后立即可做的 OpenCode 预览、临时与可选免费模型说明、安全的工具管理做法、当前已验证的 Schema 与扫描器，以及指向架构与路线图的链接。
- `docs/architecture.md`：公开框架与私有本地状态的两条边界，以及确定性执行与可选 OpenCode 辅助的角色划分。
- `docs/roadmap.md`：本文档。
- 已冻结的十成员 catalog：`opencode`、`claude`、`codex`、`paperclip`、`workbuddy`、`ulw`、`pi`、`ollama`、`comfyui`、`paseo`。
- 合成夹具：`fixtures/schema/*`、`fixtures/public-safe`、`fixtures/public-unsafe`、`fixtures/repo-unsafe-history`。
- `cmd/publicscan` 与 `cmd/schema-check`，以及 `scripts/qa-public-safety.sh`、`scripts/scan-all-commit-trees.sh`、`scripts/qa-public-safety-test.sh`。

退出条件：

- `go test ./...` 全部通过。
- `./scripts/qa-public-safety.sh fixtures/public-safe` 通过，且对 `fixtures/public-unsafe`、`fixtures/repo-unsafe-history` 必须报错。
- `./scripts/scan-all-commit-trees.sh` 对当前仓库的全部可达提交通过。
- 公开仓库内不存在凭据、身份、机器路径、原始日志或禁止目录。

不在本阶段承诺：永久免费令牌、跨平台支持、生产级安装能力、跨组织同步、后台守护。

## 阶段 1：只读管理

目标：在不修改本机状态的前提下，让用户能够审阅期望与观测的差距。

进入条件：阶段 0 退出条件全部满足。

交付物：

- 只读 `discover` 子命令：调用本机 agent 离线生成 `observed-report.json`，写入私有证据根，绝不复制到公开仓库。
- 只读 `plan` 子命令：合并 `desired-manifest.json` 与本机 `observed-report.json`，产出 `canonical-plan.json`。
- 只读 `check` 子命令：对单份 Schema 文档执行与 `cmd/schema-check` 相同的校验，方便 IDE 之外的手工复核。
- 阶段 1 集成测试夹具，覆盖 discover 与 plan 对合成 `observed-report.json` 的可复现性。

退出条件：

- `discover`、`plan`、`check` 三个子命令对合成夹具可复现，且对全部历史提交回放仍能产出同一份 plan。
- 公开仓库内仍然只出现 Schema、夹具与文档；真实观测、receipt、lock 一律留在私有证据根。
- 公开扫描器与 `cmd/schema-check` 对新提交继续通过。
- `docs/decisions/`、`docs/evidence/` 中新增对应的阶段 1 决策与证据索引。

不在本阶段承诺：任何写操作、回滚能力、跨主机同步。

## 阶段 2：Go 引擎完整生命周期

目标：由同一份 Go 引擎承载 `check`、`discover`、`plan`、`apply`、`verify`、`rollback` 六步，保证确定性。

进入条件：阶段 1 退出条件全部满足。

交付物：

- `apply` 子命令：按 `canonical-plan.json` 顺序执行，每步产出 `install-receipt.json`，最终产出 `install-lock.json`。
- `verify` 子命令：把当前观测与 `install-lock.json` 比对，输出差异摘要。
- `rollback` 子命令：以 `install-lock.json` 为基准，按依赖反向回退到上一锁定版本，产出对应的 receipt。
- 单一二进制入口（暂名 `omyaipc`），将 `cmd/publicscan` 与 `cmd/schema-check` 的能力吸收进来。
- 端到端夹具：完整 `check → discover → plan → apply → verify → rollback` 闭环的合成数据。

退出条件：

- 对合成夹具的完整闭环可重复运行，且多次运行同一份 plan 产出可对账的 receipt 与 lock（成员 ID、版本、摘要一致）。
- 公开仓库仍不引入任何内联执行字段、本地路径或真实凭据；扫描器对全部历史提交通过。
- 私有证据根与公开仓库的边界保持不变；`secret_refs` 仍只允许命名引用形式。
- `docs/architecture.md` 更新到包含完整生命周期数据流，`docs/decisions/` 增补阶段 2 决策记录。

不在本阶段承诺：远程协调、跨账户共享、无人值守自动升级。

## 阶段 3：扩展成员与平台

目标：在保持数据边界与确定性约束的前提下，覆盖更多成员与更多主机平台。

进入条件：阶段 2 退出条件全部满足，且前十成员在合成夹具与至少一个本机环境完成端到端验证。

交付物：

- 在 catalog 中按冻结顺序追加新成员 ID（保持十成员封顶约束，新增以替换形式登记，并通过 schema-check 校验）。
- 平台矩阵条目：每个成员标注当前已验证的安装、升级、卸载路径，路径仍使用占位符形式（例如 `<home>/<user>/state`），不写入真实绝对路径。
- 跨平台 CI：在 Linux 之外的目标平台跑 Schema、扫描器与合成夹具的子集。
- 新成员对应的合成 `desired-manifest.json`、`observed-report.json`、`canonical-plan.json` 夹具。

退出条件：

- 每个新成员至少有对应的合成夹具，并被 `cmd/schema-check` 与 `cmd/publicscan` 接受。
- 跨平台 CI 至少覆盖一个新平台的基础生命周期，且对历史提交与夹具的扫描全部通过。
- `DATA-CLASSIFICATION.md`、`SECURITY.md`、`README.md`、`docs/architecture.md`、`docs/roadmap.md` 与新成员和新平台同步更新。
- `docs/decisions/` 中记录成员与平台扩展的决策与不兼容性评估。

不在本阶段承诺：保证所有新成员的商业可用性、提供 SLA、支持私有镜像之外的离线安装。

## 不在路线图上的事项

为避免暗示超出当前能力的承诺，以下内容明确不在路线图内：

- 永久免费模型或令牌；任何对第三方免费端点的稳定性承诺。
- 跨组织同步、远程协调、云端账户编排。
- 自动后台守护与无人值守升级。
- 把私有 `observed-report.json`、`install-receipt.json`、`install-lock.json` 写入公开仓库。
- 任何把内联 shell、远程拉取脚本或弱化信任引入 Schema 的做法。
- 把真实用户名、主机名、私有 IP、本地绝对路径或凭据写入公开仓库。
