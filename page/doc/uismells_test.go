package doc

import (
	"strings"
	"testing"
)

// Each bad line is a real shape from the gist or from a Docket page; each good line must stay clean.
func TestUISmells(t *testing.T) {
	bad := map[string]string{
		"🚀 Fast performance":                                "emoji",
		"Supercharge your morning":                          "hype",
		"01 // OVERVIEW":                                    "uppercase",
		"Report is at /Users/alex/code/x/y.md":              "file path",
		"Cortana is healthy (proof: cortana doctor --json)": "proof",
		"119b2b4":             "bare sha",
		`state: {"ok": true}`: "JSON key",
	}
	for text, want := range bad {
		got := strings.Join(uiSmells("heading", text), "|")
		if !strings.Contains(got, want) {
			t.Errorf("%q: want a %q smell, got %q", text, want, got)
		}
	}
	for _, ok := range []string{"Sun Dec 6, 2026 · built 10:29 AM PT", "Night shift: 426 tasks passed", "Unlock the door", "Proof bundles", "3 decisions wait on you."} {
		if got := uiSmells("heading", ok); len(got) > 0 {
			t.Errorf("%q should be clean, got %v", ok, got)
		}
	}
}

// The check fails a doc and a spec on the same smells, and reads headings and the short version only.
func TestUISmellsInDocAndSpec(t *testing.T) {
	d := "---\ntitle: T\nowner: a\nstatus: draft\nupdated: 2026-12-06\n---\n# Plan\nSupercharge the queue.\nWhere it stands.\nWhat comes next.\n\n## ✨ Smart steps\n\nBody may say seamless and /Users/x/y freely.\n"
	ps := CheckDoc(d)
	var hype, emoji, body int
	for _, p := range ps {
		switch {
		case strings.Contains(p.Msg, "hype word"):
			hype++
		case strings.Contains(p.Msg, "emoji"):
			emoji++
		case strings.Contains(p.Msg, "Users"):
			body++
		}
	}
	if hype != 1 || emoji != 1 || body != 0 {
		t.Errorf("hype=%d emoji=%d body=%d, problems: %v", hype, emoji, body, ps)
	}
	s := &Spec{V: 1, Title: "Day", Heading: "Unleash the day", Sections: []Section{{Heading: "Ok", Kind: "list", List: []string{"x"}}}}
	if got := strings.Join(s.Check(), "\n"); !strings.Contains(got, "hype word") {
		t.Errorf("spec check should flag the heading, got %q", got)
	}
}
