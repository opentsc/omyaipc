# claude

## What it is

Claude 是 Anthropic 提供的对话式 AI 助手，可通过官方 CLI、桌面端或 API 接入。本项目对 Claude 的承诺是提供接入指引与凭据边界说明，不代理其账户管理。

## When to choose it

- 你需要通用对话、文档总结、代码解释等场景，对响应质量与多语言能力有较高要求。
- 你倾向于使用官方提供的客户端而非第三方分发版本。
- 你接受"账户与计费由 Anthropic 直接管理"这一前提，并把 OMyAIPC 视作接入审计层。
- 你需要在团队中区分"使用 Claude 的成员"与"管理 Claude 凭据的成员"。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 Claude 是否已登录或调用过 |
| plan | partial | 可与 Claude 对话、起草 JSON 草稿，仍需 `cmd/schema-check` 校验 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 文档提供接入与凭据边界建议；具体配置由用户完成 |

Claude 的可用性、配额、计费与隐私策略由 Anthropic 决定，本项目不为这些方面提供担保。

## Prerequisites / credential boundary

- 操作系统：以 Claude 官方源支持的平台为准。
- 用户账户：需要 Anthropic 账户或团队工作区。账户与计费由用户与 Anthropic 直接处理。
- 网络访问：调用 Claude API 或登录官方客户端时需要。
- 凭据命名引用：
  - 任何 API key、session token 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`，对应用户私有 manifest 里的 `env:CLAUDE_API_KEY` 之类的引用。

## Lifecycle checklist

### install

- 步骤：通过 Claude 官方源获取客户端或 API 接入凭证，由用户在其环境内完成。
- Evidence：私有 `<home>/<user>/state/claude/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=claude`、`version=<version>`。

### update

- 步骤：按 Anthropic 官方渠道的升级节奏更新客户端。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=claude`、`version=<version>`。

### health

- 步骤：探测 Claude 客户端能否完成一次最小 API 握手或本地对话回放。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录与会话存储目录（按官方源约定），并保留最近一次 lock。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=claude`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按官方源的反安装流程；并按 Anthropic 的账户管理建议清理本机登录状态。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=claude`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://www.anthropic.com>
- Claude 产品入口：<https://claude.ai>
- 开发者文档：<https://docs.anthropic.com>

链接指向 Anthropic 官方公开入口。第三方镜像或非官方分发不在本目录推荐范围内。

## Contribution gaps

- 当前文档未覆盖 Claude 在企业 SSO 场景下的账户生命周期，需要补一份 SSO 接入的凭据引用示例。
- 缺少对官方客户端版本差异的整理，建议由使用过的贡献者按官方发布说明汇总。
- 缺少调用计费的提醒模板，目前只强调"由 Anthropic 决定"，没给出占位的费用摘要字段。
