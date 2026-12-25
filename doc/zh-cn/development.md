# 开发指南

本指南介绍如何构建、测试与维护 `github.com/YuanZhe-99/MyGo-Helper`，以及如何与下游宿主应用进行联合开发。

## 前置条件

- **Go 1.27.5** 或更高版本（与 `go.mod` 保持一致）。
- **CGO 编译工具链**（可选，仅运行 `go test -race ./...` 时需要）：Linux/macOS 上的 GCC 或 Clang，或 Windows 上的 MinGW-w64/Clang 工具链。所有包均支持在 `CGO_ENABLED=0` 下纯 Go 编译与测试。
- **纯净模块模式**：若上级目录存在外部 `go.work` 文件，执行独立验证和打标签发布前请设置 `GOWORK=off`。

## 验证门禁

在仓库根目录执行完整门禁命令：

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go list -deps ./...
```

各项检查的作用：
- `gofmt -l .` 与 `go vet ./...`：检查源码格式与各构建标签下的静态分析问题。
- `go test ./...` 与 `go test -race ./...`：运行 `bundlesig`、`fsutil`、`guard`、`localipc`、`sealedkey`、`service`、`sessionagent`、`signcli` 与 `storemove` 的单元测试与并发竞态测试（其中 `guard/TestNoDomainLeak` 会扫描全仓路径与 UTF-8 文本，确保领域中立）。
- `CGO_ENABLED=0 go test ./...`：验证纯 Go 可移植性，确保不引入隐式 CGO 依赖。
- `go run ./tools/checkdocs`：核验 `doc/zh-cn/` 与 `doc/en-us/` 文件一一对应，且标题层级、表格行数与围栏代码块逐字节一致。
- `go list -deps ./...`：确认依赖图精简且无图形界面依赖（一旦传递依赖中出现 `github.com/egoist/mygo`、`glfw`、`go-gl/` 或 `fyne.io`，CI 将直接失败）。

修改 `go.mod` 或 `go.sum` 时，还须确认 `go mod tidy -diff` 无差异输出；若直接依赖版本发生变化，须在同一提交中同步更新 `THIRD_PARTY_NOTICES.md` 与 `doc/*/third-party.md`。

## 测试规范

- **严禁改动宿主机系统服务**：特权服务、系统单元与凭据相关测试必须在 `t.TempDir()` 临时根目录（或 Linux 下的隔离挂载命名空间）内运行，绝不能向宿主机的 `/etc/systemd`、`/Library/LaunchDaemons` 或 Windows 服务控制管理器注册或修改真实服务。
- **测试路径拒绝逻辑时先规范化测试临时根目录**：部分操作系统（如 macOS 的 `/var -> private/var`）在系统临时目录路径中包含系统级符号链接。构造期望通过校验的本地普通路径夹具时，应先解析测试夹具自身的根目录别名，同时保持生产代码路径检查（`service.UpdateSource`、`fsutil.VerifyAdminOnlyPath`）对不受信任链接的严格拦截。
- **修复缺陷先补回归测试**：修改实现代码前，先编写能够复现故障或边界漏洞的表驱动测试或专项回归测试，重点覆盖安全不变量、回滚保证、畸形输入与跨平台凭据核验。

## 与宿主应用联合开发

当需要与下游宿主模块协同开发新能力或修复问题时：

1. 在各 Git 仓库目录之外使用不纳入版本控制的外部 `go.work` 文件（切勿提交 `go.work` 或 `go.mod` 中的本地 `replace` 指令，也不要手动修改 Go 模块缓存）。
2. 先在 `MyGo-Helper` 中以 `GOWORK=off` 独立完成领域中立原语的实现、双语文档更新与完整验证门禁（确认 `go test ./guard/...` 通过，未混入任何特定应用词汇）。
3. 获得明确发布确认后，在双远端提交并推送代码与 `vX.Y.Z` 标签，待 Linux、Windows、macOS CI 全部通过后，再在下游应用仓库执行 `GOWORK=off go get github.com/YuanZhe-99/MyGo-Helper@vX.Y.Z && go mod tidy` 升级版本。
