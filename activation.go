package main

import (
	"encoding/json"
	"time"
)

// Zero selects Left Alt. Other values refer to function key numbers.
const leftAlt = 0

// Older settings have no LockCursor field. Migrate their original F8 default
// exactly once, preserving custom bindings and any other chosen function key.
func loadSettings(data []byte) (Config, error) {
	var v struct {
		Config
		LockCursor *bool
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return Config{}, err
	}
	if v.LockCursor == nil {
		v.Config.LockCursor = true
		if v.Key == 8 {
			v.Key = leftAlt
		}
	} else {
		v.Config.LockCursor = *v.LockCursor
	}
	return v.Config, v.Config.validate()
}

// An Alt chord that starts before a gesture belongs to Windows. Once the
// gesture has claimed Alt we release its logical modifier, while following
// the hardware key until it is lifted. Ignore key repeats throughout.
type altState struct {
	physical, armed, claimed bool
}

func (a *altState) begin(otherModifier bool) bool {
	if a.physical {
		return false
	}
	*a = altState{physical: true, armed: !otherModifier}
	return a.armed
}
func (a *altState) cancel() bool {
	was := a.armed
	a.armed = false
	return was
}
func (a *altState) release() (finish, consumed bool) {
	finish, consumed = a.armed, a.claimed
	*a = altState{}
	return
}

type rect struct{ L, T, R, B int32 }
type xy struct{ X, Y int32 }

// With movement suppressed, every proposed mouse position is relative
// to the same visible point. Screen mode uses an independent virtual path.
type cursorPath struct {
	anchor, position xy
	bounds           rect
}

func (p *cursorPath) move(next xy) {
	p.position.X = min(p.bounds.R-1, max(p.bounds.L, p.position.X+(next.X-p.anchor.X)))
	p.position.Y = min(p.bounds.B-1, max(p.bounds.T, p.position.Y+(next.Y-p.anchor.Y)))
}
func (m rect) normalized(p xy) Point {
	return Point{float64(p.X-m.L) / float64(max(1, m.R-m.L)), float64(p.Y-m.T) / float64(max(1, m.B-m.T))}
}

// Both the Studio control pad and physical gestures use this action path.
func (c Config) dispatch(r Result, now time.Time, last *time.Time, show, execute func(string)) {
	if c.Paused || r.Action == "" || r.Action == "off" {
		return
	}
	if !r.Done && now.Sub(*last) < 38*time.Millisecond {
		return
	}
	*last = now
	if c.TestOnly {
		show("Test · " + r.Label)
		return
	}
	show(r.Label)
	execute(r.Action)
}
