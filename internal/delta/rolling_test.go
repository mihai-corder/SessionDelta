package delta

import (
	"testing"
	"time"
)

func TestRollingBetweenMinuteBoundaries(t *testing.T) {
	var m Monitor
	mainSize := func(i int) int64 { return 1000 + int64(i*i) }
	childSize := func(i int) int64 { return int64(i*i*i + 400) }
	dbSize := func(i int) int64 { return 30000 - int64(i*i*2) }
	for i := 0; i <= 47; i++ {
		sub := input(b, a, a, "", Spawn)
		sub.Key.Index = 2
		sub.Bytes = childSize(i)
		db := File{Key: Identity{Index: 3}, DB: "state.sqlite", Bytes: dbSize(i)}
		s := shot(i, 30*GiB, mainFile(mainSize(i)), sub, db)
		if i%4 == 1 {
			s.At = s.At.Add(160 * time.Millisecond)
		}
		r := m.Sample(s)
		if i < 20 {
			if len(r.Trends) > 0 {
				t.Fatal("premature trends", i)
			}
			continue
		}
		for key, value := range map[string]func(int) int64{
			a:             func(j int) int64 { return mainSize(j) + childSize(j) },
			"thread:" + a: mainSize, "thread:" + b: childSize, "db:state.sqlite": dbSize,
		} {
			want := Trend{FiveMin: value(i) - value(i-20), LastMin: value(i) - value(i-4)}
			if got := r.Trends[key]; got != want {
				t.Fatalf("sample %d row %s got %+v want %+v", i+1, key, got, want)
			}
		}
	}
}

func TestRollingDisplayDoesNotAccelerateAlerts(t *testing.T) {
	var m Monitor
	for i := 0; i <= 24; i++ {
		r := m.Sample(shot(i, 15*GiB, mainFile(int64(i)*50*MiB+int64(max(i-20, 0))*40*MiB)))
		if i == 21 && r.Trends[a].FiveMin != 1040*MiB {
			t.Fatal(r.Trends)
		}
		if (len(r.Growth) > 0) != (i == 24) {
			t.Fatalf("unexpected alert cadence at %d", i)
		}
	}
}

func TestRollingScopeResetBetweenMinutes(t *testing.T) {
	var m Monitor
	for i := 0; i <= 44; i++ {
		n := int64(i + 500)
		if i >= 21 {
			n = int64(i - 21)
		}
		r := m.Sample(shot(i, 15*GiB, mainFile(n)))
		if _, ok := r.Trends[a]; ok != (i == 20 || i >= 41) {
			t.Fatalf("sample %d after truncation, trend present=%v", i+1, ok)
		}
	}
}
