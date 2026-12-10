package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMdCommandWritesFile(t *testing.T) {
	t.Setenv("PAGE_NO_DOCKET", "1")
	d := t.TempDir()
	in := filepath.Join(d, "n.md")
	os.WriteFile(in, []byte("# Hi\n\ntext\n"), 0o644)
	if err := cmdMd([]string{in, "-o", filepath.Join(d, "o.html")}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "o.html"))
	if !strings.Contains(string(b), "<h1>Hi</h1>") {
		t.Fatal("heading missing")
	}
}

// A doc with front matter that fails the shape check is refused: no page written, nothing published.
func TestMdRefusesFailingShapedDoc(t *testing.T) {
	t.Setenv("PAGE_NO_DOCKET", "1")
	d := t.TempDir()
	in := filepath.Join(d, "bad.md")
	os.WriteFile(in, []byte("---\ntitle: Bad\n---\n\n# Bad\n\none line\n"), 0o644)
	out := filepath.Join(d, "bad.html")
	err := cmdMd([]string{in, "-o", out})
	if err == nil || !strings.Contains(err.Error(), "not published") {
		t.Fatalf("want refusal, got %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Fatal("page was written despite failing the check")
	}
}
