package doc

// Data for the data blocks (:::chart, :::table, :::tiles src=). A block reads its rows from inline CSV (the block
// body) or from a file named by src= next to the doc: .csv (header row first) or .json:
//
//	{"source": "Forge /api/pulse", "as_of": "2026-11-23T10:05:00-08:00",
//	 "columns": ["Day", "MCP calls"], "rows": [["Mon 11-17", 120], ...],
//	 "empty": "No problems in 7 days.", "error": "",
//	 "tiles": [{"value": "236", "label": "MCP calls today", "hot": false, "detail": "...", "spark": [1, 3, 2]}]}
//
// "error" set means the data command could not read its source: the block says so instead of drawing old numbers.
// Each block prints its source and "as of" (the file's as_of, else its modification time). Nothing is fetched
// when the page is opened: the data is read at render time and frozen into the HTML.

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Dataset is one block's rows plus where they came from.
type Dataset struct {
	Columns []string
	Rows    [][]Cell
	Source  string
	AsOf    time.Time
	Err     string
	Empty   string
	Tiles   []dataTile
	// Query is the SQL that made the rows (a :::query result), Params the values it ran with; QueryChanged means
	// the doc now holds different SQL than the run that wrote the file.
	Query        string
	Params       map[string]string
	QueryChanged bool
}

// Cell is one value: its text, and its number when it is one (Num ok), or a sparkline when the value was a list.
type Cell struct {
	Text  string
	Num   float64
	IsNum bool
	Spark []float64
}

type dataTile struct {
	Value  string    `json:"value"`
	Label  string    `json:"label"`
	Hot    bool      `json:"hot"`
	Detail string    `json:"detail"`
	Spark  []float64 `json:"spark"`
}

type dataFile struct {
	Source  string              `json:"source"`
	AsOf    string              `json:"as_of"`
	Columns []string            `json:"columns"`
	Rows    [][]json.RawMessage `json:"rows"`
	Empty   string              `json:"empty"`
	Error   string              `json:"error"`
	Tiles   []dataTile          `json:"tiles"`
	Query   string              `json:"query"`
	Params  map[string]string   `json:"params"`
}

// blockArgs splits a block's argument line: bare words (line, bar, filter) and key=value or key="two words".
func blockArgs(s string) (bare []string, kv map[string]string) {
	kv = map[string]string{}
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		end := strings.IndexAny(s, " \t")
		if eq := strings.IndexByte(s, '='); eq > 0 && (end < 0 || eq < end) {
			k := s[:eq]
			rest := s[eq+1:]
			var v string
			if strings.HasPrefix(rest, `"`) {
				if j := strings.IndexByte(rest[1:], '"'); j >= 0 {
					v, s = rest[1:1+j], rest[2+j:]
				} else {
					v, s = rest[1:], ""
				}
			} else if j := strings.IndexAny(rest, " \t"); j >= 0 {
				v, s = rest[:j], rest[j:]
			} else {
				v, s = rest, ""
			}
			kv[k] = v
			continue
		}
		if end < 0 {
			bare, s = append(bare, s), ""
		} else {
			bare, s = append(bare, s[:end]), s[end:]
		}
	}
	return bare, kv
}

// dataPath resolves src against the doc's folder. Only a relative path that stays inside that folder is allowed,
// so a doc cannot read ~/.ssh into a page.
func dataPath(dir, src string) (string, error) {
	if filepath.IsAbs(src) || strings.Contains(src, "://") {
		return "", fmt.Errorf("src %q must be a path relative to the doc", src)
	}
	c := filepath.Clean(src)
	if c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("src %q leaves the doc's folder", src)
	}
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, c), nil
}

// loadData reads a block's data: query= (the file page refresh wrote for that :::query), src= (json or csv), or
// the body as inline CSV.
func loadData(st *mdState, kv map[string]string, body []string) Dataset {
	dir := st.dir
	if name := kv["query"]; name != "" {
		q, ok := st.queries[name]
		if !ok {
			return Dataset{Err: "no :::query " + name + " in this doc"}
		}
		kv = map[string]string{"src": QueryFile(name), "source": kv["source"]}
		d := loadData(&mdState{dir: dir}, kv, nil)
		if d.Err != "" && strings.HasSuffix(d.Err, "no such file") {
			d.Err = "query " + name + " has not run yet (page refresh runs it)"
		}
		if d.Query == "" {
			d.Query = q.SQL
		} else if !sameSQL(d.Query, q.SQL) {
			d.QueryChanged = true
		}
		return d
	}
	var d Dataset
	if src := kv["src"]; src != "" {
		p, err := dataPath(dir, src)
		if err != nil {
			return Dataset{Err: err.Error()}
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return Dataset{Err: "cannot read " + src + ": " + errText(err)}
		}
		if st, err := os.Stat(p); err == nil {
			d.AsOf = st.ModTime()
		}
		if strings.EqualFold(filepath.Ext(p), ".json") {
			d2, err := parseDataJSON(raw)
			if err != nil {
				return Dataset{Err: src + ": " + err.Error()}
			}
			if d2.AsOf.IsZero() {
				d2.AsOf = d.AsOf
			}
			d = d2
		} else {
			cols, rows, err := parseCSV(string(raw))
			if err != nil {
				return Dataset{Err: src + ": " + err.Error()}
			}
			d.Columns, d.Rows = cols, rows
		}
	} else {
		cols, rows, err := parseCSV(strings.Join(body, "\n"))
		if err != nil {
			return Dataset{Err: "inline CSV: " + err.Error()}
		}
		d.Columns, d.Rows = cols, rows
	}
	if s := kv["source"]; s != "" {
		d.Source = s
	}
	return d
}

