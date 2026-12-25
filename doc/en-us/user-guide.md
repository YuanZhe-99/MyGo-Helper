# User Guide

This guide walks through integrating `github.com/YuanZhe-99/MyGo-Helper` into a Go service, CLI, or desktop/mobile host application: hardening filesystem access, signing and verifying release bundles, authenticating local socket clients, managing a privileged background helper, sealing Linux credentials, validating session-agent bridges, and migrating identity stores safely.

## 1. Installation and Choosing Packages

Add `MyGo-Helper` to a Go 1.27.5+ module:

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.1
```

Import only the packages your process needs. Every package is headless and free of application-specific global state:

| Package | When to Use It |
|---|---|
| `fsutil` | Atomic config/state writes, symlink- and reparse-safe bounded reads, Windows native DACLs, root/Administrator path checks, fixed OS binary lookup, process startup hardening |
| `localipc` | Local Unix/`AF_UNIX` control or status sockets requiring kernel-verified caller identity and least-privilege action scopes |
| `bundlesig` | Verifying Ed25519 + optional post-quantum ML-DSA-65 release bundles, standalone downloads, and ELF/PE/Mach-O executable architectures |
| `signcli` | Building your repository's release key generator and CI bundle-signing command |
| `service` | Installing, inspecting, transactionally updating, and retiring a privileged Windows Service, Linux `systemd` unit, or macOS `LaunchDaemon` |
| `sealedkey` | Encrypting and decrypting 32-byte secrets on Linux via `systemd-creds` |
| `sessionagent` | Validating active desktop console seats and transport arguments before bridging to a user-session agent |
| `storemove` | Handing off a stateful device or credential identity between an unprivileged user engine and a privileged service engine |

## 2. Startup and Filesystem Hardening (`fsutil`)

### Process Startup Hardening

At the start of a daemon or privileged helper `main()`, harden the Windows DLL search order and raise the Unix open-file-descriptor soft limit (clearing Go's cached startup limit so child processes also inherit the higher cap):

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

### Atomic Persistence and Bounded Symlink-Safe Reads

Use `WriteJSON` / `ReadJSON` for `0600` JSON state documents, `ReadRegularFileLimited` when reading a single path without following a final symlink or Windows reparse point, and `os.OpenRoot` with `ReadRegularFileInRoot` / `WriteFileAtomicInRoot` when operating inside a directory that might be writable by a less-privileged user:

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

### Administrator Directories and Trusted System Commands

Privileged services should lock down their installation and state directories before placing binaries or secrets in them, and must resolve OS utilities through `fsutil.SystemBin` rather than consulting an inherited `PATH`:

- **Windows**: Call `fsutil.LockDownAdminDir(binDir, extraReadSIDs, true, true)` to assign ownership to `SYSTEM` or `Administrators` and apply a Protected Explicit DACL natively (rejecting any NTFS junction or symlink). Resolve standard folders via `fsutil.ProgramFilesDir()`, `fsutil.ProgramDataDir()`, and `fsutil.SystemDir()`.
- **Unix & Windows**: Call `fsutil.VerifyAdminOnlyPath(binDir, true)` before trusting an installed service directory, and resolve tools such as `systemctl` or `launchctl` with `fsutil.SystemBin(name)` plus `PATH=` + `fsutil.TrustedPATH()`.

## 3. Release Keys and Bundle Signing (`signcli` and `bundlesig`)

### Creating Your Application Signing CLI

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

1. **Generate keys once offline** (`keygen` opens output files with `O_CREATE|O_EXCL` and mode `0600`, refusing to overwrite existing files, and prints the base64 public keys to stdout):

```sh
go run ./tools/sign keygen -out release.key -pq-out release.pqkey
```

2. **Embed the public keys at build time** (for example via `-ldflags "-X main.releasePub=... -X main.releasePQPub=..."`) and store the contents of `release.key` and `release.pqkey` in your CI secret store.
3. **Sign each platform bundle directory during release builds**:

```sh
EXAMPLE_SIGN_KEY="$(cat release.key)" EXAMPLE_SIGN_PQ_KEY="$(cat release.pqkey)" \
  go run ./tools/sign sign -dir ./dist/windows-amd64 -version 1.4.0
