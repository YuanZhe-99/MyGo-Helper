# 开发指南

本指南介绍如何构建、测试与维护 `github.com/YuanZhe-99/MyGo-Helper`，如何与下游宿主应用进行联合开发，以及统一模块 CI、Linux 宿主 Darwin 辅助验证与经核验的附注标签源码发布工作流的运行机制。

## 前置条件

- **Go 1.27.5** 或更高版本（与 `go.mod` 保持一致）。
- **CGO 编译工具链**（可选，仅运行 `go test -race ./...` 时需要）：Linux/macOS 上的 GCC 或 Clang，或 Windows 上的 MinGW-w64 或 Clang 工具链。所有包均支持在 `CGO_ENABLED=0` 下纯 Go 编译与测试。
- **Python 3.11+**（本地可选，CI 中用于运行 `.github/scripts` 交付与验证器契约测试）。
- **隔离模块模式**：若上级目录存在外部 `go.work` 文件，执行独立验证和打标签发布前请设置 `GOWORK=off`。

## 验证门禁

日常编辑迭代期间，优先运行可命中缓存的目标包测试（如 `go test ./fsutil` 及受影响的调用包），默认保留 Go 构建、模块与测试缓存；仅在定向复现问题时使用 `-count=1`，不在常规 `./...` 全量运行中禁用缓存。

完成变更前，在仓库根目录以 `GOWORK=off` 执行完整独立门禁：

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

各项检查的作用：
- `gofmt -l .`、`go mod tidy -diff` 与 `go vet ./...`：检查源码格式、`go.mod`/`go.sum` 整洁度及各构建标签下的静态分析问题。
- `go test ./...` 与 `go test -race ./...`：运行 `bundlesig`、`fsutil`、`guard`、`localipc`、`sealedkey`、`service`、`sessionagent`、`signcli` 与 `storemove` 的单元测试与并发竞态测试（其中 `guard/TestNoDomainLeak` 会扫描全仓已跟踪与未跟踪文件名及 UTF-8 文本，确保领域中立）。
- `CGO_ENABLED=0 go test ./...`：验证纯 Go 可移植性，确保不引入隐式 CGO 依赖。
- `go run ./tools/checkdocs`：核验 `doc/zh-cn/` 与 `doc/en-us/` 文件一一对应，且标题层级、表格行数与围栏代码块逐字节一致。
- `go list -deps ./...`：确认传递依赖图精简且无图形界面依赖（严禁出现 `github.com/egoist/mygo`、`glfw`、`go-gl/` 或 `fyne.io`）。
- `python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`：运行 CI 变更分类、运行器路由、`owngoal` 稳定版标签解析与附注标签发布校验的离线契约测试。

每当 `go.mod` 中的直接依赖版本更新时，须在同一提交中同步更新 `THIRD_PARTY_NOTICES.md`、`doc/{en-us,zh-cn}/README.md` 与 `doc/{en-us,zh-cn}/third-party.md`。

## 测试规范

- **严禁改动宿主机系统服务**：特权服务、系统单元与凭据相关测试必须在 `t.TempDir()` 一次性临时根目录（或 Linux 下的隔离挂载命名空间）内运行，绝不能向宿主机的 `/etc/systemd`、`/Library/LaunchDaemons` 或 Windows 服务控制管理器注册或修改真实服务。
- **测试路径拒绝逻辑时先规范化测试临时根目录**：部分操作系统（如 macOS 的 `/var -> private/var`）在系统临时目录路径中包含系统级符号链接。构造期望通过校验的本地普通路径夹具时，应先解析测试夹具自身的根目录别名，同时保持生产代码路径检查（`service.UpdateSource`、`fsutil.VerifyAdminOnlyPath`）对不受信任链接的严格拦截。
- **修复缺陷先补回归测试**：修改实现代码前，先编写能够复现故障或边界漏洞的表驱动测试或专项回归测试，重点覆盖安全不变量、回滚保证、畸形输入与跨平台凭据核验。

## 与宿主应用联合开发

当需要与下游宿主模块协同开发新能力或修复问题时：

1. 在各 Git 仓库目录之外使用不纳入版本控制的外部 `go.work` 文件（切勿提交 `go.work` 或 `go.mod` 中的本地 `replace` 指令，也不要手动修改 Go 模块缓存）。
2. 先在 `MyGo-Helper` 中以 `GOWORK=off` 独立完成领域中立原语的实现、双语文档更新与完整验证门禁（确认 `go test ./guard/...` 通过，未混入任何特定应用词汇）。
3. 获得明确发布确认后，先将提交推送至两个远端的 `main` 分支并等待完整的 `main` 推送 `CI` 通过，随后创建并推送附注标签 `vX.Y.Z`，确认 `Release` 工作流发布成功后再在下游应用仓库执行 `GOWORK=off go get github.com/YuanZhe-99/MyGo-Helper@vX.Y.Z && go mod tidy` 升级版本。

