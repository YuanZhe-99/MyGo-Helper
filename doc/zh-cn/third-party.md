# 第三方依赖

`MyGo-Helper` 采用 [MIT 许可证](../../LICENSE) 发布，维护精简且严格无界面的依赖图，不引入任何 GUI 或窗口库。完整的第三方许可证全文与版权声明载于 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)。

## 直接模块依赖

| 模块 | 固定版本 | 许可证 | 在 `MyGo-Helper` 中的用途 |
|---|---|---|---|
| `github.com/cloudflare/circl` | `v1.6.5` | BSD-3-Clause | 为 `bundlesig` 与 `signcli` 提供确定性后量子 FIPS 204 ML-DSA-65（`sign/mldsa/mldsa65`）密钥生成、发布包签名与验签 |
| `golang.org/x/sys` | `v0.51.0` | BSD-3-Clause | 为 `fsutil`、`localipc` 与 `service` 提供内核套接字凭据（`SO_PEERCRED`、`SO_PEERGROUPS`、`LOCAL_PEERCRED`、`SIO_AF_UNIX_GETPEERPID`）、Win32 安全描述符、DACL、进程令牌与 Windows 服务控制管理器接口 |
| `golang.org/x/mod` | `v0.44.0` | BSD-3-Clause | 为 `service.CheckVersion` 与 `service.Spec.Replace` 提供严格的语义化版本号校验与比较（`golang.org/x/mod/semver`） |

## 标准库与工具署名

- **Go 标准库**（`go 1.27.5`，BSD-3-Clause）— 提供 `crypto/ed25519`、`crypto/sha256`、`os.Root`、`debug/elf`、`debug/pe`、`debug/macho` 及跨平台运行时原语。
- **MyGo 维护技能规范**（`.agents/skills/mygo-maintenance`，MIT 许可证）— 为下游 MyGo 应用集成提供维护准则参考；本模块的任何 Go 包均不导入 `github.com/egoist/mygo`。

## 许可证边界

所有直接与传递 Go 依赖均采用与 `MyGo-Helper` MIT 许可证兼容的宽松 BSD-3-Clause 许可证。每当 `go.mod` 中的依赖版本升级时，必须在同一提交中同步更新 [README.md](README.md) 与本文档中的版本表（含 `doc/en-us/` 对应文件）以及 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) 中的版本署名标题。
