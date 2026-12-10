package main

// Runs a doc's :::query blocks (doc/query.go) for `page refresh` and `page query`.
//
// Safety, each from the brief:
//   - Sources are an allowlist in a config file on this Mac (sources.json), never in the doc. A doc can only name a
//     source; the program, its arguments and its limits come from the config. The SQL goes to the program as one
//     argument, never through a shell.
//   - The doc's front matter "sources:" line must list every source its queries use.
//   - Read-only: one SELECT (or WITH ... SELECT) statement, no ";", no comments, no ATTACH/PRAGMA/load_extension
//     or write keywords outside string literals; and the runner wraps it as SELECT * FROM (<sql>) LIMIT <cap+1>,
//     which SQLite cannot parse around anything but a query.
//   - A row cap (default and most 5,000, like datasette-charts): more rows is an error, never a silent cut.
//   - A timeout per query (default 60s, most 5m).
//
// Each result goes to query/<name>.json next to the doc (data-file shape plus "query" and "params"), mode 0600, so
// a failed query shows "Unknown" and its reason on the page, never old numbers as new.
//
// Params: :today (the Pacific date, YYYY-MM-DD) and :now (UTC, 2006-01-02T15:04:05.000Z, the cwlogs timestamp
// shape) are put in as quoted literals; any other :name is an error.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"visuals/page/doc"
)

const (
	maxQueryRows   = 5000
	defaultQueryTO = 60 * time.Second
	maxQueryTO     = 5 * time.Minute
)

// source is one allowlisted query source from sources.json.
type source struct {
	Driver  string `json:"driver"`   // "cwlogs": runs `<bin> query <sql>`, reads one JSON object per line
	Bin     string `json:"bin"`      // the program; ~ is the home dir
	Label   string `json:"label"`    // shown as "Source: ..." under each block
	Timeout string `json:"timeout"`  // Go duration, default 60s
	MaxRows int    `json:"max_rows"` // default and most 5000
	to      time.Duration
}

// sourcesPath is the allowlist: PAGE_SOURCES, else ~/Library/Application Support/page/sources.json.
func sourcesPath() string {
	if p := os.Getenv("PAGE_SOURCES"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "page", "sources.json")
}