## 持续集成与发布工作流

Dependabot（`.github/dependabot.yml`）每周检查 GitHub Actions（合并次版本与补丁更新）及 Go 模块依赖。

### 统一模块 CI 与变更分类

`CI`（`.github/workflows/ci.yml`、`.github/scripts/ci.py`）在 `main` 推送、拉取请求、`workflow_dispatch` 与 `workflow_call` 时以 `GOWORK=off` 运行：

- **`Changes` 任务**：比对基准提交对变更路径分类，执行 `.github/scripts` 单元测试（`test_delivery.py`、`test_owngoal.py`），并使用经 SHA-256 摘要校验的 `actionlint` 检查 `.github/workflows/*.yml` 语法。当推送或拉取请求仅修改 `README.md` 或 `doc/**.md`（不含 `doc/*/version-history.md`）时，`Changes` 直接运行 `go run ./tools/checkdocs` 并跳过跨平台测试矩阵；凡涉及代码、脚本、工作流、依赖或 `version-history.md` 的改动，以及手动触发、标签构建或无法获取基准提交的场景，一律调度完整平台矩阵。
- **`Test` 矩阵**：在 `ubuntu-latest`、`windows-latest` 与 `macos-latest` 上执行 `gofmt -l .`、`go mod tidy -diff`、`go mod verify`、`go vet ./...`、`ci.py test ./...`、`ci.py test -race ./...`、`CGO_ENABLED=0 ... ci.py test ./...`（若无顶层用例通过，即使 `go test` 返回零退出码也会判定失败）、`go run ./tools/checkdocs` 及无界面 `go list -deps ./...` 过滤检查。
- **`Result` 任务**：核对每个预期任务的执行状态与变更分类严格一致（启用时为 `success`，跳过时为 `skipped`），仅在全量矩阵完整通过时写入 `Full verification passed.` 标记。

### 经核验的附注标签源码发布

`Release`（`.github/workflows/release.yml`、`.github/scripts/release.py`）面向 Go 模块消费方发布经核验的源码版本，不上传预编译二进制产物：

- **无副作用预览（Preview）**：通过 `workflow_dispatch` 手动运行 `Release`，或提交修改 `.github/workflows/release.yml` / `.github/scripts/**` 的拉取请求时，工作流依次执行 `preflight` 与完整 `ci.yml` 矩阵（`verify`），并将渲染好的双语发布页与指定版本 `go get` 安装命令打包为 `release-preview` 产物（`preview.md`），全程不使用正式发布凭据且不改动公开版本。
- **附注标签正式发布**：仅推送附注标签 `vX.Y.Z` 会进入 `publish`。标准发布顺序为：先向 `main` 推送提交，等待该提交的完整 `main` 推送 `CI` 通过（含 `Full verification`），再推送附注标签。
- **非破坏性预检与发布审计**：`release.py` 会核验该标签确为指向 `main` 上已通过完整推送 `CI` 提交的 Git 附注标签对象（拉取请求 CI 或仅文档 CI 结果均不满足条件），从 `doc/en-us/version-history.md` 与 `doc/zh-cn/version-history.md` 提取对应的非空 `## vX.Y.Z` 章节，强制校验稳定版语义化版本号单调递增，仅新建或续传完全一致的草稿，绝不覆盖任何已公开版本或有冲突的草稿，原子公开版本后再次审计 `releases/latest`。

### 运行器选择与角色隔离

工作流默认使用 GitHub 托管运行器。对于受信任的 `main` 事件（绝不用于拉取请求），可通过仓库变量 `MYGO_MACOS_ARM64_RUNNER`、`MYGO_MACOS_X64_RUNNER` 与 `MYGO_LINUX_ARM64_RUNNER`（及共享交付脚本中的 `MYGO_MACOS_RELEASE_RUNNER`）选择 `github` 或 `self-hosted`：

