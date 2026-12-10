package doc

// One Section (a spec section, or a Markdown :::timeline, :::hours or :::decisions block) becomes blocks here. The
// kinds with no shared Go renderer are small html/template pieces (their URLs are filtered by html/template).

import (
	"bytes"
	"cmp"
	"encoding/json"
	"html"
	"html/template"
	"strings"
)

// inliner renders a section's text fields: title for a row title or table head, pill for the short pill text (marks
// removed or kept as typed), rich for text that takes inline marks.
type inliner struct{ title, pill, rich func(string) string }

var specInliner = inliner{title: html.EscapeString, pill: html.EscapeString, rich: func(s string) string { return string(inline(s)) }}

// detailHTML is the hidden popover body of a tile, a pill or a table row ("" when there is nothing to show).
func detailHTML(d Detail) string {
	if !hasDetail(d) {
		return ""
	}
	return `<span class="tipbody" hidden>` + paras(d) + `</span>`
}

// tmplBlock is a block drawn by one named template. source is what it shows if the template fails.
type tmplBlock struct {
	name   string
	data   any
	source any
}

func (t tmplBlock) write(b *strings.Builder, st *mdState) {
	var out bytes.Buffer
	if err := blockTmpl.ExecuteTemplate(&out, t.name, t.data); err != nil {
		src, _ := json.Marshal(t.source)
		failedBlock{source: string(src), reason: t.name + ": " + err.Error()}.write(b, st)
		return
	}
	b.Write(out.Bytes())
	b.WriteString("\n")
}

// keyed is a section plus the key that makes its element ids unique on the page.
type keyed struct {
	Key string
	S   Section
}

var blockTmpl = template.Must(template.New("blocks").Funcs(template.FuncMap{
	"md":      inline,
	"icon":    iconHTML,
	"tl":      buildTimeline,
	"wx":      buildWxStrip,
	"has":     hasDetail,
	"paras":   func(d Detail) template.HTML { return template.HTML(paras(d)) },
	"f":       func(v float64) string { return sprintf1(v) },
	"mul10":   func(v float64) float64 { return v * 10 },
	"rainHot": func() int { return WxRainHot },
	"list": func(texts []string) template.HTML {
		return template.HTML(strings.TrimSuffix(renderBlocks([]block{flatList("", texts, specInliner.rich)}, &mdState{}), "\n"))
	},
	"ruled": func(s Section) []int {
		n := 8
		if s.Lines != nil {
			n = *s.Lines
		}
		return make([]int, n)
	},
}).Parse(blocksSrc))

// sectionBlocks is the body of one checked section.
func sectionBlocks(sec Section, key string, in inliner) []block {
	k := keyed{Key: key, S: sec}
	tmpl := func(data any) []block { return []block{tmplBlock{name: sec.Kind, data: data, source: sec}} }
	switch sec.Kind {
	case "decisions":
		return decisionBlocks(sec, key, in)
	case "accordion":
		var out []block
		for i, it := range sec.Accordion {
			title := in.title(it.Title)
			if it.Sub != "" {
				title += " <em>" + in.rich(it.Sub) + "</em>"
			}
			aside := "<span></span>"
			if it.Pill != "" {
				aside = pillHTML("pill", in.rich(it.Pill), it.PillDetail)
			}
			var body []block
			if len(it.Body) > 0 {
				body = append(body, divBlock{class: "wide", kids: []block{flatList("", it.Body, in.rich)}})
			}
			if t := it.Table; t != nil {
				body = append(body, divBlock{class: "wide scroll", kids: []block{specTable(t.Columns, t.Rows, t.RowDetails, in)}})
			}
			out = append(out, rowBlock{n: i + 1, title: title, aside: aside, open: it.Open, bodyOnLines: true, body: body})
		}
		return out
	case "table":
		return []block{divBlock{class: "scroll", kids: []block{specTable(sec.Columns, sec.Rows, sec.RowDetails, in)}}}
	case "list":
		return []block{flatList("plain", sec.List, in.rich)}
	case "receipt":
		var r receiptBlock
		for _, x := range sec.Receipt {
			row := receiptRow{label: in.rich(x.Label), value: x.Value, sum: x.Sum}
			if x.Note != "" {
				row.note = in.rich(x.Note)
			}
			r = append(r, row)
		}
		return []block{r}
	case "cards":
		return tmpl(sec.Cards)
	case "hours":
		return tmpl(sec.Hours)
	case "shots":
		return tmpl(sec.Shots)
	case "wxstrip", "figure", "notes":
		return tmpl(sec)
	case "timeline":
		return tmpl(k)
	}
	return []block{failedBlock{source: sec.Heading, reason: "unknown kind " + sec.Kind}}
}

