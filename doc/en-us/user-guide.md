# User Guide

This guide walks through integrating `github.com/YuanZhe-99/MyGo-Helper` into a Go service, CLI tool, or desktop/mobile host application: hardening startup and filesystem operations, generating release keys and signing bundles, authenticating local socket peers, managing a privileged helper service (including coalesced absence notifications), sealing Linux credentials, validating desktop session-agent bridges, and migrating stateful identity stores across run modes.

## 1. Installation and Choosing Packages

Add `MyGo-Helper` to a Go 1.27.5+ module:

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.2
```

Import only the subpackages your binary needs. Every package is headless, pure-Go compatible (`CGO_ENABLED=0`), and free of application-specific global state:

| Package | When to Use It |
|---|---|
| `fsutil` | Atomic config/state writes, symlink- and reparse-safe bounded reads in paths or `os.Root`, Windows native DACLs, root/Administrator path checks, fixed OS binary lookup, process startup hardening |
| `localipc` | Local Unix/`AF_UNIX` control or status sockets requiring kernel-verified caller identity and least-privilege action scopes |
| `bundlesig` | Verifying Ed25519 + optional post-quantum ML-DSA-65 release bundles, standalone downloads, and ELF/PE/Mach-O executable architectures |
| `signcli` | Building your repository's offline release key generator and CI bundle-signing command |
| `service` | Installing, inspecting, transactionally updating, and retiring a privileged Windows Service, Linux `systemd` unit, or macOS `LaunchDaemon` |
| `sealedkey` | Encrypting and decrypting 32-byte secrets on Linux via `/usr/bin/systemd-creds` |
| `sessionagent` | Validating active desktop console seats and transport arguments before bridging to a user-session agent |
| `storemove` | Handing off a stateful device or credential identity between an unprivileged user engine and a privileged service engine |

## 2. Startup and Filesystem Hardening (`fsutil`)

### Process Startup Hardening

At the start of a daemon or privileged helper `main()`, harden the Windows DLL search order (removing the current working directory via `SetDllDirectory("")`) and raise the Unix open-file-descriptor soft limit via `syscall.Setrlimit` so both the current process and child processes inherit the higher ceiling (`RaiseFileLimit` is a safe no-op on Windows):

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

### Atomic Persistence and Confined `os.Root` Reads/Writes

Use `WriteJSON` / `ReadJSON` for `0600` JSON state documents (`ReadJSON` returns `ok=false, err=nil` when the file does not exist), `ReadRegularFileLimited` when reading a path without following a final symlink or Windows reparse point, and `os.OpenRoot` with `ReadRegularFileInRoot` / `WriteFileAtomicInRoot` when reading or replacing plain single-component filenames inside a directory that might be accessible to a less-privileged user:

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

### Administrator Directories and Trusted System Commands

Privileged helpers should lock down their installation and state directories before placing binaries or secrets in them, and must resolve OS utilities through `fsutil.SystemBin` rather than consulting an inherited `PATH`:

- **Windows**: Call `fsutil.LockDownAdminDir(binDir, extraReadSIDs, inheritExtra, recursive)` to assign ownership to `SYSTEM` or `Administrators` and apply a Protected Explicit DACL natively via Win32 security APIs (rejecting any NTFS junction or symlink). Resolve standard folders via `fsutil.ProgramFilesDir()`, `fsutil.ProgramDataDir()`, and `fsutil.SystemDir()`.
- **Unix & Windows**: Call `fsutil.VerifyAdminOnlyPath(binDir, true)` before trusting an installed service directory (or `fsutil.VerifyNonWorldOrGroupWritable(path)` in unprivileged contexts), use `fsutil.ResolveRealPath` / `fsutil.IsReparseOrSymlink` when inspecting candidate paths, and resolve tools such as `systemctl` or `launchctl` with `fsutil.SystemBin(name)` under `PATH=` + `fsutil.TrustedPATH()`.

## 3. Release Keys and Bundle Signing (`signcli` and `bundlesig`)

### Building Your Repository Signing CLI

Create a small `tools/sign/main.go` in your application repository specifying your own environment variable names and allowlisted release filenames:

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

### Generating Keys and Signing Releases

1. **Generate keys once offline** (`keygen` opens output files with `O_CREATE|O_EXCL` and mode `0600`, refusing to overwrite existing files, and prints `<base64-ed25519-pub>` plus `pq: <base64-mldsa65-pub>` to stdout):

```sh
go run ./tools/sign keygen -out release.key -pq-out release.pqkey
```

2. **Embed the public keys at build time** (for example via `-ldflags "-X main.releasePub=... -X main.releasePQPub=..."`) and store the base64 contents of `release.key` and `release.pqkey` (either the 32-byte ML-DSA-65 seed generated by `keygen` or a full marshaled ML-DSA-65 private key) in your CI secret store.
3. **Sign each platform bundle directory during release builds** (`sign` and `bundle` are equivalent subcommands):

```sh
EXAMPLE_SIGN_KEY="$(cat release.key)" EXAMPLE_SIGN_PQ_KEY="$(cat release.pqkey)" \
  go run ./tools/sign sign -dir ./dist/windows-amd64 -version 1.4.0
