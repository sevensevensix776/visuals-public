package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readShard(t *testing.T, d, word string) ftShard {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(d, ftDir, ftKey(word)+".json"))
	if err != nil {
		return ftShard{}
	}
	var sh ftShard
	if err := json.Unmarshal(raw, &sh); err != nil {
		t.Fatal(err)
	}
	return sh
}

func readIdx(t *testing.T, d string) searchIndex {
	t.Helper()
	raw, _ := os.ReadFile(filepath.Join(d, "search.json"))
	var idx searchIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	return idx
}

// A word deep in a body lands in its shard with that page's id; script, style, hidden and stop words do not.
func TestFullTextIndexesBodyWordsOnly(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "1")
	os.WriteFile(filepath.Join(d, "deep.html"), []byte(`<html><head><title>Deep doc</title><style>.zzstyleword{color:red}</style></head><body><p>`+strings.Repeat("filler text ", 3000)+` nightingale</p><script>var zzscriptword=1</script><span hidden>zzhiddenword</span><p>with the and</p></body></html>`), 0o644)
	if _, err := buildIndex(d, false); err != nil {
		t.Fatal(err)
	}
	idx := readIdx(t, d)
	if idx.FT == "" {
		t.Fatal("search.json has no ft token")
	}
	want := -1
	for i, p := range idx.Pages {
		if p.U == "deep.html" {
			want = i
		}
	}
	sh := readShard(t, d, "nightingale")
	if sh.B != idx.FT || len(sh.W["nightingale"]) != 1 || int(sh.W["nightingale"][0]) != want || want < 0 {
		t.Fatalf("nightingale: shard %+v, want id %d token %s", sh, want, idx.FT)
	}
	for _, w := range []string{"zzscriptword", "zzstyleword", "zzhiddenword", "the", "and", "with"} {
		if ids := readShard(t, d, w).W[w]; len(ids) != 0 {
			t.Errorf("%q indexed: %v", w, ids)
		}
	}
	if strings.Contains(string(mustRead(t, filepath.Join(d, "search.json"))), "nightingale") {
		t.Error("deep word leaked into search.json")
	}
}

func mustRead(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Without PAGE_NEXT=1 nothing is written. A `page md` publish adds its words and keeps every id in place.
func TestFullTextOffWithoutNextAndMdUpdatesShards(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "")
	buildIndex(d, false)
	if exists(filepath.Join(d, ftDir)) || readIdx(t, d).FT != "" {
		t.Fatal("full text written without PAGE_NEXT=1")
	}
	t.Setenv("PAGE_NEXT", "1")
	buildIndex(d, false)
	before := readIdx(t, d)
	src := filepath.Join(t.TempDir(), "fresh.md")
	os.WriteFile(src, []byte("# Fresh\n\nA sentence with marmalade inside.\n"), 0o644)
	if err := cmdMd([]string{src}); err != nil {
		t.Fatal(err)
	}
	after := readIdx(t, d)
	if after.FT != before.FT {
		t.Fatal("token changed on md publish")
	}
	for i, p := range before.Pages {
		if after.Pages[i].U != p.U {
			t.Fatalf("id %d moved: %s -> %s", i, p.U, after.Pages[i].U)
		}
	}
	id := -1
	for i, p := range after.Pages {
		if strings.Contains(p.U, "fresh") {
			id = i
		}
	}
	if ids := readShard(t, d, "marmalade").W["marmalade"]; id < 0 || len(ids) != 1 || int(ids[0]) != id {
		t.Fatalf("marmalade ids %v, want [%d]", ids, id)
	}
}

// A republish without a word takes the page out of that word's shard; words kept stay; a neighbour page is untouched.
func TestFullTextRepublishDropsStaleWords(t *testing.T) {
	d := fakeServed(t)
	t.Setenv("PAGE_NEXT", "1")
	buildIndex(d, false)
	src := filepath.Join(t.TempDir(), "stale.md")
	os.WriteFile(src, []byte("# Stale test\n\nA zebrafish swims with a lanternfish.\n"), 0o644)
	if err := cmdMd([]string{src}); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(src, []byte("# Stale test\n\nA lanternfish swims alone.\n"), 0o644)
	if err := cmdMd([]string{src}); err != nil {
		t.Fatal(err)
	}
	if ids := readShard(t, d, "zebrafish").W["zebrafish"]; len(ids) != 0 {
		t.Fatalf("zebrafish still lists %v after republish", ids)
	}
	idx := readIdx(t, d)
	id := -1
	for i, p := range idx.Pages {
		if strings.Contains(p.U, "stale") {
			id = i
		}
	}
	if ids := readShard(t, d, "lanternfish").W["lanternfish"]; id < 0 || len(ids) != 1 || int(ids[0]) != id {
		t.Fatalf("lanternfish ids %v, want [%d]", ids, id)
	}
	if len(readFtPages(filepath.Join(d, ftDir))[fmt.Sprint(id)]) == 0 {
		t.Fatal("_pages.json has no shard keys for the page")
	}
}
