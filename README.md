# MyGo-Helper

**MyGo-Helper** (`github.com/YuanZhe-99/MyGo-Helper`) is a headless, domain-neutral Go module providing hardened filesystem operations, kernel-verified local socket authorization, dual-signature release bundle verification, transactional privileged service installation and self-update, Linux credential sealing, desktop session-agent validation, and verified identity store handoff across **Windows, macOS, Linux, and Android**.

It is designed for Go services, CLI tools, and desktop or mobile host applications that need reusable privilege-separation and local security primitives without importing any GUI toolkit, windowing library, or application-specific policy. Callers own their service names, socket paths, allowlisted filenames, cryptographic trust anchors, and wire protocols, while `MyGo-Helper` enforces fail-closed OS and cryptographic boundaries.

**[English Documentation](doc/en-us/README.md)** · **[中文文档](doc/zh-cn/README.md)** · **[User Guide](doc/en-us/user-guide.md)** · **[用户指南](doc/zh-cn/user-guide.md)** · **[Changelog](doc/en-us/version-history.md)**

---

## Supported Platforms

| Platform | Architectures | Supported Packages | OS Mechanisms & Runtime Requirements |
|---|---|---|---|
| **Windows** | `amd64`, `arm64`, `386` | `fsutil`, `localipc`, `bundlesig`, `service`, `signcli`, `sessionagent`, `storemove` | Windows 10 1803+ / Windows Server 2019+ (`AF_UNIX`); native Win32 Owner & Protected Explicit DACLs, NTFS reparse-point & junction rejection, `SIO_AF_UNIX_GETPEERPID` + process creation-time & Mandatory Integrity Level (`>= 0x2000`) checks, Windows Service Control Manager (`LocalSystem`), PE header validation, paired named-pipe session-agent validation |
| **macOS** | `arm64` (Apple silicon), `amd64` (Intel) | `fsutil`, `localipc`, `bundlesig`, `service`, `signcli`, `sessionagent`, `storemove` | `LOCAL_PEERCRED` (`xucred`) peer UID and connect-time group verification, root-owned ancestor chain checks, `kern.maxfilesperproc`-aware `RLIMIT_NOFILE` raising, `LaunchDaemon` plist generation & `launchctl` inspection, single-arch and Universal (`Fat`) Mach-O validation |
| **Linux** | `amd64`, `arm64`, `386`, `arm` | `fsutil`, `localipc`, `bundlesig`, `service`, `signcli`, `sealedkey`, `sessionagent`, `storemove` | `SO_PEERCRED` + `SO_PEERGROUPS` connect-time credentials, `O_NOFOLLOW` regular-file opens, `systemd` service/socket/user-agent units, `/usr/bin/systemd-creds` 32-byte credential sealing (with TPM2 when available), ELF header validation, `systemd-logind` seat `ACTIVE_UID` parsing |
| **Android** | `arm64`, `amd64` | `fsutil`, `localipc`, `bundlesig`, `storemove` | In-process app-sandbox primitives: `SO_PEERCRED` local socket checks with SELinux `SO_PEERGROUPS` fallback, `installd` `u0_aN_cache` (`0771`) socket directory validation, `os.Root`-confined atomic file & JSON persistence (no root system daemon) |

## Package Structure & Core Capabilities

| Package | Responsibility |
|---|---|
| `fsutil` | Atomic file and `0600` JSON writes, `os.Root`-confined and path-based bounded symlink/reparse-safe reads, native Win32 DACL lockdown, root/Administrator ancestor chain checks, fixed system binary resolution, Windows DLL search-order hardening, and Unix `RLIMIT_NOFILE` inheritance raising |
| `localipc` | Local Unix/`AF_UNIX` socket directory verification, stale-socket probe-and-clean listeners, connect-time kernel peer credentials, Windows PID-reuse and Mandatory Integrity Level filtering, and generic `ScopeTable` least-privilege authorization |
| `bundlesig` | Ed25519 + optional post-quantum FIPS 204 ML-DSA-65 release manifest signing, TOCTOU-free `os.Root` bundle verification, explicit development-install policy, domain-separated standalone archive signatures, and ELF/PE/Mach-O target architecture checks |
| `signcli` | Reusable release signing CLI framework (`keygen`, `sign`, `bundle`) with exclusive `0600` key creation and caller-named environment-variable secret input |
| `service` | Source-bound privileged service installation and SemVer-checked self-update, staged binary replacement with reverse rollback, Windows SCM / Linux `systemd` / macOS `launchd` helpers, `PendingFileRenameOperations` cleanup, and opt-in two-step absence confirmation with event coalescing |
| `sealedkey` | Linux 32-byte service key encryption and decryption through `/usr/bin/systemd-creds` over private stdin/stdout pipes |
| `sessionagent` | Active non-root console seat UID parsing, desktop session-agent pipe/socket transport validation, and bounded protocol reads |
| `storemove` | Build-, persistence-, and `DeviceID`-verified one-time identity store migration between user and service engines before source parking |

