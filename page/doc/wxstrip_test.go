package doc

import (
	"bytes"
	"strings"
	"testing"
)

func hrs(rows ...[3]string) []Hour { // label, icon, temp
	var out []Hour
	for _, r := range rows {
		out = append(out, Hour{Label: r[0], Icon: r[1], Temp: r[2]})
	}
	return out
}

func dayHours() []Hour {
	return hrs([3]string{"6a", "partly-cloudy", "55°"}, [3]string{"9a", "partly-cloudy", "63°"}, [3]string{"12p", "partly-cloudy", "71°"},
		[3]string{"2p", "partly-cloudy", "73°"}, [3]string{"3p", "partly-cloudy", "72°"}, [3]string{"4p", "cloudy", "70°"},
		[3]string{"7p", "cloudy", "63°"}, [3]string{"10p", "cloudy", "60°"})
}

func TestWxStripIconOnlyOnChange(t *testing.T) {
	v := buildWxStrip(Section{Hours: dayHours()})
	if v.Changes != 2 || len(v.Icons) != 2 {
		t.Fatalf("8 hours, 2 conditions: want 2 icons, got %d", len(v.Icons))
	}
	if v.Icons[1].Label != "cloudy" || v.Icons[1].X <= v.Icons[0].X {
		t.Errorf("second icon should be the cloud at 4p: %+v", v.Icons)
	}
}

