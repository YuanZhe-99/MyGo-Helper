# 平台说明

`MyGo-Helper` 以统一的 Go 接口封装 **Windows**、**macOS**、**Linux** 与 **Android** 的原生操作系统安全机制。所有受支持目标平台均可在 `CGO_ENABLED=0` 下仅凭 Go 标准库与 `golang.org/x/sys` 完成编译与运行。

| 平台 | 测试 / 支持架构 | 适用包 | 核心系统机制 |
|---|---|---|---|
| **Windows** | `amd64`、`arm64`、`386` | `fsutil`、`localipc`、`bundlesig`、`service`、`signcli`、`sessionagent`、`storemove` | Win32 所有者与受保护显式 DACL、`AF_UNIX` 对端 PID + 创建时间与强制完整性级别核验、Windows 服务控制管理器（SCM）、PE 头部校验 |
| **macOS** | `arm64`、`amd64` | `fsutil`、`localipc`、`bundlesig`、`service`、`signcli`、`sessionagent`、`storemove` | `LOCAL_PEERCRED`（`xucred`）、root 祖先链校验、`kern.maxfilesperproc` 文件描述符上限、`LaunchDaemon` plist 与 `launchctl`、Mach-O / 通用 Mach-O 校验 |
| **Linux** | `amd64`、`arm64`、`386`、`arm` | `fsutil`、`localipc`、`bundlesig`、`service`、`signcli`、`sealedkey`、`sessionagent`、`storemove` | `SO_PEERCRED` + `SO_PEERGROUPS`、`O_NOFOLLOW` 打开文件、`systemd` 服务/套接字/会话单元、`systemd-creds` 密钥封装、ELF 校验、控制台席位 `ACTIVE_UID` |
| **Android** | `arm64`、`amd64` | `fsutil`、`localipc`、`bundlesig`、`storemove` | 应用沙箱内 `AF_UNIX` `SO_PEERCRED` 及 SELinux `SO_PEERGROUPS` 回退、`installd` `u0_aN_cache` 目录校验、`os.Root` 原子与限长文件读写 |

## Windows

