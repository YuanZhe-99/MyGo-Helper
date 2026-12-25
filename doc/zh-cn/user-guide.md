# 用户指南

本指南介绍如何将 `github.com/YuanZhe-99/MyGo-Helper` 集成到 Go 后台服务、命令行工具以及桌面或移动端宿主应用中，涵盖文件系统访问加固、发布包签名与校验、本机套接字客户端身份认证、特权后台辅助服务管理、Linux 凭据封装、桌面会话代理桥接校验以及身份存储安全迁移。

## 1. 安装与包选型

在 Go 1.27.5 及以上版本的模块中添加 `MyGo-Helper`：

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.1
```

按进程实际职责按需导入子包。所有包均为无界面实现，不包含任何特定应用的全局状态：

| 包 | 适用场景 |
|---|---|
| `fsutil` | 原子配置/状态写入、防符号链接与防重解析点的限长读取、Windows 原生 DACL、root/管理员路径核验、固定系统可执行文件解析、进程启动加固 |
| `localipc` | 需要内核核验调用方身份并实施最小权限范围控制的本机 Unix/`AF_UNIX` 控制或状态套接字 |
| `bundlesig` | 校验 Ed25519 + 可选后量子 ML-DSA-65 发布包、独立下载归档签名及 ELF/PE/Mach-O 可执行文件架构 |
| `signcli` | 构建宿主仓库专属的发布密钥生成与 CI 发布包签名命令行工具 |
| `service` | 安装、检查、事务更新与自动停用特权 Windows 服务、Linux `systemd` 单元或 macOS `LaunchDaemon` |
| `sealedkey` | 在 Linux 上通过 `systemd-creds` 加密封装与解封 32 字节密钥 |
| `sessionagent` | 向桌面用户会话代理桥接请求前，核验活动控制台席位与传输参数 |
| `storemove` | 在非特权用户进程与特权服务进程之间无损交接有状态设备或凭据身份 |

## 2. 进程启动与文件系统加固（`fsutil`）

### 进程启动加固

在守护进程或特权辅助服务的 `main()` 入口处，加固 Windows DLL 搜索顺序并提升 Unix 打开文件描述符软上限（同时清除 Go 启动时缓存的低软上限，确保子进程同样继承更高配额）：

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

### 原子持久化与限长防符号链接读取

使用 `WriteJSON` / `ReadJSON` 读写 `0600` 权限的 JSON 状态文档；读取单个路径且拒绝跟随末尾符号链接或 Windows 重解析点时使用 `ReadRegularFileLimited`；在可能被低权限用户写入的目录内操作文件时，配合 `os.OpenRoot` 使用 `ReadRegularFileInRoot` 与 `WriteFileAtomicInRoot`：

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

特权服务在向安装目录或状态目录写入二进制与敏感数据前应先锁定目录权限，并通过 `fsutil.SystemBin` 解析系统工具，切勿依赖外部继承的 `PATH`：

- **Windows**：调用 `fsutil.LockDownAdminDir(binDir, extraReadSIDs, true, true)` 将所有者设为 `SYSTEM` 或 `Administrators`，并通过原生接口写入受保护的显式 DACL（遇到 NTFS 目录联接点或符号链接立即拒绝）。通过 `fsutil.ProgramFilesDir()`、`fsutil.ProgramDataDir()` 和 `fsutil.SystemDir()` 获取系统标准目录。
- **Unix 与 Windows**：信任既有服务目录前调用 `fsutil.VerifyAdminOnlyPath(binDir, true)` 校验整条祖先链；调用 `systemctl`、`launchctl` 等系统工具时使用 `fsutil.SystemBin(name)` 并设置固定环境变量 `PATH=` + `fsutil.TrustedPATH()`。

## 3. 发布密钥与发布包签名（`signcli` 与 `bundlesig`）

### 构建宿主专属签名命令行

在应用仓库中创建轻量的 `tools/sign/main.go`，自定义专属的环境变量名与允许签名的文件名白名单：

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

1. **离线一次性生成密钥**（`keygen` 以 `O_CREATE|O_EXCL` 和 `0600` 权限排他创建文件，拒绝覆盖已有文件，并将 Base64 公钥输出到标准输出）：

```sh
go run ./tools/sign keygen -out release.key -pq-out release.pqkey
```

2. **在编译期注入公钥**（例如通过 `-ldflags "-X main.releasePub=... -X main.releasePQPub=..."`），并将 `release.key` 与 `release.pqkey` 的内容存入 CI 密钥管理系统。
3. **在发布构建中对各平台构建目录签名**：

```sh
EXAMPLE_SIGN_KEY="$(cat release.key)" EXAMPLE_SIGN_PQ_KEY="$(cat release.pqkey)" \
  go run ./tools/sign sign -dir ./dist/windows-amd64 -version 1.4.0
