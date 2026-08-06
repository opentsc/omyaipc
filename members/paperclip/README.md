# paperclip

## What it is

Paperclip 是面向任务协调与治理场景的 AI 控制平面。本项目对 Paperclip 的承诺是接入指引与凭据边界说明，治理边界由用户与团队共同决定。

## When to choose it

- 你需要把任务派发、状态跟踪、审批留痕集中到一处，而不是分散在多个工具中。
- 你倾向于让团队成员在统一入口提交与领取任务，并在审计层留有可追溯的记录。
- 你接受 Paperclip 自身的工作流约束，例如它对任务状态机或角色权限的固定定义。
- 你希望把"任务调度"与"实际安装"分清楚：Paperclip 调度、OMyAIPC 计划与校验。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | partial | 可在本仓库中查阅 Paperclip 相关说明；不探测 Paperclip 实例在本机的状态 |
| plan | partial | 可在起草 desired manifest 时把 Paperclip 视作协调方，仍需 `cmd/schema-check` 校验 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 文档提供接入与凭据边界建议；具体配置由用户完成 |

Paperclip 的可用性、配额、计费与隐私策略由其官方运营方决定，本项目不为这些方面提供担保。

## Prerequisites / credential boundary

- 操作系统：以 Paperclip 官方源支持的平台为准。
- 用户账户：需要 Paperclip 工作区或组织账户。账户与计费由用户与运营方直接处理。
- 网络访问：调用 Paperclip API 或登录官方客户端时需要。
- 凭据命名引用：
  - 任何 API key、session token 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`，对应用户私有 manifest 里的 `env:PAPERCLIP_API_KEY` 之类的引用。

## Lifecycle checklist

### install

- 步骤：通过 Paperclip 官方源获取客户端或 API 接入凭证，由用户在其环境内完成。
- Evidence：用户在私有 `<home>/<user>/state/paperclip/install.receipt.json` 中至少有一条 `state=present` 的成功条目。

### update

- 步骤：按 Paperclip 官方渠道的升级节奏更新客户端。
- Evidence：`install-receipt.json` 中存在 `state=upgraded` 的新条目，旧条目通过 `superseded_by` 引用被保留。

### health

- 步骤：探测 Paperclip 客户端能否完成一次最小 API 握手或任务列表读取。
- Evidence：`observed-report.json` 中 Paperclip 最近一次被探测到的时间戳与响应码摘要。

### backup

- 步骤：备份用户本地配置目录与最近一次 `install-lock.json`，并按官方源建议导出关键任务快照。
- Evidence：`install-lock.json` 的 sha256 摘要 + 备份文件清单（路径以占位符形式记录）。

### uninstall

- 步骤：按官方源的反安装流程；并按运营方的账户管理建议清理本机登录状态。
- Evidence：`observed-report.json` 中 `state=absent`，并保留最后一次 `install-receipt.json` 以便回滚参考。

### rollback

- 步骤：把客户端版本回退到 `install-lock.json` 中 `previous_digest` 指向的旧版本。
- Evidence：回滚后产出的 receipt 摘要 + 旧版本被重新锁定的 lock 摘要。

## Official sources

- 项目主页：<https://paperclip.ing>
- 源代码仓库：<https://github.com/paperclipai/paperclip>
- 文档入口：<https://paperclip.ing/docs>

链接指向 Paperclip 官方公开入口。第三方镜像或非官方分发不在本目录推荐范围内。

## Contribution gaps

- 当前文档未覆盖 Paperclip 与本项目 manifest 的字段映射，需要补一份"任务到 manifest"的字段对照表。
- 缺少对治理角色与本项目 trust 等级的对应说明，需要由使用过的贡献者整理。
- 缺少跨组织工作区的接入示例，目前只给出凭据引用形式，没有覆盖 SSO 路径。
