package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"visuals/page/doc"
)

// Every page written for reading carries the Docket bar under PAGE_NEXT=1 and none without it. The bar rides in
// lightboxScriptTag, so `page render` and `page today` get it with `page md`; these tests fail if one path stops.
const barMark = `id="dbar-script"`

func barCount(h []byte) int { return strings.Count(string(h), barMark) }

func renderExampleSpec(t *testing.T) []byte {
	t.Helper()
	spec := doc.ExampleSpec()
	out := filepath.Join(t.TempDir(), "o.html")
	in := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(in, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"render", in, "-o", out}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRenderSpecBarOnlyWithNext(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	if n := barCount(renderExampleSpec(t)); n != 1 {
		t.Fatalf("page render with PAGE_NEXT=1: %d bars, want 1", n)
	}
	t.Setenv("PAGE_NEXT", "")
	if n := barCount(renderExampleSpec(t)); n != 0 {
		t.Fatalf("page render without PAGE_NEXT: %d bars, want 0", n)
	}
}

func TestTodayBarOnlyWithNext(t *testing.T) {
	for _, tc := range []struct {
		next string
		want int
	}{{"1", 1}, {"", 0}} {
		t.Setenv("PAGE_NEXT", tc.next)
		d := fixtureServed(t)
		rec := filepath.Join(t.TempDir(), "rec.md")
		os.WriteFile(rec, []byte(fixtureRecord), 0o644)
		if err := cmdToday([]string{rec}); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(d, "today.html"))
		if n := barCount(b); n != tc.want {
			t.Errorf("page today PAGE_NEXT=%q: %d bars, want %d", tc.next, n, tc.want)
		}
		if idx, _ := os.ReadFile(filepath.Join(d, "index.html")); barCount(idx) != 0 {
			t.Errorf("index.html must never carry the bar (PAGE_NEXT=%q)", tc.next)
		}
	}
}

// A PDF is paper: no scripts at all, with or without PAGE_NEXT.
func TestPrintMdNeverGetsBar(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	b, err := doc.Render([]byte("# T\n\nbody\n"), doc.Options{Name: "t", Print: true})
	if err != nil {
		t.Fatal(err)
	}
	if barCount(b) != 0 {
		t.Fatal("print render carries the bar")
	}
}
