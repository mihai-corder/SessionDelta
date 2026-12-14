# Windows release checks · v0.3.0-rc.1

**Built locally, unsigned.** Both programs were rebuilt after fixing session and title lookup when Windows supplies an 8.3 alias for a parent directory. The scanner expands the checked home directory once and still verifies the final handle before reading. Use the checksum for the exact ZIP you download.

| File | SHA-256 |
| --- | --- |
| `SessionDelta-v0.3.0-rc.1-windows-amd64.zip` | `ef09a435bbdba409eae0dad8c51dc0b8885fd961917732ebcdb0bff73b2bff74` |
| `SessionDelta-Desktop.exe` | `dcbdee6d660bac9083b2716e32c6ca6641bf3ad1401e8fde552072b4079aedfd` |
| `sessiondelta.exe` | `bdb1948a850008bcfe12775af4b59516e243b74125916e4953728a84436cd1d9` |

The local build ran Go tests, module verification, vet, TypeScript checks and the Playwright UI suite. The extracted CLI passed tests on 800 synthetic session files and three ancillary files without changes to hashes, modification times or the source directory. The desktop started, displayed synthetic titles, released the panel to the tray, restored monitoring and exited. The Go suite passed with both regular and short temporary paths. The [30-minute tray test](phase3.md) covers the earlier build and was not repeated for this fix. The browser runtime can write a profile and open background connections.

## Verify a downloaded ZIP

From this source tree, with PowerShell 7.2+ and the matching ZIP in your current directory, run the following command. For other releases, use the checksum for that exact file from a trusted source.

```powershell
.\tools\verify-release.ps1 -Archive .\SessionDelta-v0.3.0-rc.1-windows-amd64.zip -Sha256 ef09a435bbdba409eae0dad8c51dc0b8885fd961917732ebcdb0bff73b2bff74
```

The script checks the archive name, allowed entries, eight internal hashes and selected private markers. A checksum can detect a mismatch. It cannot authenticate a publisher on its own.

## 中文说明

这是未签名的 Windows x64 便携候选包。Windows 有时会用短目录名表示用户目录。修复前，文件大小可见，会话头和标题却可能读取失败。现在程序会展开已检查的主目录名，并保留读取前的文件路径和硬链接检查。两份程序都已重新构建，常规路径与短路径的 Go 测试均通过。新版解压后通过了命令行只读检查和桌面连接、托盘、恢复与退出测试。30 分钟托盘数据来自 Phase 3 的旧版，未在本次修复后重测。

[Build and test](../CONTRIBUTING.md) · [Privacy](portable/PRIVACY.md) · [中文首页](../README.zh-CN.md)
