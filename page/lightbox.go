package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"visuals/page/doc"
)

// Docket is plain Caddy file_server, which cannot rewrite a response body, so the lightbox reaches pages the
// generator did not write by a sweep: every served .html without id="lb-script" gets the self-contained snippet
// before its last </body>. The sweep runs inside `page index` (which `page today` and the publishers already run)
// and by hand as `page lightbox`. It keeps each file's mtime, so the gallery's day grouping does not move.

// sweepLightbox patches every served page that lacks the lightbox. dry=true only counts. It returns the paths it
// changed (or would change).
func sweepLightbox(served string, dry bool) ([]string, error) {
	var changed []string
	err := filepath.WalkDir(served, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && filepath.Dir(p) == served && d.Name() == previewDirName {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".html") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		out := doc.InjectLightbox(raw)
		if len(out) == len(raw) {
			return nil
		}
		changed = append(changed, p)
		if dry {
			return nil
		}
		st, err := os.Stat(p)
		if err != nil {
			return nil
		}
		tmp := p + ".lb-tmp"
		if err := os.WriteFile(tmp, out, st.Mode().Perm()); err != nil {
			return err
		}
		if err := os.Rename(tmp, p); err != nil {
			os.Remove(tmp)
			return err
		}
		return os.Chtimes(p, st.ModTime(), st.ModTime())
	})
	return changed, err
}

func cmdLightbox(args []string) error {
	dry := false
	for _, a := range args {
		if a == "--dry-run" || a == "-n" {
			dry = true
		} else {
			return fmt.Errorf("usage: page lightbox [--dry-run]")
		}
	}
	changed, err := sweepLightbox(servedDir(), dry)
	verb := "patched"
	if dry {
		verb = "would patch"
	}
	fmt.Printf("%s %d page(s)\n", verb, len(changed))
	return err
}
