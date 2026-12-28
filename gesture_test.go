package main

import (
	"math"
	"testing"
)

func run(c Config, points ...Point) []Result {
	var s Stroke
	out := []Result{}
	step := func(kind string, p Point) {
		r := c.result(c.Active, &s, kind, p.X, p.Y)
		if r.Action != "" {
			out = append(out, r)
		}
	}
	step("down", points[0])
	for _, p := range points[1:] {
		step("move", p)
	}
	step("up", points[len(points)-1])
	return out
}

func ring(sign float64) []Point {
	var p []Point
	for i := 0; i <= 64; i++ {
		a := float64(i) * math.Pi / 32 * sign
		p = append(p, Point{.5 + .16*math.Cos(a), .5 + .25*math.Sin(a)})
	}
	return p
}

func TestEveryday(t *testing.T) {
	tests := []struct {
		zone, action string
		points       []Point
	}{
		{"left", "brighter", []Point{{.05, .6}, {.05, .54}}},
		{"right", "quieter", []Point{{.95, .4}, {.95, .6}}},
		{"bottom", "rightKey", []Point{{.4, .9}, {.5, .9}}},
		{"top1", "shot", []Point{{.24, .1}}},
		{"top2", "play", []Point{{.5, .03}}},
		{"top3", "mute", []Point{{.7, .1}}},
		{"cw", "view", ring(1)}, {"ccw", "desktop", ring(-1)},
		{"west", "pinLeft", []Point{{.62, .4}, {.2, .4}}},
		{"east", "pinRight", []Point{{.3, .5}, {.58, .51}}},
		{"north", "max", []Point{{.5, .55}, {.45, .2}}},
		{"south", "min", []Point{{.4, .3}, {.4, .65}}},
	}
	for _, tc := range tests {
		t.Run(tc.zone, func(t *testing.T) {
			got := run(defaults(), tc.points...)
			if len(got) != 1 || got[0].Zone != tc.zone || got[0].Action != tc.action {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
func TestIgnore(t *testing.T) {
	for name, ps := range map[string][]Point{
		"jitter":      {{.02, .5}, {.01, .49}, {.01, .52}},
		"tap moved":   {{.5, .04}, {.42, .05}, {.5, .04}},
		"diagonal":    {{.4, .4}, {.65, .65}},
		"small swipe": {{.4, .4}, {.55, .4}},
		"tap center":  {{.4, .4}},
		"arc":         ring(1)[:38],
		"double back": {{.5, .4}, {.5, .8}, {.5, .38}, {.5, .7}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := run(defaults(), ps...); len(got) != 0 {
				t.Fatal(got)
			}
		})
	}
}
func TestLockStepAndReverse(t *testing.T) {
	c := defaults()
	c.Reverse = true
	c.Step = 10
	got := run(c, Point{.05, .6}, Point{.3, .52}, Point{.9, .48}, Point{.94, .62})
	if len(got) != 2 || got[0].Action != "dimmer" || got[1].Action != "brighter" {
		t.Fatal(got)
	}
}
func TestCancel(t *testing.T) {
	c := defaults()
	var s Stroke
	c.result(0, &s, "down", .5, .05)
	c.result(0, &s, "cancel", 0, 0)
	if c.result(0, &s, "up", 0, 0).Action != "" {
		t.Fatal("action after cancel")
	}
}
func TestProfiles(t *testing.T) {
	c := defaults()
	if c.validate() != nil {
		t.Fatal("defaults")
	}
	if c.profile("VLC.exe") != 0 {
		t.Fatal("automatic enabled by default")
	}
	c.Auto = true
	for exe, i := range map[string]int{"VLC.exe": 1, "chrome.exe": 2, "Code.exe": 3, "other.exe": 0} {
		if c.profile(exe) != i {
			t.Fatal(exe)
		}
	}
	c.Profiles[2]["cw"] = "Ctrl Shift+V"
	c.Active = 2
	if c.validate() != nil || run(c, ring(1)...)[0].Action != "Ctrl Shift+V" {
		t.Fatal("custom mapping")
	}
	if a, ok := resolve("Ctrl Shift+V"); !ok || string(a.Keys) != "\x11\x10V" {
		t.Fatal(a)
	}
	for _, id := range []string{"Ctrl+", "Win+R", "Alt+56", "Ctrl+%", "launch", "Ctrl+z"} {
		c.Profiles[2]["cw"] = id
		if c.validate() == nil {
			t.Fatal(id)
		}
	}
	c = defaults()
	c.Profiles[0]["left"] = "play"
	if c.validate() == nil {
		t.Fatal("one-shot rail")
	}
	c = defaults()
	c.Key = 1
	if c.validate() == nil {
		t.Fatal("unknown hotkey")
	}
	c = defaults()
	c.Width = 55
	if c.validate() == nil {
		t.Fatal("bad width")
	}
}
func TestAllPairsResolve(t *testing.T) {
	for _, p := range pairs {
		for _, id := range []string{p.Plus, p.Minus} {
			if _, ok := resolve(id); !ok {
				t.Fatal(id)
			}
		}
	}
}
