package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"visuals/page/doc"
)

// The bar's JS stop list must equal Go's ftStop: a stop word is never indexed, so the bar has to drop it from a query.
func TestDocketBarStopListMatchesIndex(t *testing.T) {
	js := doc.DocketBarTag()
	m := regexp.MustCompile(`var FTSTOP=\{\};'([^']+)'\.split`).FindStringSubmatch(js)
	if m == nil {
		t.Fatal("bar has no FTSTOP list")
	}
	got := map[string]bool{}
	for _, w := range strings.Fields(m[1]) {
		got[w] = true
	}
	for w := range ftStop {
		if !got[w] {
			t.Errorf("bar stop list lacks %q", w)
		}
	}
	for w := range got {
		if !ftStop[w] {
			t.Errorf("bar stop list has %q, which Go indexes", w)
		}
	}
}

// A reload used to reset docket:lastHome to now, so "New since your last visit" emptied on the second load.
// The tab keeps its first baseline in sessionStorage.
func TestHomeNextKeepsBaselineOnReload(t *testing.T) {
	if !strings.Contains(nextScript, "sessionStorage.getItem('docket:since')") {
		t.Fatal("home-next script does not keep the visit baseline across a reload")
	}
}

// On a phone the days before yesterday fold under "Mon Dec 7 · 2 pages"; today and yesterday carry no data-old.
func TestNextListOlderDaysAreDetailsWithCount(t *testing.T) {
	loc := pacific()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, loc)
	mk := func(day, name string, h int) *idxRow {
		d, _ := time.ParseInLocation("2006-01-02", day, loc)
		return &idxRow{day: day, name: name, href: name + ".html", title: name, kind: "page", mt: d.Add(time.Duration(h) * time.Hour)}
	}
	rows := []*idxRow{mk("2026-12-08", "a", 9), mk("2026-12-07", "b", 9), mk("2026-12-03", "c", 10), mk("2026-12-03", "d", 9)}
	out := nextList(rows, loc, now)
	if strings.Count(out, `<details class="nday" open data-old>`) != 1 || strings.Count(out, `<details class="nday" open>`) != 2 {
		t.Fatalf("want 2 recent days and 1 old day:\n%s", out)
	}
	if !strings.Contains(out, "Thu Dec 3 · 2 pages") {
		t.Fatalf("old day lacks its count summary:\n%s", out)
	}
}

// On a phone the New box shows 2 rows; the rest must stay reachable through a Show all button.
func TestHomeNextPhoneNewBoxHasShowAll(t *testing.T) {
	if !strings.Contains(nextScript, "box.classList.add('all')") || !strings.Contains(nextCSS, "#nnew:not(.all) .nrow:nth-child(n+3){display:none}") {
		t.Fatal("phone New box hides rows without a Show all")
	}
}

// A Today pin rendered on an earlier day goes last and says its date instead of "updated 8d ago".
func TestHomeNextStaleTodayPin(t *testing.T) {
	d := fakeServed(t)
	if err := os.WriteFile(filepath.Join(d, "today.html"), []byte(`<html><head><title>Today</title></head><body>x</body></html>`), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2026, 11, 29, 14, 0, 0, 0, pacific())
	os.Chtimes(filepath.Join(d, "today.html"), old, old)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PAGE_NEXT", "1")
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(d, ".home-next.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `class="nchip nstale" href="today.html">Today<span class="pu">from Nov 29</span>`) {
		t.Fatal("stale Today pin is not marked with its date")
	}
}

// On a laptop Today is two columns: the side box (banner, dashboards, New, Read later) sticks on the left and the
// feed keeps a 900 px reading width. On a phone the wrappers vanish (display:contents), so the order and height stay.
func TestHomeNextWideLayoutTwoColumns(t *testing.T) {
	for _, want := range []string{"@media (min-width:1100px){.wrap.gal{display:grid;grid-template-columns:400px minmax(0,900px)", ".nside,.nfeed{display:contents}", "position:sticky"} {
		if !strings.Contains(nextCSS, want) {
			t.Fatalf("nextCSS lacks %q", want)
		}
	}
}

// A folder row carries its newest 5 pages as JSON (escaped), so the home can say "docs · 6 new" with real titles under it.
func TestFolderRowCarriesNewestPages(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "docs"), 0o755)
	base := time.Date(2026, 12, 8, 9, 0, 0, 0, pacific())
	for i := 0; i < 7; i++ {
		title := fmt.Sprintf("Doc %d", i)
		if i == 6 {
			title = `Say "hi" <b>`
		}
		p := filepath.Join(d, "docs", fmt.Sprintf("d%d.html", i))
		os.WriteFile(p, []byte("<html><head><title>"+strings.NewReplacer("<", "&lt;").Replace(title)+"</title></head><body>x</body></html>"), 0o644)
		os.Chtimes(p, base.Add(time.Duration(i)*time.Hour), base.Add(time.Duration(i)*time.Hour))
	}
	r := &idxRow{day: "2026-12-08", name: "docs", href: "docs/", title: "docs", kind: "Page", mt: base}
	out := nextListIn(d, []*idxRow{r}, pacific(), base)
	m := regexp.MustCompile(`data-folder="([^"]*)"`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no data-folder:\n%s", out)
	}
	var fp folderPeek
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &fp); err != nil {
		t.Fatal(err)
	}
	if fp.N != 7 || len(fp.P) != 5 || len(fp.T) != 7 {
		t.Fatalf("want n=7, 5 pages, 7 times: %+v", fp)
	}
	if !strings.HasPrefix(fp.P[0].T, `Say "hi"`) || fp.P[0].U != "docs/d6.html" {
		t.Fatalf("newest page first: %+v", fp.P[0])
	}
	if strings.Contains(out, `"hi" <b>`) || !strings.Contains(out, `>Folder<`) {
		t.Fatalf("title not escaped or chip not Folder:\n%s", out)
	}
}

