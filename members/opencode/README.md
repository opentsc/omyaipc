# opencode

## What it is

OpenCode 是一个面向终端与 IDE 场景的开源 AI 编程助手。它读取仓库内容并协助代码生成、重构与解释，运行形态由用户自选。它是本项目初始推荐的受管成员。

## When to choose it

- 你需要一个本地或自托管的 AI 编程助手，希望在审计可控的前提下接入工作流。
- 你愿意把 OpenCode 当作阅读与起草工具使用，而不是把它当作执行引擎。
- 你在寻找一个能写文档、读 JSON Schema、解释扫描告警的辅助伙伴，对自动执行安装保持谨慎。
- 你希望把"AI 工具"与"安装管理工具"分开，避免把 AI 权限与系统写权限混在一起。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | partial | 文档可被 OpenCode 读取并理解；本仓库不探测 OpenCode 自身在本机的状态 |
| plan | partial | OpenCode 可协助起草 `desired-manifest.json` 草稿，仍需 `cmd/schema-check` 校验 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 本目录提供建议；具体配置由用户在其私有配置目录完成 |

`recommended` 状态只代表本项目对 OpenCode 的态度，不构成 OpenCode 官方对 OMyAIPC 的背书。OpenCode 自身的使用条款以官方源为准。

## Prerequisites / credential boundary

- 操作系统：以 OpenCode 官方源支持的平台为准，本页不绑定具体版本号。
- 用户账户：取决于 OpenCode 的接入方式；如需第三方模型端点，账户由用户自行管理。
- 网络访问：按需；可完全离线阅读本仓库。
- 凭据命名引用：
  - 任何模型端点密钥、账号令牌必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 的命名引用形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：从 OpenCode 官方源获取安装包或命令，由用户在本地运行；本仓库不嵌入命令。
- Evidence：私有 `<home>/<user>/state/opencode/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=opencode`、`version=<version>`。

### update

- 步骤：用户按 OpenCode 官方源公布的升级路径执行。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=opencode`、`version=<version>`。

### health

- 步骤：探测 OpenCode 能否正常读取本仓库的文档与 JSON Schema，并完成一次最小可重现动作。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份 OpenCode 的用户配置目录与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=opencode`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 OpenCode 官方源的反安装流程；本仓库不保存任何残留状态。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=opencode`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://opencode.ai>
- 源代码仓库：<https://github.com/sst/opencode>
- 发布说明：<https://github.com/sst/opencode/releases>

链接指向官方公开入口。如果官方源地址变动，修改本页并在 `docs/decisions/` 留一条记录。

## Contribution gaps

- 当前文档未覆盖 OpenCode 与各下游客户端的兼容性矩阵，需要补一份"已验证组合"清单。
- 缺少 Linux 发行版安装路径的差异说明，需要由已验证的用户贡献。
- 缺少对模型端点配额的引用模板，目前只给出凭据引用形式，没有给出推荐的 `env` 命名。