func specTable(cols []string, rows [][]string, details []Detail, in inliner) tableBlock {
	var t tableBlock
	for _, c := range cols {
		t.head = append(t.head, in.title(c))
	}
	for i, r := range rows {
		var cells []string
		for _, c := range r {
			cells = append(cells, in.rich(c))
		}
		t.rows = append(t.rows, cells)
		tip := ""
		if i < len(details) {
			tip = detailHTML(details[i])
		}
		t.tips = append(t.tips, tip)
	}
	return t
}

// pillHTML is the right-hand pill of a row; with a detail it opens a popover.
func pillHTML(class, text string, d Detail) string {
	if hasDetail(d) {
		class += ` tip tip-box" tabindex="0`
	}
	return `<span class="` + class + `">` + text + detailHTML(d) + `</span>`
}

// decisionBlocks draws a decisions section: filter chips, one row per decision, and the copy-reply box.
func decisionBlocks(sec Section, key string, in inliner) []block {
	var out []block
	if sec.FilterBy == "tags" {
		fk := sec.FilterKey
		if fk == "" {
			fk = "tag"
		}
		if len(sec.FacetTags) > 0 { // two groups sit side by side, wrapping on a narrow screen
			out = append(out, tmplBlock{name: "chiprow", data: []chipBar{{Key: fk, Chips: filterChips(sec)},
				{Key: cmp.Or(sec.FacetKey, "facet"), Chips: facetChips(sec), Facet: true}}, source: sec})
		} else {
			out = append(out, tmplBlock{name: "chips", data: chipBar{Key: fk, Chips: filterChips(sec)}, source: sec})
		}
	}
	for i, d := range sec.Decisions {
		n := d.N
		if n == 0 {
			n = i + 1
		}
		title := ""
		for j, tg := range d.Tags {
			if j == 0 {
				title += `<span class="tagpill">` + html.EscapeString(tg) + `</span> `
			}
		}
		title += in.title(d.Title)
		for j, tg := range d.Tags {
			if j != 0 {
				title += ` <span class="tagpill">` + html.EscapeString(tg) + `</span>`
			}
		}
		if d.Sub != "" {
			title += " <em>" + in.rich(d.Sub) + "</em>"
		}
		state, pill := d.State, ""
		switch d.State {
		case "done":
			pill = "Done"
		case "hold":
			pill = "On hold"
		default:
			pill = "Pick: " + in.pill(d.Pick)
		}
		if state == "" {
			state = "open"
		}
		field := func(heading string, kids ...block) divBlock { return divBlock{heading: heading, kids: kids} }
		pick := field("Pick", paraBlock{class: "pickline", html: in.rich(d.Pick)})
		pick.class = "wide"
		body := []block{pick}
		if len(d.Why) > 0 {
			body = append(body, field("Why", flatList("", d.Why, in.rich)))
		}
		if len(d.Example) > 0 {
			body = append(body, field("Example", flatList("", d.Example, in.rich)))
		}
		if d.Risk != "" {
			body = append(body, field("Risk", paraBlock{html: in.rich(d.Risk)}))
		}
		if len(d.Proof) > 0 {
			body = append(body, field("Proof", flatList("", d.Proof, in.rich)))
		}
		if d.Ask != nil {
			body = append(body, divBlock{class: "wide", kids: []block{rawBlock(specAskRow(d.Ask))}})
		}
		out = append(out, rowBlock{n: n, title: title, aside: pillHTML("pill "+state, pill, d.PillDetail), open: d.Open,
			tags: d.Tags, facet: d.Facet, bodyOnLines: true, body: body})
	}
	if sec.Reply != nil {
		out = append(out, tmplBlock{name: "reply", data: struct{ Key, Text string }{key, sec.Reply.Text}, source: sec.Reply})
	}
	return out
}

