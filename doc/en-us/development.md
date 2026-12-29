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

## CI and release verification

Dependabot checks GitHub Actions and Go modules weekly.

`CI` runs on pull requests, pushes to `main` and manual dispatch. The `Result` job checks the expected jobs against the change classification. Ordinary documentation edits can omit platform jobs. An unknown base, a change to the version history or a manual check runs the full matrix. `GOWORK=off` isolates the module. CI runs `python3 -B -m unittest discover -s .github/scripts` and validates the workflow syntax with a checksum-pinned actionlint binary.

Run `Release` manually for a preview without production signing keys or publication. Pull requests that change delivery scripts also get a preview. Only a pushed annotated `vX.Y.Z` tag can publish. Push the commit first, let the full `main` CI pass, then push the tag. Preflight checks the exact commit, the version and both histories. Publication verifies the remote draft and the published files. A conflicting draft or a public release is never overwritten. The `release-preview` artifact contains the bilingual page.

The tag workflow calls `ci.yml` for the module matrix and creates a source release with a versioned `go get` command.

### Runner selection

Hosted runners are the default. `MYGO_MACOS_ARM64_RUNNER`, `MYGO_MACOS_X64_RUNNER` and `MYGO_LINUX_ARM64_RUNNER` select `github` or `self-hosted` for existing targets. `MYGO_MACOS_RELEASE_RUNNER` selects a separate signing Mac where applicable. Provide a read-only `MYGO_RUNNER_READ_TOKEN` for the repository runner inventory. Before dispatch, `MYGO_RUNNER_FALLBACK=github` chooses the matching hosted platform if no eligible runner is available. Set `stop` to fail instead. After dispatch, GitHub queues the selected job. Cancel and rerun it if the machine goes offline.

Use isolated ephemeral workers restricted to trusted workflows. Standard self-hosted labels must include OS, architecture and `mygo-native` for tests, `mygo-release` for signing or `mygo-apple-lab` for the isolated Linux ARM64 job. Labels alone cannot restrict access. Keep untrusted pull requests on hosted runners. Configure access controls before registering a worker.

Run **macOS under Linux** manually on `main` with `hosted-arm64` or `hosted-x64` for a single GitHub-hosted check, even when the lab is off. It builds Darwin ARM64 / x86_64 with `CGO_ENABLED=0`, links `./fsutil` and verifies the Mach-O architecture with the [owngoal verifier](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases). Each run selects the highest published stable `vX.Y.Z`, including new major versions. Drafts, previews and toolchain releases are excluded. The job records the tag and commit in its summary. These runs use no Apple SDK, guest, signing keys or release uploads.

`configured` follows `MYGO_MACOS_UNDER_LINUX`. The default `off` disables this route. `manual` enables manual runs and `shadow` also runs on pushes to `main`. Only a separately authorized, disposable Linux ARM64 worker with `MYGO_APPLE_LAB_APPROVED=true` may run a guest. The default `adapter` driver calls `/opt/mygo-lab/bin/macos-under-linux` with `--source`, `--output` and `--commit`. For `MYGO_APPLE_LAB_DRIVER=idroid`, provision an isolated guest at `/opt/mygo-lab/guest/root` and the matching `/opt/mygo-lab/guest/build-ikernel/ikernel`. The launcher comes from the same checkout as the verifier. The probe checks it against the digest captured at checkout, locks the guest and requires `TestReadRegularFileLimited` to pass. The operator must verify applicable Apple authorization before provisioning. Discard the worker after the job. Native macOS checks and release signing stay separate.
