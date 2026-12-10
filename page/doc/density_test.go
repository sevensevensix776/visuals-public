package doc

import (
	"strings"
	"testing"
)

const denseHead = "---\ntitle: T\nowner: a\nstatus: draft\nupdated: 2026-12-06\n---\n# Plan\nLine one.\nLine two.\nLine three.\n\n## Must fix\n\n"

func denseCount(d string) int {
	n := 0
	for _, p := range CheckDoc(d) {
		if strings.Contains(p.Msg, "dense list item") {
			n++
		}
	}
	return n
}

// Item 2 of the AGM clips QA report, before and after (DOC-SHAPE.md "Dense list items").
func TestDensityBeforeAfter(t *testing.T) {
	before := "1. A real 776 person. `brief-today` and `brief-today-slow`: \"Host the portfolio founder dinner ... Asked by Jordan Lee\". She is on the real team (Events lead). Fix: rename her in the seed, re-record both.\n"
	after := "1. **Real 776 person on screen** — Jordan Lee (Events lead)\n   - Where: `brief-today`, `brief-today-slow`\n   - Fix: rename in the seed, re-record both\n"
	if denseCount(denseHead+before) != 1 {
		t.Error("the dense item must fail")
	}
	if n := denseCount(denseHead + after); n != 0 {
		t.Errorf("the split form must pass, got %d", n)
	}
}

func TestDensityScope(t *testing.T) {
	long := "- " + strings.Repeat("word ", 40) + "\n"
	if denseCount(denseHead+":::more Detail\n"+long+":::\n") != 0 {
		t.Error("a :::more fold may hold a long item")
	}
	if denseCount(denseHead+"```\n"+long+"```\n") != 0 {
		t.Error("a code fence is not checked")
	}
	old := strings.Replace(denseHead, "2026-12-06", "2026-11-30", 1)
	if denseCount(old+long) != 0 {
		t.Error("a doc updated before the rule date is not checked")
	}
	if denseCount(denseHead+"- one `a` `b` `c` chips\n") != 1 {
		t.Error("3 code chips must fail")
	}
}

// A verbatim quote is exempt: splitting it would change his words. A long item that only contains a quote is not.
func TestDensityQuoteExempt(t *testing.T) {
	long := strings.Repeat("word ", 40)
	if m := densityMsg("**Your words:** “" + long + "”"); m != "" {
		t.Errorf("quoted words flagged: %s", m)
	}
	if m := densityMsg("“" + long + "”"); m != "" {
		t.Errorf("bare quote flagged: %s", m)
	}
	if m := densityMsg("**Where:** " + long + " “short quote” and more"); m == "" {
		t.Error("a run-on holding a quote passed")
	}
}
