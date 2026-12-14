package main

import (
	"os"
	"runtime"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Keep the tray message loop separate from WebView2. All shell operations
// run on the owning OS thread, including deletion during shutdown.
var user = windows.NewLazySystemDLL("user32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")
var post = user.NewProc("PostMessageW")
var notifyIcon = shell.NewProc("Shell_NotifyIconW")

const (
	wmDestroy = 2
	wmClose   = 16
	wmTray    = 0x8001
	wmAlert   = 0x8002
)

type trayIcon struct {
	active   atomic.Bool
	hwnd     uintptr
	finished chan struct{}
}
type windowClass struct {
	Size, Style                   uint32
	Proc                          uintptr
	ExtraClass, ExtraWindow       int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
	SmallIcon                     uintptr
}
type shellData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, StateMask   uint32
	Info               [256]uint16
	Timeout            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               windows.GUID
	BalloonIcon        uintptr
}

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func chars(d []uint16, s string) { v, _ := windows.UTF16FromString(s); copy(d, v) }

func startTray(command func(int)) *trayIcon {
	t := &trayIcon{finished: make(chan struct{})}
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(t.finished)
		className := wide("SessionDeltaTrayWindow")
		module, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
		taskbar, _, _ := user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
		data := shellData{ID: 1, Flags: 7, Message: wmTray}
		data.Size = uint32(unsafe.Sizeof(data))
		chars(data.Tip[:], "SessionDelta · 单击打开，右击管理")
		register := func() {
			ok, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&data)))
			t.active.Store(ok != 0)
		}
		proc := func(hwnd, msg, w, l uintptr) uintptr {
			switch msg {
			case wmTray:
				switch l {
				case 0x202:
					go command(1)
				case 0x205:
					if id := trayMenu(hwnd); id > 0 {
						go command(id)
					}
				case 0x405:
					go command(5)
				}
			case wmAlert:
				alert := data
				alert.Flags = 0x10
				alert.InfoFlags = 1
				chars(alert.Title[:], "SessionDelta · 存储提醒")
				chars(alert.Info[:], "检测到持续增长或卷空间不足。点击查看监测事件。")
				notifyIcon.Call(1, uintptr(unsafe.Pointer(&alert)))
			case wmDestroy:
				t.active.Store(false)
				notifyIcon.Call(2, uintptr(unsafe.Pointer(&data)))
				user.NewProc("PostQuitMessage").Call(0)
			case taskbar:
				if data.Window != 0 {
					register()
				}
			default:
				r, _, _ := user.NewProc("DefWindowProcW").Call(hwnd, msg, w, l)
				return r
			}
			return 0
		}
		cls := windowClass{Instance: module, Name: className, Proc: windows.NewCallback(proc)}
		cls.Size = uint32(unsafe.Sizeof(cls))
		atom, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&cls)))
		if atom == 0 {
			close(ready)
			return
		}
		defer user.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(className)), module)
		t.hwnd, _, _ = user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, 0, module, 0)
		if t.hwnd == 0 {
			close(ready)
			return
		}
		filename, _ := os.Executable()
		data.Window = t.hwnd
		data.Icon, _, _ = shell.NewProc("ExtractIconW").Call(module, uintptr(unsafe.Pointer(wide(filename))), 0)
		if data.Icon <= 1 {
			data.Icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
		} else {
			defer user.NewProc("DestroyIcon").Call(data.Icon)
		}
		register()
		close(ready)
		var message [8]uintptr
		for {
			value, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&message[0])), 0, 0, 0)
			if int32(value) <= 0 {
				break
			}
			user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&message[0])))
			user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message[0])))
		}
	}()
	<-ready
	return t
}
func trayMenu(hwnd uintptr) int {
	menu, _, _ := user.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return 0
	}
	defer user.NewProc("DestroyMenu").Call(menu)
	for i, s := range []string{"显示 SessionDelta", "暂停 / 继续本机监测", "静音 / 恢复提醒", "完全退出"} {
		if i == 3 {
			user.NewProc("AppendMenuW").Call(menu, 0x800, 0, 0)
		}
		user.NewProc("AppendMenuW").Call(menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(wide(s))))
	}
	var point [2]int32
	user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point[0])))
	user.NewProc("SetForegroundWindow").Call(hwnd)
	id, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(point[0]), uintptr(point[1]), 0, hwnd, 0)
	post.Call(hwnd, 0, 0, 0)
	return int(id)
}
func (t *trayIcon) notify() {
	if t != nil && t.active.Load() {
		post.Call(t.hwnd, wmAlert, 0, 0)
	}
}
func (t *trayIcon) close() {
	if t != nil && t.hwnd != 0 {
		post.Call(t.hwnd, wmClose, 0, 0)
		<-t.finished
	}
}
