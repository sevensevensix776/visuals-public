package doc

import (
	"fmt"
	"regexp"
	"strings"
)

// UI smells (DOC-SHAPE.md "UI smells"; rules from https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb,
//  "incorporate this"). Only the checkable rules live here: emoji in a heading, hype words, an
// uppercase "01 //" style label, and internals (a file path, a "(proof: ...)" tail, a bare sha, a JSON key) in the
// text a reader sees first: headings and the short version. The rest of the rules are review rules.

// emojiRe: pictographs and dingbats (a check mark counts: a heading is words, not a symbol row).
var emojiRe = regexp.MustCompile("[\U0001F000-\U0001FAFF☀-➿⭐⭕⬛⬜⌚⌛⏩-⏺️]")

// hypeRe: words the gist calls study-group slop. "unlock" and "transform" are left out: they also mean real things.
var hypeRe = regexp.MustCompile(`(?i)\b(elevat(e|es|ed|ing)|supercharg(e|es|ed|ing)|unleash(es|ed|ing)?|streamlin(e|es|ed|ing)|empower(s|ed|ing|ment)?|seamless(ly)?|cutting-edge|next-gen(eration)?|revolutioni[sz](e|es|ed|ing)|game-chang(er|ing)|command center|supercharged)\b`)

// labelRe: "01 // OVERVIEW", "// STATUS", "02 - CONFIGURATION MODULE": a numbered or slashed uppercase label.
var labelRe = regexp.MustCompile(`^(//|\d{1,2}\s*(//|—|–|-)\s+[A-Z0-9 ]{3,})`)

var (
	pathRe    = regexp.MustCompile(`(^|[\s(\x60])(/(Users|private|tmp|var|opt|etc|home|Library|Volumes)/[^\s)\x60]+|~/[^\s)\x60]+)`)
	proofRe   = regexp.MustCompile(`(?i)\((proof|verify|evidence)\s*:`)
	shaRe     = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	jsonKeyRe = regexp.MustCompile(`"[A-Za-z_][A-Za-z0-9_]*"\s*:`)
)

// uiSmells returns one message per smell found in text, a heading or a short-version line.
// where names the text for the message ("heading", "short version").
func uiSmells(where, text string) []string {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil
	}
	var out []string
	add := func(f string, a ...any) {
		out = append(out, fmt.Sprintf("%s %q: %s", where, clip(t, 50), fmt.Sprintf(f, a...)))
	}
	if m := emojiRe.FindString(t); m != "" {
		add("emoji %s: a heading is words; use no icon, or the one house icon set", m)
	}
	if m := hypeRe.FindString(t); m != "" {
		add("hype word %q: say what it does in plain words", m)
	}
	if labelRe.MatchString(t) {
		add("an uppercase numbered or // label: the heading alone says what the section is")
	}
	if m := pathRe.FindStringSubmatch(t); m != nil {
		add("file path %s: the reader does not need it; link the thing or drop it", m[2])
	}
	if proofRe.MatchString(t) {
		add("a raw \"(proof: ...)\" tail: the proof goes in detail, not here")
	}
	if shaRe.MatchString(strings.Trim(t, "`*_ ")) {
		add("a bare sha: say what changed; put the sha in detail")
	}
	if jsonKeyRe.MatchString(t) {
		add("a JSON key: this is data, not words for the reader")
	}
	return out
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

// mdHeadingText returns the words of a Markdown heading (# ...) or a :::more title, "" for any other line.
func mdHeadingText(t string) string {
	switch {
	case strings.HasPrefix(t, "#"):
		return strings.TrimSpace(strings.TrimLeft(t, "#"))
	case strings.HasPrefix(t, ":::more"):
		return strings.TrimSpace(strings.TrimPrefix(t, ":::more"))
	}
	return ""
}

// specSmells runs the smell check over the text a page reader sees first in a JSON spec: the heading, eyebrow,
// lede, stat labels, section headings and the title and sub line of each accordion item and decision.
func specSmells(s *Spec) []string {
	var out []string
	chk := func(path, where, text string) {
		for _, m := range uiSmells(where, text) {
			out = append(out, path+": "+m)
		}
	}
	chk("heading", "heading", s.Heading)
	chk("eyebrow", "eyebrow", s.Eyebrow)
	chk("lede", "short version", s.Lede)
	for i, st := range s.Stats {
		chk(fmt.Sprintf("stats[%d]", i), "stat", st.Label)
	}
	for i, sec := range s.Sections {
		p := fmt.Sprintf("sections[%d]", i)
		chk(p+".heading", "heading", sec.Heading)
		for j, it := range sec.Accordion {
			chk(fmt.Sprintf("%s.items[%d]", p, j), "heading", it.Title)
			chk(fmt.Sprintf("%s.items[%d].sub", p, j), "heading", it.Sub)
		}
		for j, d := range sec.Decisions {
			chk(fmt.Sprintf("%s.decisions[%d]", p, j), "heading", d.Title)
			chk(fmt.Sprintf("%s.decisions[%d].sub", p, j), "heading", d.Sub)
		}
	}
	return out
}
