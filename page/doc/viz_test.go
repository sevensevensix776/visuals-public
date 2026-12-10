package doc

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mdIn(t *testing.T, dir, doc string) string {
	t.Helper()
	out, _ := mdBodyS(doc, &mdState{dir: dir})
	return out
}

// A line chart reads its JSON file, draws one path per series, breaks the line at a null (never a zero),
// and carries the legend, the table view and the as-of line in Pacific time.
func TestChartLineFromJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "data/d.json"), `{"source":"Forge pulse","as_of":"2026-11-23T18:05:00Z",
	 "columns":["Day","MCP","Web"],"rows":[["Mon",6,9],["Tue",7,null],["Wed",5,10],["Thu",8,12]]}`)
	h := mdIn(t, dir, ":::chart line src=data/d.json\n:::")
	if n := strings.Count(h, `<polyline class="s1"`); n != 1 {
		t.Errorf("MCP: want 1 line, got %d", n)
	}
	if n := strings.Count(h, `<polyline class="s2"`); n != 1 { // Mon alone is one point: no line; Wed-Thu is one
		t.Errorf("Web: want 1 line (the gap splits it, the lone point draws none), got %d", n)
	}
	for _, want := range []string{`class="clegend"`, `<summary>Table</summary>`, `<td class="num">12</td>`,
		`Source: Forge pulse`, `Mon Nov 23, 10:05 AM PT`, `class="cend"`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if !strings.Contains(h, `Web<em>no data</em>`) {
		t.Error("the tooltip for the null must say no data, not 0")
	}
}

// Bars start at zero on a round axis: 240 on a 0-250 axis is 96% tall.
func TestChartBarHeights(t *testing.T) {
	h := mdIn(t, "", ":::chart bar\nDay,Calls\nMon,120\nTue,240\n:::")
	if !strings.Contains(h, `height:96.00%`) || !strings.Contains(h, `height:48.00%`) {
		t.Errorf("bar heights wrong:\n%s", h)
	}
	if strings.Contains(h, `clegend`) {
		t.Error("one series needs no legend")
	}
}

// What a chart refuses, it says on the page.
func TestChartRefusals(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		":::chart line y=Nope\nDay,Calls\nMon,1\n:::": "is not in the data",
		":::chart line top=9\nDay,Calls\nMon,1\n:::":  "top=9: want 1 to 4",
		":::chart bar query=nope\n:::":                "no :::query nope in this doc",
		":::chart\nDay,Calls\nMon,1\n:::":             "chart needs a type",
		":::chart bar src=data/missing.json\n:::":     "cannot read data/missing.json: no such file",
		":::chart bar src=../secret.json\n:::":        "leaves the doc",
		":::chart bar src=/etc/hosts\n:::":            "relative to the doc",
	}
	for doc, want := range cases {
		h := mdIn(t, dir, doc)
		if !strings.Contains(h, "dataerr") || !strings.Contains(h, want) {
			t.Errorf("%q: want an error box with %q, got\n%s", doc, want, h)
		}
	}
}

// A data file that reports its own failure shows the reason, never the rows.
func TestDataFileError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "d.json"), `{"source":"cwlogs","error":"mirror did not answer","columns":["a","b"],"rows":[["x",1]]}`)
	h := mdIn(t, dir, ":::table src=d.json\n:::")
	if !strings.Contains(h, "mirror did not answer") || strings.Contains(h, "<table>") {
		t.Errorf("want the error and no table:\n%s", h)
	}
}

// Numbers sort as numbers (412 above 88, which a text sort gets wrong), a list cell is a spark,
// and the filter box shows only past 8 rows unless asked.
func TestDataTable(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "t.json"), `{"columns":["Tool","Calls","Hourly"],"rows":[["a",88,[1,2]],["b",412,[0,3]],["c",9,[]]]}`)
	h := mdIn(t, dir, ":::table src=t.json sort=Calls desc\n:::")
	ib, ia, ic := strings.Index(h, ">b<"), strings.Index(h, ">a<"), strings.Index(h, ">c<")
	if !(ib < ia && ia < ic) {
		t.Errorf("want b(412), a(88), c(9) in that order:\n%s", h)
	}
	if !strings.Contains(h, `aria-sort="descending"`) || !strings.Contains(h, `class="spark sparkbar"`) {
		t.Error("want the sorted head marked and a spark cell")
	}
	if strings.Contains(h, `class="dtf"`) {
		t.Error("3 rows: no filter box")
	}
	if !strings.Contains(mdIn(t, dir, ":::table src=t.json filter\n:::"), `class="dtf"`) {
		t.Error("filter asks for the box")
	}
	var rows strings.Builder
	rows.WriteString("n\n")
	for i := 0; i < 9; i++ {
		rows.WriteString("x\n")
	}
	if !strings.Contains(mdIn(t, "", ":::table\n"+rows.String()+":::"), `class="dtf"`) {
		t.Error("9 rows: want the filter box")
	}
}

// Tiles take a spark from the line or from a data file, and a data-file tile keeps its hover detail.
func TestTilesSpark(t *testing.T) {
	h := mdIn(t, "", ":::tiles\n12 | [[orgs|from the sheet]] | spark=1,3,2 {hot}\n:::")
	if !strings.Contains(h, `class="tile hot"`) || !strings.Contains(h, `<svg class="spark"`) || !strings.Contains(h, `tip-inline`) {
		t.Errorf("tile spark/hover missing:\n%s", h)
	}
	if strings.Contains(h, "spark=") {
		t.Error("the spark= text leaked into the label")
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "k.json"), `{"source":"Pulse","tiles":[{"value":"236","label":"MCP calls","detail":"4 people","spark":[1,2]}]}`)
	h = mdIn(t, dir, ":::tiles src=k.json\n:::")
	for _, want := range []string{"<b>236</b>", "tip tip-box", "4 people", `class="spark"`, "Source: Pulse"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestNiceTicks(t *testing.T) {
	for _, c := range []struct {
		lo, hi float64
		want   string
	}{{0, 240, "[0 50 100 150 200 250]"}, {0, 12, "[0 2 4 6 8 10 12]"}, {0, 0, "[0 0.2 0.4 0.6 0.8 1]"}, {-3, 9, "[-5 0 5 10]"}} {
		got := fmt.Sprint(niceTicks(c.lo, c.hi))
		if got != c.want {
			t.Errorf("niceTicks(%v,%v) = %s, want %s", c.lo, c.hi, got, c.want)
		}
	}
}

// A chart inside a fenced example is text: the check must not ask for its query (the spec's own examples).
func TestCheckSkipsFencedQueryRefs(t *testing.T) {
	doc := []string{"```", ":::chart bar query=nope", ":::", "```"}
	if p := checkQueries(doc, map[string]string{}); len(p) != 0 {
		t.Fatalf("problems: %v", p)
	}
}
