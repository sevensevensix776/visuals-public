package doc

import (
	"strings"
	"testing"
)

// The block form: one label per line, bullets under it. Question is the headline, "Decision" the title,
// every label its own row, the Next row emphasized with the quoted reply words as a copyable chip.
const askBlock = `> [!ASK]
> **Question:** Build shared team skills?
> **Who:** Sam
> **What happened**
> - Acme's Studio shares skills (30:49).
> - Ana's check-in method is not reusable by Leo.
> **Proposal**
> - Add a team_skills store.
> - Seed five skills.
> **Risk**: A bad skill spreads fast. Cost: about 2 days.
> **Next**: Say "build skills" and I file the order.
`

func TestMdAskBlockFormRows(t *testing.T) {
	out, _ := mdBody(askBlock)
	wantAll(t, out,
		`<div class="meta"><span class="k">Decision · Sam</span></div>`,
		`<div class="q">Build shared team skills?</div>`,
		`<div class="r"><span class="k">What happened</span><div><div class="v"><ul><li>Acme&#39;s Studio shares skills (30:49).</li><li>Ana&#39;s check-in method is not reusable by Leo.</li></ul></div></div></div>`,
		`<span class="k">Proposal</span>`, `<li>Add a team_skills store.</li><li>Seed five skills.</li>`,
		// a one-line value with two sentences becomes two bullets
		`<span class="k">Risk</span><div><div class="v"><ul><li>A bad skill spreads fast.</li><li>Cost: about 2 days.</li></ul>`,
		`<div class="r next"><span class="k">Next</span>`,
		`<button type="button" class="rbtn chip" data-copy="1 build skills" title="Copy this reply">build skills</button>`)
	if strings.Contains(out, `class="pick"`) {
		t.Errorf("pick pill left in:\n%s", out)
	}
}

// The inline form (the Acme doc as first written): the bare [!ASK] ... [/!ASK] with every label in one
// paragraph must give the same card as the block form, not raw text.
func TestMdAskInlineFormMakesTheSameCard(t *testing.T) {
	inline := "before\n\n[!ASK]\n**Question:** Ship today? **What happened**: The export wrote 1,204 rows. Two failed. **Proposal**: Ship it. **Risk**: Low. **Next**: Say \"ship\" and I send.\n[/!ASK]\n\nafter"
	out, _ := mdBody(inline)
	wantAll(t, out, `<div class="q">Ship today?</div>`,
		`<span class="k">What happened</span><div><div class="v"><ul><li>The export wrote 1,204 rows.</li><li>Two failed.</li></ul>`,
		`<span class="k">Proposal</span><div><div class="v">Ship it.</div>`, `<span class="k">Risk</span>`,
		`class="rbtn chip" data-copy="1 ship"`, "<p>before</p>", "<p>after</p>")
	for _, bad := range []string{"[!ASK]", "[/!ASK]", "**What happened**", "<p>**"} {
		if strings.Contains(out, bad) {
			t.Errorf("raw text %q leaked:\n%s", bad, out)
		}
	}
	one, _ := mdBody("[!ASK] **What happened**: a. **Proposal**: b. **Risk**: c. **Next**: d. [/!ASK]")
	wantAll(t, one, `<div class="ask"><div class="n">1</div>`)
	quoted, _ := mdBody("> [!ASK]\n> **Question:** Q? **What happened**: a. **Proposal**: b. **Risk**: c. **Next**: d.")
	wantAll(t, quoted, `<div class="q">Q?</div>`, `<span class="k">Next</span>`)
}

