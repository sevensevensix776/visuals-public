package doc

// :::table — a sortable, filterable table from inline CSV or src= (json or csv).
//
//	:::table src=data/tools.json sort="Calls" desc filter
//	:::
//
// Click a column head to sort (numbers sort as numbers; click again to flip). A filter box shows over 8 rows, or
// always with "filter", and "nofilter" turns it off. A cell that holds a list of numbers (json) or "spark:1,3,2"
// (csv) draws a small bar chart. On a phone the table scrolls sideways inside its box with the first column pinned.
// The sort and filter are a few lines of inline script; the rows are all in the HTML, nothing is fetched.

import (
	"html"
	"sort"
	"strconv"
	"strings"
)

func dataTableHTML(bare []string, kv map[string]string, d Dataset, inl func(string) string, id string) string {
	has := func(w string) bool {
		for _, b := range bare {
			if b == w {
				return true
			}
		}
		return false
	}
	var b strings.Builder
	b.WriteString(`<div class="dt" id="` + id + `">`)
	if t := kv["title"]; t != "" {
		b.WriteString(`<div class="ctitle"><span>` + html.EscapeString(t) + `</span>` + linkHTML(id) + `</div>`)
	}
	if d.Err != "" {
		b.WriteString(errHTML(d) + `</div>` + "\n")
		return b.String()
	}
	if len(d.Rows) == 0 {
		msg := d.Empty
		if msg == "" {
			msg = "No rows."
		}
		b.WriteString(`<div class="dataempty">` + html.EscapeString(msg) + `</div>` + asOfHTML(d) + `</div>` + "\n")
		return b.String()
	}
	num := make([]bool, len(d.Columns))
	for i := range d.Columns {
		num[i] = numericCol(d, i)
	}
	rows := d.Rows
	sortCol, desc := -1, has("desc")
	if s := kv["sort"]; s != "" {
		for i, c := range d.Columns {
			if strings.EqualFold(c, s) {
				sortCol = i
			}
		}
	}
	if sortCol >= 0 {
		rows = append([][]Cell(nil), rows...)
		sort.SliceStable(rows, func(i, j int) bool {
			less := cellLess(rows[i], rows[j], sortCol, num[sortCol])
			if desc {
				return cellLess(rows[j], rows[i], sortCol, num[sortCol])
			}
			return less
		})
	}
	if limit, err := strconv.Atoi(kv["limit"]); err == nil && limit > 0 && limit < len(rows) {
		rows = rows[:limit]
	}
	if (len(rows) > 8 || has("filter")) && !has("nofilter") {
		b.WriteString(`<input class="dtf" type="search" placeholder="Filter ` + strconv.Itoa(len(rows)) + ` rows" aria-label="Filter rows">`)
	}
	b.WriteString(`<div class="scroll dtw"><table><thead><tr>`)
	for i, c := range d.Columns {
		cls := ""
		if num[i] {
			cls = ` class="num"`
		}
		sorted := ""
		if i == sortCol {
			sorted = ` aria-sort="ascending"`
			if desc {
				sorted = ` aria-sort="descending"`
			}
		}
		b.WriteString(`<th` + cls + sorted + `><button type="button" data-col="` + strconv.Itoa(i) + `"` + numAttr(num[i]) + `>` + html.EscapeString(c) + `</button></th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, r := range rows {
		b.WriteString(`<tr>`)
		for i := range d.Columns {
			c := Cell{}
			if i < len(r) {
				c = r[i]
			}
			switch {
			case c.Spark != nil:
				b.WriteString(`<td data-v="` + strconv.FormatFloat(sum(c.Spark), 'f', -1, 64) + `">` + sparkSVG(c.Spark, true) + `</td>`)
			case num[i]:
				b.WriteString(`<td class="num" data-v="` + strconv.FormatFloat(c.Num, 'f', -1, 64) + `">` + html.EscapeString(c.Text) + `</td>`)
			default:
				b.WriteString(`<td>` + inl(c.Text) + `</td>`)
			}
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	if len(rows) < len(d.Rows) {
		b.WriteString(`<div class="asof">Top ` + strconv.Itoa(len(rows)) + ` of ` + strconv.Itoa(len(d.Rows)) + ` rows.</div>`)
	}
	b.WriteString(asOfHTML(d) + `</div>` + "\n")
	return b.String()
}

func numAttr(n bool) string {
	if n {
		return ` data-num="1"`
	}
	return ""
}

func sum(v []float64) float64 {
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t
}

func cellLess(a, b []Cell, c int, num bool) bool {
	var x, y Cell
	if c < len(a) {
		x = a[c]
	}
	if c < len(b) {
		y = b[c]
	}
	if num {
		return x.Num < y.Num
	}
	return strings.ToLower(x.Text) < strings.ToLower(y.Text)
}

// dtScript sorts on a head click and filters on typing. It runs once per page and finds every .dt.
const dtScript = `(function(){document.querySelectorAll('.dt').forEach(function(dt){var tb=dt.querySelector('tbody');if(!tb)return;
dt.querySelectorAll('th button').forEach(function(btn){btn.addEventListener('click',function(){var th=btn.parentNode,c=+btn.dataset.col,num=!!btn.dataset.num,
dir=th.getAttribute('aria-sort')==='ascending'?'descending':'ascending';dt.querySelectorAll('th').forEach(function(h){h.removeAttribute('aria-sort')});th.setAttribute('aria-sort',dir);
var rows=[].slice.call(tb.rows);rows.sort(function(a,b){var x=a.cells[c],y=b.cells[c];var p=x.dataset.v!==undefined&&num?+x.dataset.v:x.textContent.toLowerCase(),q=y.dataset.v!==undefined&&num?+y.dataset.v:y.textContent.toLowerCase();
var r=p<q?-1:p>q?1:0;return dir==='ascending'?r:-r});rows.forEach(function(r){tb.appendChild(r)})})});
var f=dt.querySelector('.dtf');if(f)f.addEventListener('input',function(){var q=f.value.toLowerCase().trim();[].forEach.call(tb.rows,function(r){r.hidden=q!==''&&r.textContent.toLowerCase().indexOf(q)<0})})})})();`

// linkScript makes each block's "#" copy a link to that block alone (the page URL plus its anchor) and jump to it.
// Without a clipboard (file://, an old browser) the "#" is a plain in-page link.
const linkScript = `document.addEventListener('click',function(e){var a=e.target.closest&&e.target.closest('a.clink');if(!a||!navigator.clipboard)return;
e.preventDefault();var u=location.href.split('#')[0]+a.getAttribute('href');navigator.clipboard.writeText(u).then(function(){a.setAttribute('data-copied','');
setTimeout(function(){a.removeAttribute('data-copied')},1500)},function(){});history.replaceState(null,'',a.getAttribute('href'))});`
