package doc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAgg(t *testing.T) {
	a, err := parseAgg("Writes", "sum:Calls@Kind=write")
	if err != nil || a.Fn != "sum" || a.Col != "Calls" || a.WCol != "Kind" || a.WVal != "write" {
		t.Fatalf("got %+v %v", a, err)
	}
	if a, err := parseAgg("Top", "top:Area:Calls"); err != nil || a.Col2 != "Calls" {
		t.Fatalf("top: %+v %v", a, err)
	}
	for _, bad := range []string{"sum", "avg:Calls", "top:Area", "sum:Calls:Extra", "sum:Calls@Kind"} {
		if _, err := parseAgg("L", bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestParseFilters(t *testing.T) {
	fs, errs := parseFilters([]string{"Day | Date range | days 1,3,7 default=3", "Person | Person | select"})
	if len(errs) > 0 || len(fs) != 2 || fs[0].Def != 3 || len(fs[0].Opts) != 3 || fs[1].Kind != "select" {
		t.Fatalf("got %+v %v", fs, errs)
	}
	for _, bad := range []string{"Day | Date | days 1,3 default=9", "Day | Date | days", "Day | Date | range", "only one part", "P | P | select\nP | P | select"} {
		if _, errs := parseFilters(strings.Split(bad, "\n")); len(errs) == 0 {
			t.Errorf("%q should be refused", bad)
		}
	}
}

// Filter values never reach SQL: the SQL a block shows is the doc's, byte for byte, whatever the data holds, and a
// value in the data that looks like markup or a closing script tag stays inert in the page.
func TestFilteredBlocksAreInertData(t *testing.T) {
	src := filepath.Join("testdata", "golden", "filters.md")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderMarkdownFrom(string(b), "filters", src)
	if err != nil {
		t.Fatal(err)
	}
	h := string(out)
	if strings.Contains(h, "</script><b>x") {
		t.Fatal("a data value closed the cube's script tag")
	}
	if !strings.Contains(h, `\u003c/script\u003e\u003cb\u003ex`) {
		t.Fatal("the cube should carry the value escaped")
	}
	if !strings.Contains(h, "which the query does not return") {
		t.Fatal("a column the query lacks should show an error, not an empty block")
	}
	if strings.Count(h, `class="cube"`) != 1 {
		t.Fatal("the rows should be embedded once however many blocks use them")
	}
}

func TestCheckFiltersNeedsABar(t *testing.T) {
	doc := "# T\n\n:::chart bar query=q filtered by=Day agg=\"A=sum:B\"\n:::\n"
	if p := checkFilters(strings.Split(doc, "\n")); len(p) != 1 || !strings.Contains(p[0].Msg, "no :::filters") {
		t.Fatalf("got %v", p)
	}
	doc2 := doc + "\n:::filters\nDay | D | days 1,7\n:::\n"
	if p := checkFilters(strings.Split(doc2, "\n")); len(p) != 0 {
		t.Fatalf("got %v", p)
	}
}

// TestFilterScript runs the page's script in node against the golden page's rows: totals, a filter, a hostile URL
// value, and every cell written as text.
func TestFilterScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	dir := t.TempDir()
	js := `
const fs=require('fs');
const html=fs.readFileSync(process.argv[2],'utf8');
const script=fs.readFileSync(process.argv[3],'utf8');
// a tiny DOM: enough for the script's own calls
class El{constructor(t){this.tagName=t.toUpperCase();this.children=[];this.attrs={};this.className='';this._t='';this.style={};this.listeners={}}
 get firstChild(){return this.children[0]||null} removeChild(c){this.children=this.children.filter(x=>x!==c)}
 appendChild(c){this.children.push(c);return c} setAttribute(k,v){this.attrs[k]=String(v)} getAttribute(k){return this.attrs[k]}
 removeAttribute(k){delete this.attrs[k]} set textContent(v){this._t=String(v);this.children=[]} get textContent(){return this._t+this.children.map(c=>c.textContent).join('')}
 addEventListener(){} createTextNode(){} querySelector(s){return find(this,s)} querySelectorAll(s){return findAll(this,s)}}
function match(e,s){return s.split(',').some(p=>{p=p.trim();const i=p.indexOf('.');const tag=i>0?p.slice(0,i):'';const cls=i>=0?p.slice(i+1):'';return (!tag||e.tagName===tag.toUpperCase())&&(!cls||(' '+e.className+' ').includes(' '+cls+' '))&&(tag||cls||e.tagName===p.toUpperCase())})}

function findAll(r,s,o=[]){r.children.forEach(c=>{if(match(c,s))o.push(c);findAll(c,s,o)});return o}
function find(r,s){return findAll(r,s)[0]||null}
const root=new El('body');
const cube=new El('script');cube.className='cube';cube.attrs['data-q']='usage';
cube._t=html.match(/<script type="application\/json" class="cube" data-q="usage">(.*?)<\/script>/s)[1];
const metrics=new El('div');metrics.className='tiles fb';metrics.attrs['data-q']='usage';
metrics.attrs["data-spec"]=html.match(/class="tiles fb" data-q="usage" data-spec="(.*?)"><\/div>/)[1].replace(/&#34;/g,'"');
const bar=new El('div');bar.className='fbar';bar.attrs['data-cfg']=html.match(/class="fbar" data-cfg="(.*?)"><div/)[1].replace(/&#34;/g,'"');
const inner=new El('div');inner.className='fbarin';bar.appendChild(inner);
root.appendChild(cube);root.appendChild(metrics);root.appendChild(bar);
global.document={createElement:t=>new El(t),querySelector:s=>find(root,s),querySelectorAll:s=>findAll(root,s)};
global.window={};global.location={search:process.argv[4]||'',pathname:'/',hash:''};global.history={replaceState(){}};
eval(script);
const out={};metrics.children.forEach(t=>{out[t.children[1].textContent]=t.children[0].textContent});
console.log(JSON.stringify(out));
`
	jsPath := filepath.Join(dir, "run.js")
	if err := os.WriteFile(jsPath, []byte(js), 0o600); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join("testdata", "golden", "filters.md")
	b, _ := os.ReadFile(src)
	out, err := RenderMarkdownFrom(string(b), "filters", src)
	if err != nil {
		t.Fatal(err)
	}
	htmlPath := filepath.Join(dir, "page.html")
	scriptPath := filepath.Join(dir, "filters.js")
	os.WriteFile(htmlPath, out, 0o600)
	os.WriteFile(scriptPath, []byte(filtersJS), 0o600)
	run := func(search string) string {
		o, err := exec.Command(node, jsPath, htmlPath, scriptPath, search).CombinedOutput()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, o)
		}
		return strings.TrimSpace(string(o))
	}
	// default: last 3 days of the data (11-21..11-23): all 15 calls, 3 people, 2 writes, top area Notes (7) vs Email (8)
	if got := run(""); !strings.Contains(got, `"Calls":"15"`) || !strings.Contains(got, `"People":"3"`) || !strings.Contains(got, `"Top area":"Email"`) {
		t.Errorf("default: %s", got)
	}
	if got := run("?f_Person=riley"); !strings.Contains(got, `"Calls":"8"`) || !strings.Contains(got, `"People":"1"`) {
		t.Errorf("person: %s", got)
	}
	if got := run("?f_Day=1"); !strings.Contains(got, `"Calls":"4"`) {
		t.Errorf("today: %s", got)
	}
	// not an option: ignored, so the default shows
	if got := run("?f_Person=nobody&f_Day=99"); !strings.Contains(got, `"Calls":"15"`) {
		t.Errorf("bad value: %s", got)
	}
}

