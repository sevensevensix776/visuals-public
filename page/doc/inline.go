package doc

import (
	"html"
	"html/template"
	"regexp"
	"strings"
)

// inline renders the only markup text fields allow:
//
//	**bold**, `code`, [text](https://link) and [[visible text|context text]]
//
// Everything else, including any HTML, is escaped. Unmatched markers stay literal.
// [[a|b]] becomes a dotted-underline span whose context shows in the popover
// (see the script in render.go). The visible part takes **bold** and `code`; the
// context takes **bold**, `code` and https links.
func inline(s string) template.HTML {
	var b strings.Builder
	for {
		i := strings.Index(s, "[[")
		if i < 0 {
			break
		}
		j := strings.Index(s[i+2:], "]]")
		if j < 0 {
			break
		}
		inner := s[i+2 : i+2+j]
		k := strings.Index(inner, "|")
		if k <= 0 || strings.TrimSpace(inner[k+1:]) == "" || strings.Contains(inner, "[[") {
			// Malformed: keep it literal and move on. `page check` rejects it.
			b.WriteString(marks(s[:i+2], html.EscapeString))
			s = s[i+2:]
			continue
		}
		b.WriteString(marks(s[:i], escLinks))
		b.WriteString(`<span class="tip tip-inline" tabindex="0">` + marks(inner[:k], html.EscapeString) +
			`<span class="tipbody" hidden><span class="tp">` + ctx(inner[k+1:]) + `</span></span></span>`)
		s = s[i+2+j+2:]
	}
	b.WriteString(marks(s, escLinks))
	return template.HTML(b.String())
}

// ctx renders popover text: **bold**, `code`, https links. Nothing else.
func ctx(s string) string { return marks(s, linkify) }

// markupProblem reports a malformed [[...]] in a text field, or "" when fine.
func markupProblem(s string) string {
	for {
		i := strings.Index(s, "[[")
		if i < 0 {
			return ""
		}
		j := strings.Index(s[i+2:], "]]")
		if j < 0 {
			return "has an unclosed [[ (write [[text|context]])"
		}
		inner := s[i+2 : i+2+j]
		if strings.Contains(inner, "[[") {
			return "has a nested [[ inside [[...]]"
		}
		k := strings.Index(inner, "|")
		switch {
		case k < 0:
			return "has [[" + inner + "]] with no | (write [[text|context]])"
		case strings.TrimSpace(inner[:k]) == "":
			return "has [[|...]] with empty visible text"
		case strings.TrimSpace(inner[k+1:]) == "":
			return "has [[" + inner[:k] + "|]] with empty context"
		}
		s = s[i+2+j+2:]
	}
}

// marks applies `code` and **bold**; plain handles the text between them.
func marks(s string, plain func(string) string) string {
	var b strings.Builder
	parts := strings.Split(s, "`")
	for i, p := range parts {
		isCode := i%2 == 1 && i < len(parts)-1 // the last odd part has no closing backtick
		switch {
		case isCode && p != "":
			b.WriteString("<code>" + html.EscapeString(p) + "</code>")
		case isCode:
			b.WriteString("``")
		default:
			if i%2 == 1 {
				b.WriteString("`")
			}
			b.WriteString(bold(p, plain))
		}
	}
	return b.String()
}

func bold(s string, plain func(string) string) string {
	var b strings.Builder
	parts := strings.Split(s, "**")
	for i, p := range parts {
		isBold := i%2 == 1 && i < len(parts)-1
		switch {
		case isBold && p != "":
			b.WriteString("<b>" + html.EscapeString(p) + "</b>")
		case isBold:
			b.WriteString("****")
		default:
			if i%2 == 1 {
				b.WriteString("**")
			}
			b.WriteString(plain(p))
		}
	}
	return b.String()
}

// Only https links: a javascript:, data: or http: URL never matches, so it stays text.
var urlRe = regexp.MustCompile(`https://[^\s<>"']+`)

func linkify(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range urlRe.FindAllStringIndex(s, -1) {
		u := strings.TrimRight(s[m[0]:m[1]], ".,;:!?)")
		if len(u) <= len("https://") {
			continue
		}
		b.WriteString(html.EscapeString(s[last:m[0]]))
		b.WriteString(`<a href="` + html.EscapeString(u) + `" target="_blank" rel="noopener noreferrer">` + html.EscapeString(u) + `</a>`)
		last = m[0] + len(u)
	}
	b.WriteString(html.EscapeString(s[last:]))
	return b.String()
}

// mdLinkRe matches a Markdown link [text](https://...) after HTML escaping (brackets and parens survive it).
var mdLinkRe = regexp.MustCompile(`\[([^\]\[]+)\]\((https?://[^)\s]+)\)`)

// escLinks escapes text, then turns [text](https://...) into a link that opens in a new tab.
func escLinks(s string) string {
	return mdLinkRe.ReplaceAllString(html.EscapeString(s), `<a href="$2" target="_blank" rel="noopener">$1</a>`)
}
