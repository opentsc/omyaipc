# 贡献指南

感谢参与 OMyAIPC 孵化项目。中文说明优先，必要时可补充英文术语。

## 开始前

- 阅读 `PROJECT.md` 和 `SECURITY.md`。
- 只使用合成数据、占位符和可公开复现的测试。
- 不复制任何外部仓库历史、日志、配置、备份或本机路径。

## 提交前

```text
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
```

行为变化必须先有失败测试，再实现最小修复，并在提交说明中记录验证命令。提交保持小而可审阅；未完成的功能不要用文档暗示为已支持。
