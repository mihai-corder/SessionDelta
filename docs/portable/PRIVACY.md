# 隐私与边界 · Privacy and limits

## 你可以决定读取哪些内容

| 功能 | 访问范围 |
| --- | --- |
| 示例模式 | 内置合成示例。首次运行不扫描本机 Codex 记录。 |
| 文件属性 | 普通和归档会话文件的标识、时间、长度、卷可用空间。数据根和其 `sqlite` 子目录内的 SQLite、WAL、SHM 和回滚日志只统计文件属性。 |
| 会话分组 | 在内存解析第一行，解码输出上限 256 KiB，压缩输入上限 512 KiB。缓冲区或压缩块可能跨过换行。第一行可能包含目录、工具指令等敏感字段。分组只使用经校验的标识、关系、类型和时间等必要信息。 |
| 本机标题 | 额外从 `session_index.jsonl` 读取标题索引，最多 32 MiB。仅在用户明确选择时启用。 |
| 复制 | 标识和链接可能直接指向私人会话。脱敏报告保留数量、相对时长、容量和事件类型。分享前仍需预览。系统剪贴板历史或同步服务可能保留复制内容。 |

仅选择可信本地目录。应用不连接源数据库，不执行清理，不读取凭证配置。目录联接、无法核实全部别名的硬链接、离线占位符等可能产生缺口。监测历史仅留在内存，当前保留最近 21 个采样点和最多 64 个事件。托盘和窗口使用进程间匿名管道通信。应用没有设置对外监听端口、应用遥测、在线图表、自动更新或报告上传。

桌面窗口使用 WebView2。其配置、缓存及故障数据可能落在 `%LOCALAPPDATA%\SessionDelta\WebView2-v3` 或系统管理的位置。在测试机的示例模式下观察到运行时进程连接本机代理。没有解密代理通信。无法据此推断传输内容，也无法承诺整个 Windows 进程树始终零联网、零落盘。若需避开 WebView2，可使用 CLI。系统缓存、分页、故障转储及第三方安全软件均在本工具控制范围外。

## What is read and retained

- Demo mode uses embedded examples. Connecting starts with file attributes, available volume space and the lengths of session and SQLite family files. No SQLite connection is opened.
- Optional grouping examines one line per plain or Zstandard record. The limits are 256 KiB decoded and 512 KiB compressed input. Buffering and compressed blocks can span the newline. Headers may contain private instructions or paths. The projection keeps validated identifiers, relationships, type and time for grouping. Titles require separate consent to read `session_index.jsonl`, capped at 32 MiB.
- Choose a trusted local folder. Reparse points, unverified hard links and offline files can leave coverage gaps. The monitor holds up to 21 observations and 64 events in memory. The window communicates with the tray process over anonymous pipes. SessionDelta does not edit the source data, open a listening port, upload reports or include app telemetry.
- IDs, links, titles and local screenshots can be sensitive. Redacted exports still contain counts, durations, sizes and event categories. Inspect the preview first. Clipboard history and sync can retain copies.
- WebView2 can write profile, cache and crash data under `%LOCALAPPDATA%\SessionDelta\WebView2-v3` or other system-managed locations. A WebView2 connection to the machine's local proxy was observed in demo mode. Its payload was not inspected. OS caches, crash dumps, paging and runtime networking are outside the app's control. Use the CLI to avoid the embedded browser.
