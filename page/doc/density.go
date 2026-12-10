package doc

import (
	"fmt"
	"regexp"
	"strings"
)

// Density rule (DOC-SHAPE.md "Dense list items", ).
// A list item that packs where + what + fix into one run-on is hard to scan. A list item fails when it has more than
// maxItemWords words or more than maxItemChips inline code chips. Text inside :::more, code fences and tables is
// not checked: detail may run long there.
// densityFrom: the rule starts on this date. A doc whose front matter says updated earlier is not checked, so the
// old library (about 130 of 330 docs would fail today) is left alone until someone edits it.
const densityFrom = "2026-12-06"

const (
	maxItemWords = 30
	maxItemChips = 2
)

const densityHint = `split into: bold label (6 words or fewer) and one line of problem; then sub-bullets "Where:" and "Fix:" (or move the detail under :::more)`

var (
	listItemRe = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)
	codeChipRe = regexp.MustCompile("`[^`\n]+`")
)

// quoteItemRe: a list item that is only someone's exact words, with an optional bold label: **Your words:** “...”.
// A verbatim quote cannot be split into Where: and Fix: without changing what was said, so the density rule skips it
// (Markdown blockquotes are skipped the same way). A real 47-word answer failed the hourly
// decision-log page all evening.
var quoteItemRe = regexp.MustCompile(`^(\*\*[^*]{1,40}\*\*\s*)?“[^“”]*(“[^“”]*”[^“”]*)*”$`)

// densityMsg returns "" when text is fine, else why the list item is too dense.
func densityMsg(text string) string {
	if quoteItemRe.MatchString(strings.TrimSpace(text)) {
		return ""
	}
	words := len(strings.Fields(text))
	chips := len(codeChipRe.FindAllString(text, -1))
	var why []string
	if words > maxItemWords {
		why = append(why, fmt.Sprintf("%d words (max %d)", words, maxItemWords))
	}
	if chips > maxItemChips {
		why = append(why, fmt.Sprintf("%d code chips (max %d)", chips, maxItemChips))
	}
	if len(why) == 0 {
		return ""
	}
	return fmt.Sprintf("dense list item: %s, %q. %s", strings.Join(why, ", "), clip(strings.TrimSpace(text), 40), densityHint)
}

// checkDensity walks the doc body and reports each list item (with its wrapped continuation lines) that is too dense.
func checkDensity(lines []string, body int) []Problem {
	var out []Problem
	inFence := false
	more := 0
	var cur []string
	curLine := 0
	flush := func() {
		if cur != nil && more == 0 {
			if m := densityMsg(strings.Join(cur, " ")); m != "" {
				out = append(out, Problem{curLine, m})
			}
		}
		cur = nil
	}
	for i := body; i < len(lines); i++ {
		l := lines[i]
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			flush()
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		switch {
		case strings.HasPrefix(t, ":::more"):
			flush()
			more++
			continue
		case strings.HasPrefix(t, ":::"):
			flush()
			if t == ":::" && more > 0 {
				more--
			}
			continue
		}
		if m := listItemRe.FindStringSubmatch(l); m != nil {
			flush()
			cur, curLine = []string{m[3]}, i+1
			continue
		}
		// A wrapped line of the current item: indented, not blank, not a table or quote.
		if cur != nil && t != "" && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) {
			cur = append(cur, t)
			continue
		}
		flush()
	}
	flush()
	return out
}

// SpecDensity applies the same rule to the list items of a hand-written JSON spec (page check and render; not the generated day pages, whose items come from live data): section lists, and accordion, card and shot bodies.
func SpecDensity(s *Spec) []string {
	var out []string
	chk := func(path string, items []string) {
		for i, it := range items {
			if m := densityMsg(it); m != "" {
				out = append(out, fmt.Sprintf("%s[%d]: %s", path, i, m))
			}
		}
	}
	for i, sec := range s.Sections {
		p := fmt.Sprintf("sections[%d]", i)
		chk(p+".items", sec.List)
		for j, it := range sec.Accordion {
			chk(fmt.Sprintf("%s.items[%d].body_md", p, j), it.Body)
		}
		for j, c := range sec.Cards {
			chk(fmt.Sprintf("%s.items[%d].body_md", p, j), c.Body)
		}
	}
	return out
}
