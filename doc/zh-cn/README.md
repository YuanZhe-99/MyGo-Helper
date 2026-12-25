# MyGo-Helper 文档

**MyGo-Helper**（`github.com/YuanZhe-99/MyGo-Helper`）是一个无界面、领域中立的 Go 基础库，面向 **Windows、macOS、Linux 与 Android** 提供加固文件系统操作、内核级本机套接字对端授权、双签名发布包校验、特权服务事务更新、Linux 凭据封装、桌面会话代理校验以及经过身份核验的存储交接能力。

`doc/en-us/` 为权威英文参考文档，`doc/zh-cn/` 为其完整简体中文结构镜像。

## 指南与参考

| 文档 | 读者 | 内容概要 |
|---|---|---|
| [user-guide.md](user-guide.md) | 集成开发者与发布运维 | 模块安装、`fsutil` 路径加固、`signcli` 密钥生成与发布包签名、`localipc` 监听与权限表、`service` 生命周期、`sealedkey`、`sessionagent`、`storemove` 与故障排查 |
| [architecture.md](architecture.md) | 集成开发者与贡献者 | 安全边界、调用方自持信任锚、`os.Root` 发布包校验、事务替换更新、本机对端凭据、会话与存储交接不变量 |
| [platform-notes.md](platform-notes.md) | 集成开发者与贡献者 | Windows、macOS、Linux 与 Android 的底层系统机制、自动化验证覆盖范围及真实平台边界 |
| [development.md](development.md) | 贡献者 | 工具链要求、完整验证门禁、临时根目录测试规范、无界面依赖检查、与宿主应用联合开发流程 |
| [third-party.md](third-party.md) | 集成开发者与贡献者 | 直接 Go 模块依赖、密码学原语、BSD-3-Clause 与 MIT 许可证署名说明 |
| [translation-guide.md](translation-guide.md) | 贡献者 | `tools/checkdocs` 强制执行的结构对齐规则、技术写作约定与中英术语表 |
| [version-history.md](version-history.md) | 集成开发者与贡献者 | 已发布标签版本记录与经核验的工具链/依赖版本 |
| [functions/INDEX.md](functions/INDEX.md) | 集成开发者与贡献者 | 按包整理的核心职责与主要导出类型、函数及错误清单 |

## 固定上游版本

| 组件 | 版本 | 权威来源 |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| `github.com/cloudflare/circl` | v1.6.5 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/sys` | v0.51.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/mod` | v0.44.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
