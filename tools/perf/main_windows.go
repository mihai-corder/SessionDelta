// Command perf creates synthetic data only, never a real Codex directory.
// Run from the repo root. -keep retains the fixture for desktop smoke tests.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/mihai-corder/sessiondelta/internal/delta"
	"github.com/mihai-corder/sessiondelta/internal/desk"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func id(i int) string { return fmt.Sprintf("facade01-1111-4111-8111-%012x", i) }
func generate(root string, n int) string {
	w, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1), zstd.WithEncoderLevel(zstd.SpeedFastest))
	must(err)
	defer w.Close()
	var index strings.Builder
	var target string
	for i := 0; i < n; i++ {
		name := "sessions"
		if i%50 == 49 {
			name = "archived_sessions"
		}
		dir := filepath.Join(root, name, fmt.Sprintf("%04d", i/250))
		must(os.MkdirAll(dir, 0700))
		start := i - i%10
		meta := map[string]any{"id": id(i), "session_id": id(start), "source": "cli", "timestamp": "2026-01-01T00:00:00Z", "cwd": "SD_CANARY_PATH_7Q19", "base_instructions": strings.Repeat("SD_CANARY_INSTRUCTION_7Q19 ", 480)}
		if i == start {
			fmt.Fprintf(&index, "{\"id\":%q,\"thread_name\":\"SD_CANARY_TITLE_7Q19 %d\"}\n", id(i), i)
		} else {
			meta["parent_thread_id"] = id(start)
			meta["source"] = map[string]any{"subagent": map[string]any{"thread_spawn": map[string]string{"parent_thread_id": id(start)}}}
		}
		header, err := json.Marshal(map[string]any{"type": "session_meta", "payload": meta})
		must(err)
		data := append(header, []byte("\n{\"body\":\"SD_CANARY_BODY_7Q19\"}\n")...)
		path := filepath.Join(dir, fmt.Sprintf("rollout-%05d.jsonl", i))
		if i%20 != 0 {
			data = w.EncodeAll(data, nil)
			path += ".zst"
		} else if target == "" {
			target = path
		}
		must(os.WriteFile(path, data, 0600))
	}
	must(os.WriteFile(filepath.Join(root, "session_index.jsonl"), []byte(index.String()), 0600))
	must(os.WriteFile(filepath.Join(root, "state.sqlite"), []byte("SD_CANARY_DB_7Q19"), 0600))
	must(os.WriteFile(filepath.Join(root, "auth.json"), []byte("SD_CANARY_AUTH_7Q19"), 0600))
	return target
}
func main() {
	count := flag.Int("count", 10000, "multiple of 20")
	runs := flag.Int("runs", 3, "fresh scanner instances")
	keep := flag.Bool("keep", false, "retain the new fixture")
	flag.Parse()
	if *count <= 0 || *count > 100000 || *count%20 != 0 || *runs < 1 || *runs > 50 {
		panic("invalid benchmark size")
	}
	must(os.MkdirAll(".local", 0700))
	home, e := os.MkdirTemp(".local", "synth-")
	must(e)
	if !*keep {
		defer os.RemoveAll(home)
	}
	file := generate(home, *count)
	fmt.Printf("fixture=%s files=%d zstd=%d\n", home, *count, *count*19/20)
	type reading struct{ timeMS, allocMiB float64 }
	measurements := map[string][]reading{}
	for i := 0; i < *runs; i++ {
		opt := delta.Options{Home: home, Metadata: true, Titles: true}
		scanner, e := delta.NewScanner(opt)
		must(e)
		model := desk.New("local", opt)
		for _, stage := range []string{"first", "idle", "changed"} {
			if stage == "changed" {
				f, e := os.OpenFile(file, os.O_WRONLY|os.O_APPEND, 0)
				must(e)
				_, e = f.WriteString("{}\n")
				must(e)
				must(f.Close())
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			s := scanner.Scan()
			model.Add(s)
			ms := float64(time.Since(start).Microseconds()) / 1000
			runtime.ReadMemStats(&after)
			expected := map[string]int{"first": *count, "idle": 0, "changed": 1}[stage]
			t := model.Report.Totals
			if s.Gaps != 0 || s.Reads != expected || t.Files != *count || t.AssignedFiles != *count || t.Roots != *count/10 || t.Spawned != *count*9/10 || t.Named != t.Roots {
				panic(fmt.Sprintf("wrong results %d %+v", s.Reads, t))
			}
			measurements[stage] = append(measurements[stage], reading{ms, float64(after.TotalAlloc-before.TotalAlloc) / delta.MiB})
			fmt.Printf("run=%d %s=%.1fms reads=%d\n", i+1, stage, ms, s.Reads)
		}
		scanner.Close()
	}
	for _, k := range []string{"first", "idle", "changed"} {
		r := measurements[k]
		sort.Slice(r, func(i, j int) bool { return r[i].timeMS < r[j].timeMS })
		mid := r[len(r)/2].timeMS
		sort.Slice(r, func(i, j int) bool { return r[i].allocMiB < r[j].allocMiB })
		fmt.Printf("median %s %.1f ms allocated %.1f MiB\n", k, mid, r[len(r)/2].allocMiB)
	}
}
