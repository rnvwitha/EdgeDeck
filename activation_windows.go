package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	vkLeftAlt = 0xa4
	startAlt  = 0x8000 + 820
	endAlt    = startAlt + 1
	cancelAlt = startAlt + 2
)

var (
	setHook                 = user.NewProc("SetWindowsHookExW")
	removeHook              = user.NewProc("UnhookWindowsHookEx")
	nextHook                = user.NewProc("CallNextHookEx")
	post                    = user.NewProc("PostMessageW")
	keyboardHook, mouseHook uintptr
	altKeyState             altState
	path                    cursorPath
	keyboardCallback        = windows.NewCallback(altInput)
	mouseCallback           = windows.NewCallback(pointerInput)
)

func hook(kind, callback uintptr) uintptr {
	module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	handle, _, _ := setHook.Call(kind, callback, module, 0)
	return handle
}
func unhook(handle *uintptr) {
	if *handle != 0 {
		old := *handle
		*handle = 0
		removeHook.Call(old)
	}
}
func unregister() {
	if registered && keyboardHook == 0 {
		user.NewProc("UnregisterHotKey").Call(hwnd, hotID)
	}
	registered = false
	unhook(&keyboardHook)
	altKeyState = altState{}
}
func register() {
	unregister()
	if cfg.Paused {
		return
	}
	if cfg.Key == leftAlt {
		keyboardHook = hook(13, keyboardCallback) // WH_KEYBOARD_LL
		registered = keyboardHook != 0
		if !registered {
			startupMessage = "Left Alt is unavailable. Select a function key in Settings."
		}
		return
	}
	ok, _, _ := user.NewProc("RegisterHotKey").Call(hwnd, hotID, 0x4000, uintptr(111+cfg.Key))
	registered = ok != 0
	if !registered {
		startupMessage = "Activation key unavailable. Choose another key in Settings."
	}
}
func pressed() bool {
	if cfg.Key == leftAlt {
		return altKeyState.armed
	}
	return down(uintptr(111 + cfg.Key))
}

// Prefix of KBDLLHOOKSTRUCT. We only distinguish physical Left Alt, other
// key presses (cancel a pending hold), and injected input (ignore it).
type keyEvent struct{ vk, scan, flags uint32 }

func altInput(code, msg uintptr, k *keyEvent) uintptr {
	if code == 0 && keyboardHook != 0 && k.flags&0x10 == 0 {
		up := k.flags&0x80 != 0
		switch {
		case k.vk == vkLeftAlt && !up:
			if altKeyState.physical && altKeyState.claimed {
				return 1
			}
			if altKeyState.begin(down(ctrl) || down(shift) || down(win) || down(92) || down(0xa5)) {
				post.Call(hwnd, startAlt, 0, 0)
			}
		case k.vk == vkLeftAlt && up:
			// A stationary top button in Screen mode can finish without any move.
			if altKeyState.armed && live.held && cfg.Screen && isTop(live.stroke.Zone) {
				claimAlt()
			}
			finish, consumed := altKeyState.release()
			if finish {
				post.Call(hwnd, endAlt, 0, 0)
			}
			if consumed {
				return 1
			}
		case !up && altKeyState.cancel():
			post.Call(hwnd, cancelAlt, 0, 0)
		}
	}
	r, _, _ := nextHook.Call(0, code, msg, uintptr(unsafe.Pointer(k)))
	return r
}
func isTop(z string) bool { return z == "top1" || z == "top2" || z == "top3" }

// Mask Windows' bare-Alt menu behavior with an unassigned virtual key,
// then release the modifier before emitting any assigned commands. Never
// synthesize Alt-down to restore a hold, which could leave Alt stuck.
func claimAlt() bool {
	if cfg.Key != leftAlt || altKeyState.claimed || !altKeyState.armed {
		return true
	}
	events := [...]input{{Kind: 1, VK: 0xe8}, {Kind: 1, VK: 0xe8, Flags: 2}, {Kind: 1, VK: vkLeftAlt, Flags: 2}}
	n, _, _ := sendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(input{}))
	altKeyState.claimed = n == uintptr(len(events))
	return altKeyState.claimed
}
func lockPointer() bool {
	if !cfg.LockCursor {
		return true
	}
	var p xy
	if ok, _, _ := user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p))); ok == 0 {
		return false
	}
	path = cursorPath{anchor: p, position: p, bounds: live.monitor}
	mouseHook = hook(14, mouseCallback) // WH_MOUSE_LL
	return mouseHook != 0
}
func unlockPointer() { unhook(&mouseHook) }

// MSLLHOOKSTRUCT begins with POINT. This callback runs on the UI thread.
// Never block clicks or scrolling. Releasing the key lets movement through
// immediately, even before the hold timer processes cleanup.
func pointerInput(code, msg uintptr, p *xy) uintptr {
	if code == 0 && msg == 0x200 && mouseHook != 0 && live.held && !live.blocked && pressed() {
		if cfg.Screen {
			path.move(*p)
		}
		return 1
	}
	r, _, _ := nextHook.Call(0, code, msg, uintptr(unsafe.Pointer(p)))
	return r
}
