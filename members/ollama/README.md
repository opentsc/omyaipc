# ollama

## What it is

Ollama 是面向本地推理的大模型运行器，可在不连接云端的前提下下载与运行开源模型。本项目对 Ollama 的承诺是登记存在并提供官方源入口；本仓库不嵌入任何模型权重或下载命令。

## When to choose it

- 你希望在本地完成推理，不把数据外发到第三方 API。
- 你接受本地模型的能力与最新闭源模型存在差距的现状。
- 你能在本机或内网维护一份模型清单与版本快照。
- 你愿意按官方源公布的硬件要求评估本地部署可行性。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | partial | 文档可被 OMyAIPC 引用；本项目当前迭代不探测 Ollama daemon 是否在运行 |
| plan | no | 本仓库不为其生成 manifest 条目模板，理由是模型清单超出本项目当前 schema 的固定能力集 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 文档提供接入与凭据边界建议；具体配置由用户完成 |

Ollama 的可用性、许可、模型权重许可与硬件兼容性由其官方源决定，本项目不为这些方面提供担保。

## Prerequisites / credential boundary

- 操作系统：以 Ollama 官方源支持的平台为准，本页不绑定具体版本号。
- 用户账户：本地运行通常不要求账户；如使用 Ollama 官方托管的模型库，可能需要账户。
- 网络访问：下载模型时需要；纯本地推理可离线。
- 凭据命名引用：
  - 任何账户 token、API key 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：由用户按 Ollama 官方源完成。本仓库不嵌入安装命令，不下载模型权重。
- Evidence：私有 `<home>/<user>/state/ollama/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=ollama`、`version=<version>`。

### update

- 步骤：按 Ollama 官方源公布的升级路径执行，升级前先备份模型清单。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=ollama`、`version=<version>`。

### health

- 步骤：探测 Ollama daemon 是否可响应最小 API 握手或加载至少一个本地模型。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录、模型清单与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=ollama`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 Ollama 官方源的反安装流程，并按用户隐私要求处理本地模型缓存。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=ollama`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://ollama.com>
- 源代码仓库：<https://github.com/ollama/ollama>
- 文档入口：<https://github.com/ollama/ollama/blob/main/docs/api.md>

链接指向 Ollama 官方公开入口。第三方镜像或非官方分发不在本目录推荐范围内。

## Contribution gaps

- 当前文档未覆盖模型清单与本项目 manifest 的字段映射，需要补一份"模型到条目"的字段对照表。
- 缺少对硬件最低要求的引用模板，建议由使用过的贡献者按官方源整理。
- 缺少离线运行与内网代理场景的接入示例，目前只给出凭据引用形式。
