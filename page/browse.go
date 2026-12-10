package main

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
)

// browseTemplate is the Caddy `browse` template for Docket's folder listings. Caddyfile points at
// ~/Library/Application Support/page/browse.html; `page index` installs this copy there, so the repo is the source.
//
//go:embed assets/browse.html
var browseTemplate []byte

// browsePath is where Caddy reads the template. PAGE_BROWSE overrides it; with PAGE_SERVED set and no PAGE_BROWSE
// (the tests) it returns "" so a test never touches the real App Support.
func browsePath() string {
	if p := os.Getenv("PAGE_BROWSE"); p != "" {
		return p
	}
	if os.Getenv("PAGE_SERVED") != "" {
		return ""
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "page", "browse.html")
}

// installBrowse writes the embedded template to path when it is missing or differs (temp file, then rename, mode
// 0644). It reports whether it wrote. Identical bytes: no write, mtime kept.
func installBrowse(path string) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, browseTemplate) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".browse-*.tmp")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(browseTemplate); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	return true, os.Rename(tmp.Name(), path)
}
