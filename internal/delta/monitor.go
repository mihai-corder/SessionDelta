package delta

import "time"

const (
	MiB          = 1 << 20
	GiB          = 1024 * MiB
	Interval     = 15 * time.Second
	minuteSteps  = int(time.Minute / Interval)
	windowSteps  = 5 * minuteSteps
	WindowPoints = windowSteps + 1
)

type Trend struct {
	FiveMin int64 `json:"net_5m"`
	LastMin int64 `json:"net_1m"`
}
type Result struct {
	Minutes       int
	Status        string
	Trends        map[string]Trend
	Growth        []string
	Low, LowEvent bool
}
type series struct {
	count int
	steps [windowSteps]int64
}

// A five-minute display window has 21 observations and 20 differences.
// Shift one difference on every sample, including samples between alerts.
func (h *series) push(d int64) {
	copy(h.steps[:], h.steps[1:])
	h.steps[windowSteps-1] = d
	if h.count < windowSteps {
		h.count++
	}
}

func (h *series) totals() (Trend, int64) {
	var t Trend
	var preceding int64
	for i, v := range h.steps {
		t.FiveMin += v
		if i >= windowSteps-minuteSteps {
			t.LastMin += v
		} else if i >= windowSteps-2*minuteSteps {
			preceding += v
		}
	}
	return t, preceding
}

type cooldown struct {
	Fired time.Time
	Below int
	Armed bool
}
type Monitor struct {
	// Optional overrides in bytes. Zero keeps the CLI's original thresholds.
	GrowthLimit int64
	LowLimit    uint64
	last        *Snapshot
	nextMinute  time.Time
	minutes     int
	intervals   int
	history     map[string]*series
	alerts      map[string]cooldown
	low         bool
	lowSamples  int
}

// Each physical file contributes once to the group. Per-thread series are
// separate views for drilldown and can never generate duplicate alerts.
func keys(f File) []string {
	g := f.group()
	if g == "" {
		return nil
	}
	if f.DB != "" {
		return []string{g}
	}
	return []string{g, "thread:" + f.Head.ID}
}

type change struct {
	delta   int64
	invalid bool
}

func compare(prev, cur *Snapshot) map[string]change {
	changes := map[string]change{}
	add := func(f File, d int64, bad bool) {
		for _, k := range keys(f) {
			c := changes[k]
			c.delta += d
			c.invalid = c.invalid || bad
			changes[k] = c
		}
	}
	old := make(map[Identity]File, len(prev.Files))
	for _, f := range prev.Files {
		old[f.Key] = f
	}
	for _, f := range cur.Files {
		prior, ok := old[f.Key]
		if !ok {
			// An old file imported into scope has no observed starting point.
			born := f.Key.Birth > prev.At.UnixNano() && f.Key.Birth <= cur.At.UnixNano()
			add(f, f.Bytes, !born)
			continue
		}
		delete(old, f.Key)
		if prior.group() != f.group() || prior.Head.ID != f.Head.ID || prior.Compressed != f.Compressed {
			add(prior, 0, true)
			add(f, 0, true)
			continue
		}
		// SQLite checkpoint/truncation is included in the family net change.
		add(f, f.Bytes-prior.Bytes, f.DB == "" && f.Bytes < prior.Bytes)
	}
	for _, f := range old {
		// A vanished rollout may have moved outside scope or been compressed.
		// A vanished sidecar is accounted at the database-family level.
		add(f, -f.Bytes, f.DB == "")
	}
	return changes
}

func (m *Monitor) baseline(s *Snapshot) {
	m.history = map[string]*series{}
	m.nextMinute = s.At.Add(time.Minute)
	m.minutes = 0
	m.intervals = 0
	for _, f := range s.Files {
		for _, key := range keys(f) {
			m.history[key] = &series{}
		}
	}
}