### Highlights

- **TOCTOU-free filesystem and bundle verification**: `fsutil.ReadRegularFileInRoot`, `fsutil.WriteFileAtomicInRoot`, and `bundlesig.Verifier.Read` operate inside open `*os.Root` handles, refusing symlinks, Windows NTFS junctions, FIFOs, device nodes, and oversized inputs while keeping verified bytes in memory (`Bundle.Data`) so installers never reopen user-writable paths.
- **Unforgeable local peer identity and default-deny scopes**: `localipc.PeerCredentials` captures kernel peer identity (`SO_PEERCRED` + `SO_PEERGROUPS`, `LOCAL_PEERCRED`, or `SIO_AF_UNIX_GETPEERPID` compared against socket `accept` time), and `Permissions.Grant` + `ScopeTable.Allows` enforce `Denied` / `Read` / `Write` / `Owner` scopes where group memberships never escalate to `Owner`.
- **Hybrid classical + post-quantum release integrity**: `bundlesig` pairs standard `crypto/ed25519` (`bundle.sig`) with deterministic FIPS 204 ML-DSA-65 (`bundle.pqsig` via Cloudflare CIRCL) and validates target ELF, PE, and Mach-O headers (`VerifyExecutablePlatform`) before staging binaries.
- **Transactional updates and coalesced retirement**: `service.InstallBundle` stages `<name>.new` files, parks active binaries at `<name>.old`, and rolls back completed renames in reverse order on failure. Optional retirement (`Spec.WatchAppGone` and event-driven `Spec.WatchAppGoneOnChange`) coalesces burst directory notifications over 250 ms and always requires two consecutive minute-spaced confirmations of genuine `ENOENT` absence (`service.Missing`).

## Installation, Import & Compatibility

Requires **Go 1.27.5** or newer:

```sh
go get github.com/YuanZhe-99/MyGo-Helper@v0.1.2
```

- **Pure-Go portability**: Every package compiles and passes tests with `CGO_ENABLED=0` across all supported targets using the Go standard library, `golang.org/x/sys`, `golang.org/x/mod`, and `github.com/cloudflare/circl`.
- **Clean headless dependency graph**: `MyGo-Helper` does not import `github.com/egoist/mygo`, `glfw`, `go-gl/`, `fyne.io`, or any UI toolkit. Both MyGo desktop/mobile applications and standalone headless Go daemons or CLIs can import individual subpackages directly.

For end-to-end integration walkthroughs across every package, see the **[User Guide](doc/en-us/user-guide.md)** ([中文用户指南](doc/zh-cn/user-guide.md)).

## Minimal Examples & Common Integration Patterns

### Startup Hardening & Confined Atomic Writes (`fsutil`)

```go
package main

import (
	"log"
	"os"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

func main() {
	fsutil.HardenDLLSearchOrder()
	fsutil.RaiseFileLimit(log.Printf)

	root, err := os.OpenRoot("/var/lib/example-helper")
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()

	if err := fsutil.WriteFileAtomicInRoot(root, "state.json", []byte("{}\n"), 0o600); err != nil {
		log.Fatal(err)
	}
}
```

### Release Signing CLI (`signcli`)

Wrap `signcli.Config` in a small command inside your repository so environment variable names and allowlisted binaries stay owned by your project:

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

### Local IPC Authorization (`localipc`)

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

## Platform Constraints & Security Boundaries

