package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mihai-corder/sessiondelta/internal/desk"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	rt "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed dist/.keep dist/*
var assets embed.FS

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	send    *json.Encoder
	replies chan response
	events  atomic.Bool
}

func (a *App) start(ctx context.Context) {
	a.ctx = ctx
	reader := json.NewDecoder(os.Stdin)
	for {
		var r response
		if reader.Decode(&r) != nil {
			close(a.replies)
			rt.Quit(ctx)
			return
		}
		switch r.Event {
		case "":
			a.replies <- r
		case "show", "open-events":
			if rt.WindowIsMinimised(ctx) {
				rt.WindowUnminimise(ctx)
			}
			rt.WindowShow(ctx)
			if r.Event == "open-events" {
				rt.EventsEmit(ctx, r.Event)
			}
		case "sample":
			rt.EventsEmit(ctx, "sample")
		}
	}
}

// One outstanding call at a time; notifications are handled independently.
func (a *App) call(q request) (*desk.Data, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.send.Encode(q) != nil {
		return nil, errors.New("disconnected")
	}
	r, ok := <-a.replies
	if !ok {
		return nil, errors.New("disconnected")
	}
	if r.Failure != "" {
		return nil, errors.New(r.Failure)
	}
	return r.Data, nil
}
func (a *App) Get() (*desk.Data, error) {
	data, err := a.call(request{Op: "get"})
	if err == nil && a.events.Swap(false) {
		rt.EventsEmit(a.ctx, "open-events")
	}
	return data, err
}
func (a *App) Home() string { return (&monitor{}).Home() }
func (a *App) Choose() (string, error) {
	return rt.OpenDirectoryDialog(a.ctx, rt.OpenDialogOptions{Title: "选择 Codex 数据目录（包含 sessions）"})
}
func (a *App) Connect(path string, metadata, titles bool) error {
	_, err := a.call(request{Op: "connect", Path: path, Metadata: metadata, Titles: titles})
	return err
}
func (a *App) Example(mode string) error {
	_, err := a.call(request{Op: "example", Path: mode})
	return err
}
func (a *App) Pause() error { _, err := a.call(request{Op: "pause"}); return err }
func (a *App) Mute() error  { _, err := a.call(request{Op: "mute"}); return err }
func (a *App) Rules(growth int64, low uint64) error {
	_, err := a.call(request{Op: "rules", Growth: growth, Low: low})
	return err
}
func (a *App) Background() error {
	_, err := a.call(request{Op: "background"})
	if err == nil {
		rt.Quit(a.ctx)
	}
	return err
}

// An unresponsive WebView must never pin a detached panel or block
// a later restore. Only the disposable panel exits, after an explicit
// close request. The tray host owns all samples and scanning handles.
func closing(context.Context) bool {
	time.AfterFunc(5*time.Second, func() { os.Exit(0) })
	return false
}
func runPanel(events bool) {
	app := &App{send: json.NewEncoder(os.Stdout), replies: make(chan response, 1)}
	os.Stdout = os.Stderr // reserve the inherited pipe for protocol frames only
	app.events.Store(events)
	data, _ := fs.Sub(assets, "dist")
	base, err := os.UserCacheDir()
	if err != nil {
		os.Exit(1)
	}
	err = wails.Run(&options.App{
		Title: "SessionDelta", Width: 1290, Height: 830, MinWidth: 930, MinHeight: 630,
		Frameless: true, BackgroundColour: options.NewRGB(246, 248, 249),
		AssetServer: &assetserver.Options{Assets: data},
		OnStartup:   app.start, OnBeforeClose: closing,
		Bind:    []interface{}{app},
		Windows: &windows.Options{Theme: windows.Light, WebviewUserDataPath: filepath.Join(base, "SessionDelta", "WebView2-v3"), WindowClassName: "SessionDeltaRC3", DisablePinchZoom: true},
	})
	if err != nil {
		os.Exit(1)
	}
}
