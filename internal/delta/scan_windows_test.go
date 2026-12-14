package delta

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func fixture(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func digest(t *testing.T, path string) [32]byte {
	t.Helper()
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return sha256.Sum256(raw)
}

func TestShortHomeMetadata(t *testing.T) {
	home := filepath.Join(t.TempDir(), "SessionDelta long home name")
	fixture(t, home, "sessions/item.jsonl", record(a, a, "", "", Main))
	fixture(t, home, "session_index.jsonl", []byte(`{"id":"`+a+`","thread_name":"SD_CANARY_TITLE"}`))
	p, err := windows.UTF16PtrFromString(home)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]uint16, len(home)+1)
	n, err := windows.GetShortPathName(p, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) >= len(buf) {
		t.Fatalf("query short name: %v (length %d)", err, n)
	}
	short := windows.UTF16ToString(buf[:n])
	if strings.EqualFold(short, home) {
		t.Skip("no 8.3 alias on this volume")
	}
	sc, err := NewScanner(Options{Home: short, Metadata: true, Titles: true})
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	if s := sc.Scan(); s.Gaps != 0 || len(s.Tree.Groups) != 1 || s.Titles[a] != "SD_CANARY_TITLE" {
		t.Fatalf("8.3 home lost metadata or title: %v", s.Warnings)
	}
}

func TestWindowsScan(t *testing.T) {
	home := filepath.Join(t.TempDir(), "测试用例")
	raw := record(a, a, "", "", Main)
	raw = append(raw, []byte("SECRET_BODY\n")...)
	master := fixture(t, home, "sessions/2026/rollout-"+b+"-"+c+".jsonl", raw)
	hash := digest(t, master)
	other := fixture(t, home, "archived_sessions/history.jsonl.zst", compress(t, record(a, a, "", "", Main)))
	link := filepath.Join(home, "archived_sessions", "hardlink.jsonl")
	if err := os.Link(master, link); err != nil {
		t.Fatal(err)
	}
	task := fixture(t, home, "sessions/worker.jsonl.zst", compress(t, record(b, a, a, a, Spawn)))
	guard := fixture(t, home, "sessions/guardian.jsonl", record(c, a, b, "", Guardian))
	fixture(t, home, "sessions/nope.jsonl", []byte("SECRET_BAD_RECORD\n"))
	fixture(t, home, "sessions/incomplete.jsonl", record(d, d, "", "", Main)[:30])
	fixture(t, home, "sessions/ignored.txt", record(e, e, "", "", Main))
	fixture(t, home, "auth.json", []byte("SECRET_KEY"))
	fixture(t, home, "private.sqlite", []byte("SECRET_DB"))
	fixture(t, home, "private.sqlite-wal", []byte("wal"))
	fixture(t, home, "sqlite/private.sqlite", []byte("other db"))
	idx := []byte(`{"id":"` + a + `","thread_name":"previous"}` + "\n" + `{"id":"` + a + `","thread_name":"LOCAL_TITLE\u001b\r\n"}` + "\n")
	fixture(t, home, "session_index.jsonl", idx)
	before := map[string][32]byte{}
	for _, p := range []string{other, task, guard, filepath.Join(home, "private.sqlite"), filepath.Join(home, "private.sqlite-wal")} {
		before[p] = digest(t, p)
	}
	passive, err := NewScanner(Options{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	plain := passive.Scan()
	passive.Close()
	if plain.Reads != 0 || len(plain.Tree.Groups) != 0 || len(plain.Files) != 9 || plain.Duplicates != 1 || plain.Free == nil {
		t.Fatalf("%+v", plain)
	}
	scan, err := NewScanner(Options{Home: home, Metadata: true, Titles: true})
	if err != nil {
		t.Fatal(err)
	}
	defer scan.Close()
	snap := scan.Scan()
	if snap.Reads != 6 || snap.Gaps != 0 || snap.Duplicates != 1 || snap.Titles[a] != "LOCAL_TITLE" || snap.Warnings["unexpected_header"] != 1 || snap.Warnings["incomplete_header"] != 1 {
		t.Fatalf("%+v", snap)
	}
	if snap.Tree.Groups[a].Files != 4 || snap.Tree.Groups[a].Archived != 1 || len(snap.Tree.Groups) != 1 {
		t.Fatal(snap.Tree.Groups)
	}
	again := scan.Scan()
	if again.Reads != 0 || len(again.Tree.Groups) != 1 {
		t.Fatal("cache miss")
	}
	v := View{Detail: true}
	r, err := v.Render(again, Result{})
	if err != nil || r.Totals.DBFiles != 3 || len(r.Shared) != 2 || r.Totals.Spawned != 1 || r.Totals.Guardians != 1 || r.Totals.AssignedFiles != 4 {
		t.Fatalf("%+v %v", r, err)
	}
	j, _ := json.Marshal(r)
	for _, s := range []string{a, b, c, d, "SECRET", "PRIVATE_DIR", "LOCAL_TITLE", "private.sqlite", "rollout-", home} {
		if bytes.Contains(j, []byte(s)) {
			t.Fatalf("leak %q", s)
		}
	}
	v = View{Local: true, Find: b[len(b)-8:]}
	local, err := v.Render(snap, Result{})
	if err != nil || local.Groups[0].ID != a || local.Groups[0].Title != "LOCAL_TITLE" || !local.Groups[0].Members[1].Selected {
		t.Fatal(local, err)
	}
	if digest(t, master) != hash {
		t.Fatal("changed source")
	}
	for p, h := range before {
		if digest(t, p) != h {
			t.Fatal("changed fixture")
		}
	}
	// Files are not held open. The same identity moved between directories
	// retains the cached header, count and group.
	if err := os.Rename(task, filepath.Join(home, "archived_sessions", "moved.jsonl.zst")); err != nil {
		t.Fatal(err)
	}
	moved := scan.Scan()
	if moved.Reads != 0 || moved.Tree.Groups[a].Archived != 2 || moved.Tree.Groups[a].Bytes != snap.Tree.Groups[a].Bytes {
		t.Fatal("archive was counted as new data")
	}
	fixture(t, home, "sessions/incomplete.jsonl", record(d, d, "", "", Main))
	fixed := scan.Scan()
	if fixed.Reads != 1 || len(fixed.Tree.Groups) != 2 {
		t.Fatal("incomplete record did not recover")
	}
}

func TestWindowsMissingAndReparse(t *testing.T) {
	home := t.TempDir()
	sc, err := NewScanner(Options{Home: home, Metadata: true})
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	if sc.Scan().Gaps == 0 {
		t.Fatal("missing scope silently reported as empty")
	}
	dir := filepath.Join(home, "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(home, filepath.Join(dir, "loop")); err != nil {
		// Creating symbolic links requires privileges on some Windows hosts.
		// An NTFS directory junction exercises the same reparse boundary.
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			`$ErrorActionPreference='Stop'; New-Item -ItemType Junction -Path $env:TEST_LINK -Target $env:TEST_HOME | Out-Null`)
		cmd.Env = append(os.Environ(), "TEST_LINK="+filepath.Join(dir, "loop"), "TEST_HOME="+home)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("junction: %v %s", err, out)
		}
	}
	snap := sc.Scan()
	if snap.Gaps == 0 || snap.Reads != 0 {
		t.Fatal("link was followed or not reported")
	}
}

