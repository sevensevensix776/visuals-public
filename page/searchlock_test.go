package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// 12 publishes at once must all land in search.json, and each one's unique word must sit in a shard under that
// page's own id. Before the lock, 48 `page md` runs kept 46 of 60 docs and pointed 6 words at the wrong page.
func TestConcurrentAddToSearchKeepsEveryDoc(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "1")
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(d, "docs"), 0o755)
	const n = 12
	for i := 0; i < n; i++ {
		html := fmt.Sprintf("<html><head><title>Doc %d</title></head><body><p>zebrafish%dword shared</p></body></html>", i, i)
		if err := os.WriteFile(filepath.Join(d, "docs", fmt.Sprintf("c%d.html", i)), []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := addToSearch(d, fmt.Sprintf("docs/c%d.html", i)); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	idx := readIdx(t, d)
	pos := map[string]int{}
	for i, p := range idx.Pages {
		pos[p.U] = i
	}
	for i := 0; i < n; i++ {
		rel := fmt.Sprintf("docs/c%d.html", i)
		id, ok := pos[rel]
		if !ok {
			t.Fatalf("%s missing from search.json (%d pages)", rel, len(idx.Pages))
		}
		w := fmt.Sprintf("zebrafish%dword", i)
		if ids := readShard(t, d, w).W[w]; len(ids) != 1 || int(ids[0]) != id {
			t.Fatalf("%s ids %v, want [%d]", w, ids, id)
		}
	}
}
