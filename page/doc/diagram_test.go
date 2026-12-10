package doc

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40"><rect width="120" height="40" fill="%C%"/></svg>`

// fakeDiagram draws a fixed box, so goldens do not depend on the diagram CLI.
func fakeDiagram(_ context.Context, engine, src string) (DiagramSVG, error) {
	if strings.Contains(src, "broken") {
		return DiagramSVG{}, errors.New("parse error on line 1")
	}
	return DiagramSVG{Light: []byte(strings.Replace(testSVG, "%C%", "#eeeeee", 1)),
		Dark: []byte(strings.Replace(testSVG, "%C%", "#222222", 1))}, nil
}

// A diagram's SVG comes from a program fed by the doc: anything that scripts, loads a file or reaches out is refused,
// and the block then shows the source. The picture itself never reaches the page as live markup.
func TestDiagramRefusesUnsafeSVG(t *testing.T) {
	for _, bad := range []string{
		`<svg><script>x()</script></svg>`,
		`<svg onload="x()"/>`,
		`<svg><image href="data:text/plain;base64,c2VjcmV0"/></svg>`,
		`<svg><a href="javascript:x()"><rect/></a></svg>`,
		`<svg><use href="https://x.test/a.svg#b"/></svg>`,
		`<svg><style>@import "https://x.test/a.css";</style></svg>`,
		`<svg><rect style="fill:url(https://x.test/a)"/></svg>`,
		`<!DOCTYPE svg [<!ENTITY a "b">]><svg/>`,
		`<html/>`,
		``,
	} {
		out, err := Render([]byte("# T\n\n:::diagram d2\na -> b\n:::\n"), Options{Diagram: func(context.Context, string, string) (DiagramSVG, error) {
			return DiagramSVG{Light: []byte(bad), Dark: []byte(bad)}, nil
		}})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "SVG refused") || strings.Contains(string(out), "data:image/svg") || !strings.Contains(string(out), "a -&gt; b") {
			t.Errorf("%q was not refused with its source shown", bad)
		}
	}
	ok := `<svg viewBox="0 0 10 20" width="100%"><style>.a{fill:url(#g);src:url("data:font/woff;base64,AA")}</style><path marker-end="url(#m)"/></svg>`
	got, err := safeSVG([]byte(ok))
	if err != nil || !strings.HasPrefix(string(got), `<svg width="10" height="20" viewBox=`) {
		t.Fatalf("a plain SVG: %q %v", got, err)
	}
}

// With no hook (how Cortana's daemon renders) nothing is asked to run and the source is shown; so is the source of a
// diagram over the size cap or past the count cap, which never reaches the hook.
func TestDiagramRunsNothingItShouldNot(t *testing.T) {
	out, err := Render([]byte("# T\n\n:::diagram d2\na -> b\n:::\n"), Options{})
	if err != nil || !strings.Contains(string(out), "runs no program") || !strings.Contains(string(out), "a -&gt; b") {
		t.Fatalf("no hook: %v", err)
	}
	calls := 0
	count := func(ctx context.Context, e, s string) (DiagramSVG, error) {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("the hook got no deadline")
		}
		return fakeDiagram(ctx, e, s)
	}
	md := "# T\n\n:::diagram d2\n" + strings.Repeat("a", maxDiagramSource+1) + "\n:::\n\n:::diagram rm -rf\nx\n:::\n\n" +
		strings.Repeat(":::diagram d2\na -> b\n:::\n\n", maxDiagrams+2)
	if _, err := Render([]byte(md), Options{Diagram: count}); err != nil || calls != maxDiagrams {
		t.Fatalf("calls %d, want %d (%v)", calls, maxDiagrams, err)
	}
}
