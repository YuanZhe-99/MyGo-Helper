# Development

This guide covers building, testing, and contributing to `github.com/YuanZhe-99/MyGo-Helper`, as well as developing changes jointly alongside a downstream host application.

## Prerequisites

- **Go 1.27.5** or newer (matching `go.mod`).
- **CGO toolchain** (optional, required only for `go test -race ./...`): GCC or Clang on Linux/macOS, or MinGW-w64Clang on Windows. Every package compiles and passes tests with `CGO_ENABLED=0`.
- **Clean module mode**: If a parent directory contains a `go.work` file, set `GOWORK=off` when running standalone verification and before tagging releases.

## Verification Gate

Run all checks from the repository root:

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

What each step enforces:
- `gofmt -l .` and `go vet ./...`: Standard formatting and static analysis across all build tags.
- `go test ./...` and `go test -race ./...`: Unit and concurrency tests across `bundlesig`, `fsutil`, `guard`, `localipc`, `sealedkey`, `service`, `sessionagent`, `signcli`, and `storemove` (including `guard/TestNoDomainLeak` scanning all repository paths and UTF-8 text for domain neutrality).
- `CGO_ENABLED=0 go test ./...`: Pure-Go portability check ensuring zero hidden CGO dependencies.
- `go run ./tools/checkdocs`: Verifies that `doc/zh-cn/` mirrors `doc/en-us/` file-for-file with identical heading levels, table row counts, and byte-identical fenced code blocks.
- `go list -deps ./...`: Confirms the dependency graph stays minimal and headless (CI fails if `github.com/egoist/mygo`, `glfw`, `go-gl/`, or `fyne.io` appears anywhere in the transitive dependency list).

When `go.mod` or `go.sum` is touched, also verify `go mod tidy -diff` produces no changes and update `THIRD_PARTY_NOTICES.md` and `doc/*/third-party.md` if direct dependency versions changed.

## Testing Guidelines

- **Never mutate host services**: Privileged service, unit, and credential tests must run inside `t.TempDir()` disposable roots (or isolated mount namespaces on Linux when exercising `systemd-creds`), never registering or modifying real services under `/etc/systemd`, `/Library/LaunchDaemons`, or the Windows Service Control Manager.
- **Canonicalize temporary test roots when testing path rejection**: Operating systems such as macOS expose `/var` via a system symlink (`/var -> private/var`). Test fixtures that construct expected local non-symlink paths under `t.TempDir()` should resolve the fixture root itself while keeping production path checks (`service.UpdateSource`, `fsutil.VerifyAdminOnlyPath`) strict against untrusted links.
- **Regression-first bug fixes**: Add a table-driven or targeted test that reproduces the failure or boundary violation before changing implementation code. Focus tests on security invariants, rollback guarantees, malformed inputs, and platform credential checks.

## Joint Development with Host Applications

When developing a feature or fix simultaneously with a downstream consumer module:

1. Use an external, untracked `go.work` file outside the git repositories (never commit `go.work` or a local `replace` directive in `go.mod`, and never edit the Go module cache).
2. Land, document, and verify the domain-neutral primitive in `MyGo-Helper` first with `GOWORK=off` (confirming `go test ./guard/...` passes with zero product-specific terms).
3. After explicit release confirmation, commit, push, and tag `vX.Y.Z` on both configured remotes, confirm CI passes on Linux, Windows, and macOS, and then update the downstream application's `go.mod` via `GOWORK=off go get github.com/YuanZhe-99/MyGo-Helper@vX.Y.Z && go mod tidy`.