```

This writes `bundle.json` (version and SHA-256 hex digests of present allowlisted regular files), `bundle.sig` (Ed25519 signature over `bundle.json`), and `bundle.pqsig` (deterministic FIPS 204 ML-DSA-65 signature over `bundle.json`).

### Verifying Bundles and Standalone Archives

Use `bundlesig.Verifier` to verify and load all manifest files once inside `os.OpenRoot`, validate native executable headers against the target OS and CPU architecture (`VerifyExecutablePlatform`), and sign or verify standalone downloadable archives under a distinct domain prefix (`SignPackage` / `VerifyPackage`) that can never collide with `bundle.json` signatures:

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

## 4. Authenticated Local IPC (`localipc`)

### Listening Safely on Unix and Windows `AF_UNIX` Sockets

`localipc.Socket.Listen` verifies that the socket's parent hierarchy up to `RuntimeDir` belongs to the current user and contains no symlinks or reparse points (`CheckSocketDir`), probes any existing socket path and removes it **only** when `connect` returns `ECONNREFUSED` / `WSAECONNREFUSED` on the unchanged file inode, binds the listener, and invokes `Secure` before returning. Pass `localipc.SecureSocket` in a `!windows` build file and `fsutil.LockDownSocketFile` in a `windows` build file:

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

Platform-specific `Secure` callbacks: `secure_unix.go` (`//go:build !windows`) calls `localipc.SecureSocket(path, mode, group)`; `secure_windows.go` (`//go:build windows`) calls `fsutil.LockDownSocketFile(path, []string{operatorSID}, false)`.

### Authorizing Requests by Peer Identity and Scope

Capture `accepted := time.Now()` immediately when `ln.Accept()` returns, extract kernel peer credentials with `localipc.PeerCredentials(conn, accepted)`, and authorize each protocol action through `localipc.Permissions.Grant` and `localipc.ScopeTable.Allows`:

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

Key authorization invariants enforced automatically:
- **Explicit owners vs. group grants**: `OwnerUID` / `OwnerSID` (and explicitly listed individual operator accounts in `WriteUIDs` / `WriteSIDs` when `Private` is `false`) receive `localipc.Owner`. Callers matched via group memberships (`WriteGIDs`, `GroupSIDs`, `AdminsWrite`) receive at most `localipc.Write`, and `ReadUIDs` / `ReadGIDs` / `AllowOthersRead` grant `localipc.Read` — group rights never escalate to `Owner`. When `Private` is `true`, all callers other than `OwnerUID` / `OwnerSID` receive `localipc.Denied`.
- **Windows token hygiene**: Low-integrity callers (`< localipc.IntegrityMedium`, `0x2000`), restricted tokens, AppContainer sandboxes, and processes created after `accepted` (PID reuse) are rejected automatically. Use `localipc.CurrentSID()` or `localipc.ProcessIdentity(pid)` on Windows when recording the installing operator SID.
- **Client-side server verification**: Clients connecting to a privileged helper can call `localipc.ServerPeer(conn)` to confirm the listener runs as `UID 0` on Unix or matches the Windows Service PID returned by `service.QueryService(serviceName)`.

## 5. Privileged Service Installation, Self-Update, and Retirement (`service`)

### Constructing `service.Spec` and `service.Manager`

