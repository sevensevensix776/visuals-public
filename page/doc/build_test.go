package doc

import (
	"strings"
	"testing"
)

// A built page takes untrusted strings: none of them may become markup, a page block or a script link.
func TestBuildEscapesEverything(t *testing.T) {
	const bad = `<script>x()</script>" onload="y() :::more Z [[a|b]] <!-- live: id -->v<!-- /live --> **c**`
	d, err := Build(Head{Title: bad, Eyebrow: bad, H1: bad, Lede: []Inline{Text(bad), Bold(bad)}},
		Numbers(Number{Value: bad, Label: bad}),
		Titled(bad, Para(bad, Link("javascript:z()", bad), Link(`https://a.test/"x="1`, bad)),
			Accordion(Item{ID: bad, N: 1, Title: bad, Pill: bad, Body: []Block{Bullets(Text(bad))}}),
			Grid([]string{bad}, [][]Inline{{Text(bad)}}), Pairs([][2]string{{bad, bad}})))
	if err != nil {
		t.Fatal(err)
	}
	h, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	out := string(h)
	out = out[strings.Index(out, "</style>"):]
	for _, no := range []string{"<script", `" onload="`, "<!-- live", `href="javascript:`, `/"x="1`, "<b>c</b>", `class="tip`} {
		if strings.Contains(out, no) {
			t.Errorf("found %q", no)
		}
	}
	if n := strings.Count(out, "<details"); n != 1 {
		t.Errorf("%d accordions, want 1", n)
	}
}
