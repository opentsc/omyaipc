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