func TestAmbiguousPrefix(t *testing.T) {
	x := "11111111-1111-4111-8111-111111111112"
	tree := resolve([]File{input(a, a, "", "", Main), input(x, x, "", "", Main)})
	if _, err := lookup(tree, "111111"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatal(err)
	}
	if id, err := lookup(tree, "codex://threads/"+x); err != nil || id != x {
		t.Fatal(err)
	}
}

func TestOfflineDuplicateTitleAndOrder(t *testing.T) {
	s := shot(0, 20*GiB, input(a, a, "", "", Main), input(b, a, a, "", Spawn), input(c, a, b, "", Guardian), input(d, a, a, "", Spawn), input(e, e, "", a, Main))
	s.Titles = map[string]string{a: "Demo 中文", e: "Demo 中文"}
	v := View{Local: true, Detail: true, Search: "dEMO 中"}
	rows, err := v.Render(s, Result{})
	if err != nil || len(rows.Groups) != 2 || rows.Groups[0].Members[1].ID != b || rows.Groups[0].Members[2].ID != c || rows.Groups[0].Members[3].ID != d {
		t.Fatal(rows, err)
	}
	v.Search = "missing"
	rows, err = v.Render(s, Result{})
	if err != nil || len(rows.Groups) != 0 || rows.Totals.Roots != 2 {
		t.Fatal("empty search must not change global totals")
	}
}
