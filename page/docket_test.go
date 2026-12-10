package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishToDocketInlinesImagesAndNames(t *testing.T) {
	served := t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "prds"), 0o755)
	os.MkdirAll(filepath.Join(src, "img"), 0o755)
	os.WriteFile(filepath.Join(src, "img", "a.png"), []byte("\x89PNG\r\n"), 0o644)
	os.WriteFile(filepath.Join(src, "img", "c.mp4"), []byte("clip"), 0o644)
	md := filepath.Join(src, "prds", "MY_DOC.md")
	page := []byte(`<p><img alt="x" src="../img/a.png"></p><img src="https://x.test/b.png"><video src="../img/c.mp4" controls></video>`)
	url, err := publishToDocket(md, page)
	if err != nil || url != "https://docket.example.test/docs/prds-MY_DOC.html" {
		t.Fatalf("url %q err %v", url, err)
	}
	got, _ := os.ReadFile(filepath.Join(served, "docs", "prds-MY_DOC.html"))
	if !strings.Contains(string(got), `src="data:image/png;base64,`) || !strings.Contains(string(got), `<video src="data:video/mp4;base64,`) || !strings.Contains(string(got), `src="https://x.test/b.png"`) {
		t.Fatalf("images not handled: %s", got)
	}
}

// A picture the Docket copy cannot embed used to publish silently as a broken image (2026-12-04).
func TestPublishToDocketReportsBrokenImages(t *testing.T) {
	t.Setenv("PAGE_SERVED", t.TempDir())
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "ok.png"), []byte("\x89PNG\r\n"), 0o644)
	md := filepath.Join(src, "DOC.md")
	url, err := publishToDocket(md, []byte(`<img src="ok.png"><img src="gone.png">`))
	if url == "" || err == nil || !strings.Contains(err.Error(), "gone.png") || strings.Contains(err.Error(), "ok.png") {
		t.Fatalf("url %q err %v", url, err)
	}
	text := "# T\n\n![a](ok.png)\n![b](gone.png)\n```\n![c](also-gone.png)\n```\n![d](https://x.test/e.png)\n"
	ps := missingImages(text, src)
	if len(ps) != 1 || ps[0].Line != 4 || !strings.Contains(ps[0].Msg, "gone.png") {
		t.Fatalf("missingImages: %v", ps)
	}
}
