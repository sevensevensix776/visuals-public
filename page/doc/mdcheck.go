package doc

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Problem is one thing wrong with a doc, with its 1-based line.
type Problem struct {
	Line int
	Msg  string
}

func (p Problem) String() string { return fmt.Sprintf("line %d: %s", p.Line, p.Msg) }

// warnPrefix starts the Msg of advice (a long short-version line, an inline ASK): it prints but does not fail the check.
const warnPrefix = "warning: "

// Errors counts the problems that fail the check (warnings do not).
func Errors(ps []Problem) int {
	n := 0
	for _, p := range ps {
		if !strings.HasPrefix(p.Msg, warnPrefix) {
			n++
		}
	}
	return n
}

// shortLineWords: a short-version line longer than this should be bullets.
const shortLineWords = 60

var (
	dateRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	askLabels = []string{"What happened", "Proposal", "Risk", "Next"}
	// One status list (the doc standard). "current" is an alias of "active";
	// "history" marks a closed record kept for reference.
	validState = map[string]bool{"draft": true, "active": true, "current": true, "decided": true, "shipped": true,
		"superseded": true, "history": true}
)

// The six-field card (phase 5 of the one-renderer plan): a doc updated on or after sixFieldFrom is warned when a
// decision lacks one of the six. It is a warning, never an error, so every four-label decision stays valid; the
// plan's warning month ends on 2026-12-27, and making it stricter after that is a separate decision.
const sixFieldFrom = "2026-11-27"

var sixFields = []string{"What it is", "What happened", "Proposal", "If you say no", "Risk", "Next"}

// longDocLines: a doc longer than this needs a :::more block.
const longDocLines = 120

