package delta

import (
	"testing"
	"time"
)

var start = time.Unix(1700000000, 0)

func shot(i int, free uint64, files ...File) *Snapshot {
	s := &Snapshot{At: start.Add(time.Duration(i) * Interval), Free: &free, Files: files, Warnings: map[string]int{}}
	s.finalize()
	return s
}
func mainFile(n int64) File {
	f := input(a, a, "", "", Main)
	f.Bytes = n
	f.Key.Index = 1
	return f
}

func TestGrowthAndCooldown(t *testing.T) {
	m := new(Monitor)
	events := []int{}
	var childTotal int64
	for i := 0; i <= 160; i++ {
		if i <= 24 || i > 120 {
			childTotal += 60 * MiB
		}
		child := input(b, a, a, a, Spawn)
		child.Key.Index = 2
		child.Bytes = childTotal
		r := m.Sample(shot(i, 20*GiB, mainFile(8*GiB), child))
		if len(r.Growth) > 0 {
			if len(r.Growth) != 1 || r.Growth[0] != a {
				t.Fatal("duplicate or wrong event", r.Growth)
			}
			events = append(events, i)
		}
		if i == 20 && (r.Trends[a].FiveMin != 1200*MiB || r.Trends["thread:"+b].FiveMin != 1200*MiB || r.Trends["thread:"+a].FiveMin != 0) {
			t.Fatal(r.Trends)
		}
	}
	if len(events) != 2 || events[0] != 20 || events[1] != 140 {
		t.Fatal(events)
	}
}

func TestNoFalseGrowth(t *testing.T) {
	for _, scenario := range []string{"move", "burst", "permission", "sleep", "truncate", "compression", "import", "reclassify", "replacement", "unknown"} {
		t.Run(scenario, func(t *testing.T) {
			m := new(Monitor)
			var r Result
			for i := 0; i <= 20; i++ {
				f := mainFile(8 * GiB)
				if scenario == "reclassify" && i < 12 {
					f.Head = Header{}
				}
				if scenario == "unknown" {
					f.Head = Header{}
					f.Bytes += int64(i) * GiB
				}
				if scenario == "burst" && i >= 17 {
					f.Bytes += 2 * GiB
				}
				if scenario == "move" && i >= 12 {
					f.Archived = true
				}
				files := []File{f}
				if i >= 12 {
					switch scenario {
					case "truncate":
						files[0].Bytes = int64(i-12) * 2 * GiB
					case "compression":
						files[0].Compressed = true
						files[0].Key.Index = 3
						files[0].Bytes = int64(i) * GiB
					case "replacement":
						files[0].Key.Birth = start.Add(175 * time.Second).UnixNano()
						files[0].Bytes = int64(i) * GiB
					case "import":
						imported := mainFile(int64(i) * GiB)
						imported.Key.Index = 4
						files = append(files, imported)
					case "reclassify", "sleep", "permission":
						files[0].Bytes += int64(i) * GiB
					}
				}
				s := shot(i, 20*GiB, files...)
				if scenario == "permission" && i == 11 {
					s.Gaps = 1
					s.Files = nil
				}
				if scenario == "sleep" && i >= 11 {
					s.At = s.At.Add(time.Hour)
				}
				r = m.Sample(s)
				if len(r.Growth) > 0 {
					t.Fatal("unexpected growth")
				}
			}
			if scenario == "move" && (r.Status != "ready" || r.Trends[a].FiveMin != 0) {
				t.Fatal(r)
			}
			if scenario == "burst" && r.Trends[a].FiveMin != 2*GiB {
				t.Fatal(r)
			}
			if scenario != "move" && scenario != "burst" && len(r.Trends) > 0 {
				t.Fatal("expected new baseline", r)
			}
		})
	}
}

func TestSharedCheckpointAndLowSpace(t *testing.T) {
	m := new(Monitor)
	for i := 0; i <= 21; i++ {
		free := uint64(15 * GiB)
		if i >= 19 {
			free = 9 * GiB
		}
		db := File{Key: Identity{Index: 3}, DB: "state.sqlite", Bytes: int64(i) * 80 * MiB}
		wal := File{Key: Identity{Index: 4}, DB: "state.sqlite", Bytes: int64(20-i+1) * 20 * MiB}
		s := shot(i, free, db, wal, mainFile(0))
		view := View{}
		row, err := view.Render(s, m.Sample(s))
		if err != nil {
			t.Fatal(err)
		}
		if i == 20 {
			if row.Event == nil || !row.Event.Low || len(row.Event.Growth) != 1 || row.Event.Growth[0] != row.Shared[0].ID || row.Shared[0].Trend.FiveMin != 1200*MiB || row.Groups[0].Trend.FiveMin != 0 {
				t.Fatal(row)
			}
		} else if row.Event != nil {
			t.Fatalf("unexpected event at %d", i)
		}
	}
}

func TestLowSpaceHysteresis(t *testing.T) {
	m := new(Monitor)
	for i, free := range []uint64{9, 10, 9, 9, 9, 12, 9, 9, 13, 9, 9} {
		r := m.Sample(shot(i, free*GiB))
		if r.LowEvent != (i == 3 || i == 10) {
			t.Fatal(i, r)
		}
	}
}

func TestVerifiedBirth(t *testing.T) {
	m := new(Monitor)
	var r Result
	for i := 0; i <= 20; i++ {
		s := shot(i, 50*GiB)
		if i >= 8 {
			f := mainFile(500)
			f.Key.Birth = start.Add(115 * time.Second).UnixNano()
			s = shot(i, 50*GiB, f)
		}
		r = m.Sample(s)
	}
	if r.Trends[a].FiveMin != 500 {
		t.Fatal(r)
	}
}
