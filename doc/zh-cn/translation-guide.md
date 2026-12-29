# 翻译指南

`doc/en-us/` 是 `MyGo-Helper` 的权威英文文档集，`doc/zh-cn/` 是其完整的简体中文结构镜像。

## 结构镜像规则

任何新增、删除或修改 `doc/` 下文档的提交，都必须保持 `doc/en-us/` 与 `doc/zh-cn/` 同步并通过 `go run ./tools/checkdocs` 检查：

1. **文件一一对应**：`doc/en-us/` 下的每个 `.md` 相对路径都必须在 `doc/zh-cn/` 下存在同名文件，不得缺失或多余。
2. **标题层级一致**：围栏代码块之外的标题数量与级别（`#`、`##`、`###`、`####`）必须按顺序完全一致。
3. **表格行数一致**：每个 Markdown 表格（以 `|` 开头的行）在两种语言中的总行数必须完全相同。
4. **围栏代码块逐字节一致**：所有围栏代码块（` ``` `）——包括语言标记、Shell 命令、Go 代码片段、命令行参数、代码内注释与空行——必须与 `doc/en-us/` 逐字节完全一致。

## 写作风格与宿主语言目录

- **地道的技术中文**：在 `doc/zh-cn/` 中使用自然、准确、简洁的简体中文工程表述，避免生硬的逐词直译或欧化长从句。包名、导出的 Go 标识符、CLI 子命令、标志参数、环境变量名、文件路径与错误原文统一保留在行内代码反引号中原样书写。
- **语言目录内相对链接**：`doc/zh-cn/` 内部的相对 Markdown 链接必须指向同级 `doc/zh-cn/` 中文文档（使用锚点时须匹配中文标题锚点），不得跨目录链回 `doc/en-us/`。
- **保持领域中立**：与 `doc/en-us/` 一样，中文译文同样受 `guard/TestNoDomainLeak` 扫描保护，严禁出现任何下游具体应用或产品品牌名称。
- **宿主界面本地化**：`MyGo-Helper` 本身为无界面基础库，不直接输出面向终端用户的界面文案；由各宿主应用提供本地化界面文案，并使用 `go tool mygo i18n check -generated` 校验宿主自身的全部语言目录（如 `en`、`zh-Hans`、`zh-Hant` 与 `ja`）。

## 术语表

| 英文 | 简体中文 |
|---|---|
| Host (application) | 宿主（应用） |
| Privileged helper | 特权助手 |
| Run mode | 运行方式 |
| On-demand standby | 按需待机 |
| Trust anchor | 信任锚点 |
| Peer credentials | 对端凭据 |
| Grant | 授权 |
| Scope (`Denied`, `Read`, `Write`, `Owner`) | 权限范围（`Denied`、`Read`、`Write`、`Owner`） |
| Mandatory Integrity Level | 强制完整性级别 |
| Protected Explicit DACL | 受保护的显式自主访问控制列表（DACL） |
| Reparse point / NTFS junction | 重解析点 / NTFS 目录联接点 |
| Release bundle | 发布包 |
| Manifest (`bundle.json`) | 清单（`bundle.json`） |
| Post-quantum signature (ML-DSA-65) | 后量子签名（ML-DSA-65） |
| Transactional replacement | 事务替换 |
| Rollback | 回滚 |
| Automatic retirement | 自动停用 |
| Absence confirmation | 缺失确认 |
| Sealed credential (`systemd-creds`) | 封装凭据（`systemd-creds`） |
| Session agent | 会话代理 |
| Active console seat | 活动控制台席位 |
| Identity handoff / store migration | 身份交接 / 存储迁移 |
| Park (source store) | 驻车（源存储） |
| Annotated tag | 附注标签 |
| Function Explanation Layer | 函数说明层 |