Construct `service.Spec` strictly from compile-time constants and OS-verified paths — never populate service names, binary directories, or public keys from IPC input:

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

### Installing, Updating, Inspecting, and Removing the Service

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

Lifecycle details across platforms:
1. **Initial install (`mgr.Install`)**: Validates `from` as a local non-reparse directory (`UpdateSource`), checks signatures via `Verifier.ReadInstall` (accepting unsigned files only when `allowUnsigned` is `true`, `RequireSigned` is `false`, `Verifier.PQ` is `nil`, and no `bundle.json`/`bundle.sig`/`bundle.pqsig` marker exists), verifies the executable header against `runtime.GOOS`/`runtime.GOARCH`, and invokes `register(cleanDir, bundle)`. Lock down `BinDir` and `StateDir` first (`fsutil.LockDownAdminDir` on Windows or `0755`/`0700` root ownership on Unix), call `mgr.Spec.Replace` (which stages `<name>.new`, parks `<name>.old`, rolls back on error, and writes `service.version` on Windows), persist `{"app_dir": cleanDir}` to `helper.json`, and register with the OS (`Spec.RegisterWindows(ready)`, Linux `Spec.InstallUnits()` + `service.System("systemctl", ...)`, or macOS `service.Plist(label, args, extra)` + `service.System("launchctl", ...)`). On Linux, setting `Spec.Socket` generates a hardened socket-activated unit (supporting on-demand standby with `Spec.IdleExit`), and setting `Spec.AgentSocket` generates `/etc/systemd/user/<name>-agent.service`.
2. **Verified self-update (`mgr.SelfUpdate`)**: Re-verifies `fsutil.VerifyAdminOnlyPath(Spec.BinDir, true)`, resolves `app_dir` from `helper.json` (`Spec.ReadSource`), verifies the new bundle, enforces `CheckVersion(b.Version, running, false, "", "")` to block downgrades and same-version replays, replaces all binaries transactionally, and sets an internal restarting latch so concurrent update calls return `service.ErrBusy`. Call `mgr.RestartFailed()` if triggering the OS restart fails.
3. **Inspection, removal, and reboot-cleanup hygiene**: Call `mgr.Spec.Inspect()` for a read-only `service.Status` (`Installed`, `Active`, `Background`, `Version`), serialize removal through `mgr.Uninstall(purge, remove)` (`Spec.StopWindows(true)` on Windows or `Spec.RemoveUnits()` on Linux), and use `service.DropPending(ops, []string{binDir, stateDir})` during Windows reinstall to filter stale `PendingFileRenameOperations` deletion entries left by a previously retired helper.

### Opt-In Two-Step Absence Confirmation and Event Coalescing

A missing or unreadable application folder never triggers automatic cleanup on a single sample. When `Spec.SelfDisable` is `true`, the daemon can watch the recorded `app_dir` and retire itself only after two consecutive confirmations of genuine local `ENOENT` absence (`service.Missing` returns `false` on permission errors, network shares, and symlinks/reparse points):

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

`Spec.WatchAppGoneOnChange` checks immediately on the first signal from `dirChangeEvents`, coalesces burst notifications within a **250 ms** window, schedules an unshortenable **1-minute** second confirmation timer upon first detecting absence, runs a **15-minute** fallback check while the installation is healthy and the channel stays open, and automatically falls back to **1-minute** polling if `dirChangeEvents` is `nil` or closed.

## 6. Credential Sealing, Session Agents, and Identity Handoff

### Sealing 32-Byte Secrets on Linux (`sealedkey`)

On Linux hosts with `systemd-creds` installed in a trusted system directory, seal a 32-byte key to the host secret (and available TPM2 policy) over private stdin/stdout pipes without exposing secret bytes in CLI arguments:

```go
sealed, err := sealedkey.Seal(ctx, "master-store-key", raw32ByteKey)
// Persist sealed to disk (0600); unseal on next startup:
openedKey, err := sealedkey.Open(ctx, "master-store-key", sealed)
defer clear(openedKey)
```

### Validating Desktop Session Agents (`sessionagent`)

Before dispatching an interactive prompt or notification from a privileged helper to a desktop user-session agent, validate the active console seat, transport arguments, and bounded response payload:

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

