// Command preview prints only synthetic data for offline UI tests.
package main

import (
	"encoding/json"
	"github.com/mihai-corder/sessiondelta/internal/desk"
	"os"
)

func main() {
	samples := map[string]desk.Data{}
	for _, key := range []string{"demo", "archive", "shared"} {
		samples[key] = desk.Demo(key).Data
	}
	if err := json.NewEncoder(os.Stdout).Encode(samples); err != nil {
		panic(err)
	}
}
