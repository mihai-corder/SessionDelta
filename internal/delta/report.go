package delta

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type View struct {
	Local, Detail bool
	Find          string
	Search        string
	Limit         int
	aliases       map[string]string
	counters      map[string]int
}
type Totals struct {
	Files         int   `json:"session_files"`
	Compressed    int   `json:"compressed_files"`
	Archived      int   `json:"archived_files"`
	SessionBytes  int64 `json:"session_bytes"`
	AssignedFiles int   `json:"assigned_files"`
	AssignedBytes int64 `json:"assigned_bytes"`
	UnknownBytes  int64 `json:"unassigned_bytes"`
	Threads       int   `json:"thread_ids"`
	Roots         int   `json:"roots"`
	Named         int   `json:"named_roots"`
	Spawned       int   `json:"spawns"`
	Guardians     int   `json:"guardians"`
	Unresolved    int   `json:"unresolved_threads"`
	DBFiles       int   `json:"shared_files"`
	DBBytes       int64 `json:"shared_bytes"`
	Allocated     int64 `json:"known_allocated_bytes"`
	AllocUnknown  int   `json:"allocation_unknown_files"`
}
type Report struct {
	Totals     Totals         `json:"totals"`
	Groups     []Row          `json:"groups"`
	Shared     []Row          `json:"shared"`
	Unresolved []Member       `json:"unresolved,omitempty"`
	Free       *uint64        `json:"volume_available_bytes"`
	Warnings   map[string]int `json:"warnings"`
	Gaps       int            `json:"coverage_gaps"`
	Reads      int            `json:"header_reads"`
	Duplicates int            `json:"duplicate_paths"`
	Status     string         `json:"status"`
	Minutes    int            `json:"complete_minutes"`
	Low        bool           `json:"low_space"`
	Event      *Event         `json:"event,omitempty"`
}
type Event struct {
	Low    bool     `json:"low_space"`
	Growth []string `json:"sustained_growth,omitempty"`
}
type Row struct {
	ID        string   `json:"id"`
	Link      string   `json:"link,omitempty"`
	Title     string   `json:"title,omitempty"`
	LastWrite string   `json:"last_file_change,omitempty"`
	Bytes     int64    `json:"bytes"`
	Files     int      `json:"files"`
	Archived  int      `json:"archived_files"`
	Spawns    int      `json:"spawns"`
	Guardians int      `json:"guardians"`
	Trend     *Trend   `json:"trend,omitempty"`
	Members   []Member `json:"members,omitempty"`
}
type Member struct {
	ID       string `json:"id"`
	Kind     Kind   `json:"kind"`
	Parent   string `json:"parent,omitempty"`
	Fork     string `json:"forked_from,omitempty"`
	Depth    int    `json:"depth"`
	Start    string `json:"earliest_header,omitempty"`
	Bytes    int64  `json:"bytes"`
	Files    int    `json:"files"`
	Issue    string `json:"issue,omitempty"`
	Selected bool   `json:"selected,omitempty"`
	Trend    *Trend `json:"trend,omitempty"`
}

func (v *View) label(key string, t Tree) string {
	if key == "" {
		return ""
	}
	if v.Local {
		return key
	}
	if id, ok := v.aliases[key]; ok {
		return id
	}
	prefix := "thread"
	if strings.HasPrefix(key, "db:") {
		prefix = "shared"
	} else if t.Groups[key] != nil {
		prefix = "session"
	}
	v.counters[prefix]++
	id := fmt.Sprintf("%s-%03d", prefix, v.counters[prefix])
	v.aliases[key] = id
	return id
}

func lookup(t Tree, query string) (string, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	q = strings.TrimPrefix(q, "codex://threads/")
	if len(q) < 6 {
		return "", errors.New("use at least 6 characters of the thread ID")
	}
	found := ""
	for id := range t.Nodes {
		if strings.HasPrefix(id, q) || strings.HasSuffix(id, q) {
			if found != "" {
				return "", errors.New("ambiguous ID, use more characters")
			}
			found = id
		}
	}
	if found == "" {
		return "", errors.New("thread ID not found in the current headers")
	}
	return found, nil
}
func trend(r Result, key string) *Trend {
	if d, ok := r.Trends[key]; ok {
		return &d
	}
	return nil
}

