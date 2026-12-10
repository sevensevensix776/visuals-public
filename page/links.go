package main

import (
	"html"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Docket may be read on two routes: its main address (docketHost) and a second address on the phone. The same files serve under both, so a link works on both only when it is RELATIVE to its page. The
// phone audit of 2026-12-09 found three dead kinds: a relative link to a source-repo .md file (404 on both), an
// absolute Docket link (does not resolve on the phone), and (in docketbar.go) a Sections jump with no
// history entry. This file fixes the first two where the page is written.

// docketHost is the address Docket (the local site of rendered pages) is served at, with a trailing slash.
// $DOCKET_URL sets it; else the first line of ~/.config/page/docket-url; else http://localhost/.
func docketHost() string {
	h := strings.TrimSpace(os.Getenv("DOCKET_URL"))
	if h == "" {
		if home, err := os.UserHomeDir(); err == nil {
			if b, err := os.ReadFile(filepath.Join(home, ".config", "page", "docket-url")); err == nil {
				h, _, _ = strings.Cut(strings.TrimSpace(string(b)), "\n")
			}
		}
	}
	if h == "" {
		h = "http://localhost/"
	}
	return strings.TrimRight(h, "/") + "/"
}

var aTagRe = regexp.MustCompile(`(?is)<a\b([^>]*?)\shref="([^"]*)"([^>]*)>(.*?)</a>`)

// relFrom is the path to the served-relative target from a page at served-relative pageRel.
// A ?query and #fragment ride along unchanged (filepath.Rel would clean ".." inside them); a trailing slash survives.
func relFrom(pageRel, target string) string {
	tail := ""
	if i := strings.IndexAny(target, "?#"); i >= 0 {
		target, tail = target[:i], target[i:]
	}
	r, err := filepath.Rel(path.Dir(pageRel), target)
	if err != nil {
		return target + tail
	}
	r = filepath.ToSlash(r)
	if strings.HasSuffix(target, "/") && !strings.HasSuffix(r, "/") {
		r += "/"
	}
	return r + tail
}

var scriptRe = regexp.MustCompile(`(?is)<script\b.*?</script>`)

// fixDocketLinks rewrites the hrefs of a page that will live at served/<pageRel>. srcDir is where the page's source
// sits (relative links resolve from there). Absolute Docket links become relative to the page. A
// relative link to a .md file becomes the relative path of its published Docket page (named by docketName, the same
// function `page md` names its outputs with) when that page exists; else it is plain text plus a muted source hint.
// http(s), mailto, cortana:, #anchors and non-.md files are untouched.
// <script> spans are skipped: a string in JS that looks like an anchor is not a link.
func fixDocketLinks(page []byte, pageRel, srcDir, served string) []byte {
	var out []byte
	last := 0
	for _, loc := range scriptRe.FindAllIndex(page, -1) {
		out = append(out, fixLinksIn(page[last:loc[0]], pageRel, srcDir, served)...)
		out = append(out, page[loc[0]:loc[1]]...)
		last = loc[1]
	}
	return append(out, fixLinksIn(page[last:], pageRel, srcDir, served)...)
}

func fixLinksIn(page []byte, pageRel, srcDir, served string) []byte {
	return aTagRe.ReplaceAllFunc(page, func(m []byte) []byte {
		g := aTagRe.FindSubmatch(m)
		raw := html.UnescapeString(string(g[2]))
		if p, ok := strings.CutPrefix(raw, docketHost()); ok {
			return []byte("<a" + string(g[1]) + ` href="` + html.EscapeString(relFrom(pageRel, p)) + `"` + string(g[3]) + ">" + string(g[4]) + "</a>")
		}
		if strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "/") || strings.Contains(raw, ":") {
			return m
		}
		p, frag, _ := strings.Cut(raw, "#")
		if i := strings.IndexByte(p, '?'); i >= 0 {
			p = p[:i]
		}
		if !strings.EqualFold(path.Ext(p), ".md") {
			return m
		}
		if dec, err := url.PathUnescape(p); err == nil {
			p = dec
		}
		name := docketName(filepath.Join(srcDir, p))
		if _, err := os.Stat(filepath.Join(served, "docs", name)); err == nil {
			href := relFrom(pageRel, "docs/"+name)
			if frag != "" {
				href += "#" + frag
			}
			return []byte("<a" + string(g[1]) + ` href="` + html.EscapeString(href) + `"` + string(g[3]) + ">" + string(g[4]) + "</a>")
		}
		return []byte(string(g[4]) + ` <span class="dsrc" style="opacity:.6;font-size:.85em">(source: ` + html.EscapeString(p) + `)</span>`)
	})
}

// servedRel is out's path relative to the served dir, when out sits inside it.
func servedRel(out string) (string, bool) {
	abs, err := filepath.Abs(out)
	if err != nil {
		return "", false
	}
	served, _ := filepath.Abs(servedDir())
	if r, err := filepath.Rel(served, abs); err == nil && !strings.HasPrefix(r, "..") {
		return filepath.ToSlash(r), true
	}
	return "", false
}