func loadSources(path string) (map[string]source, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("query sources: %w (the allowlist; see README, Query blocks)", err)
	}
	var f struct {
		Sources map[string]source `json:"sources"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for name, s := range f.Sources {
		if s.Driver != "cwlogs" {
			return nil, fmt.Errorf("%s: source %s: driver %q is not one this tool knows (cwlogs)", path, name, s.Driver)
		}
		s.Bin = expandHome(s.Bin)
		if !filepath.IsAbs(s.Bin) {
			return nil, fmt.Errorf("%s: source %s: bin %q must be an absolute path", path, name, s.Bin)
		}
		s.to = defaultQueryTO
		if s.Timeout != "" {
			if s.to, err = time.ParseDuration(s.Timeout); err != nil || s.to <= 0 || s.to > maxQueryTO {
				return nil, fmt.Errorf("%s: source %s: timeout %q is not a duration up to %s", path, name, s.Timeout, maxQueryTO)
			}
		}
		if s.MaxRows <= 0 || s.MaxRows > maxQueryRows {
			s.MaxRows = maxQueryRows
		}
		if s.Label == "" {
			s.Label = name
		}
		f.Sources[name] = s
	}
	return f.Sources, nil
}

var (
	sqlWordRe  = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	sqlDenied  = map[string]bool{"attach": true, "detach": true, "pragma": true, "load_extension": true, "insert": true, "update": true, "delete": true, "drop": true, "create": true, "alter": true, "vacuum": true, "reindex": true}
	paramRe    = regexp.MustCompile(`^:([A-Za-z_][A-Za-z0-9_]*)`)
	errNoQuery = errors.New("no :::query blocks")
)

// prepareSQL checks one query is a single read-only SELECT and puts in the params. It walks the text once, skipping
// string literals ('...'), quoted names ("...", `...`, [...]); everything it rejects is outside them.
func prepareSQL(sql string, params map[string]string) (string, error) {
	s := strings.TrimSpace(sql)
	s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
	var out strings.Builder
	first := ""
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\'' || c == '"' || c == '`' || c == '[':
			end := map[byte]byte{'\'': '\'', '"': '"', '`': '`', '[': ']'}[c]
			j := i + 1
			for ; j < len(s); j++ {
				if s[j] == end {
					if end != ']' && j+1 < len(s) && s[j+1] == end { // '' inside a literal
						j++
						continue
					}
					break
				}
			}
			if j >= len(s) {
				return "", fmt.Errorf("unclosed %c in the SQL", c)
			}
			out.WriteString(s[i : j+1])
			i = j + 1
		case c == ';':
			return "", fmt.Errorf("one statement only: a ; inside the query is refused")
		case c == '-' && i+1 < len(s) && s[i+1] == '-', c == '/' && i+1 < len(s) && s[i+1] == '*':
			return "", fmt.Errorf("comments are refused in a query (they can hide where it ends)")
		case c == ':':
			m := paramRe.FindStringSubmatch(s[i:])
			if m == nil {
				out.WriteByte(c)
				i++
				continue
			}
			v, ok := params[m[1]]
			if !ok {
				return "", fmt.Errorf("unknown param :%s (known: :today, :now)", m[1])
			}
			out.WriteString("'" + strings.ReplaceAll(v, "'", "''") + "'")
			i += len(m[0])
		case c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z':
			w := sqlWordRe.FindString(s[i:])
			lw := strings.ToLower(w)
			if first == "" {
				first = lw
			}
			if sqlDenied[lw] {
				return "", fmt.Errorf("%s is refused: a query only reads", strings.ToUpper(w))
			}
			out.WriteString(w)
			i += len(w)
		default:
			out.WriteByte(c)
			i++
		}
	}
	if first != "select" && first != "with" {
		return "", fmt.Errorf("a query starts with SELECT or WITH")
	}
	return out.String(), nil
}

// queryParams are the values a query may use, from one clock.
func queryParams(now time.Time) map[string]string {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		loc = time.Local
	}
	return map[string]string{
		"today": now.In(loc).Format("2006-01-02"),
		"now":   now.UTC().Format("2006-01-02T15:04:05.000Z"),
	}
}

// runDriver runs one prepared query against its source: columns in the order the source gave them, and rows.
var runDriver = func(ctx context.Context, s source, sql string) ([]string, [][]json.RawMessage, error) {
	cmd := exec.CommandContext(ctx, s.Bin, "query", sql)
	home, _ := os.UserHomeDir()
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(home, ".local", "bin")+":/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:"+os.Getenv("PATH"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, nil, fmt.Errorf("timed out after %s", s.to)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String() + "\n" + stdout.String())
		if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
			msg = msg[i+1:]
		}
		return nil, nil, fmt.Errorf("%s query: %v: %s", filepath.Base(s.Bin), err, msg)
	}
	return parseJSONLines(stdout.Bytes())
}

// parseJSONLines reads one JSON object per line, keeping the key order (the column order of the SELECT).
func parseJSONLines(b []byte) ([]string, [][]json.RawMessage, error) {
	var cols []string
	var rows [][]json.RawMessage
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(line))
		if _, err := dec.Token(); err != nil {
			return nil, nil, err
		}
		var keys []string
		var row []json.RawMessage
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, nil, err
			}
			var v json.RawMessage
			if err := dec.Decode(&v); err != nil {
				return nil, nil, err
			}
			keys = append(keys, fmt.Sprint(k))
			row = append(row, v)
		}
		if cols == nil {
			cols = keys
		} else if strings.Join(keys, "\x00") != strings.Join(cols, "\x00") {
			return nil, nil, fmt.Errorf("rows came back with different columns (%s, then %s)", strings.Join(cols, ", "), strings.Join(keys, ", "))
		}
		rows = append(rows, row)
	}
	return cols, rows, sc.Err()
}

