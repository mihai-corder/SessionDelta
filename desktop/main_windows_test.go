package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceLifecycle(t *testing.T) {
	a := newMonitor()
	defer a.stopScanner()
	if a.Get().Mode != "demo" || a.scanner != nil {
		t.Fatal("automatic access on startup")
	}
	home := t.TempDir()
	if a.Connect(home, false, false) == nil || a.Get().Mode != "demo" {
		t.Fatal("failed source change replaced demo")
	}
	dir := filepath.Join(home, "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const id = "11111111-1111-4111-8111-111111111111"
	raw := []byte(`{"type":"session_meta","payload":{"id":"` + id + `","session_id":"` + id + `","source":"cli"}}` + "\n")
	if err := os.WriteFile(filepath.Join(dir, "record.jsonl"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.Connect(home, false, true); err != nil {
		t.Fatal(err)
	}
	d := a.Get()
	if d.Report.Reads != 0 || d.Titles || d.Report.Totals.Files != 1 || d.Report.Totals.Roots != 0 {
		t.Fatal("attributes mode crossed boundary")
	}
	if err := a.Connect(home, true, false); err != nil {
		t.Fatal(err)
	}
	if a.Get().Report.Totals.Roots != 1 {
		t.Fatal("unable to resolve thread")
	}
	if a.Rules(0, 0) == nil || a.Rules(512, 0) != nil || a.Rules(0, 5) != nil || a.Get().LowGiB != 5 || a.Get().GrowthMiB != 512 {
		t.Fatal("rules")
	}
	a.Mute()
	a.Pause()
	if !a.Get().Paused || !a.Get().Muted {
		t.Fatal("pause/mute")
	}
	a.Pause()
	if a.Get().Paused || a.Get().GrowthMiB != 512 || len(a.Get().History) != 1 {
		t.Fatal("resume")
	}
	a.Example("archive")
	if a.scanner != nil || a.Get().Home != "" || a.Get().Mode != "archive" || a.Get().Report.Totals.Archived != 1 {
		t.Fatal("disconnect")
	}
}

// Opt in explicitly. The normal test suite uses temporary synthetic folders only.
func TestLocalReadOnly(t *testing.T) {
	if os.Getenv("SESSIONDELTA_LIVE_CHECK") != "1" {
		t.Skip("private dataset not enabled")
	}
	a := newMonitor()
	defer a.stopScanner()
	if err := a.Connect(a.Home(), true, true); err != nil {
		t.Fatal(err)
	}
	d := a.Get()
	t.Logf("files=%d groups=%d spawns=%d titles=%d unresolved=%d gaps=%d", d.Report.Totals.Files, d.Report.Totals.Roots, d.Report.Totals.Spawned, d.Report.Totals.Named, d.Report.Totals.Unresolved, d.Report.Gaps)
	if d.Report.Totals.Roots == 0 || d.Report.Totals.AssignedFiles > d.Report.Totals.Files || len(d.Report.Groups[0].Members) == 0 || d.Report.Totals.SessionBytes < 0 {
		t.Fatal("invalid bridge data")
	}
	a.Example("demo")
	if a.scanner != nil || a.Get().Mode != "demo" {
		t.Fatal("local state retained")
	}
}
