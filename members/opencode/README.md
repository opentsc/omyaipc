# opencode

## What it is

OpenCode 是一个面向终端与 IDE 场景的开源 AI 编程助手。它读取仓库内容并协助代码生成、重构与解释，运行形态由用户自选。它是本项目初始推荐的受管成员。

## When to choose it

- 你需要一个本地或自托管的 AI 编程助手，希望在审计可控的前提下接入工作流。
- 你愿意把 OpenCode 当作阅读与起草工具使用，而不是把它当作通用执行引擎。
- 你在寻找一个能写文档、读 JSON Schema、解释扫描告警的辅助伙伴，对自动执行安装保持谨慎。
- 你希望把"AI 工具"与"安装管理工具"分开，避免把 AI 权限与系统写权限混在一起。

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | partial | 文档可被 OpenCode 读取并理解；本仓库不探测 OpenCode 自身在本机的状态 |
| plan | partial | OpenCode 可协助起草 `desired-manifest.json` 草稿，仍需 `cmd/schema-check` 校验 |
| install | narrow | `cmd/installer` 在系统没有 OpenCode 命令时可完成一次经官方 release 大小和 SHA-256 校验的当前用户 CLI bootstrap；已有命令原样复用，Desktop 不安装。独立的 `go run ./cmd/omyaipc install [--version x.y.z]` 仍提供明确的 OpenCode CLI 安装入口；两者都不覆盖配置、数据、状态或缓存 |
| upgrade | narrow | OpenCode 自升级由本切片承担，按"退出 + 换终端"交接，不调用 OpenCode 自带或上游的升级入口；新终端里跑 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，再用 `<new-path> --version` 校验精确版本，最后启动新 OpenCode |
| rollback | narrow | 仅在受管根目录里切换 current 与单个 previous 二进制，通过 `go run ./cmd/omyaipc rollback`；不回滚 OpenCode 配置、数据、状态或缓存 |
| uninstall | narrow | 仅删除受管根目录与受管激活链接，通过 `go run ./cmd/omyaipc uninstall`；保留 OpenCode 配置、数据、状态、缓存；不提供 purge |
| configure | partial | 本目录提供建议；具体配置由用户在其私有配置目录完成 |

`recommended` 状态只代表本项目对 OpenCode 的态度，不构成 OpenCode 官方对 OMyAIPC 的背书。OpenCode 自身的使用条款以官方源为准。本页声明的 install/upgrade/rollback/uninstall 是 `cmd/omyaipc` 在 2026-08-07 交付的窄范围切片，平台约束与安全门禁见 [`docs/decisions/0002-linux-only-platform-scope.md`](../../docs/decisions/0002-linux-only-platform-scope.md)。

## Prerequisites / credential boundary

