package doc

// Golden tests: the full HTML of `page md` for every block type, frozen in testdata/golden/*.html.
// Any byte change fails. Only values that change per run are normalized: the answer token (random nonce and
// expiry), data-file "as of" times (file mtimes move on checkout), and the checkout path the doc's src shows.
// Regenerate after an intended change with: go test -run TestGolden -update, then read the diff.

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/golden/*.html from the current renderer")

var (
	goldenTimeRe = regexp.MustCompile(`<time datetime="[^"]*">[^<]*</time>`)
)

func goldenNormalize(t *testing.T, h []byte) []byte {
	t.Helper()
	h = goldenTimeRe.ReplaceAll(h, []byte(`<time datetime="ASOF">ASOF</time>`))
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return bytes.ReplaceAll(h, []byte(tildePath(wd)), []byte("PAGEDIR"))
}

// goldenDocs is every input: each block file in testdata/golden plus the two whole sample docs.
func goldenDocs(t *testing.T) []string {
	t.Helper()
	docs, err := filepath.Glob(filepath.Join("testdata", "golden", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	docs = append(docs, filepath.Join("testdata", "page-md-extensions-sample.md"), filepath.Join("testdata", "datablocks", "index.md"))
	if len(docs) < 15 {
		t.Fatalf("want at least 15 golden docs, found %d", len(docs))
	}
	return docs
}

func goldenPath(src string) string {
	name := strings.TrimSuffix(filepath.Base(src), ".md")
	if filepath.Base(filepath.Dir(src)) == "datablocks" {
		name = "datablocks-" + name
	}
	return filepath.Join("testdata", "golden", name+".html")
}

func TestGolden(t *testing.T) {
	for _, src := range goldenDocs(t) {
		t.Run(filepath.Base(src), func(t *testing.T) {
			raw, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			o := Options{Name: filepath.Base(src), Src: src, Diagram: fakeDiagram}
			if strings.HasSuffix(src, "-off.md") { // the same doc in a viewer that runs no program
				o.Diagram = nil
			}
			got, err := Render(raw, o)
			if err != nil {
				t.Fatal(err)
			}
			got = goldenNormalize(t, got)
			gp := goldenPath(src)
			if *update {
				if err := os.WriteFile(gp, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(gp)
			if err != nil {
				t.Fatalf("%v (run go test -run TestGolden -update)", err)
			}
			if !bytes.Equal(got, want) {
				i := 0
				for i < len(got) && i < len(want) && got[i] == want[i] {
					i++
				}
				lo := max(0, i-80)
				t.Fatalf("%s differs from %s at byte %d (got %d bytes, want %d)\n got: %q\nwant: %q",
					src, gp, i, len(got), len(want), got[lo:min(len(got), i+80)], want[lo:min(len(want), i+80)])
			}
		})
	}
}

// Options.Dir, not the folder of Src, is where src= data files resolve (a host app renders stored text with an
// empty Dir so a doc cannot pull files from beside it); a bad theme or width is refused, never ignored.
func TestRenderOptions(t *testing.T) {
	data := t.TempDir()
	if err := os.MkdirAll(filepath.Join(data, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "data", "t.json"), []byte(`{"tiles":[{"value":"41","label":"calls"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	md := []byte("# T\n\n:::tiles src=data/t.json\n:::\n")
	got, err := Render(md, Options{Name: "t.md", Src: "/nowhere/t.md", Dir: data})
	if err != nil || !strings.Contains(string(got), "<b>41</b>") {
		t.Fatalf("Dir not used for data files: %v", err)
	}
	got, err = Render(md, Options{Name: "t.md", Src: filepath.Join(data, "t.md"), Dir: t.TempDir()})
	if err != nil || strings.Contains(string(got), "<b>41</b>") || !strings.Contains(string(got), "cannot read data/t.json") {
		t.Fatalf("an empty Dir must win over the folder of Src: %v", err)
	}
	for _, o := range []Options{{Theme: "blue"}, {Width: "huge"}} {
		if _, err := Render(md, o); err == nil {
			t.Errorf("%+v: want an error", o)
		}
	}
}
