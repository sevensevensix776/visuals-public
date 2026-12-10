package doc

// The block tree. Both front ends build it: Markdown (md.go, mdblocks.go) and the JSON spec (fromspec.go). Each block
// has one renderer, here, so `page render` and `page md` draw it the same way. A block holds inline text as finished
// HTML: the front end renders it, because Markdown and spec text fields take different marks (mdInline and inline).

import (
	"html"
	"strconv"
	"strings"
)

// block is one node of a page. st is the render state the whole page shares (ask numbers, anchors, scripts in use).
type block interface {
	write(b *strings.Builder, st *mdState)
}

func writeBlocks(b *strings.Builder, bs []block, st *mdState) {
	for _, x := range bs {
		x.write(b, st)
	}
}

func renderBlocks(bs []block, st *mdState) string {
	var b strings.Builder
	writeBlocks(&b, bs, st)
	return b.String()
}

// rawBlock is HTML one function already built whole.
type rawBlock string

func (r rawBlock) write(b *strings.Builder, _ *mdState) { b.WriteString(string(r) + "\n") }

func classAttr(c string) string {
	if c == "" {
		return ""
	}
	return ` class="` + c + `"`
}

type headingBlock struct {
	level int
	html  string
}

func (h headingBlock) write(b *strings.Builder, _ *mdState) {
	n := string(rune('0' + h.level))
	b.WriteString("<h" + n + ">" + h.html + "</h" + n + ">\n")
}

type paraBlock struct{ class, html string }

func (p paraBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString("<p" + classAttr(p.class) + ">" + p.html + "</p>\n")
}

type codeBlock string

func (c codeBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString("<pre><code>" + html.EscapeString(string(c)) + "</code></pre>\n")
}

type ruleBlock struct{}

func (ruleBlock) write(b *strings.Builder, _ *mdState) { b.WriteString("<hr>\n") }

// jsxBlock is an MDX component or import line, shown as one plain line and never run.
type jsxBlock string

func (j jsxBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString(`<div class="md-jsx">` + html.EscapeString(string(j)) + "</div>\n")
}

type quoteBlock []block

func (q quoteBlock) write(b *strings.Builder, st *mdState) {
	// A quote that holds only alerts (a "> > [!ASK]" or an ASK quoted under a list) would draw the quote bar AND the
	// card's own bar side by side. The card carries its own frame.
	onlyAlerts := len(q) > 0
	for _, c := range q {
		if _, ok := c.(alertBlock); !ok {
			if _, ok := c.(*alertBlock); !ok {
				onlyAlerts = false
				break
			}
		}
	}
	if onlyAlerts {
		writeBlocks(b, q, st)
		return
	}
	b.WriteString("<blockquote>")
	writeBlocks(b, q, st)
	b.WriteString("</blockquote>\n")
}

// alertBlock is a GitHub alert quote. An ASK that has its four labels draws the decision card (mdAsk); any other
// alert draws a callout around its blocks.
type alertBlock struct {
	kind string // ask, risk, done, note
	body []string
	kids []block
}

func (a alertBlock) write(b *strings.Builder, st *mdState) {
	if a.kind == "ask" {
		if h, ok := mdAsk(a.body, st.asks+1, st); ok {
			st.asks++
			b.WriteString(h)
			return
		}
	}
	label := map[string]string{"ask": "Ask", "risk": "Risk", "done": "Done", "note": "Note"}[a.kind]
	b.WriteString(`<div class="callout ` + a.kind + `"><div class="co-h">` + label + `</div>`)
	writeBlocks(b, a.kids, st)
	b.WriteString("</div>\n")
}

// divBlock is a <div> around blocks, with an optional small heading (the fields of a decision row).
type divBlock struct {
	class, heading string
	kids           []block
}

func (d divBlock) write(b *strings.Builder, st *mdState) {
	b.WriteString("<div" + classAttr(d.class) + ">")
	if d.heading != "" {
		b.WriteString("<h4>" + d.heading + "</h4>")
	}
	writeBlocks(b, d.kids, st)
	b.WriteString("</div>")
}

// rowBlock is one accordion row: a :::more block, a spec accordion item or a decision.
type rowBlock struct {
	n           int
	id          string // the anchor, "" for none
	title       string // inside <span class="t">
	aside       string // the third summary cell: a pill, or an empty span
	open        bool
	tags        []string // what filter chips match
	facet       string   // what the second chip group matches
	bodyOnLines bool     // spec rows put the body's fields on their own lines
	body        []block
}

func (r rowBlock) write(b *strings.Builder, st *mdState) {
	b.WriteString("<details")
	if r.id != "" {
		b.WriteString(` id="` + html.EscapeString(r.id) + `"`)
	}
	if r.open || st.print { // on paper every row is open
		b.WriteString(" open")
	}
	if len(r.tags) > 0 { // "|", not a space: a tag may hold spaces ("To try"; Cortana review 2026-11-26)
		b.WriteString(` data-tags="` + html.EscapeString(strings.Join(r.tags, "|")) + `"`)
	}
	if r.facet != "" {
		b.WriteString(` data-facet="` + html.EscapeString(r.facet) + `"`)
	}
	b.WriteString(`><summary><span class="n">` + strconv.Itoa(r.n) + `</span><span class="t">` + r.title + `</span>` + r.aside +
		`<span class="chev">&#9656;</span></summary>` + "\n" + `<div class="body">`)
	if r.bodyOnLines {
		b.WriteString("\n")
	}
	writeBlocks(b, r.body, st)
	b.WriteString("</div></details>\n")
}

