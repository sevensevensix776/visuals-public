package doc

import (
	"strings"
	"testing"
)

const goodDoc = `---
title: Export check
owner: Sam
status: active
updated: 2026-11-19
---

# Export check

The nightly outreach export and its flags.
It wrote 1,204 rows on 2026-11-18 and flagged 12 orgs.
Needs a yes to send the 12 to Sam.

> [!ASK]
> **What happened**: 12 orgs flagged (see ENG-548).
> **Proposal**: Send them to Sam.
> **Risk**: A founder could be mailed twice.
> **Next**: Say yes.

:::more How it runs
Nightly CSV.
:::
`

func problems(t *testing.T, doc string) string {
	t.Helper()
	var b strings.Builder
	for _, p := range CheckDoc(doc) {
		b.WriteString(p.String() + "\n")
	}
	return b.String()
}

func TestGoodDocPasses(t *testing.T) {
	if p := problems(t, goodDoc); p != "" {
		t.Fatalf("a good doc failed:\n%s", p)
	}
}

func TestBadDocsFailWithTheRightReason(t *testing.T) {
	cases := []struct{ name, doc, want string }{
		{"no front matter", strings.Replace(goodDoc, goodDoc[:strings.Index(goodDoc, "# Export")], "", 1), "no front matter"},
		{"missing owner", strings.Replace(goodDoc, "owner: Sam\n", "", 1), `missing "owner"`},
		{"bad date", strings.Replace(goodDoc, "2026-11-19", "yesterday", 1), "not YYYY-MM-DD"},
		{"bad status", strings.Replace(goodDoc, "status: active", "status: wip", 1), "status"},
		{"two H1", goodDoc + "\n# Another\n", "2 level-1 headings"},
		{"two-line short version", strings.Replace(goodDoc, "Needs a yes to send the 12 to Sam.\n", "", 1), "exactly 3"},
		{"four-line short version", strings.Replace(goodDoc, "Needs a yes", "Extra line.\nNeeds a yes", 1), "exactly 3"},
		{"short version is a heading", strings.Replace(goodDoc, "The nightly outreach export and its flags.\nIt wrote 1,204 rows on 2026-11-18 and flagged 12 orgs.\nNeeds a yes to send the 12 to Sam.\n", "## Why\n", 1), "exactly 3"},
		{"ask without Risk", strings.Replace(goodDoc, "> **Risk**: A founder could be mailed twice.\n", "", 1), "missing the label **Risk**"},
		{"ask out of order", strings.Replace(strings.Replace(goodDoc, "> **Proposal**: Send them to Sam.\n", "", 1), "> **Next**: Say yes.", "> **Next**: Say yes.\n> **Proposal**: Send them.", 1), "out of order"},
		{"unclosed more", strings.Replace(goodDoc, "Nightly CSV.\n:::\n", "Nightly CSV.\n", 1), "never closed"},
		{"stray close", goodDoc + ":::\n", "closes nothing"},
		{"long doc without more", strings.Replace(goodDoc, ":::more How it runs\nNightly CSV.\n:::\n", strings.Repeat("A detail line.\n\n", 70), 1), "no :::more block"},
	}
	for _, c := range cases {
		if p := problems(t, c.doc); !strings.Contains(p, c.want) {
			t.Errorf("%s: want a problem containing %q, got:\n%s", c.name, c.want, p)
		}
	}
}

func TestStatusListAcceptsCurrentAndHistory(t *testing.T) {
	for _, s := range []string{"draft", "active", "current", "decided", "shipped", "superseded", "history"} {
		doc := strings.Replace(goodDoc, "status: active", "status: "+s, 1)
		if p := problems(t, doc); p != "" {
			t.Errorf("status %q should pass, got:\n%s", s, p)
		}
	}
	if p := problems(t, strings.Replace(goodDoc, "status: active", "status: wip", 1)); !strings.Contains(p, "history") {
		t.Errorf("status wip should fail and list the allowed values, got:\n%s", p)
	}
}

func TestFencedCodeIsNotParsedForStructure(t *testing.T) {
	doc := strings.Replace(goodDoc, "Nightly CSV.", "```\n# not a heading\n:::more x\n```\nNightly CSV.", 1)
	if p := problems(t, doc); p != "" {
		t.Fatalf("a fenced block changed the result:\n%s", p)
	}
}

func TestOptionalAskLabelsPass(t *testing.T) {
	doc := strings.Replace(goodDoc, "> [!ASK]\n", "> [!ASK]\n> **Question:** Send the 12 to Sam?\n> **Who:** Sam\n> **When:** today\n", 1)
	if p := problems(t, doc); p != "" {
		t.Fatalf("optional Question/Who/When failed the check:\n%s", p)
	}
}

// A query doc passes when its source is listed and every query= names a block; each break is caught.
func TestCheckQueries(t *testing.T) {
	q := strings.Replace(goodDoc, "updated: 2026-11-19\n", "updated: 2026-11-19\nsources: cwlogs\n", 1) +
		"\n:::query per-day source=cwlogs\nSELECT 1 AS n\n:::\n\n:::chart bar query=per-day\n:::\n"
	if p := problems(t, q); p != "" {
		t.Fatalf("a good query doc failed:\n%s", p)
	}
	cases := []struct{ name, doc, want string }{
		{"source not listed", strings.Replace(q, "sources: cwlogs\n", "", 1), `uses source "cwlogs", which the front matter does not list`},
		{"unknown query", strings.Replace(q, "query=per-day", "query=perday", 1), "query=perday: no :::query perday"},
		{"no SQL", strings.Replace(q, "SELECT 1 AS n\n", "", 1), "per-day has no SQL"},
		{"unclosed query", strings.Replace(q, "SELECT 1 AS n\n:::\n", "SELECT 1 AS n\n", 1), "never closed"},
	}
	for _, c := range cases {
		if p := problems(t, c.doc); !strings.Contains(p, c.want) {
			t.Errorf("%s: want a problem containing %q, got:\n%s", c.name, c.want, p)
		}
	}
}

func TestCheckDocMermaid(t *testing.T) {
	for _, fence := range []string{"```mermaid", "~~~ mermaid"} {
		bad := goodDoc + "\n" + fence + "\nflowchart TD\n  A --> B\n" + fence[:3] + "\n"
		ps := CheckDoc(bad)
		if Errors(ps) != 1 || !strings.Contains(problems(t, bad), "line 24: a mermaid code block") {
			t.Errorf("%s: %v", fence, ps)
		}
	}
	// D2 passes, a quoted example inside a longer fence passes, and :::diagram mermaid only warns.
	ok := goodDoc + "\n:::diagram d2\na -> b\n:::\n\n````md\n```mermaid\n```\n````\n"
	if ps := CheckDoc(ok); len(ps) != 0 {
		t.Errorf("passing doc: %v", ps)
	}
	warn := goodDoc + "\n:::diagram mermaid\nflowchart TD\n:::\n"
	if ps := CheckDoc(warn); Errors(ps) != 0 || !strings.Contains(problems(t, warn), "warning: :::diagram mermaid") {
		t.Errorf("warning doc: %v", ps)
	}
}
