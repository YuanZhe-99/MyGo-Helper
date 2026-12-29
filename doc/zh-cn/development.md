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

## 持续集成与发布验证

Dependabot 每周检查 GitHub Actions 和 Go 模块。

`CI` 检查拉取请求、推送到 `main` 的提交和手动运行。`Result` 按变更分类检查各任务的结果。普通文档改动可跳过平台任务。基准不明、修改版本历史或手动检查时运行完整矩阵。`GOWORK=off` 隔离当前模块。CI 执行 `python3 -B -m unittest discover -s .github/scripts`，并使用经过摘要校验的 actionlint 检查工作流语法。

手动运行 `Release` 可预览发布结果，无需正式签名密钥，也不会公开版本。修改交付脚本的拉取请求同样会生成预览。仅推送附注标签 `vX.Y.Z` 才能发布。先推送提交，等待 `main` 的完整 CI 通过，再推送标签。预检核对同一提交、版本号和两种语言的版本历史。发布时检查远端草稿和公开后的文件，不覆盖有冲突的草稿或已公开版本。可在 `release-preview` 产物中查看双语页面。

标签工作流调用 `ci.yml` 执行模块测试矩阵，并创建包含指定版本 `go get` 命令的源码发布页。

### 运行器选择

默认使用 GitHub 托管运行器。`MYGO_MACOS_ARM64_RUNNER`、`MYGO_MACOS_X64_RUNNER` 和 `MYGO_LINUX_ARM64_RUNNER` 可为已有目标选择 `github` 或 `self-hosted`。有签名需求时，`MYGO_MACOS_RELEASE_RUNNER` 单独选择发布用 Mac。自建机清单查询需要只读的 `MYGO_RUNNER_READ_TOKEN`。派发前若找不到符合条件的空闲主机，默认的 `MYGO_RUNNER_FALLBACK=github` 会选择同平台托管机。设为 `stop` 则停止。任务派发后由 GitHub 排队，主机中途离线时需要取消并重跑。

自建机应使用隔离的一次性环境，仅对受信任的工作流开放。在系统、架构及 `self-hosted` 标签外，测试机使用 `mygo-native`，签名机使用 `mygo-release`，独立的 Linux ARM64 实验任务使用 `mygo-apple-lab`。仅靠标签无法限制访问。注册前需配置访问控制，来自外部的拉取请求继续使用托管环境。

在 `main` 手动运行 **macOS under Linux** 时，选择 `hosted-arm64` 或 `hosted-x64` 即可在 GitHub 托管机器上检查一次，无需开启常驻实验。工作流使用 `CGO_ENABLED=0` 交叉编译 Darwin ARM64 / x86_64，链接 `./fsutil`，再用固定版本的 [owngoal 验证器](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/tree/v1.3.0/actions/verify) 核对 Mach-O 架构。编译用时见任务摘要，环境准备和验证用时见对应步骤。该路径不使用 Apple SDK、客体系统或签名密钥，也不上传发布文件。

`configured` 遵循 `MYGO_MACOS_UNDER_LINUX`。默认 `off` 关闭这条路径，`manual` 允许手动运行，`shadow` 还会随 `main` 推送并行运行。只有另行授权的独立一次性 Linux ARM64 运行器设置 `MYGO_APPLE_LAB_APPROVED=true` 后才可启动客体。默认的 `adapter` 驱动向 `/opt/mygo-lab/bin/macos-under-linux` 传入 `--source`、`--output` 和 `--commit`。使用 `MYGO_APPLE_LAB_DRIVER=idroid` 时，将 v1.3.0 启动脚本置于 `/opt/mygo-lab/bin/run-xcodebuild-linux.sh`，并预置隔离的 `/opt/mygo-lab/guest/root` 和配套的 `/opt/mygo-lab/guest/build-ikernel/ikernel`。脚本校验启动文件摘要，独占客体，并要求 `TestReadRegularFileLimited` 实际通过。部署前须核实适用的 Apple 授权，任务结束后销毁运行器。原生 macOS 检查和发布签名保持独立。
