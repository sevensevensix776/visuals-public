package doc

import (
	"regexp"
	"strings"
	"testing"
)

const chgDoc = "# T\n\nintro\n\n## One\n\nalpha beta gamma\n\n## Two\n\ndelta epsilon\n"

var shRe = regexp.MustCompile(`data-sid="([^"]+)" data-sh="([0-9a-f]{8})"`)

func hashes(t *testing.T, md string) map[string]string {
	t.Helper()
	t.Setenv("PAGE_NEXT", "1")
	out, err := RenderMarkdown(md, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, x := range shRe.FindAllStringSubmatch(string(out), -1) {
		m[x[1]] = x[2]
	}
	if len(m) != 2 {
		t.Fatalf("want 2 sections, got %v", m)
	}
	return m
}

// Same text, same hash; one changed word moves only its own section.
func TestSectionHashStableAndLocal(t *testing.T) {
	a, b := hashes(t, chgDoc), hashes(t, chgDoc)
	if a["one"] != b["one"] || a["two"] != b["two"] {
		t.Fatalf("hash not stable: %v %v", a, b)
	}
	c := hashes(t, strings.Replace(chgDoc, "beta", "BETA", 1))
	if c["one"] == a["one"] || c["two"] != a["two"] {
		t.Fatalf("edit should change only one: %v -> %v", a, c)
	}
}

// Without PAGE_NEXT the page carries no section hashes and no script.
func TestSectionsOffWithoutNext(t *testing.T) {
	t.Setenv("PAGE_NEXT", "")
	out, err := RenderMarkdown(chgDoc, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	if s := string(out); strings.Contains(s, "data-sh") || strings.Contains(s, "dchg") {
		t.Fatal("section marks present without PAGE_NEXT")
	}
}

// A reload used to save the new hashes first, so the "changed" marks vanished on the second load.
// The tab keeps the first load's snapshot in sessionStorage, and a first-ever visit uses what it showed.
func TestChangesKeepBaselineOnReload(t *testing.T) {
	for _, want := range []string{"sessionStorage.getItem(sk)", "||JSON.stringify({t:Date.now(),s:cur})"} {
		if !strings.Contains(changesJS, want) {
			t.Fatalf("changes script lacks %q", want)
		}
	}
}

// Twelve "## Step" plus "## Step 2" used to collide (the counter was %10). Ids now stay unique.
func TestSectionIDsUniquePastTen(t *testing.T) {
	t.Setenv("PAGE_NEXT", "1")
	md := "# T\n\nintro\n\n" + strings.Repeat("## Step\n\nx\n\n", 12) + "## Step 2\n\ny\n"
	out, err := RenderMarkdown(md, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, x := range shRe.FindAllStringSubmatch(string(out), -1) {
		if seen[x[1]] {
			t.Fatalf("duplicate id %q", x[1])
		}
		seen[x[1]] = true
	}
	if len(seen) != 13 {
		t.Fatalf("want 13 ids, got %d", len(seen))
	}
}
