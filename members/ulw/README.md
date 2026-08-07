# ulw

## What it is

ULW 在本目录中登记为实验性成员。本页面对其能力、稳定性与许可不做未经核实的描述，避免在 experimental 状态下误导读者。

## When to choose it

- 你已经在试用 ULW 类工具，并希望把它登记到 OMyAIPC 目录中以便跟踪。
- 你接受 experimental 标记带来的不确定性：接口、许可与隐私条款可能变动。
- 你有独立的实验环境可以隔离试用，不把它直接接入生产路径。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 ULW 状态 |
| plan | no | 本仓库不为其生成 manifest 条目模板 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | no | 本目录只提供登记与官方源链接 |

`experimental` 标记意味着本项目对它的承诺深度低于 cataloged 成员。如果用户希望本目录对它有更细的描述，需要先由贡献者核实官方源并提交替换为 cataloged 或 guided 状态的提案。

## Prerequisites / credential boundary

- 操作系统：以 ULW 官方源支持的平台为准，本页不绑定具体版本号。
- 用户账户：取决于具体接入方式；本页不假设。
- 网络访问：取决于具体接入方式。
- 凭据命名引用：
  - 任何凭据必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：由用户在隔离环境内按 ULW 官方源完成。
- Evidence：私有 `<home>/<user>/state/ulw/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=ulw`、`version=<version>`。

### update

- 步骤：按 ULW 官方源公布的升级路径执行，升级前先做一次完整备份。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=ulw`、`version=<version>`。

### health

- 步骤：以 ULW 官方源推荐的健康检查方式为准。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=ulw`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 ULW 官方源的反安装流程，并在隔离环境中验证无残留。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=ulw`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://docs.x.ai/build/overview>
- 源代码仓库：<https://github.com/xai-org/grok-build>
- 文档入口：<https://docs.x.ai/build/overview>

以上链接为 Grok Build 的官方文档与源代码入口；ULW 成员页仍保留 experimental 标记。

## Contribution gaps

- 当前文档没有 ULW 的具体能力描述，experimental 状态下需要先由贡献者确认官方源仍可访问。
- 缺少对许可与隐私的核实条目，建议在替换为 cataloged 状态前补全。
- 缺少对失败案例的匿名摘要，需要由使用过的贡献者整理。
