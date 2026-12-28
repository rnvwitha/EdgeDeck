package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

// NOTIFYICONDATAW layout for both supported 64-bit targets.
type trayData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

const (
	trayMessage  = 0x8000 + 810
	showExisting = trayMessage + 1
	menuOpen     = 1
	menuToggle   = 2
	menuQuit     = 3
)

var (
	notify                               = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	showWindow                           = user.NewProc("ShowWindow")
	tray                                 trayData
	inTray, trayReady, closing, notified bool
	taskbarCreated                       uintptr
)

func setTip() {
	s := "EdgeDeck · Active"
	if cfg.Paused {
		s = "EdgeDeck · Paused"
	} else if !registered {
		s = "EdgeDeck · Key unavailable"
	} else if cfg.TestOnly {
		s = "EdgeDeck · Test only"
	}
	copy(tray.Tip[:], windows.StringToUTF16(s))
}
func shellNotify(action uintptr, d *trayData) bool {
	ok, _, _ := notify.Call(action, uintptr(unsafe.Pointer(d)))
	return ok != 0
}
func addTray() {
	if tray.Icon == 0 {
		module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		icon, _, _ := user.NewProc("LoadIconW").Call(module, 1)
		if icon == 0 {
			icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
		}
		tray = trayData{Size: uint32(unsafe.Sizeof(tray)), Window: hwnd, ID: 1, Flags: 7, Callback: trayMessage, Icon: icon}
		taskbarCreated, _, _ = user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	}
	setTip()
	trayReady = shellNotify(0, &tray) // NIM_ADD
	if !trayReady {
		// Never leave an invisible app without a way to quit.
		inTray = false
		showWindow.Call(hwnd, 5)
	}
}
func updateTray() {
	if trayReady {
		setTip()
		if !shellNotify(1, &tray) {
			addTray()
		}
	}
}
func removeTray() {
	if trayReady {
		shellNotify(2, &tray)
		trayReady = false
	}
}
func hideToTray() bool {
	updateTray()
	if !trayReady {
		return false
	}
	studioStroke = Stroke{}
	inTray = true
	showWindow.Call(hwnd, 0)
	if !notified {
		info := tray
		info.Flags = 16 // NIF_INFO
		info.InfoFlags = 1
		copy(info.Title[:], windows.StringToUTF16("EdgeDeck is still running"))
		copy(info.Info[:], windows.StringToUTF16("Use the tray icon to reopen, pause or quit EdgeDeck."))
		shellNotify(1, &info)
		notified = true
	}
	return true
}
func showStudio() {
	inTray = false
	if iconic, _, _ := user.NewProc("IsIconic").Call(hwnd); iconic != 0 {
		showWindow.Call(hwnd, 9)
	} else {
		showWindow.Call(hwnd, 5)
	}
	user.NewProc("SetForegroundWindow").Call(hwnd)
}
func openExisting() {
	other, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(wide("webview"))), uintptr(unsafe.Pointer(wide("EdgeDeck"))))
	if other == 0 {
		alert("EdgeDeck is starting. Try the tray icon in a moment.")
		return
	}
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(other, uintptr(unsafe.Pointer(&pid)))
	if pid != 0 {
		user.NewProc("AllowSetForegroundWindow").Call(uintptr(pid))
	}
	post.Call(other, showExisting, 0, 0)
}
func trayMenu() {
	menu, _, _ := user.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user.NewProc("DestroyMenu").Call(menu)
	item := func(id uintptr, name string) {
		user.NewProc("AppendMenuW").Call(menu, 0, id, uintptr(unsafe.Pointer(wide(name))))
	}
	item(menuOpen, "Open EdgeDeck")
	if cfg.Paused {
		item(menuToggle, "Resume gestures")
	} else {
		item(menuToggle, "Pause gestures")
	}
	user.NewProc("AppendMenuW").Call(menu, 0x800, 0, 0)
	item(menuQuit, "Quit EdgeDeck")
	p := cursor()
	user.NewProc("SetForegroundWindow").Call(hwnd)
	command, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	post.Call(hwnd, 0, 0, 0)
	switch command {
	case menuOpen:
		showStudio()
	case menuToggle:
		c := cfg
		c.Paused = !c.Paused
		if _, err := configure(c); err != nil {
			alert(err.Error())
			return
		}
		send(map[string]any{"Paused": cfg.Paused, "Warning": startupMessage})
	case menuQuit:
		closing = true
		post.Call(hwnd, 0x10, 0, 0)
	}
}
