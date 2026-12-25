# MyGo-Helper

**MyGo-Helper** (`github.com/YuanZhe-99/MyGo-Helper`) is a headless, domain-neutral Go library providing hardened filesystem operations, kernel-verified local socket authorization, dual-signature release bundle verification, transactional privileged service updates, Linux credential sealing, desktop session-agent validation, and verified identity store handoff across **Windows, macOS, Linux, and Android**.

It gives desktop, server, CLI, and mobile Go applications reusable privilege-separation building blocks without importing any GUI toolkit, windowing library, or application-specific policy. Callers supply their own service identifiers, socket paths, trust anchors, and wire protocols while MyGo-Helper enforces fail-closed OS and cryptographic boundaries.

**[English Documentation](doc/en-us/README.md)** · **[中文文档](doc/zh-cn/README.md)** · **[User Guide](doc/en-us/user-guide.md)** · **[用户指南](doc/zh-cn/user-guide.md)** · **[Changelog](doc/en-us/version-history.md)**

---

## Supported Platforms

| Platform | Architectures | Supported Packages | OS Mechanisms & Notes |
|---|---|---|---|
| **Windows** | `amd64`, `arm64`, `386` | `fsutil`, `localipc`, `bundlesig`, `service`, `signcli`, `sessionagent`, `storemove` | Native Win32 Owner & Protected Explicit DACLs, NTFS reparse-point & junction rejection, `AF_UNIX` peer PID + creation-time & Mandatory Integrity Level checks, Windows Service Control Manager (`LocalSystem`), PE verification, named-pipe session-agent validation |
| **macOS** | `arm64` (Apple silicon), `amd64` (Intel) | `fsutil`, `localipc`, `bundlesig`, `service`, `signcli`, `sessionagent`, `storemove` | `LOCAL_PEERCRED` (`xucred`) peer UID/GID verification, root-owned ancestor chain checks, `kern.maxfilesperproc`-aware `RLIMIT_NOFILE` raising, `LaunchDaemon` plist generation & `launchctl` inspection, single-arch & Universal Mach-O verification |
| **Linux** | `amd64`, `arm64`, `386`, `arm` | All packages (including `sealedkey`) | `SO_PEERCRED` + `SO_PEERGROUPS` connect-time credentials, `O_NOFOLLOW` regular-file opens, `systemd` service/socket/user-agent units, `/usr/bin/systemd-creds` 32-byte key sealing (with TPM2 when available), ELF verification, seat `ACTIVE_UID` checks |
| **Android** | `arm64`, `amd64` | `fsutil`, `localipc`, `bundlesig`, `storemove` | In-process app-sandbox primitives: `SO_PEERCRED` local socket checks with SELinux `SO_PEERGROUPS` fallback, `installd` `u0_aN_cache` (`0771`) socket directory validation, `os.Root`-confined atomic file & JSON I/O (no root system daemon) |

## Key Features

### Hardened Filesystem & Privilege Boundaries (`fsutil`)
- **TOCTOU-safe & symlink-safe I/O**: Read and atomically replace regular files inside open `os.Root` handles (`ReadRegularFileInRoot`, `WriteFileAtomicInRoot`) or bounded paths (`ReadRegularFileLimited`), rejecting symbolic links, Windows NTFS junctions and reparse points, FIFOs, device nodes, and oversized inputs.
- **Crash-safe persistence**: Atomic temporary-file-and-sync replacement (`WriteFileAtomic`) and `0600` JSON persistence (`WriteJSON`, `ReadJSON`).
- **Administrator path verification & native ACLs**: Verify root-owned (`UID 0`, non-group/world-writable) ancestor chains on Unix (`VerifyAdminOnlyPath`), validate and apply `SYSTEM`/Administrators ownership plus Protected Explicit DACLs natively via Win32 APIs on Windows (`LockDownAdminDir`, `LockDownSocketFile`), resolve OS binaries strictly from fixed system directories (`SystemBin`, `TrustedPATH`), harden Windows DLL search order (`HardenDLLSearchOrder`), and raise inherited Unix `RLIMIT_NOFILE` ceilings (`RaiseFileLimit`).

