# Maintaining MyGo-Helper

## Reading order

Read `doc/en-us/README.md`, `architecture.md`, `functions/INDEX.md` and the relevant concept pages first. Then read declaration comments and verify behavior in source. Follow `.agents/skills/mygo-maintenance` for MyGo changes.

## Workflow

Fetch all remotes and check for divergence before editing. Check the stable Go release and the latest upstream MyGo tag. Plan nontrivial work in `PLAN.md` and remove finished items. Preserve unrelated work. Add a failing regression test before a fix. Verify the narrow case, then the full gate. Report evidence, gaps, versions and masked remotes in English and Chinese. Never release, tag or push without explicit confirmation.

## Function Explanation Layer

Write a purpose sentence on every type, function and method. For nontrivial declarations add concise `Inputs:`, `Returns:`, `Side effects:` and `Notes:` lines where relevant. Keep comments current. Document changes in the same changeset, including the function index. Mirror `doc/en-us` in `doc/zh-cn` with matching files, heading levels, table rows and fenced code. Update the translation glossary for new terms.

## Behavior contract

Callers own their service identifiers, privileged operations, trust anchors and protocol. Deny unknown callers and actions. Do not import a GUI, windowing library or application code. Use only public import paths for consumers. Obtain confirmation before changing a behavior contract. License is MIT. Record upstream notices and preserve license boundaries.

## Verification

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

Use a supported CGO target for race checks. Applications with catalogs also run `go tool mygo i18n check -generated`. Inspect UI output and verify native behavior on relevant targets. State what was actually run.

## Remotes and privacy

`origin` is `<local_gitea_address>` and `github` is `git@github.com:YuanZhe-99/MyGo-Helper.git`. Only use that placeholder for private addresses. Never write private hosts, ports, credentials, keys, user data, machine paths or fetched binaries into tracked files or commit messages.
