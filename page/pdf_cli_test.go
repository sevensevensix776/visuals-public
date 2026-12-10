package main

import (
	"os"
	"path/filepath"
	"testing"

	"visuals/page/doc/pdf"
)

// --pdf writes the PDF alone: no HTML beside the doc and nothing in Docket. A bad or half-typed flag writes nothing.
func TestMdPDFDoesNotPublish(t *testing.T) {
	dir, served := t.TempDir(), t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	t.Setenv("PAGE_NO_DOCKET", "")
	t.Setenv("PAGE_NO_THUMBS", "1")
	in := filepath.Join(dir, "d.md")
	if err := os.WriteFile(in, []byte("# D\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	only := func(want ...string) {
		t.Helper()
		got, _ := os.ReadDir(dir)
		pub, _ := os.ReadDir(served)
		if len(got) != len(want) || len(pub) != 0 {
			t.Fatalf("want files %v and nothing published; got %v, published %v", want, got, pub)
		}
	}
	out := filepath.Join(dir, "d.pdf")
	for _, bad := range [][]string{
		{in, "--pdf"}, {in, "--pdf", ""}, {"--pdf", "--width", in}, {in, "--width"}, {in, "--pdf", in},
		{in, "--pdf", out, "-o", filepath.Join(dir, "x.html")}, {in, "--pdf", out, "--check"}, {in, "--width", "huge"},
	} {
		if err := cmdMd(bad); err == nil {
			t.Errorf("%q: want an error", bad)
		}
		only("d.md")
	}
	if _, err := os.Stat(pdf.ChromePath); err != nil {
		t.Skip("no Chrome")
	}
	if err := cmdMd([]string{in, "--pdf", out, "--width", "sheet"}); err != nil {
		t.Fatal(err)
	}
	only("d.md", "d.pdf")
}
