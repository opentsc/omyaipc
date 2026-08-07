# codex

## What it is

Codex 是 OpenAI 提供的面向终端场景的 AI 编程 CLI。本项目对 Codex 的承诺是接入指引与凭据边界说明，不代理其账户或计费。

## When to choose it

- 你习惯在终端内调用 AI 完成代码生成、测试编写、提交信息起草。
- 你倾向于直接使用 OpenAI 官方 CLI，而非第三方封装的派生版本。
- 你接受 OpenAI 账户与计费独立于本项目的状态。
- 你需要把 Codex 的接入与团队内的代码审计流程分开。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 Codex 的调用历史或登录态 |
| plan | partial | 可与 Codex 对话、起草 JSON 草稿，仍需 `cmd/schema-check` 校验 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 文档提供接入与凭据边界建议；具体配置由用户完成 |

Codex 的可用性、配额、计费与隐私策略由 OpenAI 决定，本项目不为这些方面提供担保。

## Prerequisites / credential boundary

- 操作系统：以 Codex 官方源支持的平台为准。
- 用户账户：需要 OpenAI 账户或组织 API key。
- 网络访问：调用 Codex 时需要。
- 凭据命名引用：
  - 任何 API key、session token 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`，对应用户私有 manifest 里的 `env:CODEX_API_KEY` 之类的引用。

## Lifecycle checklist

### install

- 步骤：通过 OpenAI 官方源获取 Codex CLI，由用户在其环境内完成。
- Evidence：私有 `<home>/<user>/state/codex/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=codex`、`version=<version>`。

### update

- 步骤：按 OpenAI 官方渠道的升级节奏更新 CLI 版本。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=codex`、`version=<version>`。

### health

- 步骤：探测 Codex CLI 能否完成一次最小登录态校验或示例命令。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=codex`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 OpenAI 官方源的反安装流程；并按 OpenAI 的账户管理建议清理本机登录状态。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=codex`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://openai.com>
- Codex CLI 入口：<https://github.com/openai/codex>
- 开发者文档：<https://developers.openai.com>

链接指向 OpenAI 官方公开入口。第三方封装的派生版本不在本目录推荐范围内。

## Contribution gaps

- 当前文档未覆盖 Codex 在不同终端模拟器下的兼容性，建议由使用过的贡献者补充。
- 缺少对组织账户与个人账户切换的提示模板，目前只给出凭据引用形式。
- 缺少调用计费的提醒模板，目前只强调"由 OpenAI 决定"，没给出占位的费用摘要字段。
