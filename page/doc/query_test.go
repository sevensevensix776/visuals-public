package doc

import (
	"path/filepath"
	"strings"
	"testing"
)

const qDoc = "---\nsources: cwlogs\n---\n# T\n\n:::query per-day source=cwlogs\nSELECT substr(timestamp,6,5) AS Day, count(*) AS n\nFROM logs WHERE timestamp >= :today GROUP BY Day\n:::\n\n" +
	":::chart bar query=per-day title=\"MCP requests per day\"\n:::\n"

// A query-backed chart reads query/<name>.json, draws its rows, and shows the SQL and its params under a closed
// "How this was counted"; the :::query block itself draws nothing.
func TestQueryBackedChart(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "query/per-day.json"), `{"source":"cwlogs mirror","as_of":"2026-11-23T18:05:00Z",
	 "query":"SELECT substr(timestamp,6,5) AS Day, count(*) AS n\nFROM logs WHERE timestamp >= :today GROUP BY Day","params":{"today":"2026-11-23","now":"2026-11-23T18:05:00.000Z"},
	 "columns":["Day","n"],"rows":[["11-22",751],["11-23",490]]}`)
	h := mdIn(t, dir, qDoc)
	for _, want := range []string{`<summary>How this was counted</summary>`, `FROM logs WHERE timestamp &gt;= :today GROUP BY Day`, `:today = '2026-11-23'`,
		`Source: cwlogs mirror`, `<td class="num">751</td>`, `id="mcp-requests-per-day"`, `href="#mcp-requests-per-day"`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(h, ":now =") {
		t.Error("a param the SQL does not use must not be listed")
	}
	if strings.Contains(h, "has changed since this ran") {
		t.Error("same SQL (only line breaks differ) must not be flagged as changed")
	}
	if strings.Count(h, "SELECT substr") != 1 {
		t.Error("the :::query block must draw nothing; the SQL shows once, under the chart")
	}
	// The doc's SQL moved on: the numbers stay, labelled as coming from the old SQL.
	h = mdIn(t, dir, strings.Replace(qDoc, "count(*) AS n", "count(*) AS n, 1 AS x", 1))
	if !strings.Contains(h, "has changed since this ran") || !strings.Contains(h, `<td class="num">751</td>`) {
		t.Errorf("want the changed-query note over the old numbers:\n%s", h)
	}
	// Never run: an Unknown with the reason, never an empty chart.
	h = mdIn(t, t.TempDir(), qDoc)
	if !strings.Contains(h, "query per-day has not run yet (page refresh runs it)") || !strings.Contains(h, "dataerr") {
		t.Errorf("want the not-run error:\n%s", h)
	}
}

// Queries finds every block (also inside :::more), and refuses a bad name, a duplicate, no source and no SQL.
func TestQueries(t *testing.T) {
	qs, probs := Queries(qDoc + "\n:::more Detail\n:::query two source=cwlogs\nSELECT 1\n:::\n:::\n")
	if len(probs) != 0 || len(qs) != 2 || qs[0].Name != "per-day" || qs[1].Name != "two" || qs[0].Line != 6 {
		t.Fatalf("got %+v %v", qs, probs)
	}
	bad := ":::query Bad_Name source=cwlogs\nSELECT 1\n:::\n:::query a source=cwlogs\nSELECT 1\n:::\n:::query a source=cwlogs\nSELECT 1\n:::\n" +
		":::query nosrc\nSELECT 1\n:::\n:::query empty source=cwlogs\n:::\n```\n:::query incode source=x\nSELECT 1\n:::\n```\n"
	qs, probs = Queries(bad)
	var msgs []string
	for _, p := range probs {
		msgs = append(msgs, p.Msg)
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{`got "Bad_Name"`, "a is defined twice", "nosrc needs source=", "empty has no SQL"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing problem %q in\n%s", want, all)
		}
	}
	if len(qs) != 1 || qs[0].Name != "a" {
		t.Errorf("want only the first a, got %+v (a block in a code fence is not a query)", qs)
	}
}

// Past 4 series the smallest by total fold into one grey Other: the top 4 keep the four hues, biggest first.
func TestChartOtherFolding(t *testing.T) {
	h := mdIn(t, "", ":::chart line\nx,a,b,c,d,e,f\n1,1,2,3,4,5,6\n2,1,2,3,4,5,6\n:::")
	for _, want := range []string{`<span class="s1"><i></i>f</span>`, `<span class="s4"><i></i>c</span>`,
		`<span class="so"><i></i>Other</span>`, `<span class="ctr so"><i></i>Other<em>3</em></span>`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(h, `class="s5"`) || strings.Contains(h, "dataerr") {
		t.Error("a fifth hue or an error: the rest must fold into Other")
	}
	h = mdIn(t, "", ":::chart bar top=2\nx,a,b,c\n1,1,5,9\n:::")
	if !strings.Contains(h, `<span class="ctr s1"><i></i>c<em>9</em>`) || !strings.Contains(h, `<span class="ctr so"><i></i>Other<em>1</em>`) {
		t.Errorf("top=2: want c, b, then Other = a:\n%s", h)
	}
	h = mdIn(t, "", ":::chart bar\nx,a,b\n1,1,5\n:::")
	if strings.Contains(h, "Other") || !strings.Contains(h, `<span class="ctr s1"><i></i>a<em>1</em>`) {
		t.Error("2 series: no Other, and the column order is kept")
	}
}

// series= pivots long rows into one series per value (repeats sum); sort= and limit= pick the x values.
func TestChartSeriesPivot(t *testing.T) {
	h := mdIn(t, "", ":::chart bar x=Day series=Client y=Calls\nDay,Client,Calls\nMon,web,3\nMon,mcp,5\nTue,web,4\nTue,web,1\n:::")
	for _, want := range []string{`<span class="ctr s1"><i></i>web<em>3</em>`, `<span class="ctr s2"><i></i>mcp<em>5</em>`,
		`aria-label="Tue"`, `<span class="ctr s1"><i></i>web<em>5</em>`, `<span class="ctr s2"><i></i>mcp<em>no data</em>`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	h = mdIn(t, "", ":::chart bar sort=n desc limit=2\nk,n\na,1\nb,9\nc,5\n:::")
	ib, ic := strings.Index(h, `aria-label="b"`), strings.Index(h, `aria-label="c"`)
	if ib < 0 || ic < ib || strings.Contains(h, `aria-label="a"`) {
		t.Errorf("sort=n desc limit=2: want b then c, no a:\n%s", h)
	}
}

// Every chart and table gets a stable anchor from its title, unique in the doc, and a titled one gets the "#" link.
func TestBlockIDs(t *testing.T) {
	h := mdIn(t, "", ":::chart bar title=\"MCP calls / day\"\nd,n\na,1\n:::\n\n:::chart bar title=\"MCP calls / day\"\nd,n\na,1\n:::\n\n"+
		":::table title=\"Top **tools**\"\nt,n\nx,1\n:::\n\n:::chart bar\nd,n\na,1\n:::\n"+
		":::chart bar title=\"MCP requests per day (log mirror, UTC days; it keeps about 8 days)\"\nd,n\na,1\n:::\n")
	for _, want := range []string{`id="mcp-calls-day"`, `id="mcp-calls-day-2"`, `id="mcp-requests-per-day-log-mirror-utc-days-it-keeps-about-8"`, `id="top-tools"`, `href="#top-tools"`, `id="chart"`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
}