const blocksSrc = `{{define "chipbar"}}<div class="chips" role="group" aria-label="Filter" data-key="{{.Key}}"{{if .Facet}} data-field="facet"{{end}}>{{range .Chips}}<button type="button" class="chip" data-tag="{{.Tag}}">{{.Label}} <b>{{.Count}}</b></button>{{end}}</div>{{end}}
{{define "chips"}}{{template "chipbar" .}}{{end}}
{{define "chiprow"}}<div class="chiprow" style="display:flex;flex-wrap:wrap;gap:0 22px">{{range .}}{{template "chipbar" .}}{{end}}</div>{{end}}
{{define "reply"}}<div class="reply"><pre id="reply{{.Key}}">{{.Text}}</pre><button class="copy" data-for="reply{{.Key}}">Copy reply</button></div>{{end}}
{{define "cards"}}<div class="grid2">{{range .}}<div class="card"><h3>{{.Title}}</h3>{{list .Body}}</div>{{end}}</div>{{end}}
{{define "hours"}}<div class="hours scroll">{{range .}}<div class="hr{{if .Hot}} hot{{end}}"><span class="hl">{{.Label}}</span>{{icon .Icon}}<b>{{.Temp}}</b><span class="hrain">{{if .Rain}}{{.Rain}}{{else}}&nbsp;{{end}}</span></div>{{end}}</div>{{end}}
{{define "wxstrip"}}{{$sec := .}}{{with $v := wx $sec}}{{if $sec.Fold}}<details class="wxfold"><summary>{{md $v.Line}}</summary>{{else if $v.Line}}<p class="wxline">{{md $v.Line}}</p>{{end}}
<div class="wxs" role="img" aria-label="{{$sec.Heading}}: {{$v.Line}}">
<div class="wxicons">{{range $v.Icons}}<span class="wxi wx-{{.Align}}" style="left:{{f .X}}%" title="{{.Label}}">{{.HTML}}</span>{{end}}</div>
<div class="wxplot"><svg viewBox="0 0 1000 100" preserveAspectRatio="none" aria-hidden="true">{{range $v.Bands}}<rect class="wxband" x="{{f (mul10 .X)}}" y="0" width="{{f (mul10 .W)}}" height="100"/>{{end}}{{range $v.Grid}}<line class="wxgrid" x1="0" x2="1000" y1="{{f .}}" y2="{{f .}}"/>{{end}}{{if $v.HasNow}}<line class="wxnow" x1="{{f (mul10 $v.NowX)}}" x2="{{f (mul10 $v.NowX)}}" y1="0" y2="100"/>{{end}}<path class="wxpath" d="{{$v.Path}}"/></svg>{{if $v.HasNow}}<i class="wxdot" style="left:{{f $v.NowX}}%;top:{{f $v.NowY}}%"></i>{{end}}{{range $v.Marks}}<span class="wxm wx-{{.Align}}{{if .Below}} below{{end}}{{if .Now}} now{{end}}{{if .Side}} side-{{.Side}}{{end}}" style="left:{{f .X}}%;top:{{f .Y}}%">{{.Text}}</span>{{end}}</div>
<div class="wxaxis">{{range $v.Ticks}}<span class="wx-{{.Align}}{{if .Thin}} thin{{end}}" style="left:{{f .X}}%">{{.Label}}</span>{{end}}</div>
</div>{{if $v.Legend}}<p class="wxlegend"><i></i>Shaded: {{rainHot}}% or more chance of rain</p>{{end}}{{if $sec.Fold}}</details>{{end}}{{end}}{{end}}
{{define "shots"}}{{range .}}<div class="shot"><div class="shot-h"><h3>{{.Title}}</h3>{{with .Sub}}<span class="sub">{{.}}</span>{{end}}{{with .When}}<span class="when">{{.}}</span>{{end}}</div>
{{if or .Before .After}}<div class="ba">{{if .Before}}<figure><figcaption>Before</figcaption><a href="{{.Before}}"><img src="{{.Before}}" alt="Before: {{.Title}}" loading="lazy"></a></figure>{{end}}{{if .After}}<figure><figcaption class="aft">After</figcaption><a href="{{.After}}"><img src="{{.After}}" alt="After: {{.Title}}" loading="lazy"></a></figure>{{end}}</div>{{end}}
{{if .Clip}}<figure class="clip"><figcaption>Clip</figcaption><video src="{{.Clip}}" controls muted playsinline preload="metadata"></video></figure>{{end}}
{{with .Body}}{{list .}}{{end}}{{with .Missing}}<p class="miss">{{.}}</p>{{end}}</div>{{end}}{{end}}
{{define "figure"}}<figure class="fig"><a href="{{.Src}}"><img src="{{.Src}}" alt="{{.Alt}}"></a>{{with .Caption}}<figcaption>{{md .}}</figcaption>{{end}}</figure>{{end}}
{{define "notes"}}<div class="notes" aria-hidden="true">{{range ruled .}}<div class="ruled"></div>{{end}}</div>{{end}}
{{define "timeline"}}{{$k := .Key}}{{$sec := .S}}{{with $v := tl $sec}}<div class="tl scroll"><svg viewBox="0 0 {{f .W}} {{f .H}}" role="img" aria-label="{{$sec.Heading}}">
{{range .Shades}}<rect class="shade" x="{{f .X}}" y="{{f .Y}}" width="{{f .W}}" height="{{f .H}}" rx="6"/><text class="shadelbl" x="{{f .LX}}" y="{{f .LY}}">{{.Label}}</text>{{end}}
{{range .Ticks}}<line class="grid" x1="{{f .X}}" x2="{{f .X}}" y1="28" y2="{{f $v.AxisY}}"/><text class="tick" x="{{f .X}}" y="{{f $v.AxisY}}" dy="16" text-anchor="middle">{{.Label}}</text>{{end}}
{{range .Lanes}}<text class="lane" x="0" y="{{f .Y}}" dy="4">{{.Name}}</text><line class="laneline" x1="120" x2="960" y1="{{f .Y}}" y2="{{f .Y}}"/>{{end}}
{{range $ei, $e := $v.Events}}{{if has $e.Detail}}<g class="tip" tabindex="0" data-tipsrc="tl{{$k}}e{{$ei}}"><circle cx="{{f $e.X}}" cy="{{f $e.Y}}" r="16" fill="transparent"/><line class="conn" x1="{{f $e.X}}" x2="{{f $e.X}}" y1="{{f $e.Y}}" y2="{{f $e.ConnY2}}"/><circle class="d-{{$e.Tone}}" cx="{{f $e.X}}" cy="{{f $e.Y}}" r="6"/><text x="{{f $e.LX}}" y="{{f $e.LY}}" text-anchor="{{$e.Anchor}}">{{$e.Label}}</text></g>{{else}}<line class="conn" x1="{{f $e.X}}" x2="{{f $e.X}}" y1="{{f $e.Y}}" y2="{{f $e.ConnY2}}"/><circle class="d-{{$e.Tone}}" cx="{{f $e.X}}" cy="{{f $e.Y}}" r="6"><title>{{$e.At}} {{$e.Label}}</title></circle><text x="{{f $e.LX}}" y="{{f $e.LY}}" text-anchor="{{$e.Anchor}}">{{$e.Label}}</text>{{end}}{{end}}
</svg>{{range $ei, $e := $v.Events}}{{if has $e.Detail}}<span class="tipbody" hidden id="tl{{$k}}e{{$ei}}">{{paras $e.Detail}}</span>{{end}}{{end}}</div>{{end}}{{end}}
`
