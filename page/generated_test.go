package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A generated spec (built from live rows) keeps rendering when a row runs long; a hand-written one still fails.
// 2026-12-07: a 34-word "Night loop" row cost the whole morning page.
func TestGeneratedSpecDensityWarnsOnly(t *testing.T) {
	long := strings.Repeat("word ", 40)
	for _, gen := range []bool{false, true} {
		g := ""
		if gen {
			g = `"generated": true,`
		}
		spec := `{"v":1,` + g + `"title":"T","heading":"H","sections":[{"heading":"S","kind":"list","items":["` + long + `"]}]}`
		p := filepath.Join(t.TempDir(), "s.json")
		if err := os.WriteFile(p, []byte(spec), 0o644); err != nil {
			t.Fatal(err)
		}
		_, probs, err := loadSpec(p)
		if !gen {
			if _, fp, _ := loadSpec(p, true); strings.Contains(strings.Join(fp, ""), "dense list item") {
				t.Error("--generated flag did not soften the rule")
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		dense := strings.Contains(strings.Join(probs, "\n"), "dense list item")
		if dense == gen {
			t.Errorf("generated=%v: dense problem reported=%v (%v)", gen, dense, probs)
		}
	}
}