- `SeatUID` accepts only a single non-root `ACTIVE_UID=` entry (`UID > 0`) from a `systemd-logind` seat file.
- `Bridge.Arguments` enforces paired unidirectional pipes (`\\.\pipe\<prefix>.agent.<hex>.down` and `.up` with a 1–128-character hex tag and a non-zero 32-bit `HelperPID`) on Windows, or an exact absolute Unix socket path (with empty pipe fields and `HelperPID == 0`) on macOS and Linux.

### Migrating Stateful Identities Across Run Modes (`storemove`)

When switching an application between an unprivileged per-user run mode and a privileged helper service without regenerating its persistent device identity, adapt both engines to `storemove.Endpoint` and call `storemove.Move`:

```go
deviceID, err := storemove.Move(ctx, userEndpoint, serviceEndpoint, false)
```

`storemove.Move` enforces a strict four-stage handoff:
1. Queries `src.Status` and `dst.Status`, requiring non-empty matching `Version` and `Build` (`storemove.ErrBuild`), a non-empty `DeviceID` (`storemove.ErrIdentity`), an unlocked source store (not `"denied"` or `"unreadable"`), and `"os-store"` destination persistence (`storemove.CheckPersistence`).
2. Generates a single-use 192-bit random passphrase, clears the raw nonce immediately, exports a sealed document via `src.Export`, and imports it once via `dst.Import`.
3. Re-queries `dst.Status` to confirm matching `Version`, `Build`, `DeviceID`, and `"os-store"` persistence.
4. Calls `src.Park(ctx, before)` **only** after the destination confirms durable `"os-store"` persistence of the exact `DeviceID`, ensuring uncertain or failed transfers never strand or erase the source store.

## 7. Troubleshooting Common Refusal Errors

| Error / Symptom | Cause | Resolution |
|---|---|---|
| `symbolic link or reparse point is not allowed` (`fsutil.ErrSymlink`) | Target path, ancestor directory, or bundle file traverses an untrusted symlink or Windows NTFS junction | Install and update strictly from real local directories without symlinks or junctions in the application folder |
| `this build has no release key` (`bundlesig.ErrNoKey`) | Public key string passed to `ParsePublicKey` was empty and unsigned installs were not explicitly permitted | Embed the base64 public key from `signcli keygen` at link time, or pass `allowUnsigned=true` with `RequireSigned=false` only in local development builds |
| `missing post-quantum bundle signature` | `Verifier.PQ` is configured (or `RequirePQ: true` in `signcli`), so Ed25519 alone is insufficient | Provide `PQEnv` during `signcli sign` so `bundle.pqsig` is generated alongside `bundle.sig` |
| `peer process N started after the connection: its PID was reused` | On Windows, the client exited right after connecting and the OS reassigned its PID before token inspection | Keep the client process alive until the local IPC handshake and response complete |
| `the helper updates only from the app it was installed from` | `SelfUpdate` requested a directory different from `app_dir` recorded in `helper.json` | Run updates from the installed application path, or perform an elevated `Install` to rebind `helper.json` after relocating the application |
| `the app folder X is not a local folder` | Candidate installation or update directory is a UNC/network share (`\\server\share`), non-local volume, or contains a symlink/junction | Place the application bundle on a local fixed, removable, or RAM disk without intermediate reparse points |
| `bundle X is not newer than the running helper Y` | `CheckVersion` blocks downgrades and same-version replays by default | Advance the bundle's SemVer version (or call `CheckVersion` with `allowRebuild=true` and distinct build IDs in custom workflows) |
| `recover "<name>.old" before installing` | A prior interrupted update left `<name>.old` without `<name>` in `BinDir` | Restore `<name>.old` to `<name>` during daemon startup recovery before running the next `InstallBundle` / `Replace` |
| `a service operation is already in progress` (`service.ErrBusy`) | Concurrent `Install`, `SelfUpdate`, or `Uninstall`, or `SelfUpdate` already entered its `restarting` latch | Serialize caller requests; call `Manager.RestartFailed()` if the OS service restart command itself failed |
| `unlock the saved credential store before switching run modes` | `storemove.CheckPersistence` saw `"denied"` or `"unreadable"` on the source endpoint | Unlock the OS keychain or credential store before switching run modes so the source identity is not stranded |
