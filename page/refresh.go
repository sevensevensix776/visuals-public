package main

// `page refresh`: re-run a doc's data command, then render it.
//
// A live doc names its data command and cadence in its front matter:
//
//	---
//	title: Cerebro usage
//	run: ~/.local/bin/cortana job cerebro-usage-page --data data
//	every: 1h
//	out: cerebro-usage/index.html
//	---
//
// `page refresh DOC.md` runs `run` with /bin/sh in the doc's folder (5 minute limit), then renders the doc to `out`
// (relative to the served dir) or to -o. The data command writes the files the doc's blocks name with src=. A failed
// command still renders: each block shows its own error or its old as-of time, so stale data is visible, and the
// command exits 1. The render goes to a side file first, so a failed render keeps the last good page.
//
// After `run`, refresh runs the doc's :::query blocks (query.go) against their allowlisted sources; --no-run skips
// only `run`, --no-query skips the queries.
//
// `page refresh --due DIR` does that for every DIR/*/index.md and DIR/*.md whose `every` has passed since its out
// file was written. Cortana's `docket-refresh` job runs it every 15 minutes on
// ~/Library/Application Support/page/live. Only put docs you wrote there: `run` is a shell command.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"visuals/page/doc"
	"visuals/page/doc/diagram"
)

const refreshTimeout = 5 * time.Minute

// liveDoc is the refresh part of a doc's front matter.
type liveDoc struct {
	path, run, out string
	every          time.Duration
}

func readLiveDoc(path string) (liveDoc, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return liveDoc{}, err
	}
	_, vals, _ := doc.FrontMatter(string(raw))
	d := liveDoc{path: path, run: vals["run"], out: vals["out"]}
	if e := vals["every"]; e != "" {
		if d.every, err = time.ParseDuration(e); err != nil || d.every < time.Minute {
			return d, fmt.Errorf("%s: every %q is not a duration of 1m or more (e.g. 15m, 1h)", path, e)
		}
	}
	if d.out != "" {
		c := filepath.Clean(d.out)
		if filepath.IsAbs(c) || c == ".." || strings.HasPrefix(c, "../") {
			return d, fmt.Errorf("%s: out %q must be a path inside the served dir", path, d.out)
		}
		d.out = filepath.Join(servedDir(), c)
	}
	return d, nil
}

// refreshPath runs `~` expansion the way a shell user expects in front matter.
func expandHome(s string) string {
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(s, "~/") {
		return home + s[1:]
	}
	return strings.ReplaceAll(s, " ~/", " "+home+"/")
}

// refreshDoc runs the doc's command (if any) and renders it to out. The returned error names the failed step;
// a failed command still renders.
func refreshDoc(d liveDoc, out string, noRun, noQuery bool) error {
	if out == "" {
		out = d.out
	}
	if out == "" {
		return fmt.Errorf("%s: no out: in the front matter and no -o", d.path)
	}
	var runErr error
	if strings.TrimSpace(d.run) != "" && !noRun {
		ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
		cmd := exec.CommandContext(ctx, "/bin/sh", "-c", expandHome(d.run))
		cmd.Dir = filepath.Dir(d.path)
		home, _ := os.UserHomeDir()
		cmd.Env = append(os.Environ(), "PATH="+filepath.Join(home, ".local", "bin")+":/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:"+os.Getenv("PATH"))
		b, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			msg := strings.TrimSpace(string(b))
			if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
				msg = msg[i+1:]
			}
			runErr = fmt.Errorf("%s: run failed: %v %s", d.path, err, msg)
		}
	}
	raw, err := os.ReadFile(d.path) // read after the run: a data command may also refresh the doc itself
	if err != nil {
		return err
	}
	if !noQuery { // then the doc's own :::query blocks (query.go), each into query/<name>.json
		if _, qerr := runQueries(d.path, raw, time.Now()); qerr != nil && qerr != errNoQuery {
			runErr = errors.Join(runErr, qerr)
		}
	}
	page, err := doc.Render([]byte(string(raw)), doc.Options{Name: filepath.Base(filepath.Dir(d.path)), Src: d.path, Diagram: diagram.Hook()})
	if err != nil {
		return fmt.Errorf("%s: render: %w", d.path, err)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	side := filepath.Join(filepath.Dir(out), "."+filepath.Base(out)+".new")
	if err := os.WriteFile(side, page, 0o644); err != nil {
		return err
	}
	if err := os.Rename(side, out); err != nil {
		os.Remove(side)
		return err
	}
	fmt.Printf("%s -> %s (%d KB)\n", d.path, out, (len(page)+1023)/1024)
	return runErr
}

// dueDocs lists the live docs in dir whose cadence has passed. A doc with no every or no out is skipped.
func dueDocs(dir string, now time.Time) (due []liveDoc, errs []error) {
	var paths []string
	for _, pat := range []string{"*/index.md", "*.md"} {
		m, _ := filepath.Glob(filepath.Join(dir, pat))
		paths = append(paths, m...)
	}
	sort.Strings(paths)
	for _, p := range paths {
		d, err := readLiveDoc(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if d.every == 0 || d.out == "" {
			continue
		}
		if st, err := os.Stat(d.out); err == nil && now.Sub(st.ModTime()) < d.every-30*time.Second {
			continue // 30s of slack so a 15-minute tick never skips an hourly page by a few seconds
		}
		due = append(due, d)
	}
	return due, errs
}

func cmdRefresh(args []string) error {
	usage := fmt.Errorf("usage: page refresh DOC.md [-o out.html] [--no-run] [--no-query] | page refresh --due DIR [--dry-run]")
	if len(args) >= 2 && args[0] == "--due" {
		dry := len(args) == 3 && args[2] == "--dry-run"
		if len(args) > 2 && !dry {
			return usage
		}
		due, errs := dueDocs(args[1], time.Now())
		for _, d := range due {
			if dry {
				fmt.Printf("due: %s -> %s\n", d.path, d.out)
				continue
			}
			if err := refreshDoc(d, "", false, false); err != nil {
				errs = append(errs, err)
			}
		}
		fmt.Printf("refresh: %d due, %d problem(s)\n", len(due), len(errs))
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		if len(errs) > 0 {
			return fmt.Errorf("%d problem(s)", len(errs))
		}
		return nil
	}
	var in, out string
	noRun, noQuery := false, false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--no-run":
			noRun = true
		case args[i] == "--no-query":
			noQuery = true
		case args[i] == "-o" && i+1 < len(args):
			out = args[i+1]
			i++
		case in == "":
			in = args[i]
		default:
			return usage
		}
	}
	if in == "" {
		return usage
	}
	d, err := readLiveDoc(in)
	if err != nil {
		return err
	}
	return refreshDoc(d, out, noRun, noQuery)
}