// domHarness is a tiny DOM, enough for filters.js, and the page's blocks wired from the rendered HTML.
const domHarness = `
const fs=require('fs');
const html=fs.readFileSync(process.argv[2],'utf8');
const script=fs.readFileSync(process.argv[3],'utf8');
// a tiny DOM: enough for the script's own calls
class El{constructor(t){this.tagName=t.toUpperCase();this.children=[];this.attrs={};this.className='';this._t='';this.style={};this.listeners={}}
 get firstChild(){return this.children[0]||null} removeChild(c){this.children=this.children.filter(x=>x!==c)}
 appendChild(c){this.children.push(c);return c} setAttribute(k,v){this.attrs[k]=String(v)} getAttribute(k){return this.attrs[k]}
 removeAttribute(k){delete this.attrs[k]} set textContent(v){this._t=String(v);this.children=[]} get textContent(){return this._t+this.children.map(c=>c.textContent).join('')}
 addEventListener(t,f){(this.listeners[t]=this.listeners[t]||[]).push(f)} createTextNode(){} querySelector(s){return find(this,s)} querySelectorAll(s){return findAll(this,s)}}
function match(e,s){return s.split(',').some(p=>{p=p.trim();const i=p.indexOf('.');const tag=i>0?p.slice(0,i):'';const cls=i>=0?p.slice(i+1):'';return (!tag||e.tagName===tag.toUpperCase())&&(!cls||(' '+e.className+' ').includes(' '+cls+' '))&&(tag||cls||e.tagName===p.toUpperCase())})}

function findAll(r,s,o=[]){r.children.forEach(c=>{if(match(c,s))o.push(c);findAll(c,s,o)});return o}
function find(r,s){return findAll(r,s)[0]||null}
const root=new El('body');
const tail=process.argv[5]||'';
const cube=new El('script');cube.className='cube';cube.attrs['data-q']='usage';
cube._t=html.match(/<script type="application\/json" class="cube" data-q="usage">(.*?)<\/script>/s)[1];
const metrics=new El('div');metrics.className='tiles fb';metrics.attrs['data-q']='usage';
metrics.attrs["data-spec"]=html.match(/class="tiles fb" data-q="usage" data-spec="(.*?)"><\/div>/)[1].replace(/&#34;/g,'"');
const bar=new El('div');bar.className='fbar';bar.attrs['data-cfg']=html.match(/class="fbar" data-cfg="(.*?)"><div/)[1].replace(/&#34;/g,'"');
const inner=new El('div');inner.className='fbarin';bar.appendChild(inner);
root.appendChild(cube);root.appendChild(metrics);root.appendChild(bar);
global.document={createElement:t=>new El(t),querySelector:s=>find(root,s),querySelectorAll:s=>findAll(root,s)};
global.window={};global.location={search:process.argv[4]||'',pathname:'/',hash:''};global.history={replaceState(a,b,u){global.lastUrl=u}};
function wire(re,cls,kids){const m=html.match(re);if(!m)return null;const e=new El('div');e.className=cls;e.attrs['data-q']='usage';e.attrs['data-spec']=m[1].replace(/&#34;/g,'"');kids.forEach(k=>{const c=new El(k[0]);c.className=k[1];e.appendChild(c)});root.appendChild(e);return e}
const kindChart=wire(/<figure class="chart fb" data-q="usage" data-spec="([^"]*&#34;by&#34;:&#34;Kind&#34;[^"]*)"/,'chart fb',[['div','fbody']]);
const personTable=wire(/<div class="dt fb" data-q="usage" data-spec="([^"]*&#34;by&#34;:&#34;Person&#34;[^"]*)"/,'dt fb',[['input','dtf'],['tbody',''],['div','fbnote']]);
`

