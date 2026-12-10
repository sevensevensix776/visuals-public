package doc

import (
	"strings"
	"testing"
)

func TestInlineMarkdownLink(t *testing.T) {
	got := string(inline("Katib · [open the mockups](https://docket.example.test/docs/x.html) <b>"))
	want := `Katib · <a href="https://docket.example.test/docs/x.html" target="_blank" rel="noopener">open the mockups</a> &lt;b&gt;`
	if got != want {
		t.Fatalf("got %q", got)
	}
	if strings.Contains(string(inline("[x](javascript:alert(1))")), "<a") {
		t.Fatal("non-http link must stay text")
	}
}
