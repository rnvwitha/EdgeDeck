package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var hud, brush, font uintptr
var message string
var gdi = windows.NewLazySystemDLL("gdi32.dll")

func setupHUD() {
	// Nonactivating, click-through feedback. Keep foreground focus for shortcuts.
	hud, _, _ = user.NewProc("CreateWindowExW").Call(0x080000a8, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80000000, 0, 0, 350, 48, 0, 0, 0, 0)
	if hud == 0 {
		return
	}
	brush, _, _ = gdi.NewProc("CreateSolidBrush").Call(0x251b19)
	font, _, _ = gdi.NewProc("CreateFontW").Call(18, 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	subclass.Call(hud, windows.NewCallback(paintHUD), 1, 0)
}
func paintHUD(h, msg, w, l, id, data uintptr) uintptr {
	if msg == 15 {
		var paint [12]uint64
		dc, _, _ := user.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&paint[0])))
		box := rect{0, 0, 350, 48}
		user.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&box)), brush)
		gdi.NewProc("SetBkMode").Call(dc, 1)
		gdi.NewProc("SetTextColor").Call(dc, 0xffd5c4)
		gdi.NewProc("SelectObject").Call(dc, font)
		user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(wide(message))), ^uintptr(0), uintptr(unsafe.Pointer(&box)), 0x25)
		user.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&paint[0])))
		return 0
	}
	r, _, _ := next.Call(h, msg, w, l)
	return r
}
func toast(s string) {
	if !cfg.HUD || hud == 0 {
		return
	}
	message = s
	m := live.monitor
	user.NewProc("SetWindowPos").Call(hud, ^uintptr(0), uintptr((m.L+m.R)/2-175), uintptr(m.T+54), 350, 48, 0x50)
	user.NewProc("InvalidateRect").Call(hud, 0, 0)
	timer.Call(hwnd, hudTimer, 1050, 0)
}
