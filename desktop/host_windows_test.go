package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTrayProtocol(t *testing.T) {
	a := newMonitor()
	defer a.stopScanner()
	fixture := t.TempDir()
	if err := os.Mkdir(filepath.Join(fixture, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	if r, changed := a.apply(request{Op: "background"}); r.Failure != "no_tray" || changed {
		t.Fatal("window could be stranded")
	}
	if r, _ := a.apply(request{Op: "SD_CANARY", Path: fixture}); r.Failure != "unknown_action" || r.Data != nil {
		t.Fatal("command echoed or executed")
	}
	a.tray = &trayIcon{}
	a.tray.active.Store(true)
	for i := 0; i < 100; i++ {
		if r, changed := a.apply(request{Op: "connect", Path: fixture, Titles: true}); r.Failure != "" || !changed || a.Get().Titles {
			t.Fatal("connect consent")
		}
		if r, changed := a.apply(request{Op: "background"}); r.Failure != "" || changed || r.Data != nil {
			t.Fatal("detach changed state")
		}
		// Several back-to-back reads can share a Windows clock tick. A
		// repeated timestamp deliberately triggers gap recovery.
		time.Sleep(2 * time.Millisecond)
		if !a.sample() || len(a.Get().History) != 2 {
			t.Fatalf("tray lost monitoring, iteration=%d status=%s history=%d gaps=%d", i, a.Get().Report.Status, len(a.Get().History), a.Get().Report.Gaps)
		}
		a.apply(request{Op: "pause"})
		if a.sample() {
			t.Fatal("sample while paused")
		}
		a.apply(request{Op: "pause"})
		if len(a.Get().History) != 1 {
			t.Fatal("stale window after resume")
		}
		a.apply(request{Op: "example", Path: "demo"})
		if a.sample() || a.scanner != nil || a.Get().Home != "" {
			t.Fatal("detached scanner still active")
		}
	}
}
