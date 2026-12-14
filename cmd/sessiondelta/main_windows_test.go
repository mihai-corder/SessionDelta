package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mihai-corder/sessiondelta/internal/delta"
)

func TestConsentAndOfflineCLI(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", home)
	t.Setenv("CODEX_THREAD_ID", "IGNORED_SECRET")
	t.Setenv("PATH", "")
	for _, args := range [][]string{{"scan", "--local"}, {"scan", "--titles", "--metadata"}, {"scan", "--tree"}, {"scan", "--find", "short"}, {"watch", "--samples", "-1"}} {
		if run(args, new(bytes.Buffer), new(bytes.Buffer)) != 2 {
			t.Fatal(args)
		}
	}
	for _, args := range [][]string{{"scan", "--json"}, {"watch", "--metadata", "--samples", "1", "--json"}} {
		var out, errs bytes.Buffer
		if run(args, &out, &errs) != 0 || !json.Valid(out.Bytes()) || strings.Contains(out.String(), "SECRET") {
			t.Fatal(out.String(), errs.String())
		}
	}
}

func TestTextReport(t *testing.T) {
	var w bytes.Buffer
	tr := &delta.Trend{FiveMin: 2 * delta.GiB, LastMin: 250 * delta.MiB}
	r := delta.Report{Warnings: map[string]int{"missing_parent": 1}, Gaps: 1, Minutes: 5, Status: "ready",
		Event:      &delta.Event{Low: true, Growth: []string{"shared-001"}},
		Groups:     []delta.Row{{ID: "session-001", Bytes: 100, Trend: tr, Members: []delta.Member{{Selected: true, Kind: delta.Spawn, Parent: "root", Fork: "branch", ID: "child", Bytes: 1024, Trend: tr}}}},
		Shared:     []delta.Row{{ID: "shared-001", Bytes: delta.GiB, Trend: tr}},
		Unresolved: []delta.Member{{ID: "orphan", Issue: "missing_parent", Bytes: delta.MiB}}}
	display(&w, r, delta.Options{Metadata: true}, true, 21)
	for _, want := range []string{"shared-001", "parent=root", "fork=branch", "missing_parent=1", "覆盖不完整", "5 分钟 +2048.00 MiB"} {
		if !strings.Contains(w.String(), want) {
			t.Fatal(w.String())
		}
	}
}
