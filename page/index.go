package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"visuals/page/doc"
)

var kindPrefixes = [][2]string{{"ship-", "Shipped"}, {"today", "The day"}, {"morning", "Catch-up"},
	{"away", "Catch-up"}, {"catch-up", "Catch-up"}, {"noon", "Catch-up"}, {"daily-776", "Daily 776"},
	{"decide", "Decisions"}, {"blog", "Writing"}, {"agents-org", "Diagram"}}

func kindOf(name string) string {
	for _, p := range kindPrefixes {
		if strings.HasPrefix(name, p[0]) {
			return p[1]
		}
	}
	return "Page"
}

type idxRow struct {
	day, kind, title, name, href string
	mt                           time.Time
	img, shoot, video, blurb     string
	pin                          bool
}

var (
	dayRe     = regexp.MustCompile(`20\d\d-\d\d-\d\d`)
	extRe     = regexp.MustCompile(`\.(html|png|mp4)$`)
	titleRe   = regexp.MustCompile(`<title>([^<]*)</title>`)
	shipTail  = regexp.MustCompile(`^ship-(replay-)?20\d\d-\d\d-\d\d-?`)
	thumbName = regexp.MustCompile(`[^\w.-]+`)
)

// pyEscape matches Python's html.escape(s, quote=True).
func pyEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;").Replace(s)
}

func firstImage(served, d string) string {
	a, _ := filepath.Glob(filepath.Join(d, "*.png"))
	b, _ := filepath.Glob(filepath.Join(d, "after", "*.png"))
	pngs := append(a, b...)
	if len(pngs) == 0 {
		return ""
	}
	sort.Strings(pngs)
	rel, _ := filepath.Rel(served, pngs[0])
	return rel
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func indexEntry(served, name string) *idxRow {
	p := filepath.Join(served, name)
	if skipServedName(name) || name == "index.html" || name == "next" || name == "assets" {
		return nil
	}
	fi, err := os.Stat(p)
	if err != nil {
		return nil
	}
	var href, img, shoot, video, blurb string
	var pinned bool
	switch {
	case fi.IsDir():
		if exists(filepath.Join(served, name+".html")) {
			return nil // the folder belongs to a page
		}
		hasIndex := exists(filepath.Join(p, "index.html"))
		href = name + "/"
		if hasIndex {
			href += "index.html"
		}
		img = firstImage(served, p)
		if img == "" && hasIndex {
			shoot = href
		}
	case strings.HasSuffix(name, ".html"):
		href, shoot = name, name
	case strings.HasSuffix(name, ".png"):
		href, img = name, name
	case strings.HasSuffix(name, ".mp4"):
		href, video = name, name
	default:
		return nil
	}
	mt := fi.ModTime()
	day := dayRe.FindString(name)
	if day == "" {
		day = mt.Format("2006-01-02")
	}
	title := extRe.ReplaceAllString(name, "")
	src := p
	if fi.IsDir() {
		src = filepath.Join(p, "index.html")
	}
	if sfi, err := os.Stat(src); err == nil && sfi.Mode().IsRegular() && strings.HasSuffix(src, ".html") {
		if raw, err := os.ReadFile(src); err == nil {
			s := strings.ToValidUTF8(string(raw), "")
			if r := []rune(s); len(r) > 4000 { // Python read(4000) counts characters
				s = string(r[:4000])
			}
			pinned = pinMetaRe.MatchString(s)
			if m := blurbMetaRe.FindStringSubmatch(s); m != nil {
				blurb = unescapeRe.Replace(m[1])
			}
			if m := titleRe.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
				title = strings.TrimSpace(m[1])
			}
		}
	}
	if strings.HasPrefix(name, "ship-") {
		if tail := shipTail.ReplaceAllString(name, ""); tail != "" {
			title = title + " · " + tail
		}
	}
	return &idxRow{pin: pinned, blurb: blurb, day: day, mt: mt, kind: kindOf(name), title: title, name: name, href: href, img: img, shoot: shoot, video: video}
}

