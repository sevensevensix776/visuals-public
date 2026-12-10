package doc

import (
	"embed"
	"fmt"
	"html/template"
	"regexp"
	"strings"
)

//go:generate ./gen.sh

//go:embed assets/*
var assets embed.FS

func sprintf1(v float64) string { return fmt.Sprintf("%.1f", v) }

//go:embed example.json
var exampleJSON []byte

var pageTmpl = template.Must(template.New("page").Funcs(template.FuncMap{
	"md":       inline,
	"headline": headline,
	"icon":     iconHTML,
	"spark":    sparkHTML,
}).Parse(pageSrc))

func hasDetail(d Detail) bool {
	for _, p := range d {
		if strings.TrimSpace(p) != "" {
			return true
		}
	}
	return false
}

// paras renders each detail string as one popover paragraph.
func paras(d Detail) string {
	var b strings.Builder
	for _, p := range d {
		if strings.TrimSpace(p) != "" {
			b.WriteString(`<span class="tp">` + ctx(p) + `</span>`)
		}
	}
	return b.String()
}

type pageData struct {
	CSS      template.CSS
	PrintCSS template.CSS
	Mark     template.HTML
	S        *Spec
	Body     template.HTML
	LB       template.HTML
}

// markHTML returns the 776 mark as inline SVG, shared by every page the tool makes.
func markHTML() (template.HTML, error) {
	mark, err := assets.ReadFile("assets/776-mark.svg")
	if err != nil {
		return "", err
	}
	// The xmlns URL is dead weight inside HTML and would be the page's only URL.
	svg := regexp.MustCompile(`\s+xmlns="[^"]*"`).ReplaceAllString(string(mark), "")
	svg = strings.Replace(svg, "<svg ", `<svg class="mark" role="img" `, 1)
	return template.HTML(svg), nil
}

