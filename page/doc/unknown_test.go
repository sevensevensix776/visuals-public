package doc

import (
	"strings"
	"testing"
)

// An unknown ':::' name shows the failure box with its source, escaped; code fences and known names do not.
func TestUnknownBlock(t *testing.T) {
	render := func(md string) string {
		h, _ := mdBody(md)
		return h
	}
	h := render("text\n:::bogusblock\n<script>x</script>\n:::\n\nafter")
	for _, want := range []string{"dataerr", "unknown block bogusblock", ":::bogusblock\n&lt;script&gt;x&lt;/script&gt;\n:::</code>", "<p>text</p>", "<p>after</p>"} {
		if !strings.Contains(h, want) {
			t.Errorf("closed block: no %q in %s", want, h)
		}
	}
	h = render(":::bogusblock\nbody\n\n## tail")
	if !strings.Contains(h, ":::bogusblock\nbody\n\n## tail</code>") || strings.Contains(h, "<h2") {
		t.Errorf("an unclosed block keeps the rest of the file as source: %s", h)
	}
	h = render(":::more Row\n:::bogus\nx\n:::\n\nstill inside\n:::\n\noutside")
	if !strings.Contains(h, "unknown block bogus<") || strings.Index(h, "still inside") > strings.Index(h, "</details>") ||
		strings.Index(h, "outside") < 0 || strings.Contains(h, "<p>:::") {
		t.Errorf("nested in :::more: %s", h)
	}
	for _, md := range []string{"```\n:::bogusblock\nx\n:::\n```", "~~~\n:::bogusblock\n~~~", ":::more Row\n```\n:::bogusblock\n```\n:::"} {
		if h := render(md); strings.Contains(h, "dataerr") || !strings.Contains(h, ":::bogusblock") {
			t.Errorf("a code fence is untouched: %q -> %s", md, h)
		}
	}
	for _, k := range []string{"tiles", "more", "chart", "table", "query", "filters", "metrics", "timeline", "hours", "decisions", "diagram", "compare", "problems"} {
		if h := render(":::" + k + "\n:::"); strings.Contains(h, "unknown block") {
			t.Errorf("%s is a known block: %s", k, h)
		}
	}
}
