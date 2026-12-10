package doc

import (
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"
)

// The wxstrip section: the day's weather as one full-width strip. One temperature line (2px, smooth), hour labels
// every 3 hours, temperatures named at the high, the low and now, a "now" marker, an icon only where the
// condition changes, and a shaded band over hours with a 40%+ chance of rain. The legend line shows only when a
// band is drawn. Text is HTML over the plot (so it stays readable at 390px); only the line, grid and bands are SVG.

// WxRainHot is the rain chance, in percent, that shades an hour.
const WxRainHot = 40

// WxPoint is one hour, parsed.
type WxPoint struct {
	Hour int // 0-23
	Temp int
	Rain int
	Icon string
	X, Y float64 // percent of the plot box; Y grows down
}

// WxMark is one named temperature on the strip.
type WxMark struct {
	X, Y  float64
	Text  string
	Below bool // label under the point (the low); else above
	Now   bool
	Align string // "mid", "start" or "end": keeps edge labels inside the box
	// Side puts a now label beside its dot, on the side the line is not: "l" when the line climbs after now, "r" when it falls. "" = centered.
	Side string
}

// WxIcon is a condition icon at the hour the condition changes.
type WxIcon struct {
	X     float64
	HTML  template.HTML
	Label string
	Align string
}

// WxTick is one hour label on the axis.
type WxTick struct {
	X     float64
	Label string
	Align string
	Thin  bool // dropped on a narrow screen (every other label) so none overprint
}

// WxBand is a shaded run of rain hours (percent of plot width).
type WxBand struct{ X, W float64 }

// WxView is everything the template draws.
type WxView struct {
	Line    string // the words above the strip
	Path    string // SVG path in a 0..1000 x 0..100 box
	Grid    []float64
	Marks   []WxMark
	Icons   []WxIcon
	Ticks   []WxTick
	Bands   []WxBand
	Legend  bool // true only when at least one band is drawn
	NowX    float64
	HasNow  bool
	NowY    float64
	Changes int // icons drawn (for tests)
}

// hourOf reads "6a", "12p", "12a", "11p" (the hours cell label) into 0-23.
func hourOf(label string) (int, bool) {
	l := strings.ToLower(strings.TrimSpace(label))
	// The day pages' one format: "6:00 AM", "12:00 PM" (also "6 AM"). The short "6a" and "12p" still read.
	if t, ok := strings.CutSuffix(l, " am"); ok {
		l = t + "a"
	} else if t, ok := strings.CutSuffix(l, " pm"); ok {
		l = t + "p"
	}
	if len(l) < 2 {
		return 0, false
	}
	suffix := l[len(l)-1]
	n, err := strconv.Atoi(strings.TrimSuffix(l[:len(l)-1], ":00"))
	if err != nil || n < 1 || n > 12 || (suffix != 'a' && suffix != 'p') {
		return 0, false
	}
	n %= 12
	if suffix == 'p' {
		n += 12
	}
	return n, true
}

func tempOf(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(s), "°"))
	return n, err == nil
}

func rainOf(s string, hot bool) int {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	if err != nil {
		if hot {
			return WxRainHot
		}
		return 0
	}
	return n
}

func align(x float64) string {
	switch {
	case x < 7:
		return "start"
	case x > 93:
		return "end"
	}
	return "mid"
}

