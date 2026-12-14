# SessionDelta v0.3.0-rc.1 · Windows x64

**Which Codex session is growing on disk?** Compare five-minute growth with current size, expand a session to see its subtasks, and keep shared database files separate. SessionDelta starts with a synthetic demo. It doesn't need an account, API key or Codex desktop connector.

**最近五分钟，哪个 Codex 会话增长最快？** 先按净增量排序，再展开主线程和委派子任务。共享数据库单独计量。首次启动只显示内置示例，连接本机前由你选择读取范围。

[15-second demo](https://github.com/mihai-corder/SessionDelta/blob/main/docs/media/demo-en.gif) · [中文演示](https://github.com/mihai-corder/SessionDelta/blob/main/docs/media/demo-zh.gif)

## Try the portable build · 试用便携版

Download **SessionDelta-v0.3.0-rc.1-windows-amd64.zip** and **SHA256SUMS.txt** from Assets. The source archives do not contain executables. Compare the hash in PowerShell before extracting the ZIP. Stop if the check fails.

请下载带 `windows-amd64` 的 ZIP 和校验清单。请在同一目录运行以下命令，校验失败时停止解压。

```powershell
$zip = 'SessionDelta-v0.3.0-rc.1-windows-amd64.zip'
$expected = ((Get-Content -LiteralPath .\SHA256SUMS.txt -TotalCount 1) -split '\s+')[0]
if ((Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash -ne $expected) { throw 'SHA-256 mismatch' }
Expand-Archive -LiteralPath $zip -DestinationPath .\SessionDelta-RC
```

Open `SessionDelta-Desktop.exe` in the extracted folder. Switch from **按占用** (size) to **按增长** (growth) and open the first session. For the CLI, run `.\sessiondelta.exe --version` in that folder.

进入解压后的子目录，打开 `SessionDelta-Desktop.exe`。在示例中点「按占用」，再点「按增长」，展开第一行。命令行版可独立运行。

## What to expect · 已知边界

- Windows short directory names such as `RUNNER~1` are expanded before reading session headers and titles. The final file path and hard links are still checked. 已修复 Windows 短目录名导致的会话及标题识别失败，保留文件实际路径与硬链接检查。

- **Pre-release, unsigned.** Tested on Windows 11 x64 and local fixed NTFS. Desktop UI and CLI help are in Chinese. Both guides are included. The desktop needs WebView2 and can leave a profile under `%LOCALAPPDATA%\SessionDelta\WebView2-v3`. The runtime can make background connections. The CLI works without WebView2.
- **未签名候选版。** 仅在一台 Windows 11 x64、固定 NTFS 卷上验证。桌面依赖已安装的 WebView2，可能产生缓存和后台连接。监测的是逻辑长度变化，不能据此判断可回收空间。本工具没有删除功能。
- **Feedback welcome.** Please tell us which step was confusing and whether you could identify the growing subtask. Share synthetic steps only. 请勿上传真实会话、路径、标题、截图、凭据或 `--local` 输出。

Apache-2.0 · Copyright 2026 mihai-corder · Independent project, unaffiliated with OpenAI.
