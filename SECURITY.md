# 安全政策

请不要在 Issue、Discussion、提交或公开夹具中报告凭据、个人身份信息、主机信息、私有地址、原始日志或本机配置。

发现疑似安全问题时，请使用私下渠道联系维护者，并只提供合成复现步骤。不要把真实密钥、令牌或完整运行记录复制到仓库。

## 漏洞私下报告

项目仅维护一条公开私下渠道：项目仓库的 GitHub Security Advisories，地址为 <https://github.com/opentsc/omyaipc/security/advisories/new>。请在该页面提交新 Advisory 草稿；本仓库不保存任何提交者身份，也不会通过 Issue、Pull Request 评论、Discussion、邮件列表、私聊或社交媒体受理漏洞报告。

请只在 Advisory 草稿里写合成复现步骤、影响范围、最小可重现夹具和合成数据；真实主机名、私有 IP、用户路径、原始日志、密钥或令牌一律不要贴入。如果漏洞涉及私有证据根里的真实数据，请先在 Advisory 草稿里描述现象，再由维护者决定是否启用受治理的私有证据共享，详见 [`CONTRIBUTING.md`](CONTRIBUTING.md) 与 [`DATA-CLASSIFICATION.md`](DATA-CLASSIFICATION.md)。

请不要通过 Issue、Pull Request 评论、Discussion、邮件列表、私聊、社交媒体或第三方平台私下报告漏洞；这些渠道都不构成漏洞披露入口，且会污染公开仓库或扩大知情范围。

## 数据边界

公开仓库只接受可公开复现的源代码、测试和经过审阅的文档。设备状态、认证材料和运行证据属于私有数据；详见 `DATA-CLASSIFICATION.md`。

此项目处于孵化阶段，安全扫描是发布门槛之一，但不等于无人值守安全保证。
