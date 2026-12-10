package doc

// Pages a program builds from data it does not trust (a transcript, a message, a source row): it hands the library
// plain strings, not Markdown. Every string is escaped, no inline mark and no ::: block is read, and a link must pass
// the same URL rule as a Markdown link. The blocks are the ones `page md` and `page render` draw (blocks.go).
// First caller: Cortana's trace "why" page (phase 4 of the one-renderer plan).

import (
	"html"
	"strings"
)

// Block is one block of a built page. Only this package makes them.
type Block = block

// Inline is a run of escaped inline HTML. Make it with Text, Bold, Link or Join.
type Inline struct{ h string }

// Text is s as words.
func Text(s string) Inline { return Inline{html.EscapeString(s)} }

// Bold is s as bold words.
func Bold(s string) Inline { return Inline{"<b>" + html.EscapeString(s) + "</b>"} }

// Link is label linking to url. A url that is not https, http, mailto or relative is shown as words after the label.
func Link(url, label string) Inline {
	if !safeURL(url) {
		return Text(label + " (" + url + ")")
	}
	return Inline{`<a href="` + html.EscapeString(url) + `" rel="noopener noreferrer">` + html.EscapeString(label) + `</a>`}
}

// Join puts runs one after the other.
func Join(parts ...Inline) Inline {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.h)
	}
	return Inline{b.String()}
}

// Para is one paragraph. class is a stylesheet class ("foot"), "" for none.
func Para(class string, parts ...Inline) Block {
	return paraBlock{class: html.EscapeString(class), html: Join(parts...).h}
}

// Titled is a section under an h2 heading.
func Titled(heading string, kids ...Block) Block {
	return sectionBlock{head: html.EscapeString(heading), kids: kids}
}

// Number is one number tile; Hot marks it in the accent colour.
type Number struct {
	Value, Label string
	Hot          bool
}

// Numbers is a row of number tiles.
func Numbers(ns ...Number) Block {
	var t tilesBlock
	for _, n := range ns {
		t.tiles = append(t.tiles, tile{value: n.Value, label: html.EscapeString(n.Label), hot: n.Hot})
	}
	return t
}

// Item is one accordion row. ID is its anchor: page#ID opens on it.
type Item struct {
	ID, Title, Pill string
	N               int
	Open            bool
	Body            []Block
}

// Accordion is one accordion row.
func Accordion(it Item) Block {
	aside := "<span></span>"
	if it.Pill != "" {
		aside = `<span class="pill">` + html.EscapeString(it.Pill) + `</span>`
	}
	return rowBlock{n: it.N, id: it.ID, title: html.EscapeString(it.Title), aside: aside, open: it.Open, body: it.Body}
}

// Grid is a table that scrolls sideways when it is wider than the page.
func Grid(head []string, rows [][]Inline) Block {
	var t tableBlock
	for _, h := range head {
		t.head = append(t.head, html.EscapeString(h))
	}
	for _, r := range rows {
		cells := make([]string, len(r))
		for i, c := range r {
			cells[i] = c.h
		}
		t.rows = append(t.rows, cells)
	}
	return divBlock{class: "scroll", kids: []block{t}}
}

type pairsBlock [][2]string

func (p pairsBlock) write(b *strings.Builder, _ *mdState) {
	b.WriteString("<table><tbody>")
	for _, r := range p {
		b.WriteString("<tr><th>" + html.EscapeString(r[0]) + "</th><td>" + html.EscapeString(r[1]) + "</td></tr>")
	}
	b.WriteString("</tbody></table>\n")
}

// Pairs is a two-column table of names and values, with no header row.
func Pairs(rows [][2]string) Block { return divBlock{class: "scroll", kids: []block{pairsBlock(rows)}} }

// Bullets is a plain list.
func Bullets(items ...Inline) Block {
	l := listBlock{class: "plain"}
	for _, it := range items {
		l.items = append(l.items, listItem{tag: "ul", html: it.h})
	}
	return l
}

// Head is the top of a built page: the browser tab title, the eyebrow, the h1 and the line under it.
type Head struct {
	Title, Eyebrow, H1 string
	Lede               []Inline
}

// Build is a page of built blocks in the 776 look: the shared stylesheet and nothing else (no scripts).
func Build(h Head, blocks ...Block) (*Doc, error) {
	css, err := buildCSS()
	if err != nil {
		return nil, err
	}
	shell := func(body string, _ *mdState) ([]byte, error) {
		e := html.EscapeString
		lede := ""
		if len(h.Lede) > 0 {
			lede = `<p class="lede">` + Join(h.Lede...).h + "</p>\n"
		}
		return []byte(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + e(h.Title) + `</title><style>` + css + `</style></head><body>
<main class="wrap">
<header>
<div class="top"><div class="eyebrow">` + e(h.Eyebrow) + `</div></div>
<h1>` + e(h.H1) + `</h1>
` + lede + `</header>
` + body + `</main></body></html>
`), nil
	}
	return &Doc{blocks: blocks, shell: shell}, nil
}
