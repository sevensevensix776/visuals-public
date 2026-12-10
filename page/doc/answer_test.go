package doc

import (
	"strings"
	"testing"
)

const askSpec = `{"v":1,"title":"T","heading":"H","sections":[{"heading":"D","kind":"decisions","items":[
{"title":"With","pick":"Yes","example":["\u0060a\u0060"],"ask":{"name":"cortana-builder","id":"o-test-1","options":["Yes","No"]}},
{"title":"Without","pick":"Yes","example":["\u0060a\u0060"]}]}]}`

// A decision button is a link into the Cortana app. The page holds no write path: no token, relay, POST or copy fallback.
func TestSpecAskButtonsAreCortanaLinks(t *testing.T) {
	s, err := ParseSpec([]byte(askSpec))
	if err != nil {
		t.Fatal(err)
	}
	h, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<a class="rbtn yes" href="cortana://decision/cortana-builder/o-test-1?pick=1">Yes</a>`,
		`<a class="rbtn" href="cortana://decision/cortana-builder/o-test-1?pick=2">No</a>`,
		`<a class="rbtn" href="cortana://decision/cortana-builder/o-test-1">Something else</a>`,
	} {
		if !strings.Contains(string(h), want) {
			t.Errorf("missing %s", want)
		}
	}
	if n := strings.Count(string(h), askBlockMarker+` `); n != 1 {
		t.Errorf("%d ask blocks, want 1", n)
	}
	for _, bad := range []string{`answer-token`, `/api/answer`, `fetch(`, `data-choice`, `data-other`, `Relay down`, `domain-sessions answer`, `<textarea`} {
		if strings.Contains(string(h), bad) {
			t.Errorf("page still holds %q", bad)
		}
	}
}

func TestNoAskNoLinks(t *testing.T) {
	s, _ := ParseSpec([]byte(`{"v":1,"title":"T","heading":"H","sections":[{"heading":"D","kind":"decisions","items":[{"title":"x","pick":"y","example":["\u0060a\u0060"]}]}]}`))
	h, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(h), "cortana://") || strings.Contains(string(h), askBlockMarker+` `) {
		t.Error("page without asks has a decision link")
	}
}

func TestDecisionURL(t *testing.T) {
	for _, c := range []struct {
		name, id string
		pick     int
		want     string
	}{
		{"home", "o-1-ab12", 2, "cortana://decision/home/o-1-ab12?pick=2"},
		{"home", "o-1", 0, "cortana://decision/home/o-1"},
		{"home", "o-1", 10, "cortana://decision/home/o-1"},
		{"a/b", "o?1", 1, "cortana://decision/a%2Fb/o%3F1?pick=1"},
	} {
		if got := decisionURL(c.name, c.id, c.pick); got != c.want {
			t.Errorf("decisionURL(%q,%q,%d) = %q, want %q", c.name, c.id, c.pick, got, c.want)
		}
	}
}

const askMD = "# T\n\n> [!ASK]\n> **What happened**: a.\n> **Proposal**: b.\n> **Risk**: c.\n> **Next**: d.\n"

func TestMdOrderLine(t *testing.T) {
	h, err := RenderMarkdownFrom(askMD+"> Order: cortana-builder o-1\n", "t.md", "/tmp/t.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="cortana://decision/cortana-builder/o-1?pick=1"`, `href="cortana://decision/cortana-builder/o-1"`} {
		if !strings.Contains(string(h), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(string(h), "Order:") {
		t.Error("Order line shown")
	}
	h, _ = RenderMarkdown(askMD, "t.md")
	if strings.Contains(string(h), `cortana://`) || strings.Contains(string(h), `data-name="`) {
		t.Error("no Order line must stay copy-only")
	}
}

func TestAskCheck(t *testing.T) {
	s, _ := ParseSpec([]byte(`{"v":1,"title":"T","heading":"H","sections":[{"heading":"D","kind":"decisions","items":[{"title":"x","pick":"y","example":["\u0060a\u0060"],"ask":{"name":"","id":"","options":[]}}]}]}`))
	if n := len(s.Check()); n != 3 {
		t.Errorf("%d errors, want 3: %v", n, s.Check())
	}
}

// A copied reply names the doc and the decision, so a paste in chat says what it answers (2026-11-20).
func TestAskCopyNamesDoc(t *testing.T) {
	src := "---\ntitle: ADV check\n---\n\n# ADV check\n\n> [!ASK]\n> **Question:** Pull the **older** versions?\n> **What happened**: a.\n> **Proposal**: b.\n> **Risk**: c.\n> **Next**: d.\n"
	h, err := RenderMarkdownFrom(src, "x.md", "/tmp/docs/x.md")
	if err != nil {
		t.Fatal(err)
	}
	want := `data-copy="Doc: ADV check — /tmp/docs/x.md` + "\n" + `Decision 1 (Pull the older versions?): yes"`
	if !strings.Contains(string(h), want) {
		t.Errorf("copy text missing doc and decision; want %q", want)
	}
	h, _ = RenderMarkdown(askMD, "t.md")
	if !strings.Contains(string(h), `data-copy="Doc: T`) {
		t.Error("H1 fallback title not used")
	}
}

// choices lets the pick be the first link without renumbering: link 1 names option 2 here.
func TestAskChoicesKeepTheNumbers(t *testing.T) {
	row := specAskRow(&Ask{Name: "manager", ID: "o-1", Options: []string{"Yes, with allow rules", "Leave it off"}, Choices: []int{2, 1}})
	if !strings.Contains(row, `class="rbtn yes" href="cortana://decision/manager/o-1?pick=2">Yes, with allow rules`) || !strings.Contains(row, `?pick=1">Leave it off`) {
		t.Fatalf("first link must name option 2: %s", row)
	}
	s, _ := ParseSpec([]byte(`{"v":1,"title":"T","heading":"H","sections":[{"heading":"D","kind":"decisions","items":[{"title":"x","pick":"y","ask":{"name":"a","id":"b","options":["p","q"],"choices":[1,1]}}]}]}`))
	found := false
	for _, e := range s.Check() {
		found = found || strings.Contains(e, "ask.choices")
	}
	if !found {
		t.Fatalf("duplicate choices must be refused: %v", s.Check())
	}
}
