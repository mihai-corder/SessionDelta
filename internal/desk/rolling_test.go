package desk

import (
	"github.com/mihai-corder/sessiondelta/internal/delta"
	"testing"
	"time"
)

func TestDesktopRollingReconciliation(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	m := New("local", delta.Options{Metadata: true})
	for i := 0; i < 67; i++ {
		n := int64(i)
		size := n*n + 5000
		if i >= 26 {
			size = n * n
		}
		snap := delta.NewSnapshot(time.Unix(1000+n*15, 0), []delta.File{
			{Key: delta.Identity{Index: 1}, Head: delta.Header{ID: id, Root: id, Kind: delta.Main}, Bytes: size},
			{Key: delta.Identity{Index: 2}, Bytes: n * 3, Issue: "incomplete_header"},
			{Key: delta.Identity{Index: 3}, DB: "test.sqlite", Bytes: 30000 - n*n},
		}, nil)
		m.Add(snap)
		h := m.History
		g, db := m.Report.Groups[0], m.Report.Shared[0]
		if i < 20 || i >= 26 && i < 46 {
			if m.Report.Minutes == 5 || g.Trend != nil || db.Trend != nil {
				t.Fatalf("stale window during baseline at %d", i)
			}
			continue
		}
		if len(h) != 21 || m.Report.Minutes != 5 || g.Trend == nil || db.Trend == nil {
			t.Fatal("missing ready window", i)
		}
		start, end := h[0], h[20]
		if end.Time-start.Time != 300000 || g.Trend.FiveMin+end.Unassigned-start.Unassigned != end.Sessions-start.Sessions || db.Trend.FiveMin != end.Shared-start.Shared {
			t.Fatalf("inconsistent 5m totals at step %d", i)
		}
	}
}
