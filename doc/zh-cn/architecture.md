# 架构设计

**MyGo-Helper** 面向 Windows、macOS、Linux 与 Android 上的 Go 应用提供无界面文件系统加固、本机对端身份授权、密码学发布包校验、特权服务生命周期管理、凭据封装、会话代理校验以及有状态身份交接原语。

## 设计原则与边界

- **调用方自持信任锚点与标识符**：各宿主应用自行提供服务名称、系统标签、套接字路径、白名单文件名、Ed25519 与后量子 ML-DSA-65 公钥、独立归档签名域以及通信协议。`MyGo-Helper` 不内置任何特定应用的公钥、服务标识或业务策略。
- **默认拒绝与失败关闭（Fail-Closed）**：未知调用方、未登记协议动作、受限或低完整性令牌、格式错误的公钥、不可读清单、残缺双签名、非白名单文件名、不匹配的可执行文件头部以及符号链接或 Windows 重解析点一律直接拒绝。
- **严格无界面与领域中立边界**：`MyGo-Helper` 中的任何包均不导入图形界面框架、窗口库或下游应用代码。自动化门禁同时检查完整的 `go list -deps ./...` 依赖图，并通过 `guard` 扫描全仓已跟踪与未跟踪文件以阻断领域词泄漏。

## 包分层架构

| 层次 | 包 | 职责 |
|---|---|---|
| 文件系统与系统边界 | `fsutil` | 原子写入、`os.Root` 受限限长普通文件读写、Windows 原生 DACL、root/管理员祖先链校验、固定系统工具解析、进程启动加固 |
| 本机传输与访问控制 | `localipc`、`sessionagent` | 套接字目录核验、残留套接字安全清理、内核对端凭据、强制完整性级别与 PID 复用防护、泛型 `ScopeTable` 授权、活动控制台席位与会话桥接校验 |
| 发布包密码学完整性 | `bundlesig`、`signcli` | Ed25519 + FIPS 204 ML-DSA-65 清单签名与 `os.Root` 校验、域隔离归档包签名、ELF/PE/Mach-O 架构校验、环境变量注钥签名命令行 |
| 服务生命周期与机密管理 | `service`、`sealedkey`、`storemove` | 绑定安装来源的安装与自更新、带倒序回滚的暂存替换、SCM/`systemd`/`launchd` 集成、合并事件的双步确认自动停用、`systemd-creds` 封装、经核验的身份存储迁移 |
| 仓库边界核验 | `guard`、`tools/checkdocs` | 领域中立内容扫描与多语言 Markdown 结构镜像校验 |

## 文件系统与路径安全

特权助手经常需要读取低权限用户可访问目录中的输入，或与普通用户共享同一磁盘分区。`fsutil` 从底层阻断路径重定向与半写入损坏风险：

- **受限 `os.Root` 操作**：`ReadRegularFileInRoot` 与 `WriteFileAtomicInRoot` 严格在已打开的 `*os.Root` 句柄内处理单层安全文件名（`SafePathComponent`）。操作前通过 `Lstat` 确认普通文件属性，打开后校验 `os.SameFile` 防止竞态替换，强制执行字节上限（`ErrTooLarge`），以 `O_CREATE | O_EXCL` 创建并落盘同步临时文件，并在原子改名前再次复查符号链接。
- **禁止跟随链接的路径打开**：`ReadRegularFileLimited` 在 Unix 上使用 `O_NOFOLLOW | O_NONBLOCK | O_CLOEXEC`，在 Windows 上使用 `FILE_FLAG_OPEN_REPARSE_POINT` 并校验 `FILE_TYPE_DISK`，拒绝符号链接、NTFS 目录联接点、命名管道（FIFO）与设备节点（`ErrSymlink`、`ErrNotRegular`）。
- **管理员祖先链核验与原生 DACL**：`VerifyAdminOnlyPath` 从文件系统根逐级核验至目标路径。在 Unix 上，每一级祖先必须归属 `UID 0` 且未开启组或其他用户写权限（`0022`）；仅当符号链接所在的父目录本身由 `root` 独占且不可被非 `root` 写入时，才允许操作系统级根符号链接（如 macOS 的 `/etc -> private/etc` 或 Linux 的 `/bin -> usr/bin`）。在 Windows 上，所有路径组件均不得为重解析点，所有者必须为 `SYSTEM`、`Administrators` 或 `TrustedInstaller`，且非空 DACL 不允许非管理员修改或替换父目录；`LockDownAdminDir` 与 `LockDownSocketFile` 直接调用 Win32 安全 API 写入受保护的显式 DACL，无需调用外部子进程。
- **可信执行环境**：`SystemBin` 仅在固定的操作系统二进制目录（Unix 上的 `/usr/bin`、`/bin`、`/usr/sbin`、`/sbin`；Windows 上的 `System32` 与 `System32\WindowsPowerShell\v1.0`）内解析可执行工具，并配合 `TrustedPATH()` 使用。`HardenDLLSearchOrder` 将当前工作目录移出 Windows DLL 搜索路径，`RaiseFileLimit` 直接调用 `syscall.Setrlimit` 提升 `RLIMIT_NOFILE`，确保子进程继承提升后的文件描述符上限。