// Pattern 1 and 3 from the dashboard research (2026-11-24): a click on a bar or row sets that column's filter and the
// URL follows; a second click clears it. A delta shows only when the prior window is newer than the oldest day held.
func TestClickSetsFilterAndDeltaNeedsPriorWindow(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	dir := t.TempDir()
	js := domHarness + `
eval(script);
const out={};
const tiles=()=>{const o={};metrics.children.forEach(t=>{o[t.children[1].textContent]=t.children.slice(2).map(c=>c.className+'|'+c.textContent)});return o};
out.tiles=tiles();
const rows=()=>kindChart.querySelectorAll('.frow');
out.rows=rows().map(r=>r.children[0].textContent);
const w=rows().find(r=>r.children[0].textContent==='write');
if(w){
w.listeners.click[0]();            // click the "write" bar
out.afterClick=global.lastUrl;
out.rowsAfter=rows().map(r=>r.children[0].textContent+':'+/fsel/.test(r.className));
rows()[0].listeners.click[0]();    // click it again: clears
out.afterClear=global.lastUrl;
}
console.log(JSON.stringify(out));
`
	jsPath := filepath.Join(dir, "click.js")
	os.WriteFile(jsPath, []byte(js), 0o600)
	src := filepath.Join("testdata", "golden", "filters.md")
	b, _ := os.ReadFile(src)
	page, err := RenderMarkdownFrom(string(b), "filters", src)
	if err != nil {
		t.Fatal(err)
	}
	htmlPath, scriptPath := filepath.Join(dir, "page.html"), filepath.Join(dir, "filters.js")
	os.WriteFile(htmlPath, page, 0o600)
	os.WriteFile(scriptPath, []byte(filtersJS), 0o600)
	run := func(search string) string {
		o, err := exec.Command(node, jsPath, htmlPath, scriptPath, search).CombinedOutput()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, o)
		}
		return string(o)
	}
	got := run("")
	for _, want := range []string{
		`"afterClick":"/?f_Kind=write"`,                // the click set the filter and the URL follows
		`"rowsAfter":["write:true"]`,                   // the chart redrew with only the clicked bar, marked selected
		`"afterClear":"/"`,                             // a second click clears it
		`"Calls":["tdelta none|no prior data","tsp|"]`, // 3 days: the prior 3 days start before the oldest day held
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	// 1 day: the prior day (11-22) is held, so a delta shows. Calls 4 vs 7; Writes 0 vs 2 with down_is_good, so it is good news.
	got = run("?f_Day=1")
	for _, want := range []string{"▼ 43% vs prior day (7)", "tdelta good|▼ 100% vs prior day (2)"} {
		if !strings.Contains(got, want) {
			t.Errorf("1 day: missing %s in %s", want, got)
		}
	}
}

// A tag with a space ("To try") must still filter: data-tags joins with "|" and the script splits on "|"
// (Cortana review 2026-11-26: the "To try" chip hid every row).
func TestTagWithASpaceFilters(t *testing.T) {
	s, err := ParseSpec([]byte(`{"v":1,"title":"T","heading":"H","sections":[{"heading":"D","kind":"decisions","filter_by":"tags","items":[{"title":"a","pick":"p","example":["\u0060a1\u0060"],"tags":["To try","x"]},{"title":"b","pick":"p","example":["\u0060b1\u0060"],"tags":["Decision"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	h, err := RenderSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	out := string(h)
	if !strings.Contains(out, `data-tags="To try|x"`) || !strings.Contains(out, `.split("|")`) {
		t.Fatalf("tags must join and split on |")
	}
}
