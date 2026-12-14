package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/delta"
	"github.com/mihai-corder/sessiondelta/internal/desk"
	"golang.org/x/sys/windows"
)

// The UI runs from the same executable. Only its two inherited anonymous
// pipes carry requests and results. The named wake event carries no data.
type request struct {
	Op, Path         string
	Metadata, Titles bool
	Growth           int64
	Low              uint64
}
type response struct {
	Event, Failure string
	Data           *desk.Data
}

func (a *monitor) apply(q request) (response, bool) {
	var err error
	switch q.Op {
	case "get":
		return response{Data: &a.model.Data}, false
	case "background":
		if a.tray == nil || !a.tray.active.Load() {
			return response{Failure: "no_tray"}, false
		}
		return response{}, false
	case "connect":
		err = a.Connect(q.Path, q.Metadata, q.Titles)
	case "example":
		a.Example(q.Path)
	case "pause":
		a.Pause()
	case "mute":
		a.Mute()
	case "rules":
		err = a.Rules(q.Growth, q.Low)
	default:
		return response{Failure: "unknown_action"}, false
	}
	if err != nil {
		return response{Failure: err.Error()}, false
	}
	return response{}, true
}

type panel struct {
	send     *json.Encoder
	detached bool
	exited   chan error
}

func launch(in chan<- request, events bool) (*panel, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	arg := "--panel"
	if events {
		arg = "--events"
	}
	cmd := exec.Command(exe, arg)
	to, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	from, err := cmd.StdoutPipe()
	if err != nil {
		to.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		to.Close()
		from.Close()
		return nil, err
	}
	p := &panel{send: json.NewEncoder(to), exited: make(chan error, 1)}
	go func() {
		reader := json.NewDecoder(from)
		for {
			var q request
			if reader.Decode(&q) != nil {
				break
			}
			in <- q
		}
		to.Close()
		p.exited <- cmd.Wait()
	}()
	return p, nil
}

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--panel" || os.Args[1] == "--events") {
		runPanel(os.Args[1] == "--events")
		return
	}
	wake, err := windows.CreateEvent(nil, 0, 0, wide("Local\\SessionDelta-CBF7F87E-17CD-44F6-AE1E-21810776240F"))
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		windows.SetEvent(wake)
		windows.CloseHandle(wake)
		return
	}
	if err != nil {
		return
	}
	defer windows.CloseHandle(wake)
	actions := make(chan int, 16)
	go func() {
		for {
			if result, err := windows.WaitForSingleObject(wake, windows.INFINITE); err != nil || result != windows.WAIT_OBJECT_0 {
				return
			}
			actions <- 1
		}
	}()
	a := newMonitor()
	a.ticker = time.NewTicker(delta.Interval)
	a.ticker.Stop()
	a.tray = startTray(func(id int) { actions <- id })
	defer a.tray.close()
	defer a.stopScanner()
	requests := make(chan request)
	var ui *panel
	var exited <-chan error
	reopen := 0
	actions <- 1
	for {
		event := ""
		select {
		case id := <-actions:
			switch id {
			case 1, 5:
				if ui == nil {
					ui, err = launch(requests, id == 5)
					if err != nil {
						return
					}
					exited = ui.exited
				} else if ui.detached {
					reopen = id
				} else if id == 5 {
					event = "open-events"
				} else {
					event = "show"
				}
			case 2:
				a.Pause()
				event = "sample"
			case 3:
				a.Mute()
				event = "sample"
			case 4:
				return // EOF also closes a visible panel.
			}
		case err := <-exited:
			// Normal X closes both processes. After an unexpected UI exit,
			// a live monitor can be reopened from the tray.
			if !ui.detached && (err == nil || a.scanner == nil || !a.tray.active.Load()) {
				return
			}
			ui = nil
			exited = nil
			if reopen != 0 {
				id := reopen
				reopen = 0
				go func() { actions <- id }()
			}
		case q := <-requests:
			reply, changed := a.apply(q)
			if ui.send.Encode(reply) == nil && q.Op == "background" && reply.Failure == "" {
				ui.detached = true
			}
			if changed {
				event = "sample"
			}
		case <-a.ticker.C:
			if a.sample() {
				event = "sample"
			}
		}
		if event != "" && ui != nil && !ui.detached {
			_ = ui.send.Encode(response{Event: event})
		}
	}
}
