package doc

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"visuals/page/tokens"
)

// page css must be the renderer's real stylesheet, self-contained: the same bytes Render embeds.
func TestCSSIsTheRenderersStylesheet(t *testing.T) {
	fakeFontDir(t)
	css, err := buildCSS()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"data:font/ttf;base64,", "prefers-color-scheme: dark", `:root[data-theme="dark"]`, ".gcard", ".md-jsx", ".fig"} {
		if !strings.Contains(css, want) {
			t.Errorf("stylesheet missing %q", want)
		}
	}
	if strings.Contains(css, "url(http") {
		t.Error("stylesheet must not load anything from a URL")
	}
	if page := string(mustRender(t, exampleSpec(t))); !strings.Contains(page, css) {
		t.Error("rendered page does not embed the exact stylesheet `page css` prints")
	}
}

func TestMarkdownPage(t *testing.T) {
	src := "---\ntitle: Weekly plan\nstatus: active\n---\n# Weekly plan\n\nSome **bold**, `code <b>` and [a link](https://example.com) and [bad](javascript:alert(1)).\n\n<Figure src=\"a.png\"\n  caption=\"x\" />\n\n```go\nif a < b { return \"<script>\" }\n```\n\n| Name | Count |\n|---|---|\n| one | 1 |\n| two | 2 |\n\n- top\n  - nested\n- next\n\n<script>alert(1)</script>\n"
	b, err := RenderMarkdown(src, "plan.md")
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{
		"<title>Weekly plan</title>",
		`<span><b>status</b>active</span>`,                                        // front matter header
		`<div class="md-jsx">Figure: x</div>`,                                     // JSX as one plain box: the component name and its caption, never its markup
		"<pre><code>if a &lt; b { return &#34;&lt;script&gt;&#34; }</code></pre>", // fenced code, escaped
		"<table><thead><tr><th>Name</th><th>Count</th></tr></thead><tbody><tr><td>one</td><td>1</td></tr>",
		"<b>bold</b>", "<code>code &lt;b&gt;</code>",
		`<a href="https://example.com"`,
		"<ul><li>top<ul><li>nested</li></ul></li><li>next</li></ul>",
		"prefers-color-scheme: dark",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output", want)
		}
	}
	if strings.Contains(out, `href="javascript`) {
		t.Error("javascript: link was rendered as a link")
	}
	if strings.Contains(out, "<script>alert") {
		t.Error("raw HTML in the Markdown reached the page")
	}
}

