# 成员知识页模板（knowledge）

本文件是 `members/<id>/knowledge.md` 的结构模板。它与同目录 `README.md` 的差异在于：知识页允许更细的内部参考，例如问题分类、决策记录索引、回归夹具指针，但同样必须遵守公开安全边界。

`README.md` 是给读者看的第一页，优先满足"是什么 / 何时选 / 当前能力 / 凭据 / 检查清单 / 官方源 / 贡献缺口"这七段。`knowledge.md` 是给维护者看的第二页，记录同一成员在本仓库内外的更细条目。

## 写法约定

- 知识页不替代 README。两页并存时，README 七段是单源，knowledge 仅补充。
- 知识页允许引用私有证据根的占位形式，例如 `<home>/<user>/state/<id>/`，但同样不得写真实路径。
- 知识页如引用外部历史（例如某次升级失败的根因），只引用合成夹具或匿名摘要，不嵌入真实日志。
- 任何"已修过的问题"段落必须给出对应合成夹具路径或 `go test` 用例名，方便回归。

## 字段表

| 字段 | 必填 | 含义 |
|---|---|---|
| Status | 是 | 复述本目录 README 的 status 取值，并附本仓库内可达证据指针 |
| Observed scope | 是 | 描述本项目目前对该成员的探测与计划深度，含未实现部分 |
| Lifecycle notes | 是 | 对 README 中六步检查清单的补充：异常路径、典型失败模式、回滚经验 |
| Known constraints | 是 | 上游对使用方式的限制、地区差异、许可与隐私提示 |
| Decisions | 是 | 指向 `docs/decisions/` 中相关决策条目 |
| Evidence index | 是 | 指向合成夹具、`go test` 用例名或私有证据根中可重放片段 |
| Contribution gaps | 是 | 与 README 中的同名段落保持同步，可新增实现侧缺口 |

---

# <id> knowledge

## Status

- 在 `members/README.md` 中登记的 status：<cataloged / detectable / guided / managed / recommended>
- 同步位置：<指明 `internal/schema/members.go`、`fixtures/schema/catalog.json` 中的对应行>
- 承诺范围：<用一段话区分"今天能做什么"和"路线图上能做什么">

## Observed scope

- 可观察（observe）：<yes / partial / no，并注明范围>
- 可计划（plan）：<yes / partial / no，并注明范围>
- 可执行（apply / verify / rollback）：<no；引用 `docs/roadmap.md` 阶段 2>
- 探测面：<列出本项目计划在 detect 阶段覆盖的最小维度，例如：可执行文件、版本握手、最后一次成功时间>

## Lifecycle notes

按 README 中 install / update / health / backup / uninstall / rollback 顺序补充本仓库中已知或预期的问题模式。

### install

- 典型失败：<占位描述，附对应合成夹具或测试名>
- 与凭据的耦合：<以 `env:<NAME>` 形式记录>

### update

- 典型失败：<占位描述>
- 与上游发布节奏的耦合：<占位描述>

### health

- 健康信号：<以官方源为准，不写探针代码>
- 不健康信号：<占位描述>

### backup

- 备份对象：<配置目录、最近一次 lock、最近一次 receipt>
- 备份存放位置约定：<引用占位符，不写绝对路径>

### uninstall

- 卸载对象：<成员自身文件 vs 共享依赖>
- 残留约定：<占位描述>

### rollback

- 回滚基准：<`install-lock.json` 中的 `plan_digest`，以及 `members` 条目的 `id`、`version`、`digest`>
- 回滚后需重建的辅助状态：<占位描述>

## Known constraints

- 上游许可：<用占位描述，不嵌入完整 LICENSE 文本>
- 上游隐私：<以成员官方源为准>
- 平台差异：<以成员官方源支持的平台为准>
- 地区差异：<占位描述，无确切信息时写"待核实">

## Decisions

- `<docs/decisions/YYYY-MM-DD-<id>-decision.md>`：<一句话摘要>
- 其它相关决策：<占位条目，无则写"无">

## Evidence index

- 合成夹具：`<fixtures/schema/*.json>` 中与该成员相关的条目
- 单元测试：`<internal/catalog/catalog_test.go>` 与 `<internal/publicscan/scan_test.go>` 中引用成员 ID 的测试名
- 集成测试：当前迭代未引入

私有证据根位于 `OMYAIPC_EVIDENCE_DIR` 指向的目录，与本仓库隔离。

## Contribution gaps

- <缺口 1：例如缺一份 Linux-only 探测脚本>
- <缺口 2：例如未整理本成员的失败案例摘要>
- <缺口 3：例如未补充中文/英文双语说明>

新增贡献缺口前请与 README 中的同名段落同步；不一致会让读者读到两套不同的承诺。