- **本机套接字对端核验（`localipc`）**：采用 `AF_UNIX` 流式套接字与 `WSAIoctl(..., SIO_AF_UNIX_GETPEERPID, ...)`（需 Windows 10 1803 或 Windows Server 2019 及以上版本）。由于短生命周期客户端断开后 PID 可能被内核复用，`PeerCredentials` 以 `PROCESS_QUERY_LIMITED_INFORMATION` 打开对端进程，比对 `GetProcessTimes` 进程创建时间与套接字 `accept` 时间戳，拒绝任何晚于 `accept` 启动的进程；随后读取进程令牌中的用户 SID、已启用且非仅拒绝的组 SID、`TokenElevation`、`IsRestricted`、`TokenIsAppContainer` 以及规范格式 `S-1-16-<RID>` 强制完整性级别标签（要求 `>= IntegrityMedium`，即 `0x2000`）。当非特权客户端调用 `ServerPeer` 核验 `LocalSystem` 服务时，即使内核拒绝打开高权限令牌，`ServerPeer` 仍会返回经套接字核实的对端 `PID`，供调用方与 `service.QueryService` 返回的服务进程 ID 比对。
- **文件系统安全、重解析点与原生 DACL（`fsutil`）**：统一拒绝 NTFS 符号链接与目录联接点/挂载点（`FILE_ATTRIBUTE_REPARSE_POINT`），通过 `GetFinalPathNameByHandleW` 解析包含 NTFS 联接点在内的真实路径（`ResolveRealPath`），并以 `FILE_FLAG_OPEN_REPARSE_POINT` 加 `FILE_TYPE_DISK` 校验打开普通磁盘文件。`LockDownAdminDir` 与 `LockDownSocketFile` 在需要时启用 `SeTakeOwnershipPrivilege`，直接通过 `SetNamedSecurityInfo` 设置 `SYSTEM`/`Administrators` 所有权与受保护显式 DACL（在正确识别套接字文件自身 `IO_REPARSE_TAG_AF_UNIX` 属性的同时，严格拒绝父目录上的任何重解析点）。`VerifyAdminOnlyPath` 适配 Windows 根目录与共享系统目录的默认权限模型（`C:\` 与 `C:\ProgramData` 允许普通用户新建子目录），在祖先目录上禁止非管理员持有 `DELETE`、`FILE_DELETE_CHILD`、`WRITE_DAC` 与 `WRITE_OWNER` 权限，同时在目标路径及普通文件的直接父目录上禁止任何非管理员写入权限。系统目录通过 `SHGetKnownFolderPath` 与 `GetSystemDirectory` 获取，`HardenDLLSearchOrder` 调用 `SetDllDirectory("")` 移除当前目录搜索。
- **服务管理与自更新（`service`、`bundlesig`、`sessionagent`）**：通过 Windows SCM 注册并修复自动启动的 `LocalSystem` 服务及 2 秒崩溃自动重启策略（`RegisterWindows`、`StopWindows`、`QueryService`）。`Spec.Replace` 会在 `BinDir` 内写入 `service.version`，使 `Spec.Inspect()` 无需拉起控制台子进程即可读取已安装版本。`UpdateSource` 先从卷根目录验证本地固定/可移动/内存磁盘类型（`GetDriveType`）再逐级检查子目录，防止目录联接点或 UNC 路径触发外部 SMB 身份认证。`VerifyExecutablePlatform` 校验 PE 可执行头部（`amd64`、`arm64`、`386`），`sessionagent.Bridge.Arguments` 校验绑定到 32 位 `HelperPID` 的 `\\.\pipe\<prefix>.agent.<hex>.down` 与 `.up` 命名管道对。
- **平台边界与限制**：`AF_UNIX` 要求 Windows 10 1803 及以上版本。替换正在运行的 `.exe` 时会将运行中映像改名为 `.old` 并将新二进制放入正式路径；若旧进程退出前系统仍锁定 `.old` 文件，残留备份会在下次更新或重启后完成清理。Windows 不支持 `sealedkey`（`systemd-creds`）。

## macOS

- **本机套接字对端核验（`localipc`）**：读取 `SOL_LOCAL` 层的 `LOCAL_PEERCRED`（`GetsockoptXucred`），获取内核在连接建立时记录的有效 `UID` 与用户组列表（`xucred.Groups`，并以 `Groups[0]` 作为主 `GID`）。`CheckSocketDir` 逐级向上校验直至 `RuntimeDir` 的目录所有权与 `0700`（私有）或非组/其他用户可写权限，防止在 `/tmp` 等共享目录中发生套接字替换劫持。
- **文件系统安全与文件描述符上限（`fsutil`）**：使用 `O_NOFOLLOW | O_NONBLOCK | O_CLOEXEC` 打开普通文件。`VerifyAdminOnlyPath` 允许 macOS 系统级根符号链接（如 `/etc -> private/etc` 与 `/var -> private/var`），因为其父目录 `/` 归属 `root`（`UID 0`）且组与其他用户均不可写；任何位于非 `root` 独占保护父目录中的符号链接仍会被拒绝。`RaiseFileLimit` 在调用 `setrlimit(RLIMIT_NOFILE)` 前先读取 `sysctl kern.maxfilesperproc` 上限，避免 `Rlimit.Max` 无上限时触发 `EINVAL`，从而可靠提升 `launchd` 默认的 256 文件描述符软上限并传递给子进程。
- **服务管理与自更新（`service`、`bundlesig`、`sessionagent`）**：生成经过 XML 转义、保留含空格路径参数的 `LaunchDaemon` 属性列表（`service.Plist`），通过 `launchctl print system/<label>` 检查运行状态（`Spec.Inspect`），支持校验 `amd64` 与 `arm64` 的单架构及通用（`Fat`）Mach-O 可执行文件（`VerifyExecutablePlatform`），并校验用户会话代理的固定绝对路径 Unix 域套接字。
- **平台边界与限制**：macOS 内核 `xucred` 结构不包含对端 `PID`（`Peer.PID` 为 `0`，授权判定依托内核核验的 `UID` 与 `Groups`）。`Spec.InstallUnits` / `RemoveUnits` 与 `sealedkey` 为 Linux 专属实现；macOS 宿主将 `service.Plist` 写入 `/Library/LaunchDaemons` 后调用 `service.System("launchctl", ...)` 完成加载。

## Linux

- **本机套接字对端核验（`localipc`）**：通过 `SO_PEERCRED` 获取连接建立时的 `UID`、`GID`、`PID`，并通过 `SO_PEERGROUPS` 读取连接时刻的附加组列表（遇到 `ERANGE` 时动态扩容至最多 65,536 个组），确保权限撤销按连接即时生效且不存在 `/proc` 读取竞态。
- **文件系统安全与文件描述符上限（`fsutil`）**：以 `O_NOFOLLOW | O_NONBLOCK | O_CLOEXEC` 打开普通文件，核验 `root` 独占祖先链（`VerifyAdminOnlyPath` 允许 `root` 持有的 `/` 下存在 `/bin -> usr/bin` 等 `usr` 合并符号链接），严格从 `/usr/bin`、`/bin`、`/usr/sbin`、`/sbin` 解析系统二进制，并将 `RLIMIT_NOFILE` 软上限提升至最高 65,536（依次回退尝试 10,240 与 4,096）。
- **服务管理、凭据封装与控制台席位（`service`、`sealedkey`、`bundlesig`、`sessionagent`）**：通过 `InstallUnits` 与 `RemoveUnits` 渲染并管理常驻或套接字激活的 `systemd` 单元（`/etc/systemd/system/<name>.service`、启用 `NoNewPrivileges=yes` / `ProtectSystem=full` / `PrivateTmp=yes` 的可选 `<name>.socket`，以及可选的图形会话 `/etc/systemd/user/<name>-agent.service`）。`sealedkey.Seal` 与 `Open` 调用 `/usr/bin/systemd-creds`（`encrypt`/`decrypt --name=<name> - -`）利用主机 `systemd` 密钥及可用 TPM2 策略加解密 32 字节密钥。`VerifyExecutablePlatform` 校验 ELF 二进制头部（`amd64`、`arm64`、`386`、`arm`），`sessionagent.SeatUID` 从 `systemd-logind` 席位文件提取非 root 活动控制台用户 UID。
- **平台边界与限制**：`service` 单元安装面向采用 `systemd` 的发行版；`sealedkey` 要求可信系统目录中存在 `systemd-creds` 且主机已初始化 `/var/lib/systemd/credential.secret`（或可用 TPM2）。

## Android

- **进程内应用沙箱模型**：在 Android 上，Go 代码运行在应用独立的 UID/SELinux 沙箱进程内，而非独立的 root 系统守护服务中。
- **本机套接字适配（`localipc`）**：`SocketCredentials` 读取 `SO_PEERCRED`（`UID`、`GID`、`PID`）；当 Android SELinux 拦截 `SO_PEERGROUPS` 返回 `EACCES`、`EPERM` 或 `ENOPROTOOPT` 时，将其视为空附加组列表正常返回，利用 `SO_PEERCRED` 精确识别应用沙箱自身 UID。对于应用缓存目录内的非私有套接字，`CheckSocketDir` 识别 Android `installd` 目录权限约定（归属 `(u0_aN, u0_aN_cache)`、权限为 `0771`，其中 `gid >= 20000` 且 `gid == uid + 10000`），并在向上核验祖先目录到达系统持有的 `/data/user/0/<package>` 边界（`uid < 10000`）时停止。
- **文件系统与状态原语（`fsutil`、`bundlesig`、`storemove`）**：原子文件与 JSON 写入、`os.Root` 受限限长文件操作、`RaiseFileLimit`、签名校验以及 `storemove` 状态交接逻辑均可在无 CGO 条件下直接运行。
- **平台边界与限制**：Android 应用不安装 root 系统服务，因此不使用特权服务注册（`service`）、`systemd-creds` 封装（`sealedkey`）与桌面控制台会话代理桥接（`sessionagent`）。

## 验证覆盖范围

持续集成工作流（`.github/workflows/verify.yml`）在 `ubuntu-latest`、`windows-latest` 与 `macos-latest` 三大平台上以 `GOWORK=off` 运行完整检查：
- `gofmt -l .`、`go mod tidy -diff` 与 `go vet ./...`
- 覆盖全部子包的 `go test ./...`、`go test -race ./...` 与 `CGO_ENABLED=0 go test ./...`（在临时目录中验证真实的 Unix/`AF_UNIX` 对端凭据、Windows 强制完整性 SID 解析、ACL 锁定与拒绝路径、无 TOCTOU 双签名发布包校验、`.new`/`.old` 事务替换与失败回滚、`storemove` 异常分支以及系统符号链接别名处理，全程不在宿主机安装任何特权服务）
- `go run ./tools/checkdocs` 校验 `doc/en-us/` 与 `doc/zh-cn/` 的结构一致性
- `guard/TestNoDomainLeak` 与 `go list -deps ./...` 过滤检查，确保零领域词泄漏与零 GUI/窗口库依赖
