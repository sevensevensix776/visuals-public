package pdf

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"visuals/page/doc"
)

func TestChromeMissing(t *testing.T) {
	old := ChromePath
	ChromePath = filepath.Join(t.TempDir(), "no-chrome")
	defer func() { ChromePath = old }()
	_, err := Render(context.Background(), []byte("# T\n"), doc.Options{})
	if err == nil || !strings.Contains(err.Error(), "Google Chrome not found at "+ChromePath) {
		t.Fatalf("want a clear missing-Chrome error, got %v", err)
	}
}

func TestLocalImages(t *testing.T) {
	in := `<img src="img/a%20b.png" alt=""><img src="https://x.test/a.png"><img src="/abs.png"><img src="data:image/png;base64,AA">`
	got := string(localImages([]byte(in), "/docs/d"))
	want := `<img src="file:///docs/d/img/a%20b.png" alt=""><img src="https://x.test/a.png"><img src="/abs.png"><img src="data:image/png;base64,AA">`
	if got != want {
		t.Fatalf("got %s", got)
	}
}

// A real print: a PDF comes back, with the doc's relative image in it. Skipped on a machine without Chrome.
func TestRenderPDF(t *testing.T) {
	if _, err := os.Stat(ChromePath); err != nil {
		t.Skip("no Chrome")
	}
	dir := t.TempDir()
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.png"), img.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	md := []byte("# T\n\n![a](a.png)\n\n:::more Detail\ntext\n:::\n")
	with, err := Render(context.Background(), md, doc.Options{Src: filepath.Join(dir, "t.md")})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(with, []byte("%PDF-")) || !bytes.Contains(with, []byte("/Subtype /Image")) {
		t.Fatalf("want a PDF holding the image, got %d bytes", len(with))
	}
	if _, err := Render(context.Background(), md, doc.Options{Width: "huge"}); err == nil {
		t.Fatal("unknown width must be refused")
	}
}
