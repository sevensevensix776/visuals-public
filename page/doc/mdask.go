package doc

// The decision card of `page md` ([!ASK]).  ("this format seems weird", "what's ask?", "we should
// have bullets?"): a card is a "Decision" title, the question as the headline, then one row per label with the
// label in bold on the left. A value with several sentences or several "- " lines is a bullet list. The Next row
// is emphasized and carries the exact reply words in a copyable chip. Both written forms render the same card:
//
//	> [!ASK]                      the block form: one label per line, values as bullets
//	> **What happened**
//	> - first fact
//
//	[!ASK] **Question:** ... **What happened**: ... **Next**: ... [/!ASK]     the inline form: labels in one paragraph

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	// askLabelAnyRe finds a bold label anywhere in a line (the inline form puts them all in one paragraph).
	askLabelAnyRe = regexp.MustCompile(`\*\*(?:What happened|Proposal|Risk|Next|Question|Who|When):?\*\*:?`)
	askBulletRe   = regexp.MustCompile(`^[-*]\s+(.*)$`)
	askQuoteRe    = regexp.MustCompile("[\"“]([^\"“”]{2,80})[\"”]")
	// askSentRe marks a sentence end: . ! or ? then a space, when the next word starts with a capital, quote, backtick or digit.
	askSentRe = regexp.MustCompile(`[.!?]["')\]]?\s+[A-Z"'\x60(\[]`)
	askAbbrev = []string{"e.g", "i.e", "vs", "etc", "approx", "no"}
)

// askExpand splits every line at each bold label, so the inline form becomes one label per line.
func askExpand(body []string) []string {
	var out []string
	for _, l := range body {
		idx := askLabelAnyRe.FindAllStringIndex(l, -1)
		if len(idx) == 0 {
			out = append(out, l)
			continue
		}
		if pre := strings.TrimSpace(l[:idx[0][0]]); pre != "" && pre != "-" && pre != "*" { // text before the first label continues the line above
			out = append(out, pre)
		}
		for k, m := range idx {
			end := len(l)
			if k+1 < len(idx) {
				end = idx[k+1][0]
			}
			out = append(out, strings.TrimSpace(l[m[0]:end]))
		}
	}
	return out
}

// askSentences splits one value into sentences ("Cost: about 2 days (one table, two tools, seed). A new table ...").
// It never splits after e.g., i.e., vs. or inside a code span, and returns the text whole when it has one sentence.
func askSentences(s string) []string {
	s = strings.TrimSpace(s)
	var out []string
	start := 0
	for _, m := range askSentRe.FindAllStringIndex(s, -1) {
		head := s[start:m[0]]
		if strings.Count(s[:m[0]], "`")%2 == 1 { // inside a code span
			continue
		}
		low := strings.ToLower(head)
		abbr := false
		for _, a := range askAbbrev {
			if strings.HasSuffix(low, a) && (len(low) == len(a) || low[len(low)-len(a)-1] == ' ' || low[len(low)-len(a)-1] == '(') {
				abbr = true
			}
		}
		if abbr || len(head) < 3 {
			continue
		}
		// the sentence ends at the punctuation; the quote or bracket that may follow it stays with it
		end := m[0] + 1
		for end < len(s) && strings.ContainsRune("\"')]", rune(s[end])) {
			end++
		}
		out = append(out, strings.TrimSpace(s[start:end]))
		start = end
	}
	if rest := strings.TrimSpace(s[start:]); rest != "" {
		out = append(out, rest)
	}
	return out
}

// askBullets turns one label's items into bullet texts: several items stay as they are; one item is cut into sentences.
func askBullets(items []string) []string {
	if len(items) == 1 {
		return askSentences(items[0])
	}
	return items
}

// askValueHTML is a value as one line of text, or a list when it has more than one bullet.
func askValueHTML(bullets []string) string {
	if len(bullets) == 1 {
		return `<div class="v">` + mdInline(bullets[0]) + `</div>`
	}
	var b strings.Builder
	b.WriteString(`<div class="v"><ul>`)
	for _, x := range bullets {
		b.WriteString("<li>" + mdInline(x) + "</li>")
	}
	b.WriteString("</ul></div>")
	return b.String()
}