// listItem is one list line: its indent in the source, ul or ol, and its text.
type listItem struct {
	indent int
	tag    string
	html   string
}

// listBlock is a bullet or numbered list, nested by indent.
type listBlock struct {
	class string // on the outer list
	items []listItem
}

// flatList is a one-level bullet list of already rendered texts.
func flatList(class string, texts []string, inl func(string) string) listBlock {
	l := listBlock{class: class}
	for _, t := range texts {
		l.items = append(l.items, listItem{tag: "ul", html: inl(t)})
	}
	return l
}

func (l listBlock) write(b *strings.Builder, _ *mdState) {
	if len(l.items) == 0 { // a card with no bullets keeps its empty list
		b.WriteString("<ul" + classAttr(l.class) + "></ul>\n")
		return
	}
	type lvl struct {
		indent int
		tag    string
		openLi bool
	}
	var stack []lvl
	closeTo := func(indent int) {
		for len(stack) > 0 && stack[len(stack)-1].indent > indent {
			top := stack[len(stack)-1]
			if top.openLi {
				b.WriteString("</li>")
			}
			b.WriteString("</" + top.tag + ">")
			stack = stack[:len(stack)-1]
			if len(stack) > 0 {
				stack[len(stack)-1].openLi = true
			}
		}
	}
	class := classAttr(l.class)
	for _, it := range l.items {
		if len(stack) > 0 && it.indent < stack[len(stack)-1].indent {
			closeTo(it.indent)
		}
		switch {
		case len(stack) == 0 || it.indent > stack[len(stack)-1].indent:
			b.WriteString("<" + it.tag + class + "><li>")
			class = ""
			stack = append(stack, lvl{it.indent, it.tag, true})
		default: // same level: next item
			if stack[len(stack)-1].openLi {
				b.WriteString("</li>")
			}
			b.WriteString("<li>")
			stack[len(stack)-1].openLi = true
		}
		b.WriteString(it.html)
	}
	closeTo(-1)
	b.WriteString("\n")
}

// tile is one number tile. Every field but value and hot is finished HTML.
type tile struct {
	value                   string // plain text
	label, icon, spark, tip string
	hot                     bool
}

type tilesBlock struct {
	tiles []tile
	foot  string // the source and as-of line of a data file
}

func (t tilesBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString(`<div class="tiles">`)
	for _, x := range t.tiles {
		cls := "tile"
		if x.hot {
			cls += " hot"
		}
		if x.tip != "" {
			cls += ` tip tip-box" tabindex="0`
		}
		b.WriteString(`<div class="` + cls + `">`)
		if x.icon != "" {
			b.WriteString(`<i class="tileicon">` + x.icon + `</i>`)
		}
		b.WriteString(`<b>` + html.EscapeString(x.value) + `</b><span>` + x.label + `</span>` + x.spark + x.tip + `</div>`)
	}
	b.WriteString("</div>" + t.foot + "\n")
}

// receiptRow is one dotted-leader line: label and note are HTML, value is plain text.
type receiptRow struct {
	label, value, note string
	sum                bool
}

type receiptBlock []receiptRow

func (r receiptBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString(`<div class="rcpt">`)
	for _, x := range r {
		cls := "rl"
		if x.sum {
			cls += " sum"
		}
		b.WriteString(`<div class="` + cls + `"><span>` + x.label)
		if x.note != "" {
			b.WriteString(` <small>` + x.note + `</small>`)
		}
		b.WriteString(`</span><i></i><b>` + html.EscapeString(x.value) + `</b></div>`)
	}
	b.WriteString("</div>\n")
}

// tableBlock is a plain table (the sortable data table is dataTableHTML). tips[i], when set, is row i's popover.
type tableBlock struct {
	head []string
	rows [][]string
	tips []string
}

func (t tableBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString("<table><thead><tr>")
	for _, h := range t.head {
		b.WriteString("<th>" + h + "</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for i, r := range t.rows {
		tip := ""
		if i < len(t.tips) {
			tip = t.tips[i]
		}
		if tip != "" {
			b.WriteString(`<tr class="tip tip-box" tabindex="0">`)
		} else {
			b.WriteString("<tr>")
		}
		for c, cell := range r {
			if c == 0 {
				cell += tip
			}
			b.WriteString("<td>" + cell + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>\n")
}

// failedBlock is a block that could not be drawn: it shows why, and its source, never nothing.
type failedBlock struct{ source, reason string }

func (f failedBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString(`<div class="dt"><div class="dataerr"><b>Unknown.</b> ` + html.EscapeString(f.reason) +
		`</div><pre style="white-space:pre-wrap"><code>` + html.EscapeString(f.source) + "</code></pre></div>\n")
}
