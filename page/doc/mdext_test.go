package doc

import (
	"os"
	"strings"
	"testing"
)

func mdPage(t *testing.T, src string) string {
	t.Helper()
	b, err := RenderMarkdown(src, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestMdTilesBlock(t *testing.T) {
	out, _ := mdBody(":::tiles\n12 | rows exported\n3 | failures {hot}\n:::\n\nafter")
	wantAll(t, out,
		`<div class="tiles"><div class="tile"><b>12</b><span>rows exported</span></div>`,
		`<div class="tile hot"><b>3</b><span>failures</span></div></div>`, "<p>after</p>")
	if strings.Contains(out, ":::") {
		t.Errorf("fence text leaked: %s", out)
	}
}

func TestMdMoreBlockIsAccordion(t *testing.T) {
	out, _ := mdBody(":::more Why it failed\n- first **bold** point\n\n```\n:::\n```\n:::\nafter")
	wantAll(t, out, `<details><summary><span class="n">1</span><span class="t">Why it failed</span>`,
		`<div class="body"><div class="wide"><ul><li>first <b>bold</b> point</li></ul>`, `<pre><code>:::`, "</details>", "<p>after</p>")
}

const askDoc = `> [!ASK]
> **Question:** Which 5 companies pilot the chat interview?
> **Who:** Priya
> **When:** this week
> **What happened**: Phase 3 needs 5 companies. Sam named two.
> **Proposal**: Acme + Globex + 3 more. Priya names them.
> **Risk**: Slower than editing a draft.
> **Next**: Priya names the other three.

> [!ASK]
> **What happened**: 12 of 12 rows parse.
> **Proposal**: Ship it today. Then watch the logs.
> **Risk**: fails closed.
> **Next**: say yes.
`

func TestMdAskCounterResetsPerRender(t *testing.T) {
	for i := 0; i < 2; i++ {
		out, _ := mdBody(askDoc)
		if !strings.Contains(out, `<div class="n">1</div>`) || strings.Contains(out, `<div class="n">3</div>`) {
			t.Errorf("render %d did not start at 1:\n%s", i, out)
		}
	}
}

func TestMdAlertsPlainCallouts(t *testing.T) {
	out, _ := mdBody("> [!ASK]\n> Can I restart the job?\n\n> [!RISK]\n> It may **double send**.\n\n> [!DONE]\n> Shipped.\n\n> [!NOTE]\n> FYI.\n\n> a plain quote")
	wantAll(t, out, `<div class="callout ask"><div class="co-h">Ask</div><p>Can I restart the job?</p>`+"\n</div>",
		`<div class="callout risk"><div class="co-h">Risk</div><p>It may <b>double send</b>.</p>`+"\n</div>",
		`<div class="callout done">`, `<div class="callout note">`, "<blockquote><p>a plain quote</p>\n</blockquote>")
	if !strings.Contains(mdPage(t, "> [!NOTE]\n> x"), ".callout.risk") {
		t.Error("md page lacks the callout CSS")
	}
}

func TestMdHoverSameAsRender(t *testing.T) {
	out, _ := mdBody("The [[outreach export|runs nightly, see `cron` and **docs**]] job.")
	want := string(inline("[[outreach export|runs nightly, see `cron` and **docs**]]"))
	wantAll(t, out, want, `<span class="tip tip-inline"`)
	if !strings.Contains(mdPage(t, "[[a|b]]"), "document.createElement('div');pop.id='tip'") {
		t.Error("md page lacks the hover script of page render")
	}
	if o, _ := mdBody("`[[a|b]]` stays code"); strings.Contains(o, "tip-inline") {
		t.Errorf("hover made inside a code span: %s", o)
	}
}

func TestMdOrgAndAtlasLinks(t *testing.T) {
	out, _ := mdBody("Ask @org:Acme, then @org:\"Foo & Bar Capital\". Tracked in ENG-548 and [ENG-9](https://x.test/9), not `ENG-7`.")
	wantAll(t, out,
		`<a href="https://cerebro.ai/network/organizations?search=Acme" rel="noopener noreferrer">Acme</a>,`,
		`search=Foo+%26+Bar+Capital" rel="noopener noreferrer">Foo &amp; Bar Capital</a>.`,
		`<a href="https://cerebro.ai/atlas/ENG-548" rel="noopener noreferrer">ENG-548</a>`,
		`<a href="https://x.test/9" rel="noopener noreferrer">ENG-9</a>`, "<code>ENG-7</code>")
	if strings.Count(out, "atlas/ENG-") != 1 {
		t.Errorf("ENG inside a link or code span got linked: %s", out)
	}
}

func TestMdLiveMarkerShowsValueAndDateNeverRuns(t *testing.T) {
	out, _ := mdBody("Rows: <!-- live: touch /tmp/page-md-ran-this -->1,204<!-- /live · 2026-11-18 --> today.")
	wantAll(t, out, `<span class="live">1,204<small>as of 2026-11-18</small></span> today.`)
	if strings.Contains(out, "touch") || strings.Contains(out, "&lt;!--") {
		t.Errorf("command or comment text shown: %s", out)
	}
	if _, err := os.Stat("/tmp/page-md-ran-this"); err == nil {
		t.Error("the live command was run")
	}
}

// An ASK quoted inside a quote drew two bars side by side (2026-12-05, contact-contact-page: "double purple looks weird").
func TestMdQuotedAlertHasOneBar(t *testing.T) {
	out, _ := mdBody("> > [!ASK]\n> > Deploy it?")
	if strings.Contains(out, "<blockquote><div class=\"callout") {
		t.Errorf("quote bar wraps the callout: %s", out)
	}
	wantAll(t, out, `<div class="callout ask">`)
	if o, _ := mdBody("> > [!ASK]\n> > Deploy it?\n>\n> and a plain line"); !strings.Contains(o, "<blockquote>") {
		t.Errorf("a quote with other text lost its bar: %s", o)
	}
}