```

This writes `bundle.json` (version and SHA-256 map of present allowlisted files), `bundle.sig` (Ed25519 signature over `bundle.json`), and `bundle.pqsig` (deterministic ML-DSA-65 signature over `bundle.json`).

### Standalone Archive Signatures

To sign standalone downloadable archives or installers with the same Ed25519 release key without allowing an archive signature to be replayed as a bundle manifest signature, pass a distinct non-empty domain prefix to `bundlesig.SignPackage` and `bundlesig.VerifyPackage`:

```go
const archiveDomain = "example-archive-v1:"

sig, err := bundlesig.SignPackage(archiveDomain, archiveBytes, ed25519PrivKey)
// Distribute sig alongside archiveBytes; verify before unpacking:
err = bundlesig.VerifyPackage(archiveDomain, archiveBytes, sig, ed25519PubKey)
```

## 4. Authenticated Local IPC (`localipc`)

### Listening Safely on Unix and Windows `AF_UNIX` Sockets

`localipc.Socket.Listen` checks that the socket's parent hierarchy up to `RuntimeDir` is owned by the current user and free of symlinks, probes any existing socket file and removes it **only** when `connect` returns `ECONNREFUSED` / `WSAECONNREFUSED` on the exact same inode, binds the listener, and invokes `Secure` before returning. Pass `localipc.SecureSocket` in a `!windows` file and `fsutil.LockDownSocketFile` in a `windows` file:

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

Platform-specific `Secure` callbacks (`secure_unix.go` with `//go:build !windows` calls `localipc.SecureSocket(path, mode, group)`; `secure_windows.go` with `//go:build windows` calls `fsutil.LockDownSocketFile(path, []string{operatorSID}, false)`).

### Authorizing Requests by Peer Identity and Scope

Record `accepted := time.Now()` immediately when `ln.Accept()` returns, pass `accepted` to `localipc.PeerCredentials(conn, accepted)`, and evaluate the requested action against a `localipc.ScopeTable`:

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

Key authorization rules enforced automatically:
- **Group membership never becomes `Owner`**: Callers matched via `WriteGIDs`, `GroupSIDs`, or `AdminsWrite` receive at most `localipc.Write`. Reserve `localipc.Owner` in your `ScopeTable` for operator-only mutations.
- **Windows token hygiene**: Low-integrity processes (`< 0x2000`), restricted tokens, AppContainer sandboxes, and processes created after `accepted` (PID reuse) are rejected automatically.
- **Client-side server verification**: Clients connecting to a privileged helper can call `localipc.ServerPeer(conn)` to confirm the listening process runs as `UID 0` on Unix or matches the Windows Service PID (`service.QueryService`).

## 5. Privileged Service Installation and Self-Update (`service`)

### Building `service.Spec` and `service.Manager`

Construct `service.Spec` strictly from compile-time constants and OS-verified directories — never from fields supplied over IPC:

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

### Installing, Updating, and Removing the Service

1. **Initial install (`mgr.Install`)**: Validates `from` as a local non-reparse directory, verifies `bundle.json`/`bundle.sig`/`bundle.pqsig` (unless `allowUnsigned` is enabled on a development build without release keys or signature markers), checks the binary format against `runtime.GOOS`/`runtime.GOARCH`, and invokes your `register(dir, bundle)` callback. Inside `register`:
   - Lock down `BinDir` and `StateDir` (`fsutil.LockDownAdminDir` on Windows or `0755`/`0700` root ownership on Unix).
   - Call `mgr.Spec.Replace(bundle, prepare)` to stage and install verified binaries (writing `service.version` automatically on Windows).
   - Record `{"app_dir": dir}` into `filepath.Join(StateDir, "helper.json")` with `fsutil.WriteJSON` so future self-updates are pinned to that exact application path.
   - Register the service with the OS (`mgr.Spec.RegisterWindows(ready)`, `mgr.Spec.InstallUnits()` + `service.System("systemctl", "enable", "--now", ...)`, or `fsutil.WriteFileAtomic("/Library/LaunchDaemons/"+label+".plist", []byte(service.Plist(...)), 0o644)` + `service.System("launchctl", ...)`).
2. **Verified self-update (`mgr.SelfUpdate`)**: Confirms `BinDir` is still administrator-controlled (`fsutil.VerifyAdminOnlyPath`), resolves the recorded `app_dir` from `helper.json` (`ReadSource`), verifies the new signed bundle, enforces `CheckVersion(next, running, false, "", "")` so older or equal SemVer versions cannot be replayed, stages and renames every binary transactionally (`Replace`), and sets the internal restarting latch (call `mgr.RestartFailed()` if triggering the service restart fails so a retry is allowed).
3. **Inspection and removal**: Call `mgr.Spec.Inspect()` for a read-only `service.Status` (`Installed`, `Active`, `Background`, `Version`), and wrap removal in `mgr.Uninstall(purge, remove)` using `StopWindows(true)` or `RemoveUnits()`. If your host schedules delayed file cleanup via Windows `PendingFileRenameOperations` on retirement, filter stale entries on reinstall with `service.DropPending`.