const thumbJS = `const { chromium } = require('playwright');
(async () => { const jobs = JSON.parse(process.argv[2]); const b = await chromium.launch();
  const ctx = await b.newContext({ viewport: { width: 1280, height: 860 }, ignoreHTTPSErrors: true });
  await ctx.route('**/*', r => r.request().url().startsWith(process.argv[3]) ? r.continue() : r.abort());
  for (const j of jobs) { const p = await ctx.newPage();
    try { await p.goto(j.url, { waitUntil: 'load', timeout: 20000 }); await p.waitForTimeout(600); await p.screenshot({ path: j.out }); }
    catch (e) { console.error('thumb fail', j.url, e.message.slice(0, 80)); } await p.close(); }
  await b.close(); })();`

// indexHead is the gallery's page head and title block. The look is the shared stylesheet (buildCSS):
// the gallery layout lives there as .gal, .gal-grid, .gcard classes.
func indexHead() (string, error) {
	css, err := doc.CSSLinkedFonts()
	if err != nil {
		return "", err
	}
	mark, err := doc.Mark()
	if err != nil {
		return "", err
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Saga</title>` + iconLinks() + `
` + doc.FontPreload() + `<style>` + css + pinCSS + `</style></head><body>
<div class="wrap gal"><header style="display:flex;flex-direction:column;gap:14px"><div class="top"><div class="eyebrow">776 pages</div>` + string(mark) + `</div>
<h1>Saga<b>.</b></h1><p class="lede">What we did each day, the before and after of each ship, the catch-ups and the diagrams. Newest first.</p></header>
`, nil
}

// buildIndex writes served/index.html. With shoot, pages with no image get a cached Playwright screenshot
// (node + ~/code/e2e, as the Python did); without it, thumbnails already in .thumbs are used and none are shot.
func buildIndex(served string, shoot bool) (string, error) {
	ents, err := os.ReadDir(served)
	if err != nil {
		return "", err
	}
	var rows []*idxRow
	for _, e := range ents {
		if r := indexEntry(served, e.Name()); r != nil {
			rows = append(rows, r)
		}
	}
	thumbs := filepath.Join(served, ".thumbs")
	if err := os.MkdirAll(thumbs, 0o755); err != nil {
		return "", err
	}
	var todo []map[string]string
	for _, r := range rows {
		if r.shoot == "" {
			continue
		}
		thumb := filepath.Join(thumbs, thumbName.ReplaceAllString(r.name, "_")+".png")
		r.img, _ = filepath.Rel(served, thumb)
		if fi, err := os.Stat(thumb); err != nil || fi.ModTime().Before(r.mt) {
			todo = append(todo, map[string]string{"url": docketHost() + r.shoot, "out": thumb})
		}
	}
	shot := 0
	if len(todo) > 0 && shoot {
		shot = len(todo)
		home, _ := os.UserHomeDir()
		e2e := playwrightDir(home)
		tmp := filepath.Join(e2e, "_tmp_thumbs.cjs")
		if err := os.WriteFile(tmp, []byte(thumbJS), 0o644); err != nil {
			return "", err
		}
		arg, _ := json.Marshal(todo)
		cmd := exec.Command("node", tmp, string(arg), docketHost())
		cmd.Dir = e2e
		cmd.Stderr = os.Stderr
		done := make(chan error, 1)
		if err := cmd.Start(); err != nil {
			os.Remove(tmp)
			return "", err
		}
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(300 * time.Second):
			cmd.Process.Kill()
		}
		os.Remove(tmp)
	}
	for _, r := range rows {
		if r.img != "" && !exists(filepath.Join(served, r.img)) {
			r.img = ""
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].day != rows[j].day {
			return rows[i].day > rows[j].day
		}
		return rows[i].mt.After(rows[j].mt)
	})
	feed, err := feedHTML(rows)
	if err != nil {
		return "", err
	}
	if _, err := writeHomeFonts(served); err != nil {
		return "", fmt.Errorf("home fonts: %w", err)
	}
	head, err := stableIndexHead()
	if err != nil {
		return "", err
	}
	page := head + pinStrip(pinnedDashboards(served, rows), time.Now()) + feed + "\n</div></body></html>\n"
	if !utf8.ValidString(page) {
		page = strings.ToValidUTF8(page, "")
	}
	if err := os.WriteFile(filepath.Join(served, "index.html"), []byte(page), 0o644); err != nil {
		return "", err
	}
	msg := fmt.Sprintf("%d entries, %d thumbnails shot", len(rows), shot)
	nextMsg, err := writeNext(served, rows, time.Now())
	if err != nil {
		return msg, fmt.Errorf("search/home-next: %w", err)
	}
	return msg + "\n" + nextMsg, nil
}

func cmdIndex(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: page index")
	}
	if p := browsePath(); p != "" {
		if w, err := installBrowse(p); err != nil {
			fmt.Fprintln(os.Stderr, "browse template:", err)
		} else if w {
			fmt.Println("browse template updated")
		}
	}
	msg, err := buildIndex(servedDir(), os.Getenv("PAGE_NO_THUMBS") == "")
	if err != nil {
		return err
	}
	fmt.Println(msg)
	// after the build, so the new index.html is patched too
	if n, err := sweepLightbox(servedDir(), false); err != nil {
		fmt.Fprintln(os.Stderr, "lightbox sweep:", err)
	} else if len(n) > 0 {
		fmt.Printf("lightbox added to %d page(s)\n", len(n))
	}
	// last: old pages pick up the current Docket bar in place (mtime kept)
	if r, s, err := refreshBars(servedDir()); err != nil {
		fmt.Fprintln(os.Stderr, "bar refresh:", err)
	} else if doc.Next() {
		fmt.Printf("bar refreshed on %d page(s), %d skipped\n", r, s)
	}
	if a, err := backfillBars(servedDir()); err != nil {
		fmt.Fprintln(os.Stderr, "bar backfill:", err)
	} else if doc.Next() {
		fmt.Printf("bar added on %d page(s)\n", a)
	}
	return nil
}

// previewDirName is the folder `page preview` writes its "next" copies to, under the served dir. It is NOT a dot
// folder: Cortana serves /docket/ and refuses every dot path except .thumbs, .sync and .ft, so a .next folder could
// not be opened on the phone. Every scanner of the served dir skips it by name through skipServedName.
const previewDirName = "next-preview"

// oldPreviewDirName is where previews lived before; `page preview` removes it once after writing the new folder.
const oldPreviewDirName = ".next"

// skipServedName reports whether a top-level served entry is not a real page: hidden names and the preview folder.
// The home, search, today, the bar sweeps and the lightbox sweep all use it, so a preview never shows as a page.
func skipServedName(name string) bool {
	return strings.HasPrefix(name, ".") || name == previewDirName
}

// writeHomeFonts puts the Switzer files the two home pages link to into served/assets/. A file is written
// (atomically) only when its bytes differ; any other file in assets/ is left alone.
func writeHomeFonts(served string) (int, error) {
	files, err := doc.FontFiles()
	if err != nil {
		return 0, err
	}
	n := 0
	for rel, b := range files {
		p := filepath.Join(served, rel)
		if cur, err := os.ReadFile(p); err == nil && bytes.Equal(cur, b) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return n, err
		}
		if err := writeAtomic(p, b); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// playwrightDir is a folder where `require('playwright')` resolves, for the thumbnail script. $PAGE_PLAYWRIGHT_DIR
// sets it; else diagram-gen/ next to the repo's bin/ (install.sh runs npm install there).
func playwrightDir(home string) string {
	if d := os.Getenv("PAGE_PLAYWRIGHT_DIR"); d != "" {
		return d
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		d := filepath.Join(filepath.Dir(exe), "..", "diagram-gen")
		if _, err := os.Stat(filepath.Join(d, "node_modules", "playwright")); err == nil {
			return d
		}
	}
	return home
}
