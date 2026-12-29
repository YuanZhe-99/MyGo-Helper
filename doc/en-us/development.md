# Development

This guide covers building, testing, and contributing to `github.com/YuanZhe-99/MyGo-Helper`, developing changes jointly with downstream host applications, and operating the unified module CI, Linux-hosted Darwin verification, and verified annotated-tag source release workflows.

## Prerequisites

- **Go 1.27.5** or newer (matching `go.mod`).
- **CGO toolchain** (optional, required only for `go test -race ./...`): GCC or Clang on Linux/macOS, or MinGW-w64 or Clang on Windows. Every package compiles and passes tests with `CGO_ENABLED=0`.
- **Python 3.11+** (optional locally, used in CI to run `.github/scripts` delivery and verifier contract tests).
- **Isolated module mode**: If a parent directory contains an external `go.work` file, set `GOWORK=off` when running standalone verification and before tagging releases.

## Verification Gate

During iterative edits, start with targeted cacheable package tests (such as `go test ./fsutil` plus affected callers), keep Go build/module/test caches warm, and reserve `-count=1` for focused failure reproductions rather than routine `./...` sweeps.

Before completing a changeset, run the full standalone gate from the repository root (`GOWORK=off`):

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'
```

What each step enforces:
- `gofmt -l .`, `go mod tidy -diff`, and `go vet ./...`: Standard formatting, clean `go.mod`/`go.sum` state, and static analysis across build tags.
- `go test ./...` and `go test -race ./...`: Unit and concurrency tests across `bundlesig`, `fsutil`, `guard`, `localipc`, `sealedkey`, `service`, `sessionagent`, `signcli`, and `storemove` (including `guard/TestNoDomainLeak`, which scans all tracked and untracked file names and UTF-8 text for domain neutrality).
- `CGO_ENABLED=0 go test ./...`: Pure-Go portability verification ensuring zero hidden CGO dependencies.
- `go run ./tools/checkdocs`: Structural parity check confirming `doc/zh-cn/` mirrors `doc/en-us/` file-for-file with identical heading levels, table row counts, and byte-identical fenced code blocks.
- `go list -deps ./...`: Confirms the transitive dependency graph stays minimal and headless (`github.com/egoist/mygo`, `glfw`, `go-gl/`, and `fyne.io` must never appear).
- `python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`: Offline contract tests for CI change classification, runner routing, `owngoal` stable-tag resolution, and annotated-tag release validation.

Whenever direct dependencies in `go.mod` change, update `THIRD_PARTY_NOTICES.md`, `doc/{en-us,zh-cn}/README.md`, and `doc/{en-us,zh-cn}/third-party.md` in the same commit.

## Testing Guidelines

- **Never mutate host services**: Privileged service, unit, and credential tests must run inside `t.TempDir()` disposable roots (or isolated mount namespaces on Linux when exercising `systemd-creds`), never registering or modifying real services under `/etc/systemd`, `/Library/LaunchDaemons`, or the Windows Service Control Manager.
- **Canonicalize temporary test roots when testing path rejection**: Operating systems such as macOS expose `/var` via a system symlink (`/var -> private/var`). Test fixtures that construct expected local non-symlink paths under `t.TempDir()` should resolve the fixture root itself while keeping production path checks (`service.UpdateSource`, `fsutil.VerifyAdminOnlyPath`) strict against untrusted links.
- **Regression-first bug fixes**: Add a table-driven or targeted test that reproduces the failure or boundary violation before changing implementation code. Focus tests on security invariants, rollback guarantees, malformed inputs, and platform credential checks.

## Joint Development with Host Applications

When developing a feature or fix simultaneously with a downstream consumer module:

1. Use an external, untracked `go.work` file outside the git repositories (never commit `go.work` or a local `replace` directive in `go.mod`, and never edit the Go module cache).
2. Land, document, and verify the domain-neutral primitive in `MyGo-Helper` first with `GOWORK=off` (confirming `go test ./guard/...` passes with zero product-specific terms).
3. After explicit release confirmation, push the commit to `main` on both configured remotes, let the full `main` push `CI` workflow pass, create and push an annotated `vX.Y.Z` tag, verify the `Release` workflow succeeds, and then update the downstream application's `go.mod` via `GOWORK=off go get github.com/YuanZhe-99/MyGo-Helper@vX.Y.Z && go mod tidy`.

## CI and Release Workflows

Dependabot (`.github/dependabot.yml`) checks GitHub Actions (grouped minor and patch updates) and Go modules weekly.

### Unified Module CI and Change Classification

`CI` (`.github/workflows/ci.yml`, `.github/scripts/ci.py`) runs with `GOWORK=off` on pushes to `main`, pull requests, `workflow_dispatch`, and `workflow_call`:

- **`Changes` job**: Classifies modified files against the base commit, executes `.github/scripts` unit tests (`test_delivery.py`, `test_owngoal.py`), and validates `.github/workflows/*.yml` with a SHA-256-verified `actionlint` binary. When a push or pull request edits only `README.md` or `doc/**.md` (excluding `doc/*/version-history.md`), `Changes` runs `go run ./tools/checkdocs` directly and skips the native platform matrix. Any code, script, workflow, dependency, or `version-history.md` change — as well as manual dispatches, tag builds, or unavailable diff bases — schedules the full platform matrix.
- **`Test` matrix**: Executes on `ubuntu-latest`, `windows-latest`, and `macos-latest`, running `gofmt -l .`, `go mod tidy -diff`, `go mod verify`, `go vet ./...`, `ci.py test ./...`, `ci.py test -race ./...`, `CGO_ENABLED=0 ... ci.py test ./...` (failing empty test suites even if `go test` exits zero), `go run ./tools/checkdocs`, and headless `go list -deps ./...` filtering.
- **`Result` job**: Verifies that every expected job matched its classified outcome (`success` when enabled, `skipped` when omitted) and records `Full verification passed.` only when the full matrix ran and succeeded.

### Verified Annotated-Tag Source Releases

`Release` (`.github/workflows/release.yml`, `.github/scripts/release.py`) publishes verified source releases for Go module consumers without uploading prebuilt binaries:

- **Dry-run preview**: Triggering `Release` via `workflow_dispatch` — or opening a pull request touching `.github/workflows/release.yml` or `.github/scripts/**` — runs `preflight`, calls the full `ci.yml` matrix (`verify`), and uploads a `release-preview` artifact (`preview.md`) containing the rendered bilingual release notes and versioned `go get` install block without touching GitHub Releases or production secrets.
- **Annotated-tag publication**: Only pushing an annotated `vX.Y.Z` tag runs `publish`. Push the commit to `main` first, wait for the full `main` push `CI` run to complete (`Full verification`), and then push the annotated tag.
- **Non-destructive preflight and publication audit**: `release.py` verifies that the tag is an annotated Git tag object pointing to the exact `main` commit certified by a full push `CI` run (pull request or docs-only runs never qualify), extracts matching non-empty `## vX.Y.Z` sections from both `doc/en-us/version-history.md` and `doc/zh-cn/version-history.md`, enforces monotonic stable SemVer advancement, stages or resumes only a matching draft, refuses to overwrite any public release or conflicting draft, promotes the draft atomically, and audits `releases/latest`.

### Runner Selection and Role Isolation

GitHub-hosted runners are the default. For trusted `main` events (never pull requests), repository variables `MYGO_MACOS_ARM64_RUNNER`, `MYGO_MACOS_X64_RUNNER`, and `MYGO_LINUX_ARM64_RUNNER` (plus `MYGO_MACOS_RELEASE_RUNNER` in shared delivery scripts) can select `github` or `self-hosted`:

- When `self-hosted` is requested, `ci.py` queries online idle runner capacity using a read-only `MYGO_RUNNER_READ_TOKEN` and enforces strict single-role label isolation: a worker must carry `self-hosted`, OS, architecture, and **exactly one** role label among `mygo-native` (CI testing), `mygo-release` (release signing), or `mygo-apple-lab` (isolated Linux ARM64 lab). Any worker carrying multiple role labels is rejected.
- Before dispatch, `MYGO_RUNNER_FALLBACK=github` (default) falls back to the matching GitHub-hosted runner when no eligible idle worker is available; setting `MYGO_RUNNER_FALLBACK=stop` fails the routing step instead. Once dispatched, GitHub queues the job on the selected route (cancel and rerun if a machine goes offline mid-queue).
- Self-hosted workers must be ephemeral, access-controlled before registration, and restricted to trusted workflows so untrusted pull requests always remain on GitHub-hosted runners.

### Native macOS Checks vs. Linux-Hosted Darwin Verification

Native macOS verification and Linux-hosted Darwin verification serve distinct, complementary roles:

- **Native macOS CI (`macos-latest` in `ci.yml`)**: Compiles and executes the live test suite (`go test`, `-race`, and `CGO_ENABLED=0`) on macOS hardware against real Darwin kernel interfaces (`LOCAL_PEERCRED` `xucred`, `sysctl kern.maxfilesperproc`, `os.OpenRoot`, symlinked `/var -> private/var` ancestor chains, and Mach-O checks). Native macOS CI remains separate and is required before any release tag is published.
- **SDK-free Linux-hosted Darwin verification (`.github/workflows/macos-under-linux.yml`, `.github/scripts/owngoal.py`)**: Cross-compiles all packages on Linux with `GOOS=darwin CGO_ENABLED=0` for both `arm64` and `amd64` (`go build -mod=readonly ./...`), links `./fsutil` Darwin test binaries (`go test -c -mod=readonly ./fsutil`), and validates Mach-O headers and requested architectures (`arm64` and `x86_64`) using [owngoal-dev/xcodebuild-linux-action-arm64](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases).
- **Automatic latest-stable verifier resolution**: On every run, `owngoal.py` queries upstream GitHub Releases and selects the highest published stable `vX.Y.Z` tag across patch, minor, and major versions — excluding drafts, pre-releases/previews, unpublished entries, and `toolchain-*` releases — fetches that exact tag into a temporary `.github/owngoal` checkout (cleaned up at job teardown), and logs the resolved tag and commit SHA to the job summary.
- **Execution modes and boundaries**:
  - **One-off hosted runs (`target=hosted-arm64` or `hosted-x64`)**: Can be dispatched manually on `main` even when `MYGO_MACOS_UNDER_LINUX` is `off`, running on GitHub-hosted `ubuntu-24.04-arm` or `ubuntu-24.04`. Hosted runs use no Apple SDK, no CGO or native macOS frameworks, no guest OS, and no signing keys, never upload release artifacts, and validate Darwin compilation, test-binary linking, and Mach-O structure rather than live Darwin syscalls.
  - **Configured lab route (`target=configured`)**: Controlled by `MYGO_MACOS_UNDER_LINUX` (`off` by default; `manual` enables manual dispatch; `shadow` also runs alongside `main` pushes). Optional headless guest execution runs **only** on a separately authorized, disposable self-hosted Linux `aarch64` worker labeled `mygo-apple-lab` with `MYGO_APPLE_LAB_APPROVED=true`. Under the default `adapter` driver it invokes `/opt/mygo-lab/bin/macos-under-linux --source ... --output ... --commit ...`; under `MYGO_APPLE_LAB_DRIVER=idroid` (`.github/scripts/idroid-smoke.sh`) it verifies the `run-xcodebuild-linux.sh` SHA-256 digest captured at checkout, acquires an exclusive guest lock on `/opt/mygo-lab/guest/root` and `/opt/mygo-lab/guest/build-ikernel/ikernel`, and requires `TestReadRegularFileLimited` to pass. Operators must verify applicable Apple authorization before provisioning any guest worker and discard the worker after the job completes.
