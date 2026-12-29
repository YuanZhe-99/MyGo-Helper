# 包与函数索引

每一行严格对应 `github.com/YuanZhe-99/MyGo-Helper` 中的一个包，列出其核心职责以及主要导出的类型、函数、方法、常量与哨兵错误。

| 包 | 职责与主要导出声明 |
|---|---|
| `bundlesig` | 发布清单签名（`bundle.json`、Ed25519 `bundle.sig`、可选 FIPS 204 ML-DSA-65 `bundle.pqsig`）、无 TOCTOU 的 `os.Root` 发布包验签、开发态安装策略、域隔离独立归档包签名及 ELF/PE/Mach-O 可执行文件头部校验 · `Manifest`、`Bundle`、`Bundle.Names`、`Verifier`、`Verifier.Read`、`Verifier.ReadInstall`、`Sign`、`ParsePublicKey`、`ParsePQ`、`SignPackage`、`VerifyPackage`、`VerifyExecutablePlatform`、`ErrNoKey` |
| `fsutil` | 原子文件与 JSON 持久化、路径及 `os.Root` 内防符号链接与防重解析点的限长普通文件读写、Windows 原生所有者/DACL 锁定、root/管理员祖先链校验、固定系统二进制解析、DLL 搜索顺序加固及 Unix `RLIMIT_NOFILE` 软上限提升 · `WriteFileAtomic`、`WriteFileAtomicInRoot`、`ReadRegularFileLimited`、`ReadRegularFileInRoot`、`SafePathComponent`、`WriteJSON`、`ReadJSON`、`ResolveRealPath`、`IsReparseOrSymlink`、`VerifyAdminOnlyPath`、`VerifyNonWorldOrGroupWritable`、`SystemBin`、`TrustedPATH`、`HardenDLLSearchOrder`、`RaiseFileLimit`、`ErrSymlink`、`ErrNotRegular`、`ErrTooLarge`；Windows：`LockDownAdminDir`、`LockDownSocketFile`、`ProgramFilesDir`、`ProgramDataDir`、`SystemDir` |
| `guard` | 扫描已跟踪与未跟踪文件路径及 UTF-8 文本指纹的仓库领域中立边界检查 · `TestNoDomainLeak` |
| `localipc` | 本机 Unix/`AF_UNIX` 套接字目录校验、残留套接字恢复、连接时刻内核对端凭据提取（含 Windows 防 PID 复用与强制完整性级别核验）及默认拒绝的最小权限范围表 · `Peer`、`Peer.TrustedToken`、`Peer.IsAdmin`、`Peer.CallerKey`、`PeerCredentials`、`ServerPeer`、`IntegrityMedium`、`Permissions`、`Permissions.Grant`、`Scope`（`Denied`、`Read`、`Write`、`Owner`）、`ScopeTable`、`ScopeTable.Allows`、`Socket`、`Socket.Listen`、`CheckSocketDir`；Unix：`SecureSocket`、`SocketCredentials`；Windows：`ProcessIdentity`、`CurrentSID` |
| `sealedkey` | 在 Linux 上通过私有管道调用 `/usr/bin/systemd-creds` 加密封装与解封 32 字节服务凭据，不暴露命令行机密参数 · `Seal`、`Open` |
| `service` | 绑定安装来源的特权服务安装、带语义化版本检查与倒序回滚的事务二进制替换、Windows SCM / Linux `systemd` / macOS `launchd` 辅助原语及带事件合并的双步缺失确认自动停用 · `Spec`、`Spec.Path`、`Spec.Validate`、`Spec.ValidateWith`、`Spec.ReadFiles`、`Spec.ReadSource`、`Spec.Replace`、`Spec.Inspect`、`Spec.ServiceUnit`、`Spec.SocketUnit`、`Spec.AgentUnit`、`Spec.WatchAppGone`、`Spec.WatchAppGoneOnChange`、`Manager`、`Manager.Install`、`Manager.SelfUpdate`、`Manager.Uninstall`、`Manager.RestartFailed`、`Status`、`InstallBundle`、`CheckVersion`、`UpdateSource`、`DropPending`、`Missing`、`Plist`、`ErrBusy`；Linux：`Spec.InstallUnits`、`Spec.RemoveUnits`；Unix：`System`；Windows：`Spec.RegisterWindows`、`Spec.StopWindows`、`QueryService` |
| `sessionagent` | 非 root 活动控制台席位 UID 解析、桌面会话代理命名管道/套接字传输参数校验及限长消息读取 · `SeatUID`、`Bridge`、`Bridge.Arguments`、`ReadBounded` |
| `signcli` | 支持排他创建 `0600` 密钥文件与环境变量注钥签名的可复用发布签名命令行（`keygen`、`sign`、`bundle`） · `Config`、`Config.Run`、`Config.Sign`、`Keygen` |
| `storemove` | 在驻车源存储前核验构建版本、持久化能力与 `DeviceID` 一致性的用户/服务身份存储单次迁移 · `Status`、`Endpoint`、`Move`、`CheckPersistence`、`ErrBuild`、`ErrIdentity` |
| `tools/checkdocs` | 校验 `doc/*/` 各语言目录文件一一对应、标题层级、表格行数与围栏代码块逐字节一致性的文档检查工具 · `main` |