// CheckDoc validates a Markdown doc against DOC-SHAPE.md and returns every problem (nil = fine).
func CheckDoc(text string) []Problem {
	var out []Problem
	add := func(line int, f string, a ...any) { out = append(out, Problem{line, fmt.Sprintf(f, a...)}) }
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	// 1. Front matter.
	keys, vals, _ := frontMatter(strings.Join(lines, "\n"))
	body := 0 // index of the first line after the front matter
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				body = i + 1
				break
			}
		}
	}
	if body == 0 {
		add(1, "no front matter: start the file with --- title, owner, status, updated ---")
	}
	for _, k := range []string{"title", "owner", "status", "updated"} {
		if strings.TrimSpace(vals[k]) == "" {
			add(1, "front matter is missing %q", k)
		}
	}
	_ = keys
	if u := vals["updated"]; u != "" && !dateRe.MatchString(u) {
		add(1, "updated %q is not YYYY-MM-DD", u)
	}
	if s := vals["status"]; s != "" && !validState[strings.ToLower(s)] {
		add(1, "status %q is not one of draft, active, decided, shipped, superseded, history (current = active)", s)
	}

	// Walk the body: fences, H1s, :::blocks, ASK callouts.
	inFence, h1s, h1line, moreCount := false, 0, 0, 0
	var open []string
	var openLine []int
	for i := body; i < len(lines); i++ {
		l := lines[i]
		n := i + 1
		// A mermaid fence renders as a block of source text, not a diagram.
		if t := strings.TrimSpace(l); !inFence && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			if info := strings.Fields(strings.TrimLeft(t, "`~")); len(info) > 0 && strings.EqualFold(info[0], "mermaid") {
				add(n, "a mermaid code block shows as raw text: draw it in D2 inside :::diagram d2 (see visuals docs/STYLE.md)")
			}
		}
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		// A diagram's source is not Markdown: its "# ..." comments are not headings.
		if k := len(open); k > 0 && open[k-1] == "diagram" && strings.TrimSpace(l) != ":::" {
			continue
		}
		if strings.HasPrefix(l, "# ") {
			h1s++
			if h1s == 1 {
				h1line = i
			}
		}
		t := strings.TrimSpace(l)
		if h := mdHeadingText(t); h != "" {
			for _, m := range uiSmells("heading", h) {
				add(n, "%s", m)
			}
		}
		switch {
		case strings.HasPrefix(t, ":::more"):
			moreCount++
			open = append(open, "more")
			openLine = append(openLine, n)
		case strings.HasPrefix(t, ":::diagram"):
			if f := strings.Fields(t[len(":::diagram"):]); len(f) == 0 || !slices.Contains(DiagramEngines, f[0]) {
				add(n, ":::diagram needs one engine: %s", strings.Join(DiagramEngines, ", "))
			} else if f[0] == "mermaid" {
				out = append(out, Problem{n, warnPrefix + ":::diagram mermaid: the house rule is D2 (:::diagram d2, see visuals docs/STYLE.md)"})
			}
			open = append(open, "diagram")
			openLine = append(openLine, n)
		case strings.HasPrefix(t, ":::tiles"), strings.HasPrefix(t, ":::chart"), strings.HasPrefix(t, ":::table"), strings.HasPrefix(t, ":::query"), strings.HasPrefix(t, ":::filters"), strings.HasPrefix(t, ":::metrics"), strings.HasPrefix(t, ":::timeline"), strings.HasPrefix(t, ":::hours"), strings.HasPrefix(t, ":::decisions"), strings.HasPrefix(t, ":::compare"):
			open = append(open, strings.Fields(t[3:])[0])
			openLine = append(openLine, n)
		case strings.HasPrefix(t, ":::tracker"):
			if _, _, inner, _, ok := mdFence(lines, i); ok {
				if _, errs := parseTracker(inner); len(errs) > 0 {
					add(n, ":::tracker: %s", strings.Join(errs, "; "))
				}
			}
			open = append(open, "tracker")
			openLine = append(openLine, n)
		case strings.HasPrefix(t, ":::problems"):
			if _, _, inner, _, ok := mdFence(lines, i); ok {
				if _, errs := parseProblems(inner); len(errs) > 0 {
					add(n, ":::problems: %s", strings.Join(errs, "; "))
				}
			}
			open = append(open, strings.Fields(t[3:])[0])
			openLine = append(openLine, n)
		case t == ":::":
			if len(open) == 0 {
				add(n, "a ::: closes nothing")
			} else {
				open = open[:len(open)-1]
				openLine = openLine[:len(openLine)-1]
			}
		}
	}
	for k := range open {
		add(openLine[k], "the :::%s block opened here is never closed", open[k])
	}
	switch {
	case h1s == 0:
		add(body+1, "no # Title heading")
	case h1s > 1:
		add(h1line+1, "%d level-1 headings: use one # Title and ## for sections", h1s)
	}

	// 2. The 3-line short version right under the H1.
	if h1s >= 1 {
		j := h1line + 1
		for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
			j++
		}
		var block []string
		for j < len(lines) && strings.TrimSpace(lines[j]) != "" {
			block = append(block, lines[j])
			j++
		}
		short := true
		for _, b := range block {
			if strings.HasPrefix(strings.TrimSpace(b), "#") || strings.HasPrefix(strings.TrimSpace(b), ":::") || strings.HasPrefix(strings.TrimSpace(b), "> [!") {
				short = false
			}
		}
		if short {
			for k, bl := range block {
				for _, m := range uiSmells("short version", bl) {
					add(h1line+2+k, "%s", m)
				}
				if w := len(strings.Fields(bl)); w > shortLineWords {
					out = append(out, Problem{h1line + 2 + k, fmt.Sprintf(warnPrefix+"short-version line is %d words (over %d): use bullets", w, shortLineWords)})
				}
			}
		}
		if !short || len(block) != 3 {
			add(h1line+2, "the short version under the # Title must be exactly 3 non-empty lines with no blank line (found %d)", map[bool]int{true: len(block), false: 0}[short])
		}
	}

	// 3. Every [!ASK] complete and in order.
	for i := body; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		var blk []string
		switch {
		case t == "> [!ASK]":
			for j := i + 1; j < len(lines) && strings.HasPrefix(lines[j], ">"); j++ {
				blk = append(blk, lines[j])
			}
		case strings.HasPrefix(t, "[!ASK]"):
			ab, _, _ := mdAskInline(lines, i)
			blk = ab
			out = append(out, Problem{i + 1, warnPrefix + "inline [!ASK] ... [/!ASK]: write it as a quote (> [!ASK]) with one bold label per line and bullets under it"})
		default:
			continue
		}
		for _, l := range blk {
			if len(askLabelAnyRe.FindAllString(l, -1)) > 1 {
				out = append(out, Problem{i + 1, warnPrefix + "[!ASK] has several labels in one paragraph: put each label on its own line, with bullets under it"})
				break
			}
		}
		joined := strings.Join(blk, "\n")
		if u := vals["updated"]; dateRe.MatchString(u) && u >= sixFieldFrom {
			var missing []string
			for _, lab := range sixFields {
				if !strings.Contains(joined, "**"+lab+"**") && !strings.Contains(joined, "**"+lab+":**") {
					missing = append(missing, "**"+lab+"**")
				}
			}
			if len(missing) > 0 {
				out = append(out, Problem{i + 1, warnPrefix + "[!ASK] six-field card: missing " + strings.Join(missing, ", ") + " (DOC-SHAPE.md)"})
			}
		}
		last := -1
		for _, lab := range askLabels {
			at := strings.Index(joined, "**"+lab+"**")
			if at < 0 {
				add(i+1, "[!ASK] is missing the label **%s**", lab)
				continue
			}
			if at < last {
				add(i+1, "[!ASK] label **%s** is out of order (What happened, Proposal, Risk, Next)", lab)
			}
			last = at
		}
	}

	// 4. Queries: well formed, from a source the front matter lists, and every query= names one.
	out = append(out, checkQueries(lines, vals)...)

	// 4b. Filter blocks: each :::filters line parses, and filtered blocks have a filter bar to answer to.
	out = append(out, checkFilters(lines)...)

	// 4c. Dense list items.
	if u := vals["updated"]; dateRe.MatchString(u) && u >= densityFrom {
		out = append(out, checkDensity(lines, body)...)
	}

	// 5. A long doc needs :::more.
	if len(lines) > longDocLines && moreCount == 0 {
		add(1, "the doc has %d lines and no :::more block: move detail under :::more Title ... :::", len(lines))
	}
	return out
}

var queryRefRe = regexp.MustCompile(`^:::\s*(?:chart|table|tiles|metrics)\b.*\bquery=([^\s"]+)`)

// checkQueries: each :::query is well formed and uses a source on the doc's "sources:" line, and each query= names
// a :::query in the doc. (Whether the source is allowed on this Mac is page refresh's check: its allowlist.)
func checkQueries(lines []string, vals map[string]string) []Problem {
	qs, out := Queries(strings.Join(lines, "\n"))
	allowed := map[string]bool{}
	for _, s := range DocSources(vals) {
		allowed[s] = true
	}
	names := map[string]bool{}
	for _, q := range qs {
		names[q.Name] = true
		if !allowed[q.Source] {
			out = append(out, Problem{q.Line, fmt.Sprintf(":::query %s uses source %q, which the front matter does not list (add sources: %s)", q.Name, q.Source, q.Source)})
		}
	}
	fenced := false
	for i, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
		}
		if fenced {
			continue
		}
		if m := queryRefRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil && !names[m[1]] {
			out = append(out, Problem{i + 1, fmt.Sprintf("query=%s: no :::query %s in this doc", m[1], m[1])})
		}
	}
	return out
}
