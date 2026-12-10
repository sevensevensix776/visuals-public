package doc

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
)

func exampleSpec(t *testing.T) *Spec {
	t.Helper()
	s, err := ParseSpec(exampleJSON)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestExampleIsValid(t *testing.T) {
	if errs := exampleSpec(t).Check(); len(errs) > 0 {
		t.Fatalf("example spec invalid: %v", errs)
	}
}

func TestCheckRejectsDecisionWithoutPick(t *testing.T) {
	s := exampleSpec(t)
	s.Sections[0].Decisions[1].Pick = ""
	errs := strings.Join(s.Check(), "\n")
	if !strings.Contains(errs, "sections[0].items[1].pick") {
		t.Fatalf("want a pick error with its path, got: %q", errs)
	}
	if _, err := RenderSpec(s); err == nil {
		t.Fatal("render must refuse an invalid spec")
	}
}

func TestCheckCatchesTitleAndKind(t *testing.T) {
	s := exampleSpec(t)
	s.Title = "one two three four five"
	s.Sections[1].Kind = "carousel"
	errs := strings.Join(s.Check(), "\n")
	for _, want := range []string{"title: has 5 words", `unknown kind "carousel"`} {
		if !strings.Contains(errs, want) {
			t.Errorf("missing %q in %q", want, errs)
		}
	}
}

func TestTypoedKeyIsAnError(t *testing.T) {
	_, err := ParseSpec([]byte(`{"v":1,"sections":[{"kind":"list","itmes":["x"]}]}`))
	if err == nil || !strings.Contains(err.Error(), "itmes") {
		t.Fatalf("want a typo error naming the key, got %v", err)
	}
}

func TestRenderEscapesTitle(t *testing.T) {
	s := exampleSpec(t)
	s.Title = "<script>alert(1)</script>"
	s.Heading = `<img src=x onerror=alert(1)>`
	out := string(mustRender(t, s))
	if strings.Contains(out, "<script>alert") || strings.Contains(out, "<img src=x") {
		t.Fatal("user text reached the page unescaped")
	}
	if !strings.Contains(out, "&lt;script&gt;alert(1)") {
		t.Fatal("expected the escaped title")
	}
}

func TestInlineSubset(t *testing.T) {
	cases := map[string]string{
		"a **x** b":             "a <b>x</b> b",
		"run `y` now":           "run <code>y</code> now",
		"<i>no</i> **<u>**":     "&lt;i&gt;no&lt;/i&gt; <b>&lt;u&gt;</b>",
		"[l](http://e.com) _m_": `<a href="http://e.com" target="_blank" rel="noopener">l</a> _m_`,
		"`<b>`":                 "<code>&lt;b&gt;</code>",
		"half **open and `half": "half **open and `half",
	}
	for in, want := range cases {
		if got := string(inline(in)); got != want {
			t.Errorf("inline(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTipSpan(t *testing.T) {
	got := string(inline(`see [[the **cent**|a <b>x</b> & "y"]] here`))
	for _, want := range []string{
		`<span class="tip tip-inline" tabindex="0">the <b>cent</b><span class="tipbody" hidden>`,
		`a &lt;b&gt;x&lt;/b&gt; &amp; &#34;y&#34;`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "<b>x</b>") {
		t.Error("context markup was not escaped")
	}
}

func TestOnlyHTTPSLinksInContext(t *testing.T) {
	got := string(inline("[[a|go https://example.com/x. or javascript:alert(1) or http://e.com or data:text/html,x]]"))
	if !strings.Contains(got, `<a href="https://example.com/x" target="_blank" rel="noopener noreferrer">`) {
		t.Errorf("https link missing: %s", got)
	}
	if n := strings.Count(got, "<a "); n != 1 {
		t.Errorf("want exactly 1 link, got %d: %s", n, got)
	}
}

func TestCheckRejectsBrokenTip(t *testing.T) {
	for _, bad := range []string{"open [[a|b", "no pipe [[a]]", "[[|ctx]]", "[[a|]]", "[[a|[[b|c]]]]"} {
		s := exampleSpec(t)
		s.Lede = bad
		if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "lede:") {
			t.Errorf("%q: check did not reject, got %q", bad, errs)
		}
	}
	s := exampleSpec(t)
	s.Sections[0].Decisions[0].Why = []string{"fine", "bad [[x|y"}
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "sections[0].items[0].why[1]") {
		t.Errorf("want a path to the bad bullet, got %q", errs)
	}
}

func TestDetailRendersPopoverHooks(t *testing.T) {
	out := string(mustRender(t, exampleSpec(t)))
	for _, want := range []string{`class="tile tip tip-box"`, `<tr class="tip tip-box" tabindex="0">`, `data-tipsrc="tl3e`, `id="tl3e`, `pop.id='tip'`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	s := exampleSpec(t)
	s.Sections[2].RowDetails = []Detail{{"only one"}}
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "row_details") {
		t.Errorf("row_details length mismatch not caught: %q", errs)
	}
}

func TestDetailAcceptsStringOrList(t *testing.T) {
	var tl []Tile
	if err := json.Unmarshal([]byte(`[{"value":"1","label":"a","detail":"one"},{"value":"2","label":"b","detail":["x","y"]}]`), &tl); err != nil {
		t.Fatal(err)
	}
	if len(tl[0].Detail) != 1 || len(tl[1].Detail) != 2 {
		t.Errorf("got %v", tl)
	}
}

func TestExamplePageIsSelfContained(t *testing.T) {
	fakeFontDir(t)
	out := string(mustRender(t, exampleSpec(t)))
	if n := strings.Count(out, "@font-face"); n != 2 {
		t.Errorf("want 2 @font-face rules, got %d", n)
	}
	if !strings.Contains(out, `aria-label="776"`) || !strings.Contains(out, "#776BCE") {
		t.Error("776 mark SVG missing")
	}
	// Links the author writes are content; what the page itself loads must be local.
	out = regexp.MustCompile(`<a href="[^"]*"`).ReplaceAllString(out, "<a")
	if u := regexp.MustCompile(`https?://|//[a-z0-9.-]+\.[a-z]{2,}/|url\((?:"|')?(?:[^d"')]|d[^a])`).FindString(out); u != "" {
		t.Errorf("external reference in page: %q", u)
	}
	for _, want := range []string{`:root:not([data-theme="light"])`, `:root[data-theme="dark"]`, "background:var(--bg)", "<svg viewBox"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func overlaps(v TLView) int {
	type box struct{ a, b, y float64 }
	var boxes []box
	for _, e := range v.Events {
		w := float64(len([]rune(e.Label))) * tlChar
		a := e.LX - w/2
		switch e.Anchor {
		case "start":
			a = e.LX
		case "end":
			a = e.LX - w
		}
		boxes = append(boxes, box{a, a + w, e.LY})
	}
	n := 0
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			if boxes[i].y == boxes[j].y && boxes[i].a < boxes[j].b && boxes[j].a < boxes[i].b {
				n++
			}
		}
	}
	return n
}

// The example's lanes, plus a crowded lane (4 events in 6 minutes: it fits the 4 label slots).
func TestTimelineLabelsDoNotOverlap(t *testing.T) {
	for _, sec := range exampleSpec(t).Sections {
		if sec.Kind == "timeline" {
			if n := overlaps(buildTimeline(sec)); n != 0 {
				t.Errorf("example timeline has %d overlapping labels", n)
			}
		}
	}
	s := Section{Kind: "timeline", Lanes: []string{"L"}, Start: "10:00", End: "12:00"}
	for _, at := range []string{"10:00", "10:02", "10:04", "10:06"} {
		s.Events = append(s.Events, Event{Lane: "L", At: at, Label: "label " + at, Tone: "live"})
	}
	if n := overlaps(buildTimeline(s)); n != 0 {
		t.Errorf("crowded lane has %d overlapping labels", n)
	}
}

func mustRender(t *testing.T, s *Spec) []byte {
	t.Helper()
	b, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNotesKindValidatesAndRenders(t *testing.T) {
	mk := func(sec string) []byte {
		return []byte(`{"v":1,"title":"Daily Sheet","heading":"h","sections":[` + sec + `]}`)
	}
	for _, bad := range []string{`"lines":0`, `"lines":41`, `"lines":-1`} {
		s, err := ParseSpec(mk(`{"heading":"Notes","kind":"notes",` + bad + `}`))
		if err != nil {
			t.Fatal(err)
		}
		if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "sections[0].lines") {
			t.Fatalf("%s: want a lines error, got %q", bad, errs)
		}
	}
	if _, err := ParseSpec(mk(`{"heading":"Notes","kind":"notes","items":["x"]}`)); err == nil {
		t.Fatal("unknown key for notes must be an error")
	}
	count := func(sec string) int {
		s, err := ParseSpec(mk(sec))
		if err != nil {
			t.Fatal(err)
		}
		out, err := RenderSpec(s)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(out), `<div class="ruled"></div>`)
	}
	if n := count(`{"heading":"Notes","kind":"notes"}`); n != 8 {
		t.Fatalf("default lines: want 8, got %d", n)
	}
	if n := count(`{"heading":"Notes","kind":"notes","lines":3}`); n != 3 {
		t.Fatalf("lines 3: got %d", n)
	}
}

func TestPrintStylesheet(t *testing.T) {
	out, err := RenderSpec(exampleSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	for _, want := range []string{"@media print{", "@page{size:Letter;margin:0.4in}", "details::details-content{content-visibility:visible", "@media screen{.notes-sec{display:none}}", "beforeprint"} {
		if !strings.Contains(h, want) {
			t.Fatalf("page is missing %q", want)
		}
	}
}

func TestShotsNeedProofOrAReason(t *testing.T) {
	bad := `{"v":1,"title":"Ship","heading":"Ship","sections":[{"heading":"Shipped","kind":"shots","items":[{"title":"Org dedupe"}]}]}`
	s, err := ParseSpec([]byte(bad))
	if err != nil {
		t.Fatal(err)
	}
	if errs := s.Check(); len(errs) == 0 {
		t.Fatal("a shot with no before, after, clip or reason passed")
	}
	ok := `{"v":1,"title":"Ship","heading":"Ship","sections":[{"heading":"Shipped","kind":"shots","items":[{"title":"Org dedupe","missing":"backend only"}]}]}`
	s, _ = ParseSpec([]byte(ok))
	if errs := s.Check(); len(errs) != 0 {
		t.Fatalf("a shot with a reason failed: %v", errs)
	}
}

func TestFilterChipsCountTagsAndScript(t *testing.T) {
	raw := `{"v":1,"title":"T","heading":"H","sections":[{"heading":"Calls","kind":"decisions","filter_by":"tags","filter_key":"domain","filter_tags":["cerebro","cortana","side"],"items":[
{"title":"a","pick":"p","example":["12 of 12 pass"],"tags":["cortana"]},{"title":"b","pick":"p","example":["12 of 12 pass"],"tags":["cerebro"]},{"title":"c","pick":"p","example":["12 of 12 pass"],"tags":["cortana"]}]}]}`
	s, err := ParseSpec([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if errs := s.Check(); len(errs) > 0 {
		t.Fatal(errs)
	}
	out, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	for _, want := range []string{`data-tag="all">All <b>3</b>`, `data-tag="cortana">cortana <b>2</b>`, `data-tag="cerebro">cerebro <b>1</b>`, `data-tag="side">side <b>0</b>`,
		`data-key="domain"`, `data-tags="cortana"`, `class="tagpill">cortana`, `hashchange`} {
		if !strings.Contains(h, want) {
			t.Errorf("rendered page lacks %q", want)
		}
	}
	bad := strings.Replace(raw, `"filter_by":"tags"`, `"filter_by":"colour"`, 1)
	s2, err := ParseSpec([]byte(bad))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(s2.Check(), "\n"), "filter_by") {
		t.Error("an unknown filter_by must fail check")
	}
	// A section without filter_by gets no chips and no tag pill noise.
	plain := strings.Replace(raw, `"filter_by":"tags",`, "", 1)
	s3, _ := ParseSpec([]byte(plain))
	o3, _ := RenderSpec(s3)
	if strings.Contains(string(o3), `<div class="chips"`) {
		t.Error("no chips without filter_by")
	}
}

func TestDecisionNumberOverride(t *testing.T) {
	raw := `{"v":1,"title":"T","heading":"H","sections":[{"heading":"Later","kind":"decisions","items":[
{"title":"seventh","n":7,"pick":"p","example":["12 of 12 pass"]},{"title":"plain","pick":"p","example":["12 of 12 pass"]}]}]}`
	s, err := ParseSpec([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	if !strings.Contains(h, `<span class="n">7</span><span class="t">seventh`) || !strings.Contains(h, `<span class="n">2</span><span class="t">plain`) {
		t.Fatalf("n override not rendered:\n%s", h)
	}
}

// One chip choice drives every chip bar on the page (the desk splits its calls into several sections), and every
// tagged card in a section is filtered, not only its direct children. The 11-18 desk filtered only its first section.
func TestFilterScriptAppliesToEveryBar(t *testing.T) {
	src := pageSrc
	for _, want := range []string{"function applyAll(){var secs=[]", `sec.querySelectorAll("details[data-tags]")`, `window.addEventListener("hashchange",applyAll)`} {
		if !strings.Contains(src, want) {
			t.Errorf("filter script lacks %q", want)
		}
	}
}

func TestHoursSectionAndTileIcon(t *testing.T) {
	spec := `{"v":1,"title":"Wx","heading":"h","tiles":[{"value":"68 / 50","label":"Rain","icon":"rain"}],
	"sections":[{"heading":"Weather by hour","kind":"hours","items":[
	 {"label":"9a","icon":"rain","temp":"63°","rain":"97%","hot":true},{"label":"4p","icon":"cloudy","temp":"66°"}]}]}`
	var s Spec
	if err := json.Unmarshal([]byte(spec), &s); err != nil {
		t.Fatal(err)
	}
	if errs := s.Check(); len(errs) != 0 {
		t.Fatalf("check: %v", errs)
	}
	html, err := RenderSpec(&s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="hours`, `class="hr hot"`, `class="tileicon"`, `<svg class="wx"`, "97%"} {
		if !strings.Contains(string(html), want) {
			t.Errorf("page missing %q", want)
		}
	}
	bad := strings.Replace(spec, `"icon":"cloudy"`, `"icon":"../x"`, 1)
	var b Spec
	_ = json.Unmarshal([]byte(bad), &b)
	if errs := b.Check(); len(errs) == 0 {
		t.Fatal("a bad icon name must fail check")
	}
}

// A second chip group (facet) combines with the tag chips: the rows carry data-facet, the bar has no All chip and
// sits beside the first, and a facet group without filter_by or with a clashing key is refused.
func TestFacetChips(t *testing.T) {
	raw := `{"v":1,"title":"T","heading":"h","sections":[{"heading":"Needs you","kind":"decisions","filter_by":"tags","facet_tags":["Asgard","776"],"facet_key":"realm","items":[
	{"title":"a","pick":"p","example":["12 of 12 pass"],"tags":["Decision"],"facet":"776"},{"title":"b","pick":"p","example":["12 of 12 pass"],"tags":["To try"],"facet":"Asgard"},{"title":"c","pick":"p","example":["12 of 12 pass"],"tags":["To try"],"facet":"other"}]}]}`
	s, err := ParseSpec([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	for _, want := range []string{`data-facet="776"`, `data-facet="Asgard"`, `data-key="realm" data-field="facet"`,
		`data-tag="776">776 <b>1</b>`, `data-tag="Asgard">Asgard <b>1</b>`} {
		if !strings.Contains(h, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(h, `data-field="facet"><button type="button" class="chip" data-tag="all"`) {
		t.Error("the facet group must not have an All chip")
	}
	for name, bad := range map[string]string{
		"no filter_by": `"facet_tags":["a"],`,
		"same key":     `"filter_by":"tags","facet_tags":["a"],"facet_key":"tag",`,
		"key alone":    `"filter_by":"tags","facet_key":"realm",`,
	} {
		spec := `{"v":1,"title":"T","heading":"h","sections":[{"heading":"H","kind":"decisions",` + bad + `"items":[{"title":"a","pick":"p","example":["12 of 12 pass"]}]}]}`
		s, err := ParseSpec([]byte(spec))
		if err == nil {
			err = firstErr(s.Check())
		}
		if err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
}

func firstErr(errs []string) error {
	if len(errs) == 0 {
		return nil
	}
	return errors.New(errs[0])
}