## 6. Credential Sealing, Session Agents, and Identity Handoff

### Sealing 32-Byte Secrets on Linux (`sealedkey`)

On Linux hosts with `systemd-creds`, seal a 32-byte master key to the host (and TPM2 when available) without exposing raw key material on command lines:

```go
sealed, err := sealedkey.Seal(ctx, "master-store-key", raw32ByteKey)
// Persist sealed to disk (0600); unseal on next startup:
openedKey, err := sealedkey.Open(ctx, "master-store-key", sealed)
defer clear(openedKey)
```

### Validating Desktop Session Agents (`sessionagent`)

Before dispatching a prompt or UI notification from a privileged daemon to a desktop user-session agent:
- Parse the active console user on Linux with `uid, ok := sessionagent.SeatUID(seatFileContent)` (rejects root `UID 0`, missing entries, and ambiguous multi-entry records).
- Validate transport arguments with `sessionagent.Bridge{...}.Arguments(runtime.GOOS, "example", fixedUnixSocketPath)` (enforces `\\.\pipe\<prefix>.agent.<hex>.down` / `.up` + valid `HelperPID` on Windows, or an exact absolute Unix socket path on macOS/Linux).
- Bound incoming responses with `sessionagent.ReadBounded(r, maxBytes)`.

### Migrating Stateful Identities (`storemove`)

When switching an application between a per-user process and a privileged helper service without regenerating its persistent device identity, adapt both sides to `storemove.Endpoint` and call `storemove.Move(ctx, src, dst, replace)`:
- `Move` refuses to start if `Version` or `Build` differ (`storemove.ErrBuild`), if the source store is `"denied"` or `"unreadable"`, or if the destination cannot persist to `"os-store"` (`storemove.CheckPersistence`).
- It exports a sealed document using a fresh 192-bit random passphrase, imports it once into `dst`, re-queries `dst.Status` to verify the exact `DeviceID` and `"os-store"` persistence (`storemove.ErrIdentity` on mismatch), and only then calls `src.Park(ctx, before)`.

## 7. Troubleshooting Common Refusal Errors

| Error / Symptom | Cause | Resolution |
|---|---|---|
| `symbolic link or reparse point is not allowed` (`fsutil.ErrSymlink`) | Target path, parent directory, or bundle file traverses an untrusted symlink or Windows NTFS junction | Install and update strictly from real local directories without symlinks or junctions in the application folder |
| `this build has no release key` (`bundlesig.ErrNoKey`) | Public key string passed to `ParsePublicKey` was empty and unsigned installs were not explicitly permitted | Embed the base64 public key from `signcli keygen` at link time, or pass `allowUnsigned=true` with `RequireSigned=false` only in local development builds |
| `missing post-quantum bundle signature` | `Verifier.PQ` is configured (or `RequirePQ: true` in `signcli`), so Ed25519 alone is insufficient | Provide `PQEnv` during `signcli sign` so `bundle.pqsig` is generated alongside `bundle.sig` |
| `peer process N started after the connection: its PID was reused` | On Windows, the client exited right after connecting and the OS reassigned its PID before token inspection | Keep the client process alive until the IPC handshake/response completes |
| `the helper updates only from the app it was installed from` | `SelfUpdate` requested a directory different from `app_dir` recorded in `helper.json` | Run updates from the installed application path, or perform an elevated `Install` to rebind `helper.json` when moving the application |
| `bundle X is not newer than the running helper Y` | `CheckVersion` blocks downgrades and same-version replays by default | Bump the bundle's SemVer version (or use `CheckVersion` with `allowRebuild=true` and distinct build IDs in custom workflows) |
| `a service operation is already in progress` (`service.ErrBusy`) | Concurrent `Install`, `SelfUpdate`, or `Uninstall`, or `SelfUpdate` already entered `restarting` state | Serialize caller requests; call `Manager.RestartFailed()` if the OS service restart command itself failed |
| `unlock the saved credential store before switching run modes` | `storemove.CheckPersistence` saw `"denied"` or `"unreadable"` on the source endpoint | Unlock the OS keychain/credential store before migrating so the source store is not stranded |
