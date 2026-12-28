package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	wv "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

//go:embed ui/*
var resources embed.FS
var view wv.WebView
var hwnd uintptr
var cfg = defaults()
var practice Stroke
var configFile string
var startupMessage string
var registered bool
var live struct {
	held, blocked, seen   bool
	profile               int
	handle                uintptr
	pad                   *touchDevice
	last                  Point
	stroke                Stroke
	monitor               rect
	lastPaint, lastAction time.Time
}
var comctl = windows.NewLazySystemDLL("comctl32.dll")
var subclass = comctl.NewProc("SetWindowSubclass")
var next = comctl.NewProc("DefSubclassProc")
var timer = user.NewProc("SetTimer")
var killTimer = user.NewProc("KillTimer")

const hotID = 704
const holdTimer = 705
const hudTimer = 706

func wide(s string) *uint16 { return windows.StringToUTF16Ptr(s) }
func alert(s string) {
	user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("EdgeDeck"))), 0x30)
}
func key() uintptr  { return uintptr(111 + cfg.Key) }
func pressed() bool { return down(key()) }

func register() {
	if registered {
		user.NewProc("UnregisterHotKey").Call(hwnd, hotID)
		registered = false
	}
	if cfg.Paused {
		return
	}
	ok, _, _ := user.NewProc("RegisterHotKey").Call(hwnd, hotID, 0x4000, key())
	registered = ok != 0
	if !registered {
		startupMessage = fmt.Sprintf("F%d is unavailable. Choose another key in Settings.", cfg.Key)
	}
}
func configure(c Config) (string, error) {
	if err := c.validate(); err != nil {
		return "", err
	}
	if live.held {
		stop(true)
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if err := os.WriteFile(configFile+".tmp", b, 0600); err != nil {
		return "", errors.New("Could not write settings")
	}
	if err := os.Rename(configFile+".tmp", configFile); err != nil {
		return "", errors.New("Could not replace settings")
	}
	cfg = c
	practice = Stroke{}
	startupMessage = ""
	register()
	return startupMessage, nil
}
func send(data any) {
	b, _ := json.Marshal(data)
	view.Eval("window.feedback?.(" + string(b) + ")")
}

func sample(kind string, p Point) {
	live.last = p
	r := cfg.result(live.profile, &live.stroke, kind, p.X, p.Y)
	if kind == "down" {
		live.seen = true
	}
	if kind == "move" && r.Action == "" && time.Since(live.lastPaint) < time.Second/40 {
		return
	}
	live.lastPaint = time.Now()
	send(r)
	if r.Action != "" && r.Action != "off" {
		if !r.Done && time.Since(live.lastAction) < 38*time.Millisecond {
			return
		}
		live.lastAction = time.Now()
		if cfg.TestOnly {
			toast("Test · " + r.Label)
			return
		}
		toast(r.Label)
		perform(r.Action)
	}
}

type rect struct{ L, T, R, B int32 }
type xy struct{ X, Y int32 }

func cursor() (p xy) { user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p))); return }
func monitor() rect {
	p := cursor()
	h, _, _ := user.NewProc("MonitorFromPoint").Call(uintptr(uint32(p.X))|uintptr(uint32(p.Y))<<32, 2)
	var mi struct {
		Size         uint32
		Screen, Work rect
		Flags        uint32
	}
	mi.Size = uint32(unsafe.Sizeof(mi))
	user.NewProc("GetMonitorInfoW").Call(h, uintptr(unsafe.Pointer(&mi)))
	return mi.Screen
}
func screenPoint() Point {
	p := cursor()
	m := live.monitor
	return Point{float64(p.X-m.L) / float64(max(1, m.R-m.L)), float64(p.Y-m.T) / float64(max(1, m.B-m.T))}
}
func start() {
	if live.held || cfg.Paused || !registered || !pressed() {
		return
	}
	live.profile = cfg.Active
	if cfg.Auto {
		live.profile = cfg.profile(application())
	}
	live.held = true
	live.blocked = false
	live.seen = false
	live.stroke = Stroke{}
	live.handle = 0
	live.pad = nil
	live.monitor = monitor()
	send(map[string]any{"Held": true, "Profile": live.profile})
	if cfg.Screen {
		sample("down", screenPoint())
	} else if !raw(true) {
		live.blocked = true
		toast("Try screen mode in Settings")
	}
	timer.Call(hwnd, holdTimer, 12, 0)
}
func stop(cancel bool) {
	if !live.held {
		return
	}
	killTimer.Call(hwnd, holdTimer)
	live.held = false
	if !cfg.Screen {
		raw(false)
	}
	if cfg.Screen && !cancel {
		sample("move", screenPoint())
		sample("up", live.last)
	} else if live.stroke.Zone != "" {
		sample("cancel", live.last)
	}
	if !cfg.Screen && !live.seen && !live.blocked && !cancel {
		toast("No touch detected · try screen mode")
	}
	send(map[string]any{"Held": false, "Seen": live.seen, "Profile": live.profile})
}
func proc(h, msg, w, l, id, data uintptr) uintptr {
	switch msg {
	case 0x0312:
		if w == hotID {
			start()
			return 0
		} // WM_HOTKEY
	case 0x00ff:
		readRaw(l) // WM_INPUT
	case 0x0113: // WM_TIMER
		switch w {
		case holdTimer:
			if live.held {
				if !pressed() {
					stop(false)
				} else if cfg.Screen {
					sample("move", screenPoint())
				}
			}
			return 0
		case hudTimer:
			killTimer.Call(hwnd, hudTimer)
			user.NewProc("ShowWindow").Call(hud, 0)
			return 0
		}
	case 0x0010: // WM_CLOSE
		if registered {
			user.NewProc("UnregisterHotKey").Call(h, hotID)
		}
		if live.held {
			stop(true)
		}
	}
	r, _, _ := next.Call(h, msg, w, l)
	return r
}
func read(name string) string {
	b, err := resources.ReadFile("ui/" + name)
	if err != nil {
		panic(err)
	}
	return string(b)
}
func main() {
	runtime.LockOSThread()
	// Limit native DLL resolution to trusted Windows locations. The loader
	// shipped inside go-webview2 is used if no system loader is available.
	kernel.NewProc("SetDefaultDllDirectories").Call(0x800)
	handle, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\EdgeDeckMain"))))
	if handle == 0 || err == windows.ERROR_ALREADY_EXISTS {
		alert("EdgeDeck is already running or cannot start.")
		return
	}
	defer windows.CloseHandle(windows.Handle(handle))
	if v, e := webviewloader.GetInstalledVersion(); e != nil || v == "" {
		alert("Install the Microsoft Edge WebView2 Runtime and reopen EdgeDeck.")
		return
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "EdgeDeck")
	if os.MkdirAll(dir, 0700) != nil {
		alert("Cannot create EdgeDeck settings folder.")
		return
	}
	configFile = filepath.Join(dir, "settings.json")
	if b, e := os.ReadFile(configFile); e == nil {
		var c Config
		if json.Unmarshal(b, &c) == nil && c.validate() == nil {
			cfg = c
		} else {
			startupMessage = "Invalid settings file. Loaded defaults."
		}
	}
	user.NewProc("SetProcessDPIAware").Call()
	dpi, _, _ := user.NewProc("GetDpiForSystem").Call()
	metrics := user.NewProc("GetSystemMetrics")
	sw, _, _ := metrics.Call(0)
	sh, _, _ := metrics.Call(1)
	view = wv.NewWithOptions(wv.WebViewOptions{DataPath: filepath.Join(dir, "WebView"), AutoFocus: true,
		WindowOptions: wv.WindowOptions{Title: "EdgeDeck", IconId: 1, Width: min(1180*uint(dpi)/96, uint(sw)), Height: min(875*uint(dpi)/96, uint(sh)-48), Center: true}})
	if view == nil {
		alert("Could not open the EdgeDeck window.")
		return
	}
	hwnd = uintptr(view.Window())
	view.SetSize(580, 480, wv.HintMin)
	ok, _, _ := subclass.Call(hwnd, windows.NewCallback(proc), 1, 0)
	if ok == 0 {
		alert("Windows input setup failed.")
		return
	}
	setupHUD()
	register()
	go brightnessWorker()
	view.Bind("deckRead", func() map[string]any { m := model(cfg); m["warning"] = startupMessage; return m })
	view.Bind("deckSave", configure)
	view.Bind("deckTry", func(kind string, x, y float64) Result { return cfg.result(cfg.Active, &practice, kind, x, y) })
	page := strings.NewReplacer("/*STYLE*/", read("style.css"), "/*APP*/", read("app.js"), "<!--ICONS-->", read("icons.svg")).Replace(read("index.html"))
	view.SetHtml(page)
	view.Run()
}
