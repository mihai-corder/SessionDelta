package delta

import "testing"

func TestOverrideLimits(t *testing.T) {
	m := &Monitor{GrowthLimit: 256 * MiB, LowLimit: 5 * GiB}
	for i := 0; i <= 20; i++ {
		free := uint64(9 * GiB)
		if i >= 19 {
			free = 4 * GiB
		}
		r := m.Sample(shot(i, free, mainFile(int64(i)*16*MiB)))
		if r.LowEvent != (i == 20) || (len(r.Growth) == 1) != (i == 20) {
			t.Fatal(i, r)
		}
	}
}
