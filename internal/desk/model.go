// Package desk adapts the CLI's verified report to a bounded desktop timeline.
package desk

import (
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
)

type Point struct {
	Time       int64            `json:"time"`
	Sessions   int64            `json:"sessions"`
	Unassigned int64            `json:"unassigned"`
	Shared     int64            `json:"shared"`
	Sizes      map[string]int64 `json:"sizes"`
}

type Incident struct {
	Limits
	Time int64   `json:"time"`
	Kind string  `json:"kind"`
	ID   string  `json:"id,omitempty"`
	Five int64   `json:"five,omitempty"`
	Last int64   `json:"last,omitempty"`
	Low  bool    `json:"low,omitempty"`
	Free *uint64 `json:"free"`
}

type Data struct {
	Limits
	Mode     string       `json:"mode"`
	Report   delta.Report `json:"report"`
	History  []Point      `json:"history"`
	Events   []Incident   `json:"events"`
	Home     string       `json:"home"`
	Metadata bool         `json:"metadata"`
	Titles   bool         `json:"titles"`
	Paused   bool         `json:"paused"`
	Muted    bool         `json:"muted"`
}

type Model struct {
	Data
	monitor delta.Monitor
	view    delta.View
}

type Limits struct {
	GrowthMiB int64  `json:"growth_mib"`
	LowGiB    uint64 `json:"low_gib"`
}

func (m *Model) Configure(l Limits) {
	m.Limits = l
	m.monitor.GrowthLimit = l.GrowthMiB * delta.MiB
	m.monitor.LowLimit = l.LowGiB * delta.GiB
}

func New(mode string, opt delta.Options) *Model {
	m := &Model{Data: Data{Mode: mode, Home: opt.Home, Metadata: opt.Metadata, Titles: opt.Titles, Events: []Incident{}}, view: delta.View{Local: true, Detail: true}}
	m.Configure(Limits{GrowthMiB: 1024, LowGiB: 10})
	return m
}

func (m *Model) ResetWindow() {
	m.monitor = delta.Monitor{}
	m.Configure(m.Limits)
	m.History = nil
}

func (m *Model) Add(s *delta.Snapshot) bool {
	result := m.monitor.Sample(s)
	report, _ := m.view.Render(s, result)
	p := Point{Time: s.At.UnixMilli(), Sessions: report.Totals.SessionBytes, Unassigned: report.Totals.UnknownBytes, Shared: report.Totals.DBBytes, Sizes: map[string]int64{}}
	rows := append(append([]delta.Row{}, report.Groups...), report.Shared...)
	for _, g := range rows {
		p.Sizes[g.ID] = g.Bytes
	}
	interrupted := result.Status == "gap" || result.Status == "rebaseline"
	if interrupted || result.Status == "scope_changed" {
		m.History = nil
	}
	m.History = append(m.History, p)
	if len(m.History) > delta.WindowPoints {
		m.History = m.History[len(m.History)-delta.WindowPoints:]
	}
	changed := false
	if report.Event != nil {
		entry := Incident{Time: p.Time, Kind: "low", Low: report.Low, Free: report.Free, Limits: m.Limits}
		for _, id := range report.Event.Growth {
			for _, g := range rows {
				if g.ID == id && g.Trend != nil {
					entry.Kind = "growth"
					entry.ID = id
					entry.Five += g.Trend.FiveMin
					entry.Last += g.Trend.LastMin
				}
			}
		}
		// An aggregate incident must not send users to just one growing root.
		if len(report.Event.Growth) > 1 {
			entry.ID = ""
			entry.Kind = "multiple"
		}
		m.record(entry)
		changed = true
	} else if result.Status == "gap" && m.Report.Status != "gap" {
		m.record(Incident{Time: p.Time, Kind: "gap"})
	} else if result.Status == "scope_changed" && m.Report.Status != "scope_changed" {
		m.record(Incident{Time: p.Time, Kind: "scope"})
	}
	// The desktop chart restarts on scope changes. Keep unrelated alert
	// histories intact, but don't publish rows from an older display window.
	if len(m.History) < delta.WindowPoints && report.Minutes == 5 {
		report.Minutes = (len(m.History) - 1) * 5 / (delta.WindowPoints - 1)
		if report.Status == "ready" {
			report.Status = "warming_up"
		}
		for _, list := range [][]delta.Row{report.Groups, report.Shared} {
			for i := range list {
				list[i].Trend = nil
				for j := range list[i].Members {
					list[i].Members[j].Trend = nil
				}
			}
		}
	}
	m.Report = report
	return changed
}

func (m *Model) record(e Incident) {
	m.Events = append([]Incident{e}, m.Events...)
	if len(m.Events) > 64 {
		m.Events = m.Events[:64]
	}
}

func (m *Model) Moved(t time.Time) { m.record(Incident{Time: t.UnixMilli(), Kind: "move"}) }
