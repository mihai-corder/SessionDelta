package delta

import (
	"sort"
	"time"
)

// Identity includes birth time to disambiguate reused NTFS file indices.
type Identity struct {
	Volume uint32
	Index  uint64
	Birth  int64
}
type File struct {
	Key                  Identity
	links                uint32
	Bytes, Mod           int64
	Allocated            *int64
	Archived, Compressed bool
	DB                   string
	Head                 Header
	Issue                string
}

type Node struct {
	Header
	Files, Archived int
	Bytes           int64
	Depth           int
	Issue           string
}
type Group struct {
	Root                               string
	Nodes                              []*Node
	Bytes                              int64
	Files, Archived, Spawns, Guardians int
	Latest                             int64
}
type Tree struct {
	Nodes  map[string]*Node
	Groups map[string]*Group
}

func resolve(files []File) Tree {
	t := Tree{map[string]*Node{}, map[string]*Group{}}
	for _, f := range files {
		h := f.Head
		if h.ID == "" || f.DB != "" {
			continue
		}
		n := t.Nodes[h.ID]
		if n == nil {
			n = &Node{Header: h, Issue: f.Issue}
			t.Nodes[h.ID] = n
		} else if n.Root != h.Root || n.Parent != h.Parent || n.Kind != h.Kind || n.Fork != h.Fork || n.Issue != f.Issue {
			n.Issue = "conflicting_headers"
		}
		if !h.Start.IsZero() && (n.Start.IsZero() || h.Start.Before(n.Start)) {
			n.Start = h.Start
		}
		n.Bytes += f.Bytes
		n.Files++
		if f.Archived {
			n.Archived++
		}
	}
	// Iterative traversal keeps hostile chains off the call stack. A root
	// assertion cannot repair a missing link. Fork references are never edges.
	done := map[string]bool{}
	for _, start := range t.Nodes {
		if done[start.ID] || start.Issue != "" {
			continue
		}
		path := []*Node{}
		seen := map[string]int{}
		cycleStart := -1
		n := start
		reason := ""
		for {
			if n.Issue != "" {
				reason = "unresolved_ancestor"
				break
			}
			if idx, exists := seen[n.ID]; exists {
				cycleStart = idx
				reason = "cycle"
				break
			}
			if done[n.ID] {
				break
			}
			seen[n.ID] = len(path)
			path = append(path, n)
			if n.Kind == Main {
				break
			}
			parent := t.Nodes[n.Parent]
			if parent == nil {
				reason = "missing_parent"
				break
			}
			if n.Root != parent.Root {
				reason = "root_conflict"
				break
			}
			n = parent
		}
		for i := len(path) - 1; i >= 0; i-- {
			v := path[i]
			if i < cycleStart {
				reason = "unresolved_ancestor"
			}
			done[v.ID] = true
			v.Issue = reason
			if reason != "" && reason != "cycle" {
				reason = "unresolved_ancestor"
			}
			if v.Issue == "" && v.Kind != Main {
				v.Depth = t.Nodes[v.Parent].Depth + 1
			}
		}
	}
	for _, n := range t.Nodes {
		if n.Issue != "" {
			continue
		}
		g := t.Groups[n.Root]
		if g == nil {
			g = &Group{Root: n.Root}
			t.Groups[n.Root] = g
		}
		g.Nodes = append(g.Nodes, n)
		g.Files += n.Files
		g.Archived += n.Archived
		g.Bytes += n.Bytes
		switch n.Kind {
		case Spawn:
			g.Spawns++
		case Guardian:
			g.Guardians++
		}
	}
	for _, g := range t.Groups {
		sort.Slice(g.Nodes, func(i, j int) bool {
			a, b := g.Nodes[i], g.Nodes[j]
			if (a.Kind == Guardian) != (b.Kind == Guardian) {
				return b.Kind == Guardian
			}
			if !a.Start.Equal(b.Start) {
				return a.Start.Before(b.Start)
			}
			return a.ID < b.ID
		})
		// A depth-first listing makes every indented row refer to its
		// actual parent, even for nested spawns and guardian records.
		children := map[string][]*Node{}
		for _, n := range g.Nodes {
			children[n.Parent] = append(children[n.Parent], n)
		}
		stack := []*Node{t.Nodes[g.Root]}
		g.Nodes = g.Nodes[:0]
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			g.Nodes = append(g.Nodes, u)
			kids := children[u.ID]
			for i := len(kids) - 1; i >= 0; i-- {
				stack = append(stack, kids[i])
			}
		}
	}
	return t
}

type Snapshot struct {
	At                time.Time
	Files             []File
	Titles            map[string]string
	Warnings          map[string]int
	Gaps              int
	Free              *uint64
	Reads, Duplicates int
	Tree              Tree
}

// NewSnapshot resolves already collected files. Offline replays can use
// the same graph and monitor as a live scanner without touching a directory.
func NewSnapshot(at time.Time, files []File, free *uint64) *Snapshot {
	s := &Snapshot{At: at, Files: files, Free: free, Warnings: map[string]int{}}
	s.finalize()
	return s
}

func (s *Snapshot) finalize() {
	s.Tree = resolve(s.Files)
	for i := range s.Files {
		f := &s.Files[i]
		if n := s.Tree.Nodes[f.Head.ID]; n != nil {
			f.Issue = n.Issue
			if g := s.Tree.Groups[n.Root]; g != nil && n.Issue == "" && f.Mod > g.Latest {
				g.Latest = f.Mod
			}
		}
		if f.Issue != "" {
			s.Warnings[f.Issue]++
		}
	}
}

func (f File) group() string {
	if f.DB != "" {
		return "db:" + f.DB
	}
	if f.Issue != "" || f.Head.ID == "" {
		return ""
	}
	return f.Head.Root
}