```

该命令会在目标目录写入 `bundle.json`（版本号与实际存在的白名单文件 SHA-256 映射）、`bundle.sig`（`bundle.json` 的 Ed25519 签名）以及 `bundle.pqsig`（`bundle.json` 的确定性 ML-DSA-65 后量子签名）。

### 独立归档包签名

若需使用同一把 Ed25519 发布密钥对独立下载安装包或压缩归档签名，同时防止归档签名与发布包清单签名互相重放，可向 `bundlesig.SignPackage` 与 `bundlesig.VerifyPackage` 传入非空且独立的域前缀：

```go
const archiveDomain = "example-archive-v1:"

sig, err := bundlesig.SignPackage(archiveDomain, archiveBytes, ed25519PrivKey)
// Distribute sig alongside archiveBytes; verify before unpacking:
err = bundlesig.VerifyPackage(archiveDomain, archiveBytes, sig, ed25519PubKey)
```

## 4. 本机身份认证 IPC（`localipc`）

### 在 Unix 与 Windows `AF_UNIX` 套接字上安全监听

`localipc.Socket.Listen` 会校验直至 `RuntimeDir` 的父目录链均由当前用户持有且不含符号链接，探测既有套接字路径并**仅在**同一文件节点返回 `ECONNREFUSED` / `WSAECONNREFUSED` 时清理残留套接字，完成绑定后立即执行 `Secure` 回调收紧权限。在 `!windows` 构建文件中传入 `localipc.SecureSocket`，在 `windows` 构建文件中传入 `fsutil.LockDownSocketFile`：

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

分平台 `Secure` 回调：带 `//go:build !windows` 的 `secure_unix.go` 调用 `localipc.SecureSocket(path, mode, group)`；带 `//go:build windows` 的 `secure_windows.go` 调用 `fsutil.LockDownSocketFile(path, []string{operatorSID}, false)`。

### 基于对端身份与权限范围授权请求

在 `ln.Accept()` 返回后立即记录 `accepted := time.Now()`，传入 `localipc.PeerCredentials(conn, accepted)` 读取内核对端凭据，并通过 `localipc.ScopeTable` 校验请求动作：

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
	// Reject unauthorized or unknown action
	return
}
```

内建强制执行的授权规则包括：
- **组权限绝不提升为 `Owner`**：通过 `WriteGIDs`、`GroupSIDs` 或 `AdminsWrite` 匹配的调用方最高只能获得 `localipc.Write`；请在 `ScopeTable` 中将仅限安装所有者执行的高敏操作设为 `localipc.Owner`。
- **Windows 令牌安全过滤**：低完整性进程（`< 0x2000`）、受限令牌、AppContainer 沙箱以及创建时间晚于 `accepted` 的进程（PID 复用）均会被自动拒绝。
- **客户端反向核验服务端**：客户端连接特权服务后可调用 `localipc.ServerPeer(conn)`，核验监听端在 Unix 上是否为 `UID 0`，或在 Windows 上是否与 `service.QueryService` 查询到的系统服务 PID 一致。

## 5. 特权服务安装与自更新（`service`）

### 构建 `service.Spec` 与 `service.Manager`

务必使用编译期常量与经操作系统核验的目录构造 `service.Spec`，切勿从 IPC 请求参数填充服务标识、目标路径或公钥：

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
		KeyError:      keyErr,
		Verifier: bundlesig.Verifier{
			Key:          pubKey,
			PQ:           pqKey,
			AllowedFiles: []string{exeName, cliName},
		},
	},
}
```

