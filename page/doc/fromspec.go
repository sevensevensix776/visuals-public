package doc

// The spec front end: a JSON spec becomes the block tree (blocks.go), inside the spec page's own shell (render.go).

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
	"strings"
)

// Doc is one parsed page: its blocks, and the shell that goes around them.
type Doc struct {
	blocks []block
	state  mdState // what parsing learned; each Render starts from a copy
	shell  func(body string, st *mdState) ([]byte, error)
}

// Render turns the block tree into one self-contained HTML page.
func (d *Doc) Render() ([]byte, error) {
	st := d.state
	return d.shell(renderBlocks(d.blocks, &st), &st)
}

// FromSpec compiles a JSON spec into the same block tree Markdown uses. It refuses a spec with any problem Check
// finds, so a page is never built with content silently left out.
func FromSpec(spec []byte) (*Doc, error) {
	s, err := ParseSpec(spec)
	if err != nil {
		return nil, err
	}
	return specDoc(s)
}

// RenderSpec turns a spec into one self-contained HTML page (the `page render` path).
func RenderSpec(s *Spec) ([]byte, error) {
	d, err := specDoc(s)
	if err != nil {
		return nil, err
	}
	return d.Render()
}

func specDoc(s *Spec) (*Doc, error) {
	if errs := s.Check(); len(errs) > 0 {
		return nil, fmt.Errorf("spec invalid:\n  %s", strings.Join(errs, "\n  "))
	}
	var blocks []block
	if len(s.Tiles) > 0 {
		var t tilesBlock
		for _, x := range s.Tiles {
			t.tiles = append(t.tiles, tile{value: x.Value, label: template.HTMLEscapeString(x.Label), hot: x.Hot,
				icon: string(iconHTML(x.Icon)), tip: detailHTML(x.Detail)})
		}
		blocks = append(blocks, t)
	}
	for i, sec := range s.Sections {
		head := template.HTMLEscapeString(sec.Heading)
		if s.Brand == "family" {
			head = "<span>" + string(headline(s.Brand, sec.Heading)) + "</span>"
		}
		if sec.Note != "" {
			head += " <small>" + specInliner.rich(sec.Note) + "</small>"
		}
		blocks = append(blocks, sectionBlock{anchor: sec.Anchor, notes: sec.Kind == "notes", head: head,
			kids: sectionBlocks(sec, strconv.Itoa(i), specInliner)})
	}
	return &Doc{blocks: blocks, shell: func(body string, _ *mdState) ([]byte, error) { return specShell(s, body) }}, nil
}

// sectionBlock is one titled part of a spec page.
type sectionBlock struct {
	anchor string // checked: lowercase letters, digits and hyphens
	notes  bool   // ruled lines: hidden on screen
	head   string
	kids   []block
}

func (s sectionBlock) write(b *strings.Builder, st *mdState) {
	b.WriteString("<section")
	if s.anchor != "" {
		b.WriteString(` id="` + s.anchor + `"`)
	}
	if s.notes {
		b.WriteString(` class="notes-sec"`)
	}
	b.WriteString(">\n<h2>" + s.head + "</h2>\n")
	writeBlocks(b, s.kids, st)
	b.WriteString("</section>\n")
}

// themeChrome is the mark and the extra CSS of a look: the one theme switch of both page shells.
func themeChrome(family bool) (template.HTML, string, error) {
	if family {
		mark, err := familySealHTML()
		return mark, familyCSS, err
	}
	mark, err := markHTML()
	return mark, "", err
}

// specShell puts a spec's blocks in the spec page: header, stats, foot and scripts.
func specShell(s *Spec, body string) ([]byte, error) {
	css, err := buildCSS()
	if err != nil {
		return nil, err
	}
	css += answerCSS
	mark, brandCSS, err := themeChrome(s.Brand == "family")
	if err != nil {
		return nil, err
	}
	var printCSS template.CSS
	if s.PrintSize != "" { // validated by Check, so it is safe inside the style block
		// the figure may use the page height minus room for the header and margins
		printCSS = template.CSS("@media print{@page{size:" + s.PrintSize + ";margin:0.45in}.fig img{max-height:calc(" +
			strings.Fields(s.PrintSize)[1] + " - 3.2in)}}")
	}
	printCSS += template.CSS(brandCSS)
	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, pageData{CSS: template.CSS(css), PrintCSS: printCSS, Mark: mark, S: s,
		Body: template.HTML(body), LB: template.HTML(lightboxScriptTag())}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
