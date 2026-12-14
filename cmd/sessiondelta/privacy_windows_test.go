package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestInvalidArgumentsDoNotEchoPrivateStrings(t *testing.T) {
	for _, args := range [][]string{
		{"scan", "--top", "SD_CANARY"},
		{"scan", "--SD_CANARY"},
		{"scan", "--home", "SD_CANARY"},
		{"watch", "--samples", "SD_CANARY"},
		{"scan", "--search", "SD_CANARY"},
		{"scan", "--metadata", "--titles", "--find", "SD_CANARY"},
	} {
		var buf bytes.Buffer
		if run(args, &buf, &buf) == 0 || strings.Contains(buf.String(), "SD_CANARY") {
			t.Fatal("argument echoed or accepted")
		}
	}
}
