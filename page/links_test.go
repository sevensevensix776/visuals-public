package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"visuals/page/doc"
)

// Failed before links.go: a .md href and an absolute docket.example.test href were written verbatim, so both 404
// or failed to resolve on the phone (audit 2026-12-09).
func TestPublishRewritesMdLinks(t *testing.T) {
	served := t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	os.MkdirAll(filepath.Join(served, "docs"), 0o755)
	os.WriteFile(filepath.Join(served, "docs", "runbooks-RUN.html"), []byte("x"), 0o644)
	src := t.TempDir()
	md := filepath.Join(src, "agent-docs", "DOC.md")
	page := []byte(`<a href="../runbooks/RUN.md#top">pub</a> <a href="../runbooks/GONE.md">gone</a> ` +
		`<a href="https://x.test/a.md">ext</a> <a href="#s">anc</a> <a href="mailto:a@b.c">m</a> <a href="cortana:open">c</a> <a href="pic.png">p</a> ` +
		`<a href="https://docket.example.test/docs/other.html">abs</a>`)
	if _, err := publishToDocket(md, page); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(served, "docs", "agent-docs-DOC.html"))
	got := string(b)
	for _, want := range []string{
		`<a href="runbooks-RUN.html#top">pub</a>`,
		`gone <span class="dsrc"`, `(source: ../runbooks/GONE.md)`,
		`href="https://x.test/a.md"`, `href="#s"`, `href="mailto:a@b.c"`, `href="cortana:open"`, `href="pic.png"`,
		`<a href="other.html">abs</a>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, `GONE.md"`) {
		t.Errorf("dead href kept: %s", got)
	}
}

func TestRenderRewritesAbsoluteDocketLinkByDepth(t *testing.T) {
	served := t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	for _, c := range []struct{ rel, want string }{
		{"morning/today.html", "../docs/x.html"},
		{"today.html", "docs/x.html"},
		{"a/b/c.html", "../../docs/x.html"},
	} {
		got := string(fixDocketLinks([]byte(`<a href="https://docket.example.test/docs/x.html">l</a>`), c.rel, t.TempDir(), served))
		if !strings.Contains(got, `href="`+c.want+`"`) {
			t.Errorf("%s: got %s want %s", c.rel, got, c.want)
		}
	}
	if r, ok := servedRel(filepath.Join(served, "morning", "today.html")); !ok || r != "morning/today.html" {
		t.Errorf("servedRel %q %v", r, ok)
	}
	if _, ok := servedRel(filepath.Join(t.TempDir(), "x.html")); ok {
		t.Error("outside served must not count")
	}
}

// Failed before --served-rel: out outside the served dir (Cortana's staging file) got no rewrite, so the absolute
// docket.example.test link stayed and was dead on the phone.
func TestRenderServedRelFlagRewritesStagedPage(t *testing.T) {
	t.Setenv("PAGE_SERVED", t.TempDir())
	dir := t.TempDir()
	spec := filepath.Join(dir, "s.json")
	ex := strings.Replace(string(doc.ExampleSpec()), `"tiles": [`, `"stats": [{"value":"1","label":"x","href":"https://docket.example.test/inbox.html"}], "tiles": [`, 1)
	if !strings.Contains(ex, "docket.example.test/inbox.html") {
		t.Fatal("example spec has no stats array to inject into")
	}
	os.WriteFile(spec, []byte(ex), 0o644)
	out := filepath.Join(dir, "out.html")
	if err := run([]string{"render", spec, "-o", out, "--served-rel", "morning/today.html"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if !strings.Contains(string(b), `href="../inbox.html"`) || strings.Contains(string(b), `href="https://docket.example.test`) {
		t.Errorf("staged page not rewritten: %.300s", b)
	}
}

// Failed before the split: query and fragment went through filepath.Rel (".." cleaned, "//" collapsed) and /docs/
// lost its trailing slash.
func TestRelFromKeepsQueryFragmentAndSlash(t *testing.T) {
	for _, c := range []struct{ target, want string }{
		{"inbox.html?back=https://x.com/a/../b#k", "../inbox.html?back=https://x.com/a/../b#k"},
		{"docs/", "../docs/"},
		{"docs/x.html#top", "../docs/x.html#top"},
	} {
		if got := relFrom("morning/today.html", c.target); got != c.want {
			t.Errorf("%s: got %s want %s", c.target, got, c.want)
		}
	}
}

// Failed before: a string inside <script> that looks like an anchor was rewritten too.
func TestFixDocketLinksSkipsScript(t *testing.T) {
	in := `<script>var h='<a href="https://docket.example.test/x.html">z</a>'</script><a href="https://docket.example.test/x.html">l</a>`
	got := string(fixDocketLinks([]byte(in), "morning/today.html", t.TempDir(), t.TempDir()))
	want := `<script>var h='<a href="https://docket.example.test/x.html">z</a>'</script><a href="../x.html">l</a>`
	if got != want {
		t.Errorf("got %s", got)
	}
}

// Failed before the check: --served-rel took an absolute path or one that cleans to "..", and rewrote links as if the page lived outside the served dir.
func TestRenderServedRelRejectsEscapes(t *testing.T) {
	t.Setenv("PAGE_SERVED", t.TempDir())
	dir := t.TempDir()
	spec := filepath.Join(dir, "s.json")
	os.WriteFile(spec, doc.ExampleSpec(), 0o644)
	for _, bad := range []string{"/etc/x.html", "..", "../x.html", "a/../../x.html"} {
		if err := run([]string{"render", spec, "-o", filepath.Join(dir, "o.html"), "--served-rel", bad}); err == nil {
			t.Errorf("--served-rel %q accepted", bad)
		}
	}
}
