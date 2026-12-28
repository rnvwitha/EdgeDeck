package main

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var user = windows.NewLazySystemDLL("user32.dll")
var kernel = windows.NewLazySystemDLL("kernel32.dll")
var getKey = user.NewProc("GetAsyncKeyState")
var sendInput = user.NewProc("SendInput")
var getForeground = user.NewProc("GetForegroundWindow")

func application() string {
	var pid uint32
	window, _, _ := getForeground.Call()
	user.NewProc("GetWindowThreadProcessId").Call(window, uintptr(unsafe.Pointer(&pid)))
	p, err := windows.OpenProcess(0x1000, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(p)
	var b [1024]uint16
	n := uint32(len(b))
	ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(uintptr(p), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(b[:n]))
}

// INPUT contains a union sized for MOUSEINPUT, even for keyboard events.
type input struct {
	Kind, Padding      uint32
	VK, Scan           uint16
	Flags, Time, Align uint32
	Extra, Unused      uintptr
}

func down(v uintptr) bool { x, _, _ := getKey.Call(v); return x&0x8000 != 0 }

func perform(id string) {
	if id == "brighter" || id == "dimmer" {
		n := 5
		if id == "dimmer" {
			n = -n
		}
		select {
		case brightness <- n:
		default:
		}
		return
	}
	action, ok := resolve(id)
	if !ok || len(action.Keys) == 0 {
		return
	}
	for _, k := range []uintptr{ctrl, shift, alt, win, 92} {
		if down(k) {
			toast("Release modifier keys to use gestures")
			return
		}
	}
	var events []input
	for _, k := range action.Keys {
		ev := input{Kind: 1, VK: uint16(k)}
		if k >= 33 && k <= 46 || k >= 173 && k <= 179 || k == win {
			ev.Flags = 1
		}
		events = append(events, ev)
	}
	for i := len(events) - 1; i >= 0; i-- {
		release := events[i]
		release.Flags |= 2
		events = append(events, release)
	}
	sent, _, _ := sendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(input{}))
	if int(sent) != len(events) {
		toast("Windows blocked this shortcut")
	}
}

// Coalesce rail pulses while WMI is busy. Only an integer is interpolated
// into this fixed command. It never runs text from profiles or the webview.
var brightness = make(chan int, 32)

func brightnessWorker() {
	sys, err := windows.GetSystemDirectory()
	for delta := range brightness {
		time.Sleep(65 * time.Millisecond)
		for len(brightness) > 0 {
			delta += <-brightness
		}
		if delta == 0 {
			continue
		}
		script := fmt.Sprintf(`$ErrorActionPreference='Stop'
$b=Get-CimInstance -Namespace root/wmi -ClassName WmiMonitorBrightness | Where-Object Active | Select-Object -First 1
if(!$b){exit 1}
$m=Get-CimInstance -Namespace root/wmi -ClassName WmiMonitorBrightnessMethods | Where-Object InstanceName -eq $b.InstanceName
$level=[byte][Math]::Min(100,[Math]::Max(5,[int]$b.CurrentBrightness+(%d)))
$r=Invoke-CimMethod -InputObject $m -MethodName WmiSetBrightness -Arguments @{Timeout=[uint32]0;Brightness=$level}
if($r.ReturnValue -ne 0){exit 1}`, delta)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		cmd := exec.CommandContext(ctx, filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		failed := err != nil || cmd.Run() != nil
		cancel()
		if failed {
			view.Dispatch(func() { toast("Brightness unavailable on this display") })
		}
	}
}
