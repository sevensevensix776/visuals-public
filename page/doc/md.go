package doc

// `page md file.md`: renders a Markdown file into a full page in the shared 776 look (same stylesheet as
// `page render`, from buildCSS). Supported: front matter (shown as a small header), headings, paragraphs,
// nested lists, fenced code, tables, blockquotes, rules, and inline bold, italic, code, links and images.
// MDX/JSX tags such as <Figure ... /> and import/export lines are shown as a plain box, never executed.
// Raw HTML is escaped, so a document cannot inject markup.

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	mdHeading  = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	mdRule     = regexp.MustCompile(`^\s*(-\s*){3,}$|^\s*(\*\s*){3,}$|^\s*(_\s*){3,}$`)
	mdListRe   = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)
	mdTableSep = regexp.MustCompile(`^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$`)
	mdJSXStart = regexp.MustCompile(`^\s*</?[A-Z>]`)
	mdImg      = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	mdLink     = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	mdBold     = regexp.MustCompile(`\*\*([^*]+?)\*\*`)
	mdItalic   = regexp.MustCompile(`(^|[^*\w])\*([^*\s][^*]*?)\*`)
	mdCodeSpan = regexp.MustCompile("`([^`]+)`")
)

// safeURL allows https, http, mailto, in-page and relative URLs; javascript: and data: stay text.
func safeURL(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	if i := strings.Index(l, ":"); i >= 0 && !strings.ContainsAny(l[:i], "/?#") {
		return l[:i] == "https" || l[:i] == "http" || l[:i] == "mailto"
	}
	return true
}

func mdInline(s string) string {
	var codes []string
	s = mdCodeSpan.ReplaceAllStringFunc(s, func(m string) string {
		codes = append(codes, "<code>"+html.EscapeString(m[1:len(m)-1])+"</code>")
		return fmt.Sprintf("\x00%d\x00", len(codes)-1)
	})
	var stash []string
	s = mdExtInline(s, codes, &stash)
	s = html.EscapeString(s)
	s = mdImg.ReplaceAllStringFunc(s, func(m string) string {
		g := mdImg.FindStringSubmatch(m)
		if !safeURL(html.UnescapeString(g[2])) {
			return m
		}
		return `<img src="` + g[2] + `" alt="` + g[1] + `" loading="lazy">`
	})
	s = mdLink.ReplaceAllStringFunc(s, func(m string) string {
		g := mdLink.FindStringSubmatch(m)
		if !safeURL(html.UnescapeString(g[2])) {
			return m
		}
		return `<a href="` + g[2] + `" rel="noopener noreferrer">` + g[1] + `</a>`
	})
	s = mdBold.ReplaceAllString(s, "<b>$1</b>")
	s = mdItalic.ReplaceAllString(s, "$1<i>$2</i>")
	s = mdUnstash(s, stash)
	for i, c := range codes {
		s = strings.Replace(s, fmt.Sprintf("\x00%d\x00", i), c, 1)
	}
	return s
}

// splitRow cuts a table row into cells. As on GitHub, `\|` is a literal pipe inside a cell, also in a code span.
func splitRow(l string) []string {
	const lit = "\x01" // stands for an escaped pipe while the row is split
	l = strings.ReplaceAll(strings.TrimSpace(l), `\|`, lit)
	l = strings.TrimPrefix(l, "|")
	l = strings.TrimSuffix(l, "|")
	parts := strings.Split(l, "|")
	for i := range parts {
		parts[i] = strings.ReplaceAll(strings.TrimSpace(parts[i]), lit, "|")
	}
	return parts
}

// jsxEnd reports whether a JSX block that started on lines[i] is complete after line j.
func jsxClosed(block []string) bool {
	t := strings.TrimSpace(strings.Join(block, "\n"))
	m := regexp.MustCompile(`^<([A-Za-z][\w.]*)`).FindStringSubmatch(t)
	if m == nil {
		return strings.HasSuffix(t, ">")
	}
	// Self-closing only when the OPENING tag ends in "/>": a "/>" on an inner <rect .../> is not the end.
	if open := regexp.MustCompile(`(?s)^<[A-Za-z][\w.]*(?:[^>"]|"[^"]*")*>`).FindString(t); strings.HasSuffix(open, "/>") {
		return true
	}
	return strings.Contains(t, "</"+m[1]+">")
}