func errText(err error) string {
	if os.IsNotExist(err) {
		return "no such file"
	}
	return err.Error()
}

func parseDataJSON(raw []byte) (Dataset, error) {
	var f dataFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return Dataset{}, err
	}
	d := Dataset{Columns: f.Columns, Source: f.Source, Err: f.Error, Empty: f.Empty, Tiles: f.Tiles, Query: f.Query, Params: f.Params}
	if f.AsOf != "" {
		t, err := time.Parse(time.RFC3339, f.AsOf)
		if err != nil {
			return Dataset{}, fmt.Errorf("as_of %q is not RFC 3339", f.AsOf)
		}
		d.AsOf = t
	}
	for i, r := range f.Rows {
		var row []Cell
		for j, v := range r {
			c, err := jsonCell(v)
			if err != nil {
				return Dataset{}, fmt.Errorf("rows[%d][%d]: %v", i, j, err)
			}
			row = append(row, c)
		}
		d.Rows = append(d.Rows, row)
	}
	return d, nil
}

func jsonCell(v json.RawMessage) (Cell, error) {
	t := bytes.TrimSpace(v)
	switch {
	case len(t) == 0 || string(t) == "null":
		return Cell{}, nil
	case t[0] == '"':
		var s string
		if err := json.Unmarshal(t, &s); err != nil {
			return Cell{}, err
		}
		return textCell(s), nil
	case t[0] == '[':
		var f []float64
		if err := json.Unmarshal(t, &f); err != nil {
			return Cell{}, fmt.Errorf("a list cell must hold numbers (a sparkline)")
		}
		return Cell{Spark: f}, nil
	default:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			return Cell{}, fmt.Errorf("%s is not a string, number or list", t)
		}
		return Cell{Text: fmtNum(f), Num: f, IsNum: true}, nil
	}
}

// textCell reads a CSV or string cell: a number ("1,204", "12%", "$40") sorts and plots as one; "spark:1,3,2" is a
// sparkline.
func textCell(s string) Cell {
	s = strings.TrimSpace(s)
	if rest, ok := strings.CutPrefix(s, "spark:"); ok {
		return Cell{Spark: parseNums(rest)}
	}
	c := Cell{Text: s}
	n := strings.NewReplacer(",", "", "$", "", "%", "", " ", "").Replace(s)
	if f, err := strconv.ParseFloat(n, 64); err == nil && n != "" {
		c.Num, c.IsNum = f, true
	}
	return c
}

func parseNums(s string) []float64 {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		if f, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil {
			out = append(out, f)
		}
	}
	return out
}

func parseCSV(s string) ([]string, [][]Cell, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil, fmt.Errorf("no rows")
	}
	r := csv.NewReader(strings.NewReader(s))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	recs, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	cols := recs[0]
	var rows [][]Cell
	for _, rec := range recs[1:] {
		var row []Cell
		for _, v := range rec {
			row = append(row, textCell(v))
		}
		rows = append(rows, row)
	}
	return cols, rows, nil
}

// fmtNum prints a number for people: thousands commas, no trailing .0.
func fmtNum(f float64) string {
	if f == float64(int64(f)) && f < 1e15 && f > -1e15 {
		n := int64(f)
		neg := n < 0
		if neg {
			n = -n
		}
		s := strconv.FormatInt(n, 10)
		for i := len(s) - 3; i > 0; i -= 3 {
			s = s[:i] + "," + s[i:]
		}
		if neg {
			s = "-" + s
		}
		return s
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// asOfHTML is the line under every data block: its source and how fresh it is, or the error.
func asOfHTML(d Dataset) string {
	var parts []string
	if d.Source != "" {
		parts = append(parts, "Source: "+html.EscapeString(d.Source))
	}
	if !d.AsOf.IsZero() {
		t := d.AsOf.In(pacificLoc())
		parts = append(parts, `as of <time datetime="`+t.Format(time.RFC3339)+`">`+t.Format("Mon Jan 2, 3:04 PM")+" PT"+`</time>`)
	}
	if len(parts) == 0 {
		return howCountedHTML(d)
	}
	return `<div class="asof">` + strings.Join(parts, " · ") + `</div>` + howCountedHTML(d)
}

// errHTML is what a block shows when its data could not be read: the reason, never old numbers.
func errHTML(d Dataset) string {
	return `<div class="dataerr"><b>Unknown.</b> ` + html.EscapeString(d.Err) + `</div>` + asOfHTML(d)
}

// pacificLoc is the zone every as-of line is shown in.
func pacificLoc() *time.Location {
	if l, err := time.LoadLocation("America/Los_Angeles"); err == nil {
		return l
	}
	return time.Local
}
