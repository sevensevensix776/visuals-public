package main

import (
	"os"
	"testing"
)

// Tests run with no font installed unless a test points VISUALS_FONT_DIR at a fake one.
func TestMain(m *testing.M) {
	os.Setenv("VISUALS_FONT_DIR", "/nonexistent-visuals-fonts")
	// A temp HOME keeps the tests off this machine's seal, docket-url and fonts.
	home, _ := os.MkdirTemp("", "visuals-home")
	os.Setenv("HOME", home)
	os.Setenv("DOCKET_URL", "https://docket.example.test/")
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func fakeFontDir(t *testing.T) {
	t.Helper()
	d := t.TempDir()
	for _, n := range []string{"Switzer-Regular.ttf", "Switzer-Semibold.ttf"} {
		if err := os.WriteFile(d+"/"+n, []byte("not a real font "+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("VISUALS_FONT_DIR", d)
}
