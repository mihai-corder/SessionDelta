# Windows release checks · v0.3.0-rc.1

**Prepared locally, unsigned.** The Apache-2.0 distribution contains the same two executables as the [Phase 3 local test build](phase3.md). Its ZIP checksum changed because the package now includes `LICENSE`, `NOTICE` and updated guides. Use the checksum distributed with the actual download.

| File | SHA-256 |
| --- | --- |
| `SessionDelta-v0.3.0-rc.1-windows-amd64.zip` | `53035402c8d0538b93f871bdeaf466b1d8f2d5ed65c4213603508aefd7b49d13` |
| `SessionDelta-Desktop.exe` | `32024e60b4e9fa3be7700aec527db7a6e324e57a5f68a0e818572458fad02cd7` |
| `sessiondelta.exe` | `903d1a062e6d5fd9ab7417a086f363d1b1c6de7d9c1c89e81e9e997f06ce99e4` |

The local build ran Go tests, module verification, vet, TypeScript checks and the Playwright UI suite. The extracted CLI passed tests on 800 synthetic session files and three ancillary files without changes to hashes, modification times or the source directory. The desktop started, displayed synthetic titles, released the panel to the tray, restored monitoring and exited. The earlier 30-minute observation applies to the identical desktop executable. The browser runtime can write a profile and open background connections.

## Verify a downloaded ZIP

From this source tree, with PowerShell 7.2+ and the matching ZIP in your current directory, run the following command. For other releases, use the checksum for that exact file from a trusted source.

```powershell
.\tools\verify-release.ps1 -Archive .\SessionDelta-v0.3.0-rc.1-windows-amd64.zip -Sha256 53035402c8d0538b93f871bdeaf466b1d8f2d5ed65c4213603508aefd7b49d13
```

The script checks the archive name, allowed entries, eight internal hashes and selected private markers. A checksum can detect a mismatch. It cannot authenticate a publisher on its own.

## 中文说明

本次准备的是未签名 Windows x64 便携候选包。加入项目许可证、署名和新版指南后，ZIP 校验值发生变化。两个可执行程序和第三方声明与 Phase 3 的本机验收版逐字节一致。已重新检查新版压缩包、解压目录、命令行权限边界和原生桌面生命周期。30 分钟托盘实测来自同一桌面程序之前的测试。上表仅适用于此份归档，重新构建的其他文件应使用各自配套的校验值。

[Build and test](../CONTRIBUTING.md) · [Privacy](portable/PRIVACY.md) · [中文首页](../README.zh-CN.md)
