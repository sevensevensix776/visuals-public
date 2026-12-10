package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocTopic(t *testing.T) {
	for _, c := range []struct{ name, title, want string }{
		{"week-2026-12-06", "Week 49", "Story"},
		{"abacus-close", "Month close", "Money"},
		{"math-practice", "Kids' math", "Family"},
		{"docket-start", "Docket", "Cortana"},
		{"prds-MY_DOC", "Notes PRD", "Cerebro"},
		{"regex-notes", "Syntax of regex", "Cerebro"}, // "rex" and "tax" inside a word do not match
	} {
		if got := docTopic(c.name, c.title); got != c.want {
			t.Errorf("docTopic(%q,%q)=%s want %s", c.name, c.title, got, c.want)
		}
	}
}

func TestHomeNextStartHere(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "docs"), 0o755)
	os.WriteFile(filepath.Join(d, "docs", "cortana-a.html"), []byte(`<title>A</title><meta name="docket-blurb" content="About A">`), 0o644)
	os.WriteFile(filepath.Join(d, "docs", "prds-b.html"), []byte(`<title>B</title>`), 0o644)
	os.WriteFile(filepath.Join(d, "today.html"), []byte(`<title>Today</title><meta name="docket-pin" content="1">`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(d, ".home-next.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i, j := strings.Index(s, `id="nstart"`), strings.Index(s, `aria-label="Dashboards"`)
	if i < 0 || (j >= 0 && i > j) {
		t.Fatalf("nstart at %d, Dashboards at %d", i, j)
	}
	if n := strings.Count(s, `class="nstopic"`); n != 5 {
		t.Errorf("%d topic groups, want 5", n)
	}
	if !strings.Contains(s, "About A") || !strings.Contains(s, "Doc · ") {
		t.Error("blurb or kind-and-day fallback missing")
	}
}
