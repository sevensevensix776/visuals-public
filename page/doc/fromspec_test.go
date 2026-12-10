package doc

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The full HTML of one made-up spec that holds every section kind, frozen. Any byte change fails; after an intended
// change run go test ./doc -run TestGoldenSpec -update and read the diff.
func TestGoldenSpec(t *testing.T) {
	in := filepath.Join("testdata", "golden-spec", "all-kinds.json")
	raw, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ParseSpec(raw)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, sec := range s.Sections {
		have[sec.Kind] = true
	}
	for _, k := range []string{"decisions", "accordion", "table", "list", "timeline", "cards", "shots", "figure", "hours", "wxstrip", "receipt", "notes"} {
		if !have[k] {
			t.Errorf("the fixture lacks kind %q", k)
		}
	}
	d, err := FromSpec(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	got = goldenNormalize(t, got)
	again, err := d.Render()
	if err != nil || !bytes.Equal(got, goldenNormalize(t, again)) {
		t.Fatalf("a second Render of one Doc differs: %v", err)
	}
	if strings.Contains(string(got), `href="javascript:`) || strings.Contains(string(got), `src="javascript:`) {
		t.Error("a javascript: URL reached the page")
	}
	gp := strings.TrimSuffix(in, ".json") + ".html"
	if *update {
		if err := os.WriteFile(gp, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(gp)
	if err != nil {
		t.Fatalf("%v (run go test -run TestGoldenSpec -update)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from %s (got %d bytes, want %d)", in, gp, len(got), len(want))
	}
}

// A spec section and its Markdown block are the same bytes: one renderer, two ways to write it.
func TestSpecAndMarkdownShareBlocks(t *testing.T) {
	var sec Section
	if err := json.Unmarshal([]byte(`{"heading":"Hours","kind":"hours","items":[{"label":"9a","icon":"rain","temp":"63°","rain":"97%","hot":true}]}`), &sec); err != nil {
		t.Fatal(err)
	}
	fromSpec := renderBlocks(sectionBlocks(sec, "0", specInliner), &mdState{})
	md, _ := mdBody(":::hours\n9a | rain | 63° | 97% {hot}\n:::")
	if fromSpec != md || !strings.Contains(md, `class="hr hot"`) {
		t.Fatalf("spec and md differ:\n%s\n%s", fromSpec, md)
	}
}

// A Markdown block that cannot be drawn shows its reason and its source, escaped, never nothing.
func TestFailedBlockShowsSourceAndReason(t *testing.T) {
	for src, reason := range map[string]string{
		":::timeline start=10:00 end=11:00\nJobs | 12:00 | <b>late</b> | live\n:::": "is outside",
		":::hours\n9a | volcano | 60°\n:::":                                         "not a weather icon",
		":::decisions\n### A\n- **Pikc:** yes\n:::":                                 "unknown label",
		":::decisions filter_by=colour\n### A\n**Pick:** yes\n:::":                  "filter_by",
		":::timeline begin=10:00 end=11:00\nJobs | 10:30 | x\n:::":                  "unknown setting",
	} {
		out, _ := mdBody(src)
		source := strings.Split(src, "\n")[1]
		if !strings.Contains(out, reason) || !strings.Contains(out, "dataerr") || strings.Contains(out, "<b>late</b>") {
			t.Errorf("%q: want a box with %q, got %s", src, reason, out)
		}
		if first := strings.NewReplacer("<", "&lt;", ">", "&gt;", "*", "*").Replace(source); !strings.Contains(out, first) {
			t.Errorf("%q: the source line %q is not shown: %s", src, first, out)
		}
	}
	tmpl := renderBlocks([]block{tmplBlock{name: "nope", source: "the source"}}, &mdState{})
	if !strings.Contains(tmpl, "the source") || !strings.Contains(tmpl, "nope") {
		t.Errorf("a failed template must show source and reason: %s", tmpl)
	}
}

// Filter chips on a Markdown page need their script; a page without them must not carry it.
func TestMarkdownDecisionsCarryTheChipScript(t *testing.T) {
	md := ":::decisions filter_by=tags\n### A\n**Pick:** yes\n**Tags:** x\n:::\n"
	with, err := Render([]byte(md), Options{Name: "a.md"})
	if err != nil || !strings.Contains(string(with), chipsJS) || !strings.Contains(string(with), `data-tags="x"`) {
		t.Fatalf("chips without their script: %v", err)
	}
	without, err := Render([]byte("# T\n"), Options{Name: "a.md"})
	if err != nil || strings.Contains(string(without), chipsJS) {
		t.Fatalf("a plain page carries the chip script: %v", err)
	}
	if p := CheckDoc(md); strings.Contains(strings.Join(problemMsgs(p), " "), "closes nothing") {
		t.Fatalf("check does not know the block: %v", p)
	}
}

func problemMsgs(ps []Problem) (out []string) {
	for _, p := range ps {
		out = append(out, p.Msg)
	}
	return out
}