func TestMdAskNoQuestionHeadlineIsFirstProposalSentence(t *testing.T) {
	out, _ := mdBody("> [!ASK]\n> **What happened**: a.\n> **Proposal**: Ship it today. Then watch the logs.\n> **Risk**: c.\n> **Next**: d.")
	wantAll(t, out, `<div class="q">Ship it today.</div>`, `<span class="k">Proposal</span><div><div class="v">Then watch the logs.</div>`)
	if strings.Count(out, "Ship it today") != 1 {
		t.Errorf("headline sentence shown twice:\n%s", out)
	}
	one, _ := mdBody("> [!ASK]\n> **What happened**: a.\n> **Proposal**: b.\n> **Risk**: c.\n> **Next**: d.")
	if strings.Contains(one, `<span class="k">Proposal</span>`) || !strings.Contains(one, `<div class="q">b.</div>`) {
		t.Errorf("one-sentence Proposal must be the headline only:\n%s", one)
	}
	missing, _ := mdBody("> [!ASK]\n> **What happened**: a.\n> **Proposal**: b.\n> **Next**: d.")
	wantAll(t, missing, `<div class="callout ask"><div class="co-h">Ask</div>`)
}

func TestAskSentencesKeepsAbbreviationsAndCode(t *testing.T) {
	got := askSentences("Use e.g. the cache. Then run `a. B` twice (about 1.5 days). Done.")
	want := []string{"Use e.g. the cache.", "Then run `a. B` twice (about 1.5 days).", "Done."}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q want %q", got, want)
	}
}

// The header shows status, updated and owner (small). use_when, area, kind and last_updated stay in the front
// matter for agents and are not drawn.
func TestMdHeaderShowsOnlyStatusUpdatedOwner(t *testing.T) {
	src := "---\ntitle: Quarterly review\nowner: claude\nstatus: draft\nupdated: 2026-11-12\narea: agent-tooling\nkind: note\nuse_when: planning\nlast_updated: 2026-11-12\n---\n# Quarterly review\n\nbody\n"
	got := mdPage(t, src)
	strip := got[strings.Index(got, `<div class="md-fm">`):]
	strip = strip[:strings.Index(strip, "</div>")]
	wantAll(t, strip, "<b>status</b>draft", "<b>updated</b>2026-11-12", `<span class="own"><b>owner</b>claude</span>`)
	for _, bad := range []string{"use_when", "planning", "area", "kind", "last_updated", "title", "Quarterly"} {
		if strings.Contains(strip, bad) {
			t.Errorf("header shows %q: %s", bad, strip)
		}
	}
	only := mdPage(t, "---\nlast_updated: 2026-11-12\n---\n# T\n")
	wantAll(t, only, "<b>last updated</b>2026-11-12")
	none := mdPage(t, "---\nuse_when: x\n---\n# T\n")
	if strings.Contains(none, `<div class="md-fm">`) {
		t.Errorf("empty header drawn:\n%s", none)
	}
}

func TestCheckWarnsOnInlineAskAndLongShortVersion(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", 70))
	doc := "---\ntitle: T\nowner: o\nstatus: draft\nupdated: 2026-11-24\n---\n# T\n" + long + "\nline two\nline three\n\n[!ASK]\n**Question:** Q? **What happened**: a. **Proposal**: b. **Risk**: c. **Next**: d.\n[/!ASK]\n"
	probs := CheckDoc(doc)
	var msgs []string
	for _, p := range probs {
		msgs = append(msgs, p.String())
	}
	all := strings.Join(msgs, "\n")
	wantAll(t, all, "warning: short-version line is 70 words", "use bullets", "warning: inline [!ASK]", "warning: [!ASK] has several labels")
	if n := Errors(probs); n != 0 {
		t.Errorf("warnings must not fail the check, got %d error(s):\n%s", n, all)
	}
	bad := CheckDoc(strings.Replace(doc, "**Risk**: c. ", "", 1))
	if Errors(bad) != 1 || !strings.Contains(bad[len(bad)-1].String()+bad[0].String(), "missing the label **Risk**") {
		t.Errorf("a missing label must still fail: %v", bad)
	}
	good := CheckDoc("---\ntitle: T\nowner: o\nstatus: draft\nupdated: 2026-11-24\n---\n# T\n- one\n- two\n- three\n\n" + askBlock + "\n")
	if len(good) != 0 {
		t.Errorf("a bulleted short version and a block ASK must be clean, got %v", good)
	}
}