// queryFile is what one run writes: the data-file shape the blocks read (doc/vizdata.go) plus the SQL.
type queryFile struct {
	Source  string              `json:"source"`
	AsOf    string              `json:"as_of"`
	Query   string              `json:"query"`
	Params  map[string]string   `json:"params,omitempty"`
	Columns []string            `json:"columns,omitempty"`
	Rows    [][]json.RawMessage `json:"rows,omitempty"`
	Error   string              `json:"error,omitempty"`
}

// queryResult is one line of the summary `page query` prints.
type queryResult struct {
	name string
	rows int
	took time.Duration
	err  error
}

// runQueries runs every :::query in the doc and writes each result next to it. It returns a summary per query and
// one error naming every query that failed (each also wrote its error into its file).
func runQueries(docPath string, raw []byte, now time.Time) ([]queryResult, error) {
	text := string(raw)
	qs, probs := doc.Queries(text)
	if len(qs) == 0 && len(probs) == 0 {
		return nil, errNoQuery
	}
	var fails []string
	for _, p := range probs {
		fails = append(fails, p.String())
	}
	_, vals, _ := doc.FrontMatter(text)
	listed := map[string]bool{}
	for _, s := range doc.DocSources(vals) {
		listed[s] = true
	}
	srcs, srcErr := loadSources(sourcesPath())
	params := queryParams(now)
	dir := filepath.Join(filepath.Dir(docPath), "query")
	var out []queryResult
	for _, q := range qs {
		start := time.Now()
		f := queryFile{Source: q.Source, AsOf: now.Format(time.RFC3339), Query: q.SQL, Params: params}
		err := func() error {
			if !listed[q.Source] {
				return fmt.Errorf("source %q is not on the doc's sources: line", q.Source)
			}
			if srcErr != nil {
				return srcErr
			}
			s, ok := srcs[q.Source]
			if !ok {
				return fmt.Errorf("source %q is not in the allowlist %s", q.Source, sourcesPath())
			}
			f.Source = s.Label
			sql, err := prepareSQL(q.SQL, params)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), s.to)
			defer cancel()
			cols, rows, err := runDriver(ctx, s, fmt.Sprintf("SELECT * FROM (\n%s\n) LIMIT %d", sql, s.MaxRows+1))
			if err != nil {
				return err
			}
			if len(rows) > s.MaxRows {
				return fmt.Errorf("more than %d rows: group or limit the query", s.MaxRows)
			}
			f.Columns, f.Rows = cols, rows
			return nil
		}()
		if err != nil {
			f.Error = err.Error()
			f.Columns, f.Rows = nil, nil
			fails = append(fails, fmt.Sprintf("query %s: %v", q.Name, err))
		}
		if werr := writeQueryFile(filepath.Join(dir, q.Name+".json"), f); werr != nil {
			fails = append(fails, fmt.Sprintf("query %s: %v", q.Name, werr))
		}
		out = append(out, queryResult{q.Name, len(f.Rows), time.Since(start), err})
	}
	if len(fails) > 0 {
		return out, fmt.Errorf("%s: %s", docPath, strings.Join(fails, "; "))
	}
	return out, nil
}

func writeQueryFile(path string, f queryFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	side := path + ".new"
	if err := os.WriteFile(side, b, 0o600); err != nil {
		return err
	}
	return os.Rename(side, path)
}

// cmdQuery: `page query DOC.md` runs the doc's queries and prints one line each, without rendering (for an agent
// writing a query: run it, read the file, then render).
func cmdQuery(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: page query DOC.md")
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	res, err := runQueries(args[0], raw, time.Now())
	for _, r := range res {
		state := fmt.Sprintf("%d rows", r.rows)
		if r.err != nil {
			state = "Unknown: " + r.err.Error()
		}
		fmt.Printf("%s: %s (%.1fs) -> %s\n", r.name, state, r.took.Seconds(), filepath.Join(filepath.Dir(args[0]), doc.QueryFile(r.name)))
	}
	return err
}
