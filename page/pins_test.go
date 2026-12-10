package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, dir, name, body string, mt time.Time) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(p, mt, mt)
}

// The home page must lead with a Dashboards strip: a self-pinned page (front matter tag), the known living
// pages that exist, the newest desk and ships page. A missing known page makes no tile. Ships fold per day.
func TestIndexPinsDashboards(t *testing.T) {
	d := t.TempDir()
	now := time.Now()
	h := func(title, extra string) string {
		return "<!doctype html><title>" + title + "</title>" + extra + "<body>x"
	}
	put(t, d, "cerebro-usage/index.html", h("Cerebro usage", `<meta name="docket-pin" content="dashboard"><meta name="docket-blurb" content="MCP calls &amp; web views">`), now.Add(-3*time.Hour))
	put(t, d, "today.html", h("Today", ""), now.Add(-30*time.Minute))
	put(t, d, "desk-2026-11-01.html", h("Desk old", ""), now.Add(-72*time.Hour))
	put(t, d, "desk-2026-11-02.html", h("Desk new", ""), now.Add(-2*time.Hour))
	put(t, d, "ships-2026-11-02.html", h("Ships", ""), now.Add(-time.Hour))
	put(t, d, "one-off.html", h("One-off report", ""), now)
	put(t, d, "ship-2026-11-02-a.html", h("A", ""), now)
	put(t, d, "ship-2026-11-02-b.html", h("B", ""), now)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(d, "index.html"))
	page := string(raw)
	strip := page[strings.Index(page, `class="pins"`):strings.Index(page, `</section>`)]
	for _, want := range []string{
		`href="cerebro-usage/index.html"><span class="pn">Cerebro usage</span><span class="pb">MCP calls &amp; web views</span><span class="pu" data-t="`, "updated 3h ago",
		`href="today.html"`, "updated 30m ago", `href="desk-2026-11-02.html"`, `href="ships-2026-11-02.html"`,
	} {
		if !strings.Contains(strip, want) {
			t.Errorf("strip missing %q:\n%s", want, strip)
		}
	}
	for _, bad := range []string{"one-off.html", "desk-2026-11-01", "saves.html", "decisions.html"} {
		if strings.Contains(strip, bad) {
			t.Errorf("strip must not contain %q", bad)
		}
	}
	if strings.Index(page, `class="pins"`) > strings.Index(page, "<h2>") && strings.Index(page, "<h2>") < strings.Index(page, `class="pins"`) {
		t.Error("strip must come before the dated feed")
	}
	if !strings.Contains(page, `<summary>2 ships</summary>`) {
		t.Error("ships of one day must fold under one summary")
	}
}
