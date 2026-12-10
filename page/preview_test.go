package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A page already built with PAGE_NEXT=1 must not get a second bar; a plain page gets one, and its relative picture
// still resolves from served/next.
func TestPreviewAddsBarOnceAndRebasesLinks(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	plain := []byte(`<html><head></head><body><img src="ships/a.png"><a href="https://x.test/">x</a></body></html>`)
	got, err := previewPage(plain, 1)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if strings.Count(s, `id="dbar-script"`) != 1 || !strings.Contains(s, `src="../ships/a.png"`) || !strings.Contains(s, `href="https://x.test/"`) {
		t.Fatalf("plain page: bar count %d, html %s", strings.Count(s, `id="dbar-script"`), s[strings.Index(s, "<body>"):][:120])
	}
	again, _ := previewPage(got, 1)
	if n := strings.Count(string(again), `id="dbar-script"`); n != 1 {
		t.Errorf("a page that already has the bar got %d bars", n)
	}
}

// served/next holds preview copies: the live gallery and search must not list it.
func TestIndexSkipsNextFolder(t *testing.T) {
	d := fakeServed(t)
	os.MkdirAll(filepath.Join(d, "next"), 0o755)
	os.WriteFile(filepath.Join(d, "next", "index.html"), []byte(`<html><head><title>Docket next</title></head><body>x</body></html>`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "search.json"} {
		b, _ := os.ReadFile(filepath.Join(d, f))
		if strings.Contains(string(b), "next/index.html") || strings.Contains(string(b), "Docket next") {
			t.Errorf("%s lists the next/ preview folder", f)
		}
	}
}

// A second preview run must keep the first run's pages on the compare page (it used to list only the last run's).
func TestPreviewCompareKeepsEarlierPages(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PAGE_SERVED", d)
	pg := func(title string) []byte {
		return []byte("<html><head><title>" + title + "</title></head><body><p>x</p></body></html>")
	}
	os.WriteFile(filepath.Join(d, "a.html"), pg("Page A"), 0o644)
	os.WriteFile(filepath.Join(d, "b.html"), pg("Page B"), 0o644)
	if err := cmdPreview([]string{"a.html"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdPreview([]string{"b.html"}); err != nil {
		t.Fatal(err)
	}
	idx, _ := os.ReadFile(filepath.Join(d, "next-preview", "index.html"))
	for _, want := range []string{"Page A", "Page B"} {
		if !strings.Contains(string(idx), want) {
			t.Errorf("compare page lost %q", want)
		}
	}
}

// A served name may hold "--": the compare page must still pair the copy with its live page on a later run.
func TestPreviewCompareKeepsDashDashNames(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PAGE_SERVED", d)
	os.MkdirAll(filepath.Join(d, "docs"), 0o755)
	pg := func(title string) []byte {
		return []byte("<html><head><title>" + title + "</title></head><body><p>x</p></body></html>")
	}
	os.WriteFile(filepath.Join(d, "docs", "a--b.html"), pg("Dash page"), 0o644)
	os.WriteFile(filepath.Join(d, "c.html"), pg("Page C"), 0o644)
	os.WriteFile(filepath.Join(d, ".next-standalone.html"), nil, 0o644)
	if err := cmdPreview([]string{"docs/a--b.html"}); err != nil {
		t.Fatal(err)
	}
	// A standalone prototype in next-preview (no docket-preview-of meta) must stay off the compare page.
	os.WriteFile(filepath.Join(d, "next-preview", "decide-deck.html"), pg("Deck"), 0o644)
	if err := cmdPreview([]string{"c.html"}); err != nil {
		t.Fatal(err)
	}
	idx, _ := os.ReadFile(filepath.Join(d, "next-preview", "index.html"))
	if !strings.Contains(string(idx), "Dash page") || !strings.Contains(string(idx), `href="../docs/a--b.html"`) {
		t.Errorf("compare page lost or mispaired docs/a--b.html:\n%s", idx)
	}
	if strings.Contains(string(idx), "Deck") {
		t.Error("compare page lists a standalone prototype")
	}
}

// Previews live in served/next-preview/ (Cortana refuses dot paths, so the phone cannot open .next). Every scanner
// of the served dir must skip that folder: it is not a real page.
func TestPreviewFolderIsNotAPage(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "1")
	pv := filepath.Join(d, previewDirName)
	os.MkdirAll(pv, 0o755)
	body := `<html><head><title>PREVIEWONLY</title></head><body>PREVIEWONLY<script id="dbar-script">var old=1</script></body></html>`
	for _, f := range []string{"x.html", "index.html"} {
		os.WriteFile(filepath.Join(pv, f), []byte(body), 0o644)
	}
	past := time.Now().Add(-48 * time.Hour)
	os.Chtimes(filepath.Join(pv, "x.html"), past, past)

	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "search.json"} {
		b, _ := os.ReadFile(filepath.Join(d, f))
		if strings.Contains(string(b), "PREVIEWONLY") || strings.Contains(string(b), previewDirName) {
			t.Errorf("%s lists the preview folder", f)
		}
	}
	if _, err := refreshSearch(d); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "search.json"))
	if strings.Contains(string(b), previewDirName) {
		t.Errorf("refreshSearch lists the preview folder")
	}

	before, _ := os.ReadFile(filepath.Join(pv, "x.html"))
	if _, _, err := refreshBars(d); err != nil {
		t.Fatal(err)
	}
	if _, err := backfillBars(d); err != nil {
		t.Fatal(err)
	}
	if _, err := sweepLightbox(d, false); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(pv, "x.html"))
	if string(before) != string(after) {
		t.Errorf("a bar or lightbox sweep rewrote a preview copy:\n%s", after)
	}

	now := time.Now()
	os.Chtimes(pv, now, now)
	out, err := buildToday("", d, now)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), previewDirName) {
		t.Errorf("page today lists the preview folder")
	}
}

// page preview writes to served/next-preview/, drops the old served/.next, and keeps ../ links working (same depth).
func TestPreviewWritesToNextPreview(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PAGE_SERVED", d)
	os.MkdirAll(filepath.Join(d, ".next"), 0o755)
	os.WriteFile(filepath.Join(d, ".next", "index.html"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(d, "a.html"), []byte(`<html><head><title>A</title></head><body><img src="ships/a.png"></body></html>`), 0o644)
	if err := cmdPreview([]string{"a.html"}); err != nil {
		t.Fatal(err)
	}
	cp, err := os.ReadFile(filepath.Join(d, "next-preview", "a.html"))
	if err != nil {
		t.Fatalf("no copy in next-preview: %v", err)
	}
	// next-preview/ is one folder deep, like .next was: "../" reaches the served root.
	if !strings.Contains(string(cp), `src="../ships/a.png"`) {
		t.Errorf("relative picture not rebased: %s", cp)
	}
	if _, err := os.Stat(filepath.Join(d, ".next")); err == nil {
		t.Errorf("old .next was not removed")
	}
}
