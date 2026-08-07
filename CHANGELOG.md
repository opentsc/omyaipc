# 变更记录

## 未发布

- 加入只管理 OpenCode CLI Linux x64 二进制的最小四命令生命周期（每个命令都是独立子命令，参数与默认值如下）：

  ```text
  go run ./cmd/omyaipc install [--version x.y.z]
  go run ./cmd/omyaipc upgrade [--version x.y.z]
  go run ./cmd/omyaipc rollback
  go run ./cmd/omyaipc uninstall
  ```

  install 与 upgrade 通过官方 `anomalyco/opencode` GitHub Releases API 解析 latest 或精确版本，唯一 `opencode-linux-x64.tar.gz` 资产，强制大小 + SHA-256 校验，暂存 `--version` 精确版本校验，受管根目录 `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`，单 previous 二进制回滚，`uninstall` 保留 OpenCode 配置/数据/状态/缓存。install 与 upgrade 的唯一成功证据是 stdout 上的 `installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` 一行，本切片不写 `install-receipt.json`、`install-lock.json`、journal 或任何结构化回执。安全门禁：Linux amd64、glibc、非 root、Desktop 已装、当前用户有活动 OpenCode/Desktop 进程、未受管激活链接均被阻止。Doctor 与 Schema-driven 通用执行引擎保持只读/未实现。
- 建立中文优先的公开安全仓库骨架。
- 增加数据分类政策和公开安全扫描测试夹具。
