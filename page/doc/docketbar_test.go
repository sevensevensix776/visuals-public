package doc

import (
	"strings"
	"testing"
)

func TestDocketBarOnlyWithNext(t *testing.T) {
	src := "# Hi\n\nrun `7 1` now\n\n```\ngo test\n```\n"
	t.Setenv("PAGE_NEXT", "1")
	on, err := RenderMarkdown(src, "x")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(on), `id="dbar-script"`); n != 1 {
		t.Fatalf("bar script count with PAGE_NEXT=1: %d, want 1", n)
	}
	if n := strings.Count(string(on), `id="dbar-style"`); n != 1 {
		t.Fatalf("bar style count: %d, want 1", n)
	}
	t.Setenv("PAGE_NEXT", "")
	off, err := RenderMarkdown(src, "x")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(off), "dbar") {
		t.Fatal("bar present without PAGE_NEXT")
	}
}

// Reading mode: the Aa toggle, its saved choice and its print rule ship inside the bar, so every PAGE_NEXT page has it.
func TestDocketBarHasReadingMode(t *testing.T) {
	tag := DocketBarTag()
	for _, want := range []string{"html.dread .md", "docket:read", "'Reading mode'", ".dprog{", "html.dread .md pre{", "@media print{html.dread", "docs(\\/|--)"} {
		if !strings.Contains(tag, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
}

// The Cmd-K panel shows when search.json was built, and warns when it is over 2 hours old.
func TestDocketBarShowsIndexStamp(t *testing.T) {
	tag := DocketBarTag()
	for _, want := range []string{"className='dstamp'", "'index built '", "7200000", "', may miss newer pages'", "built=j&&j.built"} {
		if !strings.Contains(tag, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
}

// Sections sheet: the button, the sheet, the changed dot and the Escape/focus handling ship inside the bar.
func TestDocketBarHasSectionsSheet(t *testing.T) {
	tag := DocketBarTag()
	for _, want := range []string{"h2s.length>=3", "'Sections'", ".dsec.open{display:block}", "min-height:44px", "classList.contains('dchg')", "p.tagName==='DETAILS'", "sbn.focus()", "e.key==='Escape'&&sec.classList.contains('open')"} {
		if !strings.Contains(tag, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
}

// Sticky bar, modal sheet, Docket root (phone route /docket/) and the dated stale stamp.
func TestDocketBarStickyModalRootStamp(t *testing.T) {
	tag := DocketBarTag()
	for _, want := range []string{
		"position:sticky;top:0;z-index:9990", ".md h2{scroll-margin-top:calc(40px + var(--dtabs,0px))}", "bar.getBoundingClientRect().bottom+16",
		"aria-modal", "e.key==='Tab'", "H.style.overflow='hidden'", "if(pal.classList.contains('open'))return;", "h.focus({preventScroll:true})", "'tabindex','-1'",
		"ROOT=rm?rm[1]:", "'/docket/'", "fetch(ROOT+'search.json')", "home.href=ROOT==='/'?'/':ROOT==='/docket/'?'/docket/read':ROOT+'index.html'", "var u=ROOT+", "PATH.slice(ROOT.length)",
		"age>43200000", "'Jan','Feb'",
	} {
		if !strings.Contains(tag, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
	if strings.Contains(tag, "fetch('/search.json')") || strings.Contains(tag, "home.href='/'") {
		t.Error("bar still hardcodes the root")
	}
}

// Read later: a star button saves the page's seen key to docket:later; no storage means no button.
func TestDocketBarHasReadLaterStar(t *testing.T) {
	tag := DocketBarTag()
	for _, want := range []string{"'Read later'", "docket:later", "className='dstar'", "a.unshift({u:key,t:D.title,at:Date.now()})", "a.slice(0,50)", "grp.appendChild(star);addEventListener('storage',starSet)}\ngrp.appendChild(sb)"} {
		if !strings.Contains(tag, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
}

// Search scores word-start hits, not substrings, and falls back to one typo only when strict finds under 3 pages.
func TestDocketBarSearchScoring(t *testing.T) {
	js := docketBarJS
	for _, want := range []string{"function toks(", "function ed1(", "run(false);if(out.length<3)run(true)", "p._j.indexOf(' '+w)"} {
		if !strings.Contains(js, want) {
			t.Errorf("docket bar search lost %q", want)
		}
	}
}

// Round 4 fixes: Read later list in the empty Cmd-K panel, safe storage reads, no star on Today, full-storage toast,
// Unicode word split, whole-number match for digit words.
func TestDocketBarRound4(t *testing.T) {
	js := docketBarJS
	for _, want := range []string{
		"'Remove from Read later'", "'saved '+ago(p.at)", "slice(0,8)", "head('Read later')", "li[data-i]",
		"function okU(u)", "indexOf('//')<0", "indexOf('..')<0", "isFinite(x.at)&&x.at<=now", "catch(_){v=[]}",
		"meta[name=\"docket-home-next\"]", "key==='.home-next.html'", "'Could not save: browser storage is full'",
		`/[\p{L}\p{N}]+/gu`, "'Type a word'", "function isNum(w)", "' '+w+' ')>=0",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("bar is missing %q", want)
		}
	}
	if strings.Contains(js, "À-￿") {
		t.Error("tokenizer still uses the À-￿ range")
	}
}

// Cortana's /docket route injects a sticky nav.docket-tabs at top:0; the Docket bar must stick below it, not on it.
func TestDocketBarSitsBelowCortanaTabs(t *testing.T) {
	// The bar goes after Cortana's nav (not before it) and drops its negative top margin; the browser proof is e2e/_docket-r5-regress.mjs.
	for _, m := range []string{"ctabs.after(bar)", "bar.style.marginTop=-(parseFloat(cs.paddingTop)||0)+'px'", "bar.style.top=h+'px'", "getComputedStyle(ctabs).position!=='fixed'"} {
		if !strings.Contains(docketBarJS, m) {
			t.Errorf("Docket bar lost %q: it would cover Cortana's tabs", m)
		}
	}
}

// A full-text hit shows "matches: word" built with textContent and a <mark>, never innerHTML of page text.
func TestDocketBarFullTextSnippetIsText(t *testing.T) {
	js := docketBarJS
	for _, want := range []string{"sn.appendChild(D.createTextNode('matches: '))", "mk.textContent=w", "c.m=mw"} {
		if !strings.Contains(js, want) {
			t.Errorf("snippet code lost %q", want)
		}
	}
	if i := strings.Index(js, "className='dps'"); i < 0 || strings.Contains(js[i:i+300], "innerHTML") {
		t.Error("snippet code uses innerHTML")
	}
}

func TestDocketBarReviewFixes(t *testing.T) {
	js := docketBarJS
	for name, want := range map[string]string{
		"cortana home link": `ROOT==='/docket/'?'/docket/read'`,
		"recent only docs":  `okU(key)&&md){ls(`,
		"sheet top":         `sbx.style.top=matchMedia('(min-width:641px)').matches?Math.max(44,bar.getBoundingClientRect().bottom+4)`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("%s: missing %q", name, want)
		}
	}
}

func TestPrintHasNoAir(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	src := []byte("# T\n\nbody\n")
	pr, err := Render(src, Options{Name: "t", Print: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(pr), "--sp1:4px") {
		t.Fatal("print render carries the Air stylesheet")
	}
	scr, _ := Render(src, Options{Name: "t"})
	if !strings.Contains(string(scr), "--sp1:4px") {
		t.Fatal("screen render lost Air (test cannot fail otherwise)")
	}
}

// Review #210: the bar syncs Read later and Recently read through one same-origin URL per host, and a failed call is
// silent. The browser proof is ~/code/e2e/_docket-sync.mjs (two contexts, after the Cortana deploy).
func TestDocketBarSyncsListsSilently(t *testing.T) {
	for _, want := range []string{`'/docket/.sync/lists.json'`, `'/.docket-sync/lists.json'`, `function syncMark(ok,e)`, `Lists not synced since `, `'docket:synctomb'`, `x.del`} {
		if !strings.Contains(docketBarJS, want) {
			t.Errorf("bar script lacks %s", want)
		}
	}
	// The one fetch outside search is the sync; it never targets another host.
	if strings.Contains(docketBarJS, "fetch('http") || strings.Contains(docketBarJS, `fetch("http`) {
		t.Error("bar fetches an absolute URL")
	}
}

// e2e runs (navigator.webdriver) must not write test visits into the shared lists unless the sync test opts in.
func TestDocketBarSyncSkipsAutomation(t *testing.T) {
	if !strings.Contains(docketBarJS, "if(navigator.webdriver&&ls(function(){return localStorage.getItem('docket:synctest')})!=='1')return true;") {
		t.Fatal("sync is not off under test automation")
	}
}

// One link rule for the bar and the Today home (2026-12-08 review: "%2e%2e/health" escaped /docket/ through a copy
// of the rule that let '%' through). The rule must hold every refusal.
func TestOkUJSRefusesEscapes(t *testing.T) {
	for _, want := range []string{`indexOf('%')<0`, `indexOf('\\')<0`, `indexOf('..')<0`, `indexOf('//')<0`, `indexOf(':')<0`, `charAt(0)!=='/'`} {
		if !strings.Contains(OkUJS, want) {
			t.Errorf("OkUJS lacks %s", want)
		}
	}
	if strings.Count(docketBarJS, "function okU(") != 1 || !strings.Contains(docketBarJS, OkUJS) {
		t.Error("the bar must use OkUJS, once")
	}
}

// Failed before 2026-12-09: the Sections jump wrote no history entry, so the phone back gesture left the doc.
func TestSectionsJumpPushesHistory(t *testing.T) {
	for _, want := range []string{"history.pushState(", "addEventListener('popstate'", "h.id='sec-'"} {
		if !strings.Contains(DocketBarTag(), want) {
			t.Errorf("docket bar JS lacks %s", want)
		}
	}
}