// jsxSummary shows a component as one line: its name plus its caption or label, not the raw markup inside it.
func jsxSummary(block string) string {
	m := regexp.MustCompile(`^<([A-Z][\w.]*)`).FindStringSubmatch(block)
	if m == nil {
		return block
	}
	for _, attr := range []string{"caption", "label", "alt", "title"} {
		if a := regexp.MustCompile(attr + `="([^"]*)"`).FindStringSubmatch(block); a != nil {
			return m[1] + ": " + a[1]
		}
	}
	return m[1]
}

func indentOf(l string) int {
	n := 0
	for _, c := range l {
		if c == ' ' {
			n++
		} else if c == '\t' {
			n += 4
		} else {
			break
		}
	}
	return n
}

func isBlockStart(l string) bool {
	t := strings.TrimSpace(l)
	return mdHeading.MatchString(t) || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") ||
		strings.HasPrefix(t, ">") || strings.HasPrefix(t, "[!ASK]") || mdFenceName.MatchString(t) || mdRule.MatchString(l) || mdListRe.MatchString(l) || mdJSXStart.MatchString(l)
}

// mdList reads consecutive list lines (nested by indent) starting at lines[i]; returns the list and the next index.
func mdList(lines []string, i int) (listBlock, int) {
	var l listBlock
	for i < len(lines) {
		line := lines[i]
		m := mdListRe.FindStringSubmatch(line)
		if m == nil {
			// a more-indented continuation line belongs to the previous item
			if strings.TrimSpace(line) != "" && indentOf(line) >= 2 && len(l.items) > 0 && !isBlockStart(line) {
				l.items[len(l.items)-1].html += " " + mdInline(strings.TrimSpace(line))
				i++
				continue
			}
			break
		}
		tag := "ul"
		if m[2][0] >= '0' && m[2][0] <= '9' {
			tag = "ol"
		}
		l.items = append(l.items, listItem{indent: indentOf(m[1]), tag: tag, html: mdInline(m[3])})
		i++
	}
	return l, i
}

