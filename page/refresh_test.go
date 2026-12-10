package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// page refresh runs the doc's command in its folder, renders to out, and a failed command still renders
// (with the error) and fails the run. A doc rendered within its cadence is not due.
func TestRefresh(t *testing.T) {
	served := t.TempDir()
	t.Setenv("PAGE_SERVED", served)
	live := t.TempDir()
	doc := filepath.Join(live, "u", "index.md")
	writeFile(t, doc, "---\ntitle: Usage\nrun: mkdir -p data && printf '{\"source\":\"test\",\"tiles\":[{\"value\":\"41\",\"label\":\"calls\"}]}' > data/k.json\nevery: 1h\nout: u/index.html\n---\n\n# Usage\n\n:::tiles src=data/k.json\n:::\n")
	if err := cmdRefresh([]string{"--due", live}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(served, "u", "index.html"))
	if err != nil || !strings.Contains(string(b), "<b>41</b>") {
		t.Fatalf("rendered page lacks the data value: %v", err)
	}
	if strings.Contains(string(b), "mkdir -p") {
		t.Error("the run command must not show on the page")
	}
	due, _ := dueDocs(live, time.Now())
	if len(due) != 0 {
		t.Errorf("just rendered: want nothing due, got %d", len(due))
	}
	due, _ = dueDocs(live, time.Now().Add(61*time.Minute))
	if len(due) != 1 {
		t.Errorf("an hour later: want 1 due, got %d", len(due))
	}
	writeFile(t, doc, "---\ntitle: Usage\nrun: echo boom >&2; exit 3\nout: u/index.html\n---\n\n# Usage\n\n:::tiles src=data/k.json\n:::\n")
	err = cmdRefresh([]string{doc})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("want the run failure with its message, got %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(served, "u", "index.html")); !strings.Contains(string(b), "<b>41</b>") {
		t.Error("a failed command still renders from the files on disk")
	}
	writeFile(t, doc, "---\nout: ../../etc/x.html\n---\n")
	if err := cmdRefresh([]string{doc}); err == nil {
		t.Error("an out path outside the served dir must be refused")
	}
}