- 操作系统：仅 Linux amd64 + glibc；其他平台、架构与 libc 均不被切片支持，也不会在错误信息中给出绕过方式。
- 用户账户：非 root；同用户不得有活动的 OpenCode 或 OpenCode Desktop 进程。
- 本机状态：未安装 OpenCode Desktop；`$HOME/.local/bin/opencode` 必须不存在或是受管激活链接（install 要求不存在，后续命令要求受管状态完整）；操作必须由用户在同一会话里显式确认预览后才执行。
- 网络访问：按需；可完全离线阅读本仓库。
- 凭据命名引用：
  - 任何模型端点密钥、账号令牌必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 的命名引用形式进入用户私有 manifest，禁止写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`。

## Lifecycle checklist

### install

- 步骤：明确管理 OpenCode CLI 时使用 `go run ./cmd/omyaipc install [--version x.y.z]`。省略 `--version` 时由官方 `anomalyco/opencode` GitHub Releases API 在执行时解析 latest，传 `--version` 时只接受精确版本。下载会校验大小与 SHA-256；归档必须严格只含根目录下一个普通可执行 `opencode` 文件；二进制先在暂存目录里执行 `--version` 并报告精确版本后才会激活。受管根目录是 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`，激活入口是 `$HOME/.local/bin/opencode`。Phase 2 `cmd/installer` 在系统完全没有 OpenCode 命令时可复用同样的受管 CLI 安装边界完成首次 bootstrap；已有命令原样复用，Desktop 不安装，后续 upgrade/rollback/uninstall 仍由四个独立命令承担。
- Evidence：install 唯一的成功证据是 stdout 上的 `installed <v> sha256:<64hex>` 一行（例如 `installed 1.2.3 sha256:<64hex>`）。本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执；受管状态写在 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode/state.json`（私有），不进入公开仓库或公开导出。

### update

- 步骤：OpenCode 自身升级（自升级）由本切片承担，不调用 OpenCode 自带的升级入口或上游更新器。`cmd/omyaipc upgrade` 不能替换正在跑的 OpenCode 二进制，必须按"退出 + 换终端"交接：
  1. 在旧终端里退出当前 OpenCode 进程。
  2. 打开一个新终端。
  3. 在新终端里执行 `go run ./cmd/omyaipc upgrade [--version x.y.z]`，路径与 SHA-256 校验同 install。
  4. 在新终端里运行 `<new-path> --version`，确认它只报告预期的 OpenCode 精确版本。
  5. 在新终端里启动新 OpenCode。
- Evidence：upgrade 唯一的成功证据是 stdout 上的 `upgraded <v> sha256:<64hex>` 一行（例如 `upgraded 1.2.4 sha256:<64hex>`）。本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执；受管根目录在升级后会保留一个 previous 二进制，供 rollback 切换。

### health

- 步骤：探测 OpenCode 能否正常读取本仓库的文档与 JSON Schema，并完成一次最小可重现动作。
- Evidence：health 步骤属于 Doctor 采集范围，由 `observed-report.json` 在事实采集阶段写入；本切片既不写入也不消费该文档的具体字段格式。

### backup

- 步骤：按用户自己的私有备份流程备份 OpenCode 配置、数据、状态与缓存；当前窄范围生命周期不会创建 `install-lock.json`，也不提供通用备份执行器。
- Evidence：备份结果只记录在用户的私有证据根；不要在公开仓库中创建或引用一份虚构的当前 `install-lock.json`。

### uninstall

- 步骤：仅通过 `go run ./cmd/omyaipc uninstall`；删除受管根目录与受管激活链接，保留 OpenCode 配置、数据、状态和缓存；没有 purge，也不接管 OpenCode Desktop 的卸载流程。
- Evidence：uninstall 唯一的成功证据是 stdout 上的 `uninstalled` 一行。本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执。受管根目录与激活链接被删除。

### rollback

- 步骤：仅通过 `go run ./cmd/omyaipc rollback`；在受管根目录里把 current 与 previous 二进制交换；不修改 OpenCode 配置、数据、状态或缓存，也不回滚其他工具。
- Evidence：rollback 唯一的成功证据是 stdout 上的 `rolled back to <v>` 一行（例如 `rolled back to 1.2.3`），它是普通精确版本号证据，不附 JSON、不附 digest、不附 `plan_digest`、不附 `member_id`、不附 previous 二进制的路径。本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执。受管状态会反映 current/previous 切换；没有多版本历史或跨工具回滚。

## Official sources

- 项目主页：<https://opencode.ai>
- 源代码仓库：<https://github.com/anomalyco/opencode>
- 发布说明：<https://github.com/anomalyco/opencode/releases>

链接指向官方公开入口。如果官方源地址变动，修改本页并在 `docs/decisions/` 留一条记录。

## Contribution gaps

- 当前文档未覆盖 OpenCode 与各下游客户端的兼容性矩阵，需要补一份"已验证组合"清单。
- 缺少 Linux 发行版安装路径的差异说明，需要由已验证的用户贡献。
- 缺少对模型端点配额的引用模板，目前只给出凭据引用形式，没有给出推荐的 `env` 命名。
- 阶段 3 的通用 Go 引擎与多成员共享 `check`/`discover`/`plan`/`apply`/`verify`/`rollback` 仍是未来工作；本页不替阶段 2 切片承诺阶段 3 的范围。