func TestWxStripRainLegendOnlyWhenNeeded(t *testing.T) {
	dry := buildWxStrip(Section{Hours: dayHours()})
	if dry.Legend || len(dry.Bands) != 0 {
		t.Fatalf("no rain hour: no legend, no band; got legend=%v bands=%d", dry.Legend, len(dry.Bands))
	}
	wet := dayHours()
	wet[2].Rain, wet[3].Rain = "40%", "60%"
	v := buildWxStrip(Section{Hours: wet})
	if !v.Legend || len(v.Bands) != 1 {
		t.Fatalf("two adjacent 40%%+ hours: one band and a legend; got legend=%v bands=%d", v.Legend, len(v.Bands))
	}
	wet[2].Rain = "39%" // 39 does not qualify; 60 still does
	if v = buildWxStrip(Section{Hours: wet}); len(v.Bands) != 1 {
		t.Errorf("39%% must not extend the band; bands=%d", len(v.Bands))
	}
	html, err := RenderSpec(&Spec{V: 1, Title: "Wx test", Heading: "h", Sections: []Section{{Heading: "Weather", Kind: "wxstrip", Hours: dayHours()}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(html), `class="wxlegend"`) {
		t.Error("the legend element must not render on a dry day")
	}
}

func TestWxStripMarks(t *testing.T) {
	v := buildWxStrip(Section{Hours: dayHours(), Now: "9a"})
	var texts []string
	for _, m := range v.Marks {
		texts = append(texts, m.Text)
	}
	got := strings.Join(texts, "|")
	if got != "73°|55°|now 63°" {
		t.Errorf("marks = %q, want high, low, now", got)
	}
	if !v.HasNow {
		t.Error("now marker missing")
	}
	if late := buildWxStrip(Section{Hours: dayHours(), Now: "11p"}); late.HasNow {
		t.Error("a now after the last hour draws no marker")
	}
	if mid := buildWxStrip(Section{Hours: dayHours(), Now: "6a"}); len(mid.Marks) != 2 || mid.Marks[1].Text != "now 55°" {
		t.Errorf("now on the low takes the low label: %+v", mid.Marks)
	}
}

func TestWxStripSpecChecks(t *testing.T) {
	spec := `{"v":1,"title":"Wx test","heading":"h","stats":[{"value":"16","label":"overdue","href":"#overdue"}],"sections":[{"heading":"Weather","kind":"wxstrip","anchor":"weather","line":"55° at 6a","now":"9a","items":[{"label":"6a","icon":"cloudy","temp":"55°"},{"label":"7a","icon":"cloudy","temp":"57°"}]}]}`
	s, err := ParseSpec([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	if errs := s.Check(); len(errs) != 0 {
		t.Fatalf("valid spec rejected: %v", errs)
	}
	html, err := RenderSpec(s)
	if err != nil || !strings.Contains(string(html), `<section id="weather">`) || !strings.Contains(string(html), `href="#overdue"`) {
		t.Fatalf("anchor or stat link missing (err=%v)", err)
	}
	bad := strings.Replace(spec, `"temp":"57°"`, `"temp":"warm"`, 1)
	if s, _ := ParseSpec([]byte(bad)); len(s.Check()) == 0 {
		t.Error("a non-numeric temp must fail check")
	}
	bad = strings.Replace(spec, `"href":"#overdue"`, `"href":"javascript:x"`, 1)
	if s, _ := ParseSpec([]byte(bad)); len(s.Check()) == 0 {
		t.Error("a javascript: stat link must fail check")
	}
}

// The now label sits beside its dot on the side the line is not, so it never prints over the line.
func TestWxStripNowLabelSide(t *testing.T) {
	v := buildWxStrip(Section{Hours: dayHours(), Now: "9a"}) // climbing after 9a
	if m := v.Marks[len(v.Marks)-1]; !m.Now || m.Side != "l" {
		t.Errorf("climbing line: label goes left, got %+v", m)
	}
	v = buildWxStrip(Section{Hours: dayHours(), Now: "4p"}) // falling after 4p
	if m := v.Marks[len(v.Marks)-1]; !m.Now || m.Side != "r" {
		t.Errorf("falling line: label goes right, got %+v", m)
	}
}

// dense and fold: the heading shrinks and the weather shows as its words, with the strip behind them.
func TestFoldedStripAndDensePage(t *testing.T) {
	sp, err := ParseSpec([]byte(`{"v":1,"title":"t","heading":"h","dense":true,"sections":[{"heading":"Weather","kind":"wxstrip","fold":true,"line":"Sunny.","items":[{"label":"6a","icon":"clear-day","temp":"27°"},{"label":"7a","icon":"clear-day","temp":"30°"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	html, err := RenderSpec(sp)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="wrap dense"`, `<details class="wxfold"><summary>Sunny.</summary>`, "</details>"} {
		if !bytes.Contains(html, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestWxNowLabelNearLeftEdgeClimbingSitsAbove(t *testing.T) {
	s := Section{Now: "7a", Hours: hrs([3]string{"6a", "", "46°"}, [3]string{"7a", "", "47°"}, [3]string{"12p", "", "64°"}, [3]string{"10p", "", "50°"})}
	v := buildWxStrip(s)
	var now *WxMark
	for i := range v.Marks {
		if v.Marks[i].Now {
			now = &v.Marks[i]
		}
	}
	if now == nil || (now.Side != "" && now.Side != "u") || now.Below { // "u": stacked over the edge low beside it
		t.Fatalf("now mark = %+v, want over the dot (under it is the axis row), no side", now)
	}
}

// 390px phone, 2026-12-08: "now 43°" at the left edge went Below the dot, onto the "6:00 AM 9:00 AM" axis row.
func TestWxStripNowAtEdgeNeverBelow(t *testing.T) {
	h := hrs([3]string{"6a", "clear-day", "43°"}, [3]string{"9a", "clear-day", "52°"}, [3]string{"12p", "clear-day", "60°"},
		[3]string{"3p", "clear-day", "62°"}, [3]string{"6p", "clear-day", "55°"}, [3]string{"9p", "clear-day", "48°"})
	h[5].Temp = "40°"
	v := buildWxStrip(Section{Hours: h, Now: "6a"})
	for _, m := range v.Marks {
		if m.Now && m.Below {
			t.Errorf("now label at the left edge is Below: %+v", m)
		}
	}
	h2 := hrs([3]string{"6a", "clear-day", "43°"}, [3]string{"9a", "clear-day", "60°"}, [3]string{"12p", "clear-day", "62°"},
		[3]string{"3p", "clear-day", "55°"}, [3]string{"6p", "clear-day", "50°"}, [3]string{"9p", "clear-day", "47°"})
	h2[0].Temp = "40°"
	v = buildWxStrip(Section{Hours: h2, Now: "9p"})
	for _, m := range v.Marks {
		if m.Now && m.Below {
			t.Errorf("now label at the right edge is Below: %+v", m)
		}
	}
	if len(v.Ticks) < 2 {
		t.Fatal("ticks missing")
	}
	var thin, keep int
	for _, tk := range v.Ticks {
		if tk.Thin {
			thin++
		} else {
			keep++
		}
	}
	if thin == 0 || keep == 0 {
		t.Errorf("a narrow screen needs ticks it can thin and ticks it keeps: thin=%d keep=%d", thin, keep)
	}
}

// Now on the day's low at the left edge ("now 43°" is also the low) takes the low's Below slot: that is the axis row too.
func TestWxStripNowOnLowAtEdgeNotBelow(t *testing.T) {
	h := hrs([3]string{"6a", "clear-day", "43°"}, [3]string{"12p", "clear-day", "60°"}, [3]string{"9p", "clear-day", "45°"})
	for _, m := range buildWxStrip(Section{Hours: h, Now: "6a"}).Marks {
		if m.Now && m.Below {
			t.Errorf("now-on-low at the edge is Below: %+v", m)
		}
	}
}

func markOf(v WxView, text string) (WxMark, bool) {
	for _, m := range v.Marks {
		if m.Text == text {
			return m, true
		}
	}
	return WxMark{}, false
}

// 2026-12-08 at 320px: the low "43°" at 7 AM sat on the "6:00 AM" label. Every Below mark near an edge goes above, not only now.
func TestWxStripLowAtEdgeNotBelow(t *testing.T) {
	h := hrs([3]string{"6a", "clear-day", "44°"}, [3]string{"7a", "clear-day", "43°"}, [3]string{"12p", "clear-day", "60°"}, [3]string{"6p", "clear-day", "50°"})
	m, ok := markOf(buildWxStrip(Section{Hours: h, Now: "6a"}), "43°")
	if !ok || m.Below {
		t.Errorf("low near the left edge is Below (axis row): %+v", m)
	}
}

// 2026-12-07: a 9-10 PM day had no hour labels on the phone (ticks only at hour%3, half thinned).
func TestWxStripShortDayLabelsFirstAndLast(t *testing.T) {
	h := hrs([3]string{"9p", "clear-night", "50°"}, [3]string{"10p", "clear-night", "49°"})
	v := buildWxStrip(Section{Hours: h})
	if len(v.Ticks) != 2 || v.Ticks[0].Label != "9:00 PM" || v.Ticks[1].Label != "10:00 PM" || v.Ticks[0].Thin || v.Ticks[1].Thin {
		t.Errorf("want 9:00 PM and 10:00 PM, unthinned: %+v", v.Ticks)
	}
	// A 3-hour label next to the always-labelled first hour is dropped, not overprinted.
	h = hrs([3]string{"5a", "clear-day", "50°"}, [3]string{"6a", "clear-day", "51°"}, [3]string{"12p", "clear-day", "60°"}, [3]string{"7p", "clear-day", "55°"})
	for _, tk := range buildWxStrip(Section{Hours: h}).Ticks {
		if tk.Label == "6:00 AM" {
			t.Errorf("6 AM label sits beside the 5 AM first label: %+v", tk)
		}
	}
}

// A 6 PM to 2 AM day: the hours after midnight must come after, not at X = -13000.
func TestWxStripPastMidnight(t *testing.T) {
	h := hrs([3]string{"6p", "clear-night", "60°"}, [3]string{"9p", "clear-night", "55°"}, [3]string{"12a", "clear-night", "50°"}, [3]string{"2a", "clear-night", "48°"})
	v := buildWxStrip(Section{Hours: h, Now: "1a"})
	for _, m := range v.Marks {
		if m.X < 0 || m.X > 100 {
			t.Errorf("mark off the plot: %+v", m)
		}
	}
	for _, tk := range v.Ticks {
		if tk.X < 0 || tk.X > 100 {
			t.Errorf("tick off the plot: %+v", tk)
		}
	}
	if !v.HasNow || v.NowX < 70 || v.NowX > 100 {
		t.Errorf("now 1 AM should sit near the end: HasNow=%v NowX=%v", v.HasNow, v.NowX)
	}
	for _, tk := range v.Ticks {
		if tk.Label == "12:00 PM" || tk.Label == "2:00 PM" {
			t.Errorf("past-midnight tick reads PM: %+v", tk)
		}
	}
	if got := clock12(26); got != "2:00 AM" {
		t.Errorf("clock12(26) = %q, want 2:00 AM", got)
	}
}

// Now at the left edge beside the high: "now 69°" and "71°" overprinted. The now label stacks above the high's.
func TestWxStripNowAtEdgeBesideHigh(t *testing.T) {
	h := hrs([3]string{"6a", "clear-day", "69°"}, [3]string{"7a", "clear-day", "71°"}, [3]string{"12p", "clear-day", "60°"}, [3]string{"9p", "clear-day", "50°"})
	m, ok := markOf(buildWxStrip(Section{Hours: h, Now: "6a"}), "now 69°")
	if !ok || m.Side != "u" || m.Below {
		t.Errorf("now beside the high at an edge must stack above it: %+v", m)
	}
}
