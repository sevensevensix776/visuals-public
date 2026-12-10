package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInstallBrowse(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "browse.html")
	if w, err := installBrowse(p); err != nil || !w {
		t.Fatalf("missing file: wrote=%v err=%v", w, err)
	}
	if b, _ := os.ReadFile(p); string(b) != string(browseTemplate) {
		t.Fatal("content differs from embedded template")
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o644 {
		t.Fatalf("mode %v", fi.Mode().Perm())
	}
	// different content is replaced
	os.WriteFile(p, []byte("old"), 0o644)
	if w, err := installBrowse(p); err != nil || !w {
		t.Fatalf("differing file: wrote=%v err=%v", w, err)
	}
	// identical: mtime untouched
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	os.Chtimes(p, old, old)
	if w, err := installBrowse(p); err != nil || w {
		t.Fatalf("identical file: wrote=%v err=%v", w, err)
	}
	if fi, _ := os.Stat(p); !fi.ModTime().Equal(old) {
		t.Fatalf("mtime changed: %v", fi.ModTime())
	}
}
