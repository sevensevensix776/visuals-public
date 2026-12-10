package doc

// :::diagram ENGINE [title="..."] holds a diagram's source. The renderer runs nothing by itself: a program that may
// run the diagram CLI passes Options.Diagram (the `page` command passes visuals/page/doc/diagram), and a program
// that must not run code for a doc (Cortana's /docs/view) passes none and shows the source. The SVG is checked and
// shown as an <img> data URI, so nothing in it can script the page, restyle it or fetch anything.
//
//	:::diagram d2 title="Where a doc goes"
//	doc -> page -> Docket
//	:::

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DiagramSVG is one diagram drawn for both colour schemes.
type DiagramSVG struct{ Light, Dark []byte }

// DiagramEngines are the engines the diagram CLI (visuals/diagram-gen) draws.
var DiagramEngines = []string{"d2", "mermaid", "sankey", "quad", "waterfall", "heatmap", "arch"}

const (
	maxDiagramSource = 64 << 10
	maxDiagramSVG    = 4 << 20
	maxDiagrams      = 20 // per doc
	diagramTimeout   = 60 * time.Second
)

type diagramBlock struct {
	arg  string
	body []string
}

func (d diagramBlock) write(b *strings.Builder, st *mdState) {
	src := strings.Join(d.body, "\n")
	fail := func(reason string) {
		failedBlock{source: ":::" + strings.TrimSpace("diagram "+d.arg) + "\n" + src + "\n:::", reason: reason}.write(b, st)
	}
	bare, kv := blockArgs(d.arg)
	for k := range kv {
		if k != "title" {
			fail(fmt.Sprintf("unknown setting %q (title)", k))
			return
		}
	}
	switch {
	case len(bare) != 1 || !slices.Contains(DiagramEngines, bare[0]):
		fail("write :::diagram and one engine: " + strings.Join(DiagramEngines, ", "))
		return
	case strings.TrimSpace(src) == "":
		fail("the diagram has no source")
		return
	case len(src) > maxDiagramSource:
		fail(fmt.Sprintf("the source is %d bytes (limit %d)", len(src), maxDiagramSource))
		return
	case st.diagram == nil:
		fail("this viewer draws no diagrams (it runs no program for a doc); `page md` draws it")
		return
	case st.diagrams >= maxDiagrams:
		fail(fmt.Sprintf("a doc draws at most %d diagrams", maxDiagrams))
		return
	}
	st.diagrams++
	ctx, cancel := context.WithTimeout(context.Background(), diagramTimeout)
	defer cancel()
	svg, err := st.diagram(ctx, bare[0], src+"\n")
	if err != nil {
		fail("diagram not drawn: " + err.Error())
		return
	}
	light, err := safeSVG(svg.Light)
	if err != nil {
		fail("light SVG refused: " + err.Error())
		return
	}
	dark, err := safeSVG(svg.Dark)
	if err != nil {
		fail("dark SVG refused: " + err.Error())
		return
	}
	alt := kv["title"]
	if alt == "" {
		alt = "Diagram (" + bare[0] + ")"
	}
	if st.diagrams == 1 {
		b.WriteString(diagramCSS)
	}
	img := func(cls string, s []byte) {
		b.WriteString(`<img class="` + cls + `" alt="` + html.EscapeString(alt) + `" src="data:image/svg+xml;base64,` + base64.StdEncoding.EncodeToString(s) + `">`)
	}
	b.WriteString(`<figure class="dg">`)
	img("dg-l", light)
	img("dg-d", dark)
	if t := kv["title"]; t != "" {
		b.WriteString("<figcaption>" + mdInline(t) + "</figcaption>")
	}
	b.WriteString("</figure>\n")
}

