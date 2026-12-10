package doc

import (
	"strings"
	"testing"
)

// The lightbox script is on every rendered page exactly once, and the image markup is untouched
// (the script finds images at run time).
func TestLightboxOnSpecAndMarkdownPages(t *testing.T) {
	const imgTag = `<img src="a.png" alt="A shot"`
	spec := `{"v":1,"title":"Fig","heading":"H","sections":[{"heading":"F","kind":"figure","src":"a.png","alt":"A shot","caption":"Cap"}]}`
	s, err := ParseSpec([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	specHTML, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	mdHTML, err := RenderMarkdown("# T\n\n![A shot](a.png)\n", "t.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, h := range map[string]string{"spec": string(specHTML), "md": string(mdHTML)} {
		if n := strings.Count(h, `<script id="lb-script">`); n != 1 {
			t.Errorf("%s page: lightbox script count = %d, want 1", name, n)
		}
		if !strings.Contains(h, imgTag) {
			t.Errorf("%s page: image markup changed", name)
		}
		i := strings.Index(h, "<img ")
		if tag := h[i : i+strings.Index(h[i:], ">")]; strings.Contains(tag, "lb-") || strings.Contains(tag, "tabindex") {
			t.Errorf("%s page: lightbox state leaked into static markup", name)
		}
		if !strings.Contains(h, "@media print{#lb,.lb-expand{display:none!important}") {
			t.Errorf("%s page: print rule missing", name)
		}
	}
}

// A video on a generated page gets the same script (the script finds <video> at run time; the markup stays as written),
// and the script knows what to do with one.
func TestLightboxHandlesVideo(t *testing.T) {
	h, err := RenderMarkdown("# T\n\n<video src=\"clip.mp4\" controls></video>\n", "t.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(h)
	for _, want := range []string{`querySelectorAll('img,video')`, `class="lb-vid"`, `lb-expand`, `video.lb-able`} {
		if !strings.Contains(s, want) {
			t.Errorf("lightbox has no %q: videos would not open", want)
		}
	}
	if n := strings.Count(s, `<script id="lb-script">`); n != 1 {
		t.Errorf("lightbox script count = %d, want 1", n)
	}
}

// A hand-built page with no lightbox gets exactly one, before its last </body>; a page that has one is left alone;
// a fragment is left alone.
func TestInjectLightbox(t *testing.T) {
	page := []byte("<!doctype html><html><body><img src=a.png><script>var s='</body>'</script></BODY></html>")
	out := InjectLightbox(page)
	if n := strings.Count(string(out), `id="lb-script"`); n != 1 {
		t.Fatalf("script count = %d, want 1", n)
	}
	if !strings.Contains(string(out), `</script>`+"\n</BODY></html>") {
		t.Errorf("not placed before the last </body>: %s", out[len(out)-60:])
	}
	if !strings.Contains(string(out), `id="lb-style"`) || !strings.Contains(string(out), `var(--panel,`) {
		t.Error("injected page has no self-contained style with fallbacks")
	}
	again := InjectLightbox(out)
	if string(again) != string(out) {
		t.Error("second inject changed the page: not idempotent")
	}
	frag := []byte("<p>no body here</p>")
	if string(InjectLightbox(frag)) != string(frag) {
		t.Error("fragment was changed")
	}
	// a generated page already has it
	g, _ := RenderMarkdown("# T\n", "t.md")
	if string(InjectLightbox(g)) != string(g) {
		t.Error("generated page was injected twice")
	}
}
