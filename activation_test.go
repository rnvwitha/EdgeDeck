package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAltActivation(t *testing.T) {
	var a altState
	if !a.begin(false) || a.begin(false) {
		t.Fatal("one start per press")
	}
	if !a.cancel() || a.cancel() {
		t.Fatal("shortcut should cancel once")
	}
	if end, mask := a.release(); end || mask {
		t.Fatal("shortcut should pass through")
	}
	if a.begin(true) {
		t.Fatal("already holding a modifier")
	}
	a.release()
	if !a.begin(false) {
		t.Fatal("next activation refused")
	}
	a.claimed = true
	if a.begin(false) || !a.claimed {
		t.Fatal("repeat reset Alt")
	}
	if end, mask := a.release(); !end || !mask || a.physical || a.armed {
		t.Fatal("lost release after gesture")
	}
	if !a.begin(false) {
		t.Fatal("fresh Alt")
	}
	if end, mask := a.release(); !end || mask {
		t.Fatal("plain Alt release should pass through")
	}
}
func TestSettingsUpgrade(t *testing.T) {
	c := defaults()
	if !c.LockCursor || c.Key != leftAlt {
		t.Fatal("new defaults")
	}
	c.Profiles[3]["top1"] = "Ctrl+G"
	for _, k := range []int{6, 7, 8, 9, 10} {
		c.Key = k
		b, _ := json.Marshal(c)
		var old map[string]any
		json.Unmarshal(b, &old)
		delete(old, "LockCursor")
		b, _ = json.Marshal(old)
		v, err := loadSettings(b)
		want := k
		if k == 8 {
			want = leftAlt
		}
		if err != nil || v.Key != want || !v.LockCursor || v.Profiles[3]["top1"] != "Ctrl+G" {
			t.Fatalf("upgrade F%d: %+v %v", k, v, err)
		}
	}
	c.Key = 8
	c.LockCursor = false
	b, _ := json.Marshal(c)
	if v, err := loadSettings(b); err != nil || v.Key != 8 || v.LockCursor {
		t.Fatal("overrode explicit preferences")
	}
}
func TestScreenPath(t *testing.T) {
	m := rect{-1000, -500, 0, 500}
	start := xy{-50, 0}
	p := cursorPath{start, start, m}
	var s Stroke
	c := defaults()
	s.Begin(m.normalized(p.position), c)
	for i := 0; i < 3; i++ {
		p.move(xy{-50, -25})
	}
	if p.anchor != start || p.position != (xy{-50, -75}) {
		t.Fatal(p)
	}
	if e := s.Move(m.normalized(p.position)); e != (Event{"right", 1}) {
		t.Fatal(e)
	}
	p.move(xy{-2000, 1500})
	if p.position != (xy{-1000, 499}) {
		t.Fatal(p)
	}
	p.move(xy{-40, -10})
	if p.position != (xy{-990, 489}) {
		t.Fatal(p)
	}
}

func TestLiveDispatch(t *testing.T) {
	c := defaults()
	var s Stroke
	var last time.Time
	var sent, shown []string
	step := func(kind string, y float64, ms int) {
		r := c.result(c.Active, &s, kind, .95, y)
		c.dispatch(r, time.UnixMilli(int64(ms)), &last, func(v string) { shown = append(shown, v) }, func(v string) { sent = append(sent, v) })
	}
	step("down", .8, 0)
	step("move", .7, 50)
	step("move", .6, 52)
	c.TestOnly = true
	step("move", .5, 100)
	c.TestOnly = false
	c.Paused = true
	step("move", .4, 150)
	if len(sent) != 1 || sent[0] != "louder" || len(shown) != 2 || shown[1] != "Test · Volume up" {
		t.Fatal(sent, shown)
	}
}