const pageSrc = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.S.Title}}</title>
<style>{{.CSS}}</style>{{if .S.Dense}}<style>@media screen{.wrap.dense{gap:10px}.dense header{gap:4px!important}.dense h2{font-size:1.15rem}.dense td,.dense th{padding:3px 8px}.dense ul{margin-top:0;margin-bottom:0}.dense .stats{font-size:1rem}.dense .wxs{height:140px}.dense .wxplot{top:46px;bottom:36px}}.wrap.dense{gap:22px}.dense section{gap:10px;padding-top:22px;border-top:1px solid var(--line)}.dense h2{font-size:1.3rem;color:var(--fg)}.dense section:first-of-type{border-top:0;padding-top:4px}.stats .stat{white-space:nowrap;display:inline-flex;align-items:center;gap:4px}.spark{display:inline-block;vertical-align:middle;margin-left:6px;color:var(--accent)}.spark path{fill:none;stroke:currentColor;stroke-width:2}.spark circle{fill:currentColor}.spark.marked{width:120px;height:38px;overflow:visible}.spark text{fill:var(--muted);stroke:none;font:10px var(--font)}.dense h1{font-size:clamp(1.2rem,1.8vw,1.4rem);letter-spacing:-.03em}.dense .xall{position:relative;top:0;margin:0 0 -40px;padding:5px 12px}details.wxfold{background:none;border:0;border-radius:0}.wxfold summary{display:block;padding:0;color:var(--fg)}.wxfold summary::after{content:" \25B8";color:var(--muted)}.wxfold[open] summary{margin-bottom:12px}.wxfold[open] summary::after{content:" \25BE"}</style>{{end}}{{if .PrintCSS}}<style>{{.PrintCSS}}</style>{{end}}</head><body>
<main class="wrap{{if .S.Dense}} dense{{end}}">
<header style="display:flex;flex-direction:column;gap:14px">
<div class="top">{{if .S.Eyebrow}}<div class="eyebrow">{{.S.Eyebrow}}</div>{{else}}<div></div>{{end}}{{.Mark}}</div>
{{if .S.Dense}}<div class="headrow" style="display:flex;flex-wrap:wrap;align-items:baseline;column-gap:28px;row-gap:6px">{{end}}<h1>{{headline .S.Brand .S.Heading}}</h1>
{{if .S.Lede}}<p class="lede">{{md .S.Lede}}</p>{{end}}
{{if .S.Stats}}<p class="stats">{{range $i, $st := .S.Stats}}{{if $i}}<span class="sep" aria-hidden="true">·</span>{{end}}{{if $st.Href}}<a class="stat{{if $st.Hot}} hot{{end}}{{if $st.Spark}} spk{{end}}" href="{{$st.Href}}">{{else}}<span class="stat{{if $st.Hot}} hot{{end}}">{{end}}{{if $st.Icon}}<i class="staticon">{{icon $st.Icon}}</i>{{end}}<b>{{$st.Value}}</b> {{$st.Label}}{{if $st.Spark}} {{spark $st}}{{end}}{{if $st.Href}}</a>{{else}}</span>{{end}}{{end}}</p>{{end}}{{if .S.Dense}}</div>{{end}}
</header>
{{.Body}}{{if .S.Foot}}<p class="foot">{{md .S.Foot}}</p>{{end}}
</main>
<script>
` + tipJS + chipsJS + copyJS + `})();
</script>
{{.LB}}
</body></html>
`

// The spec page script, in three parts: popovers (also on every Markdown page), filter chips (also on a Markdown
// page with a filtered :::decisions block) and the copy-reply button.
const tipJS = `(function(){
window.addEventListener('beforeprint',function(){document.querySelectorAll('details').forEach(function(d){d.open=true})});
var pop=document.createElement('div');pop.id='tip';pop.setAttribute('role','tooltip');pop.hidden=true;document.body.appendChild(pop);
var cur=null,pinned=false,timer=null;
function src(el){return el.querySelector(':scope > .tipbody')||el.querySelector('.tipbody')||document.getElementById(el.getAttribute('data-tipsrc'))}
function place(el){
 var r=el.getBoundingClientRect();pop.style.left='0px';pop.style.top='0px';
 var w=pop.offsetWidth,h=pop.offsetHeight,vw=document.documentElement.clientWidth,vh=window.innerHeight,m=8;
 var x=Math.max(m,Math.min(r.left+r.width/2-w/2,vw-w-m));
 var y=r.bottom+8;
 var side='below';
 if(y+h>vh-m&&r.top-8-h>=m){y=r.top-8-h;side='above'}
 pop.dataset.side=side;pop.style.setProperty('--tx',Math.max(12,Math.min(r.left+r.width/2-x,w-12))+'px');
 pop.style.left=(x+window.pageXOffset)+'px';pop.style.top=(y+window.pageYOffset)+'px';
}
function hide(){clearTimeout(timer);pop.hidden=true;if(cur)cur.removeAttribute('aria-describedby');cur=null;pinned=false}
function show(el,pin){
 var s=src(el);if(!s)return;clearTimeout(timer);
 if(cur&&cur!==el)cur.removeAttribute('aria-describedby');
 pop.replaceChildren();
 Array.prototype.forEach.call(s.childNodes,function(n){pop.appendChild(n.cloneNode(true))});
 cur=el;pinned=!!pin;el.setAttribute('aria-describedby','tip');pop.hidden=false;place(el);
}
function later(){clearTimeout(timer);timer=setTimeout(hide,150)}
document.addEventListener('mouseover',function(e){
 if(e.target.closest('#tip')){clearTimeout(timer);return}
 var t=e.target.closest('.tip');
 if(!t)return;
 if(pinned){clearTimeout(timer);return}
 show(t,false);
});
document.addEventListener('mouseout',function(e){
 if(pinned)return;
 if(e.target.closest('.tip')||e.target.closest('#tip'))later();
});
document.addEventListener('click',function(e){
 var t=e.target.closest('.tip');
 if(t){
  e.preventDefault(); // a pill or tip inside a summary must not toggle the row
  if(cur===t&&pinned)hide();else show(t,true);
  return;
 }
 if(!e.target.closest('#tip'))hide();
});
document.addEventListener('keydown',function(e){
 if(e.key==='Escape'){hide();return}
 if(e.key==='Enter'&&e.target.classList&&e.target.classList.contains('tip')){
  e.preventDefault();
  if(cur===e.target&&pinned)hide();else show(e.target,true);
 }
});
document.addEventListener('focusin',function(e){var t=e.target.closest&&e.target.closest('.tip');if(t&&!pinned)show(t,false)});
document.addEventListener('focusout',function(e){if(!pinned&&e.target.closest&&e.target.closest('.tip'))later()});
window.addEventListener('resize',function(){if(cur)place(cur)});
window.addEventListener('scroll',function(){if(cur)place(cur)},true);
`

const chipsJS = `(function(){var bars=[].slice.call(document.querySelectorAll(".chips"));function ls(){try{return window.localStorage}catch(e){return null}}function sk(key){return "page.chip:"+location.pathname+":"+key}function fromHash(key){var m=location.hash.replace(/^#/,"").split("&").map(function(p){return p.split("=")}).filter(function(p){return p[0]===key})[0];return m?decodeURIComponent(m[1]||""):null}function want(bar){var key=bar.getAttribute("data-key"),t=fromHash(key),s=ls();if(t===null&&s){try{t=s.getItem(sk(key))}catch(e){}}return t===null?"all":t}function rowHas(bar,row){var f=bar.getAttribute("data-field");return f==="facet"?[row.getAttribute("data-facet")||""]:(row.getAttribute("data-tags")||"").split("|")}function secOf(bar){return bar.closest("section")||bar.parentNode}function applyAll(){var secs=[];bars.forEach(function(bar){if(secs.indexOf(secOf(bar))<0)secs.push(secOf(bar))});secs.forEach(function(sec){var mine=bars.filter(function(b){return secOf(b)===sec}),st=mine.map(function(bar){var t=want(bar),have=false;bar.querySelectorAll(".chip").forEach(function(b){if(b.dataset.tag===t)have=true});bar.setAttribute("data-on",have?t:"all");return have?t:"all"}),rows=[].slice.call(sec.querySelectorAll("details[data-tags]"));function ok(row,skip){return mine.every(function(bar,i){return i===skip||st[i]==="all"||rowHas(bar,row).indexOf(st[i])>=0})}rows.forEach(function(d){d.hidden=!ok(d,-1)});mine.forEach(function(bar,i){bar.querySelectorAll(".chip").forEach(function(b){b.setAttribute("aria-pressed",b.dataset.tag===st[i]?"true":"false");var n=0;rows.forEach(function(d){if(ok(d,i)&&(b.dataset.tag==="all"||rowHas(bar,d).indexOf(b.dataset.tag)>=0))n++});var c=b.querySelector("b");if(c)c.textContent=n})})})}bars.forEach(function(bar){bar.addEventListener("click",function(e){var b=e.target.closest(".chip");if(!b)return;var key=bar.getAttribute("data-key"),t=b.dataset.tag;if(bar.getAttribute("data-field")==="facet"&&bar.getAttribute("data-on")===t)t="all";var s=ls();if(s){try{s.setItem(sk(key),t)}catch(x){}}var h=[];bars.forEach(function(o){var k=o.getAttribute("data-key"),v=o===bar?t:want(o);if(v!=="all")h.push(k+"="+encodeURIComponent(v))});history.replaceState(null,"",h.length?"#"+h.join("&"):location.pathname+location.search);applyAll()})});window.addEventListener("hashchange",applyAll);applyAll()})();
`

const copyJS = `document.querySelectorAll('button.copy').forEach(function(b){b.addEventListener('click',function(){var t=document.getElementById(b.dataset.for).innerText;if(navigator.clipboard){navigator.clipboard.writeText(t).then(function(){b.textContent='Copied';setTimeout(function(){b.textContent='Copy reply'},1500)})}})});
`

// chip is one filter button: a tag, its label and how many rows carry it.
type chip struct {
	Tag, Label string
	Count      int
}

// filterChips counts the tags on a decisions section: "all" first, then tags in order of first use.
func filterChips(s Section) []chip {
	out := []chip{{Tag: "all", Label: "All", Count: len(s.Decisions)}}
	idx := map[string]int{}
	for _, t := range s.FilterTags {
		if _, ok := idx[t]; !ok {
			idx[t] = len(out)
			out = append(out, chip{Tag: t, Label: t})
		}
	}
	for _, d := range s.Decisions {
		seen := map[string]bool{}
		for _, t := range d.Tags {
			if seen[t] {
				continue
			}
			seen[t] = true
			if i, ok := idx[t]; ok {
				out[i].Count++
				continue
			}
			idx[t] = len(out)
			out = append(out, chip{Tag: t, Label: t, Count: 1})
		}
	}
	return out
}

// chipBar is the data of one chip group: the tag chips, or (Facet) the second group, which has no All chip: a press
// on the lit chip clears it.
type chipBar struct {
	Key   string
	Chips []chip
	Facet bool
}

// facetChips counts the second group: one chip per facet_tags value, in that order, with the rows that carry it.
func facetChips(s Section) []chip {
	var out []chip
	for _, t := range s.FacetTags {
		c := chip{Tag: t, Label: t}
		for _, d := range s.Decisions {
			if d.Facet == t {
				c.Count++
			}
		}
		out = append(out, c)
	}
	return out
}
