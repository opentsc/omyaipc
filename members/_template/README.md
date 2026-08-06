# 成员页模板（README）

本文件是 `members/<id>/README.md` 的结构模板。复制本文件，把所有尖括号占位符（`<...>`）替换为对应成员的具体内容，再删除本说明段。

## 写法约定

- 全部小节标题保持与本模板完全一致，便于测试与交叉引用。
- 所有不确定的具体值都用占位符：`api_key=<redacted>`、`host=<hostname>`、路径 `<home>/<user>/state`。
- 不得写入真实凭据、真实主机名、真实 IP、真实绝对路径。判定见 `internal/publicscan/scan.go`。
- `Lifecycle checklist` 中每一条都必须带一个 `Evidence` 子项，记录用户在私有证据根中能验证的内容；本仓库不写实际观察值。

## 字段表

| 字段 | 必填 | 含义 |
|---|---|---|
| What it is | 是 | 一句话定义成员的公开身份，不引用内部代号 |
| When to choose it | 是 | 三到五条选用场景，避免空泛口号 |
| Current OMyAIPC capability | 是 | 本项目今天能对它做什么，必须诚实写明未实现的部分 |
| Prerequisites / credential boundary | 是 | 安装或使用所需的外部条件，以及凭据在本仓库的命名引用形式 |
| Lifecycle checklist | 是 | install / update / health / backup / uninstall / rollback 六步，每步都有 Evidence 子项 |
| Official sources | 是 | 通用官方主页或仓库入口，链接到成员所属项目自身的页面 |
| Contribution gaps | 是 | 列出本页尚未覆盖、可由贡献者补全的具体点 |

---

# <id>

## What it is

<一段不超过 80 字的成员定义，使用成员所属项目自身的公开名称，不混入 OMyAIPC 内部代号>

## When to choose it

- <选用场景 1>
- <选用场景 2>
- <选用场景 3>

## Current OMyAIPC capability

| 能力 | 当前状态 | 说明 |
|---|---|---|
| observe | <yes / partial / no> | <具体含义> |
| plan | <yes / partial / no> | <具体含义> |
| install | <no> | 阶段 2 才进入实现，本页不承诺 |
| upgrade | <no> | 同上 |
| uninstall | <no> | 同上 |
| configure | <partial / no> | <本目录能做什么；不写执行细节> |

`managed` 状态的能力承诺属于路线图阶段 2。本仓库当前迭代不执行任何 install / upgrade / uninstall 操作。

## Prerequisites / credential boundary

- 操作系统：<以成员官方源支持的平台为准，不写具体版本号>
- 用户账户：<需 / 不需 / 按需；不要写真实账户名>
- 网络访问：<需 / 选填 / 离线>
- 凭据命名引用：
  - `<CREDENTIAL_NAME>` 必须以 `env:<NAME>`、`keychain:<NAME>` 或 `secret:<NAME>` 的命名引用形式出现，禁止把真实值写入本仓库。
  - 占位写法示例：`api_key=<redacted>`、`token=<redacted>`，对应用户私有 manifest 里的 `env:OPENCODE_API_KEY` 之类的引用。

## Lifecycle checklist

每一步的 `Evidence` 子项指向用户在私有证据根中能查到的内容。本仓库不保存这些证据。

### install

- 步骤：<通用动作描述，不嵌入具体命令>
- Evidence：用户在私有 `<home>/<user>/state/<id>/install.receipt.json` 中至少有一条 `state=present` 的成功条目。

### update

- 步骤：<通用动作描述>
- Evidence：`install-receipt.json` 中存在 `state=upgraded` 的新条目，旧条目通过 `superseded_by` 引用被保留。

### health

- 步骤：<通用动作描述，例如：探测可执行文件、握手或最近一次成功时间>
- Evidence：`observed-report.json` 中该成员最近一次被探测到的时间戳与退出码摘要。

### backup

- 步骤：<通用动作描述，例如：备份用户配置目录与最近一次 lock>
- Evidence：`install-lock.json` 的 sha256 摘要 + 备份文件清单（路径以占位符形式记录）。

### uninstall

- 步骤：<通用动作描述>
- Evidence：`observed-report.json` 中 `state=absent`，并保留最后一次 `install-receipt.json` 以便回滚参考。

### rollback

- 步骤：<通用动作描述：回到上一锁定版本>
- Evidence：`install-lock.json` 的 `previous_digest` 与回滚后产出的 receipt 摘要。

## Official sources

- 成员所属项目主页：`<https://example.invalid/<id>>`
- 成员所属项目仓库入口：`<https://example.invalid/<id>/source>`
- 成员所属项目发布说明：`<https://example.invalid/<id>/releases>`

链接文本用通用描述，不绑定具体版本号或具体下载路径。如果官方源地址变动，修改本页并在 `docs/decisions/` 留一条记录。

## Contribution gaps

- <缺失点 1：例如缺少某子能力的判定逻辑>
- <缺失点 2：例如未补充中文/英文双语说明>
- <缺失点 3：例如没有覆盖 Linux 之外平台的探测步骤>

每条贡献缺口都应当对应一个可独立审阅的变更，避免把缺口和无关改动混在一起提交。
