# Third-Party Dependencies

`MyGo-Helper` is distributed under the [MIT License](../../LICENSE) and maintains a minimal, strictly headless dependency graph with zero GUI or windowing packages. Full license texts and copyright notices are recorded in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).

## Direct Module Dependencies

| Module | Pinned Version | License | Purpose in `MyGo-Helper` |
|---|---|---|---|
| `github.com/cloudflare/circl` | `v1.6.5` | BSD-3-Clause | Deterministic post-quantum FIPS 204 ML-DSA-65 (`sign/mldsa/mldsa65`) key generation, bundle signing, and verification in `bundlesig` and `signcli` |
| `golang.org/x/sys` | `v0.51.0` | BSD-3-Clause | Kernel socket credentials (`SO_PEERCRED`, `SO_PEERGROUPS`, `LOCAL_PEERCRED`, `SIO_AF_UNIX_GETPEERPID`), Win32 security descriptors, DACLs, process tokens, and Windows Service Control Manager APIs in `fsutil`, `localipc`, and `service` |
| `golang.org/x/mod` | `v0.44.0` | BSD-3-Clause | Strict Semantic Versioning validation and comparison (`golang.org/x/mod/semver`) in `service.CheckVersion` and `service.Spec.Replace` |

## Standard Library and Tooling Attribution

- **Go Standard Library** (`go 1.27.5`, BSD-3-Clause) — Provides `crypto/ed25519`, `crypto/sha256`, `os.Root`, `debug/elf`, `debug/pe`, `debug/macho`, and cross-platform runtime primitives.
- **MyGo Maintenance Skill** (`.agents/skills/mygo-maintenance`, MIT License) — Provides contributor guidance for downstream MyGo applications; `github.com/egoist/mygo` is not imported by any Go package in this module.

## License Boundary

All direct and transitive Go dependencies use permissive BSD-3-Clause licenses compatible with `MyGo-Helper`'s MIT license. Whenever a dependency version is updated in `go.mod`, update the version tables in [README.md](README.md) and this document (along with their `doc/zh-cn/` mirrors) and the attribution headers in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) in the same commit.
