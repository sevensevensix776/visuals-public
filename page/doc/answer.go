package doc

// Decision buttons. A button is a plain link, `cortana://decision/<pin>/<order id>?pick=<n>`: it opens that one ask in
// the Cortana app (Mac window or iPhone sheet) with option n shown as "You picked". The page never writes an answer.
// Why: any process or network peer can read a page, so a page-held token or a web POST cannot tell the user from a script;
// the app answers only when he taps inside it, through its own signed path. A link alone sends nothing.

import (
	"html"
	"net/url"
	"strconv"
	"strings"
)

// askBlockMarker is in the HTML of every block that has decision links.
const askBlockMarker = `data-ask-block`

// decisionURL is the app link for option pick of the ask (pin, order id). pick < 1 or > 9 = no pick: the app opens the
// ask and the person chooses there. The pin and id are path-escaped, so a stray "/" or "?" cannot change the target.
func decisionURL(name, id string, pick int) string {
	u := "cortana://decision/" + url.PathEscape(name) + "/" + url.PathEscape(id)
	if pick >= 1 && pick <= 9 {
		u += "?pick=" + strconv.Itoa(pick)
	}
	return u
}

// askRow builds the link row of one decision. choices, when it has one entry per label, is the option number each link
// names (so the pick can be shown first without renumbering); nil means link i names i+1. "Something else" opens the
// ask with no pick: the app has the Reply field.
func askRow(name, id string, labels []string, choices []int, hint string) string {
	a := html.EscapeString
	var b strings.Builder
	b.WriteString(`<div class="reply ask-block" ` + askBlockMarker + ` data-name="` + a(name) + `" data-id="` + a(id) + `">`)
	for i, l := range labels {
		cls := "rbtn"
		if i == 0 {
			cls += " yes"
		}
		b.WriteString(`<a class="` + cls + `" href="` + a(decisionURL(name, id, choiceAt(choices, i))) + `">` + a(l) + `</a>`)
	}
	b.WriteString(`<a class="rbtn" href="` + a(decisionURL(name, id, 0)) + `">Something else</a>`)
	if hint != "" {
		b.WriteString(`<span class="rhint">` + a(hint) + `</span>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// specAskRow is the row under a decisions item that has an ask.
func specAskRow(ask *Ask) string {
	choices := ask.Choices
	if len(choices) != len(ask.Options) {
		choices = nil
	}
	return askRow(ask.Name, ask.ID, ask.Options, choices, "opens the decision in Cortana")
}

const answerTemplate = `.ask-block{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:10px}
.ask-block .rbtn{font:500 $(--ask-button)/1 inherit;font-family:inherit;padding:$(--ask-button-pad);border-radius:$(--ask-button-radius);border:1px solid var(--line);background:var(--panel);color:var(--fg);cursor:pointer;text-decoration:none;display:inline-block}
.ask-block .rbtn:hover{border-color:var(--accent)}
.ask-block .rbtn.yes{background:var(--accent-fill,var(--accent));border-color:var(--accent-fill,var(--accent));color:#fff}
.ask-block .rhint{font-size:$(--ask-hint);color:var(--muted)}
@media print{.ask-block{display:none}}
`

// choiceAt is the option number of link i.
func choiceAt(choices []int, i int) int {
	if i < len(choices) {
		return choices[i]
	}
	return i + 1
}
