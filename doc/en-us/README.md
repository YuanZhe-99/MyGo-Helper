# MyGo-Helper Documentation

**MyGo-Helper** (`github.com/YuanZhe-99/MyGo-Helper`) is a headless, domain-neutral Go library for hardened filesystem operations, kernel-verified local socket authorization, dual-signature release bundle verification, transactional privileged service updates, Linux credential sealing, desktop session-agent validation, and verified identity store handoff on **Windows, macOS, Linux, and Android**.

`doc/en-us/` is the authoritative English reference and `doc/zh-cn/` is its full Simplified Chinese structural mirror.

## Guides and Reference

| Document | Audience | Covers |
|---|---|---|
| [user-guide.md](user-guide.md) | Integrators & Operators | Module installation, `fsutil` path hardening, `signcli` key generation & bundle signing, `localipc` listeners & scope tables, `service` lifecycle, `sealedkey`, `sessionagent`, `storemove`, troubleshooting |
| [architecture.md](architecture.md) | Integrators & Contributors | Security boundaries, caller-owned trust anchors, `os.Root` bundle verification, transactional updates, local peer credentials, session & store handoff invariants |
| [platform-notes.md](platform-notes.md) | Integrators & Contributors | Per-platform OS mechanisms, automated verification coverage, and concrete platform limitations across Windows, macOS, Linux, and Android |
| [development.md](development.md) | Contributors | Toolchain prerequisites, full verification gate, disposable-root testing practices, headless dependency check, joint development with host applications |
| [third-party.md](third-party.md) | Integrators & Contributors | Direct Go dependencies, cryptographic primitives, BSD-3-Clause and MIT license attributions |
| [translation-guide.md](translation-guide.md) | Contributors | Structural parity rules enforced by `tools/checkdocs`, technical writing conventions, English–Chinese glossary |
| [version-history.md](version-history.md) | Integrators & Contributors | Tagged release notes and verified toolchain/dependency versions |
| [functions/INDEX.md](functions/INDEX.md) | Integrators & Contributors | Package-by-package directory of responsibilities and primary exported types, functions, and errors |

## Pinned Upstream Versions

| Component | Version | Source of Truth |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| `github.com/cloudflare/circl` | v1.6.5 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/sys` | v0.51.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/mod` | v0.44.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
