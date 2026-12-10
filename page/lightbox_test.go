package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A hand-built page in the served dir gets the lightbox once, keeps its mtime, and a second sweep changes nothing.
func TestSweepLightbox(t *testing.T) {
	dir := t.TempDir()
	hand := filepath.Join(dir, "sub", "faces.html")
	os.MkdirAll(filepath.Dir(hand), 0o755)
	os.WriteFile(hand, []byte("<html><body><img src=a.png></body></html>"), 0o644)
	old := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	os.Chtimes(hand, old, old)
	frag := filepath.Join(dir, "frag.html")
	os.WriteFile(frag, []byte("<p>fragment</p>"), 0o644)

	got, err := sweepLightbox(dir, false)
	if err != nil || len(got) != 1 || got[0] != hand {
		t.Fatalf("sweep = %v, %v; want only %s", got, err, hand)
	}
	b, _ := os.ReadFile(hand)
	if strings.Count(string(b), `id="lb-script"`) != 1 {
		t.Error("hand-built page has no single lightbox")
	}
	if st, _ := os.Stat(hand); !st.ModTime().Equal(old) {
		t.Errorf("mtime moved to %v", st.ModTime())
	}
	if again, _ := sweepLightbox(dir, false); len(again) != 0 {
		t.Errorf("second sweep changed %v", again)
	}
}
