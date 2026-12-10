package doc

// :::chart line|bar — a line or bar chart drawn at render time (no script library, no fetch when opened).
//
// Marks and colour follow the dataviz skill: one y axis from zero, a recessive grid, 2px lines, bars with a 4px
// rounded data end and a 2px gap, a legend for 2+ series plus direct end labels on lines, a hover/tap tooltip per x
// (the page's own popover, so it stays inside the viewport), and the numbers as a table under "Table".
// The palette is the 776 violet first, then the skill's orange, aqua and yellow (validated with the skill's
// validate_palette.js, light on #f4f3ee and dark on #1a1a19; see vizCSS). At most 4 hues: past 4 series (or top=N) the
// smallest by total fold into one grey "Other" (the muted ink), never a generated colour.
//
// The plot is HTML positioned in percent, with only the line paths in a stretched SVG (non-scaling strokes), so
// text stays sharp and readable at 390px and at 1280px.

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const maxSeries = 4

type series struct {
	name string
	cls  string // s1..s4, or "so" for the grey Other
	vals []float64
	ok   []bool
}

// chartHTML renders one chart block with the anchor id. A problem with the block itself (bad type, unknown column)
// shows as an error box with the reason, so a broken chart is visible on the page.
func chartHTML(bare []string, kv map[string]string, d Dataset, id string) string {
	open := `<figure class="chart" id="` + id + `">`
	if d.Err != "" {
		return open + chartTitle(kv, id) + errHTML(d) + `</figure>`
	}
	typ := ""
	for _, b := range bare {
		if b == "line" || b == "bar" {
			typ = b
		}
	}
	fail := func(msg string) string {
		d.Err = msg
		return open + chartTitle(kv, id) + errHTML(d) + `</figure>`
	}
	if typ == "" {
		return fail(`chart needs a type: ":::chart line" or ":::chart bar"`)
	}
	if len(d.Rows) == 0 {
		msg := d.Empty
		if msg == "" {
			msg = "No rows."
		}
		return open + chartTitle(kv, id) + `<div class="dataempty">` + html.EscapeString(msg) + `</div>` + asOfHTML(d) + `</figure>`
	}
	xName, labels, ss, err := chartSeries(bare, kv, d)
	if err != nil {
		return fail(err.Error())
	}
	lo, hi := 0.0, 0.0
	for _, s := range ss {
		for i, v := range s.vals {
			if s.ok[i] {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	ticks := niceTicks(lo, hi)
	min, max := ticks[0], ticks[len(ticks)-1]
	pct := func(v float64) float64 {
		if max == min {
			return 0
		}
		return (v - min) / (max - min) * 100
	}
	unit := kv["unit"]
	n := len(labels)
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

	var b strings.Builder
	aria := kv["title"]
	if aria == "" {
		aria = strings.Join(seriesNames(ss), ", ") + " by " + xName
	}
	b.WriteString(`<figure class="chart chart-` + typ + `" id="` + id + `" role="group" aria-label="` + html.EscapeString(aria) + `">` + chartTitle(kv, id))
	if len(ss) > 1 {
		b.WriteString(`<div class="clegend">`)
		for _, s := range ss {
			fmt.Fprintf(&b, `<span class="%s"><i></i>%s</span>`, s.cls, html.EscapeString(s.name))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`<div class="cbody"><div class="cy" aria-hidden="true">`)
	for _, t := range ticks {
		fmt.Fprintf(&b, `<span style="bottom:%s%%">%s</span>`, f(pct(t)), html.EscapeString(fmtTick(t)))
	}
	b.WriteString(`</div><div class="cplot">`)
	for _, t := range ticks {
		cls := "cgl"
		if t == 0 {
			cls += " zero"
		}
		fmt.Fprintf(&b, `<span class="%s" style="bottom:%s%%"></span>`, cls, f(pct(t)))
	}
	if typ == "line" {
		b.WriteString(`<svg class="clines" viewBox="0 0 1000 1000" preserveAspectRatio="none" aria-hidden="true">`)
		for _, s := range ss {
			var pts []string
			flush := func() {
				if len(pts) > 1 {
					fmt.Fprintf(&b, `<polyline class="%s" points="%s" vector-effect="non-scaling-stroke"/>`, s.cls, strings.Join(pts, " "))
				}
				pts = nil
			}
			for i, v := range s.vals {
				if !s.ok[i] { // a gap in the data is a gap in the line, never a zero
					flush()
					continue
				}
				pts = append(pts, f((float64(i)+.5)/float64(n)*1000)+","+f(1000-pct(v)*10))
			}
			flush()
		}
		b.WriteString(`</svg>`)
	} else {
		b.WriteString(`<div class="cbars" aria-hidden="true">`)
		for i := 0; i < n; i++ {
			b.WriteString(`<div class="cbg">`)
			for _, s := range ss {
				h := 0.0
				if s.ok[i] {
					h = pct(s.vals[i]) - pct(0)
				}
				fmt.Fprintf(&b, `<span class="cb %s"><i style="bottom:%s%%;height:%s%%"></i></span>`, s.cls, f(pct(0)), f(math.Max(h, 0)))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
	}
	// One hit column per x: the hover/tap target, the crosshair, the line dots, and the tooltip body.
	b.WriteString(`<div class="chits">`)
	for i := 0; i < n; i++ {
		edge := ""
		if i == n-1 {
			edge = " last"
		}
		b.WriteString(`<div class="chit tip tip-box` + edge + `" tabindex="0" aria-label="` + html.EscapeString(labels[i]) + `">`)
		if typ == "line" {
			for _, s := range ss {
				if s.ok[i] {
					fmt.Fprintf(&b, `<i class="cdot %s" style="bottom:%s%%"></i>`, s.cls, f(pct(s.vals[i])))
				}
			}
		}
		b.WriteString(`<span class="tipbody" hidden><span class="ctt"><b>` + html.EscapeString(labels[i]) + `</b>`)
		for _, s := range ss {
			v := "no data"
			if s.ok[i] {
				v = fmtNum(s.vals[i]) + unitSuffix(unit)
			}
			fmt.Fprintf(&b, `<span class="ctr %s"><i></i>%s<em>%s</em></span>`, s.cls, html.EscapeString(s.name), html.EscapeString(v))
		}
		b.WriteString(`</span></span></div>`)
	}
	b.WriteString(`</div></div>`)
	if typ == "line" { // direct labels at the line ends, nudged apart so they never sit on each other
		longest := 0
		for _, s := range ss {
			if l := len([]rune(s.name)); l > longest {
				longest = l
			}
		}
		fmt.Fprintf(&b, `<div class="cend" aria-hidden="true" style="--endw:%.1fem">`, float64(longest)*0.52+2)
		type lab struct {
			k int
			y float64
		}
		var ls []lab
		for k, s := range ss {
			for i := n - 1; i >= 0; i-- {
				if s.ok[i] {
					ls = append(ls, lab{k, pct(s.vals[i])})
					break
				}
			}
		}
		ys := make([]float64, len(ls))
		for i := range ls {
			ys[i] = ls[i].y
		}
		ys = spreadLabels(ys, 11)
		for i, l := range ls {
			fmt.Fprintf(&b, `<span class="%s" style="bottom:%s%%">%s</span>`, ss[l.k].cls, f(ys[i]), html.EscapeString(ss[l.k].name))
		}
		b.WriteString(`</div>`)
	} else {
		b.WriteString(`<div></div>`)
	}
	b.WriteString(`<div></div><div class="cxl" aria-hidden="true">`)
	every := int(math.Ceil(float64(n) / 8))
	for i, l := range labels {
		t, cls := "", ""
		if i%every == 0 {
			t = l
			if (i/every)%2 == 1 && n > 4 {
				cls = ` class="odd"` // hidden on a phone, so labels never collide at 390px
			}
		}
		fmt.Fprintf(&b, `<span%s>%s</span>`, cls, html.EscapeString(t))
	}
	b.WriteString(`</div><div></div></div>`)
	b.WriteString(`<details class="ctab"><summary>Table</summary><div class="scroll"><table><thead><tr><th>` + html.EscapeString(xName) + `</th>`)
	for _, s := range ss {
		b.WriteString(`<th class="num">` + html.EscapeString(s.name) + `</th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)
	for i, l := range labels {
		b.WriteString(`<tr><td>` + html.EscapeString(l) + `</td>`)
		for _, s := range ss {
			v := ""
			if s.ok[i] {
				v = fmtNum(s.vals[i])
			}
			b.WriteString(`<td class="num">` + v + `</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div></details>` + asOfHTML(d) + `</figure>` + "\n")
	return b.String()
}

// chartTitle is the caption: the title and a "#" link to this chart alone (the page script copies its full URL).
func chartTitle(kv map[string]string, id string) string {
	return `<figcaption class="ctitle"><span>` + html.EscapeString(kv["title"]) + `</span>` + linkHTML(id) + `</figcaption>`
}

// linkHTML is the copy-a-link anchor for a block with an id ("" = none).
func linkHTML(id string) string {
	if id == "" {
		return ""
	}
	return `<a class="clink" href="#` + id + `" title="Copy a link to this block" aria-label="Copy a link to this block">#</a>`
}

var slugDrop = regexp.MustCompile(`[^a-z0-9]+`)

// blockID is a block's anchor: its title as a slug ("MCP calls per day" -> mcp-calls-per-day), else the kind, made
// unique in the doc with -2, -3. The id is the same on every render, so a link in Slack keeps working.
func blockID(st *mdState, title, kind string) string {
	s := strings.Trim(slugDrop.ReplaceAllString(strings.ToLower(mdPlain(title)), "-"), "-")
	if len(s) > 60 { // cut at a word end, so a link never ends mid-word
		if i := strings.LastIndexByte(s[:61], '-'); i > 0 {
			s = s[:i]
		} else {
			s = s[:60]
		}
	}
	if s == "" {
		s = kind
	}
	if st.ids == nil {
		st.ids = map[string]bool{}
	}
	id := s
	for n := 2; st.ids[id]; n++ {
		id = s + "-" + strconv.Itoa(n)
	}
	st.ids[id] = true
	return id
}

// chartSeries turns the rows into x labels and series. sort= (a column, "desc" to flip) orders the rows and limit=
// keeps the first N x values. series= pivots long rows (x, series, y) into one series per value (y sums when an x
// repeats). Past top= series (default and most: 4, the palette) the smallest by total fold into one grey "Other".
func chartSeries(bare []string, kv map[string]string, d Dataset) (xName string, labels []string, ss []series, err error) {
	col := func(name string) int {
		for i, c := range d.Columns {
			if strings.EqualFold(strings.TrimSpace(c), strings.TrimSpace(name)) {
				return i
			}
		}
		return -1
	}
	missing := func(what, name string) error {
		return fmt.Errorf("%s column %q is not in the data (columns: %s)", what, strings.TrimSpace(name), strings.Join(d.Columns, ", "))
	}
	has := func(w string) bool {
		for _, b := range bare {
			if b == w {
				return true
			}
		}
		return false
	}
	xi := 0
	if x := kv["x"]; x != "" {
		if xi = col(x); xi < 0 {
			return "", nil, nil, missing("x", x)
		}
	}
	xName = d.Columns[xi]
	si := -1
	if s := kv["series"]; s != "" {
		if si = col(s); si < 0 {
			return "", nil, nil, missing("series", s)
		}
	}
	var yi []int
	if y := kv["y"]; y != "" {
		for _, n := range strings.Split(y, ",") {
			i := col(n)
			if i < 0 {
				return "", nil, nil, missing("y", n)
			}
			yi = append(yi, i)
		}
	} else {
		for i := range d.Columns {
			if i != xi && i != si && numericCol(d, i) {
				yi = append(yi, i)
			}
		}
	}
	if len(yi) == 0 {
		return "", nil, nil, fmt.Errorf("no numeric column to plot")
	}
	if si >= 0 && len(yi) != 1 {
		if kv["y"] != "" {
			return "", nil, nil, fmt.Errorf("series= takes one y column, not %d", len(yi))
		}
		yi = yi[:1]
	}
	top := maxSeries
	if t := kv["top"]; t != "" {
		if top, err = strconv.Atoi(t); err != nil || top < 1 || top > maxSeries {
			return "", nil, nil, fmt.Errorf("top=%s: want 1 to %d", t, maxSeries)
		}
	}
	rows := d.Rows
	if s := kv["sort"]; s != "" {
		c := col(s)
		if c < 0 {
			return "", nil, nil, missing("sort", s)
		}
		num := numericCol(d, c)
		rows = append([][]Cell(nil), rows...)
		at := func(r []Cell) Cell {
			if c < len(r) {
				return r[c]
			}
			return Cell{}
		}
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := at(rows[i]), at(rows[j])
			if num {
				if has("desc") {
					return a.Num > b.Num
				}
				return a.Num < b.Num
			}
			if has("desc") {
				return a.Text > b.Text
			}
			return a.Text < b.Text
		})
	}
	text := func(r []Cell, i int) string {
		if i < len(r) {
			return r[i].Text
		}
		return ""
	}
	val := func(r []Cell, i int) (float64, bool) {
		if i < len(r) && r[i].IsNum {
			return r[i].Num, true
		}
		return 0, false
	}
	if si < 0 { // wide rows: one series per y column, one x per row
		ss = make([]series, len(yi))
		for k, c := range yi {
			ss[k].name = d.Columns[c]
		}
		for _, r := range rows {
			labels = append(labels, text(r, xi))
			for k, c := range yi {
				v, ok := val(r, c)
				ss[k].vals = append(ss[k].vals, v)
				ss[k].ok = append(ss[k].ok, ok)
			}
		}
	} else { // long rows: one series per value of the series column
		xs, byName := map[string]int{}, map[string]int{}
		for _, r := range rows {
			x := text(r, xi)
			if _, ok := xs[x]; !ok {
				xs[x] = len(labels)
				labels = append(labels, x)
			}
		}
		for _, r := range rows {
			name := text(r, si)
			k, ok := byName[name]
			if !ok {
				k = len(ss)
				byName[name] = k
				ss = append(ss, series{name: name, vals: make([]float64, len(labels)), ok: make([]bool, len(labels))})
			}
			if v, ok := val(r, yi[0]); ok {
				i := xs[text(r, xi)]
				ss[k].vals[i] += v
				ss[k].ok[i] = true
			}
		}
		ss = byTotal(ss)
	}
	if l := kv["limit"]; l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 {
			return "", nil, nil, fmt.Errorf("limit=%s: want a whole number of 1 or more", l)
		}
		if n < len(labels) {
			labels = labels[:n]
			for k := range ss {
				ss[k].vals, ss[k].ok = ss[k].vals[:n], ss[k].ok[:n]
			}
		}
	}
	if len(ss) > top { // the top N by total keep a hue; the rest are one grey Other, never a made-up colour
		ranked := byTotal(ss)
		other := series{name: "Other", cls: "so", vals: make([]float64, len(labels)), ok: make([]bool, len(labels))}
		for _, s := range ranked[top:] {
			for i := range labels {
				if s.ok[i] {
					other.vals[i] += s.vals[i]
					other.ok[i] = true
				}
			}
		}
		ss = append(ranked[:top:top], other)
	}
	for k := range ss {
		if ss[k].cls == "" {
			ss[k].cls = "s" + strconv.Itoa(k+1)
		}
	}
	return xName, labels, ss, nil
}

// byTotal orders series by their sum, largest first (ties by name), so the biggest gets the brand colour.
func byTotal(ss []series) []series {
	out := append([]series(nil), ss...)
	tot := func(s series) float64 {
		t := 0.0
		for i, v := range s.vals {
			if s.ok[i] {
				t += v
			}
		}
		return t
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := tot(out[i]), tot(out[j]); a != b {
			return a > b
		}
		return out[i].name < out[j].name
	})
	return out
}

func seriesNames(ss []series) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.name)
	}
	return out
}

func unitSuffix(u string) string {
	if u == "" {
		return ""
	}
	if u == "%" {
		return "%"
	}
	return " " + u
}

func numericCol(d Dataset, i int) bool {
	seen := false
	for _, r := range d.Rows {
		if i >= len(r) || r[i].Text == "" && !r[i].IsNum {
			continue
		}
		if !r[i].IsNum {
			return false
		}
		seen = true
	}
	return seen
}

// niceTicks returns 3 to 6 round tick values covering lo..hi, always including zero.
func niceTicks(lo, hi float64) []float64 {
	if hi <= lo {
		hi = lo + 1
	}
	span := hi - lo
	mag := math.Pow(10, math.Floor(math.Log10(span/5)))
	step := mag * 10
	for _, m := range []float64{1, 2, 5, 10} { // the smallest round step that needs at most 6 intervals
		if math.Ceil(hi/(m*mag))-math.Floor(lo/(m*mag)) <= 6 {
			step = m * mag
			break
		}
	}
	start := math.Floor(lo/step) * step
	end := math.Ceil(hi/step) * step
	var t []float64
	for k := math.Round(start / step); k <= math.Round(end/step); k++ {
		v, _ := strconv.ParseFloat(strconv.FormatFloat(k*step, 'g', 12, 64), 64) // 3*0.2 is 0.6, not 0.6000000000000001
		t = append(t, v)
	}
	return t
}

func fmtTick(v float64) string {
	a := math.Abs(v)
	switch {
	case a >= 1e6:
		return strings.TrimSuffix(strconv.FormatFloat(v/1e6, 'f', 1, 64), ".0") + "M"
	case a >= 1e4:
		return strings.TrimSuffix(strconv.FormatFloat(v/1e3, 'f', 1, 64), ".0") + "k"
	}
	return fmtNum(math.Round(v*100) / 100)
}

// spreadLabels pushes label positions (percent of the plot height) apart to at least gap, keeping their order.
func spreadLabels(ys []float64, gap float64) []float64 {
	idx := make([]int, len(ys))
	for i := range idx {
		idx[i] = i
	}
	for i := 1; i < len(idx); i++ { // insertion sort by y
		for j := i; j > 0 && ys[idx[j]] < ys[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
	out := append([]float64(nil), ys...)
	for i := 1; i < len(idx); i++ {
		if out[idx[i]] < out[idx[i-1]]+gap {
			out[idx[i]] = out[idx[i-1]] + gap
		}
	}
	if len(idx) > 0 && out[idx[len(idx)-1]] > 100 { // ran off the top: shift the stack down
		over := out[idx[len(idx)-1]] - 100
		for _, i := range idx {
			out[i] = math.Max(0, out[i]-over)
		}
	}
	return out
}

// sparkSVG is a small inline line (tiles) or bar (table cells) chart, scaled to its own maximum.
func sparkSVG(v []float64, bars bool) string {
	if len(v) == 0 {
		return ""
	}
	max := 0.0
	for _, x := range v {
		max = math.Max(max, x)
	}
	if max == 0 {
		max = 1
	}
	f := func(x float64) string { return strconv.FormatFloat(x, 'f', 1, 64) }
	label := "trend: " + fmtNum(v[0]) + " to " + fmtNum(v[len(v)-1]) + ", peak " + fmtNum(max)
	var b strings.Builder
	if bars {
		w := float64(len(v)) * 4
		fmt.Fprintf(&b, `<svg class="spark sparkbar" viewBox="0 0 %s 20" preserveAspectRatio="none" role="img" aria-label="%s">`, f(w), html.EscapeString(label))
		for i, x := range v {
			h := x / max * 19
			if x > 0 && h < 1.5 {
				h = 1.5
			}
			fmt.Fprintf(&b, `<rect x="%s" y="%s" width="3" height="%s"/>`, f(float64(i)*4), f(20-h), f(h))
		}
		b.WriteString(`</svg>`)
		return b.String()
	}
	var pts []string
	for i, x := range v {
		px := 0.0
		if len(v) > 1 {
			px = float64(i) / float64(len(v)-1) * 100
		}
		pts = append(pts, f(px)+","+f(19-x/max*17))
	}
	fmt.Fprintf(&b, `<svg class="spark" viewBox="0 0 100 20" preserveAspectRatio="none" role="img" aria-label="%s"><polyline points="%s" vector-effect="non-scaling-stroke"/></svg>`,
		html.EscapeString(label), strings.Join(pts, " "))
	return b.String()
}