// smoothPath draws a monotone cubic through the points (no overshoot past a high or low).
func smoothPath(xs, ys []float64) string {
	n := len(xs)
	if n == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "M%.1f %.1f", xs[0], ys[0])
	if n == 1 {
		return b.String()
	}
	d := make([]float64, n-1)
	for i := range d {
		d[i] = (ys[i+1] - ys[i]) / (xs[i+1] - xs[i])
	}
	m := make([]float64, n)
	m[0], m[n-1] = d[0], d[n-2]
	for i := 1; i < n-1; i++ {
		if d[i-1]*d[i] <= 0 {
			m[i] = 0
		} else {
			m[i] = (d[i-1] + d[i]) / 2
		}
	}
	for i := 0; i < n-1; i++ {
		if d[i] == 0 {
			m[i], m[i+1] = 0, 0
			continue
		}
		a, c := m[i]/d[i], m[i+1]/d[i]
		if s := a*a + c*c; s > 9 {
			t := 3 / math.Sqrt(s)
			m[i], m[i+1] = t*a*d[i], t*c*d[i]
		}
	}
	for i := 0; i < n-1; i++ {
		h := (xs[i+1] - xs[i]) / 3
		fmt.Fprintf(&b, " C%.1f %.1f %.1f %.1f %.1f %.1f", xs[i]+h, ys[i]+m[i]*h, xs[i+1]-h, ys[i+1]-m[i+1]*h, xs[i+1], ys[i+1])
	}
	return b.String()
}

