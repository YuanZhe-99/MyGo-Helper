# Translation Guide

`doc/en-us/` is the authoritative English documentation set for `MyGo-Helper`, and `doc/zh-cn/` is its complete Simplified Chinese structural mirror.

## Structural Mirror Rules

Every commit that adds, removes, or edits documentation under `doc/` must keep `doc/en-us/` and `doc/zh-cn/` synchronized and pass `go run ./tools/checkdocs`:

1. **File-for-file parity**: Every `.md` file path under `doc/en-us/` must exist at the identical relative path under `doc/zh-cn/`, with no missing or extra Markdown files.
2. **Matching heading hierarchy**: Heading counts and levels (`#`, `##`, `###`, …) outside fenced code blocks must match in exact sequence.
3. **Matching table row counts**: Every Markdown table (lines beginning with `|`) must contain the exact same number of rows in both languages.
4. **Byte-identical fenced code blocks**: Every fenced code block (` ``` `) — including shell commands, Go snippets, flags, comments inside code blocks, and blank lines — must be byte-for-byte identical to `doc/en-us/`.

## Writing Style and Host Catalogs

- **Idiomatic technical Chinese**: Write natural, clear Simplified Chinese engineering prose in `doc/zh-cn/` rather than word-for-word literal translations. Keep package names, exported Go identifiers, CLI subcommands, flags, environment variable names, and error literals in inline code spans verbatim.
- **Domain neutrality**: Just like `doc/en-us/`, translated pages are scanned by `guard/TestNoDomainLeak` and must never mention downstream application or product brand names.
- **Host UI localization**: `MyGo-Helper` itself is headless and emits no end-user UI strings; host applications supply localized user-facing copy and verify their own ARB catalogs (for example across `en`, `zh-Hans`, `zh-Hant`, and `ja`) with `go tool mygo i18n check -generated`.

## Glossary

| English | Simplified Chinese |
|---|---|
| Host (application) | 宿主（应用） |
| Privileged helper / service | 特权辅助服务 / 特权服务 |
| Trust anchor | 信任锚 |
| Grant | 授权 |
| Scope (`Denied`, `Read`, `Write`, `Owner`) | 权限范围（`Denied`、`Read`、`Write`、`Owner`） |
| Peer credentials | 对端凭据 |
| Mandatory Integrity Level | 强制完整性级别 |
| Protected Explicit DACL | 受保护的显式自主访问控制列表（DACL） |
| Reparse point / NTFS junction | 重解析点 / NTFS 目录联接点 |
| Release bundle | 发布包 |
| Manifest (`bundle.json`) | 清单（`bundle.json`） |
| Post-quantum signature (ML-DSA-65) | 后量子签名（ML-DSA-65） |
| Transactional replacement | 事务替换 |
| Rollback | 回滚 |
| Automatic retirement | 自动停用 |
| Sealed credential (`systemd-creds`) | 封装凭据（`systemd-creds`） |
| Session agent | 会话代理 |
| Active console seat | 活动控制台席位 |
| Identity handoff / store migration | 身份交接 / 存储迁移 |
| Park (source store) | 驻车（源存储） |
