package main

import (
	"encoding/base64"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"visuals/page/doc"
)

// Every doc `page md` renders is also published to Docket (docket/docs/<dir>-<name>.html) so the reader
// opens it on Docket, not as a loose file. Local images and clips the doc
// links by a relative path are inlined as data URIs in the published copy, so it stands alone in the served dir.
// PAGE_NO_DOCKET=1 skips it (tests); a doc already inside the served dir is not copied again.

var relImgRe = regexp.MustCompile(`(<(?:img|video)\b[^>]*\ssrc=")([^"]+)(")`)

func docketName(in string) string {
	abs, _ := filepath.Abs(in)
	dir := filepath.Base(filepath.Dir(abs))
	base := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	clean := func(x string) string {
		return strings.Map(func(r rune) rune {
			if r == '/' || r == ' ' || r == '\\' {
				return '-'
			}
			return r
		}, x)
	}
	return clean(dir) + "-" + clean(base) + ".html"
}

// maxInline is the largest local picture or clip a Docket copy embeds.
const maxInline = 8 << 20

// inlineLocalImages embeds every local picture and clip the page links by a relative path. It returns the page and
// one line per reference it could not embed (missing, too big, unknown type): on Docket that shows as a broken image.
func inlineLocalImages(html []byte, mdDir string) ([]byte, []string) {
	var bad []string
	out := relImgRe.ReplaceAllFunc(html, func(m []byte) []byte {
		p := relImgRe.FindSubmatch(m)
		src := string(p[2])
		if strings.Contains(src, "://") || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "/") {
			return m
		}
		full := filepath.Join(mdDir, src)
		raw, err := os.ReadFile(full)
		if err != nil {
			bad = append(bad, src+": no such file next to the doc")
			return m
		}
		if len(raw) > maxInline {
			bad = append(bad, fmt.Sprintf("%s: %d MB, over the 8 MB limit", src, len(raw)>>20))
			return m
		}
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(full)))
		if ct == "" {
			bad = append(bad, src+": unknown file type")
			return m
		}
		return []byte(string(p[1]) + "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw) + string(p[3]))
	})
	return out, bad
}

func publishToDocket(in string, page []byte) (string, error) {
	if os.Getenv("PAGE_NO_DOCKET") != "" {
		return "", nil
	}
	served := servedDir()
	abs, _ := filepath.Abs(in)
	if strings.HasPrefix(abs, served+string(os.PathSeparator)) {
		return "", nil
	}
	dir := filepath.Join(served, "docs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := docketName(in)
	html, bad := inlineLocalImages(page, filepath.Dir(abs))
	html = fixDocketLinks(html, "docs/"+name, filepath.Dir(abs), served)
	if err := os.WriteFile(filepath.Join(dir, name), html, 0o644); err != nil {
		return "", err
	}
	url := docketHost() + "docs/" + name
	if len(bad) > 0 {
		return url, fmt.Errorf("%d image(s) will show broken on Docket:\n  %s", len(bad), strings.Join(bad, "\n  "))
	}
	return url, nil
}

var mdImgRe = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)`)

// missingImages is the --check side of the same rule: a Markdown image with a relative path must exist next to the doc.
// It skips fenced code, where an image is text to show, not a picture.
func missingImages(text, dir string) []doc.Problem {
	var out []doc.Problem
	inFence := false
	for i, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, m := range mdImgRe.FindAllStringSubmatch(l, -1) {
			src := m[1]
			if strings.Contains(src, "://") || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "/") {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, src)); err != nil {
				out = append(out, doc.Problem{Line: i + 1, Msg: "image " + src + " is not next to the doc: it will show broken on Docket"})
			}
		}
	}
	return out
}
