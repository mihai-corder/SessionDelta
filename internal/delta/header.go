package delta

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
)

const MaxHeader = 256 << 10
const maxCompressed = 512 << 10

var uuid = regexp.MustCompile("^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

type Kind string

const (
	Main     Kind = "main"
	Spawn    Kind = "spawn"
	Guardian Kind = "guardian"
)

// Only these values can escape the header reader. No session payload, source
// text, paths, or user-provided instructions go into the cache.
type Header struct {
	ID, Root, Parent, Fork string
	Kind                   Kind
	Start                  time.Time
}

type payload struct {
	ID        string
	Root      string `json:"session_id"`
	Parent    string `json:"parent_thread_id"`
	Fork      string `json:"forked_from_id"`
	Source    json.RawMessage
	Timestamp string
}

func newDecoder() (*zstd.Decoder, error) {
	return zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true),
		zstd.WithDecoderMaxWindow(128<<20), zstd.WithDecoderMaxMemory(128<<20), zstd.WithDecodeBuffersBelow(0))
}

// Decode only enough blocks to find the first line. A buffered read or
// compressed block may span the delimiter. Never parse the remainder.
func readHeader(in io.Reader, compressed bool, dec *zstd.Decoder) (Header, string) {
	return readInto(in, compressed, dec, make([]byte, MaxHeader))
}

func readInto(in io.Reader, compressed bool, dec *zstd.Decoder, buf []byte) (Header, string) {
	if compressed {
		if dec == nil || dec.Reset(io.LimitReader(in, maxCompressed)) != nil {
			return Header{}, "zstd_error"
		}
		defer dec.Reset(nil)
		in = dec
	}
	used := 0
	defer func() { clear(buf[:used]) }()
	for used < MaxHeader {
		end := min(used+4096, MaxHeader)
		n, err := in.Read(buf[used:end])
		start := used
		used += n
		if nl := bytes.IndexByte(buf[start:used], '\n'); nl >= 0 {
			return parseHeader(buf[:start+nl])
		}
		if used == MaxHeader {
			break
		}
		if err == io.EOF {
			return Header{}, "incomplete_header"
		}
		if err != nil || n == 0 {
			if compressed {
				return Header{}, "zstd_error"
			}
			return Header{}, "read_error"
		}
	}
	return Header{}, "header_limit"
}

func parseHeader(line []byte) (Header, string) {
	// Decode the common, flat envelope once. Skip instruction text and
	// unknown fields instead of copying and reparsing the entire payload.
	var event struct {
		Type    string
		Payload *struct {
			payload
			Meta json.RawMessage
		}
	}
	if json.Unmarshal(line, &event) != nil || event.Type != "session_meta" {
		return Header{}, "unexpected_header"
	}
	if event.Payload == nil {
		return Header{}, "invalid_payload"
	}
	p := event.Payload.payload
	if event.Payload.Meta != nil {
		p = payload{}
		if json.Unmarshal(event.Payload.Meta, &p) != nil {
			return Header{}, "invalid_payload"
		}
	}
	h := Header{ID: strings.ToLower(p.ID), Root: strings.ToLower(p.Root), Parent: strings.ToLower(p.Parent), Fork: strings.ToLower(p.Fork)}
	if !uuid.MatchString(h.ID) {
		return Header{}, "invalid_id"
	}
	h.Start, _ = time.Parse(time.RFC3339Nano, p.Timestamp)
	for _, id := range []string{h.Root, h.Parent, h.Fork} {
		if id != "" && !uuid.MatchString(id) {
			// Keep the verified thread available for coverage diagnostics.
			// No untrusted reference may enter the cache or the local view.
			return Header{ID: h.ID, Start: h.Start}, "invalid_reference"
		}
	}
	if h.Root == "" {
		return h, "missing_root_id"
	}
	var source string
	if json.Unmarshal(p.Source, &source) == nil {
		switch source {
		case "vscode", "cli", "exec", "mcp", "appServer", "app_server":
			h.Kind = Main
			if h.Parent != "" || h.ID != h.Root {
				return h, "inconsistent_main"
			}
			return h, ""
		}
		return h, "unknown_source"
	}
	var from struct {
		Sub json.RawMessage `json:"subagent"`
	}
	if json.Unmarshal(p.Source, &from) != nil || len(from.Sub) == 0 {
		return h, "unknown_source"
	}
	var sub struct {
		Spawn *struct {
			Parent string `json:"parent_thread_id"`
		} `json:"thread_spawn"`
		Other string
	}
	if !bytes.HasPrefix(from.Sub, []byte{'"'}) {
		if json.Unmarshal(from.Sub, &sub) != nil {
			return h, "unknown_subagent"
		}
	} else if json.Unmarshal(from.Sub, &sub.Other) != nil {
		return h, "unknown_subagent"
	}
	switch {
	case sub.Spawn != nil && sub.Other == "":
		h.Kind = Spawn
		nested := strings.ToLower(sub.Spawn.Parent)
		if nested != "" && !uuid.MatchString(nested) {
			return h, "invalid_reference"
		}
		if h.Parent != "" && nested != "" && h.Parent != nested {
			return h, "parent_conflict"
		}
		if h.Parent == "" {
			h.Parent = nested
		}
	case sub.Spawn == nil && (sub.Other == "guardian" || sub.Other == "guardian_assessment"):
		h.Kind = Guardian
	default:
		return h, "unknown_subagent"
	}
	if h.Parent == "" {
		return h, "missing_parent_id"
	}
	return h, ""
}
