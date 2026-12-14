//go:build windows

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const help = `SessionDelta • Windows 本地会话存储监测
  sessiondelta scan                         仅查文件属性
  sessiondelta scan --metadata --top 10     按会话头分组，匿名显示
  sessiondelta scan --metadata --local --titles --top 10
  sessiondelta scan --metadata --local --titles --search <标题片段> --tree
  sessiondelta scan --metadata --local --find <ID 或唯一前后缀>
  sessiondelta watch --metadata --samples 21

--metadata 在内存解析普通及压缩记录的首行，最多 256 KiB。
--local 显示真实 ID 和本地链接。--titles 额外读取本机标题索引。
本机视图可能含私人信息，请勿直接分享。Ctrl+C 结束监测。
`

func run(args []string, out, errout io.Writer) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(out, "SessionDelta 0.3.0-rc.1")
		return 0
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, help)
		return 0
	}
	watch := args[0] == "watch"
	if args[0] != "scan" && !watch {
		fmt.Fprint(errout, help)
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() { fmt.Fprint(errout, help) }
	var opt delta.Options
	var view delta.View
	flags.StringVar(&opt.Home, "home", "", "Codex 数据目录，默认 CODEX_HOME 或用户目录下的 .codex")
	flags.BoolVar(&opt.Metadata, "metadata", false, "在内存解析会话头并归组")
	flags.BoolVar(&opt.Titles, "titles", false, "读取本机标题索引，需 --metadata --local")
	flags.BoolVar(&view.Local, "local", false, "显示本机标识和定位链接，需 --metadata")
	flags.BoolVar(&view.Detail, "tree", false, "列出组内各线程和未归组节点")
	flags.StringVar(&view.Find, "find", "", "按线程 ID、链接或唯一前后缀查找，至少 6 个字符")
	flags.StringVar(&view.Search, "search", "", "按标题片段列出候选，包括同名条目。需 --titles")
	flags.IntVar(&view.Limit, "top", 0, "只展示前 N 个会话，默认全部")
	samples := flags.Int("samples", 0, "watch 采样次数，0 为持续运行")
	asJSON := flags.Bool("json", false, "JSON 输出，watch 每次采样一行")
	if e := flags.Parse(args[1:]); e == flag.ErrHelp {
		return 0
	} else if e != nil {
		fmt.Fprintln(errout, "无效参数，请检查选项和值。")
		return 2
	}
	if flags.NArg() != 0 || *samples < 0 || (!watch && *samples != 0) || view.Limit < 0 {
		fmt.Fprint(errout, help)
		return 2
	}
	if !opt.Metadata && (view.Local || view.Detail || view.Find != "" || opt.Titles) {
		fmt.Fprintln(errout, "请显式添加 --metadata 允许解析首条元数据")
		return 2
	}
	if opt.Titles && !view.Local {
		fmt.Fprintln(errout, "--titles 仅允许在 --local 下使用")
		return 2
	}
	if view.Search != "" && (!opt.Titles || view.Find != "") {
		fmt.Fprintln(errout, "--search 需要 --titles，不能与 --find 同用")
		return 2
	}
	if opt.Home == "" {
		opt.Home = os.Getenv("CODEX_HOME")
	}
	if opt.Home == "" {
		dir, e := os.UserHomeDir()
		if e != nil {
			fmt.Fprintln(errout, "需要指定 --home")
			return 2
		}
		opt.Home = filepath.Join(dir, ".codex")
	}
	scanner, e := delta.NewScanner(opt)
	if e != nil {
		fmt.Fprintln(errout, "无法检查指定目录，需本地固定 NTFS 目录。", e)
		return 1
	}
	defer scanner.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	var mon delta.Monitor
	var ticker *time.Ticker
	if watch {
		ticker = time.NewTicker(delta.Interval)
		defer ticker.Stop()
	}
	for i := 1; ; i++ {
		s := scanner.Scan()
		r := delta.Result{Status: "snapshot"}
		if watch {
			r = mon.Sample(s)
		}
		report, e := view.Render(s, r)
		if e != nil {
			fmt.Fprintln(errout, e)
			return 1
		}
		if *asJSON {
			if json.NewEncoder(out).Encode(report) != nil {
				return 1
			}
		} else {
			display(out, report, opt, watch, i)
			if view.Search != "" && len(report.Groups) == 0 {
				fmt.Fprintln(out, "没有匹配的本机标题。未收录标题的会话仍可按 ID 查找。")
			}
		}
		if !watch || i == *samples {
			if s.Gaps > 0 {
				return 3
			}
			return 0
		}
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
		}
	}
}

