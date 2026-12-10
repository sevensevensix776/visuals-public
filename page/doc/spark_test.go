package doc

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// (the morning page's weather mini line).
func TestSparkMarks(t *testing.T) {
	st := Stat{Spark: []int{50, 60, 55}, SparkNow: -1}
	if got := string(sparkHTML(st)); strings.Contains(got, "<text") || !strings.Contains(got, `height="26"`) {
		t.Fatalf("no marks: %s", got)
	}
	st.SparkMarks = []string{"6a", "", "<6p>"}
	got := string(sparkHTML(st))
	for _, want := range []string{`class="spark marked"`, `text-anchor="start">6a</text>`, `text-anchor="end">&lt;6p&gt;</text>`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
}

// 390px phone, 2026-12-08: "6:00 AM" and "12:00 PM" overprinted ("6:00 A12:00 PM") in the 120px spark.
func TestSparkMarksNeverOverlap(t *testing.T) {
	st := Stat{Spark: []int{50, 52, 55, 60, 63, 66, 70, 72, 73, 72, 70, 66, 63}, SparkNow: 4}
	st.SparkMarks = make([]string, len(st.Spark))
	st.SparkMarks[0], st.SparkMarks[6], st.SparkMarks[12] = "6:00 AM", "12:00 PM", "6:00 PM"
	got := string(sparkHTML(st))
	re := regexp.MustCompile(`<text x="([\d.]+)" y="36" text-anchor="(\w+)">([^<]*)</text>`)
	ms := re.FindAllStringSubmatch(got, -1)
	if len(ms) < 2 {
		t.Fatalf("first and last must stay: %s", got)
	}
	if ms[0][3] != "6:00 AM" || ms[len(ms)-1][3] != "6:00 PM" {
		t.Errorf("first and last labels must be kept: %s", got)
	}
	type ext struct{ lo, hi float64 }
	var es []ext
	for _, m := range ms {
		x, _ := strconv.ParseFloat(m[1], 64)
		w := sparkLabelPx(m[3])
		switch m[2] {
		case "start":
			es = append(es, ext{x, x + w})
		case "end":
			es = append(es, ext{x - w, x})
		default:
			es = append(es, ext{x - w/2, x + w/2})
		}
	}
	for i := 1; i < len(es); i++ {
		if es[i].lo < es[i-1].hi+4 {
			t.Errorf("labels %d and %d overlap: %+v", i-1, i, es)
		}
	}
}
