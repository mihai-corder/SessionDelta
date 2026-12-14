# SessionDelta CLI

Run from the extracted ZIP directory. Examples below the Chinese heading use the source build's `.\bin\` prefix. Remove `bin\` when using the ZIP.

| Command or flag | Effect |
| --- | --- |
| `scan` | One snapshot of logical file sizes. No growth window. |
| `watch --samples 21 --json` | One JSON object per observation. With 15 seconds between observations, 21 points cover five minutes. Omit `--samples` to continue. |
| `--home DIR` | Override `CODEX_HOME` or the current user's `.codex`. Use a trusted fixed local NTFS directory. |
| `--metadata` | Parse the session header to resolve roots and children. Required for the flags below. |
| `--tree` | Show thread-level rows. Members are already included in the group total. |
| `--local` | Reveal IDs, local links and timestamps. Treat this output as private. |
| `--titles` | Read the local title index. Requires `--local`. |
| `--search TEXT` / `--find ID` | Match titles with `--titles`, or locate a thread by ID, link or unique prefix/suffix of at least six characters. These options are mutually exclusive. |

`--top N` limits displayed groups. Totals, volume space and alerts still cover the scan scope. Anonymous aliases last only for the current process. Anonymous JSON still contains exact sizes and available space. Prefer the desktop's redacted preview for sharing.

When `status` becomes `ready`, rows with `trend` have net changes in bytes over 20 intervals (`net_5m`) and 4 intervals (`net_1m`). A missing trend means insufficient comparable observations. `gap`, `rebaseline` and `scope_changed` describe interruptions or changes that invalidate comparisons. `missing_parent` means some bytes cannot be attributed.

Exit codes are 0 for completion, 1 for a startup or lookup failure, 2 for invalid options and 3 for filesystem coverage gaps in the final observation. Check `warnings` for unresolved records.

## 命令行参考

在仓库根目录打开 PowerShell。使用便携包时，从第二条开始，并把命令中的 `.\bin\` 前缀改成 `.\`。

```powershell
go build -trimpath -o .\bin\sessiondelta.exe ./cmd/sessiondelta
.\bin\sessiondelta.exe scan
.\bin\sessiondelta.exe scan --metadata --top 5
```

第一条扫描只查文件属性。第二条扫描允许读取首条会话元数据，列出当前占用最大的五个本地会话组。匿名编号只在本次进程内有效。

### 找到自己认识的会话

```powershell
.\bin\sessiondelta.exe scan --metadata --local --titles --top 10
.\bin\sessiondelta.exe scan --metadata --local --titles --search "项目名称" --tree
.\bin\sessiondelta.exe scan --metadata --local --titles --find 22222222
```

将示例名称或 ID 换成本机值。`--search` 对索引标题做不区分大小写的包含匹配，同名候选分别列出。标题缺失时仍可用完整线程 ID、唯一前缀或后缀（至少 6 个字符），也可以粘贴 `codex://threads/<ID>`。输入委派子任务 ID 会返回其所属会话树，`>` 标出目标。匹配多条时请补全 ID。

下方是合成示意，省略了长标识、时间和部分列。

```text
  4.00 GiB  1111…  迁移测试
            文件 5  委派 2  守护 1
    main      1111…     1.00 GiB
  >   spawn   2222…     2.00 GiB    parent=1111…
        guardian 3333…  0.25 GiB    parent=2222…
      spawn   4444…     0.75 GiB    parent=1111…
```

组内数值已经包含其所有成员。每个成员行只计算该线程自己的文件。主线程的多个历史文件计入同一行。普通分支可显示 `fork` 来源，依然保留独立根。最后修改时间指文件系统记录，压缩等操作也会改变它。

### 查看五分钟内的变化

```powershell
.\bin\sessiondelta.exe watch --metadata --local --titles --top 5 --samples 21
```

首次采样建立基线，此后每 15 秒采样一次。完整收集五分钟后按净增长排序。去掉 `--samples 21` 可持续监测，用 Ctrl+C 结束。加 `--tree` 查看各子任务的增量。使用 `--json` 获取便于处理的结构化结果，watch 每次采样一行。

| 输出 | 解读 |
| --- | --- |
| `snapshot` / `warming_up` | 一次性扫描或正在积累基线。没有五分钟数据时不假设增长为零 |
| `ready` | 已有五分钟窗口。仅含 `trend` 的行可比较，`net_5m` 和 `net_1m` 每次采样刷新，分别覆盖最近 20 和 4 个间隔，单位为字节 |
| `scope_changed` | 文件归属、内容长度或范围出现不可比变化，受影响序列重新建立基线 |
| `gap` / `rebaseline` | 漏采或目录访问存在缺口，暂停增长判断后重新观察 |
| `missing_parent` | 找不到父记录，保留未归组字节数。不能据此判断文件可以删除 |
| `event` | 本次采样刚触发的合并提醒。持续低空间另有 `low_space` 标记 |

`totals` 总是整个扫描范围的统计。`--find`、`--search` 和 `--top` 只过滤展示的会话，卷空间、共享项与告警仍覆盖全局。退出码 0 表示命令正常完成，1 表示无法启动检查或无法唯一定位，2 表示参数错误，3 表示最后一次采样存在文件系统覆盖缺口。无法归组的记录另见 `warnings`。

## 隐私与兼容性

| 开关 | 允许的操作 |
| --- | --- |
| 默认 | 扫描 `$CODEX_HOME` 或当前用户的 `.codex`。可通过 `--home` 选择一个数据目录。只查两个会话目录和共享数据库家族的文件属性 |
| `--metadata` | 仅解析 `.jsonl` 或 `.jsonl.zst` 第一行的 `session_meta`，上限 256 KiB。头部可能含敏感字段，缓存只保留线程关系、起始时间和文件状态 |
| `--local` | 在本机输出真实标识、时间、数据库文件名与会话链接。程序不会打开链接 |
| `--titles` | 额外读取 `session_index.jsonl` 中 ID 和标题的映射。需要同时指定 `--metadata --local` |

请勿直接分享带 `--local` 的输出。匿名 JSON 仍包含精确字节数和卷可用空间，公开前应检查。CLI 不保存历史、改写源文件、打开源库连接、发送网络请求或启动 Codex。文件读取可能因缓冲或压缩块跨过换行符，解析器只处理第一行，后续对话不会用于归组。源目录应来自你信任的本机账户。

受支持的会话目录为 `sessions` 与 `archived_sessions`。共享文件匹配数据根和其 `sqlite` 子目录内的 `*.sqlite`、WAL、SHM 和回滚日志。自定义外置数据库目录、网络盘、WSL、重解析点和云端占位文件不在监测范围。计量采用文件逻辑长度，卷剩余空间独立读取，不能据此推算写盘量或可回收空间。
