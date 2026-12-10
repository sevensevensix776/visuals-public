package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"visuals/page/doc"
)

func rebarFixture(t *testing.T) (dir, old, none, bad string) {
	t.Helper()
	dir = t.TempDir()
	old = filepath.Join(dir, "old.html")
	none = filepath.Join(dir, "none.html")
	bad = filepath.Join(dir, "bad.html")
	oldBar := `<style id="dbar-style">.old{}</style><script id="dbar-script">var old=1</script>`
	os.WriteFile(old, []byte("<html><head>A</head><body>"+oldBar+"<p>rest</p></body></html>"), 0o644)
	os.WriteFile(none, []byte("<html><body>no bar</body></html>"), 0o644)
	os.WriteFile(bad, []byte(`<html><body><style id="dbar-style">x</style><script id="dbar-script">var a=1 no end`), 0o644)
	past := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	for _, p := range []string{old, none, bad} {
		os.Chtimes(p, past, past)
	}
	return
}

func TestRefreshBarsSwapsOnlyTheBlock(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	dir, old, none, bad := rebarFixture(t)
	beforeOld, _ := os.Stat(old)
	rawNone, _ := os.ReadFile(none)
	rawBad, _ := os.ReadFile(bad)
	n, m, err := refreshBars(dir)
	if err != nil || n != 1 || m != 1 {
		t.Fatalf("refreshed %d skipped %d err %v, want 1 1", n, m, err)
	}
	got, _ := os.ReadFile(old)
	want := "<html><head>A</head><body>" + doc.DocketBarTag() + "<p>rest</p></body></html>"
	if string(got) != want {
		t.Fatalf("old page not swapped byte-exact:\n%s", got)
	}
	if st, _ := os.Stat(old); !st.ModTime().Equal(beforeOld.ModTime()) {
		t.Fatalf("mtime changed %v -> %v", beforeOld.ModTime(), st.ModTime())
	}
	if g, _ := os.ReadFile(none); !bytes.Equal(g, rawNone) {
		t.Fatal("page without the bar was touched")
	}
	if g, _ := os.ReadFile(bad); !bytes.Equal(g, rawBad) {
		t.Fatal("malformed page was touched")
	}
	if n, m, _ := refreshBars(dir); n != 0 || m != 1 {
		t.Fatalf("second run refreshed %d skipped %d, want 0 1", n, m)
	}
	if _, err := os.Stat(old + ".bar-tmp"); err == nil {
		t.Fatal("temp file left behind")
	}
}

func TestRefreshBarsOffWhenNextOff(t *testing.T) {
	t.Setenv("PAGE_NEXT", "0")
	dir, old, _, _ := rebarFixture(t)
	raw, _ := os.ReadFile(old)
	if n, m, err := refreshBars(dir); n != 0 || m != 0 || err != nil {
		t.Fatalf("PAGE_NEXT=0 did work: %d %d %v", n, m, err)
	}
	if g, _ := os.ReadFile(old); !bytes.Equal(g, raw) {
		t.Fatal("page changed with PAGE_NEXT=0")
	}
}

func TestRefreshBarsSkipsWhenRepublishedMidSwap(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	dir, old, _, _ := rebarFixture(t)
	fresh := []byte(`<html><body><style id="dbar-style">.n{}</style><script id="dbar-script">var n=1</script><p>republished, longer than before</p></body></html>`)
	rebarBeforeRename = func(p string) {
		if p == old {
			os.WriteFile(p, fresh, 0o644)
		}
	}
	defer func() { rebarBeforeRename = nil }()
	n, m, err := refreshBars(dir)
	if err != nil || n != 0 || m != 2 { // old.html skipped (changed) + bad.html skipped (malformed)
		t.Fatalf("refreshed %d skipped %d err %v, want 0 2", n, m, err)
	}
	got, _ := os.ReadFile(old)
	if !bytes.Equal(got, fresh) {
		t.Fatalf("republished page was reverted: %q", got)
	}
	if _, err := os.Stat(old + ".bar-tmp"); err == nil {
		t.Fatal("temp file left behind")
	}
}

func TestRefreshBarsNeverReplacesASymlink(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	dir, old, _, _ := rebarFixture(t)
	real := filepath.Join(t.TempDir(), "real.html")
	rawOld, _ := os.ReadFile(old)
	os.WriteFile(real, rawOld, 0o644)
	link := filepath.Join(dir, "link.html")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	refreshBars(dir)
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was replaced: %v %v", fi, err)
	}
	if got, _ := os.ReadFile(real); !bytes.Equal(got, rawOld) {
		t.Fatal("symlink target was rewritten")
	}
}

func backfillFixture(t *testing.T) (served, docs string) {
	t.Helper()
	served = t.TempDir()
	docs = filepath.Join(served, "docs")
	os.MkdirAll(docs, 0o755)
	return
}

func putDoc(t *testing.T, p, body string, mt time.Time) {
	t.Helper()
	os.WriteFile(p, []byte(body), 0o644)
	os.Chtimes(p, mt, mt)
}

