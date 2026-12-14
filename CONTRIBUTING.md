# Contributing · 参与开发

Start with a problem you can reproduce in the built-in demo or with generated records. Reports in Chinese and English are welcome. Keep real session data, titles, account information, paths and screenshots out of issues and pull requests. See [SECURITY.md](SECURITY.md) for private concerns.

请先用内置示例或自建合成数据复现。提供系统版本、触发步骤、预期与实际结果即可。请勿提交真实会话、标题、路径、密钥、截图或带 `--local` 的终端输出。

## Local checks · 本地验证

Use Windows x64, PowerShell 7.2+, Go 1.24+, Node.js 22+ and npm. The desktop uses WebView2. Playwright Chromium is needed for browser tests and the demo renderer. Run from the repository root.

```powershell
$env:SESSIONDELTA_LIVE_CHECK = '0'
go mod verify
go test -shuffle=on ./...
go vet ./...
.\build-desktop.ps1 -Install
Push-Location desktop
try { npx.cmd playwright-core install chromium } finally { Pop-Location }
npm.cmd --prefix desktop test
```

The default tests require no Codex installation, history or credentials. Never enable live checks in CI. For parser changes, add synthetic plain and compressed cases. For timeline changes, cover samples 21, 22 and 23 and the first reading after an interruption.

默认测试使用合成数据。修改解析器时请同时验证普通与压缩记录。修改时间窗口时请核对第 21、22、23 个采样点和中断恢复。CI 禁止开启真实目录测试。

## Build a portable candidate · 构建便携候选版

```powershell
.\build-portable.ps1 -OutputDirectory .local/review-build
```

Select a new output directory for each build. The script checks the app version, runs tests and vet, assembles third-party license texts and verifies the ZIP allowlist and checksums. It does not upload or sign anything. The pre-release ZIP includes the project license, attribution and component notices. See [validation](docs/phase3.md) for the test protocol.

每次选择空闲的新输出目录。脚本不会覆盖已有版本、签名或上传。首次构建需要获取依赖。

## Recreate the demo · 重新制作演示

With the UI built and FFmpeg on PATH, run the following commands. The capture tool intercepts page requests, loads only local UI assets and uses the Go demo replay. The renderer adds bilingual captions, highlights and cursor movement. It writes the MP4s, lightweight GIFs and social preview into `docs/media`. Temporary frames stay under `.local`.

```powershell
node tools/demo/capture.cjs
node tools/demo/render.cjs
```

演示使用内置合成回放和真实前端组件。英文字幕用于讲解中文界面。重新制作会更新 `docs/media`，请检查四个关键画面和隐私标记后再提交。

## Pull requests

Keep the change focused and describe the checks you ran. Include a synthetic regression test for fixes where practical. Contributions are made under the project's [Apache-2.0 license](LICENSE).
