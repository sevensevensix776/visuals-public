package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func fakeServed(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	t.Setenv("PAGE_SERVED", d)
	t.Setenv("PAGE_NO_THUMBS", "1")
	b64 := strings.Repeat("QUJDREVGRw", 4000)
	os.WriteFile(filepath.Join(d, "report.html"), []byte(`<html><head><title>My report</title><style>@font-face{src:url(data:font/woff2;base64,`+b64+`)}</style></head><body><h1>My report</h1><p>Hello &amp; welcome, the body text.</p><script>var SECRET_SCRIPT=1</script><span class="tip">tip<span class="tipbody" hidden><span class="tp">HIDDENPOP</span></span></span><svg><text>SVGTEXT</text></svg><p>`+strings.Repeat("word ", 200)+`</p></body></html>`), 0o644)
	os.WriteFile(filepath.Join(d, "inbox.html"), []byte(`<html><head><title>Inbox</title></head><body><h1>Needs you · 117</h1></body></html>`), 0o644)
	os.MkdirAll(filepath.Join(d, "ship-2026-12-01-fix"), 0o755)
	os.WriteFile(filepath.Join(d, "ship-2026-12-01-fix", "index.html"), []byte(`<html><head><title>Fix thing</title></head><body>FOLDERBODY</body></html>`), 0o644)
	return d
}

func TestSearchJSONContract(t *testing.T) {
	d := fakeServed(t)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(d, "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	var idx struct {
		V     int                      `json:"v"`
		Built string                   `json:"built"`
		Pages []map[string]interface{} `json:"pages"`
	}
	if err := json.Unmarshal(raw, &idx); err != nil || idx.V != 1 || idx.Built == "" || len(idx.Pages) != 3 {
		t.Fatalf("bad json %v: %s", err, raw)
	}
	for _, p := range idx.Pages {
		for _, k := range []string{"t", "u", "k", "d", "x"} {
			if _, ok := p[k]; !ok {
				t.Fatalf("missing key %s in %v", k, p)
			}
		}
		if utf8.RuneCountInString(p["x"].(string)) > 300 {
			t.Fatalf("excerpt over 300 runes: %v", p)
		}
	}
	s := string(raw)
	for _, bad := range []string{"SECRET_SCRIPT", "QUJDREVGRw", "HIDDENPOP", "SVGTEXT", "FOLDERBODY", "font-face"} {
		if strings.Contains(s, bad) {
			t.Fatalf("excerpt leaks %q", bad)
		}
	}
	if !strings.Contains(s, `Hello \u0026 welcome, the body text.`) {
		t.Fatalf("body text missing: %s", s)
	}
	for _, p := range idx.Pages {
		if p["t"] == "My report" && strings.HasPrefix(p["x"].(string), "My report") {
			t.Fatalf("title not skipped: %v", p["x"])
		}
	}
}

func TestHomeNextOnlyWithEnvAndIndexUnchanged(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "")
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	off, _ := os.ReadFile(filepath.Join(d, "index.html"))
	if exists(filepath.Join(d, ".home-next.html")) {
		t.Fatal("home-next.html written without PAGE_NEXT=1")
	}
	t.Setenv("PAGE_NEXT", "1")
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	on, _ := os.ReadFile(filepath.Join(d, "index.html"))
	if string(on) != string(off) {
		t.Fatal("index.html changed with PAGE_NEXT=1")
	}
	hn, err := os.ReadFile(filepath.Join(d, ".home-next.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(hn)
	if !strings.Contains(h, `<b>117</b>`) || !strings.Contains(h, `href="inbox.html"`) || !strings.Contains(h, "117 need you") || !strings.Contains(h, `name="docket-home-next"`) {
		t.Fatalf("banner/meta missing")
	}
	os.WriteFile(filepath.Join(d, "inbox.html"), []byte(`<h1>Nothing here</h1>`), 0o644)
	buildIndex(d, false)
	hn, _ = os.ReadFile(filepath.Join(d, ".home-next.html"))
	if strings.Contains(string(hn), `class="nbanner"`) {
		t.Fatal("banner shown without a count")
	}
	if n, ok := needsCount(d); ok || n != 0 {
		t.Fatalf("needsCount %d %v", n, ok)
	}
}

// The gallery lists docs/ as one folder row; search must still find each doc inside it (360 were missing, 2026-12-08).
func TestSearchListsPagesInsideFolders(t *testing.T) {
	d := fakeServed(t)
	os.MkdirAll(filepath.Join(d, "docs", "deep"), 0o755)
	os.WriteFile(filepath.Join(d, "docs", "reports-night.html"), []byte(`<html><head><title>Night shift report</title></head><body><p>NIGHTBODY</p></body></html>`), 0o644)
	os.WriteFile(filepath.Join(d, "docs", "deep", "x.html"), []byte(`<html><head><title>Deep doc</title></head><body>x</body></html>`), 0o644)
	os.MkdirAll(filepath.Join(d, "next"), 0o755)
	os.WriteFile(filepath.Join(d, "next", "inbox.html"), []byte(`<html><head><title>Preview copy</title></head><body>x</body></html>`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(d, "search.json"))
	s := string(raw)
	for _, want := range []string{`"u":"docs/reports-night.html"`, `"t":"Night shift report"`, "NIGHTBODY", `"u":"docs/deep/x.html"`} {
		if !strings.Contains(s, want) {
			t.Errorf("search.json lacks %s", want)
		}
	}
	if strings.Contains(s, "Preview copy") {
		t.Error("search.json lists a next/ preview copy")
	}
	if strings.Count(s, "Fix thing") != 1 {
		t.Errorf("a ship folder page is listed %d times, want 1", strings.Count(s, "Fix thing"))
	}
}
