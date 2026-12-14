package desk

import (
	"github.com/mihai-corder/sessiondelta/internal/delta"
	"testing"
)

func TestReplays(t *testing.T) {
	for _, mode := range []string{"demo", "archive", "shared"} {
		t.Run(mode, func(t *testing.T) {
			m := Demo(mode)
			r := m.Report
			if len(m.History) != 21 || r.Status != "ready" || len(m.Events) != 1 || r.Totals.Roots != 8 {
				t.Fatal(r.Status, len(m.Events), m.Events)
			}
			e := m.Events[0]
			switch mode {
			case "demo":
				if e.Five != 4*delta.GiB || e.Last != 1280*delta.MiB || r.Groups[0].ID != e.ID || r.Groups[0].Spawns != 3 || e.Low {
					t.Fatal(e)
				}
			case "archive":
				if e.Kind != "move" || r.Totals.Archived != 1 || r.Event != nil {
					t.Fatal(e)
				}
			case "shared":
				if !e.Low || e.Five != 3*delta.GiB || r.Shared[0].ID != e.ID || r.Groups[0].Trend.FiveMin != 0 {
					t.Fatal(e)
				}
			}
		})
	}
}
