# comfyui

## What it is

ComfyUI 是面向节点式工作流的本地图像生成 UI，可在用户本机上完成 Stable Diffusion 类模型的加载与推理。本项目对 ComfyUI 的承诺是登记存在并提供官方源入口。

## When to choose it

- 你倾向于把图像生成完全留在本机，避免把素材上传到云端。
- 你接受 ComfyUI 工作流本身的学习成本，并愿意维护一份工作流图清单。
- 你能在本机维护模型与工作流两套资产的版本快照。
- 你需要把"图像生成"与"项目管理"分开，让 ComfyUI 专注资产层。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | no | 本仓库不探测 ComfyUI 状态，工作流图与模型清单超出本项目当前 schema 的固定能力集 |
| plan | no | 同上 |
| install | no | 阶段 2 才进入实现，本页不承诺 |
| upgrade | no | 同上 |
| uninstall | no | 同上 |
| configure | partial | 文档提供接入与凭据边界建议；具体配置由用户完成 |

ComfyUI 的可用性、模型许可、依赖兼容性由其官方源决定，本项目不为这些方面提供担保。

## Prerequisites / credential boundary

- 操作系统：以 ComfyUI 官方源支持的平台为准，本页不绑定具体版本号。
- 用户账户：本地运行通常不要求账户；如使用 ComfyUI 的远程协作或托管服务，可能需要账户。
- 网络访问：下载模型或同步工作流时需要；纯本地运行可离线。
- 凭据命名引用：
  - 任何账户 token、API key 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：由用户按 ComfyUI 官方源完成；本仓库不嵌入任何模型下载命令。
- Evidence：私有 `<home>/<user>/state/comfyui/install.receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=install`、`plan_digest=sha256:<64 hex>`、`member_id=comfyui`、`version=<version>`。

### update

- 步骤：按 ComfyUI 官方源公布的升级路径执行，升级前先备份工作流图与模型清单。
- Evidence：`install-receipt.json` 中有该成员的一条 receipt，字段为 `status=applied|skipped|failed`、`action=upgrade`、`plan_digest=sha256:<64 hex>`、`member_id=comfyui`、`version=<version>`。

### health

- 步骤：探测 ComfyUI 能否加载至少一个工作流图或模型。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=<true|false>`、`version=<version>`（已安装时）和 `capabilities=[...]` 字段。

### backup

- 步骤：备份用户本地配置目录、工作流图目录、模型清单与最近一次 `install-lock.json`。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=comfyui`、`version=<version>`、`digest=sha256:<64 hex>`。

### uninstall

- 步骤：按 ComfyUI 官方源的反安装流程，并按用户隐私要求处理模型缓存。
- Evidence：`observed-report.json` 的该成员记录使用 `installed=false`，并按实际报告记录 `version=<version>`（如有）和 `capabilities=[...]`。

### rollback

- 步骤：依据用户批准的 `install-lock.json` 记录恢复到锁定版本。
- Evidence：`install-lock.json` 使用 `plan_digest=sha256:<64 hex>`，并在 `members` 条目中记录 `id=comfyui`、`version=<version>`、`digest=sha256:<64 hex>`。

## Official sources

- 项目主页：<https://www.comfy.org>
- 源代码仓库：<https://github.com/comfyanonymous/ComfyUI>
- 文档入口：<https://github.com/comfyanonymous/ComfyUI/wiki>

链接指向 ComfyUI 官方公开入口。第三方镜像或非官方分发不在本目录推荐范围内。

## Contribution gaps

- 当前文档未覆盖工作流图与本项目 manifest 的字段映射，工作流图结构超出本项目当前 schema 的固定能力集。
- 缺少对模型许可差异的整理，需要由使用过的贡献者按官方源整理。
- 缺少 GPU 驱动兼容性的引用模板，目前只强调"以官方源为准"，没给出占位的硬件摘要字段。