func TestFigureAndPrintSize(t *testing.T) {
	spec := `{"v":1,"title":"Chart Page","heading":"H","print_size":"8.5in 14.8in","sections":[{"heading":"Chart","kind":"figure","src":"c.png","alt":"A chart","caption":"Fig **1**"}]}`
	s, err := ParseSpec([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	out := string(mustRender(t, s))
	for _, want := range []string{`<img src="c.png" alt="A chart">`, "<figcaption>Fig <b>1</b></figcaption>", "@page{size:8.5in 14.8in", "calc(14.8in - 3.2in)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	s.PrintSize = "big"
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "print_size") {
		t.Errorf("bad print_size not rejected: %q", errs)
	}
	s.PrintSize = ""
	s.Sections[0].Src = ""
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "sections[0].src") {
		t.Errorf("empty src not rejected: %q", errs)
	}
}

// A multi-line component whose inner markup has its own "/>" (an <svg> with <rect .../>) and blank lines stays one
// box: the block ends at its closing tag, not at the first inner "/>" or blank line (the blog draft leaked SVG).
func TestMarkdownJSXBlockRunsToClosingTag(t *testing.T) {
	src := "<Figure label=\"L\" caption=\"Cap\">\n  <svg>\n    <rect x=\"1\"/>\n\n    <text>Hi</text>\n  </svg>\n</Figure>\n\nAfter.\n"
	out, _ := mdBody(src)
	if !strings.Contains(out, `<div class="md-jsx">Figure: Cap</div>`) || strings.Contains(out, "&lt;rect") || strings.Contains(out, "<p>&lt;text") {
		t.Fatalf("component did not render as one box:\n%s", out)
	}
	if !strings.Contains(out, "<p>After.</p>") {
		t.Fatalf("text after the component is missing:\n%s", out)
	}
}

// A personal page (brand "family") shows the family seal and the navy/gold accents, never the 776 mark;
// an unknown brand is refused.
func TestFamilyBrand(t *testing.T) {
	dir := t.TempDir()
	png := filepath.Join(dir, "seal-fixture.png")
	if out, err := exec.Command("sips", "-s", "format", "png", "-z", "8", "8", "/System/Library/CoreServices/CoreTypes.bundle/Contents/Resources/GenericDocumentIcon.icns", "--out", png).CombinedOutput(); err != nil {
		t.Skipf("sips unavailable: %v %s", err, out)
	}
	t.Setenv("PAGE_FAMILY_SEAL", png)
	s, err := ParseSpec([]byte(`{"v":1,"title":"Home","heading":"Home","brand":"family","sections":[{"heading":"A","kind":"list","items":["one"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	if !strings.Contains(h, `class="mark seal"`) || !strings.Contains(h, "#072357") || strings.Contains(h, `<svg class="mark"`) {
		t.Fatal("family page must show the seal and navy accent, not the 776 mark")
	}
	bad, _ := ParseSpec([]byte(`{"v":1,"title":"x","heading":"x","brand":"acme","sections":[{"heading":"A","kind":"list","items":["one"]}]}`))
	if bad == nil {
		return // the parser itself refused the brand
	}
	if _, err := RenderSpec(bad); err == nil {
		t.Fatal("unknown brand must be refused")
	}
}

// The receipt kind draws dotted-leader lines; the total line carries .sum; a row without a label is refused.
func TestReceiptSection(t *testing.T) {
	s, err := ParseSpec([]byte(`{"v":1,"title":"Bills","heading":"Bills","sections":[{"heading":"November","kind":"receipt","items":[` +
		`{"label":"Electric","value":"$82.10","note":"due Dec 3"},{"label":"Total","value":"$82.10","sum":true}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	for _, want := range []string{`<div class="rcpt">`, `<span>Electric <small>due Dec 3</small></span><i></i><b>$82.10</b>`, `class="rl sum"`} {
		if !strings.Contains(h, want) {
			t.Fatalf("receipt output lacks %q", want)
		}
	}
	bad, err := ParseSpec([]byte(`{"v":1,"title":"x","heading":"x","sections":[{"heading":"A","kind":"receipt","items":[{"label":" ","value":"1"}]}]}`))
	if err == nil && len(bad.Check()) == 0 {
		t.Fatal("a receipt row with no label must be refused")
	}
	// page md: the fenced block gives the same lines.
	m := renderBlocks([]block{mdReceipt([]string{"Water | $40 | autopay", "Total | $40 {sum}"})}, &mdState{})
	if !strings.Contains(m, `<div class="rl sum"><span>Total</span><i></i><b>$40</b>`) || !strings.Contains(m, `<small>autopay</small>`) {
		t.Fatalf("md receipt: %s", m)
	}
}

// A family page ends its headline and its section headings with a gold full stop; a work page does not.
func TestFamilyFullStop(t *testing.T) {
	dir := t.TempDir()
	png := filepath.Join(dir, "mark.png")
	if out, err := exec.Command("sips", "-s", "format", "png", "-z", "8", "8", "/System/Library/CoreServices/CoreTypes.bundle/Contents/Resources/GenericDocumentIcon.icns", "--out", png).CombinedOutput(); err != nil {
		t.Skipf("sips unavailable: %v %s", err, out)
	}
	t.Setenv("PAGE_FAMILY_MARK", png)
	spec := func(brand string) string {
		s, err := ParseSpec([]byte(`{"v":1,"title":"Home","heading":"Home money.","brand":"` + brand + `","sections":[{"heading":"Bills","kind":"list","items":["one"]}]}`))
		if err != nil {
			t.Fatal(err)
		}
		out, err := RenderSpec(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	fam := spec("family")
	if !strings.Contains(fam, `<h1>Home money<i class="fs">.</i></h1>`) || !strings.Contains(fam, `<h2><span>Bills<i class="fs">.</i></span>`) {
		t.Fatal("family headline and headings need the gold full stop (one stop, not two)")
	}
	if w := spec(""); strings.Contains(w, `class="fs"`) || !strings.Contains(w, "<h1>Home money.</h1>") {
		t.Fatal("work pages keep the plain heading")
	}
}

func TestMdFamilyBrand(t *testing.T) {
	t.Setenv("PAGE_FAMILY_SEAL", "")
	out, err := RenderMarkdown("---\ntitle: Bills\nbrand: family\n---\n# Bills\n\nHello.\n", "x.md")
	if err != nil {
		t.Skipf("family mark not available here: %v", err)
	}
	if !strings.Contains(string(out), familyCSS) {
		t.Fatal("brand: family must add the family CSS")
	}
	if strings.Contains(string(out), "<b>brand</b>") {
		t.Fatal("brand key must not show in the front-matter strip")
	}
}

// Phase 2 (the one-renderer plan): theme: 776 | house names the look. In a spec it folds into Brand; in front matter
// an unknown theme is refused, never ignored.
func TestThemeKey(t *testing.T) {
	s, err := ParseSpec([]byte(`{"v":1,"title":"Home","heading":"Home","theme":"house","sections":[{"heading":"A","kind":"list","items":["one"]}]}`))
	if err != nil || s.Brand != "family" {
		t.Fatalf("spec theme house must mean brand family: %v %+v", err, s)
	}
	s, err = ParseSpec([]byte(`{"v":1,"title":"Home","heading":"Home","theme":"776","brand":"family","sections":[{"heading":"A","kind":"list","items":["one"]}]}`))
	if err != nil || s.Brand != "" {
		t.Fatalf("spec theme 776 must win over brand: %v %+v", err, s)
	}
	if _, err := ParseSpec([]byte(`{"v":1,"title":"x","heading":"x","theme":"blue","sections":[{"heading":"A","kind":"list","items":["one"]}]}`)); err == nil {
		t.Fatal("spec theme blue must be refused")
	}
	if _, err := Render([]byte("---\ntheme: blue\n---\n# x\n"), Options{}); err == nil {
		t.Fatal("front matter theme blue must be refused")
	}
}

// The dark block comes from tokens/house.json; theme/776.json (read by infographic, diagram-gen) must agree.
func TestHouseDarkMatches776Theme(t *testing.T) {
	th, err := loadTheme()
	if err != nil {
		t.Fatal(err)
	}
	h := tokens.MustHouse()
	for css, key := range map[string]string{"--bg": "ink", "--panel": "panel", "--fg": "paper", "--body": "body", "--muted": "muted", "--line": "line", "--accent": "accent", "--accent-ink": "lavender"} {
		if got := h.Dark.Get(css); got != th.Colors[key] {
			t.Errorf("house.dark %s = %q, theme/776.json colors.%s = %q: change both", css, got, key, th.Colors[key])
		}
	}
}

// With no font installed the page has no @font-face and no data: font, and falls back to the system stack.
func TestNoFontNoFontFace(t *testing.T) {
	css, err := buildCSS()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(css, "@font-face") || strings.Contains(css, "data:font") {
		t.Error("stylesheet embeds a font although none is installed")
	}
	if !strings.Contains(css, "Helvetica") {
		t.Error("system font fallback missing")
	}
}
