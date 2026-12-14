package delta

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRejectNonIdentifierTextBeforeCaching(t *testing.T) {
	for _, field := range []string{"session_id", "parent_thread_id", "forked_from_id"} {
		t.Run(field, func(t *testing.T) {
			meta := map[string]string{"id": a, "session_id": a, "source": "cli", field: "SD_CANARY_not_an_id\n\u001b[1m"}
			line, _ := json.Marshal(map[string]any{"type": "session_meta", "payload": meta})
			h, issue := parseHeader(line)
			if issue != "invalid_reference" || h.ID != a {
				t.Fatal("expected unresolved, identified thread")
			}
			f := File{Head: h, Issue: issue}
			s := shot(0, 20*GiB, f)
			for _, local := range []bool{false, true} {
				report, err := (&View{Local: local, Detail: true}).Render(s, Result{})
				raw, _ := json.Marshal([]any{report, h})
				if err != nil || bytes.Contains(bytes.ToLower(raw), []byte("sd_canary")) {
					t.Fatal("invalid reference reached cache or view")
				}
			}
		})
	}
}

func FuzzHeaderProjection(f *testing.F) {
	f.Add(record(a, a, "", "", Main))
	f.Add(record(b, a, a, "", Spawn))
	f.Add([]byte("{}\n"))
	f.Fuzz(func(t *testing.T, line []byte) {
		if len(line) > MaxHeader {
			t.Skip()
		}
		h, issue := parseHeader(line)
		for _, id := range []string{h.ID, h.Parent, h.Root, h.Fork} {
			if id != "" && !uuid.MatchString(id) {
				t.Fatal("unvalidated identifier")
			}
		}
		if issue == "" && (h.ID == "" || h.Root == "" || h.Kind == "") {
			t.Fatal("invalid assignment")
		}
		if strings.ContainsAny(issue, "\r\n\t") || len(issue) > 40 {
			t.Fatal("unexpected reason")
		}
	})
}
