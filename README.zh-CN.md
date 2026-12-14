# SessionDelta

**最近五分钟，哪个 Codex 会话在硬盘上增长最快？**

SessionDelta 是一款 Windows 只读监测工具，提供桌面端和命令行。它把分散的会话文件归到主线程和子任务名下，单独统计共享数据库。打开软件就能体验内置示例，无需登录，也不用让它读取你的历史记录。

[English](README.md) · [试用 Windows 便携版](#试用-windows-便携版) · [15 秒视频](docs/media/demo-zh.mp4) · [隐私说明](docs/portable/PRIVACY.md) · [Apache-2.0](LICENSE)

[![合成数据演示。18 GiB 的旧会话没有增长，另一个会话增加 4 GiB，其中一个子任务贡献了 1.50 GiB。](docs/media/demo-zh.gif)](docs/media/demo-zh.mp4)

**跟着示例试一次。** 点「按占用」，排第一的会话已有 18 GiB，最近五分钟的增量却是 0 B。切换到「按增长」，打开新的第一行。这个会话增加了 **4 GiB**，其中**一个子任务就增加了 1.50 GiB**。共享存储另增 512 MiB。加上其他会话的少量增长，首页合计四舍五入为 4.50 GiB。会话合计已经包含子任务，无需再相加。

## 试用 Windows 便携版

**v0.3.0-rc.1** · Windows x64 · 本机固定 NTFS 卷 · 中文界面及命令行帮助 · 未签名

1. 在 [Releases](https://github.com/mihai-corder/SessionDelta/releases) 查找 `SessionDelta-v0.3.0-rc.1-windows-amd64.zip` 和 `SHA256SUMS.txt`。如果候选包尚未上线，可[从源码构建](#从源码构建)。GitHub 自动生成的源码包里没有可执行程序。
2. 在下载目录打开 PowerShell，用可信发布来源的校验清单核对 ZIP。以下命令仅在校验通过后解压。
3. 进入解压后的子目录，双击 `SessionDelta-Desktop.exe`。桌面端依赖已安装的 WebView2 Runtime。只使用命令行时可直接运行 `sessiondelta.exe`。两者都无需管理员权限。

```powershell
$zip = 'SessionDelta-v0.3.0-rc.1-windows-amd64.zip'
$sha = ((Get-Content .\SHA256SUMS.txt -TotalCount 1) -split '\s+')[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $sha) { throw 'SHA-256 mismatch' }
Expand-Archive -LiteralPath $zip -DestinationPath .\SessionDelta-RC
```

## 监测自己的会话

点击「连接本机」，核对包含 `sessions` 或 `archived_sessions` 的可信目录。默认使用 `CODEX_HOME`，未设置时使用用户目录下的 `.codex`。

| 操作 | 能看到什么 |
| --- | --- |
| 文件属性 | 默认只读文件身份、时间、长度和卷可用空间。 |
| 识别会话和子任务 | 解析普通与 Zstandard 压缩记录的首行，识别主线程、委派子任务和守护线程。缺少上游记录时保留未归组状态。 |
| 显示本机标题 | 额外读取 `session_index.jsonl`。按 Ctrl+K 搜索标题、线程 ID 或子任务 ID。 |
| 收到托盘 | 释放窗口进程，监测继续。单击托盘图标或再次启动即可回到概览。右上角 × 完全退出。 |
| 诊断报告 | 先查看脱敏后的 Markdown 或 JSON，再决定是否复制。报告保留数量、时长和容量。 |

首次采样建立基线。连续采集 21 个点后，首页趋势、增长排行和打开中的报告每 15 秒一起滚动。采样中断或范围变化时可能需要重新观察五分钟。暂停后继续也会重建基线。

## 用命令行查找

在解压目录中打开 PowerShell。第一条仅查属性，后两条允许解析会话头，默认显示匿名编号。

```powershell
.\sessiondelta.exe scan
.\sessiondelta.exe scan --metadata --top 5
.\sessiondelta.exe watch --metadata --samples 21 --json
```

加 `--local` 显示真实 ID 和链接。再加 `--titles` 可读取本机标题，`--search` 按标题片段查找。`--find` 支持完整 ID 或至少六位的唯一前后缀。输入子任务 ID 会返回所属会话树。用 `--home` 指定其他可信目录。

```powershell
.\sessiondelta.exe scan --metadata --local --titles --search "项目名称" --tree
.\sessiondelta.exe scan --metadata --local --find 22222222
```

把示例值换成自己的标题或 ID。请将带真实标识的输出留在本机。去掉 `--samples` 可持续监测，按 Ctrl+C 停止。[命令行参数与状态说明](docs/cli.md)

## 这些数字能说明什么

工具测量**文件逻辑长度的净变化**。压缩、截断或历史记录缺失会影响可比性。占用量不能直接换算成可清理容量。程序不提供删除功能。共享数据库及其附属文件只查属性，不连接源数据库。

| 单机测试条件 | 结果 |
| --- | ---: |
| 1 万份合成记录，其中 9,500 份压缩，开启分组和标题 | 首轮扫描中位数 0.670 秒 |
| 同等规模，从启动、自动勾选权限到看见标题 | 单次实测 3.52 秒 |
| 800 份记录，托盘连续监测 30 分钟，共 121 个观测点 | 私有工作集中位数 10.82 MiB |
| 同样 800 份记录，窗口打开，计入 WebView2 | 约 147 MiB |

以上数据来自修复 Windows 短路径问题前的 Phase 3 测试。测试环境为一台 Windows 11 x64 电脑和本地 SSD，系统文件缓存可能已热。其他设备表现有待验证。[发布包校验值](docs/release-checks.md) · [测试口径与限制](docs/phase3.md) · [归组与监测规则](docs/design.md)

## 分享前的隐私检查

会话头可能包含指令和路径。分组时只解析首行，解码输出上限为 256 KiB。读取缓冲可能跨过换行。最近的观测窗口和最多 64 条事件保存在内存中。程序无需连接器和 API 密钥，也没有应用遥测。WebView2 可能写入缓存并建立后台连接。若希望避开该运行时，可使用 CLI。

不要公开原始日志、私人会话截图或 `--local` 输出。[卸载与缓存清理](docs/portable/README.zh-CN.md#适用范围与卸载) · [反馈安全问题](SECURITY.md)

## 从源码构建

在 Windows x64 上使用 PowerShell，准备 Go 1.24+、Node.js 22+ 和 npm。首次构建需要获取依赖。

```powershell
.\build-desktop.ps1 -Install
.\bin\SessionDelta-Desktop.exe
```

只构建 CLI 可执行 `go build -trimpath -o .\bin\sessiondelta.exe ./cmd/sessiondelta`。[贡献指南](CONTRIBUTING.md)包含测试、打包和演示生成方法。

## 用过之后

如果它帮你找到了增长最快的子任务，欢迎点一个 Star，让更多 Codex 用户发现它。如果哪一步没看懂，请用合成示例[告诉我们卡在哪里](https://github.com/mihai-corder/SessionDelta/issues/new/choose)。中英文反馈都可以。

本项目独立开发，与 OpenAI 无隶属关系。Copyright 2026 mihai-corder。[Apache License 2.0](LICENSE) · [署名](NOTICE)