- **Caller-owned trust anchors**: No public keys, service identifiers, socket paths, or product policies are embedded in this module. Host applications inject public keys at link time and construct `service.Spec` and `localipc.Permissions` strictly from trusted constants — never from untrusted IPC requests.
- **Fail-closed verification**: Whenever `Verifier.PQ` is configured, both `bundle.sig` (Ed25519) and `bundle.pqsig` (ML-DSA-65) must verify against `bundle.json`. Missing or malformed keys, disallowed filenames, symlinks/reparse points, and architecture mismatches fail closed.
- **Zero network activity and zero telemetry**: `MyGo-Helper` opens no outbound or inbound internet connections, collects no telemetry, and rejects UNC/network shares (`\\server\share`) before probing paths so privileged services cannot be coerced into outbound SMB authentication.
- **Secret hygiene**: `signcli` reads private keys exclusively from caller-named environment variables and zeroes buffers with `clear`; `sealedkey` streams secrets over private pipes to `/usr/bin/systemd-creds` under `fsutil.TrustedPATH()`; `storemove` generates a single-use 192-bit random passphrase and parks the source store only after destination `DeviceID` and `"os-store"` persistence are confirmed.
- **OS-specific boundaries**: `sealedkey` targets Linux hosts with `systemd-creds`; macOS `LOCAL_PEERCRED` (`xucred`) verifies `UID` and `Groups` without a kernel peer `PID` (`Peer.PID == 0`); Android runs in-process inside the app's UID/SELinux sandbox rather than registering a root daemon. See [Platform Notes](doc/en-us/platform-notes.md) for full details.

## Development & Standalone Verification

Run all verification gates from the module root (set `GOWORK=off` if a parent directory contains a `go.work` file):

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

- `go test -race ./...` requires a CGO-enabled C toolchain on the host; every package also passes `CGO_ENABLED=0 go test ./...`.
- All tests run inside disposable temporary directories without registering services on the host, enforce bilingual documentation parity (`tools/checkdocs`), verify zero GUI/windowing dependencies, and scan all files for domain neutrality (`guard`).
- Continuous integration runs native verification on Linux, Windows, and macOS, plus auxiliary Linux-hosted `CGO_ENABLED=0` Darwin compilation and Mach-O verification; see [Development Guide](doc/en-us/development.md) for CI, runner routing, and verified annotated-tag source release workflows.

## Documentation

- **English (`doc/en-us/`)**: [Documentation Hub](doc/en-us/README.md) · [User Guide](doc/en-us/user-guide.md) · [Architecture](doc/en-us/architecture.md) · [Platform Notes](doc/en-us/platform-notes.md) · [Package & Function Index](doc/en-us/functions/INDEX.md) · [Development](doc/en-us/development.md) · [Third-Party Dependencies](doc/en-us/third-party.md) · [Translation Guide](doc/en-us/translation-guide.md) · [Version History](doc/en-us/version-history.md)
- **简体中文 (`doc/zh-cn/`)**: [文档首页](doc/zh-cn/README.md) · [用户指南](doc/zh-cn/user-guide.md) · [架构设计](doc/zh-cn/architecture.md) · [平台说明](doc/zh-cn/platform-notes.md) · [包与函数索引](doc/zh-cn/functions/INDEX.md) · [开发指南](doc/zh-cn/development.md) · [第三方依赖](doc/zh-cn/third-party.md) · [翻译指南](doc/zh-cn/translation-guide.md) · [版本历史](doc/zh-cn/version-history.md)

## Third-Party Components & License

- **[Cloudflare CIRCL](https://github.com/cloudflare/circl)** (`v1.6.5`, BSD-3-Clause) — Deterministic post-quantum FIPS 204 ML-DSA-65 (`sign/mldsa/mldsa65`).
- **[Go Extended Libraries](https://pkg.go.dev/golang.org/x)** (`golang.org/x/sys` `v0.51.0`, `golang.org/x/mod` `v0.44.0`, BSD-3-Clause) — Kernel socket credentials, Win32 security descriptors/SCM APIs, and Semantic Versioning comparison.
- **[MyGo](https://github.com/egoist/mygo)** (MIT; maintenance conventions in `.agents/skills/mygo-maintenance`, not imported in the Go module graph).

`MyGo-Helper` is released under the [MIT License](LICENSE). Full copyright notices and third-party license texts are provided in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [doc/en-us/third-party.md](doc/en-us/third-party.md).
