# SessionDelta for Windows x64

**Which Codex session grew in the last five minutes?** Compare storage by current size and recent growth, then open a session to inspect its individual tasks. Shared database files have a separate total. This independent release candidate has a Chinese interface. [中文使用说明](README.zh-CN.md) · [Privacy and limits](PRIVACY.md)

The portable build is unsigned. Verify the ZIP against the SHA-256 published by the distributor before extracting it. No administrator rights, account, API key or Codex desktop connector are needed.

## Try it

1. Extract the ZIP and run `SessionDelta-Desktop.exe`. The desktop uses the installed Microsoft Edge WebView2 Runtime. The CLI works independently. The app starts with a synthetic demo and no active scan.
2. In the demo, compare **按占用** (size) with **按增长** (growth). Open the first row to see which task contributed most. Use **共享存储** to inspect shared files.
3. Choose **连接本机** (connect). Check the trusted local directory containing `sessions` or `archived_sessions`. Attributes are the default. **识别会话和子任务** enables header parsing. **显示本机标题** also reads the local title index. Confirm your selection at the bottom.
4. A full window contains 21 observations, 15 seconds apart. New observations move the chart, ranking and report forward together. Use Ctrl+K to find titles or task IDs. Press Esc to close details.
5. **收到托盘** releases the window while the monitor stays in memory. Click the tray icon or start the executable again to return to the overview. The × button or **完全退出** exits the entire app. Resuming a paused monitor starts a new baseline.
6. Review **诊断报告** (diagnostic report) before copying. Keep local screenshots, links and identified CLI output private.

## CLI

Run in PowerShell from this directory. The default data root is `CODEX_HOME` or `.codex` in your user profile. Supply `--home` to override it.

```powershell
.\sessiondelta.exe --version
.\sessiondelta.exe scan
.\sessiondelta.exe scan --metadata --top 5
.\sessiondelta.exe watch --metadata --samples 21 --json
```

`--metadata` reads session headers. `--local` reveals real IDs. Both options are required before `--titles` can read the local index. Use Ctrl+C to end continuous monitoring. Exit codes are 0 for success, 1 for runtime errors, 2 for invalid arguments and 3 for coverage gaps.

## Compatibility and removal

Tested on Windows 11 x64 on a fixed local NTFS volume. Network drives, WSL paths, cloud placeholders and reparse points are outside scope. Compatibility with other versions of Codex is unverified. Logical file length does not indicate recoverable space. Damaged records and missing parents may remain unassigned. There are no cleanup actions.

After a full exit, remove the extracted folder. To clear the embedded browser profile as well, remove only `%LOCALAPPDATA%\SessionDelta\WebView2-v3`. Keep your Codex data directory.

## License

Copyright 2026 mihai-corder. See Apache-2.0 (`LICENSE`) and `NOTICE`. The ZIP includes third-party terms in `THIRD-PARTY-NOTICES.txt`.
