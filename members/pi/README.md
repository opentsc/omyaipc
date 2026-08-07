# pi

## What it is

Pi 是一种终端型编码辅助工具。本项目对它的承诺是登记存在并提供官方源入口，不在本目录中描述未经核实的具体能力。

## When to choose it

- 你已经习惯在终端中使用 Pi 类工具完成代码片段生成或解释。
- 你希望把它登记到 OMyAIPC 目录中以便与其它成员并列查看。
- 你接受本目录对它"信息不完整"的标注，并愿意在后续补全。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 Pi 状态 |
| plan | no | 本仓库不为其生成 manifest 条目模板 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | no | 本目录只提供登记与官方源链接 |

`cataloged` 标记意味着本项目对它只做存在性登记，不做能力承诺。如果需要更细的接入指导，请提交替换为 guided 或 managed 状态的提案。

## Prerequisites / credential boundary

- 操作系统：以 Pi 官方源支持的平台为准。
- 用户账户：取决于具体接入方式；本页不假设。
- 网络访问：取决于具体接入方式。
- 凭据命名引用：
  - 任何凭据必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：由用户按 Pi 官方源完成。
- Evidence：私有 `<home>/<user>/state/pi/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=pi`、`version=<version>`。

### update

- 步骤：按 Pi 官方源公布的升级路径执行。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=pi`、`version=<version>`。

### health

- 步骤：探测 Pi 客户端或接入点是否可响应最小命令。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=pi`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 Pi 官方源的反安装流程。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=pi`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://www.pi.dev/docs/latest>
- 源代码仓库：<https://github.com/earendil-works/pi>
- 文档入口：<https://www.pi.dev/docs/latest>

以上链接为 Pi 的官方文档与源代码入口；具体能力仍以其当前文档为准。

## Contribution gaps

- 当前文档没有 Pi 的具体能力描述，需要由已使用过的贡献者补全。
- 缺少与本项目 manifest 的字段对照，需要由使用过的贡献者整理。
- 缺少对终端模拟器兼容性的说明，需要由使用过的贡献者补充。
