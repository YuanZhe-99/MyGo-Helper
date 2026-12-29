# 版本历史

## v0.1.2

- **服务自动停用变更通知**：新增 `Spec.WatchAppGoneOnChange`，在 250 毫秒窗口内合并突发目录变更事件，首次发现安装缺失后仍保持不可缩短的一分钟二次缺失确认窗口，安装正常时按 15 分钟周期做兜底检查，无可用事件源时自动保持一分钟轮询。
- **经核验的工具链与依赖版本**：Go `1.27.5`、`github.com/cloudflare/circl` `v1.6.5`、`golang.org/x/mod` `v0.44.0` 与 `golang.org/x/sys` `v0.51.0`（直接依赖未变）。

## v0.1.1

- **依赖更新**：将 `golang.org/x/mod` 从 `v0.43.0` 升级至 `v0.44.0`（在 Go `1.27.5` 下核验 `github.com/cloudflare/circl` `v1.6.5` 与 `golang.org/x/sys` `v0.51.0` 已为最新，保持不变）。
- **文档重构**：扩充根目录 `README.md`，新增双语 `doc/{en-us,zh-cn}/user-guide.md`，全面更新 `architecture.md`、`platform-notes.md`（Windows、macOS、Linux 与 Android 底层系统机制与平台边界）、`development.md`、`third-party.md`、`translation-guide.md` 与按包整理的 `functions/INDEX.md`，并重构 `AGENTS.md`。

## v0.1.0

`github.com/YuanZhe-99/MyGo-Helper` 首个公开版本：

- **`fsutil`**：原子文件与 JSON 写入、`os.Root` 受限的防符号链接与防重解析点限长文件读写及替换、Windows 原生所有者与受保护显式 DACL 锁定、Unix/Windows 管理员祖先链核验、固定系统二进制解析（`SystemBin`、`TrustedPATH`）、Windows DLL 搜索顺序加固，以及可传递给子进程的 Unix `RLIMIT_NOFILE` 软上限提升（含 macOS `kern.maxfilesperproc` 上限适配）。
- **`localipc`**：带父目录所有权校验与残留套接字探测的 Unix/`AF_UNIX` 安全监听、内核对端凭据提取（Linux `SO_PEERCRED` + `SO_PEERGROUPS` 含 Android SELinux 回退、macOS `LOCAL_PEERCRED`、Windows `SIO_AF_UNIX_GETPEERPID` + 进程创建时间防 PID 复用与规范 `S-1-16-<RID>` 强制完整性级别检查），以及泛型 `ScopeTable` 最小权限范围授权。
- **`bundlesig` 与 `signcli`**：Ed25519 与可选后量子 FIPS 204 ML-DSA-65 发布清单签名及无 TOCTOU 的 `os.Root` 验签、域隔离独立归档包签名、ELF/PE/Mach-O 可执行文件架构校验，以及可复用的 `keygen` / `sign` / `bundle` 命令行工具包。
- **`service`、`sealedkey`、`sessionagent` 与 `storemove`**：绑定安装来源的特权服务安装与经语义化版本校验的事务二进制替换及倒序回滚、Windows SCM / Linux `systemd` / macOS `launchd` 管理辅助、显式启用的双次确认自动停用、通过 `/usr/bin/systemd-creds` 封装 32 字节密钥、桌面控制台席位与会话桥接传输校验，以及经构建/持久性/身份核验的用户与服务身份存储交接。
- **`guard` 与 `tools/checkdocs`**：领域中立仓库边界扫描器、无界面零 GUI 依赖约束，以及双语文档结构镜像校验工具。
- **经核验的工具链与依赖版本（2026-12-19）**：Go `1.27.5`、`github.com/cloudflare/circl` `v1.6.5`、`golang.org/x/sys` `v0.51.0`、`golang.org/x/mod` `v0.43.0`。
