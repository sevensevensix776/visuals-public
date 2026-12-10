package doc

// :::query — SQL written in the doc, run by `page refresh` against a named, read-only source (datasette-charts'
// best idea, 2026-11-23: the chart declares its query; the engine runs it).
//
//	---
//	sources: cwlogs
//	---
//	:::query mcp-requests source=cwlogs
//	SELECT substr(timestamp,6,5) AS Day, count(*) AS "MCP requests"
//	FROM logs WHERE service='api' AND timestamp >= date(:today,'-13 days') GROUP BY Day ORDER BY Day
//	:::
//
//	:::chart bar query=mcp-requests title="MCP requests per day" unit=requests
//	:::
//
// The block draws nothing itself. `page refresh` runs it (main package, query.go: the source allowlist, the
// read-only guard, the row cap and the timeout live there, never here) and writes query/<name>.json next to the doc
// in the data-file shape plus "query" (the SQL as written) and "params". A block with query=<name> reads that file
// and shows the SQL under itself in a closed "How this was counted". Rendering never runs a query: Cortana's
// /docs/view and `page md` only read the file the last refresh wrote.

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
)

// Query is one :::query block.
type Query struct {
	Name, Source, SQL string
	Line              int // 1-based line of the ::: opener
}

var queryNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)

// QueryFile is where a query's last result lives, relative to the doc's folder.
func QueryFile(name string) string { return "query/" + name + ".json" }

// Queries returns the doc's :::query blocks (also those inside :::more) and what is wrong with them.
func Queries(text string) ([]Query, []Problem) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var qs []Query
	var probs []Problem
	seen := map[string]bool{}
	inCode := false
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		kind, arg, body, next, ok := mdFence(lines, i)
		if !ok || kind != "query" {
			continue
		}
		bare, kv := blockArgs(arg)
		q := Query{Source: kv["source"], SQL: strings.TrimSpace(strings.Join(body, "\n")), Line: i + 1}
		if len(bare) > 0 {
			q.Name = bare[0]
		}
		switch {
		case !queryNameRe.MatchString(q.Name):
			probs = append(probs, Problem{q.Line, fmt.Sprintf(":::query needs a name of lowercase letters, digits and dashes (got %q)", q.Name)})
		case seen[q.Name]:
			probs = append(probs, Problem{q.Line, fmt.Sprintf(":::query %s is defined twice", q.Name)})
		case q.Source == "":
			probs = append(probs, Problem{q.Line, fmt.Sprintf(":::query %s needs source=<name> (a source from the doc's sources: line)", q.Name)})
		case q.SQL == "":
			probs = append(probs, Problem{q.Line, fmt.Sprintf(":::query %s has no SQL", q.Name)})
		default:
			seen[q.Name] = true
			qs = append(qs, q)
		}
		i = next - 1
	}
	return qs, probs
}

// DocSources is the doc's front matter "sources:" line as a list: the sources its queries may use.
func DocSources(vals map[string]string) []string {
	var out []string
	for _, s := range strings.Split(vals["sources"], ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// howCountedHTML is the closed "How this was counted" under a query-backed block: the SQL that made the numbers,
// the values it ran with, and a note when the doc's SQL has changed since (the numbers are from the SQL shown).
func howCountedHTML(d Dataset) string {
	if d.Query == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<details class="howq"><summary>How this was counted</summary>`)
	if d.QueryChanged {
		b.WriteString(`<div class="howqnote">The doc's query has changed since this ran. These numbers are from the query below; the next <code>page refresh</code> runs the new one.</div>`)
	}
	b.WriteString(`<pre><code>` + html.EscapeString(d.Query) + `</code></pre>`)
	var ks []string
	for k := range d.Params { // only the params this SQL uses
		if regexp.MustCompile(`:` + regexp.QuoteMeta(k) + `\b`).MatchString(d.Query) {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	var ps []string
	for _, k := range ks {
		ps = append(ps, `<code>:`+html.EscapeString(k)+` = '`+html.EscapeString(d.Params[k])+`'</code>`)
	}
	if len(ps) > 0 {
		b.WriteString(`<div class="howqnote">Ran with ` + strings.Join(ps, ", ") + `.</div>`)
	}
	b.WriteString(`</details>`)
	return b.String()
}

// sameSQL compares two queries ignoring whitespace runs, so re-wrapping a line is not a change.
func sameSQL(a, b string) bool {
	return strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ")
}
