// page turns a JSON spec into one self-contained HTML page in the 776 look.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"visuals/page/doc"
)

const usage = `page: a JSON spec in, one self-contained 776 HTML page out.

  page render spec.json [-o out.html] [--served-rel p] [--generated]   check, then write the page; --generated (a job's live data) warns on dense items instead of failing
  page check spec.json [--generated]    validate; exit 1 with every error listed (--generated: dense items only warn)
  page example                          print a full example spec (every kind) to stdout
  page open out.html                    open in Google Chrome
  page today [record.md]                render the day record into served/today.html, then rebuild the index
  page css                              print the full stylesheet (tokens, light/dark, classes, fonts as data URIs)
  page md file.md [-o out.html]         render a Markdown file into a page in the same look
  page md file.md --pdf out.pdf         write only a letter-paper PDF (headless Chrome; nothing goes to Docket)
      --width wide|narrow|sheet         page width, for either form (front matter width: does the same)
  page index                            rebuild served/index.html (gallery of every page and ship, by day)
  page lightbox [--dry-run]             add the photo/video lightbox to every served page that lacks it
  page refresh DOC.md [-o out.html]     run the doc's data command (run:) and :::query blocks, then render it (to out:)
  page refresh --due DIR                refresh every live doc in DIR whose every: has passed
  page query DOC.md                     run the doc's :::query blocks against their allowlisted sources (no render)

Spec reference: README.md next to the source.`

// loadSpec parses and checks a spec. generated (the render --generated flag) marks it as built from live data, the
// same as "generated": true in the spec.
func loadSpec(path string, generated ...bool) (*doc.Spec, []string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	s, err := doc.ParseSpec(b)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(generated) > 0 && generated[0] {
		s.Generated = true
	}
	dense := doc.SpecDensity(s)
	if s.Generated {
		for _, m := range dense {
			fmt.Fprintln(os.Stderr, "page: warning (generated spec): "+m)
		}
		dense = nil
	}
	return s, append(s.Check(), dense...), nil
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return fmt.Errorf("no command")
	}
	switch args[0] {
	case "example":
		_, err := os.Stdout.Write(doc.ExampleSpec())
		return err
	case "check":
		gen := len(args) == 3 && args[2] == "--generated"
		if len(args) != 2 && !gen {
			return fmt.Errorf("usage: page check spec.json [--generated]")
		}
		_, errs, err := loadSpec(args[1], gen)
		if err != nil {
			return err
		}
		if len(errs) > 0 {
			return fmt.Errorf("%d problem(s):\n  %s", len(errs), strings.Join(errs, "\n  "))
		}
		fmt.Println("ok")
		return nil
	case "render":
		var in, out, forceRel string
		gen := false
		rest := args[1:]
		for i := 0; i < len(rest); i++ {
			switch {
			case rest[i] == "-o" && i+1 < len(rest):
				out = rest[i+1]
				i++
			case rest[i] == "--served-rel" && i+1 < len(rest):
				forceRel = rest[i+1]
				i++
			case rest[i] == "--generated":
				gen = true
			case in == "":
				in = rest[i]
			default:
				return fmt.Errorf("usage: page render spec.json [-o out.html] [--served-rel path] [--generated]")
			}
		}
		if in == "" {
			return fmt.Errorf("usage: page render spec.json [-o out.html] [--served-rel path] [--generated]")
		}
		if out == "" {
			out = strings.TrimSuffix(in, filepath.Ext(in)) + ".html"
		}
		s, errs, err := loadSpec(in, gen)
		if err != nil {
			return err
		}
		if len(errs) > 0 {
			return fmt.Errorf("%d problem(s):\n  %s", len(errs), strings.Join(errs, "\n  "))
		}
		html, err := doc.RenderSpec(s)
		if err != nil {
			return err
		}
		if c := filepath.ToSlash(filepath.Clean(forceRel)); forceRel != "" && (filepath.IsAbs(forceRel) || strings.HasPrefix(forceRel, "/") || c == ".." || strings.HasPrefix(c, "../")) {
			return fmt.Errorf("--served-rel must be a path inside the served dir, got %q", forceRel)
		}
		// --served-rel: out is a staging file that a job copies to served/<path>; fix links as if the page lived there.
		rel, ok := forceRel, forceRel != ""
		if !ok {
			rel, ok = servedRel(out)
		}
		if ok {
			html = fixDocketLinks(html, rel, filepath.Dir(in), servedDir())
		}
		if err := os.WriteFile(out, html, 0o644); err != nil {
			return err
		}
		abs, _ := filepath.Abs(out)
		fmt.Printf("%s (%d KB)\n", abs, (len(html)+1023)/1024)
		return nil
	case "open":
		if len(args) != 2 {
			return fmt.Errorf("usage: page open out.html")
		}
		abs, err := filepath.Abs(args[1])
		if err != nil {
			return err
		}
		if _, err := os.Stat(abs); err != nil {
			return err
		}
		return openForUser(abs)
	case "css":
		css, err := doc.CSS()
		if err != nil {
			return err
		}
		_, err = fmt.Println(css)
		return err
	case "query":
		return cmdQuery(args[1:])
	case "refresh":
		return cmdRefresh(args[1:])
	case "md":
		return cmdMd(args[1:])
	case "today":
		return cmdToday(args[1:])
	case "lightbox":
		return cmdLightbox(args[1:])
	case "preview":
		return cmdPreview(args[1:])
	case "preview-decide":
		return cmdPreviewDecide(args[1:])
	case "index":
		return cmdIndex(args[1:])
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q (render, check, example, open, css, md, today, index)", args[0])
}

func main() {
	doc.SetNext(true) // the CLI ships the Docket upgrades; PAGE_NEXT=0 turns them off
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
		os.Exit(1)
	}
}

// openForUser opens target where the user looks: the laptop, through the openon tool (Studio when the laptop is
// unreachable). Without the tool it is the plain local open.
func openForUser(target string) error {
	if home, err := os.UserHomeDir(); err == nil {
		if tool := filepath.Join(home, ".local", "bin", "openon"); fileExists(tool) {
			return exec.Command(tool, target).Run()
		}
	}
	return exec.Command("open", "-a", "Google Chrome", target).Run()
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
