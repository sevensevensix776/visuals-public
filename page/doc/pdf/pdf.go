// Package pdf turns one Markdown doc into a PDF: doc.Render with Print set, then headless Chrome.
package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"visuals/page/doc"
)

// ChromePath is the Chrome that prints.
var ChromePath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

// timeout is the limit for one print when the caller's context has no deadline.
const timeout = 90 * time.Second

// Render returns the PDF of one Markdown doc on US Letter paper (or the page size the doc's CSS asks for).
// o.Print is always set. Images with a relative path are read from o.Dir, or from the folder of o.Src.
// It writes only to a temporary folder, which it removes. It never prints on paper.
func Render(ctx context.Context, md []byte, o doc.Options) ([]byte, error) {
	if _, err := os.Stat(ChromePath); err != nil {
		return nil, fmt.Errorf("pdf: Google Chrome not found at %s (install Chrome to make a PDF): %w", ChromePath, err)
	}
	o.Print = true
	page, err := doc.Render(md, o)
	if err != nil {
		return nil, err
	}
	dir := o.Dir
	if dir == "" && o.Src != "" {
		dir = filepath.Dir(o.Src)
	}
	if dir != "" {
		if dir, err = filepath.Abs(dir); err != nil {
			return nil, err
		}
		page = localImages(page, dir)
	}
	tmp, err := os.MkdirTemp("", "page-pdf-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	in, out := filepath.Join(tmp, "page.html"), filepath.Join(tmp, "page.pdf")
	if err := os.WriteFile(in, page, 0o600); err != nil {
		return nil, err
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, ChromePath, "--headless=new", "--no-pdf-header-footer", "--disable-gpu",
		"--no-first-run", "--virtual-time-budget=5000", "--user-data-dir="+filepath.Join(tmp, "profile"),
		"--print-to-pdf="+out, "file://"+in)
	cmd.Stderr = &stderr
	cmd.WaitDelay = 5 * time.Second // Chrome's helpers can hold the pipe open after it exits
	runErr := cmd.Run()
	if errors.Is(ctx.Err(), context.Canceled) {
		return nil, fmt.Errorf("pdf: %w", ctx.Err())
	}
	// Chrome can finish the file and then hang, so a complete PDF counts even when the run ended badly.
	b, err := os.ReadFile(out)
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(b), []byte("%%EOF")) {
		tail := stderr.Bytes()
		if len(tail) > 600 {
			tail = tail[len(tail)-600:]
		}
		return nil, fmt.Errorf("pdf: Chrome wrote no complete PDF (%v): %s", errors.Join(runErr, ctx.Err()), bytes.TrimSpace(tail))
	}
	return b, nil
}

var imgSrcRe = regexp.MustCompile(`(<img src=")([^"]*)(")`)

// localImages points each relative image at its file under dir, because the page prints from a temporary folder.
func localImages(page []byte, dir string) []byte {
	return imgSrcRe.ReplaceAllFunc(page, func(m []byte) []byte {
		g := imgSrcRe.FindSubmatch(m)
		u, err := url.Parse(html.UnescapeString(string(g[2])))
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || filepath.IsAbs(u.Path) {
			return m
		}
		file := url.URL{Scheme: "file", Path: filepath.Join(dir, u.Path)}
		return []byte(string(g[1]) + html.EscapeString(file.String()) + string(g[3]))
	})
}
