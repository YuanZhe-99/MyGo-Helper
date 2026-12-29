# 用户指南

本指南介绍如何将 `github.com/YuanZhe-99/MyGo-Helper` 集成到 Go 后台服务、命令行工具以及桌面或移动端宿主应用中，涵盖启动与文件系统访问加固、发布密钥生成与发布包签名、本机套接字对端认证、特权助手服务管理（含合并变更通知的双步缺失确认）、Linux 凭据封装、桌面会话代理桥接校验以及跨运行方式的有状态身份存储迁移。

## 1. 安装与包选型

在 Go 1.27.5 及以上版本的模块中添加 `MyGo-Helper`：

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.2
```

按二进制实际职责按需导入子包。所有子包均为无界面实现，支持纯 Go 编译（`CGO_ENABLED=0`），且不包含任何特定应用的全局状态：

| 包 | 适用场景 |
|---|---|
| `fsutil` | 原子配置/状态写入、路径或 `os.Root` 内防符号链接与防重解析点的限长读取、Windows 原生 DACL、root/管理员路径核验、固定系统可执行文件解析、进程启动加固 |
| `localipc` | 需要内核核验调用方身份并实施最小权限范围控制的本机 Unix/`AF_UNIX` 控制或状态套接字 |
| `bundlesig` | 校验 Ed25519 + 可选后量子 ML-DSA-65 发布包、独立下载归档签名及 ELF/PE/Mach-O 可执行文件架构 |
| `signcli` | 构建宿主仓库专属的离线发布密钥生成与 CI 发布包签名命令行工具 |
| `service` | 安装、检查、事务更新与自动停用特权 Windows 服务、Linux `systemd` 单元或 macOS `LaunchDaemon` |
| `sealedkey` | 在 Linux 上通过 `/usr/bin/systemd-creds` 加密封装与解封 32 字节密钥 |
| `sessionagent` | 向桌面用户会话代理桥接请求前，核验活动控制台席位与传输参数 |
| `storemove` | 在非特权用户进程与特权服务进程之间无损交接有状态设备或凭据身份 |

## 2. 进程启动与文件系统加固（`fsutil`）

### 进程启动加固

在守护进程或特权助手的 `main()` 入口处，加固 Windows DLL 搜索顺序（通过 `SetDllDirectory("")` 移除当前工作目录）并通过 `syscall.Setrlimit` 提升 Unix 打开文件描述符软上限，使当前进程及后续拉起的子进程均继承更高的配额（`RaiseFileLimit` 在 Windows 上为安全的空操作）：

```go
package main