// buildWxStrip lays the strip out from the hours cells. now is an hours label ("9a") or "" for no marker; a now
// before the first hour sits on the first hour, a now after the last draws no marker.
func buildWxStrip(s Section) WxView {
	v := WxView{Line: s.Line}
	var pts []WxPoint
	for _, h := range s.Hours {
		hr, ok1 := hourOf(h.Label)
		t, ok2 := tempOf(h.Temp)
		if !ok1 || !ok2 {
			continue
		}
		if n := len(pts); n > 0 && hr < pts[n-1].Hour {
			hr += 24 // the day runs past midnight: 1 AM after 11 PM is hour 25, not hour 1
		}
		pts = append(pts, WxPoint{Hour: hr, Temp: t, Rain: rainOf(h.Rain, h.Hot), Icon: h.Icon})
	}
	if len(pts) == 0 {
		return v
	}
	lo, hi := pts[0].Temp, pts[0].Temp
	iLo, iHi := 0, 0
	for i, p := range pts {
		if p.Temp < lo {
			lo, iLo = p.Temp, i
		}
		if p.Temp > hi {
			hi, iHi = p.Temp, i
		}
	}
	span := float64(hi - lo)
	if span < 6 {
		span = 6 // a near-flat day stays near-flat
	}
	first, last := pts[0].Hour, pts[len(pts)-1].Hour
	width := float64(last - first)
	if width < 1 {
		width = 1
	}
	xs, ys := make([]float64, len(pts)), make([]float64, len(pts))
	for i := range pts {
		pts[i].X = float64(pts[i].Hour-first) / width * 100
		pts[i].Y = 100 - (float64(pts[i].Temp-lo)/span)*100
		if hi == lo {
			pts[i].Y = 50
		}
		xs[i], ys[i] = pts[i].X*10, pts[i].Y
	}
	v.Path = smoothPath(xs, ys)
	v.Grid = []float64{0, 50, 100}

	// Rain bands: each contiguous run of 40%+ hours, half an hour either side of the run.
	half := 0.5 / width * 100
	for i := 0; i < len(pts); {
		if pts[i].Rain < WxRainHot {
			i++
			continue
		}
		j := i
		for j+1 < len(pts) && pts[j+1].Rain >= WxRainHot {
			j++
		}
		a, b := math.Max(0, pts[i].X-half), math.Min(100, pts[j].X+half)
		v.Bands = append(v.Bands, WxBand{X: a, W: b - a})
		i = j + 1
	}
	v.Legend = len(v.Bands) > 0

	// Hour labels every 3 hours. The first and the last hour are always labelled and never thinned (a short day has no
	// 3-hour mark at all); a 3-hour label too close to either of them is dropped so none overprint.
	const tickGap, thinGap = 18.0, 30.0 // percent of the plot: one "12:00 PM" label is about 60px of a 320px plot
	for i, p := range pts {
		end := i == 0 || i == len(pts)-1
		if end {
			v.Ticks = append(v.Ticks, WxTick{X: p.X, Label: clock12(p.Hour), Align: align(p.X)})
			continue
		}
		if p.Hour%3 != 0 {
			continue
		}
		d := math.Min(p.X-pts[0].X, pts[len(pts)-1].X-p.X)
		if d >= tickGap {
			// Within thinGap of an end label it fits on a wide screen only: a narrow one thins it.
			v.Ticks = append(v.Ticks, WxTick{X: p.X, Label: clock12(p.Hour), Align: align(p.X), Thin: p.Hour%6 != 0 || d < thinGap})
		}
	}

	// Icons only where the condition changes (the first hour counts: it is where the day starts).
	prev := ""
	for _, p := range pts {
		if p.Icon == prev {
			continue
		}
		prev = p.Icon
		v.Changes++
		v.Icons = append(v.Icons, WxIcon{X: p.X, HTML: iconHTML(p.Icon), Label: p.Icon, Align: align(p.X)})
	}

	// Named temperatures: the high, the low and now. When now is the high or the low it takes that label.
	nowIdx := -1
	if s.Now != "" {
		if nh, ok := hourOf(s.Now); ok {
			for i, p := range pts {
				if p.Hour <= nh {
					nowIdx = i
				}
			}
			if nh < first && nh+24 <= last {
				nh += 24 // now after midnight on a day that runs past it
				for i, p := range pts {
					if p.Hour <= nh {
						nowIdx = i
					}
				}
			} else if nh < first {
				nowIdx = 0
			}
			if nh > last {
				nowIdx = -1
			}
		}
	}
	mark := func(i int, below bool, now bool) {
		text := fmt.Sprintf("%d°", pts[i].Temp)
		if now {
			text = "now " + text
		}
		if pts[i].X < 12 || pts[i].X > 88 {
			below = false // under a point at an edge is the axis row, where it sat on the hour labels
		}
		v.Marks = append(v.Marks, WxMark{X: pts[i].X, Y: pts[i].Y, Text: text, Below: below, Now: now, Align: align(pts[i].X)})
	}
	if hi != lo {
		mark(iHi, false, nowIdx == iHi)
		if iLo != iHi {
			mark(iLo, true, nowIdx == iLo)
		}
	}
	if nowIdx >= 0 {
		v.HasNow, v.NowX, v.NowY = true, pts[nowIdx].X, pts[nowIdx].Y
		if hi == lo || (nowIdx != iHi && nowIdx != iLo) {
			// Put the now label on the side with room: above, unless that would crowd the high label.
			below := false
			if hi != lo && math.Abs(pts[nowIdx].X-pts[iHi].X) < 16 {
				below = true
			}
			mark(nowIdx, below, true)
			m := &v.Marks[len(v.Marks)-1]
			m.Side = "r"
			if nowIdx+1 < len(pts) && pts[nowIdx+1].Temp >= pts[nowIdx].Temp {
				m.Side = "l"
			}
			// A side label needs room: near an edge a side label clipped or the align rule drew it across the line.
			// Never under the dot here: below the plot's left or right edge is the axis row, where it sat on the hour labels.
			if m.X < 12 || m.X > 88 {
				m.Side = ""
				m.Below = false
				for _, o := range v.Marks[:len(v.Marks)-1] {
					if !o.Below && math.Abs(o.X-m.X) < 16 {
						m.Side = "u" // a high or an edge low sits just beside it above: stack the now label over that label
					}
				}
			}
		}
	}
	return v
}

// clock12 is the axis label of an hour in the day pages' one clock format: "6:00 AM", "12:00 PM".
func clock12(h int) string {
	h %= 24 // hours past midnight arrive as 24-29 so they sort after 11 PM
	ap := "AM"
	if h >= 12 {
		ap = "PM"
	}
	if h %= 12; h == 0 {
		h = 12
	}
	return fmt.Sprintf("%d:00 %s", h, ap)
}
