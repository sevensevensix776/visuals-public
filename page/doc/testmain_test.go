package doc

import (
	"os"
	"testing"
)

// Tests run with no font installed, so the goldens never hold a font and do not depend on this machine.
// A test that needs a font points VISUALS_FONT_DIR at fakeFontDir.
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

// fakeFontDir makes a directory with placeholder Switzer files and points VISUALS_FONT_DIR at it.
func fakeFontDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	for _, n := range []string{"Switzer-Regular.ttf", "Switzer-Semibold.ttf"} {
		if err := os.WriteFile(d+"/"+n, []byte("not a real font "+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("VISUALS_FONT_DIR", d)
	return d
}