### 安装、更新与卸载服务

1. **首次安装（`mgr.Install`）**：校验 `from` 为不含重解析点的本地目录，验证 `bundle.json` / `bundle.sig` / `bundle.pqsig`（仅当开发构建未配置发布密钥、目录无任何签名标记且显式允许 `allowUnsigned` 时才接受未签名安装），检查主可执行文件头部与 `runtime.GOOS` / `runtime.GOARCH` 一致后调用 `register(dir, bundle)` 回调。在 `register` 中应当：
   - 锁定 `BinDir` 与 `StateDir` 权限（Windows 上调用 `fsutil.LockDownAdminDir`，Unix 上确保 `root` 所有权与 `0755` / `0700` 权限）。
   - 调用 `mgr.Spec.Replace(bundle, prepare)` 暂存并事务写入已校验字节（Windows 上会自动写入 `service.version`）。
   - 使用 `fsutil.WriteJSON` 将 `{"app_dir": dir}` 记录到 `filepath.Join(StateDir, "helper.json")`，将后续自更新绑定到该安装来源。
   - 向操作系统注册服务（`mgr.Spec.RegisterWindows(ready)`、`mgr.Spec.InstallUnits()` 配合 `service.System("systemctl", "enable", "--now", ...)`，或将 `service.Plist(...)` 写入 `/Library/LaunchDaemons/<label>.plist` 后调用 `service.System("launchctl", ...)`）。
2. **签名自更新（`mgr.SelfUpdate`）**：再次核验 `BinDir` 仍由管理员独占控制（`fsutil.VerifyAdminOnlyPath`），从 `helper.json` 读取绑定来源（`ReadSource`），校验新发布包签名，通过 `CheckVersion(next, running, false, "", "")` 拦截降级或同版本重放，事务暂存并替换全部二进制（`Replace`），随后置位内部重启闩锁（若触发系统服务重启失败，调用 `mgr.RestartFailed()` 释放闩锁以便重试）。
3. **状态查询与卸载**：调用 `mgr.Spec.Inspect()` 获取只读快照 `service.Status`（`Installed`、`Active`、`Background`、`Version`）；通过 `mgr.Uninstall(purge, remove)` 串行化卸载并调用 `StopWindows(true)` 或 `RemoveUnits()`。若宿主在旧服务停用时曾向 Windows `PendingFileRenameOperations` 写入重启清理项，重新安装时可调用 `service.DropPending` 剔除过期删除记录。

## 6. 凭据封装、会话代理与身份交接

### 在 Linux 上封装 32 字节密钥（`sealedkey`）

在装有 `systemd-creds` 的 Linux 主机上，将 32 字节主密钥绑定到主机（及可用的 TPM2 策略），全程通过私有管道传输而不暴露命令行参数：

```go
sealed, err := sealedkey.Seal(ctx, "master-store-key", raw32ByteKey)
// Persist sealed to disk (0600); unseal on next startup:
openedKey, err := sealedkey.Open(ctx, "master-store-key", sealed)
defer clear(openedKey)
```

### 校验桌面会话代理（`sessionagent`）

