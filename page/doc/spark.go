package doc

import (
	"fmt"
	"html/template"
	"slices"
	"strings"
)

// sparkHTML draws a Stat's Spark as a small inline SVG line (120x26), with a dot at SparkNow. SparkMarks
// adds small muted labels under the line (120x38).
// Used for the day's hourly temperatures in the morning page's top row.
func sparkHTML(st Stat) template.HTML {
	v := st.Spark
	if len(v) < 2 {
		return ""
	}
	lo, hi := v[0], v[0]
	for _, x := range v {
		lo, hi = min(lo, x), max(hi, x)
	}
	const w, h, pad = 120.0, 26.0, 3.0
	span := float64(hi - lo)
	if span == 0 {
		span = 1
	}
	pt := func(i int) (float64, float64) {
		x := pad + float64(i)*(w-2*pad)/float64(len(v)-1)
		y := h - pad - float64(v[i]-lo)*(h-2*pad)/span
		return x, y
	}
	var b strings.Builder
	for i := range v {
		x, y := pt(i)
		if i == 0 {
			fmt.Fprintf(&b, "M%.1f %.1f", x, y)
		} else {
			fmt.Fprintf(&b, " L%.1f %.1f", x, y)
		}
	}
	dot := ""
	if st.SparkNow >= 0 && st.SparkNow < len(v) {
		x, y := pt(st.SparkNow)
		dot = fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="3"/>`, x, y)
	}
	class, height := "spark", int(h)
	var marks strings.Builder
	for _, i := range sparkKeep(st.SparkMarks, len(v), pt) {
		m := st.SparkMarks[i]
		class, height = "spark marked", 38
		x, _ := pt(i)
		anchor := "middle"
		switch i {
		case 0:
			anchor = "start"
		case len(v) - 1:
			anchor = "end"
		}
		fmt.Fprintf(&marks, `<text x="%.1f" y="36" text-anchor="%s">%s</text>`, x, anchor, template.HTMLEscapeString(m))
	}
	return template.HTML(fmt.Sprintf(`<svg class="%s" width="120" height="%d" viewBox="0 0 120 %d" aria-label="%d to %d degrees today" role="img"><path d="%s"/>%s%s</svg>`,
		class, height, height, lo, hi, b.String(), dot, marks.String()))
}

// sparkLabelPx is the estimated width of a spark axis label: the CSS gives .spark text 10px type, about 6px a character.
func sparkLabelPx(s string) float64 { return 6 * float64(len([]rune(s))) }

// sparkKeep picks the marks to draw: the first and the last always, then the middle ones left to right, each only
// if its extent keeps a 4px gap from every label already kept. A label that would overprint another is dropped.
func sparkKeep(marks []string, n int, pt func(int) (float64, float64)) []int {
	const gap = 4.0
	type ext struct{ lo, hi float64 }
	extent := func(i int) ext {
		x, _ := pt(i)
		wd := sparkLabelPx(marks[i])
		switch i {
		case 0:
			return ext{x, x + wd}
		case n - 1:
			return ext{x - wd, x}
		}
		return ext{x - wd/2, x + wd/2}
	}
	var idx []int
	for i, m := range marks {
		if m != "" && i < n {
			idx = append(idx, i)
		}
	}
	if len(idx) == 0 {
		return nil
	}
	order := []int{idx[0]}
	if len(idx) > 1 {
		order = append(order, idx[len(idx)-1])
		order = append(order, idx[1:len(idx)-1]...)
	}
	var kept []int
	var exts []ext
	for _, i := range order {
		e := extent(i)
		ok := true
		for _, k := range exts {
			if e.lo < k.hi+gap && k.lo < e.hi+gap {
				ok = false
			}
		}
		if ok {
			kept, exts = append(kept, i), append(exts, e)
		}
	}
	slices.Sort(kept)
	return kept
}
