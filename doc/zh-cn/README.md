# MyGo-Helper 文档

**MyGo-Helper**（`github.com/YuanZhe-99/MyGo-Helper`）是一个无界面、领域中立的 Go 基础库，面向 **Windows、macOS、Linux 与 Android** 提供加固文件系统操作、内核级本机套接字对端授权、双签名发布包校验、特权服务事务安装与自更新、Linux 凭据封装、桌面会话代理校验以及经核验的身份存储交接能力。

`doc/en-us/` 为权威英文参考文档，`doc/zh-cn/` 为其完整的简体中文结构镜像。

## 文档导航

| 分类 | 文档 | 读者 | 内容概要 |
|---|---|---|---|
| 集成与使用 | [user-guide.md](user-guide.md) | 集成开发者与运维人员 | 模块安装、`fsutil` 路径加固、`signcli` 密钥生成与发布包签名、`localipc` 监听与权限表、`service` 安装/自更新/自动停用、`sealedkey`、`sessionagent`、`storemove` 与常见拒绝错误排查 |
| 架构与安全边界 | [architecture.md](architecture.md) | 集成开发者与贡献者 | 调用方自持信任锚点、失败关闭校验、`os.Root` 受限发布包与文件系统安全、事务二进制替换、对端凭据、合并通知的自动停用、会话与存储交接不变量 |
| 架构与安全边界 | [platform-notes.md](platform-notes.md) | 集成开发者与贡献者 | Windows、macOS、Linux 与 Android 的原生系统机制、多平台原生 CI 与 Linux 宿主 Darwin 辅助验证覆盖范围及真实平台边界 |
| 开发、CI 与发布 | [development.md](development.md) | 贡献者与维护者 | 工具链要求、保留缓存迭代测试与完整验证门禁、临时根目录测试规范、联合开发流程、统一模块 CI、运行器路由、Linux 宿主 Darwin 检查及经核验的附注标签源码发布 |
| 开发、CI 与发布 | [translation-guide.md](translation-guide.md) | 贡献者 | `tools/checkdocs` 强制执行的结构镜像规则、技术写作约定、领域中立要求与中英术语表 |
| 参考与版本历史 | [functions/INDEX.md](functions/INDEX.md) | 集成开发者与贡献者 | 单包单行整理的包职责与主要导出类型、函数、方法、常量及哨兵错误索引 |
| 参考与版本历史 | [third-party.md](third-party.md) | 集成开发者与贡献者 | 直接 Go 模块依赖、标准库与工具署名说明及 MIT / BSD-3-Clause 许可证边界 |
| 参考与版本历史 | [version-history.md](version-history.md) | 集成开发者与贡献者 | 按标签版本记录的发布说明及经核验的工具链与依赖版本 |

## 固定上游版本

| 组件 | 版本 | 权威来源 |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| `github.com/cloudflare/circl` | v1.6.5 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/sys` | v0.51.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/mod` | v0.44.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
