package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A doc published with `page md FILE` (cmdMd) must be listed in search.json right after the publish, with no index rebuild.
// 2026-12-08: docs/context-2026-12-08-hud-build-day-prototypes.html sat in docs/ but not in search.json.
func TestPublishedDocLandsInSearchJSON(t *testing.T) {
	d := fakeServed(t)
	src := filepath.Join(t.TempDir(), "hud-build-day-prototypes.md")
	if err := os.WriteFile(src, []byte("# HUD build day prototypes\n\nA short body about prototypes.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdMd([]string{src}); err != nil {
		t.Fatal(err)
	}
	docs, _ := filepath.Glob(filepath.Join(d, "docs", "*.html"))
	if len(docs) != 1 {
		t.Fatalf("publish wrote %d docs, want 1", len(docs))
	}
	raw, err := os.ReadFile(filepath.Join(d, "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	var idx struct {
		Pages []struct {
			U string `json:"u"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	want := "docs/" + filepath.Base(docs[0])
	for _, p := range idx.Pages {
		if p.U == want {
			return
		}
	}
	t.Fatalf("search.json does not list %s: %s", want, raw)
}

// PAGE_NO_DOCKET publishes nothing, so it must not rewrite search.json (review 2026-12-08: it rescanned 3 s and
// rewrote the live file on every `page md`).
func TestNoDocketLeavesSearchJSONAlone(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NO_DOCKET", "1")
	src := filepath.Join(t.TempDir(), "quiet.md")
	if err := os.WriteFile(src, []byte("# Quiet\n\nNothing to publish.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdMd([]string{src}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "search.json")); !os.IsNotExist(err) {
		t.Fatalf("PAGE_NO_DOCKET wrote search.json (stat err %v)", err)
	}
}

// A second publish of the same doc replaces its entry instead of adding a duplicate.
func TestAddToSearchReplacesEntry(t *testing.T) {
	d := fakeServed(t)
	src := filepath.Join(t.TempDir(), "twice.md")
	for _, body := range []string{"# Twice\n\nFirst body.\n", "# Twice\n\nSecond body.\n"} {
		if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := cmdMd([]string{src}); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(d, "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	var idx searchIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	n, x := 0, ""
	for _, p := range idx.Pages {
		if strings.Contains(p.U, "twice") {
			n++
			x = p.X
		}
	}
	if n != 1 || !strings.Contains(x, "Second body") {
		t.Fatalf("want 1 entry with the second body, got %d (excerpt %q)", n, x)
	}
}
