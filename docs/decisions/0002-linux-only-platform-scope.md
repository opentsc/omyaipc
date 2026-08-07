# Decision 0002: 永久锁定 Linux-only 平台范围

- 状态：Accepted
- 日期：2026-08-06
- 范围：OMyAIPC 产品边界、路线图、社区讨论稿、测试与 CI

## 背景

初始社区讨论稿把 macOS、Windows、各发行版 Linux、容器与跨平台 CI 写成了未来讨论项。这与 OMyAIPC 作为 Linux AI mini-PC 本地工作区的产品边界不一致，也会把当前验证范围误读为待补齐的平台承诺。

## 决定

- OMyAIPC 永久只支持 Linux；macOS 和 Windows 永不支持，也不进入未来目标。
- 项目不增加跨平台 CI；测试、发布和未来客户端均以 Linux 为目标。
- 当前阶段为阶段 0 公开核心，以及已实现的阶段 1 Doctor `--recommend` deterministic assessment/recommendations；user-approved plan、生命周期执行、GUI 和 Agent 仍是未来阶段。
- 阶段 2 的 OpenCode-first 生命周期与阶段 3 的共享 Go engine 都必须保持 Linux-only，并继续通过 Schema、用户批准、证据和回滚门禁。
- 成员与贡献文档不得邀请 Linux 之外的平台实现或验证；平台差异只能作为已审阅的 Linux 发行版事实记录。

## 后果

这是不可逆的平台范围锁定。后续文档、路线图、讨论、测试和发布材料必须链接并遵守本决议；任何改变平台边界的提案都必须另行提交新的 Decision Record，不能通过补充 CI 或成员页措辞改变当前决定。

## 实施修正：阶段 2 窄范围切片（2026-08-07）

在保留上述平台边界的前提下，阶段 2 的 OpenCode-first 生命周期已按"窄范围、单一二进制、单一入口"的切片落地，发布日期 2026-08-07。落地内容不构成本决议的反例，也不能解读为对 Linux-only 或通用引擎边界的扩展：

- 落地范围限于 OpenCode CLI 二进制本身。`cmd/omyaipc` 与 `internal/opencode` 只暴露 `install`、`upgrade`、`rollback`、`uninstall` 四个显式命令；OpenCode Desktop、其他成员、配置、数据、状态、缓存、日志、凭据、插件与模型端点均不在切片内。
- 平台与用户约束保持严格：仅 Linux amd64、glibc、非 root 用户。当检测到 OpenCode Desktop 存在、同用户存在活动 OpenCode 或 Desktop 进程，或激活入口非受管链接时，操作会被安全门禁拒绝。
- OpenCode 自身升级（自升级）由本切片承担，不交给 OpenCode 自带或上游的升级流程。`cmd/omyaipc upgrade` 不能替换正在运行的 OpenCode 二进制本身，必须按"退出 + 换终端"交接：先退出当前 OpenCode，再打开一个新终端，在新终端里执行 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，通过受管激活入口运行 `--version` 校验精确版本号，最后启动新 OpenCode。升级唯一的成功证据是 stdout 上的 `upgraded <v> sha256:<64hex>` 一行；本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执。
- 执行流程仍保留 Linux-only、本地、非守护进程。用户预览加确认仍然是必经步骤；不存在 unattended upgrade、后台守护、自动回滚或越权安装。
- 通用 Go 引擎仍是未来阶段。`check`、`discover`、`plan`、`apply`、`verify`、`rollback` 多会员共享循环、`canonical-plan` → `install-receipt` → `install-lock` 执行链、Schema 驱动的 `user-approved plan`、受治理的回滚与 journal 都未实现，本切片也不替代它们。
- 本决议的其余条款（永久 Linux-only、无跨平台 CI、成员与贡献文档不得邀请 Linux 之外的平台）继续生效；任何把本切片解读为"已具备通用执行能力"或"Linux 之外可用"的表述都属误读，需要在对应文档里纠正，而不是修改本决议。
