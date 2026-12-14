package desk

import (
	"testing"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
)

// Replay the full day in logical time. The independent expected values
// below use byte counters, not the monitor's own moving sum.
func TestDayOfRollingWindows(t *testing.T) {
	m := New("local", delta.Options{Metadata: true})
	const root = "11111111-1111-4111-8111-111111111111"
	const task = "22222222-2222-4222-8222-222222222222"
	const ticks = int(24 * time.Hour / delta.Interval)
	start := time.Unix(1700000000, 0)
	free := uint64(20 * delta.GiB)
	session := make([]int64, ticks+1)
	shared := make([]int64, ticks+1)
	var ready int
	for i := 0; i <= ticks; i++ {
		at := start.Add(time.Duration(i) * delta.Interval)
		session[i] = int64(i)*3101 + int64(i/17)*73
		shared[i] = int64(i/3) * 1913
		files := []delta.File{
			{Key: delta.Identity{Index: 1}, Head: delta.Header{ID: root, Root: root, Kind: delta.Main}, Bytes: 12345},
			{Key: delta.Identity{Index: 2}, Head: delta.Header{ID: task, Root: root, Parent: root, Kind: delta.Spawn}, Bytes: session[i] + 10},
			{Key: delta.Identity{Index: 3}, DB: "logs.sqlite", Bytes: shared[i] + 20},
		}
		if m.Add(delta.NewSnapshot(at, files, &free)) {
			t.Fatalf("unexpected alert %d", i)
		}
		if i%40 == 0 {
			m.Moved(at)
		}
		if len(m.History) != min(i+1, 21) || len(m.Events) != min(64, i/40+1) {
			t.Fatalf("unbounded buffer %d", i)
		}
		if i < 20 {
			continue
		}
		ready++
		h := m.History
		g, db := m.Report.Groups[0], m.Report.Shared[0]
		wantSession, wantDB := session[i]-session[i-20], shared[i]-shared[i-20]
		if m.Report.Status != "ready" || h[20].Time-h[0].Time != 300000 || h[20].Time != at.UnixMilli() ||
			g.Trend == nil || db.Trend == nil || g.Members[1].Trend == nil ||
			g.Trend.FiveMin != wantSession || g.Members[1].Trend.FiveMin != wantSession ||
			db.Trend.FiveMin != wantDB || g.Trend.LastMin != session[i]-session[i-4] ||
			h[20].Sessions-h[0].Sessions != wantSession || h[20].Shared-h[0].Shared != wantDB {
			t.Fatalf("timeline mismatch at tick %d", i)
		}
	}
	if ready != 5741 {
		t.Fatal(ready)
	}
}
