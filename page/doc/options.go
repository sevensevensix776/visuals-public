package doc

// The CSS of the two page options of `page md` (phase 2 of the one-renderer plan): width and print. With neither set,
// nothing here reaches the page.

import (
	"fmt"
	"strings"
)

// docWidth is the width a doc renders in: the caller's Options.Width when set, else front matter
// `width: wide | narrow | sheet`, else wide. An unknown width is refused, never ignored.
func docWidth(opt string, vals map[string]string) (string, error) {
	if opt != "" {
		return opt, nil
	}
	switch w := strings.TrimSpace(vals["width"]); w {
	case "":
		return "wide", nil
	case "wide", "narrow", "sheet":
		return w, nil
	default:
		return "", fmt.Errorf("front matter width %q: use wide, narrow or sheet", w)
	}
}

// widthCSS has no entry for "wide": that is the shared stylesheet as it is. These rules follow the stylesheet's own
// @media print block, so they also hold on paper.
var widthCSS = map[string]string{
	"narrow": `.wrap{max-width:680px}
`,
	"sheet": `@page{size:Letter;margin:0.4in}
.wrap{width:100%;max-width:8.5in;padding:0.4in;background:var(--bg);box-shadow:0 0 0 1px var(--line),0 6px 28px rgba(0,0,0,.18)}
@media print{.wrap{max-width:none;padding:0;box-shadow:none;background:#fff}}
`,
}

// printCSS adds to the shared @media print block. Hover context is printed in brackets after its words. Blocks flow
// (no flex or grid around long content), long accordions and tables may cross a page, and a card, a tile, a chart or
// a table row never does.
const printCSS = `@media print{
.wrap,.md,.md>section{display:block}
.wrap>*+*,.md>*+*,.wide>*+*,.body .wide>*+*{margin-top:10px}
.body{display:block}
.md .ask{margin-bottom:16px}
h1,h2,h3,h4,h5,h6,summary,.co-h,.ctitle{break-after:avoid}
p,li{orphans:3;widows:3}
details{break-inside:auto;-webkit-box-decoration-break:clone;box-decoration-break:clone}
summary{break-inside:avoid;cursor:auto}
.callout,.ask,.ask .r,.tile,.card,.chart,.rcpt,.md img,.md pre,li,tr{break-inside:avoid}
.dt{break-inside:auto}
thead{display:table-header-group}
.md table{display:table;width:100%;overflow:visible}
.md pre{white-space:pre-wrap;overflow:visible}
.md pre code{border:0}
.tiles{flex-wrap:wrap}.tile{flex-basis:120px}
.tip-inline>.tipbody[hidden]{display:inline!important;font-size:.85em;font-weight:400;color:#333}
.tip-inline>.tipbody::before{content:" ("}.tip-inline>.tipbody::after{content:")"}
.tile>.tipbody[hidden]{display:block!important;font-size:7.5pt;color:#333;margin-top:3px}
.ask .reply{display:none}
}
`

// optionCSS is the extra <style> element for the options in use, "" when there is none.
func optionCSS(width string, print bool) string {
	css := ""
	if print {
		css = printCSS
	}
	css += widthCSS[width]
	if css == "" {
		return ""
	}
	return "<style>" + css + "</style>"
}

// printAttr pins the light colours on a print page, so a dark-mode machine does not print a dark one.
func printAttr(print bool) string {
	if print {
		return ` data-theme="light"`
	}
	return ""
}
