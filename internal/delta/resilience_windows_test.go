package delta

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestUnlistedLinksCannotExposeExcludedFiles(t *testing.T) {
	home := t.TempDir()
	session := fixture(t, home, "sessions/item.jsonl", record(a, a, "", "", Main))
	index := fixture(t, home, "session_index.jsonl", []byte(fmt.Sprintf("{\"id\":%q,\"thread_name\":\"SD_CANARY_TITLE\"}\n", a)))
	sc, err := NewScanner(Options{Home: home, Metadata: true, Titles: true})
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	if s := sc.Scan(); s.Titles[a] != "SD_CANARY_TITLE" || s.Reads != 1 {
		t.Fatal("fixture not effective")
	}
	if err := os.Link(index, filepath.Join(home, "private.txt")); err != nil {
		t.Fatal(err)
	}
	if s := sc.Scan(); len(s.Titles) != 0 || s.Warnings["index_unavailable"] != 1 {
		t.Fatal("hardlinked index read")
	}
	if err := os.Link(session, filepath.Join(home, "auth.json")); err != nil {
		t.Fatal(err)
	}
	if s := sc.Scan(); s.Reads != 0 || len(s.Tree.Nodes) != 0 || len(sc.cache) > 0 || s.Warnings["unverified_link"] != 1 {
		t.Fatal("stale metadata after link")
	}
	excluded := fixture(t, home, "config.toml", record(b, b, "", "", Main))
	if err := os.Link(excluded, filepath.Join(home, "sessions", "innocent.jsonl")); err != nil {
		t.Fatal(err)
	}
	if s := sc.Scan(); s.Reads != 0 || len(s.Tree.Groups) > 0 || s.Gaps != 2 {
		t.Fatal("excluded data read")
	}
}

func TestLockedThenReleasedAndCorruptBatch(t *testing.T) {
	home := t.TempDir()
	name := fixture(t, home, "sessions/locked.jsonl", record(a, a, "", "", Main))
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := NewScanner(Options{Home: home, Metadata: true})
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	h, err := windows.CreateFile(p, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	locked := sc.Scan()
	if err := windows.CloseHandle(h); err != nil {
		t.Fatal(err)
	}
	if len(locked.Tree.Nodes) > 0 || len(sc.cache) != 0 {
		t.Fatal("share violation silently cached")
	}
	if s := sc.Scan(); s.Reads != 1 || len(s.Tree.Groups) != 1 {
		t.Fatal("denied header did not recover")
	}
	good := compress(t, record(a, a, "", "", Main))
	for i := 0; i < 300; i++ {
		content := good
		if i%5 == 0 {
			content = []byte("SD_CANARY_BROKEN_ZSTD")
		}
		fixture(t, home, fmt.Sprintf("sessions/%03d.jsonl.zst", i), content)
	}
	for n, reads := range []int{300, 0, 301} {
		if n == 2 {
			sc.refreshed = time.Now().Add(-6 * time.Minute)
		}
		s := sc.Scan()
		if s.Reads != reads || s.Tree.Groups[a].Files != 241 || len(s.Files) != 301 {
			t.Fatalf("batch %d", n)
		}
		r, e := (&View{}).Render(s, Result{})
		raw, _ := json.Marshal(r)
		if e != nil || bytes.Contains(raw, []byte("SD_CANARY")) || bytes.Contains(raw, []byte(a)) {
			t.Fatal("unsafe batch report")
		}
	}
}

func TestCooldownExpiryAfterRemoval(t *testing.T) {
	m := Monitor{alerts: map[string]cooldown{a: {Fired: start}}}
	m.Sample(shot(0, 20*GiB))
	for i := 1; i < 120; i++ {
		m.Sample(shot(i, 20*GiB))
	}
	if len(m.alerts) != 1 {
		t.Fatal("cooldown lost early")
	}
	m.Sample(shot(120, 20*GiB))
	if len(m.alerts) != 0 {
		t.Fatal("departed object retained")
	}
}

func TestScratchWipedEvenOnInvalidInput(t *testing.T) {
	for _, raw := range [][]byte{record(a, a, "", "", Main), []byte("SD_CANARY_BODY"), bytes.Repeat([]byte("x"), MaxHeader)} {
		buf := make([]byte, MaxHeader)
		readInto(bytes.NewReader(raw), false, nil, buf)
		if !bytes.Equal(buf, make([]byte, MaxHeader)) {
			t.Fatal("previous contents retained")
		}
	}
}
