package main

//go:generate go run ./tools/resources

import (
	"errors"
	"slices"
	"strings"
)

// Keys are virtual-key codes in press order. Release in reverse order.
type Command struct {
	Name string
	Keys []byte
}

const (
	ctrl  = 17
	alt   = 18
	shift = 16
	win   = 91
)

var commands = map[string]Command{
	"off":    {"Disabled", nil},
	"louder": {"Volume up", []byte{175}}, "quieter": {"Volume down", []byte{174}},
	"brighter": {"Brightness up", nil}, "dimmer": {"Brightness down", nil},
	"mute": {"Mute audio", []byte{173}}, "play": {"Play / pause", []byte{179}},
	"next": {"Next track", []byte{176}}, "prev": {"Previous track", []byte{177}},
	"leftKey": {"Left arrow", []byte{37}}, "rightKey": {"Right arrow", []byte{39}},
	"view": {"Task view", []byte{win, 9}}, "desktop": {"Show desktop", []byte{win, 'D'}},
	"shot": {"Snipping Tool", []byte{win, shift, 'S'}}, "clip": {"Clipboard history", []byte{win, 'V'}},
	"explorer": {"File Explorer", []byte{win, 'E'}}, "search": {"Windows Search", []byte{win, 'S'}},
	"quick": {"Quick settings", []byte{win, 'A'}}, "emoji": {"Emoji picker", []byte{win, 190}},
	"pinLeft": {"Snap left", []byte{win, 37}}, "pinRight": {"Snap right", []byte{win, 39}},
	"max": {"Maximize", []byte{win, 38}}, "min": {"Restore / minimize", []byte{win, 40}},
	"deskLeft": {"Previous desktop", []byte{win, ctrl, 37}}, "deskRight": {"Next desktop", []byte{win, ctrl, 39}},
	"back": {"Go back", []byte{alt, 37}}, "forward": {"Go forward", []byte{alt, 39}},
	"newTab": {"New tab", []byte{ctrl, 'T'}}, "reopen": {"Reopen tab", []byte{ctrl, shift, 'T'}},
	"prevTab": {"Previous tab", []byte{ctrl, shift, 9}}, "nextTab": {"Next tab", []byte{ctrl, 9}},
	"zoomIn": {"Zoom in", []byte{ctrl, 187}}, "zoomOut": {"Zoom out", []byte{ctrl, 189}},
	"resetZoom": {"Reset zoom", []byte{ctrl, '0'}}, "find": {"Find", []byte{ctrl, 'F'}},
	"undo": {"Undo", []byte{ctrl, 'Z'}}, "redo": {"Redo", []byte{ctrl, 'Y'}},
	"copy": {"Copy", []byte{ctrl, 'C'}}, "paste": {"Paste", []byte{ctrl, 'V'}},
	"save": {"Save", []byte{ctrl, 'S'}}, "full": {"Full screen", []byte{122}},
	"pageUp": {"Page up", []byte{33}}, "pageDown": {"Page down", []byte{34}},
	"home": {"Home", []byte{36}}, "end": {"End", []byte{35}},
}

type Pair struct{ Name, Minus, Plus string }

var pairs = map[string]Pair{
	"volume": {"Volume", "quieter", "louder"}, "brightness": {"Brightness", "dimmer", "brighter"},
	"seek": {"Media seek", "leftKey", "rightKey"}, "tracks": {"Change track", "prev", "next"},
	"zoom": {"Zoom", "zoomOut", "zoomIn"}, "tabs": {"Switch tabs", "prevTab", "nextTab"},
	"history": {"Navigation", "back", "forward"}, "desktops": {"Desktops", "deskLeft", "deskRight"},
	"pages": {"Page scroll", "pageDown", "pageUp"}, "edits": {"Undo / redo", "undo", "redo"},
	"off": {"Disabled", "off", "off"},
}
var zones = []string{"left", "right", "bottom", "top1", "top2", "top3", "cw", "ccw", "west", "east", "north", "south"}

type Config struct {
	Active                                                   int
	Width, Step, Key                                         int
	Reverse, Paused, Screen, HUD, Auto, TestOnly, LockCursor bool
	Profiles                                                 []map[string]string
}