func (v *View) Render(s *Snapshot, r Result) (Report, error) {
	if v.aliases == nil {
		v.aliases = map[string]string{}
		v.counters = map[string]int{}
	}
	t := s.Tree
	out := Report{Groups: []Row{}, Shared: []Row{}, Warnings: s.Warnings, Gaps: s.Gaps, Reads: s.Reads, Duplicates: s.Duplicates, Free: s.Free, Status: r.Status, Minutes: r.Minutes, Low: r.Low}
	var selected string
	if v.Find != "" {
		var err error
		selected, err = lookup(t, v.Find)
		if err != nil {
			return out, err
		}
	}
	sum := &out.Totals
	sum.Roots = len(t.Groups)
	sum.Threads = len(t.Nodes)
	db := map[string]*Row{}
	for _, f := range s.Files {
		if f.Allocated != nil {
			sum.Allocated += *f.Allocated
		} else {
			sum.AllocUnknown++
		}
		if f.DB != "" {
			k := f.group()
			if db[k] == nil {
				db[k] = &Row{ID: k, Trend: trend(r, k)}
			}
			db[k].Bytes += f.Bytes
			db[k].Files++
			sum.DBFiles++
			sum.DBBytes += f.Bytes
		} else {
			sum.Files++
			sum.SessionBytes += f.Bytes
			if f.Compressed {
				sum.Compressed++
			}
			if f.Archived {
				sum.Archived++
			}
		}
	}
	member := func(n *Node) Member {
		m := Member{ID: v.label(n.ID, t), Parent: v.label(n.Parent, t), Fork: v.label(n.Fork, t), Bytes: n.Bytes, Files: n.Files, Kind: n.Kind, Depth: n.Depth, Issue: n.Issue, Selected: selected == n.ID, Trend: trend(r, "thread:"+n.ID)}
		if v.Local && !n.Start.IsZero() {
			m.Start = n.Start.Format(time.RFC3339)
		}
		return m
	}
	for _, g := range t.Groups {
		sum.AssignedFiles += g.Files
		sum.AssignedBytes += g.Bytes
		sum.Spawned += g.Spawns
		sum.Guardians += g.Guardians
		if s.Titles[g.Root] != "" {
			sum.Named++
		}
		if selected != "" && (t.Nodes[selected].Issue != "" || g.Root != t.Nodes[selected].Root) {
			continue
		}
		if v.Search != "" && !strings.Contains(strings.ToLower(s.Titles[g.Root]), strings.ToLower(v.Search)) {
			continue
		}
		out.Groups = append(out.Groups, Row{ID: g.Root, Bytes: g.Bytes, Files: g.Files, Archived: g.Archived, Spawns: g.Spawns, Guardians: g.Guardians, Trend: trend(r, g.Root)})
	}
	sum.UnknownBytes = sum.SessionBytes - sum.AssignedBytes
	for _, d := range db {
		out.Shared = append(out.Shared, *d)
	}
	rank := func(rows []Row) {
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if a.Trend != nil && b.Trend != nil && a.Trend.FiveMin != b.Trend.FiveMin {
				return a.Trend.FiveMin > b.Trend.FiveMin
			}
			if (a.Trend == nil) != (b.Trend == nil) {
				return a.Trend != nil
			}
			if a.Bytes != b.Bytes {
				return a.Bytes > b.Bytes
			}
			return a.ID < b.ID
		})
	}
	rank(out.Groups)
	rank(out.Shared)
	if v.Limit > 0 && len(out.Groups) > v.Limit {
		out.Groups = out.Groups[:v.Limit]
	}
	for i := range out.Groups {
		row := &out.Groups[i]
		root := row.ID
		row.ID = v.label(root, t)
		if v.Local {
			row.Link = "codex://threads/" + root
			row.Title = s.Titles[root]
			if latest := t.Groups[root].Latest; latest > 0 {
				row.LastWrite = time.Unix(0, latest).Format(time.RFC3339)
			}
		}
		if v.Detail || selected != "" {
			for _, n := range t.Groups[root].Nodes {
				row.Members = append(row.Members, member(n))
			}
		}
	}
	for i := range out.Shared {
		out.Shared[i].ID = v.label(out.Shared[i].ID, t)
	}
	var orphans []string
	for _, n := range t.Nodes {
		if n.Issue != "" {
			orphans = append(orphans, n.ID)
		}
	}
	sort.Strings(orphans)
	sum.Unresolved = len(orphans)
	for _, id := range orphans {
		if (selected == "" && v.Detail && v.Search == "") || selected == id {
			out.Unresolved = append(out.Unresolved, member(t.Nodes[id]))
		}
	}
	if len(r.Growth) > 0 || r.LowEvent {
		out.Event = &Event{Low: r.Low}
		for _, k := range r.Growth {
			out.Event.Growth = append(out.Event.Growth, v.label(k, t))
		}
		sort.Strings(out.Event.Growth)
	}
	return out, nil
}
