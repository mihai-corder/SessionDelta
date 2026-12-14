# SessionDelta

**Which Codex session grew the most on disk in the last five minutes?**

SessionDelta is a read-only Windows desktop app and CLI. It groups local Codex files by session, traces growth to individual subtasks, and tracks shared databases separately. The built-in demo works without a Codex account or access to your history.

[简体中文](README.zh-CN.md) · [Get the Windows build](#try-it-on-windows) · [15-second video](docs/media/demo-en.mp4) · [Privacy](docs/portable/PRIVACY.md) · [Apache-2.0](LICENSE)

[![Synthetic demo. An 18 GiB session stays flat. A smaller session grows 4 GiB, including 1.50 GiB from one subtask.](docs/media/demo-en.gif)](docs/media/demo-en.mp4)

**Try it in the demo.** Click **按占用** (size). The 18 GiB session at the top grew by 0 B. Switch to **按增长** (growth) and open the new first row. The session grew by **4 GiB**, including **1.50 GiB from one subtask**. Shared storage grew another 512 MiB. The dashboard rounds the total, including the other sessions, to 4.50 GiB. Each group already includes its children.

## Try it on Windows

**v0.3.0-rc.1** · Windows x64 · Local fixed NTFS · Chinese interface and CLI help · Unsigned

1. Look for `SessionDelta-v0.3.0-rc.1-windows-amd64.zip` and `SHA256SUMS.txt` in [Releases](https://github.com/mihai-corder/SessionDelta/releases). If the candidate is unavailable, [build from source](#build-from-source). The source archives contain no executables.
2. In the download folder, verify the ZIP against the checksum from your trusted release source. Extract it only if the check succeeds.
3. Open `SessionDelta-Desktop.exe`. The desktop needs an installed WebView2 Runtime. For a terminal-only workflow, use `sessiondelta.exe`. Neither requires administrator privileges.

```powershell
$zip = 'SessionDelta-v0.3.0-rc.1-windows-amd64.zip'
$sha = ((Get-Content .\SHA256SUMS.txt -TotalCount 1) -split '\s+')[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $sha) { throw 'SHA-256 mismatch' }
Expand-Archive -LiteralPath $zip -DestinationPath .\SessionDelta-RC
```

## Follow your own sessions

Start in **连接本机** (connect) and confirm the trusted folder containing `sessions` or `archived_sessions`. The default is `CODEX_HOME` or `.codex` under your user profile.

| Control | What happens |
| --- | --- |
| 文件属性 · Attributes | Reads file identity, timestamps, lengths and available volume space. This is the default after connecting. |
| 识别会话和子任务 · Group sessions | Parses the first line of plain or Zstandard-compressed records to resolve roots, delegated tasks and guardians. Missing parents remain unassigned. |
| 显示本机标题 · Local titles | Also reads `session_index.jsonl`. Press Ctrl+K to search a title, thread ID or subtask ID. |
| 收到托盘 · Tray | Releases the window process. Click the tray icon or launch the app again to restore the current window of observations. The × button exits completely. |
| 诊断报告 · Report | Preview redacted Markdown or JSON before copying. Counts, durations and sizes remain visible. |

The first observation sets a baseline. After 21 samples, the chart, ranking and open report advance together every 15 seconds. A gap or a change in scope can restart the five-minute window. Pausing and resuming starts a new baseline.

## Use the CLI

Open PowerShell in the extracted directory. The first command checks attributes. The next two enable header parsing and keep IDs anonymous.

```powershell
.\sessiondelta.exe scan
.\sessiondelta.exe scan --metadata --top 5
.\sessiondelta.exe watch --metadata --samples 21 --json
```

For a local investigation, `--local` reveals IDs and links. Add `--titles` for titles, `--search` for a title fragment, or `--find` for a complete ID or unique prefix or suffix of at least six characters. A child ID takes you to the containing tree. Use `--home` to specify another trusted data root.

```powershell
.\sessiondelta.exe scan --metadata --local --titles --search "project" --tree
.\sessiondelta.exe scan --metadata --local --find 22222222
```

Replace the example search values. Keep identified output private. Omit `--samples` for continuous monitoring and press Ctrl+C to stop. [CLI options and status codes](docs/cli.md)

## What the numbers mean

SessionDelta measures **net change in logical file length**. Compression, truncation and missing history can interrupt comparisons. The numbers cannot tell you what is safe to delete. There are no cleanup commands. SQLite files and their sidecars are measured by file attributes, without opening a database connection.

| Single-machine check | Result |
| --- | ---: |
| 10,000 synthetic records, including 9,500 compressed, grouping and titles enabled | 0.670 s median first scan |
| Launch through automated consent to visible titles, same scale | 3.52 s in one run |
| 800 records in the tray, 30 minutes, 121 observations | 10.82 MiB median private working set |
| Same 800 records with the window open, including WebView2 | About 147 MiB |

Measured on Windows 11 x64 with a local SSD during Phase 3, before the Windows short-path fix. The OS file cache may have been warm. These measurements cover one system. [Release checksums](docs/release-checks.md) · [Test method and limitations](docs/phase3.md) · [Grouping rules](docs/design.md)

## Before sharing

A session header can contain instructions or paths. Grouping limits decoded input to 256 KiB for the first line. Buffering can cross the newline. SessionDelta keeps the recent window and up to 64 events in memory. No connector, API key or app telemetry is required. WebView2 can cache data and make background connections. Use the CLI to avoid it.

Never post raw logs, screenshots of local sessions or `--local` output. [Privacy and removal](docs/portable/README.md#compatibility-and-removal) · [Report a security concern](SECURITY.md)

## Build from source

Use PowerShell on Windows x64 with Go 1.24+, Node.js 22+ and npm. The first build fetches dependencies.

```powershell
.\build-desktop.ps1 -Install
.\bin\SessionDelta-Desktop.exe
```

To build only the CLI, run `go build -trimpath -o .\bin\sessiondelta.exe ./cmd/sessiondelta`. See [contributing](CONTRIBUTING.md) for tests, packaging and reproducing the demo.

## Did it help?

If you found the growing subtask, a star helps other Codex users discover the project. If you got stuck, [tell us which step](https://github.com/mihai-corder/SessionDelta/issues/new/choose) using a synthetic example. Feedback in English or Chinese is welcome.

Independent project, unaffiliated with OpenAI. Copyright 2026 mihai-corder. [Apache License 2.0](LICENSE) · [NOTICE](NOTICE)
