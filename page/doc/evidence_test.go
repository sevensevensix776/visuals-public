package doc

import (
	"strings"
	"testing"
)

// A Done line that names a screenshot the page does not show (19:51 miss) fails; showing it as a shot passes.
func TestEvidenceNamedButNotShown(t *testing.T) {
	s := exampleSpec(t)
	s.Sections = append(s.Sections, Section{Heading: "Done", Kind: "list",
		List: []string{"Re-shot org page: 0d5d6ae-org-x-posts-linear.png"}})
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "0d5d6ae-org-x-posts-linear.png is named but not shown") {
		t.Fatalf("want named-not-shown error, got: %q", errs)
	}
	s.Sections = append(s.Sections, Section{Heading: "Shots", Kind: "shots",
		Shots: []Shot{{Title: "linear", After: "ship/0d5d6ae-org-x-posts-linear.png"}}})
	if errs := s.Check(); len(errs) > 0 {
		t.Fatalf("shown as a shot, want no errors, got: %v", errs)
	}
}

// A decision with no real item (the 18:40 "what are the examples" miss) fails; a name or number passes.
func TestEvidenceDecisionNeedsARealItem(t *testing.T) {
	s := exampleSpec(t)
	d := &s.Sections[0].Decisions[0]
	*d = Decision{Title: "Approve the dedupe change", Pick: "yes", Why: []string{"it is safer this way."}}
	if errs := strings.Join(s.Check(), "\n"); !strings.Contains(errs, "has no real item") {
		t.Fatalf("want no-real-item error, got: %q", errs)
	}
	d.Example = []string{"merges Sarah's Shear LP into org 94923"}
	if errs := s.Check(); len(errs) > 0 {
		t.Fatalf("with an example, want no errors, got: %v", errs)
	}
}
