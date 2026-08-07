# OMyAIPC Doctor 契约

> 状态：当前实现默认提供 facts 和采集状态；`--recommend` 会在同一份 facts 上附加 deterministic assessment/recommendations。user-approved plan 仍属于路线图能力。OpenCode CLI 的四命令二进制管理器 (`cmd/omyaipc`) 是一个独立的显式入口，不由 Doctor 调用或生成。

## 契约总览

Doctor 的长期契约按四层排列：

```text
facts -> deterministic assessment -> recommendations -> user-approved plan
```

每一层都有独立输入和输出：

1. **facts** 读取当前 Linux 工作区可观察的系统和工具事实。
2. **deterministic assessment** 在同一份 facts 上生成可重复的状态判断，不执行修改。
3. **recommendations** 根据 assessment 生成带理由的建议，不替用户批准。
4. **user-approved plan** 把用户确认的建议变成受 Schema 约束的计划，供未来 Go engine 审阅和执行。

当前版本默认停在第一层；`--recommend` 会把第二层附加到同一份 facts 上。顶层 `status`、`support` 和网络状态只表示采集状态与 Linux 支持边界，不是安装建议、兼容性结论或执行计划。

## 当前入口

```text
./scripts/doctor.sh
./scripts/doctor.sh --json
./scripts/doctor.sh --recommend
./scripts/doctor.sh --json --recommend
./scripts/doctor.sh --help
```

默认输出是面向人的文本，`--json` 输出机器可读对象；`--recommend` 会附加 deterministic assessment/recommendations。Doctor 只读，不保存真实主机资料，不写入 public export，不安装、升级、卸载或配置工具。它没有 apply、verify、rollback、GUI 或 Agent 入口，也不调用或调度 `cmd/omyaipc`。

## Facts 输出

当前 JSON 输出包含以下字段。缺失的值使用 `unavailable`，没有 GPU 时 `gpus` 是空数组。

`--json` 对 JSON 字符串中的反斜杠、引号和所有可表示的 ASCII 控制字节 `0x01`-`0x1F` 使用 RFC 8259 兼容转义，同时保留 UTF-8 字节；Bash 无法在变量中表示 NUL (`0x00`)，因此该字节不属于可采集的输入范围。

| 字段 | 当前事实 |
|---|---|
| `os` | `uname` 返回的操作系统名称 |
| `arch` | `uname` 返回的架构 |
| `support` | Linux 为 `supported`，其他系统为 `unsupported`，并带原因 |
| `system` | Linux 发行版名称、版本和内核 |
| `cpu` | CPU 型号和核心数 |
| `memory` | 总内存、可用内存、swap 总量和可用量 |
| `storage` | 总容量、可用容量和采集状态 |
| `disk` | 工作区所在文件系统的状态和可用空间 |
| `gpus` | NVIDIA、AMD 或 Intel 的可观察名称、显存和内存类型 |
| `commands` | 已登记 AI 工具命令的 `present` 或 `absent` 状态 |
| `git` | Git 是否可见以及版本文本 |
| `go` | Go 是否可见以及版本文本 |
| `network` | 默认网络探测的状态与原因，或显式 offline 状态 |
| `proxy` | 是否存在代理环境变量，不记录代理值 |
| `status` | 采集整体为 `ok` 或 `warning` |

`--recommend` 额外附加 `assessment` 和 `recommendations`。已登记的命令集合是 OpenCode、Claude、Codex、Paperclip、WorkBuddy、ULW、Pi、Ollama、ComfyUI 和 Paseo。命令的 `present` 只说明 PATH 中可见，不说明已登录、可调用、兼容或受 OMyAIPC 管理。

## 采集和退出语义

- Linux 主机在能完成基本识别时报告 `support.status=supported`。
- 非 Linux 主机报告 `support.status=unsupported`，并以稳定的退出状态 2 结束。OMyAIPC 永远只支持 Linux。
- 网络探测失败或显式 offline 会使采集状态成为 warning 或 unavailable；缺失 Linux proc/os-release 基础事实也会使顶层采集状态为 warning，但不会把网络失败解释成工具兼容性结论。
- `gpus` 的结果来自可观察的系统接口。缺失驱动、权限或工具时，字段保持 `unavailable` 或空数组，不猜测硬件。
- Doctor 通过环境变量接受合成测试的 proc、sys、os-release 和网络输入。测试可以重放相同事实而不接触真实机器数据。

## `--recommend` 与未来层

### Deterministic assessment

`--recommend` 使用 builtin-v1 规则版本，在同一份 facts 上生成可重复的 assessment。相同 facts 和相同规则版本必须产生相同 assessment。当前 `status` 和 `support` 只属于事实采集结果，不等于完整 assessment。

### Recommendations

`--recommend` 生成稳定排序的 recommendations。建议必须说明事实依据、风险、缺失前置条件和是否需要用户决定，且只在现有 facts 上做读-only 判断。当前 Doctor 不生成 user-approved plan。

### User-approved plan

路线图会把用户明确批准的建议转成 canonical plan。计划必须通过 Schema，绑定 desired 和 observed 摘要，保留审批记录，并为未来执行准备 receipts、verify 和 rollback。当前没有可执行的 plan，也没有 OMyAIPC apply。

### 与 OpenCode CLI 生命周期命令的边界

OpenCode CLI 二进制管理器的四个命令（`go run ./cmd/omyaipc install [--version x.y.z]`、`go run ./cmd/omyaipc upgrade [--version x.y.z]`、`go run ./cmd/omyaipc rollback`、`go run ./cmd/omyaipc uninstall`）是独立的显式入口，**不属于** Doctor 的 facts、assessment、recommendations 或未来的 user-approved plan 层。Doctor 不会生成、调度或审计这些命令；它们也没有通用 receipts、install-lock、approval 记录或崩溃事务保证。当前只支持单一工具的 Linux x64 二进制。

## 模型建议边界

管理模型推荐顺序必须可配置。用户意图指定的推荐是 **GPT-5.6 Terra Fast 或 Kimi K3** 作为 preferred management model，**GLM-5.2** 作为 fallback。这个配置不代表项目捆绑模型访问。

首次 bootstrap 可以使用 OpenCode 当时可用的免费模型。可用性、费用、配额和隐私条款由第三方决定，项目不保证免费或永久可用。Doctor 不读取、生成或保存任何凭据。

## 隐私和证据边界

Doctor 的真实输出和运行证据属于 private local management，不进入公开核心或 public export。公开示例只使用合成数据和 `<home>` 等抽象占位符。公开导出边界是 `governance/public-export-allowlist.txt` 与 `scripts/export-public.sh`，由 `tests/export-allowlist-test.sh` 覆盖。最终发布 QA 必须再次跑这套测试并把 receipt 留在私有证据根。

## 验证

Doctor 的行为由 `tests/doctor-test.sh` 的合成夹具覆盖，包括 Linux、非 Linux、offline、无 GPU，以及 NVIDIA、AMD、Intel 事实。当前版本的文档断言应同时确认：本契约写 facts 和 `--recommend` 下的 assessment/recommendations，但未把 user-approved plan、apply、GUI 或 Agent 写成当前能力。

文档改动属于 docs-only TDD 豁免，因为没有生产行为变化。文档验证使用确定性的内容断言、Markdown 链接检查、`cmd/publicscan`、知识库检查和共享 Go 门禁。

## Provenance

本项目的公开来源与合并边界见 [docs/provenance.md](provenance.md)。