在特权守护进程向桌面用户会话代理分派交互提示或通知前：
- 在 Linux 上通过 `uid, ok := sessionagent.SeatUID(seatFileContent)` 解析当前活动控制台用户（自动拒绝 `UID 0`、缺失条目及含多条记录的异常文件）。
- 使用 `sessionagent.Bridge{...}.Arguments(runtime.GOOS, "example", fixedUnixSocketPath)` 校验传输参数（Windows 上强制匹配 `\\.\pipe\<prefix>.agent.<hex>.down` 与 `.up` 单向命名管道对及合法的 `HelperPID`；macOS/Linux 上强制匹配固定绝对路径 Unix 套接字）。
- 使用 `sessionagent.ReadBounded(r, maxBytes)` 限制会话响应读取大小。

### 迁移有状态身份（`storemove`）

当应用在普通用户进程与特权辅助服务之间切换运行模式、且必须保留既有持久化设备身份时，将两端适配为 `storemove.Endpoint` 并调用 `storemove.Move(ctx, src, dst, replace)`：
- 若两端 `Version` 或 `Build` 不一致（`storemove.ErrBuild`）、源存储处于 `"denied"` 或 `"unreadable"` 状态，或目标端无法持久化到 `"os-store"`（`storemove.CheckPersistence`），`Move` 会在导出前直接拒绝。
- `Move` 生成一次性 192 位随机口令导出加密文档，向 `dst` 导入一次，重新查询 `dst.Status` 确认 `DeviceID` 一致且持久化状态为 `"os-store"`（不一致则返回 `storemove.ErrIdentity`），全部核验通过后才调用 `src.Park(ctx, before)` 将源存储驻车。

## 7. 常见拒绝错误排查

| 错误信息 / 现象 | 原因 | 解决方法 |
|---|---|---|
| `symbolic link or reparse point is not allowed`（`fsutil.ErrSymlink`） | 目标路径、祖先目录或发布包文件包含不受信任的符号链接或 Windows NTFS 目录联接点 | 确保从真实的本地普通目录安装和更新，不在应用目录中使用符号链接或联接点 |
| `this build has no release key`（`bundlesig.ErrNoKey`） | 传给 `ParsePublicKey` 的公钥为空，且未显式开启开发态未签名许可 | 在链接期注入 `signcli keygen` 生成的 Base64 公钥，或仅在本地开发构建中配合 `RequireSigned=false` 传入 `allowUnsigned=true` |
| `missing post-quantum bundle signature` | 已配置 `Verifier.PQ`（或 `signcli` 启用了 `RequirePQ: true`），仅提供 Ed25519 签名不足以通过校验 | 执行 `signcli sign` 时提供 `PQEnv` 环境变量，同时生成 `bundle.pqsig` 与 `bundle.sig` |
| `peer process N started after the connection: its PID was reused` | Windows 客户端在发起连接后过早退出，内核在服务端读取令牌前将该 PID 分配给了新进程 | 保持客户端进程存活直至本机 IPC 握手与响应读取完成 |
| `the helper updates only from the app it was installed from` | `SelfUpdate` 请求更新的目录与 `helper.json` 中绑定的 `app_dir` 不一致 | 从原始安装的应用路径发起更新；若应用目录已迁移，需提权重新执行 `Install` 更新绑定记录 |
| `bundle X is not newer than the running helper Y` | `CheckVersion` 默认拦截版本降级与同版本号重复安装 | 递增发布包的语义化版本号（或在自定义流程中显式启用 `allowRebuild=true` 并提供不同的构建号） |
| `a service operation is already in progress`（`service.ErrBusy`） | 同一实例正在并发执行 `Install`、`SelfUpdate` 或 `Uninstall`，或自更新已进入等待重启状态 | 串行化调用方请求；若操作系统层重启旧服务进程失败，调用 `Manager.RestartFailed()` 解除锁定 |
| `unlock the saved credential store before switching run modes` | `storemove.CheckPersistence` 检测到源端存储状态为 `"denied"` 或 `"unreadable"` | 切换运行模式前先解锁系统钥匙串或凭据存储，避免源端凭据被锁死在未迁移状态 |