## 安装与更新

每个宿主应用独立提供允许与必需的文件名列表、主 Ed25519 发布公钥、可选的后量子 ML-DSA-65 公钥以及链接期签名策略（`RequireSigned`）。一旦配置了第二把（`PQ`）公钥，`bundle.sig`（Ed25519）与 `bundle.pqsig`（确定性 ML-DSA-65，FIPS 204）**两份签名**都必须对序列化后的 `bundle.json` 原文（上限 1 MiB）校验通过。公钥格式错误、清单不可读、出现非白名单文件、哈希不匹配或缺少第二份签名均立即失败关闭。仅当构建策略与安装调用双方都显式允许未签名安装、且目标目录内不存在任何签名标记文件（`bundle.json`、`bundle.sig`、`bundle.pqsig`）时，开发态安装（`Verifier.ReadInstall`）才接受未签名文件。`signcli` 以排他模式（`O_CREATE | O_EXCL`，权限 `0600`）新建私钥文件，且仅对白名单内的普通文件签名。独立下载包通过 `SignPackage` 与 `VerifyPackage` 绑定调用方提供的独立域前缀，使归档包签名与清单签名无法混用。

特权二进制存放在受管理员保护的安装目录（`Spec.BinDir`）中。在打开发布包前，`Spec.ReadSource` 与 `UpdateSource` 会核对 `helper.json` 中记录的初始安装路径，拒绝网络共享/UNC 路径（`\\server\share`）以及任何包含符号链接或 NTFS 联接点的路径（防止以 `SYSTEM`/`root` 身份触发外部 SMB 认证或路径劫持），并通过 `VerifyExecutablePlatform` 校验主程序头部（ELF、PE、单架构或通用 Mach-O）与当前 `GOOS` 和 `GOARCH` 完全匹配。`Verifier.Read` 在单个 `os.OpenRoot` 内一次性读取并校验全部文件字节（`Bundle.Data`，默认单文件上限 256 MiB），安装流程直接使用内存中的已校验字节，不再二次读取用户可写目录，彻底消除 TOCTOU 窗口。

`CheckVersion` 强制执行语义化版本递增（仅当显式开启 `allowRebuild` 且新旧构建标识均非空且不同时才允许同版本号替换）。`InstallBundle` 在 `os.OpenRoot` 内先将所有新文件暂存为 `<name>.new` 并执行宿主的 `prepare` 钩子，随后将旧文件移至 `<name>.old` 并把 `.new` 原子改名为正式文件。改名循环中若发生任何错误，事务会按倒序还原已完成的改名、合并回滚错误信息，并在必要时保留可恢复的 `.old` 备份。该重命名事务覆盖常规读写错误；若在多次改名中途遭遇断电，下次安装会明确提示先恢复残留的 `.old` 文件（`recover "<name>.old" before installing`），以便宿主在启动阶段执行恢复。在 Windows 重新安装时，`DropPending` 会清理 `PendingFileRenameOperations` 中针对服务目录的旧待删记录，避免系统重启时误删新安装的文件。

