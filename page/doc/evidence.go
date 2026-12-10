package doc

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// checkEvidence fails a page that tells the user about proof it does not show him, or asks him to decide
// without one real item (;
// "i don't know what the fuck this really is and what the examples are"). Both were caught by him, after
// the page reached him; this catches them in `page check`, before.
func (s *Spec) checkEvidence() []string {
	var errs []string

	// 1. Every screenshot or clip the page names must be on the page: a shot (before/after/clip) or an
	//    inline markdown image. A filename in prose is a promise; the reader should not go looking.
	shown := map[string]bool{}
	for _, sec := range s.Sections {
		for _, sh := range sec.Shots {
			for _, f := range []string{sh.Before, sh.After, sh.Clip} {
				if f != "" {
					shown[path.Base(f)] = true
				}
			}
		}
	}
	for _, sec := range s.Sections {
		if sec.Src != "" {
			shown[path.Base(sec.Src)] = true
		}
	}
	raw, _ := json.Marshal(s)
	for _, m := range mdImage.FindAllStringSubmatch(string(raw), -1) {
		shown[path.Base(m[1])] = true
	}
	seen := map[string]bool{}
	for _, f := range mediaName.FindAllString(string(raw), -1) {
		if b := path.Base(f); !shown[b] && !seen[b] {
			seen[b] = true
			errs = append(errs, fmt.Sprintf("evidence: %s is named but not shown; add it as a shot or ![](%s)", b, b))
		}
	}

	// 2. Every open decision carries one concrete thing: a number, a link, code, or a proper name.
	//    "Approve the dedupe change" fails; "Merge Sarah's Shear LP (org 94923)" passes.
	for i, sec := range s.Sections {
		for j, d := range sec.Decisions {
			if d.State == "done" {
				continue
			}
			text := strings.Join(append(append(append([]string{d.Title, d.Sub, d.Pick}, d.Why...), d.Example...), d.Proof...), " \n ")
			if !concrete(text) {
				errs = append(errs, fmt.Sprintf("sections[%d].items[%d]: evidence: decision %q has no real item (a number, link, `code` or a name); add one to example", i, j, d.Title))
			}
		}
	}
	return errs
}

var (
	mediaName = regexp.MustCompile(`[\w./-]+\.(?:png|jpe?g|gif|webp|mp4|mov)\b`)
	mdImage   = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)`)
)

func concrete(t string) bool {
	if strings.ContainsAny(t, "0123456789`@") || strings.Contains(t, "http") {
		return true
	}
	words := strings.Fields(t)
	for i := 1; i < len(words); i++ {
		prev, w := words[i-1], []rune(strings.Trim(words[i], `"'(“`))
		if len(w) < 2 || !unicode.IsUpper(w[0]) || strings.ContainsAny(prev[len(prev)-1:], ".!?:\n") {
			continue
		}
		return true // a capitalised word mid-sentence: a person, company or product
	}
	return false
}
