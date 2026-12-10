package doc

// The Markdown forms of the blocks that began as spec section kinds: :::timeline, :::hours and :::decisions. Each
// body is plain lines, so it reads as text on GitHub. Each builds the same Section a spec does, passes the same
// checks and draws with the same renderer. A block that fails shows its source and the reason.
//
//	:::timeline start=10:00 end=15:00 title="Your window"
//	shade | 10:20-14:05 | away
//	You | 10:20 | left | you
//	Jobs | 11:25 | key rotated | live | The old key was 11 months old.
//	:::
//
//	:::hours
//	9a | rain | 63° | 97% {hot}
//	4p | cloudy | 66°
//	:::
//
//	:::decisions filter_by=tags
//	### Ship the parser
//	- **Pick:** Yes, deploy now
//	- **Tags:** cortana, To try
//	- **Why:** 12 of 12 samples parse.
//	:::

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var mdFieldRe = regexp.MustCompile(`^(?:[-*]\s+)?\*\*([A-Za-z ]+?):?\*\*:?\s*(.*)$`)

var mdInliner = inliner{title: mdInline, pill: func(s string) string { return html.EscapeString(mdPlain(s)) }, rich: mdInline}

// mdSectionBlock is one of the three blocks. Its element ids are numbered when it is drawn.
type mdSectionBlock struct {
	sec    Section
	source string
	errs   []string
}

func (m mdSectionBlock) write(b *strings.Builder, st *mdState) {
	if len(m.errs) > 0 {
		failedBlock{source: m.source, reason: strings.Join(m.errs, "; ")}.write(b, st)
		return
	}
	st.sections++
	st.decisions = st.decisions || m.sec.Kind == "decisions"
	kids := sectionBlocks(m.sec, "m"+strconv.Itoa(st.sections), mdInliner)
	if m.sec.FilterBy != "" { // the chip script filters the rows beside the chips
		st.chips = true
		b.WriteString("<section>")
		writeBlocks(b, kids, st)
		b.WriteString("</section>\n")
		return
	}
	writeBlocks(b, kids, st)
}

// parseMdSection reads one block; kind is timeline, hours or decisions.
func parseMdSection(kind, arg string, body []string) mdSectionBlock {
	m := mdSectionBlock{sec: Section{Kind: kind, Heading: strings.ToUpper(kind[:1]) + kind[1:]},
		source: ":::" + strings.TrimSpace(kind+" "+arg) + "\n" + strings.Join(body, "\n") + "\n:::"}
	fail := func(f string, a ...any) { m.errs = append(m.errs, fmt.Sprintf(f, a...)) }
	bare, kv := blockArgs(arg)
	allowed := map[string][]string{"timeline": {"start", "end", "title", "lanes"}, "hours": {},
		"decisions": {"filter_by", "filter_key", "filter_tags"}}[kind]
	for k := range kv {
		if !slices.Contains(allowed, k) {
			fail("unknown setting %q", k)
		}
	}
	if len(bare) > 0 {
		fail("unknown word %q", bare[0])
	}
	var lines []string
	for _, l := range body {
		if t := strings.TrimSpace(l); t != "" {
			lines = append(lines, t)
		}
	}
	s := &m.sec
	switch kind {
	case "timeline":
		s.Start, s.End, s.Lanes = kv["start"], kv["end"], commaList(kv["lanes"])
		if kv["title"] != "" {
			s.Heading = kv["title"]
		}
		fixedLanes := len(s.Lanes) > 0
		for _, l := range lines {
			p := pipeFields(l, 5)
			if p[0] == "shade" {
				from, to, _ := strings.Cut(p[1], "-")
				s.Shade = append(s.Shade, Shade{From: strings.TrimSpace(from), To: strings.TrimSpace(to), Label: p[2]})
				continue
			}
			if !fixedLanes && !slices.Contains(s.Lanes, p[0]) {
				s.Lanes = append(s.Lanes, p[0])
			}
			e := Event{Lane: p[0], At: p[1], Label: p[2], Tone: p[3]}
			if e.Tone == "" {
				e.Tone = "live"
			}
			if p[4] != "" {
				e.Detail = Detail{p[4]}
			}
			s.Events = append(s.Events, e)
		}
		if len(s.Events) == 0 {
			fail("no events (write: lane | HH:MM | label | you, live or waiting)")
		}
		m.errs = append(m.errs, checkTimeline("timeline", *s)...)
	case "hours":
		for _, l := range lines {
			rest, hot := strings.CutSuffix(l, "{hot}")
			p := pipeFields(rest, 4)
			s.Hours = append(s.Hours, Hour{Label: p[0], Icon: p[1], Temp: p[2], Rain: p[3], Hot: hot})
		}
		m.errs = append(m.errs, checkHours("hours", *s)...)
	case "decisions":
		s.FilterBy, s.FilterKey, s.FilterTags = kv["filter_by"], kv["filter_key"], commaList(kv["filter_tags"])
		field := ""
		add := func(v string) {
			if v == "" {
				return
			}
			d := &s.Decisions[len(s.Decisions)-1]
			switch field {
			case "pick":
				d.Pick = strings.TrimSpace(d.Pick + " " + v)
			case "sub":
				d.Sub = strings.TrimSpace(d.Sub + " " + v)
			case "risk":
				d.Risk = strings.TrimSpace(d.Risk + " " + v)
			case "state":
				d.State = v
			case "tags":
				d.Tags = append(d.Tags, commaList(v)...)
			case "why":
				d.Why = append(d.Why, v)
			case "example":
				d.Example = append(d.Example, v)
			case "proof":
				d.Proof = append(d.Proof, v)
			default:
				fail("%q is not under a label", v)
			}
		}
		for _, l := range lines {
			if g := mdHeading.FindStringSubmatch(l); g != nil {
				s.Decisions = append(s.Decisions, Decision{Title: g[2]})
				field = ""
				continue
			}
			if len(s.Decisions) == 0 {
				fail("start each decision with a ### Title line")
				break
			}
			if g := mdFieldRe.FindStringSubmatch(l); g != nil {
				field = strings.ToLower(g[1])
				if !slices.Contains([]string{"pick", "sub", "risk", "state", "tags", "why", "example", "proof"}, field) {
					fail("unknown label %q (Pick, Sub, Why, Example, Risk, Proof, Tags, State)", g[1])
					field = ""
					continue
				}
				add(strings.TrimSpace(g[2]))
				continue
			}
			if g := askBulletRe.FindStringSubmatch(l); g != nil {
				l = g[1]
			}
			add(l)
		}
		m.errs = append(m.errs, checkDecisions("decisions", *s)...)
	}
	return m
}

// pipeFields splits "a | b | c" into exactly n trimmed fields; the last one keeps any further pipes.
func pipeFields(l string, n int) []string {
	p := strings.SplitN(l, "|", n)
	for i := range p {
		p[i] = strings.TrimSpace(p[i])
	}
	for len(p) < n {
		p = append(p, "")
	}
	return p
}

func commaList(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// mdDecisionsCSS keeps a decision row's field headings small: .md h4 would otherwise win over .body h4. It is added
// only to a page that holds such a block, so other pages do not change.
const mdDecisionsCSS = `<style>.md .body h4{font-size:.75rem;color:var(--muted);margin:0 0 4px}</style>
`