## 会话与身份

本机 IPC 安全依托内核在建立连接时捕获的对端凭据，而非请求载荷中的自报字段。`localipc.PeerCredentials` 在 Linux 上读取 `SO_PEERCRED` 与 `SO_PEERGROUPS`（当 Android SELinux 限制 `SO_PEERGROUPS` 时平滑回退），在 macOS 上读取 `LOCAL_PEERCRED`（`xucred`），在 Windows 上通过 `SIO_AF_UNIX_GETPEERPID` 结合进程令牌检查识别对端。由于 Windows `AF_UNIX` 仅返回对端 PID，`PeerCredentials` 会比对对端进程的内核创建时间（`GetProcessTimes`）与服务端 `accept` 时间戳，直接拒绝晚于 `accept` 启动的进程以挫败 PID 复用冒充。同时，Windows 对端必须持有非受限、非 AppContainer 且强制完整性级别不低于 `IntegrityMedium`（`0x2000`）的令牌；普通操作员可凭标准中完整性桌面令牌执行获准操作，而 `Peer.IsAdmin` 则独立要求同时具备 `Administrators`（或 `SYSTEM`）成员身份及已提权的 UAC 令牌。

`Permissions.Grant` 将经核验的 `Peer` 映射为 `Denied`、`Read`、`Write` 或 `Owner`，再由 `ScopeTable.Allows` 强制校验每个动作所需的最低权限范围并拒绝未定义动作。仅套接字所有者（`OwnerUID` / `OwnerSID`）及非私有套接字上显式列出的操作员个人账户（`WriteUIDs` / `WriteSIDs`）可获得 `Owner`；所有基于组的授权（`WriteGIDs`、`ReadGIDs`、`GroupSIDs`、`AdminsWrite`）最高只授予 `Write` 或 `Read`，**绝不**提升为 `Owner`。`Socket.Listen` 会向上核验直至 `RuntimeDir` 的父目录所有权（`CheckSocketDir`），并仅在确认既有路径为套接字、探测连接返回 `ECONNREFUSED` / `WSAECONNREFUSED` 且底层文件节点未发生变化时才移除残留套接字。

应用路径缺失或不可读本身绝不授权自动删除用户或服务数据。`Missing` 将本地磁盘上真实的 `ENOENT` 不存在与权限拒绝、网络路径或重解析点严格区分开来；自动停用仅在宿主显式开启 `Spec.SelfDisable` 且相隔至少一分钟的连续两次检查均确认主程序真实缺失后才会触发。`Spec.WatchAppGone` 按固定一分钟周期轮询；`Spec.WatchAppGoneOnChange` 则接入宿主目录变更事件：收到首次通知时立即检查，合并 250 毫秒窗口内的突发变更事件，首次发现缺失后安排至少一分钟后的二次缺失确认（重复事件无法缩短该等待期），在安装正常且事件通道保持活跃时以 15 分钟周期做兜底检查，并在未提供事件通道或通道关闭后自动回退为一分钟轮询。

在 Linux 上，`sealedkey` 在 `TrustedPATH()` 环境下通过私有标准输入/输出管道调用 `/usr/bin/systemd-creds` 封装和解封 32 字节密钥，不在命令行参数或日志中暴露机密。`sessionagent` 负责核验非 root 活动控制台席位记录（`SeatUID`）、校验严格的 Windows 单向命名管道对（绑定 32 位 `HelperPID` 的 `\\.\pipe\<prefix>.agent.<hex>.down` / `.up`）或固定绝对路径 Unix 套接字（`Bridge.Arguments`），并限制输入消息体积（`ReadBounded`）。在用户进程与服务进程不同运行方式之间迁移有状态身份时，`storemove.Move` 先核验两端 `Version` 与 `Build` 一致、源存储已解锁且目标端支持 `"os-store"` 持久化（`CheckPersistence`），再使用一次性 192 位随机口令传输单次加密导出文档，并在目标端再次确认 `Version`、`Build`、`DeviceID` 与 `"os-store"` 状态无误后才调用 `src.Park` 将源端驻车。