// mdAsk builds the decision card when all four bold labels are there. Question, Who and When are optional.
// ok is false when a label is missing (the caller then draws a plain callout).
func mdAsk(body []string, n int, st *mdState) (string, bool) {
	parts := map[string][]string{}
	cur := ""
	pin, orderID := "", ""
	for _, l := range askExpand(body) {
		t := strings.TrimSpace(l)
		if m := mdOrderRe.FindStringSubmatch(t); m != nil {
			pin, orderID, cur = m[1], m[2], "" // not a row; the buttons are cortana:// links
		} else if m := mdAskRe.FindStringSubmatch(t); m != nil {
			cur = m[1]
			if v := strings.TrimSpace(m[2]); v != "" {
				parts[cur] = append(parts[cur], v)
			} else if _, seen := parts[cur]; !seen {
				parts[cur] = []string{}
			}
		} else if cur != "" && t != "" {
			if bm := askBulletRe.FindStringSubmatch(t); bm != nil {
				parts[cur] = append(parts[cur], strings.TrimSpace(bm[1]))
			} else if k := len(parts[cur]); k > 0 {
				parts[cur][k-1] += " " + t
			} else {
				parts[cur] = append(parts[cur], t)
			}
		}
	}
	for _, k := range mdAskKeys {
		if len(parts[k]) == 0 {
			return "", false
		}
	}
	text := func(k string) string { return strings.TrimSpace(strings.Join(parts[k], " ")) }
	num := strconv.Itoa(n)
	// With a Question it is the headline. Without one the first sentence of the Proposal is the headline and the
	// Proposal row keeps the rest, so the same sentence never shows twice (personal-ai 2026-11-19 15:16).
	q := text("Question")
	prop := askBullets(parts["Proposal"])
	if q == "" {
		q, prop = prop[0], prop[1:]
	}
	var b strings.Builder
	b.WriteString(`<div class="ask"><div class="n">` + num + `</div><div>`)
	meta := []string{"Decision"}
	for _, k := range []string{"Who", "When"} {
		if v := text(k); v != "" {
			meta = append(meta, v)
		}
	}
	b.WriteString(`<div class="meta"><span class="k">` + mdInline(strings.Join(meta, " · ")) + `</span></div>`)
	b.WriteString(`<div class="q">` + mdInline(q) + `</div></div><div class="rows">`)
	pre := askCopyPrefix(st, n, q)
	at := html.EscapeString
	row := func(label string, bullets []string, cls, extra string) {
		if len(bullets) == 0 {
			return
		}
		b.WriteString(`<div class="r` + cls + `"><span class="k">` + label + `</span><div>` + askValueHTML(bullets) + extra + `</div></div>`)
	}
	row("What happened", askBullets(parts["What happened"]), "", "")
	row("Proposal", prop, "", "")
	row("Risk", askBullets(parts["Risk"]), "", "")
	chip := ""
	if m := askQuoteRe.FindStringSubmatch(text("Next")); m != nil {
		chip = `<button type="button" class="rbtn chip" data-copy="` + at(pre+m[1]) + `" title="Copy this reply">` + at(m[1]) + `</button>`
	}
	row("Next", askBullets(parts["Next"]), " next", chip)
	if pin != "" {
		b.WriteString(`</div>` + askRow(pin, orderID, []string{"Yes, take the pick"}, nil, "opens the decision in Cortana") + `</div>` + "\n")
		return b.String(), true
	}
	b.WriteString(`</div><div class="reply"><button type="button" class="rbtn yes" data-copy="` + at(pre+"yes") + `">Yes, take the pick</button><button type="button" class="rbtn" data-copy="` + at(pre+"other: ") + `">Something else</button><span class="rhint">copies the reply, with the doc and decision, to paste in chat</span></div></div>` + "\n")
	return b.String(), true
}

// mdAskInline reads the bare form that starts at lines[i]: "[!ASK]" (the rest of that line may carry labels), the
// body, then a line that holds "[/!ASK]". With no closing line the block ends at the next blank line. It returns
// the body lines and the next index, or ok false when lines[i] does not start one.
func mdAskInline(lines []string, i int) (body []string, next int, ok bool) {
	t := strings.TrimSpace(lines[i])
	if !strings.HasPrefix(t, "[!ASK]") {
		return nil, i, false
	}
	closed := -1
	for j := i; j < len(lines); j++ {
		if strings.Contains(lines[j], "[/!ASK]") {
			closed = j
			break
		}
		if j > i && strings.TrimSpace(lines[j]) == "" {
			break
		}
	}
	end := closed
	if closed < 0 {
		end = i
		for end+1 < len(lines) && strings.TrimSpace(lines[end+1]) != "" {
			end++
		}
	}
	for j := i; j <= end; j++ {
		l := lines[j]
		if j == i {
			l = strings.TrimPrefix(strings.TrimSpace(l), "[!ASK]")
		}
		l = strings.ReplaceAll(l, "[/!ASK]", "")
		if strings.TrimSpace(l) != "" {
			body = append(body, strings.TrimSpace(l))
		}
	}
	return body, end + 1, true
}
