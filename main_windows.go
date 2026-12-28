package main

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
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
var studioStroke Stroke
var configFile string
var startupMessage string
var registered bool
var live struct {
	held, blocked, seen            bool
	profile                        int
	handle                         uintptr
	pad                            *touchDevice
	last                           Point
	stroke                         Stroke
	monitor                        rect
	lastPaint, lastAction, started time.Time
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
	studioStroke = Stroke{}
	startupMessage = ""
	register()
	updateTray()
	return startupMessage, nil
}
func send(data any) {
	b, _ := json.Marshal(data)
	view.Eval("window.feedback?.(" + string(b) + ")")
}

func sample(kind string, p Point) {
	if (kind == "down" && !cfg.Screen || kind == "move" && cfg.Screen && p != live.last) && !claimAlt() {
		live.blocked = true
		unlockPointer()
		toast("Could not release Alt · try a function key")
		return
	}
	live.last = p
	r := cfg.result(live.profile, &live.stroke, kind, p.X, p.Y)
	if kind == "down" {
		live.seen = true
	}
	if kind == "move" && r.Action == "" && time.Since(live.lastPaint) < time.Second/40 {
		return
	}
	live.lastPaint = time.Now()
	if !inTray {
		send(r)
	}
	handleResult(r)
}

func handleResult(r Result) {
	cfg.dispatch(r, time.Now(), &live.lastAction, toast, perform)
}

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
	if mouseHook != 0 {
		return live.monitor.normalized(path.position)
	}
	return live.monitor.normalized(cursor())
}
func start() {
	if live.held || cfg.Paused || !registered || !pressed() {
		return
	}
	live.profile = cfg.Active
	if cfg.Auto {
		live.profile = cfg.profile(application())
	}
	studioStroke = Stroke{}
	live.blocked = false
	live.seen = false
	live.stroke = Stroke{}
	live.handle = 0
	live.pad = nil
	live.monitor = monitor()
	live.started = time.Now()
	if ok, _, _ := timer.Call(hwnd, holdTimer, 12, 0); ok == 0 {
		return
	}
	if !cfg.Screen && !raw(true) {
		killTimer.Call(hwnd, holdTimer)
		toast("Try screen mode in Settings")
		return
	}
	live.held = true
	if !lockPointer() {
		stop(true)
		toast("Cursor lock unavailable · check Settings")
		return
	}
	if !inTray {
		send(map[string]any{"Held": true, "Profile": live.profile})
	}
	if cfg.Screen {
		sample("down", screenPoint())
	}
}
func stop(cancel bool) {
	if !live.held {
		return
	}
	var final Point
	if cfg.Screen {
		final = screenPoint()
	}
	live.held = false
	unlockPointer()
	killTimer.Call(hwnd, holdTimer)
	if !cfg.Screen {
		raw(false)
	}
	if cfg.Screen && !cancel && !live.blocked {
		sample("move", final)
		sample("up", live.last)
	} else if live.stroke.Zone != "" {
		sample("cancel", live.last)
	}
	if !cfg.Screen && !live.seen && !live.blocked && !cancel && cfg.Key != leftAlt {
		toast("No touch detected · try screen mode")
	}
	if !inTray {
		send(map[string]any{"Held": false, "Seen": live.seen, "Profile": live.profile, "Cancelled": cancel})
	}
}
func cleanup() {
	unlockPointer()
	if live.held && !cfg.Screen {
		raw(false)
	}
	live.held = false
	unregister()
	removeTray()
}
func proc(h, msg, w, l, id, data uintptr) uintptr {
	if taskbarCreated != 0 && msg == taskbarCreated && !closing {
		addTray()
		return 0
	}
	switch msg {
	case trayMessage:
		switch l {
		case 0x202, 0x203:
			showStudio()
		case 0x205:
			trayMenu()
		}
		return 0
	case showExisting:
		showStudio()
		return 0
	case startAlt:
		if cfg.Key == leftAlt {
			start()
		}
		return 0
	case endAlt, cancelAlt:
		if cfg.Key == leftAlt {
			stop(msg == cancelAlt)
		}
		return 0
	case 0x0312:
		if w == hotID && cfg.Key != leftAlt {
			start()
			return 0
		}
	case 0x00ff:
		readRaw(l)
	case 0x0113:
		switch w {
		case holdTimer:
			if live.held {
				switch {
				case time.Since(live.started) > 60*time.Second:
					// Fail open even if Windows silently removes an input hook.
					stop(true)
					register()
					updateTray()
				case cfg.Key != leftAlt && !pressed():
					stop(false)
				case cfg.Screen && pressed() && !live.blocked:
					sample("move", screenPoint())
				}
			}
			return 0
		case hudTimer:
			killTimer.Call(hwnd, hudTimer)
			showWindow.Call(hud, 0)
			return 0
		}
	case 0x007e, 0x0218: // monitor change or power transition
		if msg == 0x007e || w == 4 {
			stop(true)
			altKeyState = altState{}
		}
	case 0x0010: // WM_CLOSE
		stop(true)
		if !closing && hideToTray() {
			return 0
		}
		closing = true
		cleanup()
	case 0x0002:
		cleanup() // WM_DESTROY
	case 0x0016:
		if w != 0 {
			cleanup()
		} // WM_ENDSESSION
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
	if err == windows.ERROR_ALREADY_EXISTS {
		openExisting()
		return
	}
	if handle == 0 {
		alert("EdgeDeck cannot start.")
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
		if c, err := loadSettings(b); err == nil {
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
	addTray()
	defer cleanup()
	go brightnessWorker()
	// Only the embedded document gets this per-launch bridge capability.
	// The webview bindings themselves can otherwise outlive a navigation.
	token := rand.Text()
	denied := errors.New("Unknown Studio session")
	view.Bind("deckRead", func(session string) (map[string]any, error) {
		if session != token {
			return nil, denied
		}
		m := model(cfg)
		m["warning"] = startupMessage
		return m, nil
	})
	view.Bind("deckSave", func(session string, c Config) (string, error) {
		if session != token {
			return "", denied
		}
		return configure(c)
	})
	view.Bind("deckPad", func(session, kind string, x, y float64) (Result, error) {
		if session != token {
			return Result{}, denied
		}
		foreground, _, _ := getForeground.Call()
		if live.held || inTray || foreground != hwnd || cfg.Paused {
			studioStroke = Stroke{}
			return Result{Done: true}, nil
		}
		if kind == "down" {
			live.monitor = monitor()
		}
		r := cfg.result(cfg.Active, &studioStroke, kind, x, y)
		handleResult(r)
		return r, nil
	})
	app := strings.Replace(read("app.js"), "__STUDIO_SESSION__", token, 1)
	page := strings.NewReplacer("/*STYLE*/", read("style.css"), "/*APP*/", app, "<!--ICONS-->", read("icons.svg")).Replace(read("index.html"))
	view.SetHtml(page)
	view.Run()
}