### Kernel-Verified Local IPC & Default-Deny Authorization (`localipc`)
- **Unforgeable peer credentials**: Extract kernel-recorded peer identities on local Unix/`AF_UNIX` connections (`PeerCredentials`, `ServerPeer`) via `SO_PEERCRED` + `SO_PEERGROUPS` on Linux, `LOCAL_PEERCRED` on macOS, and `SIO_AF_UNIX_GETPEERPID` on Windows with process creation-time comparison against the accept timestamp (defeating PID reuse) plus token SID, UAC elevation, AppContainer, and Mandatory Integrity Level (`>= 0x2000` Medium) checks.
- **Safe socket lifecycle**: Validate socket parent directory hierarchy ownership and permissions before binding (`CheckSocketDir`), probe and remove only verified dead sockets without clobbering active listeners or non-socket files (`Socket.Listen`), and apply per-socket Unix modes/groups or Windows DACLs.
- **Least-privilege scope tables**: Map caller identities through `Permissions.Grant` into `Denied`, `Read`, `Write`, or `Owner`, and enforce action-level access via generic `ScopeTable[T]` where group grants never escalate to `Owner` and unknown actions fail closed.

### Dual-Signature Release Bundles & Signing CLI (`bundlesig`, `signcli`)
- **Ed25519 + Post-Quantum ML-DSA-65 bundles**: Sign allowlisted release files into `bundle.json`, `bundle.sig` (Ed25519), and optional `bundle.pqsig` (deterministic FIPS 204 ML-DSA-65 via Cloudflare CIRCL). `Verifier.Read` and `Verifier.ReadInstall` verify signatures and SHA-256 digests once inside `os.OpenRoot` and return verified in-memory bytes (`Bundle.Data`) so callers never reopen user-writable paths.
- **Domain-separated package signatures & binary header checks**: Sign and verify standalone archives with an explicit caller domain (`SignPackage`, `VerifyPackage`) that cannot collide with manifest signatures, and validate native ELF, PE, and Mach-O / Universal Mach-O headers against target `GOOS`/`GOARCH` (`VerifyExecutablePlatform`) before replacing binaries.
- **Reusable release signing CLI**: Embed `signcli.Config` in an application's release tool to get `keygen` (exclusive `0600` key creation) and `sign` / `bundle` commands reading private keys solely from application-named environment variables.

### Privileged Service Lifecycle, Secrets & Session Handoff (`service`, `sealedkey`, `sessionagent`, `storemove`)
- **Source-bound transactional service updates**: Bind self-updates to the local installation path recorded in `helper.json` (`UpdateSource`, rejecting UNC/network shares and reparse points), enforce SemVer advancement (`CheckVersion`), stage all verified files before renaming with automatic reverse-order rollback on I/O errors (`InstallBundle`), and support Windows SCM, Linux `systemd` (service, socket-activated, and user session-agent units), and macOS `launchd` plists.
- **Conservative retirement**: Never treat a single missing path or permission error as uninstall consent; optional `WatchAppGone` requires `SelfDisable` opt-in and two consecutive minute-spaced confirmations of genuine file absence, while `DropPending` clears stale Windows `PendingFileRenameOperations` entries on reinstall.
- **Sealed keys, session bridges & store migration**: Seal 32-byte keys on Linux via `systemd-creds` over private pipes (`sealedkey.Seal`, `sealedkey.Open`), validate active console seats and desktop session-agent pipe/socket arguments (`sessionagent`), and migrate stateful identities between user and service stores only after verifying matching builds, `"os-store"` persistence, and post-import `DeviceID` confirmation (`storemove.Move`).

## Installation & Quick Start

Requires **Go 1.27.5** or newer:

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.1
```

For full step-by-step integration examples across all packages, see the **[User Guide](doc/en-us/user-guide.md)** ([中文用户指南](doc/zh-cn/user-guide.md)).

### Release Signing Tool (`signcli`)

Wrap `signcli.Config` in a small command inside your repository so environment variable names and allowlisted binaries remain owned by your project:

```go
package main

import (
	"log"
	"os"

	"github.com/YuanZhe-99/MyGo-Helper/signcli"
)

