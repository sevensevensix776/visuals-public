package doc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A reference that is not a picture or clip (a script address, another kind of file, a missing file) fails the block
// with its source shown; it never becomes markup.
func TestCompareRefs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a b.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"before: javascript:alert(1)", "before: file:///etc/hosts", "before: notes.txt",
		"before: gone.png", "clip: a%20b.png", "before: a%20b.png\nbefore: a%20b.png", `clip: data:text/html,x`} {
		out, err := Render([]byte("# T\n\n:::compare\n"+bad+"\n:::\n"), Options{Dir: dir})
		if err != nil || !strings.Contains(string(out), "<b>Unknown.</b>") || strings.Contains(string(out), `class="shot cmp"`) {
			t.Errorf("%q was drawn (%v)", bad, err)
		}
	}
	out, err := Render([]byte("# T\n\n:::compare \"><script>x</script>\nbefore: a%20b.png\nafter: https://x.test/a?b=1&c=\"d\n:::\n"), Options{Dir: dir})
	if err != nil || !strings.Contains(string(out), `src="a%20b.png"`) || strings.Contains(string(out), "<script>x") || strings.Contains(string(out), `c="d`) {
		t.Fatalf("a good pair, escaped: %v", err)
	}
}

// The phone flip (switch, style, script) is a PAGE_NEXT preview: absent without the flag, present once per page with it.
func TestCompareFlipOnlyWithNext(t *testing.T) {
	src := []byte("# T\n\n:::compare A\nbefore: https://x.test/a.png\nafter: https://x.test/b.png\n:::\n\n:::compare B\nbefore: https://x.test/c.png\nafter: https://x.test/d.png\n:::\n")
	t.Setenv("PAGE_NEXT", "")
	off, err := Render(src, Options{})
	if err != nil || strings.Contains(string(off), "cmp-sw") || strings.Contains(string(off), "cmp-flip") {
		t.Fatalf("flip markup without PAGE_NEXT (%v)", err)
	}
	t.Setenv("PAGE_NEXT", "1")
	on, err := Render(src, Options{})
	s := string(on)
	if err != nil || strings.Count(s, `class="cmp-sw"`) != 2 || strings.Count(s, `id="cmp-flip-script"`) != 1 || !strings.Contains(s, `aria-pressed="true">After`) {
		t.Fatalf("flip markup with PAGE_NEXT (%v)", err)
	}
}