import (
	"log"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

func main() {
	fsutil.HardenDLLSearchOrder()
	fsutil.RaiseFileLimit(log.Printf)
}
```

### 原子持久化与受限 `os.Root` 读写

使用 `WriteJSON` / `ReadJSON` 读写 `0600` 权限的 JSON 状态文档（文件不存在时 `ReadJSON` 返回 `ok=false, err=nil`）；读取单个路径且拒绝跟随末尾符号链接或 Windows 重解析点时使用 `ReadRegularFileLimited`；在可能被低权限用户访问的目录内读写单层文件名时，配合 `os.OpenRoot` 使用 `ReadRegularFileInRoot` 与 `WriteFileAtomicInRoot`：

```go
package store

import (
	"os"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

type Config struct {
	ListenSocket string `json:"listen_socket"`
	AutoStart    bool   `json:"auto_start"`
}

func SaveConfig(path string, cfg Config) error {
	return fsutil.WriteJSON(path, cfg)
}

func LoadConfig(path string) (Config, bool, error) {
	var cfg Config
	ok, err := fsutil.ReadJSON(path, &cfg)
	return cfg, ok, err
}

func ReadBoundedCert(path string) ([]byte, error) {
	return fsutil.ReadRegularFileLimited(path, 64<<10)
}

func ReplaceStagedBinary(dir, name string, payload []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return fsutil.WriteFileAtomicInRoot(root, name, payload, 0o755)
}
```

### 管理员目录与可信系统命令

特权助手在向安装目录或状态目录写入二进制与敏感数据前应先锁定目录权限，并通过 `fsutil.SystemBin` 解析系统工具，切勿依赖外部继承的 `PATH`：

- **Windows**：调用 `fsutil.LockDownAdminDir(binDir, extraReadSIDs, inheritExtra, recursive)` 将所有者设为 `SYSTEM` 或 `Administrators`，并通过原生 Win32 安全 API 写入受保护的显式 DACL（遇到 NTFS 目录联接点或符号链接立即拒绝）。通过 `fsutil.ProgramFilesDir()`、`fsutil.ProgramDataDir()` 和 `fsutil.SystemDir()` 获取系统标准目录。
- **Unix 与 Windows**：信任既有服务目录前调用 `fsutil.VerifyAdminOnlyPath(binDir, true)` 校验整条祖先链（非特权上下文可调用 `fsutil.VerifyNonWorldOrGroupWritable(path)`）；检查候选路径时使用 `fsutil.ResolveRealPath` 与 `fsutil.IsReparseOrSymlink`；执行 `systemctl`、`launchctl` 等系统命令时使用 `fsutil.SystemBin(name)` 并固定环境变量 `PATH=` + `fsutil.TrustedPATH()`。

## 3. 发布密钥与发布包签名（`signcli` 与 `bundlesig`）

### 构建仓库专属签名命令行

在宿主应用仓库中创建轻量的 `tools/sign/main.go`，自定义专属的环境变量名与允许签名的文件名白名单：

```go
package main

import (
	"log"
	"os"

	"github.com/YuanZhe-99/MyGo-Helper/signcli"
)

func main() {
	cli := signcli.Config{
		KeyEnv:    "EXAMPLE_SIGN_KEY",
		PQEnv:     "EXAMPLE_SIGN_PQ_KEY",
		Files:     []string{"example-svc", "example-svc.exe", "example-cli", "example-cli.exe"},
		RequirePQ: true,
	}
	if err := cli.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
```

### 生成密钥与签名发布包

1. **离线一次性生成密钥**（`keygen` 以 `O_CREATE|O_EXCL` 和 `0600` 权限排他创建文件，拒绝覆盖已有文件，并向标准输出打印 `<base64-ed25519-pub>` 与 `pq: <base64-mldsa65-pub>`）：

```sh
go run ./tools/sign keygen -out release.key -pq-out release.pqkey
```

2. **在编译期注入公钥作为信任锚点**（例如通过 `-ldflags "-X main.releasePub=... -X main.releasePQPub=..."`），并将 `release.key` 与 `release.pqkey` 的 Base64 内容（支持 `keygen` 生成的 32 字节 ML-DSA-65 种子或完整序列化私钥）存入 CI 密钥管理系统。
3. **在发布构建中对各平台构建目录签名**（子命令 `sign` 与 `bundle` 等价）：

```sh
EXAMPLE_SIGN_KEY="$(cat release.key)" EXAMPLE_SIGN_PQ_KEY="$(cat release.pqkey)" \
  go run ./tools/sign sign -dir ./dist/windows-amd64 -version 1.4.0
```

该命令会在目标目录写入 `bundle.json`（版本号与实际存在的白名单普通文件 SHA-256 十六进制摘要）、`bundle.sig`（`bundle.json` 的 Ed25519 签名）以及 `bundle.pqsig`（`bundle.json` 的确定性 FIPS 204 ML-DSA-65 后量子签名）。

### 校验发布包与独立归档签名

使用 `bundlesig.Verifier` 在单个 `os.OpenRoot` 内一次性验签并读取全部清单文件，通过 `VerifyExecutablePlatform` 核对原生可执行文件头部与目标操作系统及 CPU 架构一致，并通过绑定独立域前缀的 `SignPackage` / `VerifyPackage` 对独立下载归档包签名验签（确保归档签名与 `bundle.json` 清单签名绝不混用）：

```go
package releaseverify

import (
	"crypto/ed25519"
	"runtime"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
)

const archiveDomain = "example-archive-v1:"

func VerifyStagedHelper(dir, exeName, edPubText, pqPubText string) (bundlesig.Bundle, error) {
	pub, err := bundlesig.ParsePublicKey(edPubText)
	if err != nil {
		return bundlesig.Bundle{}, err
	}
	pq, err := bundlesig.ParsePQ(pqPubText)
	if err != nil {
		return bundlesig.Bundle{}, err
	}
	v := bundlesig.Verifier{
		Key:          pub,
		PQ:           pq,
		AllowedFiles: []string{exeName},
		MaxFile:      128 << 20,
	}
	b, err := v.Read(dir)
	if err != nil {
		return bundlesig.Bundle{}, err
	}
	if err := bundlesig.VerifyExecutablePlatform(b.Data[exeName], runtime.GOOS, runtime.GOARCH); err != nil {
		return bundlesig.Bundle{}, err
	}
	return b, nil
}

func SignAndCheckArchive(archive []byte, priv ed25519.PrivateKey, pub ed25519.PublicKey) ([]byte, error) {
	sig, err := bundlesig.SignPackage(archiveDomain, archive, priv)
	if err != nil {
		return nil, err
	}
	return sig, bundlesig.VerifyPackage(archiveDomain, archive, sig, pub)
}
```

## 4. 本机身份认证 IPC（`localipc`）

### 在 Unix 与 Windows `AF_UNIX` 套接字上安全监听

`localipc.Socket.Listen` 会逐级校验直至 `RuntimeDir` 的父目录链均由当前用户持有且不含符号链接或重解析点（`CheckSocketDir`），探测既有套接字路径并**仅在**同一文件节点返回 `ECONNREFUSED` / `WSAECONNREFUSED` 时清理残留套接字，完成绑定后立即执行 `Secure` 回调收紧权限。在 `!windows` 构建文件中传入 `localipc.SecureSocket`，在 `windows` 构建文件中传入 `fsutil.LockDownSocketFile`：

```go
package ipc

import (
	"net"
	"os"

	"github.com/YuanZhe-99/MyGo-Helper/localipc"
)

func ListenControlSocket(sockPath, runtimeDir string, unixGroup int, secure func(string, os.FileMode, int) error) (net.Listener, error) {
	s := localipc.Socket{
		Path:       sockPath,
		RuntimeDir: runtimeDir,
		Mode:       0o660,
		Group:      unixGroup,
		Secure:     secure,
	}
	return s.Listen()
}
```

分平台 `Secure` 回调：`secure_unix.go`（`//go:build !windows`）调用 `localipc.SecureSocket(path, mode, group)`；`secure_windows.go`（`//go:build windows`）调用 `fsutil.LockDownSocketFile(path, []string{operatorSID}, false)`。

### 基于对端身份与权限范围授权请求

在 `ln.Accept()` 返回后立即记录 `accepted := time.Now()`，传入 `localipc.PeerCredentials(conn, accepted)` 读取内核对端凭据，并通过 `localipc.Permissions.Grant` 与 `localipc.ScopeTable.Allows` 校验请求动作：

```go
accepted := time.Now()
peer, err := localipc.PeerCredentials(conn, accepted)
if err != nil {
	_ = conn.Close()
	return
}

perms := localipc.Permissions{
	OwnerUID:    installingUID,
	OwnerSID:    installingSID,
	WriteGIDs:   []uint32{operatorGID},
	AdminsWrite: true,
}

grant := perms.Grant(peer)
if !actions.Allows(req.Action, grant) {
	// Reject unauthorized or unmapped action
	return
}
callerID := peer.CallerKey() // "sid:<SID>" on Windows or "uid:<UID>" on Unix
_ = callerID
```

内建强制执行的授权不变量包括：
- **显式所有者与组授权严格区分**：`OwnerUID` / `OwnerSID`（以及 `Private` 为 `false` 时显式列于 `WriteUIDs` / `WriteSIDs` 的个人操作员账户）获得 `localipc.Owner`；通过组关系（`WriteGIDs`、`GroupSIDs`、`AdminsWrite`）匹配的调用方最高只获得 `localipc.Write`，通过 `ReadUIDs` / `ReadGIDs` / `AllowOthersRead` 匹配的调用方获得 `localipc.Read`，组权限绝不提升为 `Owner`。当 `Private` 为 `true` 时，除 `OwnerUID` / `OwnerSID` 之外的所有调用方一律返回 `localipc.Denied`。
- **Windows 令牌安全过滤**：低完整性调用方（`< localipc.IntegrityMedium`，即 `0x2000`）、受限令牌、AppContainer 沙箱以及创建时间晚于 `accepted` 的进程（PID 复用）均会被自动拒绝。在 Windows 上记录安装者 SID 时可使用 `localipc.CurrentSID()` 或 `localipc.ProcessIdentity(pid)`。
- **客户端反向核验服务端**：客户端连接特权助手后可调用 `localipc.ServerPeer(conn)`，核验监听端在 Unix 上是否为 `UID 0`，或在 Windows 上是否与 `service.QueryService(serviceName)` 返回的系统服务 PID 一致。

## 5. 特权服务安装、自更新与自动停用（`service`）

### 构建 `service.Spec` 与 `service.Manager`

务必严格使用编译期常量与经操作系统核验的路径构造 `service.Spec`，切勿从不受信任的 IPC 请求中填充服务名称、安装目录或信任锚点公钥：

```go
pubKey, keyErr := bundlesig.ParsePublicKey(embeddedEd25519Pub)
pqKey, pqErr := bundlesig.ParsePQ(embeddedMLDSA65Pub)
if pqErr != nil && keyErr == nil {
	keyErr = pqErr
}

mgr := &service.Manager{
	Spec: service.Spec{
		Name:          "example-helper",
		Label:         "com.example.helper",
		DisplayName:   "Example Privileged Helper",
		Description:   "Manages privileged resources for Example",
		Executable:    exeName, // "example-helper" or "example-helper.exe"
		BinDir:        protectedBinDir,
		StateDir:      protectedStateDir,
		Required:      []string{exeName},
		Optional:      []string{cliName},
		RequireSigned: true,
		SelfDisable:   true,
		KeyError:      keyErr,
		Verifier: bundlesig.Verifier{
			Key:          pubKey,
			PQ:           pqKey,
			AllowedFiles: []string{exeName, cliName},
		},
	},
}
```

### 安装、自更新、状态查询与卸载

```go
package helperlifecycle

import (
	"path/filepath"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"github.com/YuanZhe-99/MyGo-Helper/service"
)

type helperState struct {
	AppDir string `json:"app_dir"`
}

func InstallFromApp(mgr *service.Manager, appDir string, registerOS func() error) error {
	return mgr.Install(appDir, false, func(cleanDir string, b bundlesig.Bundle) error {
		if err := mgr.Spec.Replace(b, nil); err != nil {
			return err
		}
		statePath := filepath.Join(mgr.Spec.StateDir, "helper.json")
		if err := fsutil.WriteJSON(statePath, helperState{AppDir: cleanDir}); err != nil {
			return err
		}
		return registerOS()
	})
}

func TriggerSelfUpdate(mgr *service.Manager, runningVersion string, restartOS func() error) error {
	if err := mgr.SelfUpdate("", runningVersion, false, nil, nil); err != nil {
		return err
	}
	if err := restartOS(); err != nil {
		mgr.RestartFailed()
		return err
	}
	return nil
}
```

跨平台生命周期要点：
1. **首次安装（`mgr.Install`）**：通过 `UpdateSource` 校验 `from` 为不含重解析点的本地目录，调用 `Verifier.ReadInstall` 验证签名（仅当 `allowUnsigned` 为 `true`、`RequireSigned` 为 `false`、`Verifier.PQ` 为 `nil` 且目录中不存在任何 `bundle.json`/`bundle.sig`/`bundle.pqsig` 标记时才允许开发态未签名安装），核对可执行文件头部匹配 `runtime.GOOS`/`runtime.GOARCH`，随后执行 `register(cleanDir, bundle)`。在注册回调中应先锁定 `BinDir` 与 `StateDir`（Windows 调用 `fsutil.LockDownAdminDir`，Unix 确保 `root` 所有权与 `0755`/`0700` 权限），再调用 `mgr.Spec.Replace` 暂存 `.new`、移置 `.old` 并完成事务替换（Windows 自动写入 `service.version`），将 `{"app_dir": cleanDir}` 写入 `helper.json`，最后注册系统服务（Windows `Spec.RegisterWindows(ready)`、Linux `Spec.InstallUnits()` + `service.System("systemctl", ...)`，或 macOS `service.Plist(label, args, extra)` + `service.System("launchctl", ...)`）。在 Linux 上配置 `Spec.Socket` 可生成加固的套接字激活单元（配合 `Spec.IdleExit` 实现按需待机），配置 `Spec.AgentSocket` 可生成 `/etc/systemd/user/<name>-agent.service`。
2. **签名自更新（`mgr.SelfUpdate`）**：重新核验 `fsutil.VerifyAdminOnlyPath(Spec.BinDir, true)`，从 `helper.json` 读取绑定安装路径（`Spec.ReadSource`），验证新发布包签名并通过 `CheckVersion(b.Version, running, false, "", "")` 拦截降级与同版本重放，事务替换全部二进制后置位内部重启闩锁（并发更新请求将返回 `service.ErrBusy`；若触发系统服务重启失败，调用 `mgr.RestartFailed()` 释放闩锁以便重试）。
3. **状态检查、卸载与重启待删清理**：调用 `mgr.Spec.Inspect()` 获取只读快照 `service.Status`（`Installed`、`Active`、`Background`、`Version`）；通过 `mgr.Uninstall(purge, remove)` 串行化卸载（Windows `Spec.StopWindows(true)` 或 Linux `Spec.RemoveUnits()`）；在 Windows 重新安装时调用 `service.DropPending(ops, []string{binDir, stateDir})` 剔除已停用旧实例留在 `PendingFileRenameOperations` 中的待删除项。

### 显式启用的双步缺失确认与变更通知合并

单次检测到应用目录缺失或不可读绝不会直接触发自动清理。当显式启用 `Spec.SelfDisable: true` 后，守护进程可监控 `helper.json` 中记录的应用目录，仅在连续两次确认本地真实 `ENOENT` 缺失后才执行自动停用（`service.Missing` 对权限错误、网络共享与符号链接/重解析点均返回 `false`）：

```go
// Poll every minute when no filesystem watcher is used:
if mgr.Spec.WatchAppGone(ctx, recordedAppDir) {
	// Application remained genuinely absent across two minute-spaced checks; retire service
}

// Or integrate an OS directory-change notification channel:
if mgr.Spec.WatchAppGoneOnChange(ctx, recordedAppDir, dirChangeEvents) {
	// Confirmed absent one full minute after initial detection; retire service
}
```

`Spec.WatchAppGoneOnChange` 在收到 `dirChangeEvents` 的首次通知时立即检查，在 **250 毫秒**窗口内合并突发事件，首次检测到应用缺失后启动不可被后续事件缩短的 **1 分钟**二次缺失确认计时器；当安装正常且事件通道保持开启时每 **15 分钟**执行一次兜底检查；若 `dirChangeEvents` 为 `nil` 或已关闭，则自动回退为 **1 分钟**固定周期轮询。

## 6. 凭据封装、会话代理与身份交接

### 在 Linux 上封装 32 字节密钥（`sealedkey`）

在可信系统目录装有 `systemd-creds` 的 Linux 主机上，通过私有标准输入/输出管道将 32 字节密钥绑定到主机密钥（及可用 TPM2 策略），全程不在命令行参数中暴露原始密钥：

```go
sealed, err := sealedkey.Seal(ctx, "master-store-key", raw32ByteKey)
// Persist sealed to disk (0600); unseal on next startup:
openedKey, err := sealedkey.Open(ctx, "master-store-key", sealed)
defer clear(openedKey)
```

### 校验桌面会话代理（`sessionagent`）

在特权助手向桌面用户会话代理分派交互提示或通知前，先校验当前活动控制台席位、传输参数与限长响应载荷：

```go
package sessionbridge

import (
	"io"
	"runtime"

	"github.com/YuanZhe-99/MyGo-Helper/sessionagent"
)

func ValidateDesktopBridge(seatData string, br sessionagent.Bridge, fixedUnixSock string, resp io.Reader) (uint32, map[string]any, []byte, error) {
	uid, ok := sessionagent.SeatUID(seatData)
	if !ok {
		return 0, nil, nil, io.ErrUnexpectedEOF
	}
	args, err := br.Arguments(runtime.GOOS, "example", fixedUnixSock)
	if err != nil {
		return 0, nil, nil, err
	}
	payload, err := sessionagent.ReadBounded(resp, 64<<10)
	if err != nil {
		return 0, nil, nil, err
	}
	return uid, args, payload, nil
}
```

- `SeatUID` 仅接受 `systemd-logind` 席位文件中唯一且非 root 的 `ACTIVE_UID=` 记录（`UID > 0`）。
- `Bridge.Arguments` 在 Windows 上强制校验单向命名管道对（带 1–128 位十六进制随机标签的 `\\.\pipe\<prefix>.agent.<hex>.down` 与 `.up`，以及非零 32 位 `HelperPID`），在 macOS 与 Linux 上强制匹配固定绝对路径 Unix 套接字（且管道字段为空、`HelperPID == 0`）。

### 跨运行方式迁移有状态身份（`storemove`）

当应用在非特权用户进程与特权助手服务两种运行方式之间切换、且必须保留既有持久化设备身份时，将两端适配为 `storemove.Endpoint` 并调用 `storemove.Move`：

```go
deviceID, err := storemove.Move(ctx, userEndpoint, serviceEndpoint, false)
```

`storemove.Move` 严格执行四步交接协议：
1. 查询 `src.Status` 与 `dst.Status`，要求两端 `Version` 与 `Build` 非空且完全一致（`storemove.ErrBuild`）、`DeviceID` 非空（`storemove.ErrIdentity`）、源存储已解锁（非 `"denied"` 或 `"unreadable"`）且目标端支持 `"os-store"` 持久化（`storemove.CheckPersistence`）。
2. 生成一次性 192 位随机口令并立即清零原始随机数缓冲，通过 `src.Export` 导出加密文档并向 `dst.Import` 单次导入。
3. 重新查询 `dst.Status`，再次核对 `Version`、`Build`、`DeviceID` 及 `"os-store"` 持久化状态。
4. **仅在**目标端确认相同 `DeviceID` 已持久化至 `"os-store"` 后才调用 `src.Park(ctx, before)` 将源存储驻车，确保传输中断或异常绝不会清空或锁死源端身份。

## 7. 常见拒绝错误排查

| 错误信息 / 现象 | 原因 | 解决方法 |
|---|---|---|
| `symbolic link or reparse point is not allowed`（`fsutil.ErrSymlink`） | 目标路径、祖先目录或发布包文件包含不受信任的符号链接或 Windows NTFS 目录联接点 | 确保从真实的本地普通目录安装和更新，不在应用目录中使用符号链接或联接点 |
| `this build has no release key`（`bundlesig.ErrNoKey`） | 传给 `ParsePublicKey` 的公钥为空，且未显式开启开发态未签名许可 | 在链接期注入 `signcli keygen` 生成的 Base64 公钥，或仅在本地开发构建中配合 `RequireSigned=false` 传入 `allowUnsigned=true` |
| `missing post-quantum bundle signature` | 已配置 `Verifier.PQ`（或 `signcli` 启用了 `RequirePQ: true`），仅提供 Ed25519 签名不足以通过校验 | 执行 `signcli sign` 时提供 `PQEnv` 环境变量，同时生成 `bundle.pqsig` 与 `bundle.sig` |
| `peer process N started after the connection: its PID was reused` | Windows 客户端在发起连接后过早退出，内核在服务端读取令牌前将该 PID 分配给了新进程 | 保持客户端进程存活直至本机 IPC 握手与响应读取完成 |
| `the helper updates only from the app it was installed from` | `SelfUpdate` 请求更新的目录与 `helper.json` 中绑定的 `app_dir` 不一致 | 从原始安装的应用路径发起更新；若应用目录已迁移，需提权重新执行 `Install` 更新绑定记录 |
| `the app folder X is not a local folder` | 候选安装或更新目录位于 UNC/网络共享（`\\server\share`）、非本地磁盘卷，或路径中含符号链接/联接点 | 将应用发布包放在本地固定磁盘、可移动磁盘或内存盘上，且路径中不包含重解析点 |
| `bundle X is not newer than the running helper Y` | `CheckVersion` 默认拦截版本降级与同版本号重复安装 | 递增发布包的语义化版本号（或在自定义流程中显式启用 `allowRebuild=true` 并提供不同的构建号） |
| `recover "<name>.old" before installing` | 上一次更新中途异常中断，导致 `BinDir` 中残留 `<name>.old` 而正式文件 `<name>` 缺失 | 在守护进程启动恢复阶段先将 `<name>.old` 还原为 `<name>`，再执行后续 `InstallBundle` / `Replace` |
| `a service operation is already in progress`（`service.ErrBusy`） | 同一实例正在并发执行 `Install`、`SelfUpdate` 或 `Uninstall`，或自更新已置位重启闩锁 | 串行化调用方请求；若操作系统层重启旧服务进程失败，调用 `Manager.RestartFailed()` 解除锁定 |
| `unlock the saved credential store before switching run modes` | `storemove.CheckPersistence` 检测到源端存储状态为 `"denied"` 或 `"unreadable"` | 切换运行方式前先解锁系统钥匙串或凭据存储，避免源端身份被锁死在未迁移状态 |