func main() {
	cfg := signcli.Config{
		KeyEnv:    "EXAMPLE_RELEASE_KEY",
		PQEnv:     "EXAMPLE_RELEASE_PQ_KEY",
		Files:     []string{"example-helper", "example-helper.exe", "example-ctl", "example-ctl.exe"},
		RequirePQ: true,
	}
	if err := cfg.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
```

```sh
# Generate new Ed25519 and ML-DSA-65 private key files (0600, refuses to overwrite) and print base64 public keys
go run ./tools/sign keygen -out release.key -pq-out release.pqkey

# Sign allowlisted binaries in a build output directory (writes bundle.json, bundle.sig, bundle.pqsig)
EXAMPLE_RELEASE_KEY="$(cat release.key)" EXAMPLE_RELEASE_PQ_KEY="$(cat release.pqkey)" \
  go run ./tools/sign sign -dir ./dist/linux-amd64 -version 1.2.0
```

### Local IPC Authorization & Service Verification

```go
package ipcauth

import (
	"net"
	"time"

	"github.com/YuanZhe-99/MyGo-Helper/localipc"
)

type Action string

const (
	ActionStatus   Action = "status"
	ActionReload   Action = "reload"
	ActionShutdown Action = "shutdown"
)

var policy = localipc.ScopeTable[Action]{
	ActionStatus:   localipc.Read,
	ActionReload:   localipc.Write,
	ActionShutdown: localipc.Owner,
}

func AuthorizeConn(conn net.Conn, accepted time.Time, perms localipc.Permissions, action Action) bool {
	peer, err := localipc.PeerCredentials(conn, accepted)
	if err != nil {
		return false
	}
	return policy.Allows(action, perms.Grant(peer))
}
```

## Build & Verify from Source

### Prerequisites

- **Go 1.27.5+**
- A CGO-capable C toolchain when running `go test -race ./...` (for example on Linux or macOS; all packages also pass `CGO_ENABLED=0 go test ./...`).

### Verification Commands

Run from the module root (set `GOWORK=off` if a parent directory defines a `go.work` file):

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

The test suite runs entirely in disposable temporary directories without installing privileged services on the host, verifies bilingual Markdown parity (`tools/checkdocs`), enforces zero GUI/windowing imports in the dependency graph, and checks all files for domain neutrality (`guard`). See [doc/en-us/development.md](doc/en-us/development.md) for contributor workflows.

## Security & Privacy Guarantees

- **Zero network activity**: MyGo-Helper makes no outbound or inbound network connections over the internet, collects no telemetry, and never downloads remote binaries. All IPC helpers bind strictly to local Unix domain sockets or validate local Windows named-pipe names.
- **Caller-owned trust anchors**: No public keys, service names, or domain policies are embedded in this module. Applications inject their own keys at link time and construct `service.Spec` and `localipc.Permissions` from trusted constants.
- **Secret hygiene in memory and process execution**: `signcli` reads signing keys solely from environment variables and zeroes decoded buffers with `clear`; `sealedkey` pipes secrets to `/usr/bin/systemd-creds` over stdin/stdout (never via CLI arguments) under a fixed `TrustedPATH`; `storemove` uses a one-time 192-bit random export passphrase and parks a source store only after destination identity and durable `"os-store"` persistence are confirmed.

## Documentation

- **For Integrators**: [Documentation Index](doc/en-us/README.md) · [User Guide](doc/en-us/user-guide.md) · [Architecture](doc/en-us/architecture.md) · [Package & Function Index](doc/en-us/functions/INDEX.md) · [Platform Notes](doc/en-us/platform-notes.md)
- **For Contributors**: [Development](doc/en-us/development.md) · [Third-Party Dependencies](doc/en-us/third-party.md) · [Translation Guide](doc/en-us/translation-guide.md) · [Version History](doc/en-us/version-history.md)
- **中文文档**: [文档首页](doc/zh-cn/README.md) · [用户指南](doc/zh-cn/user-guide.md) · [架构设计](doc/zh-cn/architecture.md) · [包与函数索引](doc/zh-cn/functions/INDEX.md) · [平台说明](doc/zh-cn/platform-notes.md) · [开发指南](doc/zh-cn/development.md)

## Acknowledgements

- **[Cloudflare CIRCL](https://github.com/cloudflare/circl)** — Post-quantum FIPS 204 ML-DSA-65 (`mldsa65`) implementation (BSD-3-Clause).
- **[Go Extended Libraries (`golang.org/x/sys`, `golang.org/x/mod`)](https://pkg.go.dev/golang.org/x)** — Low-level OS syscalls, Windows security/SCM APIs, and Semantic Versioning comparison (BSD-3-Clause).
- **[MyGo](https://github.com/egoist/mygo)** — Agent maintenance conventions for downstream MyGo applications (MIT; not imported in the Go module graph).

Full third-party license texts are included in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## License

MyGo-Helper is licensed under the [MIT License](LICENSE). Third-party notices are documented in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [doc/en-us/third-party.md](doc/en-us/third-party.md).
