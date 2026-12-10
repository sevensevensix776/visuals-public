package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The guard lets a SELECT through, puts in the params as literals, and refuses everything that is not one read.
func TestPrepareSQL(t *testing.T) {
	p := map[string]string{"today": "2026-11-23", "now": "2026-11-23T22:30:00.000Z"}
	got, err := prepareSQL("SELECT count(*) n FROM logs WHERE timestamp >= date(:today,'-6 days') AND msg LIKE '%delete_%; :x' AND \"update\" = 1;", p)
	if err != nil {
		t.Fatal(err)
	}
	if want := "SELECT count(*) n FROM logs WHERE timestamp >= date('2026-11-23','-6 days') AND msg LIKE '%delete_%; :x' AND \"update\" = 1"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if _, err := prepareSQL("WITH a AS (SELECT 1 AS n) SELECT n FROM a", p); err != nil {
		t.Errorf("WITH ... SELECT: %v", err)
	}
	for sql, want := range map[string]string{
		"SELECT 1; DELETE FROM logs":           "one statement only",
		"DELETE FROM logs":                     "DELETE is refused",
		"ATTACH DATABASE 'x' AS y":             "ATTACH is refused",
		"SELECT load_extension('evil')":        "LOAD_EXTENSION is refused",
		"SELECT * FROM pragma_table_info('x')": "",
		"PRAGMA writable_schema=1":             "PRAGMA is refused",
		"SELECT 1 -- ) UNION SELECT 2":         "comments are refused",
		"SELECT 1 /* x */":                     "comments are refused",
		"VALUES (1)":                           "starts with SELECT or WITH",
		"SELECT :tomorrow":                     "unknown param :tomorrow",
		"SELECT 'open":                         "unclosed '",
	} {
		_, err := prepareSQL(sql, p)
		if want == "" {
			if err != nil {
				t.Errorf("%q: want it allowed (a table-valued read), got %v", sql, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: want %q, got %v", sql, want, err)
		}
	}
}

// A JSON line keeps its key order, so the columns are the SELECT's order, not alphabetical.
func TestParseJSONLines(t *testing.T) {
	cols, rows, err := parseJSONLines([]byte("Note: stale\n{\"Day\":\"11-23\",\"MCP requests\":490,\"a\":null}\n{\"Day\":\"11-24\",\"MCP requests\":3,\"a\":\"x\"}\n"))
	if err != nil || strings.Join(cols, "|") != "Day|MCP requests|a" || len(rows) != 2 || string(rows[0][1]) != "490" {
		t.Fatalf("got %v %v %v", cols, rows, err)
	}
	if _, _, err := parseJSONLines([]byte("{\"a\":1}\n{\"b\":2}\n")); err == nil {
		t.Error("rows with different columns must fail")
	}
}

func setupQueryDoc(t *testing.T, bin, srcLine string) (docPath string) {
	t.Helper()
	dir := t.TempDir()
	conf := filepath.Join(dir, "sources.json")
	writeFile(t, conf, `{"sources":{"cwlogs":{"driver":"cwlogs","bin":"`+bin+`","label":"cwlogs mirror","timeout":"10s","max_rows":3}}}`)
	t.Setenv("PAGE_SOURCES", conf)
	docPath = filepath.Join(dir, "live", "u", "index.md")
	writeFile(t, docPath, "---\ntitle: Usage\n"+srcLine+"out: u/index.html\n---\n\n# Usage\n\n:::query per-day source=cwlogs\nSELECT substr(timestamp,6,5) AS Day, count(*) AS n FROM logs WHERE timestamp >= :today GROUP BY Day\n:::\n\n:::chart bar query=per-day title=\"Per day\"\n:::\n")
	return docPath
}

// The cwlogs driver runs the configured program with the wrapped SQL as one argument (no shell), and refresh
// renders the rows with the SQL under the chart. The fake program records its argv and prints two rows.
func TestRefreshRunsQueries(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "cwlogs")
	argv := filepath.Join(filepath.Dir(bin), "argv")
	writeFile(t, bin, "#!/bin/sh\nprintf '%s\\n' \"$@\" > '"+argv+"'\necho 'Note: local mirror is stale' >&2\necho '{\"Day\":\"11-22\",\"n\":751}'\necho '{\"Day\":\"11-23\",\"n\":490}'\n")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	docPath := setupQueryDoc(t, bin, "sources: cwlogs\n")
	served := t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	if err := cmdRefresh([]string{docPath}); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(argv)
	if !strings.HasPrefix(string(a), "query\nSELECT * FROM (\nSELECT substr(timestamp,6,5) AS Day") || !strings.Contains(string(a), "timestamp >= '") || !strings.Contains(string(a), ") LIMIT 4") {
		t.Errorf("argv: want query + the wrapped SQL with :today put in and the cap+1 limit, got\n%s", a)
	}
	var f queryFile
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(docPath), "query", "per-day.json"))
	if err != nil || json.Unmarshal(raw, &f) != nil {
		t.Fatalf("query file: %v", err)
	}
	if f.Source != "cwlogs mirror" || strings.Join(f.Columns, ",") != "Day,n" || len(f.Rows) != 2 || f.Params["today"] == "" || !strings.Contains(f.Query, ":today") {
		t.Errorf("query file wrong: %+v", f)
	}
	if st, _ := os.Stat(filepath.Join(filepath.Dir(docPath), "query", "per-day.json")); st.Mode().Perm() != 0o600 {
		t.Errorf("query file mode %v, want 0600", st.Mode().Perm())
	}
	page, _ := os.ReadFile(filepath.Join(served, "u", "index.html"))
	for _, want := range []string{`<td class="num">751</td>`, "How this was counted", "Source: cwlogs mirror", `id="per-day"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("page missing %q", want)
		}
	}
}

// What refresh refuses: a source the doc does not list, a source not in the allowlist, a missing allowlist, too
// many rows. Each writes its error into the file (the page says Unknown) and fails the run.
func TestQueryRefusals(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "cwlogs")
	writeFile(t, bin, "#!/bin/sh\nfor i in 1 2 3 4; do echo '{\"Day\":\"d'$i'\",\"n\":1}'; done\n")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 23, 22, 30, 0, 0, time.UTC)
	check := func(name, docPath, want string) {
		t.Helper()
		raw, _ := os.ReadFile(docPath)
		_, err := runQueries(docPath, raw, now)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q, got %v", name, want, err)
		}
		b, _ := os.ReadFile(filepath.Join(filepath.Dir(docPath), "query", "per-day.json"))
		var f queryFile
		if json.Unmarshal(b, &f) != nil || !strings.Contains(f.Error, want) || len(f.Rows) != 0 {
			t.Errorf("%s: the file must hold the error and no rows, got %s", name, b)
		}
	}
	check("too many rows", setupQueryDoc(t, bin, "sources: cwlogs\n"), "more than 3 rows")
	check("not on the sources line", setupQueryDoc(t, bin, ""), `source "cwlogs" is not on the doc's sources: line`)
	d := setupQueryDoc(t, bin, "sources: cwlogs\n")
	writeFile(t, os.Getenv("PAGE_SOURCES"), `{"sources":{"other":{"driver":"cwlogs","bin":"`+bin+`"}}}`)
	check("not in the allowlist", d, `source "cwlogs" is not in the allowlist`)
	t.Setenv("PAGE_SOURCES", filepath.Join(t.TempDir(), "none.json"))
	check("no allowlist", d, "query sources:")
	bad := filepath.Join(t.TempDir(), "s.json")
	writeFile(t, bad, `{"sources":{"sh":{"driver":"shell","bin":"/bin/sh"}}}`)
	if _, err := loadSources(bad); err == nil || !strings.Contains(err.Error(), `driver "shell"`) {
		t.Errorf("an unknown driver must be refused, got %v", err)
	}
}

// :today is the Pacific date: 22:30 UTC on Nov 23 is still Nov 23 in Pacific; 07:00 UTC Nov 24 is Nov 23.
func TestQueryParams(t *testing.T) {
	if p := queryParams(time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC)); p["today"] != "2026-11-23" || p["now"] != "2026-11-24T07:00:00.000Z" {
		t.Errorf("got %v", p)
	}
}
