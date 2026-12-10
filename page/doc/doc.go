// Package doc is the page renderer as a library: Markdown (or a JSON spec) in, one self-contained HTML page out,
// in the 776 look or the family look. The `page` CLI is a thin wrapper over it, and programs that show docs
// (a docs viewer, say) call it in process instead of starting the binary. Both inputs build one block tree
// (blocks.go) with one renderer per block.
package doc

import (
	"context"
	"fmt"
	"time"
)

// Options says how to render one doc. The zero value renders exactly what `page md` prints.
type Options struct {
	Name  string    // the eyebrow line and the fallback title (the CLI passes the file's base name)
	Src   string    // where the doc was read from: decision buttons' copied reply names it
	Dir   string    // where src= data files resolve; "" = the folder of Src
	Theme string    // "" = from front matter (brand: family = house), "776" = the work look, "house" = the family look
	Width string    // "" = from front matter (width:), else wide; "wide" | "narrow" (reading column) | "sheet" (letter paper)
	Print bool      // for paper: hover context printed inline, every :::more open, no popover scripts or reply buttons
	Now   time.Time // the clock the answer token's expiry counts from; zero = time.Now()
	// Diagram draws a :::diagram block (package doc/diagram runs the diagram CLI). nil = nothing is run and the block
	// shows its source: a program that must not run code for a doc passes none.
	Diagram func(ctx context.Context, engine, src string) (DiagramSVG, error)
}

// Render turns one Markdown doc into one self-contained HTML page.
func Render(md []byte, o Options) ([]byte, error) {
	switch o.Theme {
	case "", "776", "house":
	default:
		return nil, fmt.Errorf("unknown theme %q (776 or house)", o.Theme)
	}
	switch o.Width {
	case "", "wide", "narrow", "sheet":
	default:
		return nil, fmt.Errorf("unknown width %q (wide, narrow or sheet)", o.Width)
	}
	return renderMarkdown(string(md), o)
}

// CSS is the full stylesheet of the 776 look (tokens, light and dark, classes, fonts as data URIs): `page css`.
func CSS() (string, error) { return buildCSS() }

// ExampleSpec is a full example spec with every kind: `page example`.
func ExampleSpec() []byte { return append([]byte(nil), exampleJSON...) }

// FrontMatter splits a doc into its front matter keys (in order), their values, and the rest of the text.
func FrontMatter(text string) (keys []string, vals map[string]string, rest string) {
	return frontMatter(text)
}

// Mark is the 776 mark as inline SVG HTML, for pages the CLI builds around rendered docs.
func Mark() (string, error) {
	m, err := markHTML()
	return string(m), err
}
