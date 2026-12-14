package main

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
	"github.com/mihai-corder/sessiondelta/internal/desk"
)

// The monitor is owned by one event loop, including ticks and all commands.
type monitor struct {
	model   *desk.Model
	scanner *delta.Scanner
	ticker  *time.Ticker
	tray    *trayIcon
}

func newMonitor() *monitor {
	return &monitor{model: desk.Demo("demo")}
}
func (a *monitor) sample() bool {
	if a.scanner == nil || a.model.Paused {
		return false
	}
	if a.model.Add(a.scanner.Scan()) && !a.model.Muted {
		a.tray.notify()
	}
	return true
}
func (a *monitor) stopScanner() {
	if a.ticker != nil {
		a.ticker.Stop()
	}
	if a.scanner != nil {
		a.scanner.Close()
		a.scanner = nil
	}
}
func (a *monitor) Get() desk.Data {
	return a.model.Data
}
func (a *monitor) Home() string {
	if s := os.Getenv("CODEX_HOME"); s != "" {
		return s
	}
	u, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(u, ".codex")
}
func (a *monitor) Connect(path string, metadata, titles bool) error {
	opt := delta.Options{Home: path, Metadata: metadata, Titles: titles && metadata}
	scanner, e := delta.NewScanner(opt)
	if e != nil {
		return e
	}
	s := scanner.Scan()
	if s.Warnings["no_session_directory"] > 0 || s.Warnings["home_unavailable"] > 0 {
		scanner.Close()
		return errors.New("no_session_directory")
	}
	a.stopScanner()
	a.model = desk.New("local", opt)
	a.scanner = scanner
	a.model.Add(s)
	if a.ticker != nil {
		a.ticker.Reset(delta.Interval)
	}
	return nil
}
func (a *monitor) Example(mode string) {
	a.stopScanner()
	a.model = desk.Demo(mode)
}
func (a *monitor) Pause() {
	if a.scanner == nil {
		return
	}
	a.model.Paused = !a.model.Paused
	if !a.model.Paused {
		a.model.ResetWindow()
		a.model.Add(a.scanner.Scan())
		if a.ticker != nil {
			a.ticker.Reset(delta.Interval)
		}
	} else if a.ticker != nil {
		a.ticker.Stop()
	}
}
func (a *monitor) Mute() {
	a.model.Muted = !a.model.Muted
}

// Rules apply at the next sample. A captured incident retains its own limits.
func (a *monitor) Rules(growth int64, low uint64) error {
	// Patch only the field changed by this control. Two consecutive edits
	// can arrive before the UI has received the first update.
	if growth == 0 && low == 0 {
		return errors.New("invalid_limits")
	}
	if growth == 0 {
		growth = a.model.GrowthMiB
	}
	if low == 0 {
		low = a.model.LowGiB
	}
	if a.scanner == nil || growth < 128 || growth > 16384 || low < 1 || low > 256 {
		return errors.New("invalid_limits")
	}
	a.model.Configure(desk.Limits{GrowthMiB: growth, LowGiB: low})
	return nil
}
