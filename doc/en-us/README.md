# MyGo-Helper Documentation

**MyGo-Helper** (`github.com/YuanZhe-99/MyGo-Helper`) is a headless, domain-neutral Go library providing hardened filesystem operations, kernel-verified local socket authorization, dual-signature release bundle verification, transactional privileged service installation and self-update, Linux credential sealing, desktop session-agent validation, and verified identity store handoff across **Windows, macOS, Linux, and Android**.

`doc/en-us/` is the authoritative English reference and `doc/zh-cn/` is its complete Simplified Chinese structural mirror.

## Documentation Map

| Category | Document | Audience | Covers |
|---|---|---|---|
| Integration & Usage | [user-guide.md](user-guide.md) | Integrators & Operators | Module installation, `fsutil` path hardening, `signcli` key generation & bundle signing, `localipc` listeners & scope tables, `service` installation/update/retirement, `sealedkey`, `sessionagent`, `storemove`, refusal troubleshooting |
| Architecture & Security | [architecture.md](architecture.md) | Integrators & Contributors | Caller-owned trust anchors, fail-closed verification, `os.Root`-confined bundle & filesystem security, transactional binary replacement, peer credentials, coalesced retirement, session & store handoff invariants |
| Architecture & Security | [platform-notes.md](platform-notes.md) | Integrators & Contributors | Per-platform OS mechanisms, native CI & auxiliary Linux-hosted Darwin verification scope, and concrete platform limitations across Windows, macOS, Linux, and Android |
| Operations & Contributing | [development.md](development.md) | Contributors & Maintainers | Toolchain prerequisites, cache-warm & full verification gates, disposable-root testing rules, joint module development, unified CI, runner routing, Linux-hosted Darwin checks, verified annotated-tag source releases |
| Operations & Contributing | [translation-guide.md](translation-guide.md) | Contributors | Structural mirror rules enforced by `tools/checkdocs`, technical prose conventions, domain neutrality, and English–Chinese glossary |
| Reference & History | [functions/INDEX.md](functions/INDEX.md) | Integrators & Contributors | Single-row-per-package directory of responsibilities and exported types, functions, methods, constants, and sentinel errors |
| Reference & History | [third-party.md](third-party.md) | Integrators & Contributors | Direct Go module dependencies, standard-library & tooling attributions, and MIT / BSD-3-Clause license boundaries |
| Reference & History | [version-history.md](version-history.md) | Integrators & Contributors | Chronological tagged release notes and verified toolchain/dependency versions |

## Pinned Upstream Versions

| Component | Version | Source of Truth |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| `github.com/cloudflare/circl` | v1.6.5 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/sys` | v0.51.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
| `golang.org/x/mod` | v0.44.0 | `go.mod` / `THIRD_PARTY_NOTICES.md` |
