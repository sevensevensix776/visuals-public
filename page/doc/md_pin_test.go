package doc

import (
	"strings"
	"testing"
)

// `pin: dashboard` in front matter must reach the page head, where the Docket home scan reads it; no pin, no tag.
func TestRenderPinMeta(t *testing.T) {
	pinned, err := Render([]byte("---\ntitle: T\npin: dashboard\nblurb: \"A & B\"\n---\n\n# T\n\nx\n"), Options{Name: "t.md"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<meta name="docket-pin" content="dashboard">`, `<meta name="docket-blurb" content="A &amp; B">`} {
		if !strings.Contains(string(pinned), want) {
			t.Errorf("missing %s", want)
		}
	}
	plain, _ := Render([]byte("---\ntitle: T\n---\n\n# T\n\nx\n"), Options{Name: "t.md"})
	if strings.Contains(string(plain), "docket-pin") {
		t.Error("unpinned doc must carry no pin tag")
	}
}