// diagramCSS goes before the first diagram of a page, so a page with none does not change. The dark picture shows
// on a dark screen only; paper always gets the light one.
const diagramCSS = `<style>.dg{margin:0;min-width:0}.dg figcaption{color:var(--muted);font-size:.9rem;margin-top:6px;text-align:center}
.md .dg img{display:block;margin:0 auto;max-width:100%;max-height:760px;width:auto;height:auto;border:0;border-radius:0;background:none}
.md .dg img.dg-d{display:none}
@media screen and (prefers-color-scheme:dark){:root:not([data-theme="light"]) .md .dg img.dg-l{display:none}:root:not([data-theme="light"]) .md .dg img.dg-d{display:block}}
@media screen{:root[data-theme="dark"] .md .dg img.dg-l{display:none}:root[data-theme="dark"] .md .dg img.dg-d{display:block}}
@media print{.dg{break-inside:avoid}}</style>
`

var (
	svgOutsideURLRe = regexp.MustCompile(`(?i)url\(\s*["']?\s*([^"')\s#d]|d[^a])`)
	svgViewBoxRe    = regexp.MustCompile(`\sviewBox="\s*[-\d.]+[\s,]+[-\d.]+[\s,]+([\d.]+)[\s,]+([\d.]+)\s*"`)
	svgSizeAttrRe   = regexp.MustCompile(`\s(?:width|height)="[^"]*"`)
	svgRootRe       = regexp.MustCompile(`<svg\b[^>]*>`)
)

// safeSVG refuses an SVG that holds a script, an event handler, or a link or style that reaches outside the file,
// and gives its root the size of its viewBox, so a small diagram is not stretched across the page.
func safeSVG(svg []byte) ([]byte, error) {
	if len(svg) == 0 {
		return nil, errors.New("empty")
	}
	if len(svg) > maxDiagramSVG {
		return nil, fmt.Errorf("%d bytes (limit %d)", len(svg), maxDiagramSVG)
	}
	dec := xml.NewDecoder(bytes.NewReader(svg))
	root, style := "", false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("not well-formed XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return nil, errors.New("it has a document type declaration")
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if root == "" {
				root = name
			}
			switch name {
			// image and img too: d2 copies a local file named by `icon:` into the picture it draws.
			case "script", "iframe", "object", "embed", "animate", "set", "image", "img":
				return nil, fmt.Errorf("it has a <%s> element", name)
			}
			style = name == "style"
			for _, a := range t.Attr {
				k, v := strings.ToLower(a.Name.Local), strings.ToLower(strings.TrimSpace(a.Value))
				switch {
				case strings.HasPrefix(k, "on"):
					return nil, fmt.Errorf("it has an event handler (%s)", k)
				case (k == "href" || k == "src") && v != "" && !strings.HasPrefix(v, "#"):
					return nil, errors.New("it links outside the file")
				case svgOutsideURLRe.MatchString(a.Value):
					return nil, errors.New("a style loads from outside the file")
				}
			}
		case xml.EndElement:
			style = false
		case xml.CharData:
			if style && (svgOutsideURLRe.Match(t) || bytes.Contains(bytes.ToLower(t), []byte("@import"))) {
				return nil, errors.New("a style loads from outside the file")
			}
		}
	}
	if root != "svg" {
		return nil, errors.New("it is not an SVG")
	}
	loc := svgRootRe.FindIndex(svg)
	if loc == nil {
		return nil, errors.New("it is not an SVG")
	}
	tag := string(svg[loc[0]:loc[1]])
	m := svgViewBoxRe.FindStringSubmatch(tag)
	if m == nil {
		return svg, nil
	}
	w, werr := strconv.ParseFloat(m[1], 64)
	h, herr := strconv.ParseFloat(m[2], 64)
	if werr != nil || herr != nil {
		return svg, nil
	}
	tag = "<svg" + fmt.Sprintf(` width="%g" height="%g"`, w, h) + svgSizeAttrRe.ReplaceAllString(tag[len("<svg"):], "")
	return slices.Concat(svg[:loc[0]], []byte(tag), svg[loc[1]:]), nil
}
