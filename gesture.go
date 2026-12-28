package main

import "math"

// Point is normalized to [0,1] with the origin at the upper left.
type Point struct{ X, Y float64 }

type Event struct {
	Zone string
	Dir  int // +1 = up or right on a rail, 0 = one-shot
}

type Stroke struct {
	Zone                       string
	points                     []Point
	anchor, step, width, drift float64
	inverted                   bool
}

func dist(a, b Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

func (s *Stroke) Begin(p Point, c Config) {
	*s = Stroke{Zone: "center", points: []Point{p}, step: float64(c.Step) / 100, width: float64(c.Width) / 100, inverted: c.Reverse}
	switch {
	case p.X < s.width:
		s.Zone = "left"
		s.anchor = p.Y
	case p.X > 1-s.width:
		s.Zone = "right"
		s.anchor = p.Y
	case p.Y > 1-s.width:
		s.Zone = "bottom"
		s.anchor = p.X
	case p.Y < s.width:
		i := int((p.X - s.width) / (1 - 2*s.width) * 3)
		s.Zone = []string{"top1", "top2", "top3"}[min(i, 2)]
	}
}

// Lock the zone on first contact. Crossing a boundary cannot start another action.
func (s *Stroke) Move(p Point) Event {
	if len(s.points) == 0 {
		return Event{}
	}
	if s.Zone == "center" {
		if dist(p, s.points[len(s.points)-1]) > .006 && len(s.points) < 1024 {
			s.points = append(s.points, p)
		}
		return Event{}
	}
	delta := s.anchor - p.Y
	switch s.Zone {
	case "bottom":
		delta = p.X - s.anchor
	case "left", "right":
	default:
		s.drift = max(s.drift, dist(p, s.points[0]))
		return Event{}
	}
	if math.Abs(delta)+1e-9 < s.step {
		return Event{}
	}
	// Limit each input frame to one pulse, even if a driver skips reports.
	s.anchor = p.Y
	if s.Zone == "bottom" {
		s.anchor = p.X
	}
	dir := 1
	if (delta < 0) != s.inverted {
		dir = -1
	}
	return Event{s.Zone, dir}
}

func (s *Stroke) End() Event {
	defer func() { *s = Stroke{} }()
	switch s.Zone {
	case "top1", "top2", "top3":
		if s.drift < .055 {
			return Event{s.Zone, 0}
		}
	case "center":
		return Event{classify(s.points), 0}
	}
	return Event{}
}

func classify(ps []Point) string {
	if len(ps) < 2 {
		return ""
	}
	a, b := ps[0], ps[len(ps)-1]
	lo, hi := a, a
	length := 0.
	for i, p := range ps[1:] {
		lo.X = min(lo.X, p.X)
		lo.Y = min(lo.Y, p.Y)
		hi.X = max(hi.X, p.X)
		hi.Y = max(hi.Y, p.Y)
		length += dist(ps[i], p)
	}
	w, h := hi.X-lo.X, hi.Y-lo.Y
	if len(ps) >= 10 && min(w, h) > .15 && max(w, h) < 3*min(w, h) && dist(a, b) < .38*max(w, h) {
		// Measure winding about the bounding-box center. Reject retraced paths.
		cx, cy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
		turn, total := 0., 0.
		for i, p := range ps {
			angle := math.Atan2((p.Y-cy)/h, (p.X-cx)/w)
			if i > 0 {
				q := ps[i-1]
				d := math.Remainder(angle-math.Atan2((q.Y-cy)/h, (q.X-cx)/w), 2*math.Pi)
				total += math.Abs(d)
				turn += d
			}
		}
		if math.Abs(turn) > 5.15 && math.Abs(turn) > .82*total {
			if turn > 0 {
				return "cw"
			}
			return "ccw"
		}
	}
	if dist(a, b) < .21 || dist(a, b) < .82*length {
		return ""
	}
	x, y := b.X-a.X, b.Y-a.Y
	if math.Abs(x) > 1.55*math.Abs(y) {
		if x > 0 {
			return "east"
		}
		return "west"
	}
	if math.Abs(y) > 1.55*math.Abs(x) {
		if y > 0 {
			return "south"
		}
		return "north"
	}
	return ""
}