// frontMatter splits a leading --- block off the text. Values are shown as given; no YAML nesting.
func frontMatter(text string) (keys []string, vals map[string]string, rest string) {
	vals = map[string]string{}
	if !strings.HasPrefix(text, "---\n") {
		return nil, vals, text
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		return nil, vals, text
	}
	block := text[4 : 4+end]
	rest = strings.TrimLeft(text[4+end+4:], "\r\n")
	for _, l := range strings.Split(block, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok || strings.TrimSpace(k) == "" || strings.HasPrefix(l, " ") {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, dup := vals[k]; !dup {
			keys = append(keys, k)
		}
		vals[k] = v
	}
	return keys, vals, rest
}

// mdBody renders the Markdown blocks to html. firstH1 is the text of the first level-1 heading ("" if none).
func mdBody(text string) (out string, firstH1 string) { return mdBodyS(text, &mdState{}) }

// mdBodyS is mdBody with the render state st.
func mdBodyS(text string, st *mdState) (out string, firstH1 string) {
	blocks, h1 := mdParse(text, st)
	return renderBlocks(blocks, st), h1
}

// mdParse turns Markdown into the block tree. It draws nothing: numbers, anchors and data files are settled when the
// tree is rendered. The first call, which sees the whole doc, records its :::query blocks in st.
func mdParse(text string, st *mdState) (out []block, firstH1 string) {
	if st.queries == nil {
		st.queries = map[string]Query{}
		qs, _ := Queries(text)
		for _, q := range qs {
			st.queries[q.Name] = q
		}
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	add := func(b block) { out = append(out, b) }
	more := 0
	for i := 0; i < len(lines); {
		l := lines[i]
		t := strings.TrimSpace(l)
		switch {
		case t == "":
			i++
		case mdFenceOpen.MatchString(t):
			kind, arg, body, next, _ := mdFence(lines, i)
			i = next
			switch kind {
			case "query": // drawn by the blocks that use it (query=), under "How this was counted"
			case "tiles", "filters", "metrics", "chart", "table":
				if _, kv := blockArgs(arg); kind == "tiles" && kv["src"] == "" {
					add(mdTiles(body))
					continue
				}
				add(dataBlock{kind: kind, arg: arg, body: body})
			case "timeline", "hours", "decisions":
				add(parseMdSection(kind, arg, body))
			case "diagram":
				add(diagramBlock{arg: arg, body: body})
			case "compare":
				add(compareBlock{title: arg, body: body})
			case "problems":
				add(problemsBlock{arg: arg, body: body})
			case "tracker":
				add(trackerBlock{title: arg, body: body})
			default:
				more++
				kids, _ := mdParse(strings.Join(body, "\n"), st)
				add(rowBlock{n: more, title: mdInline(arg), aside: "<span></span>", body: []block{divBlock{class: "wide", kids: kids}}})
			}
		case mdFenceName.MatchString(t): // a name mdFenceOpen does not know: say so, and keep the source
			_, next := mdFenceBody(lines, i)
			add(failedBlock{source: strings.Join(lines[i:next], "\n"), reason: "unknown block " + mdFenceName.FindStringSubmatch(t)[1]})
			i = next
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fence := t[:3]
			info := strings.TrimSpace(t[3:])
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				code = append(code, lines[i])
				i++
			}
			i++ // closing fence (or end of file)
			if info == "receipt" {
				add(mdReceipt(code))
				continue
			}
			add(codeBlock(strings.Join(code, "\n")))
		case mdHeading.MatchString(t):
			g := mdHeading.FindStringSubmatch(t)
			n := len(g[1])
			if n == 1 && firstH1 == "" {
				firstH1 = g[2]
			}
			add(headingBlock{level: n, html: mdInline(g[2])})
			i++
		case mdRule.MatchString(l) && !mdListRe.MatchString(l):
			add(ruleBlock{})
			i++
		case mdJSXStart.MatchString(l) || strings.HasPrefix(t, "import ") || strings.HasPrefix(t, "export "):
			src := []string{l}
			i++
			if !strings.HasPrefix(t, "import ") && !strings.HasPrefix(t, "export ") {
				for !jsxClosed(src) && i < len(lines) { // blank lines inside an open tag stay in the block
					src = append(src, lines[i])
					i++
				}
			}
			add(jsxBlock(jsxSummary(strings.TrimSpace(strings.Join(src, "\n")))))
		case strings.HasPrefix(t, "[!ASK]"): // the bare form: [!ASK] ... [/!ASK], labels one per line or all in one paragraph
			ab, next, _ := mdAskInline(lines, i)
			i = next
			if h, ok := mdAlert(append([]string{"[!ASK]"}, ab...), st); ok {
				add(h)
			}
		case strings.HasPrefix(t, ">"):
			var q []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				q = append(q, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			if h, ok := mdAlert(q, st); ok {
				add(h)
				continue
			}
			kids, _ := mdParse(strings.Join(q, "\n"), st)
			add(quoteBlock(kids))
		case strings.Contains(t, "|") && i+1 < len(lines) && mdTableSep.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-"):
			head := splitRow(t)
			i += 2
			tb := tableBlock{}
			chipped := false
			for _, h := range head {
				tb.head = append(tb.head, mdInline(h))
			}
			for i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != "" {
				cells := splitRow(lines[i])
				row := make([]string, len(head))
				for c := range head {
					if c < len(cells) {
						row[c] = mdCellChip(cells[c], mdInline(cells[c]))
						if chipRe.MatchString(strings.TrimSpace(cells[c])) && row[c] != mdInline(cells[c]) {
							chipped = true
						}
					}
				}
				tb.rows = append(tb.rows, row)
				i++
			}
			if chipped {
				add(chipStyleBlock{})
			}
			add(tb)
		case mdListRe.MatchString(l):
			h, n := mdList(lines, i)
			add(h)
			i = n
		default:
			var p []string
			for i < len(lines) && strings.TrimSpace(lines[i]) != "" && (len(p) == 0 || !isBlockStart(lines[i])) {
				p = append(p, strings.TrimSpace(lines[i]))
				i++
			}
			add(paraBlock{html: mdInline(strings.Join(p, " "))})
		}
	}
	return out, firstH1
}

// dataBlock is a block that reads the page state when drawn: data tiles, filters, metrics, a chart or a data table.
type dataBlock struct {
	kind, arg string
	body      []string
}

func (d dataBlock) write(b *strings.Builder, st *mdState) {
	bare, kv := blockArgs(d.arg)
	switch d.kind {
	case "tiles":
		mdTilesData(kv, st).write(b, st)
	case "filters":
		fs, errs := parseFilters(d.body)
		if len(errs) > 0 {
			b.WriteString(specError(strings.Join(errs, "; ")))
			return
		}
		st.bar = true
		for _, f := range fs {
			if f.Kind == "days" && st.daysCol == "" {
				st.daysCol = f.Col
			}
		}
		b.WriteString(filtersBarHTML(fs, kv["note"]))
	case "metrics":
		b.WriteString(metricsHTML(bare, kv, d.body, st))
	case "chart", "table":
		if h, ok := filteredBlockHTML(d.kind, bare, kv, st); ok {
			b.WriteString(wrapCell(st, d.kind, bare, h))
			return
		}
		data := loadData(st, kv, d.body)
		id := blockID(st, kv["title"], d.kind)
		var h string
		if d.kind == "chart" {
			h = chartHTML(bare, kv, data, id)
		} else {
			h = dataTableHTML(bare, kv, data, mdInline, id)
		}
		b.WriteString(wrapCell(st, d.kind, bare, snapTag(st, h)))
	}
}

// skipStripKey hides front-matter keys that repeat what the page already shows: the title when it is the
// H1 (or when no H1 exists, since then it is drawn as the H1), and last_updated when updated is present.
func skipStripKey(k string, vals map[string]string, h1 string) bool {
	switch k {
	case "title":
		return h1 == "" || strings.TrimSpace(vals["title"]) == strings.TrimSpace(h1)
	case "last_updated":
		return vals["updated"] != ""
	}
	return false
}

// RenderMarkdown turns a Markdown document into one self-contained page. name is the fallback title.
func RenderMarkdown(text, name string) ([]byte, error) { return RenderMarkdownFrom(text, name, "") }

// mdH1Re finds the first level-1 heading, so decision buttons can name the doc before the body is rendered.
var mdH1Re = regexp.MustCompile(`(?m)^#\s+(.+?)\s*$`)

// tildePath shows a path under the home dir as ~/..., the form a pasted reply carries.
func tildePath(p string) string {
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+string(os.PathSeparator)) {
		return "~" + p[len(home):]
	}
	return p
}

// RenderMarkdownFrom is RenderMarkdown for a doc read from src: each decision button's copied reply names the
// doc's title and src, so the session reading the paste knows which doc and decision it answers.
func RenderMarkdownFrom(text, name, src string) ([]byte, error) {
	return renderMarkdown(text, Options{Name: name, Src: src})
}

// renderMarkdown is the one Markdown path (Options are checked by Render).
func renderMarkdown(text string, o Options) ([]byte, error) {
	d, err := mdDoc(text, o)
	if err != nil {
		return nil, err
	}
	return d.Render()
}

// mdDoc parses one Markdown doc into a Doc: the block tree and the Markdown page shell.
func mdDoc(text string, o Options) (*Doc, error) {
	name, src, theme := o.Name, o.Src, o.Theme
	dir := o.Dir
	if dir == "" {
		dir = srcDir(src)
	}
	css, err := buildCSS()
	if err != nil {
		return nil, err
	}
	if o.Print {
		css = strings.Replace(css, airCSS, "", 1) // paper never gets the Air spacing pass (it made PDFs run to 5 pages)
	}
	_, vals, rest := frontMatter(text)
	theme, err = docTheme(theme, vals)
	if err != nil {
		return nil, err
	}
	mark, brandCSS, err := themeChrome(theme == "house") // house: personal docs, the family look
	if err != nil {
		return nil, err
	}
	doc := strings.TrimSpace(vals["title"])
	if doc == "" {
		if m := mdH1Re.FindStringSubmatch(rest); m != nil {
			doc = mdPlain(m[1])
		}
	}
	width, err := docWidth(o.Width, vals)
	if err != nil {
		return nil, err
	}
	// A narrow column and a letter sheet never use the dashboard grid.
	st := &mdState{doc: doc, src: tildePath(src), dir: dir, wide: width == "wide" && mdWide(vals, rest), print: o.Print, diagram: o.Diagram}
	blocks, h1 := mdParse(rest, st)
	title := vals["title"]
	if title == "" {
		title = h1
	}
	if title == "" {
		title = name
	}
	shell := func(body string, st *mdState) ([]byte, error) {
		fScript := ""
		if st.filtered {
			fScript = "<script>" + filtersJS + "</script>\n"
		}
		if st.chips {
			fScript += "<script>" + chipsJS + "</script>\n"
		}
		if st.decisions {
			body = mdDecisionsCSS + body
		}
		var b strings.Builder
		b.WriteString(`<!doctype html>
<html lang="en"` + printAttr(o.Print) + `><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
` + pinMeta(vals) + `<style>` + css + `</style><style>` + mdExtCSS + answerCSS + `</style><style>` + brandCSS + `</style>` + optionCSS(width, o.Print) + `</head><body>
<main class="wrap` + wideCls(st) + `"><div class="top"><div class="eyebrow">` + html.EscapeString(name) + `</div>` + string(mark) + `</div>
<div class="md` + wideCls(st) + `">`)
		if h1 == "" && vals["title"] != "" {
			b.WriteString("<h1>" + html.EscapeString(vals["title"]) + "</h1>\n")
		}
		// The header shows what the user needs: status, updated, owner (small). The rest (use_when, area, kind, ...) is for
		// agents and stays in the front matter.
		var fm strings.Builder
		for _, k := range []string{"status", "updated", "owner"} {
			v := strings.TrimSpace(vals[k])
			if k == "updated" && v == "" {
				k, v = "last_updated", strings.TrimSpace(vals["last_updated"]) // older docs carry only this key
			}
			if v == "" {
				continue
			}
			cls := ""
			if k == "owner" {
				cls = ` class="own"`
			}
			fm.WriteString("<span" + cls + "><b>" + html.EscapeString(strings.ReplaceAll(k, "_", " ")) + "</b>" + html.EscapeString(v) + "</span>")
		}
		if fm.Len() > 0 {
			b.WriteString(`<div class="md-fm">` + fm.String() + "</div>\n")
		}
		if o.Print {
			// Paper: no popover, sort, link or lightbox scripts. The filter script stays, because it
			// draws the filtered blocks. Lazy images are made eager so none is blank in a PDF.
			b.WriteString(strings.ReplaceAll(body, ` loading="lazy">`, ">") + "</div></main>\n" + fScript + "</body></html>\n")
			return []byte(b.String()), nil
		}
		if Next() {
			body = MarkSections(body)
		}
		b.WriteString(body + "</div></main>\n<script>" + tipScript() + "</script>\n<script>" + dtScript + linkScript + "</script>\n" + fScript + lightboxScriptTag() + "\n</body></html>\n")
		return []byte(b.String()), nil
	}
	return &Doc{blocks: blocks, state: *st, shell: shell}, nil
}

// mdCodeFenceRe matches a fenced code block, so a :::chart shown as an example does not count as a data block.
var mdCodeFenceRe = regexp.MustCompile("(?s)```.*?```")

// mdDataFenceRe finds a data block (chart, table, query, metrics) at the start of a line.
var mdDataFenceRe = regexp.MustCompile(`(?m)^:::\s*(chart|table|query|metrics)\b`)

// mdWide says whether a doc uses the wide dashboard grid. Front matter "layout" decides when it is set ("wide", or
// anything else such as "reading" for the 920px column). Without it, a doc with a data block is wide: charts and
// tables need the width, and a reading column leaves half the screen empty.
func mdWide(vals map[string]string, body string) bool {
	if l, ok := vals["layout"]; ok && strings.TrimSpace(l) != "" {
		return strings.TrimSpace(l) == "wide"
	}
	return mdDataFenceRe.MatchString(mdCodeFenceRe.ReplaceAllString(body, ""))
}

// pinMeta tells the Docket home page that this doc is a living dashboard: front matter `pin: dashboard`
// (and an optional `blurb:` line) become two meta tags the index scan reads from the page head.
func pinMeta(vals map[string]string) string {
	if strings.TrimSpace(vals["pin"]) != "dashboard" {
		return ""
	}
	s := `<meta name="docket-pin" content="dashboard">` + "\n"
	if b := strings.TrimSpace(vals["blurb"]); b != "" {
		s += `<meta name="docket-blurb" content="` + html.EscapeString(b) + `">` + "\n"
	}
	return s
}

// docTheme is the look a doc renders in: the caller's Options.Theme when set, else front matter `theme: 776 | house`,
// else `brand: family` (the older key, kept as an alias for house), else 776. An unknown theme is refused, never
// ignored (phase 2 of the one-renderer plan).
func docTheme(opt string, vals map[string]string) (string, error) {
	if opt != "" {
		return opt, nil
	}
	switch t := strings.TrimSpace(vals["theme"]); t {
	case "776", "house":
		return t, nil
	case "":
		if strings.TrimSpace(vals["brand"]) == "family" {
			return "house", nil
		}
		return "776", nil
	default:
		return "", fmt.Errorf("front matter theme %q: use 776 or house", t)
	}
}
