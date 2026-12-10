package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"visuals/page/doc"
	"visuals/page/doc/diagram"
	"visuals/page/doc/pdf"
)

const mdUsage = "usage: page md file.md [-o out.html | --pdf out.pdf] [--width wide|narrow|sheet] [--check]"

// cmdMd is `page md`: render (or shape-check) one Markdown doc with doc.Render, write the page, and publish a copy
// to Docket. With --pdf it writes only that PDF (pdf.Render) and publishes nothing.
func cmdMd(args []string) error {
	var in, out, pdfOut, width string
	check := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--check":
			check = true
		case args[i] == "-o" && i+1 < len(args):
			out = args[i+1]
			i++
		// A flag with no value is refused here: read as a file name it could end in a publish nobody asked for.
		case args[i] == "--pdf" || args[i] == "--width":
			if i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return fmt.Errorf("%s needs a value; %s", args[i], mdUsage)
			}
			if args[i] == "--pdf" {
				pdfOut = args[i+1]
			} else {
				width = args[i+1]
			}
			i++
		case in == "":
			in = args[i]
		default:
			return fmt.Errorf("%s", mdUsage)
		}
	}
	if in == "" {
		return fmt.Errorf("%s", mdUsage)
	}
	if pdfOut != "" && (out != "" || check || !strings.EqualFold(filepath.Ext(pdfOut), ".pdf")) {
		return fmt.Errorf("--pdf takes a .pdf file name and goes without -o and --check; %s", mdUsage)
	}
	raw, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	if check {
		probs := append(doc.CheckDoc(string(raw)), missingImages(string(raw), filepath.Dir(in))...)
		for _, p := range probs {
			fmt.Printf("%s: %s\n", in, p)
		}
		if n := doc.Errors(probs); n > 0 {
			return fmt.Errorf("%d problem(s): see DOC-SHAPE.md", n)
		}
		fmt.Printf("%s: ok (doc shape)\n", in)
		return nil
	}
	// A doc that opens with front matter claims the doc shape, so it must pass the shape check before anything is
	// written or published. Older docs without front matter
	// publish as before.
	if strings.HasPrefix(string(raw), "---") {
		probs := append(doc.CheckDoc(string(raw)), missingImages(string(raw), filepath.Dir(in))...)
		if n := doc.Errors(probs); n > 0 {
			for _, p := range probs {
				fmt.Printf("%s: %s\n", in, p)
			}
			return fmt.Errorf("not published: %d doc-shape problem(s); fix them (page md --check) and run again", n)
		}
	}
	opts := doc.Options{Name: filepath.Base(in), Src: in, Width: width, Diagram: diagram.Hook()}
	if pdfOut != "" {
		b, err := pdf.Render(context.Background(), raw, opts)
		if err != nil {
			return err
		}
		return writeOut(pdfOut, b)
	}
	if out == "" {
		out = strings.TrimSuffix(in, filepath.Ext(in)) + ".html"
	}
	page, err := doc.Render(raw, opts)
	if err != nil {
		return err
	}
	if err := writeOut(out, page); err != nil {
		return err
	}
	url, err := publishToDocket(in, page)
	// Only a real publish touches search.json (PAGE_NO_DOCKET returns "" and must not rewrite it).
	if err == nil && url != "" {
		if rel, ok := strings.CutPrefix(url, docketHost()); ok {
			if serr := addToSearch(servedDir(), rel); serr != nil {
				fmt.Fprintln(os.Stderr, "page: search.json:", serr)
			}
		}
	}
	if url != "" {
		fmt.Printf("Docket: %s\n", url)
	}
	return err
}

// writeOut writes one output file and prints its path and size.
func writeOut(path string, b []byte) error {
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	abs, _ := filepath.Abs(path)
	fmt.Printf("%s (%d KB)\n", abs, (len(b)+1023)/1024)
	return nil
}