func (m *Monitor) Sample(s *Snapshot) Result {
	growth, low := m.GrowthLimit, m.LowLimit
	if growth <= 0 {
		growth = GiB
	}
	if low == 0 {
		low = 10 * GiB
	}
	r := Result{Status: "warming_up", Trends: map[string]Trend{}}
	if m.alerts == nil {
		m.alerts = map[string]cooldown{}
	}
	prev := m.last
	m.last = s
	interrupted := prev != nil && (s.At.Sub(prev.At) > Interval*3/2 || !s.At.After(prev.At))
	if interrupted || s.Free == nil {
		m.lowSamples = 0
	}
	if s.Free != nil {
		if *s.Free < low {
			m.lowSamples++
			if m.lowSamples >= 2 && !m.low {
				r.LowEvent = true
				m.low = true
			}
		} else {
			m.lowSamples = 0
		}
		if *s.Free > low+2*GiB {
			m.low = false
		}
	}
	r.Low = m.low
	if prev == nil || interrupted || s.Gaps > 0 || prev.Gaps > 0 {
		m.baseline(s)
		if interrupted || s.Gaps > 0 {
			r.Status = "gap"
		} else if prev != nil {
			r.Status = "rebaseline"
		}
		for k, a := range m.alerts {
			a.Below = 0
			m.alerts[k] = a
		}
		return r
	}
	current := map[string]bool{}
	for _, f := range s.Files {
		for _, key := range keys(f) {
			current[key] = true
		}
	}
	// Keep cooldowns across brief moves. Forget departed sources once
	// the full suppression period elapses.
	for k, a := range m.alerts {
		if !current[k] && s.At.Sub(a.Fired) >= 30*time.Minute {
			delete(m.alerts, k)
		}
	}
	for k := range m.history {
		if !current[k] {
			delete(m.history, k)
			// No remaining row can account for this disappearing series.
			r.Status = "scope_changed"
		}
	}
	// Jitter around a scheduled sample must not add an entire sampling
	// interval to a minute. Never interpolate a missed tick.
	boundary := !s.At.Add(time.Second).Before(m.nextMinute)
	for k, c := range compare(prev, s) {
		if !current[k] {
			continue
		}
		if c.invalid {
			m.history[k] = &series{}
			if a, ok := m.alerts[k]; ok {
				a.Below = 0
				m.alerts[k] = a
			}
			r.Status = "scope_changed"
			continue
		}
		h := m.history[k]
		if h == nil {
			// Verified births have zero balance before their first sample.
			h = &series{count: m.intervals}
			m.history[k] = h
		}
		h.push(c.delta)
	}
	m.intervals = min(m.intervals+1, windowSteps)
	if boundary {
		m.nextMinute = m.nextMinute.Add(time.Minute)
		if m.minutes < 5 {
			m.minutes++
		}
	}
	r.Minutes = min(m.minutes, m.intervals/minuteSteps)
	if r.Minutes == 5 && r.Status == "warming_up" {
		r.Status = "ready"
	}
	for k, h := range m.history {
		if h.count < windowSteps || r.Minutes < 5 {
			continue
		}
		trend, preceding := h.totals()
		r.Trends[k] = trend
		// Alert cadence and rearming still use complete minutes only.
		if !boundary || (len(k) >= 7 && k[:7] == "thread:") {
			continue
		}
		a, ok := m.alerts[k]
		if !ok {
			a.Armed = true
		}
		if trend.FiveMin < growth/2 {
			a.Below++
		} else {
			a.Below = 0
		}
		if a.Below >= 2 {
			a.Armed = true
		}
		if a.Armed && (a.Fired.IsZero() || s.At.Sub(a.Fired) >= 30*time.Minute) && trend.FiveMin >= growth && preceding >= growth/8 && trend.LastMin >= growth/8 {
			r.Growth = append(r.Growth, k)
			a = cooldown{Fired: s.At}
		}
		if !a.Fired.IsZero() {
			m.alerts[k] = a
		}
	}
	return r
}
