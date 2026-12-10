package doc

import (
	"fmt"
	"sort"
)

func minutes(s string) (int, bool) {
	var h, m int
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	if _, err := fmt.Sscanf(s, "%02d:%02d", &h, &m); err != nil || h > 24 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// Geometry of the timeline SVG (viewBox units).
const (
	tlW      = 1000.0
	tlGutter = 120.0 // lane names
	tlPadR   = 40.0
	tlTop    = 34.0 // room for shade labels
	tlLane   = 150.0
	tlChar   = 7.2 // estimated px per character at 13px type
)

type TLRect struct {
	X, Y, W, H float64
	Label      string
	LX, LY     float64
}
type TLTick struct {
	X     float64
	Label string
}
type TLLane struct {
	Name string
	Y    float64
}
type TLEvent struct {
	X, Y, LY float64 // dot, label baseline
	LX       float64
	Anchor   string
	Label    string
	At       string
	Tone     string
	Detail   Detail
	ConnY2   float64
}
type TLView struct {
	W, H   float64
	AxisY  float64
	Shades []TLRect
	Ticks  []TLTick
	Lanes  []TLLane
	Events []TLEvent
}

type span struct{ a, b float64 }

// buildTimeline lays the SVG out. Labels alternate above and below the lane line.
// A label that would overlap an earlier one on the same side moves to a second
// level, then to the other side, so no two labels touch.
func buildTimeline(s Section) TLView {
	st, _ := minutes(s.Start)
	en, _ := minutes(s.End)
	x := func(m int) float64 { return tlGutter + float64(m-st)/float64(en-st)*(tlW-tlGutter-tlPadR) }
	height := tlTop + tlLane*float64(len(s.Lanes)) + 30
	v := TLView{W: tlW, H: height + 6, AxisY: height - 22}

	for _, sh := range s.Shade {
		a, _ := minutes(sh.From)
		b, _ := minutes(sh.To)
		r := TLRect{X: x(a), Y: tlTop - 6, W: x(b) - x(a), H: tlLane*float64(len(s.Lanes)) + 6, Label: sh.Label}
		r.LX, r.LY = r.X+8, tlTop+6
		v.Shades = append(v.Shades, r)
	}
	step := 60
	switch span := en - st; {
	case span <= 180:
		step = 30
	case span > 720:
		step = 120
	}
	for t := (st + step - 1) / step * step; t <= en; t += step {
		v.Ticks = append(v.Ticks, TLTick{X: x(t), Label: fmt.Sprintf("%02d:%02d", t/60%24, t%60)})
	}
	laneIdx := map[string]int{}
	for i, name := range s.Lanes {
		laneIdx[name] = i
		v.Lanes = append(v.Lanes, TLLane{Name: name, Y: tlTop + tlLane*float64(i) + tlLane/2})
	}

	evs := append([]Event(nil), s.Events...)
	sort.SliceStable(evs, func(i, j int) bool {
		a, _ := minutes(evs[i].At)
		b, _ := minutes(evs[j].At)
		return a < b
	})
	// used[lane][side][level] holds the x-spans already taken. side 0 = above, 1 = below.
	used := map[string][2][2][]span{}
	count := map[string]int{}
	for _, e := range evs {
		m, _ := minutes(e.At)
		ex := x(m)
		cy := v.Lanes[laneIdx[e.Lane]].Y
		w := float64(len([]rune(e.Label))) * tlChar
		lx, anchor := ex, "middle"
		left, right := ex-w/2, ex+w/2
		switch {
		case left < 4:
			lx, anchor, left, right = ex-6, "start", ex-6, ex-6+w
		case right > tlW-4:
			lx, anchor, left, right = ex+6, "end", ex+6-w, ex+6
		}
		pref := count[e.Lane] % 2
		count[e.Lane]++
		u := used[e.Lane]
		fits := func(side, lvl int) bool {
			for _, sp := range u[side][lvl] {
				if left < sp.b+8 && right > sp.a-8 {
					return false
				}
			}
			return true
		}
		side, lvl := pref, 1 // last resort: second level on the preferred side
	search:
		for _, try := range [][2]int{{pref, 0}, {1 - pref, 0}, {pref, 1}, {1 - pref, 1}} {
			if fits(try[0], try[1]) {
				side, lvl = try[0], try[1]
				break search
			}
		}
		u[side][lvl] = append(u[side][lvl], span{left, right})
		used[e.Lane] = u

		off := 26.0 + float64(lvl)*22
		ev := TLEvent{X: ex, Y: cy, LX: lx, Anchor: anchor, Label: e.Label, At: e.At, Tone: e.Tone, Detail: e.Detail}
		if side == 0 {
			ev.LY, ev.ConnY2 = cy-off, cy-off+6
		} else {
			ev.LY, ev.ConnY2 = cy+off+9, cy+off-8
		}
		v.Events = append(v.Events, ev)
	}
	return v
}
