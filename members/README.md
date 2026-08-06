# OMyAIPC 成员目录（Members Catalog）

本目录把 OMyAIPC 在 `internal/schema/members.go` 中冻结的十位成员汇总成一张轻量级公开矩阵。它只描述本项目对各成员的认知程度与建议路径，不提供安装、卸载或执行能力。执行能力属于私有工作流，由用户的本地引擎承载，不在本仓库中实现。

## 读法

矩阵有两列维度：

- **Status（状态）**：项目当前对该成员的认知与承诺深度。
- **Distribution（分发）**：成员在本目录中的推荐来源类别。

两个维度相互独立，不要把 status 和 distribution 混淆。

### Status 取值

| 取值 | 含义 |
|---|---|
| cataloged | 仅在 catalog 中登记存在。文档介绍、官方源链接齐全，但项目不探测、不指导、不管理它。 |
| detectable | 项目具备离线探测该成员是否在用户机器上存在的最小能力。探测结果只写私有证据根。 |
| guided | 项目提供使用指导，包括生命周期检查清单与凭据边界说明。指导是建议，不是执行。 |
| managed | 项目承诺按生命周期检查清单跟踪该成员的安装、升级、健康、备份、卸载、回滚六步。注意：在当前迭代，managed 仅指文档层面的承诺，引擎执行属于路线图（`docs/roadmap.md`）。 |
| recommended | 项目在当前阶段对该成员有明确推荐倾向。它一定是 managed 子集。OpenCode 是当前唯一被标为 recommended 的成员。 |

### Distribution 取值

| 取值 | 含义 |
|---|---|
| official | 来自成员所属项目的官方分发渠道。本目录只链接到官方源页面，不嵌入任何下载或安装命令。 |
| local | 成员本身具备本地运行能力，不强制依赖云端账户。是否启用云端能力由用户决定。 |
| experimental | 成员处于较新或稳定性未充分验证的阶段，文档默认带保留意见。 |

## 矩阵

每一行严格按 `internal/schema/members.go` 中 `FrozenMemberIDs` 的顺序排列，不得插入、删除或重排。新成员只能以替换方式登记，见 `docs/roadmap.md` 阶段 3。

| ID | Status | Distribution | 一句话定位 | 详情页 |
|---|---|---|---|---|
| opencode | recommended | official | 本项目初始推荐的受管 AI 编程助手 | [opencode/README.md](opencode/README.md) |
| claude | guided | official | 通用对话式 AI 助手，需用户自带账户 | [claude/README.md](claude/README.md) |
| codex | guided | official | 面向终端的 AI 编程 CLI | [codex/README.md](codex/README.md) |
| paperclip | guided | official | 任务协调与治理平面 | [paperclip/README.md](paperclip/README.md) |
| workbuddy | cataloged | official | 协作类工作助理，目录占位 | [workbuddy/README.md](workbuddy/README.md) |
| ulw | cataloged | experimental | 实验性工具，状态保留 | [ulw/README.md](ulw/README.md) |
| pi | cataloged | official | 终端型编码辅助工具 | [pi/README.md](pi/README.md) |
| ollama | detectable | local | 本地大模型运行器，可离线推理 | [ollama/README.md](ollama/README.md) |
| comfyui | cataloged | local | 本地图像生成工作流 UI | [comfyui/README.md](comfyui/README.md) |
| paseo | cataloged | experimental | 实验性成员，文档不完整 | [paseo/README.md](paseo/README.md) |

## 目录不等于支持

把成员写入本目录不等于 OMyAIPC 对其提供工程支持、版本担保或服务承诺：

- 文档介绍、生命周期检查清单、官方源链接都属于 Public 类内容，按 `DATA-CLASSIFICATION.md` 的规则可被审阅后提交。
- 是否安装、如何安装、是否升级、是否回滚，都是用户的本地决定。本项目当前迭代的引擎不执行这些操作；详情见 `docs/roadmap.md` 阶段 0 与阶段 1。
- 任何 `managed` 或 `recommended` 标记都只代表本项目对成员的态度，不代表成员的官方维护方对 OMyAIPC 的背书。
- 任何 `experimental` 标记都意味着读者在使用前应自行核实成员的当前状态、许可与隐私政策。

## 如何阅读单个成员页

每一页按相同顺序列出七个段落：是什么、何时选用、当前 OMyAIPC 能力、凭据边界、生命周期检查清单、官方源、贡献缺口。读者可以直接跳到 `Lifecycle checklist` 段落来填写本机观察的占位记录，再把结果只写回私有证据根，绝不回写到本目录。

## 如何参与修改

修改单页前，请阅读 `members/_template/README.md` 与 `members/_template/knowledge.md` 的字段说明，再遵守以下硬约束：

- 不得引入真实主机名、用户名、私有 IP、绝对路径或凭据字面量。占位符见 `DATA-CLASSIFICATION.md` 与 `.opencode/skills/omyaipc-maintenance/references/safety.md`。
- 不得在文档中嵌入任何执行类字段（`command`、`exec`、`script`、`install_command` 等），这些字段只属于用户私有 manifest，本目录不接受。
- 不得调整十位成员的顺序、增减成员 ID。冻结约束见 `internal/schema/members.go` 与 `internal/catalog/load.go`。
- 修改前必须通过 `tests/test_members.sh`、`tests/scan.sh`、`tests/history_scan.sh` 与 `go test ./...`，并按 `CONTRIBUTING.md` 提交。

如果新成员场景与本目录描述不符，请走替换流程并在 `docs/decisions/` 留下记录，而不是在本目录中追加。
