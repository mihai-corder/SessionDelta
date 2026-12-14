# SessionDelta · Windows x64 便携版

**最近五分钟，哪个 Codex 会话在增长？** 打开 `SessionDelta-Desktop.exe` 即可在离线示例中试用。点「按占用」能看到最大的历史会话，点「按增长」可以定位正在扩张的会话，再点一行查看每个子任务贡献了多少。共享数据库单独计量。

这是独立开发的候选版本，中文界面，未签名。请从可信来源获取 ZIP，并在解压前比对发布页上的 SHA-256。无需管理员权限、Codex 桌面连接器、账号或 API 密钥。应用不提供清理或删除功能。

## 首次使用

1. 将整个压缩包解压到普通用户目录。桌面端需要已安装的 Microsoft Edge WebView2 Runtime。缺少运行时可以直接用同目录的命令行程序。
2. 点击右上角「连接本机」，确认你信任的数据根目录。目录应包含 `sessions` 或 `archived_sessions`。默认读取文件属性。
3. 勾选「识别会话和子任务」允许解析普通与压缩记录的第一行。再勾选「显示本机标题」允许读取本机标题索引。开启前请阅读 [隐私说明](PRIVACY.md)。
4. 首次采样建立基线。21 个点覆盖五分钟，此后每 15 秒滚动一次。监测中断或计量范围变化时会重新建立可比窗口。按 Ctrl+K 搜索标题、线程 ID 或子任务 ID。按 Esc 关闭详情。
5. 点击托盘按钮并确认，窗口进程会退出，监测与事件仍在内存。单击托盘图标或再次启动程序可返回概览。右上角 × 或托盘「完全退出」结束本次监测。暂停后继续会重建增长基线。
6. 「诊断报告」提供 Markdown 和 JSON 脱敏预览。检查内容后按需复制。请勿直接分享本机界面、标题、链接或带 `--local` 的终端输出。

## 命令行

在解压目录打开 PowerShell。下列扫描都使用 `CODEX_HOME`，未设置时使用用户目录下的 `.codex`。可用 `--home` 指定另一个可信目录。

```powershell
.\sessiondelta.exe --version
.\sessiondelta.exe scan
.\sessiondelta.exe scan --metadata --top 5
.\sessiondelta.exe watch --metadata --samples 21 --json
```

`--metadata` 启用会话头解析，`--local` 显示真实标识。只有同时开启这两项后才可用 `--titles` 读取标题。Ctrl+C 结束持续监测。退出码 0 表示正常，1 表示运行失败，2 表示参数错误，3 表示有采样缺口。

## 适用范围与卸载

支持 Windows x64 和本机固定 NTFS 卷。Windows 11 已实测，其他系统、网络盘、WSL 目录和云占位文件未验证或不支持。展示的是文件逻辑长度及其变化，无法推算可清理容量。缺失的上游、未知格式和损坏的记录会降低归组覆盖率。未覆盖所有 Codex 客户端版本。

完全退出后可以移除解压目录。如果还想清除本工具的 WebView2 运行数据，请只移除 `%LOCALAPPDATA%\SessionDelta\WebView2-v3`。保留自己的 Codex 数据目录。

## 许可

Copyright 2026 mihai-corder。项目采用 Apache-2.0 (`LICENSE`)。署名见 `NOTICE`。便携包的第三方许可见 `THIRD-PARTY-NOTICES.txt`。