func amount(n int64) string {
	if n >= delta.GiB || n <= -delta.GiB {
		return fmt.Sprintf("%.2f GiB", float64(n)/delta.GiB)
	}
	if n >= delta.MiB || n <= -delta.MiB {
		return fmt.Sprintf("%.2f MiB", float64(n)/delta.MiB)
	}
	if n >= 1024 || n <= -1024 {
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	}
	return fmt.Sprintf("%d B", n)
}
func growth(t *delta.Trend) string {
	if t == nil {
		return ""
	}
	return fmt.Sprintf("  5 分钟 %+.2f MiB  末分钟 %+.2f MiB", float64(t.FiveMin)/delta.MiB, float64(t.LastMin)/delta.MiB)
}

func display(w io.Writer, r delta.Report, opt delta.Options, watch bool, i int) {
	s := r.Totals
	if watch {
		fmt.Fprintf(w, "\n采样 %d · %s · 已记录 %d/5 分钟\n", i, r.Status, r.Minutes)
	}
	if r.Gaps > 0 {
		fmt.Fprintln(w, "⚠ 覆盖不完整，以下仅统计可访问部分。")
	}
	if r.Event != nil {
		fmt.Fprintf(w, "提醒  卷空间偏低 %t  持续增长 %s\n", r.Event.Low, strings.Join(r.Event.Growth, ", "))
	}
	fmt.Fprintf(w, "会话文件 %d  压缩 %d  归档目录 %d  逻辑大小 %s  共享存储 %s", s.Files, s.Compressed, s.Archived, amount(s.SessionBytes), amount(s.DBBytes))
	if r.Free != nil {
		fmt.Fprintf(w, "  卷可用 %s", amount(int64(*r.Free)))
	}
	fmt.Fprintln(w)
	if opt.Metadata {
		fmt.Fprintf(w, "本地会话 %d  委派 %d  守护 %d  已归组 %d/%d  未归组 %s", s.Roots, s.Spawned, s.Guardians, s.AssignedFiles, s.Files, amount(s.UnknownBytes))
		if opt.Titles {
			fmt.Fprintf(w, "  标题 %d/%d", s.Named, s.Roots)
		}
		fmt.Fprintln(w)
	} else {
		fmt.Fprintln(w, "仅查属性。使用 --metadata 启用会话与子任务识别。")
	}
	for _, g := range r.Groups {
		caption := g.Title
		if opt.Titles && caption == "" {
			caption = "（索引缺标题）"
		}
		fmt.Fprintf(w, "\n%10s  %s  %s%s\n", amount(g.Bytes), g.ID, caption, growth(g.Trend))
		if g.LastWrite != "" {
			fmt.Fprintf(w, "            文件最近修改 %s\n", g.LastWrite)
		}
		fmt.Fprintf(w, "            文件 %d  委派 %d  守护 %d", g.Files, g.Spawns, g.Guardians)
		if g.Link != "" {
			fmt.Fprintf(w, "  %s", g.Link)
		}
		fmt.Fprintln(w)
		for _, m := range g.Members {
			mark := " "
			if m.Selected {
				mark = ">"
			}
			detail := ""
			if m.Parent != "" {
				detail += "  parent=" + m.Parent
			}
			if m.Fork != "" {
				detail += "  fork=" + m.Fork
			}
			fmt.Fprintf(w, "  %s %s%-9s %s  %s  %s%s%s\n", mark, strings.Repeat("  ", min(10, m.Depth)), m.Kind, m.ID, amount(m.Bytes), m.Start, detail, growth(m.Trend))
		}
	}
	for _, m := range r.Unresolved {
		fmt.Fprintf(w, "未确认  %s  %s  %s\n", m.ID, m.Issue, amount(m.Bytes))
	}
	if len(r.Shared) > 0 {
		fmt.Fprintln(w, "\n共享文件 · 不归入任何会话")
	}
	for _, d := range r.Shared {
		fmt.Fprintf(w, "%10s  %s%s\n", amount(d.Bytes), d.ID, growth(d.Trend))
	}
	var issues []string
	for code, n := range r.Warnings {
		issues = append(issues, fmt.Sprintf("%s=%d", code, n))
	}
	sort.Strings(issues)
	if len(issues) > 0 {
		fmt.Fprintln(w, "诊断 ", strings.Join(issues, "  "))
	}
}
