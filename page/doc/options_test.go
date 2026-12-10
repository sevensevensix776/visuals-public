package doc

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	render := func(md string, o Options) string {
		t.Helper()
		b, err := Render([]byte(md), o)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	plain := "# T\n\n:::table\na,b\n1,2\n:::\n"
	if render(plain, Options{}) != render(plain, Options{Width: "wide"}) || render(plain, Options{}) != render("---\nwidth: wide\n---\n"+plain, Options{}) {
		t.Fatal("wide is the default: the same bytes")
	}
	// A data doc takes the dashboard grid only when wide.
	if !strings.Contains(render(plain, Options{}), `<div class="md wide">`) {
		t.Fatal("a data doc is wide by default")
	}
	for _, w := range []string{"narrow", "sheet"} {
		opt, fm := render(plain, Options{Width: w}), render("---\nwidth: "+w+"\n---\n"+plain, Options{})
		if opt != fm || !strings.Contains(opt, widthCSS[w]) || !strings.Contains(opt, `<div class="md">`) {
			t.Errorf("%s: option and front matter must give the same narrow page", w)
		}
	}
	if got := render("---\nwidth: sheet\n---\n"+plain, Options{Width: "narrow"}); !strings.Contains(got, widthCSS["narrow"]) || strings.Contains(got, widthCSS["sheet"]) {
		t.Error("Options.Width wins over front matter")
	}
	for _, c := range []struct {
		md string
		o  Options
	}{{plain, Options{Width: "huge"}}, {"---\nwidth: huge\n---\n" + plain, Options{}}} {
		if _, err := Render([]byte(c.md), c.o); err == nil || !strings.Contains(err.Error(), "huge") {
			t.Errorf("unknown width must be refused, got %v", err)
		}
	}
}

func TestPrint(t *testing.T) {
	md := []byte("# T\n\nThe [[job|Runs at 02:00.]] ![a](a.png)\n\n:::more Outer\n:::more Inner\ntext\n:::\n:::\n\n> [!ASK]\n> **What happened**: x 1.\n> **Proposal**: y.\n> **Risk**: z.\n> **Next**: say \"go\".\n> Order: pin o-1\n")
	b, err := Render(md, Options{Print: true})
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	if n := strings.Count(h, "<details open>"); n != 2 || strings.Contains(h, "<details><summary>") {
		t.Errorf("every :::more must be open, %d are", n)
	}
	for _, want := range []string{printCSS, `<html lang="en" data-theme="light">`, "Runs at 02:00."} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %.60q", want)
		}
	}
	for _, bad := range []string{"<script>", `loading="lazy"`} {
		if strings.Contains(h, bad) {
			t.Errorf("a print page must not hold %q", bad)
		}
	}
	// Filtered blocks are drawn by script, so that one stays.
	f, err := Render([]byte("# T\n\n:::metrics query=q\nCalls | sum:Calls\n:::\n"), Options{Print: true})
	if err != nil || !bytes.Contains(f, []byte("<script>"+filtersJS)) {
		t.Errorf("the filter script must stay on a print page: %v", err)
	}
}

// testdata/golden-print/*.md: the full print page, frozen like the other goldens.
func TestGoldenPrint(t *testing.T) {
	docs, err := filepath.Glob(filepath.Join("testdata", "golden-print", "*.md"))
	if err != nil || len(docs) == 0 {
		t.Fatalf("no print goldens: %v", err)
	}
	for _, src := range docs {
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Render(raw, Options{Name: filepath.Base(src), Src: src, Print: true})
		if err != nil {
			t.Fatal(err)
		}
		got = goldenNormalize(t, got)
		gp := strings.TrimSuffix(src, ".md") + ".html"
		if *update {
			if err := os.WriteFile(gp, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(gp)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs from %s (%v); run go test -run TestGolden -update and read the diff", src, gp, err)
		}
	}
}