func TestBackfillAddsOnceAndKeepsMtime(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	served, docs := backfillFixture(t)
	past := barBackfillCutoff.Add(-72 * time.Hour)
	p := filepath.Join(docs, "a.html")
	putDoc(t, p, `<html><body class="md"><p>x</p></body></html>`, past)
	n, err := backfillBars(served)
	if err != nil || n != 1 {
		t.Fatalf("added %d err %v, want 1", n, err)
	}
	got, _ := os.ReadFile(p)
	if want := `<html><body class="md"><p>x</p>` + doc.DocketBarTag() + `</body></html>`; string(got) != want {
		t.Fatalf("not inserted before </body>:\n%s", got)
	}
	if st, _ := os.Stat(p); !st.ModTime().Equal(past) {
		t.Fatalf("mtime changed to %v", st.ModTime())
	}
	// second run: no duplicate, then a refresh keeps the single bar
	if n, _ := backfillBars(served); n != 0 {
		t.Fatalf("second backfill added %d", n)
	}
	if r, _, _ := refreshBars(served); r != 0 {
		t.Fatalf("refresh rewrote an up-to-date bar: %d", r)
	}
	g2, _ := os.ReadFile(p)
	if bytes.Count(g2, []byte(`id="dbar-script"`)) != 1 {
		t.Fatal("duplicate bar")
	}
}

func TestBackfillRefusesIneligible(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	served, docs := backfillFixture(t)
	past := barBackfillCutoff.Add(-time.Hour)
	cases := map[string]struct {
		body string
		mt   time.Time
	}{
		"nomd.html":    {`<html><body><p>x</p></body></html>`, past},
		"two.html":     {`<html><body class="md"></body></body></html>`, past},
		"newer.html":   {`<html><body class="md"></body></html>`, barBackfillCutoff.Add(time.Second)},
		"atcut.html":   {`<html><body class="md"></body></html>`, barBackfillCutoff},
		"hasbar.html":  {`<html><body class="md"><style id="dbar-style">a</style><script id="dbar-script">b</script></body></html>`, past},
		".hidden.html": {`<html><body class="md"></body></html>`, past},
		"notes.txt":    {`<body class="md"></body>`, past},
	}
	want := map[string][]byte{}
	for n, c := range cases {
		p := filepath.Join(docs, n)
		putDoc(t, p, c.body, c.mt)
		want[n] = []byte(c.body)
	}
	// symlink to an eligible file
	real := filepath.Join(t.TempDir(), "real.html")
	putDoc(t, real, `<html><body class="md"></body></html>`, past)
	os.Symlink(real, filepath.Join(docs, "link.html"))
	// eligible page in a subdir of docs/ (one level only)
	os.MkdirAll(filepath.Join(docs, "sub"), 0o755)
	putDoc(t, filepath.Join(docs, "sub", "deep.html"), `<html><body class="md"></body></html>`, past)

	n, err := backfillBars(served)
	if err != nil || n != 0 {
		t.Fatalf("added %d err %v, want 0", n, err)
	}
	for name, w := range want {
		if g, _ := os.ReadFile(filepath.Join(docs, name)); !bytes.Equal(g, w) {
			t.Errorf("%s was touched", name)
		}
	}
	if fi, _ := os.Lstat(filepath.Join(docs, "link.html")); fi.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced")
	}
	for _, p := range []string{real, filepath.Join(docs, "sub", "deep.html")} {
		if g, _ := os.ReadFile(p); bytes.Contains(g, []byte("dbar-script")) {
			t.Errorf("%s got a bar", p)
		}
	}
}

func TestBackfillOffWhenNextOff(t *testing.T) {
	t.Setenv("PAGE_NEXT", "0")
	served, docs := backfillFixture(t)
	p := filepath.Join(docs, "a.html")
	putDoc(t, p, `<html><body class="md"></body></html>`, barBackfillCutoff.Add(-time.Hour))
	if n, _ := backfillBars(served); n != 0 {
		t.Fatalf("PAGE_NEXT=0 added %d", n)
	}
}

// Old top-level `page md` pages (served/*.html) get the bar too; a top-level page without class="md" (hand-built)
// and a subfolder page do not.
func TestBackfillTopLevel(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	served, _ := backfillFixture(t)
	past := barBackfillCutoff.Add(-time.Hour)
	top := filepath.Join(served, "top.html")
	hand := filepath.Join(served, "hand.html")
	deep := filepath.Join(served, "proto", "x.html")
	putDoc(t, top, `<html><body class="md"></body></html>`, past)
	putDoc(t, hand, `<html><body class="proto"></body></html>`, past)
	os.MkdirAll(filepath.Dir(deep), 0o755)
	putDoc(t, deep, `<html><body class="md"></body></html>`, past)
	if n, err := backfillBars(served); err != nil || n != 1 {
		t.Fatalf("added %d err %v, want 1", n, err)
	}
	if g, _ := os.ReadFile(top); !bytes.Contains(g, []byte(`id="dbar-script"`)) {
		t.Error("top-level page md page got no bar")
	}
	for _, p := range []string{hand, deep} {
		if g, _ := os.ReadFile(p); bytes.Contains(g, []byte("dbar-script")) {
			t.Errorf("%s got a bar", p)
		}
	}
	if fi, _ := os.Stat(top); !fi.ModTime().Equal(past) {
		t.Error("mtime moved")
	}
}
