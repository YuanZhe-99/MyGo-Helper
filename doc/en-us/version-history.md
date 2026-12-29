# Version History

## v0.1.2

- **Service retirement notifications**: Added `Spec.WatchAppGoneOnChange` to coalesce burst directory-change events within 250 ms while preserving an unshortenable one-minute second confirmation window before reporting an absent installation, with a 15-minute fallback check while healthy and automatic fallback to one-minute polling when no live event source is present.
- **Verified toolchain & dependencies**: Go `1.27.5`, `github.com/cloudflare/circl` `v1.6.5`, `golang.org/x/mod` `v0.44.0`, and `golang.org/x/sys` `v0.51.0` (direct dependencies unchanged).

## v0.1.1

- **Dependencies**: Updated `golang.org/x/mod` from `v0.43.0` to `v0.44.0` (`github.com/cloudflare/circl` `v1.6.5` and `golang.org/x/sys` `v0.51.0` checked, unchanged on Go `1.27.5`).
- **Documentation**: Expanded root `README.md`, added bilingual `doc/{en-us,zh-cn}/user-guide.md`, updated `architecture.md`, `platform-notes.md` (Windows, macOS, Linux, and Android mechanisms and platform boundaries), `development.md`, `third-party.md`, `translation-guide.md`, and package-by-package `functions/INDEX.md`, and restructured `AGENTS.md`.

## v0.1.0

Initial public release of `github.com/YuanZhe-99/MyGo-Helper`:

- **`fsutil`**: Atomic file and JSON writes, `os.Root`-confined bounded symlink- and reparse-point-safe file reads and replacements, native Win32 Owner and Protected Explicit DACL lockdown, Unix/Windows administrator ancestor-chain checks, fixed system binary lookup (`SystemBin`, `TrustedPATH`), Windows DLL search-order hardening, and Unix `RLIMIT_NOFILE` inheritance raising (including macOS `kern.maxfilesperproc` capping).
- **`localipc`**: Safe Unix/`AF_UNIX` socket listening with parent ownership checks and stale-socket probing, kernel peer credential extraction (`SO_PEERCRED` + `SO_PEERGROUPS` on Linux with Android SELinux fallback, `LOCAL_PEERCRED` on macOS, `SIO_AF_UNIX_GETPEERPID` + creation-time PID-reuse protection and canonical `S-1-16-<RID>` Mandatory Integrity Level checks on Windows), and generic `ScopeTable` least-privilege authorization.
- **`bundlesig` & `signcli`**: Ed25519 and optional post-quantum FIPS 204 ML-DSA-65 release manifest signing and TOCTOU-free `os.Root` verification, domain-separated standalone package signing, ELF/PE/Mach-O executable architecture validation, and reusable `keygen` / `sign` / `bundle` CLI commands.
- **`service`, `sealedkey`, `sessionagent`, & `storemove`**: Source-bound privileged service installation and SemVer-checked transactional binary replacement with reverse rollback, Windows SCM / Linux `systemd` / macOS `launchd` helpers, opt-in two-sample application retirement, `/usr/bin/systemd-creds` 32-byte key sealing, desktop console seat and session-bridge transport validation, and verified user/service identity store handoff.
- **`guard` & `tools/checkdocs`**: Domain-neutrality repository boundary scanner, headless zero-GUI dependency enforcement, and bilingual documentation structural mirror verification.
- **Verified toolchain & dependencies (2026-12-19)**: Go `1.27.5`, `github.com/cloudflare/circl` `v1.6.5`, `golang.org/x/sys` `v0.51.0`, `golang.org/x/mod` `v0.43.0`.
