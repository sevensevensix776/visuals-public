package doc

import (
	"os"
	"path/filepath"
)

// Fonts are not part of this repo (Switzer's licence forbids redistributing the files). A page looks for them at
// run time, and falls back to the system sans stack when it finds none.
//
// Search order: $VISUALS_FONT_DIR (when set, it is the only place looked in, even if empty), then
// theme/fonts next to the running binary's repo, then ./theme/fonts and ../theme/fonts, then ~/Library/Fonts.
func fontDirs() []string {
	if d, ok := os.LookupEnv("VISUALS_FONT_DIR"); ok {
		return []string{d}
	}
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "..", "theme", "fonts"))
	}
	dirs = append(dirs, filepath.Join("theme", "fonts"), filepath.Join("..", "theme", "fonts"))
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, "Library", "Fonts"))
	}
	return dirs
}

// readFont returns the bytes of a font file, or ok=false when no font directory holds it.
func readFont(name string) ([]byte, bool) {
	for _, d := range fontDirs() {
		if b, err := os.ReadFile(filepath.Join(d, name)); err == nil {
			return b, true
		}
	}
	return nil, false
}