func defaults() Config {
	c := Config{Width: 14, Step: 6, Key: leftAlt, HUD: true, LockCursor: true}
	for _, row := range [][]string{
		{"brightness", "volume", "seek", "shot", "play", "mute", "view", "desktop", "pinLeft", "pinRight", "max", "min"},
		{"tracks", "volume", "seek", "prev", "play", "next", "full", "mute", "leftKey", "rightKey", "louder", "quieter"},
		{"pages", "zoom", "tabs", "newTab", "find", "reopen", "resetZoom", "view", "back", "forward", "home", "end"},
		{"zoom", "pages", "edits", "save", "undo", "redo", "shot", "clip", "copy", "paste", "find", "resetZoom"},
	} {
		m := map[string]string{}
		for i, z := range zones {
			m[z] = row[i]
		}
		c.Profiles = append(c.Profiles, m)
	}
	return c
}

func resolve(id string) (Command, bool) {
	if a, ok := commands[id]; ok {
		return a, true
	}
	// Exactly one modified letter or digit, never a runnable script.
	mods, key, ok := strings.Cut(id, "+")
	if !ok || len(key) != 1 || !(key[0] >= 'A' && key[0] <= 'Z' || key[0] >= '0' && key[0] <= '9') {
		return Command{}, false
	}
	prefix := map[string][]byte{"Ctrl": {ctrl}, "Alt": {alt}, "Ctrl Shift": {ctrl, shift}, "Alt Shift": {alt, shift}}[mods]
	if prefix == nil {
		return Command{}, false
	}
	return Command{id, append(prefix, key[0])}, true
}

func (c Config) validate() error {
	bad := errors.New("Invalid profile or gesture setting")
	if c.Active < 0 || c.Active >= 4 || len(c.Profiles) != 4 || c.Width < 8 || c.Width > 20 || c.Step < 3 || c.Step > 15 || !slices.Contains([]int{leftAlt, 6, 7, 8, 9, 10}, c.Key) {
		return bad
	}
	for _, profile := range c.Profiles {
		if len(profile) != len(zones) {
			return bad
		}
		for i, z := range zones {
			id := profile[z]
			if i < 3 {
				if _, ok := pairs[id]; !ok {
					return bad
				}
			} else if _, ok := resolve(id); !ok {
				return bad
			}
		}
	}
	return nil
}
func (c Config) profile(exe string) int {
	if c.Auto {
		switch strings.ToLower(exe) {
		case "vlc.exe", "mpv.exe", "spotify.exe", "wmplayer.exe", "music.ui.exe":
			return 1
		case "chrome.exe", "msedge.exe", "brave.exe", "firefox.exe", "opera.exe", "vivaldi.exe":
			return 2
		case "photoshop.exe", "illustrator.exe", "krita.exe", "figma.exe", "code.exe", "blender.exe":
			return 3
		}
	}
	return c.Active
}

type Result struct {
	Zone, Action, Label string
	X, Y                float64
	Profile             int
	Done                bool
}

func (c Config) result(profile int, s *Stroke, kind string, x, y float64) Result {
	p := Point{min(1, max(x, 0)), min(1, max(y, 0))}
	r := Result{Zone: s.Zone, X: p.X, Y: p.Y, Profile: profile}
	var e Event
	switch kind {
	case "down":
		s.Begin(p, c)
		r.Zone = s.Zone
	case "move":
		e = s.Move(p)
	case "up":
		e = s.End()
		r.Done = true
	default:
		*s = Stroke{}
		r.Done = true
		r.Zone = ""
		return r
	}
	if e.Zone != "" {
		r.Zone = e.Zone
		id := c.Profiles[profile][e.Zone]
		if e.Dir < 0 {
			id = pairs[id].Minus
		} else if e.Dir > 0 {
			id = pairs[id].Plus
		}
		a, _ := resolve(id)
		r.Action = id
		r.Label = a.Name
	}
	return r
}

func model(c Config) map[string]any {
	names := map[string]string{}
	for k, v := range commands {
		names[k] = v.Name
	}
	return map[string]any{"config": c, "defaults": defaults(), "pairs": pairs, "names": names}
}
