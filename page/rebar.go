package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"visuals/page/doc"
)

// rebarBeforeRename is a test hook: it runs after the new bytes are written to the temp file, before the re-check.
var rebarBeforeRename func(p string)

const (
	barStyleOpen  = `<style id="dbar-style">`
	barScriptOpen = `<script id="dbar-script">`
	barScriptEnd  = `</script>`
)

// swapBar returns raw with its Docket bar block replaced by bar. ok=false: the page has no bar (never touched).
// bad=true: the block is malformed (a missing or doubled tag, or the style and script not adjacent); raw is untouched.
func swapBar(raw []byte, bar string) (out []byte, ok, bad bool) {
	if !bytes.Contains(raw, []byte(`id="dbar-script"`)) {
		return raw, false, false
	}
	if bytes.Count(raw, []byte(barStyleOpen)) != 1 || bytes.Count(raw, []byte(barScriptOpen)) != 1 {
		return raw, true, true
	}
	s := bytes.Index(raw, []byte(barStyleOpen))
	c := bytes.Index(raw, []byte(barScriptOpen))
	if c < s || !bytes.HasSuffix(raw[s:c], []byte(`</style>`)) || bytes.Count(raw[s:c], []byte(`</style>`)) != 1 {
		return raw, true, true
	}
	e := bytes.Index(raw[c:], []byte(barScriptEnd))
	if e < 0 {
		return raw, true, true
	}
	end := c + e + len(barScriptEnd)
	out = append(append(append([]byte{}, raw[:s]...), bar...), raw[end:]...)
	return out, true, false
}

// refreshBars rewrites the Docket bar block in place in every served page that already has one, so a bar fix
// reaches old pages without a republish. Pages without the bar are never touched. It writes only when the bytes
// change, temp-then-rename, keeping mode and mtime (a bar swap is not "new since your visit"). Off when
// doc.Next() is off. Returns pages rewritten and pages skipped as malformed.
func refreshBars(served string) (refreshed, skipped int, err error) {
	if !doc.Next() {
		return 0, 0, nil
	}
	if err := os.MkdirAll(served, 0o755); err != nil {
		return 0, 0, err
	}
	lf, err := os.OpenFile(filepath.Join(served, ".rebar.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return 0, 0, err
	}
	defer lf.Close()
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return 0, 0, nil // another refresh is running; it does the same work
	}
	defer syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)

	bar := doc.DocketBarTag()
	err = filepath.WalkDir(served, func(p string, d fs.DirEntry, werr error) error {
		if d.IsDir() && filepath.Dir(p) == served && d.Name() == previewDirName {
			return filepath.SkipDir // preview copies are not real pages
		}
		if werr != nil || d.IsDir() || d.Type()&fs.ModeSymlink != 0 || !strings.EqualFold(filepath.Ext(p), ".html") {
			return nil // a symlink is never replaced: the rename would swap the link for a file
		}
		if strings.HasPrefix(filepath.Base(p), ".") || p == filepath.Join(served, "index.html") {
			return nil
		}
		st0, lerr := os.Lstat(p)
		if lerr != nil || !st0.Mode().IsRegular() {
			return nil
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		out, ok, bad := swapBar(raw, bar)
		if !ok {
			return nil
		}
		if bad {
			skipped++
			return nil
		}
		if bytes.Equal(out, raw) {
			return nil
		}
		st := st0
		tmp := p + ".bar-tmp"
		if err := os.WriteFile(tmp, out, st.Mode().Perm()); err != nil {
			return err
		}
		if rebarBeforeRename != nil {
			rebarBeforeRename(p)
		}
		// A republish may have landed since the read: if size or mtime moved, drop our copy and leave the new page.
		if st1, e := os.Lstat(p); e != nil || !st1.Mode().IsRegular() || st1.Size() != st.Size() || !st1.ModTime().Equal(st.ModTime()) {
			os.Remove(tmp)
			skipped++
			return nil
		}
		if err := os.Rename(tmp, p); err != nil {
			os.Remove(tmp)
			return err
		}
		if err := os.Chtimes(p, st.ModTime(), st.ModTime()); err != nil {
			return err
		}
		refreshed++
		return nil
	})
	return refreshed, skipped, err
}

// barBackfillCutoff: a page whose mtime is at or after the Docket bar ship (visuals 8599aa9, 2026-12-08 14:26:49 PT)
// and has no bar was published with PAGE_NEXT=0, an explicit opt-out. Backfill never adds a bar to it.
var barBackfillCutoff = time.Date(2026, 12, 8, 14, 26, 49, 0, time.FixedZone("PST", -8*3600))

// addBar returns raw with bar inserted just before its single </body>. ok=false: the page is not eligible.
func addBar(raw []byte, bar string) (out []byte, ok bool) {
	if !bytes.Contains(raw, []byte(`class="md`)) || bytes.Contains(raw, []byte(`id="dbar-script"`)) ||
		bytes.Count(raw, []byte("</body>")) != 1 {
		return raw, false
	}
	i := bytes.Index(raw, []byte("</body>"))
	return append(append(append([]byte{}, raw[:i]...), bar...), raw[i:]...), true
}

// backfillBars adds the Docket bar to old `page md` pages that never got one: served/docs/*.html and the top-level
// served/*.html (one level each; 2026-12-08: all 63 top-level candidates dry-run with the bar injected, none broke).
// Same safety as refreshBars: temp file, re-stat before rename, original mtime kept (an added bar must not make
// the page look new). Returns pages changed. Off when doc.Next() is off.
func backfillBars(served string) (added int, err error) {
	if !doc.Next() {
		return 0, nil
	}
	lf, err := os.OpenFile(filepath.Join(served, ".rebar.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return 0, err
	}
	defer lf.Close()
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return 0, nil
	}
	defer syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)

	bar := doc.DocketBarTag()
	for _, dir := range []string{filepath.Join(served, "docs"), served} {
		ents, rerr := os.ReadDir(dir)
		if rerr != nil {
			if os.IsNotExist(rerr) {
				continue
			}
			return added, rerr
		}
		n, ferr := backfillDir(dir, ents, bar)
		added += n
		if ferr != nil {
			return added, ferr
		}
	}
	return added, nil
}

// backfillDir adds the bar to each eligible page directly in dir.
func backfillDir(docs string, ents []os.DirEntry, bar string) (added int, err error) {
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || skipServedName(name) || !strings.HasSuffix(name, ".html") {
			continue
		}
		p := filepath.Join(docs, name)
		st, lerr := os.Lstat(p)
		if lerr != nil || !st.Mode().IsRegular() || !st.ModTime().Before(barBackfillCutoff) {
			continue
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			continue
		}
		out, ok := addBar(raw, bar)
		if !ok {
			continue
		}
		tmp := p + ".bar-tmp"
		if err := os.WriteFile(tmp, out, st.Mode().Perm()); err != nil {
			return added, err
		}
		if rebarBeforeRename != nil {
			rebarBeforeRename(p)
		}
		if st1, e := os.Lstat(p); e != nil || !st1.Mode().IsRegular() || st1.Size() != st.Size() || !st1.ModTime().Equal(st.ModTime()) {
			os.Remove(tmp)
			continue
		}
		if err := os.Rename(tmp, p); err != nil {
			os.Remove(tmp)
			return added, err
		}
		if err := os.Chtimes(p, st.ModTime(), st.ModTime()); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