// Deleting a page bumps the directory mtime; a folder is "new" by its child pages only, and its search text holds the child titles.
func TestFolderNewnessUsesChildMtimeAndSearchHasChildTitles(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "docs"), 0o755)
	old := time.Date(2026, 12, 1, 9, 0, 0, 0, pacific())
	p := filepath.Join(d, "docs", "a.html")
	os.WriteFile(p, []byte("<html><head><title>Quokka Field Notes</title></head><body>x</body></html>"), 0o644)
	os.Chtimes(p, old, old)
	dirNew := time.Date(2026, 12, 8, 9, 0, 0, 0, pacific())
	os.Chtimes(filepath.Join(d, "docs"), dirNew, dirNew)
	r := &idxRow{day: "2026-12-08", name: "docs", href: "docs/", title: "docs", kind: "Page", mt: dirNew}
	out := nextListIn(d, []*idxRow{r}, pacific(), dirNew)
	if want := fmt.Sprintf(`data-mt="%d"`, old.UnixMilli()); !strings.Contains(out, want) {
		t.Fatalf("folder mt is not the newest child's (%s):\n%s", want, out)
	}
	if strings.Contains(out, fmt.Sprintf(`data-mt="%d"`, dirNew.UnixMilli())) {
		t.Fatal("folder row still uses the directory mtime")
	}
	if !strings.Contains(out, `data-q="docs folder quokka field notes"`) {
		t.Fatalf("data-q lacks the child title:\n%s", out)
	}
	if !strings.Contains(nextScript, "!seen[A[i]]") {
		t.Fatal("folder new count ignores pages already read")
	}
}

// Keyboard on the Today preview: j/k walk visible rows, Enter/o open, s/x edit Read later, f filters, and nothing fires while typing or in the Cmd-K panel.
func TestHomeNextKeyboardHandlers(t *testing.T) {
	for _, m := range []string{
		"getClientRects().length>0", ".dpal.open", "typing(t)", "okU(u)",
	} {
		if !strings.Contains(nextScript, m) {
			t.Errorf("keyboard handler lacks %q", m)
		}
	}
	if strings.Contains(nextScript, "k==='/'") {
		t.Error("/ is the Docket bar's; the filter key is f")
	}
	if !strings.Contains(nextCSS, ".nsel{outline:2px solid var(--accent)") || !strings.Contains(nextCSS, ".nkeys{display:block") {
		t.Error("selection outline or keys hint CSS missing")
	}
}

// Recently read: the Docket bar records each page view, the Today home lists them, and at two columns New drops rows the feed already shows.
func TestRecentlyReadAndNewDedupeMarkers(t *testing.T) {
	for _, m := range []string{"id=\"nrecent\"", "docket:recent", "#nrecent .nrow", "#nnew .nrow.ndup{display:none}", "function dedupe()", "classList.toggle('ndup'"} {
		if !strings.Contains(nextScript+nextCSS+navMarkup(t), m) {
			t.Errorf("home lacks %q", m)
		}
	}
	bar := doc.DocketBarTag()
	for _, m := range []string{"docket:recent", "slice(0,30)", "if(!isHome&&okU(key)&&md)", "recentClean("} {
		if !strings.Contains(bar, m) {
			t.Errorf("Docket bar lacks %q", m)
		}
	}
	// the home must not record itself: the recording sits behind !isHome
	if strings.Index(bar, "var isHome=") > strings.Index(bar, "docket:recent") {
		t.Error("recording is defined before isHome")
	}
}

func navMarkup(t *testing.T) string {
	p, err := nextHomeHTML(t.TempDir(), nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// The Today home's three list scripts use the one shared link rule, never their own copy.
func TestHomeUsesSharedOkU(t *testing.T) {
	if n := strings.Count(nextScript, doc.OkUJS); n != 3 {
		t.Errorf("nextScript has %d copies of doc.OkUJS, want 3", n)
	}
	if strings.Count(nextScript, "function okU(") != 3 {
		t.Error("a list script defines its own okU")
	}
}

// The two home pages load Switzer from served/assets/ (relative url, so Caddy and Cortana both resolve it),
// never as base64; other pages stay self-contained.
func TestHomePagesLinkFontsNotInline(t *testing.T) {
	fakeFontDir(t)
	t.Setenv("PAGE_NEXT", "1")
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.html"), []byte("<title>A</title>"), 0o644)
	os.MkdirAll(filepath.Join(d, "assets"), 0o755)
	os.WriteFile(filepath.Join(d, "assets", "mine.txt"), []byte("keep"), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	files, _ := doc.FontFiles()
	for _, name := range []string{"index.html", ".home-next.html"} {
		b, err := os.ReadFile(filepath.Join(d, name))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if strings.Contains(s, "data:font") {
			t.Errorf("%s inlines a font", name)
		}
		if !strings.Contains(s, "url(assets/switzer-400.ttf)") || !strings.Contains(s, "url(assets/switzer-600.ttf)") {
			t.Errorf("%s lacks the relative font urls", name)
		}
		if !strings.Contains(s, `rel="preload" as="font"`) {
			t.Errorf("%s lacks the font preload", name)
		}
	}
	for rel, want := range files {
		got, err := os.ReadFile(filepath.Join(d, rel))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s not written with the font bytes", rel)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(d, "assets", "mine.txt")); string(b) != "keep" {
		t.Error("unrelated file in assets/ was touched")
	}
	other, _ := doc.CSS()
	if !strings.Contains(other, "data:font/ttf;base64,") {
		t.Error("doc.CSS() must stay self-contained")
	}
}
