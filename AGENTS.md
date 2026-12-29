# AGENTS.md

Operating guide for agents working on **MyGo-Helper** (`github.com/YuanZhe-99/MyGo-Helper`). This file holds **only** rules about how to work in this repository. Everything describing what the module *is* or *does* belongs in `doc/en-us/` — see [Where to read what](#where-to-read-what).

## Project Positioning & Working Scope

**MyGo-Helper** is a headless, domain-neutral Go library providing hardened filesystem operations, kernel-verified local socket authorization, dual-signature release bundle verification, transactional privileged service installation and self-update, Linux credential sealing, desktop session-agent validation, and verified identity store handoff on Windows, macOS, Linux, and Android.

Treat the user's message as the modification request: plan, implement, verify, and report.

## Required Workflow

1. **Treat the user's message as the modification request.**
2. **Before any edit, run pre-flight checks — every time, not only for releases:**
   - `git fetch` every remote (`origin` and `github`) and check whether the local branch is behind or diverged. Resolve any divergence before starting.
   - Check the current stable Go release, upstream module dependencies (`GOWORK=off go list -m -u all`), and the latest upstream MyGo tag where relevant. Repeat pre-flight checks right before a release commit.
3. **Read in order** per [Reading Order & Documentation Navigation](#reading-order--documentation-navigation). Plan nontrivial multi-step work in `PLAN.md` and remove finished items as they land.
4. **Keep changes scoped.** Preserve unrelated work in the tree. When fixing a bug, add a failing regression test first.
5. **Update documentation in the same changeset** per [Documentation Authoring Standards & Long-Term Maintenance Rules](#documentation-authoring-standards--long-term-maintenance-rules).
6. **Verify** the narrow case first, then run the full gate per [Build, Test & Verification Gates](#build-test--verification-gates).
7. **Report briefly, in English and Chinese:** what changed, concrete verification evidence, any verification gaps (such as host OS or CGO constraints), checked versions, and configured remotes masked per [Security, Privacy & Sensitive Information Handling](#security-privacy--sensitive-information-handling).
8. **Never release, tag, or push without explicit confirmation.** The user decides when to commit a release, tag, and push.

## Reading Order & Documentation Navigation

When you need to understand code, read in this order and stop as soon as you have what you need:

1. **`doc/en-us/`** — start here, always: `doc/en-us/README.md` for the documentation map, `architecture.md` for module boundaries and cross-cutting invariants, `functions/INDEX.md` to locate the right package and exported entry points, and the relevant guide or reference pages (`user-guide.md`, `platform-notes.md`, `development.md`).
2. **Comments in the source** — the Function Explanation Layer on each type, function, and method declaration.
3. **The implementation** — verify exact behavior in source when docs and comments are insufficient or before modifying a contract.

Where docs and code disagree on something you are about to change, verify against the code and update the docs in the same changeset. Follow `.agents/skills/mygo-maintenance` when working on MyGo conventions or consumer integrations.

### Where to read what

| Question | Read |
|---|---|
| Active multi-step implementation plan (only while a plan is open) | `PLAN.md` |
| Documentation map and pinned dependency versions | `doc/en-us/README.md` |
| Practical Go integration patterns, `signcli` workflows, service retirement, troubleshooting | `doc/en-us/user-guide.md` |
| Security boundaries, bundle verification, transactional updates, IPC & session identity | `doc/en-us/architecture.md` |
| Package-by-package directory of responsibilities and exported entry declarations | `doc/en-us/functions/INDEX.md` |
| Per-platform OS mechanisms, verification coverage, and limitations (Windows, macOS, Linux, Android) | `doc/en-us/platform-notes.md` |
| Build prerequisites, verification commands, disposable-root tests, joint development, CI & releases | `doc/en-us/development.md` |
| Direct Go dependencies, cryptographic primitives, and license attributions | `doc/en-us/third-party.md`, `THIRD_PARTY_NOTICES.md` |
| Structural mirror rules and English–Chinese glossary | `doc/en-us/translation-guide.md` |
| Release changelog and historical dependency pins | `doc/en-us/version-history.md` |

## Documentation Authoring Standards & Long-Term Maintenance Rules

**Docs are a primary artifact. Update them in the same changeset as code, and never let them drift.** Put library architecture, platform mechanics, and usage explanations in `doc/`, never in `AGENTS.md`. Follow all 12 long-term maintenance rules:

1. **Distinct document roles**:
   - **Root `README.md`**: Authoritative public module home page for users and external Go developers — positioning and design goals, supported platforms table, package map and core capabilities, `go get` with current published tag and compatibility boundaries, minimal runnable Go and `signcli` examples, platform/security boundaries, standalone verification commands, bilingual doc navigation, and MIT / third-party attributions. Never paste release notes, bilingual status blurbs, or dated changelog entries into `README.md`.
   - **`doc/*/user-guide.md`**: Task-oriented developer integration guide covering `fsutil`, `signcli` & `bundlesig`, `localipc`, `service` (installation, self-update, and two-step / event-coalesced absence confirmation), `sealedkey`, `sessionagent`, `storemove`, and refusal troubleshooting, with code snippets verified against current exported Go signatures.
   - **Topic and concept docs (`architecture.md`, `platform-notes.md`, `third-party.md`)**: Timeless, authoritative specifications of current design, OS mechanisms, and license boundaries.
   - **Contributor, CI, and translation docs (`development.md`, `translation-guide.md`)**: Build/test gates, joint module workflow, CI/runner/Darwin-verification/release operations, and bilingual mirror conventions.
   - **`doc/*/version-history.md`**: Chronological release notes and verified toolchain/dependency versions for tagged releases only.
2. **Audience and tone**: Write clear, concise, objective open-source documentation for general evaluators and external Go developers — never maintainer progress reports, work summaries, status banners, debug diaries, QA transcripts, experiment logs, AI transcripts, or references to a specific developer machine.
3. **Platform neutrality, domain neutrality, and source-verified accuracy**:
   - Document Windows, macOS, Linux, and Android objectively according to each package's scope. Never describe one OS as the "primary development platform" or dismiss other supported targets as "experimental backends"; state concrete OS mechanisms, verification scope (including native macOS runners vs. SDK-free Linux-hosted Darwin checks), and real limitations honestly, verified directly against source and workflow definitions.
   - **Strict domain neutrality (`guard`)**: `guard/TestNoDomainLeak` scans every tracked and untracked file path and UTF-8 file in the repository (including `README.md`, `AGENTS.md`, and `doc/**`) and fails if downstream product, application, or domain-specific brand names appear. Keep all prose, identifiers, and code examples strictly generic and domain-neutral.
4. **No patch accumulation, inline changelogs, or internal plan IDs**:
   - Never prepend or append raw commit notes, patch blurbs, or temporary addenda to the top or bottom of a file.
   - Never narrate historical version progression (`"In v0.1.0..."`, `"Since v0.1.2..."`, `"Previously..."`) inside `README.md`, `user-guide.md`, or concept/developer docs; historical progression belongs exclusively in `doc/*/version-history.md`.
   - Active multi-step plans live **only** in `PLAN.md` — never in `doc/` or `README.md`, and public docs must never cite `PLAN.md` section or milestone IDs. Remove items from `PLAN.md` as soon as they land, promote durable contracts into `doc/`, and delete `PLAN.md` when the plan finishes.
5. **`doc/*/functions/INDEX.md` single-package-single-row rule**: Maintain strictly **one table row per repository package** (`bundlesig`, `fsutil`, `guard`, `localipc`, `sealedkey`, `service`, `sessionagent`, `signcli`, `storemove`, `tools/checkdocs`), reconciled against actual source directories and exported declarations. Never add multi-package rows, unexported patch notes, or commit-scoped rows; merge new exported symbols into their owning package's row.
6. **Complete bilingual mirroring and terminology consistency**: Every language directory under `doc/` (`en-us` and `zh-cn`) must mirror the others file-for-file with identical relative paths, identical heading counts and level sequences, identical table row counts, and byte-identical fenced code blocks. `doc/en-us/` is authoritative; write natural, idiomatic Simplified Chinese technical prose in `doc/zh-cn/` in the same changeset aligned with `doc/*/translation-guide.md` and shared MyGo-series terminology, updating the glossary whenever new recurring terms are introduced.
7. **Link, heading anchor, and comment-reference compatibility**: Keep all relative Markdown links and `#anchor` fragments valid across `README.md`, `AGENTS.md`, `doc/en-us/**`, `doc/zh-cn/**` (pointing to `doc/zh-cn/` files and matching Chinese heading anchors), and source comments. Preserve anchors referenced by sibling docs, `version-history.md`, or downstream modules, or update all incoming references in the same commit.
8. **Mandatory same-commit code-and-doc synchronization**: Any change to package behavior, exported APIs, CLI flags, wire/file formats, platform support, pinned dependencies, or build/CI/release workflows must update the affected docs and `functions/INDEX.md` row in the **same commit**.
9. **Mandatory navigation synchronization**: Whenever adding, merging, renaming, or reorganizing topic documents, update both `doc/{en-us,zh-cn}/README.md` and the [Where to read what](#where-to-read-what) table in `AGENTS.md` in the same commit.
10. **Read full target sections before editing**: Always read the complete target section in `doc/en-us/` and `doc/zh-cn/` before editing, and weave updates seamlessly into the existing logical structure rather than tacking notes onto section boundaries.
11. **Mandatory documentation quality gates**: `go run ./tools/checkdocs`, `go test ./guard/...`, and relative link/anchor verification are mandatory gates for every documentation edit. Never weaken, skip, or bypass `tools/checkdocs` or `guard`.
12. **No version bumps or tags for docs-only commits**: Documentation-only commits never bump module versions, never add fake untagged release headings to `version-history.md`, never create Git tags, and never trigger formal releases.

## Code & Comment Conventions

**Function Explanation Layer.** Write a godoc-style purpose sentence on every type, function, and method (`"Read loads dir's bundle…"`). For nontrivial declarations, add concise structured lines where relevant:

- `Inputs:` important parameters and preconditions
- `Returns:` what the caller receives and notable error conditions
- `Side effects:` filesystem, OS ACL, socket, process, or service-manager effects
- `Notes:` security invariants, concurrency assumptions, or platform edge cases

Keep declaration comments current in the same changeset as code changes: they are the second layer of the reading order.

## Architecture Constraints & Critical Behavior Contract

Do not change any of these invariants without explicit confirmation from the user:

- **Caller-owned trust anchors and identifiers.** Callers own their service names, labels, socket paths, privileged operations, allowlisted file names, trust anchors (Ed25519 and optional ML-DSA-65 public keys), package signature domains, and wire protocols. Never populate service identifiers, install paths, or trust anchors from untrusted IPC input, and never embed application-specific names or policies in this repository.
- **Default-deny authorization and fail-closed verification.** Deny unknown callers and unknown actions (`localipc.ScopeTable.Allows`). Reject restricted, AppContainer, low-integrity (`< IntegrityMedium`), or PID-reused Windows peer tokens. Group grants (`Write`, `Read`) never escalate to `Owner`. Malformed keys, unreadable manifests, disallowed filenames, symlinks/reparse points, mismatched executable headers, or a missing second signature when a post-quantum key is configured always fail closed. Development installs accept unsigned files only when both the build and the installer explicitly permit them and no signature marker is present.
- **Zero GUI or application imports.** Never import a GUI toolkit, windowing library, or downstream application package (CI enforces that `go list -deps ./...` excludes `github.com/egoist/mygo`, `glfw`, `go-gl/`, and `fyne.io`, and `guard` enforces zero domain leakage).
- **Protected paths, transactional replacement, and safe retirement.** Operate on potentially untrusted directories through `os.OpenRoot` and symlink/reparse-safe helpers so verified bytes are never reopened by path (closing TOCTOU windows). Stage all outputs before renaming binaries and roll back earlier renames in reverse order on failure. A missing or unreadable application path alone never authorizes data removal; automatic retirement (`Spec.SelfDisable` / `WatchAppGone` / `WatchAppGoneOnChange`) is opt-in, coalesces directory-change bursts without shortening the confirmation window, and always requires two consecutive minute-spaced confirmations of genuine local absence.
- **Verified session and store handoff.** Validate active console seats and bounded payloads before dispatching to a desktop session agent (`sessionagent`). Verify matching engine builds, unlocked source persistence, and `"os-store"` destination persistence before transferring an identity store, and re-verify `DeviceID` and durable persistence on the destination before parking the source (`storemove`). Stream Linux sealed credentials exclusively over private pipes via `/usr/bin/systemd-creds` and clear transient secret buffers (`sealedkey`, `signcli`).
- **MIT license boundary.** MyGo-Helper is licensed under **MIT** (`LICENSE`). Record all third-party attributions in `THIRD_PARTY_NOTICES.md` and `doc/*/third-party.md`, and preserve license compatibility across all dependencies.

## Shared Modules & Cross-Repository Collaboration

- Expose only clean public import paths for consumers; never require consumers to copy internal helpers.
- When developing jointly with a downstream host application, use an external untracked `go.work` file outside the git repositories (never commit `go.work` or a local `replace` directive in `go.mod`, and never modify the Go module cache). Land, document, and verify the domain-neutral primitive in `MyGo-Helper` with `GOWORK=off` first.
- Follow `.agents/skills/mygo-maintenance` when maintaining MyGo-based consumer integrations. Downstream applications with localization catalogs also run `go tool mygo i18n check -generated`, inspect UI output, and verify native behavior on relevant targets.

## Upstream Dependencies & Version Management

Check the latest stable Go toolchain release and upstream module dependencies (`GOWORK=off go list -m -u all`) before feature or release work:

1. Keep the dependency graph minimal and strictly BSD/MIT-compatible (`github.com/cloudflare/circl`, `golang.org/x/sys`, `golang.org/x/mod`), without introducing GUI, windowing, or application packages.
2. Run dependency updates with `GOWORK=off` (`go get <module>@vX.Y.Z && go mod tidy`) and verify `go mod tidy -diff` is clean.
3. Whenever `go.mod` versions move, update the pinned version tables in `doc/{en-us,zh-cn}/README.md` and `doc/{en-us,zh-cn}/third-party.md` as well as the version headers in `THIRD_PARTY_NOTICES.md` in the same commit, and record checked versions in `doc/{en-us,zh-cn}/version-history.md` at release time.

## Security, Privacy & Sensitive Information Handling

- **Masking rule:** Always write the private `origin` address literally as `<local_gitea_address>` in tracked files, commit messages, and reports. Never write private hostnames, IP addresses, or ports anywhere in the repository.
- **Dynamic workspace paths:** Determine the repository path dynamically from the active workspace; never hardcode machine-specific absolute paths in committed files.
- **Never commit:** private keys, signing seeds, credentials, user data, machine-specific absolute paths, `.dev/`, `.mygo/`, `build/`, `dist/`, `go.work`, or fetched verifier/tooling checkouts (such as `.github/owngoal`).

## Build, Test & Verification Gates

During edits, use cacheable package tests such as `go test ./fsutil` and include affected
callers. Preserve build, module and test caches by default. Limit `-count=1` to focused
reproductions, never routine `./...` runs. Use `t.TempDir()` for scratch files.
Required verification, CI and release checks remain unchanged.

Run from the repository root (with `GOWORK=off` when an external workspace file exists above the repository):

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

- When the host toolchain lacks CGO support for `-race` (for example on Windows without a C compiler), run `go test -race ./...` on a supported CGO target (such as Linux or macOS with CGO enabled) and state clearly in the report what ran locally and what could not run on the current host.
- Confirm `go list -deps ./...` introduces no GUI or windowing dependencies (`github.com/egoist/mygo`, `glfw`, `go-gl/`, `fyne.io`), run `go mod tidy -diff` whenever `go.mod` or `go.sum` changes, and run `python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'` whenever `.github/workflows/` or `.github/scripts/` changes.
- Add a failing regression test before fixing any bug; verify the narrow test case first, then run the full gate.
- Never install persistent privileged services on the developer host during automated tests; use disposable temporary roots and isolated namespaces.
- **Never claim "verified" without executing the command;** report concrete outputs and any platform gaps.

## CI, Release & Versioning Workflow

Consumers pin `github.com/YuanZhe-99/MyGo-Helper` by Semantic Versioning git tags (`vX.Y.Z`):

- **Patch (`0.0.1`)** for bug fixes and internal hardening without breaking public APIs.
- **Minor (`0.1.0` while on `0.x`, or `0.X.0` feature additions)** for new packages, exported capabilities, or confirmed contract changes.
- **Documentation-only changes** do not bump the version or create a tag.

Never create a tag or push without explicit user confirmation. Once confirmed:

1. Re-run `git fetch` (`origin` and `github`), check upstream Go and module dependencies, and run the full [Build, Test & Verification Gates](#build-test--verification-gates) with `GOWORK=off`.
2. Commit changes, including the new `doc/en-us/version-history.md` entry and its `doc/zh-cn/version-history.md` mirror (and `THIRD_PARTY_NOTICES.md` if dependencies changed).
3. Push **the commit to `main` first** to both `origin` and `github`, and wait for the full `main` push `CI` run (`Full verification`) to pass (required by `.github/scripts/release.py` before tag publication).
4. Create an annotated git tag `vX.Y.Z` (`git tag -a vX.Y.Z ...`), push the tag to both `origin` and `github`, and verify the `Release` workflow passes before updating downstream consumers.

## Git, Remotes & Commit Conventions

- `origin` → `<local_gitea_address>` (private Gitea)
- `github` → `git@github.com:YuanZhe-99/MyGo-Helper.git`

- **Push & tag confirmation:** Never push, tag, release, or force-push without explicit confirmation from the user.
- **Agent co-author attribution:** An agent that made a real, material contribution to a commit may add its own accurate `Co-authored-by:` trailer. Attribution is strictly per commit: do not add an agent merely because it reviewed, observed, or continued another agent's work, and never copy a trailer automatically from an earlier commit. Use the agent's actual documented identity — never invent a provider, model, name, or email.
- **Licensing:** MyGo-Helper is licensed under **MIT** (`LICENSE`), with third-party BSD-3-Clause and MIT attributions recorded in `THIRD_PARTY_NOTICES.md` and `doc/*/third-party.md`. Never copy code from repositories with incompatible licenses.