- 请求 `self-hosted` 时，`ci.py` 使用只读令牌 `MYGO_RUNNER_READ_TOKEN` 查询在线空闲运行器，并强制执行单角色标签隔离：工作节点必须同时具备 `self-hosted`、系统、架构标签，且在 `mygo-native`（常规原生测试）、`mygo-release`（发布签名）与 `mygo-apple-lab`（隔离 Linux ARM64 实验）三个角色标签中**仅持有唯一一个**；混标多角色的机器会被直接拒绝。
- 派发前若无符合条件的空闲自托管机器，默认的 `MYGO_RUNNER_FALLBACK=github` 会自动回退至同平台 GitHub 托管运行器；设为 `MYGO_RUNNER_FALLBACK=stop` 则直接报错停止。任务派发后由 GitHub 队列调度，若机器在排队期间离线需取消并重新运行。
- 自托管节点应采用一次性隔离环境，在注册前配置好仓库访问控制并仅向受信任工作流开放，确保外部拉取请求始终运行在 GitHub 托管环境中。

### 原生 macOS 检查与 Linux 宿主 Darwin 辅助验证

原生 macOS 测试与 Linux 宿主 Darwin 辅助验证各司其职、互为补充：

- **原生 macOS CI（`ci.yml` 中的 `macos-latest`）**：在真实 macOS 环境上编译并运行完整测试套件（`go test`、`-race` 与 `CGO_ENABLED=0`），直接验证真实 Darwin 内核接口（`LOCAL_PEERCRED` `xucred`、`sysctl kern.maxfilesperproc`、`os.OpenRoot`、含 `/var -> private/var` 的系统根符号链接祖先链及 Mach-O 校验）。原生 macOS CI 保持独立，是任何正式版本打标签发布前的必备门禁。
- **无 SDK 的 Linux 宿主 Darwin 辅助验证（`.github/workflows/macos-under-linux.yml`、`.github/scripts/owngoal.py`）**：在 Linux 上以 `GOOS=darwin CGO_ENABLED=0` 交叉编译 `arm64` 与 `amd64` 全量包（`go build -mod=readonly ./...`），链接 `./fsutil` Darwin 测试二进制（`go test -c -mod=readonly ./fsutil`），并通过 [owngoal-dev/xcodebuild-linux-action-arm64](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases) 核验生成的 Mach-O 文件结构与目标架构（`arm64` 与 `x86_64`）。
- **自动跟踪最新稳定版验证器**：每次运行时，`owngoal.py` 查询上游 GitHub Releases 并自动选取已发布的最高 `vX.Y.Z` 稳定版标签（跨补丁、次版本与主版本比较，自动排除草稿、预发布/预览版、未发布条目及 `toolchain-*` 工具链标签），检出该标签至临时目录 `.github/owngoal`（任务结束时自动清理），并将实际使用的标签与提交 SHA 记录到任务摘要。
- **运行模式与能力边界**：
  - **单次托管检查（`target=hosted-arm64` 或 `hosted-x64`）**：即使 `MYGO_MACOS_UNDER_LINUX` 处于关闭状态，也可在 `main` 上手动触发，在 GitHub 托管的 `ubuntu-24.04-arm` 或 `ubuntu-24.04` 上执行。该路径无需 Apple SDK、无需 CGO 或原生 macOS 框架、不启动客体系统、不使用签名密钥，也不上传任何发布产物；由于未运行 Darwin 内核，其职责是快速验证 Darwin 纯 Go 交叉编译、测试二进制链接与 Mach-O 架构完整性，而非替代真实 Darwin 系统调用测试。
  - **受控实验路径（`target=configured`）**：受 `MYGO_MACOS_UNDER_LINUX` 控制（默认 `off` 关闭；`manual` 允许手动触发；`shadow` 随 `main` 推送并行运行）。可选的无界面客体执行**仅**在另行授权、带 `mygo-apple-lab` 标签且显式设置 `MYGO_APPLE_LAB_APPROVED=true` 的一次性自托管 Linux `aarch64` 运行器上启用：默认 `adapter` 驱动调用 `/opt/mygo-lab/bin/macos-under-linux --source ... --output ... --commit ...`；`MYGO_APPLE_LAB_DRIVER=idroid`（`.github/scripts/idroid-smoke.sh`）则先按检出阶段捕获的 SHA-256 摘要核验启动脚本 `run-xcodebuild-linux.sh`，独占锁定 `/opt/mygo-lab/guest/root` 与配套 `/opt/mygo-lab/guest/build-ikernel/ikernel`，并要求客体内的 `TestReadRegularFileLimited` 实际运行通过。运维方在部署任何客体节点前必须自行核实适用的 Apple 授权合规性，并在任务结束后立即销毁一次性工作节点。
