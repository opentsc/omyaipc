# workbuddy

## What it is

Workbuddy 是协作类工作助理的一种占位登记。本页面对其具体能力不做未经核实的描述，避免在本目录中暗示超出本项目认知范围的功能。

## When to choose it

- 你已经在使用 Workbuddy 类的协作助理，希望在 OMyAIPC 目录里登记它的存在。
- 你需要把它与其它已 managed / guided 的成员区分开，按 cataloged 成员对待：仅做登记，不在本项目内调度。
- 你接受本目录对它"信息不完整"的标注，并愿意在后续补全。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 Workbuddy 状态 |
| plan | no | 本仓库不为其生成 manifest 条目模板 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | no | 本目录只提供登记与官方源链接 |

`cataloged` 标记意味着本项目对它只做存在性登记，不做能力承诺。如果需要更细的接入指导，请提交替换为 guided 或 managed 状态的提案。

## Prerequisites / credential boundary

- 操作系统：以 Workbuddy 官方源支持的平台为准。
- 用户账户：取决于具体接入方式；本页不假设。
- 网络访问：取决于具体接入方式。
- 凭据命名引用：
  - 任何凭据必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：由用户按 Workbuddy 官方源完成。
- Evidence：用户在私有 `<home>/<user>/state/workbuddy/install.receipt.json` 中至少有一条 `state=present` 的成功条目。

### update

- 步骤：按 Workbuddy 官方源公布的升级路径执行。
- Evidence：`install-receipt.json` 中存在 `state=upgraded` 的新条目。

### health

- 步骤：探测 Workbuddy 客户端或接入点是否在线（具体方式以官方源为准）。
- Evidence：`observed-report.json` 中 Workbuddy 最近一次被探测到的时间戳。

### backup

- 步骤：备份用户本地配置目录与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 的 sha256 摘要 + 备份文件清单（路径以占位符形式记录）。

### uninstall

- 步骤：按 Workbuddy 官方源的反安装流程。
- Evidence：`observed-report.json` 中 `state=absent`，并保留最后一次 `install-receipt.json` 以便回滚参考。

### rollback

- 步骤：把 Workbuddy 客户端或接入点回退到 `install-lock.json` 中 `previous_digest` 指向的旧版本。
- Evidence：回滚后产出的 receipt 摘要 + 旧版本被重新锁定的 lock 摘要。

## Official sources

- 项目主页：<https://workbuddy.example.invalid>
- 源代码仓库：<https://github.com/example/workbuddy>
- 文档入口：<https://workbuddy.example.invalid/docs>

占位 URL 仅用于示例。正式登记前请由贡献者核实并替换为官方入口。

## Contribution gaps

- 当前文档没有 Workbuddy 的具体能力描述，需要由已使用过的贡献者补全。
- 缺少与本项目 manifest 的字段对照，需要由使用过的贡献者整理。
- 缺少跨平台兼容性说明，需要由使用过的贡献者补充。
