# 变更记录

## 未发布

- 加入只管理 OpenCode CLI Linux x64 二进制的最小四命令生命周期 (`go run ./cmd/omyaipc install|upgrade|rollback|uninstall [--version x.y.z]`)：官方 `anomalyco/opencode` GitHub Releases API 解析最新或精确版本，唯一 `opencode-linux-x64.tar.gz` 资产，强制大小 + SHA-256 校验，暂存 `--version` 精确版本校验，受管根目录 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`，单 previous 二进制回滚，`uninstall` 保留 OpenCode 配置/数据/状态/缓存。安全门禁：Linux amd64、glibc、非 root、Desktop 已装、当前用户有活动 OpenCode/Desktop 进程、未受管激活链接均被阻止。Doctor 与 Schema-driven 通用执行引擎保持只读/未实现。
- 建立中文优先的公开安全仓库骨架。
- 增加数据分类政策和公开安全扫描测试夹具。
