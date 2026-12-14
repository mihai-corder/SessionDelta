package delta

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

const (
	a = "11111111-1111-4111-8111-111111111111"
	b = "22222222-2222-4222-8222-222222222222"
	c = "33333333-3333-4333-8333-333333333333"
	d = "44444444-4444-4444-8444-444444444444"
	e = "55555555-5555-4555-8555-555555555555"
)

func record(id, root, parent, fork string, kind Kind) []byte {
	var source any = "vscode"
	switch kind {
	case Guardian:
		source = map[string]any{"subagent": map[string]string{"other": "guardian"}}
	case Spawn:
		source = map[string]any{"subagent": map[string]any{"thread_spawn": map[string]string{"parent_thread_id": parent}}}
	}
	data, _ := json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]any{
		"id": id, "session_id": root, "parent_thread_id": parent, "forked_from_id": fork, "source": source,
		"timestamp": "2026-01-01T00:00:00Z", "base_instructions": "SECRET_PROMPT", "cwd": "PRIVATE_DIR"}})
	return append(data, '\n')
}
func compress(t *testing.T, raw []byte) []byte {
	t.Helper()
	w, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	return w.EncodeAll(raw, nil)
}

func TestBoundedHeader(t *testing.T) {
	dec, err := newDecoder()
	if err != nil {
		t.Fatal(err)
	}
	defer dec.Close()
	orig := record(a, a, "", "", Main)
	spawn := record(b, a, a, a, Spawn)
	split := bytes.Replace(spawn, []byte(a), []byte(c), 1) // fork is not the parent
	split = bytes.Replace(split, []byte(`"parent_thread_id":"`+a), []byte(`"parent_thread_id":"`+c), 1)
	nested := bytes.Replace(orig, []byte(`"payload":{`), []byte(`"payload":{"meta":{`), 1)
	nested = bytes.Replace(nested, []byte(`,"type":`), []byte(`},"type":`), 1)
	for name, tc := range map[string]struct {
		data       []byte
		reason, id string
	}{
		"plain":                  {append(orig, []byte("not a valid second line")...), "", a},
		"wrapped":                {nested, "", a},
		"exact limit":            {append(bytes.Repeat([]byte(" "), MaxHeader-len(orig)), orig...), "", a},
		"limit":                  {append(bytes.Repeat([]byte(" "), MaxHeader), orig...), "header_limit", ""},
		"partial":                {orig[:len(orig)-1], "incomplete_header", ""},
		"second line never used": {append([]byte("{}\n"), orig...), "unexpected_header", ""},
		"parent mismatch":        {split, "parent_conflict", b},
		"unknown source":         {bytes.Replace(orig, []byte("vscode"), []byte("newclient"), 1), "unknown_source", a},
		"bad UUID":               {bytes.Replace(orig, []byte(a), []byte("xxx"), 1), "invalid_id", ""},
		"cross root main":        {record(a, b, "", "", Main), "inconsistent_main", a},
		"guardian":               {record(c, a, b, "", Guardian), "", c},
		"spawn with fork":        {spawn, "", b},
	} {
		for _, z := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/z=%v", name, z), func(t *testing.T) {
				raw := tc.data
				if z {
					raw = compress(t, raw)
				}
				h, why := readHeader(bytes.NewReader(raw), z, dec)
				if why != tc.reason || h.ID != tc.id {
					t.Fatalf("%+v reason=%q", h, why)
				}
				if strings.Contains(fmt.Sprint(h), "SECRET") {
					t.Fatal("header retained sensitive data")
				}
			})
		}
	}
	if _, why := readHeader(strings.NewReader("broken compressed file"), true, dec); why != "zstd_error" {
		t.Fatal(why)
	}
}

func input(id, root, parent, fork string, kind Kind) File {
	h, reason := parseHeader(record(id, root, parent, fork, kind))
	return File{Head: h, Issue: reason, Bytes: 100}
}

func TestGraph(t *testing.T) {
	base := input(a, a, "", "", Main)
	task := input(b, a, a, a, Spawn)
	guard := input(c, a, b, "", Guardian)
	branch := input(d, d, "", a, Main)
	deep := input(e, a, b, "", Spawn)
	files := []File{guard, deep, branch, task, base, base}
	tree := resolve(files)
	if len(tree.Groups) != 2 || tree.Groups[a].Bytes != 500 || tree.Groups[a].Spawns != 2 || tree.Groups[a].Guardians != 1 || tree.Nodes[c].Depth != 2 || tree.Nodes[a].Files != 2 || tree.Groups[d].Spawns != 0 {
		t.Fatal(tree)
	}
	for _, tc := range []struct {
		name   string
		files  []File
		badID  string
		reason string
	}{
		{"missing", []File{base, guard}, c, "missing_parent"},
		{"cycle", []File{base, input(b, a, c, "", Spawn), input(c, a, b, "", Spawn)}, b, "cycle"},
		{"self", []File{base, input(b, a, b, "", Spawn)}, b, "cycle"},
		{"below cycle", []File{base, input(b, a, c, "", Spawn), input(c, a, b, "", Spawn), input(d, a, b, "", Guardian)}, d, "unresolved_ancestor"},
		{"cross", []File{base, branch, input(c, a, d, "", Guardian)}, c, "root_conflict"},
		{"contradiction", []File{base, task, input(b, a, c, "", Spawn), guard}, b, "conflicting_headers"},
		{"broken ancestor", []File{base, task, input(b, a, c, "", Spawn), guard}, c, "unresolved_ancestor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 25; i++ {
				result := resolve(tc.files)
				if result.Nodes[tc.badID].Issue != tc.reason || result.Groups[a].Bytes != 100 {
					t.Fatalf("%+v", result.Nodes[tc.badID])
				}
			}
		})
	}
}
