# OMyAIPC（孵化占位项目）

> 中文优先。此仓库目前只提供公开安全的项目骨架，尚未承诺可用的安装、管理或跨平台能力。

OMyAIPC 的目标是帮助用户检查 AI PC 环境、形成可审阅的确定性计划，并以可回滚的方式管理明确声明的工具配置。首个公开迭代会先验证数据边界、贡献流程和安全扫描，再逐步增加能力。

## 当前状态

- **阶段**：OpenTSC incubator placeholder
- **可用内容**：治理文件、数据分类政策、公开安全扫描器和测试夹具
- **不包含**：真实机器配置、原始日志、凭据、远程服务或自动化安装

## 参与方式

请先阅读 [PROJECT.md](PROJECT.md)、[CONTRIBUTING.md](CONTRIBUTING.md) 和 [SECURITY.md](SECURITY.md)。所有示例都必须使用合成数据和占位符。

## 安全边界

公开仓库不保存本机状态。提交前请运行：

```text
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
```

如果扫描发现身份、凭据、机器路径、原始日志或禁止目录，提交必须停止。这个占位项目不代表 OpenTSC 的背书，也不承诺永久免费令牌、全平台支持或无人值守安全。
