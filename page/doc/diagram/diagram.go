// Package diagram is the Options.Diagram hook that runs the diagram CLI (visuals/diagram-gen): fixed arguments, the
// doc's source on stdin only, the CLI's --safe mode, a timeout, a size cap, and a cache keyed by the source's hash.
// Only a program that may run code imports it; the doc package itself runs nothing.
package diagram

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"visuals/page/doc"
)

const maxOutput = 4 << 20

// Runner draws diagrams. The zero value uses `diagram` from PATH (else ~/.local/bin/diagram) and the user cache.
type Runner struct {
	Bin   string // the diagram CLI
	Cache string // folder of drawn SVGs
}

// Hook is the Options.Diagram of the page command.
func Hook() func(context.Context, string, string) (doc.DiagramSVG, error) {
	return Runner{}.Draw
}

func (r Runner) bin() (string, error) {
	if r.Bin != "" {
		return r.Bin, nil
	}
	if p, err := exec.LookPath("diagram"); err == nil {
		return filepath.Abs(p)
	}
	home, _ := os.UserHomeDir()
	p := filepath.Join(home, ".local", "bin", "diagram")
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("the diagram CLI is not installed (run visuals/install.sh)")
	}
	return p, nil
}

// rendererStamp changes when a file of the renderer changes, so a new theme or engine draws afresh.
func rendererStamp(bin string) string {
	if real, err := filepath.EvalSymlinks(bin); err == nil {
		bin = real
	}
	dir := filepath.Dir(bin)
	files := []string{bin}
	for _, g := range []string{"*.mjs", "themes/*.mjs", "package-lock.json", "../theme/776.json"} {
		m, _ := filepath.Glob(filepath.Join(dir, g))
		files = append(files, m...)
	}
	var b strings.Builder
	for _, f := range files {
		if i, err := os.Stat(f); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", filepath.Base(f), i.Size(), i.ModTime().UnixNano())
		}
	}
	return b.String()
}

// Draw returns the light and dark SVG of one source, from the cache when the same source was drawn before.
func (r Runner) Draw(ctx context.Context, engine, src string) (doc.DiagramSVG, error) {
	var none doc.DiagramSVG
	if !slices.Contains(doc.DiagramEngines, engine) { // the engine is an argument of the command: only known words
		return none, fmt.Errorf("unknown engine %q", engine)
	}
	bin, err := r.bin()
	if err != nil {
		return none, err
	}
	cache := r.Cache
	if cache == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return none, err
		}
		cache = filepath.Join(base, "page", "diagrams")
	}
	sum := sha256.Sum256([]byte(engine + "\x00" + rendererStamp(bin) + "\x00" + src))
	key := filepath.Join(cache, hex.EncodeToString(sum[:16]))
	if l, lerr := readCapped(key + ".light.svg"); lerr == nil {
		if d, derr := readCapped(key + ".dark.svg"); derr == nil {
			return doc.DiagramSVG{Light: l, Dark: d}, nil
		}
	}
	tmp, err := os.MkdirTemp("", "page-diagram-")
	if err != nil {
		return none, err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.CommandContext(ctx, bin, "--safe", "--engine", engine, "--theme", "both", "--out", filepath.Join(tmp, "d"))
	cmd.Dir = tmp
	cmd.Stdin = strings.NewReader(src)
	var out tail
	cmd.Stdout, cmd.Stderr = &out, &out
	// node starts d2 and a browser: a timeout ends the whole group, not only the shell.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	// A background job's PATH is short; node and d2 live in these folders.
	cmd.Env = append(os.Environ(), "PATH="+strings.Join([]string{os.Getenv("PATH"), filepath.Dir(bin), "/opt/homebrew/bin", "/usr/local/bin"}, string(os.PathListSeparator)))
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return none, fmt.Errorf("the diagram CLI timed out: %w", ctx.Err())
		}
		return none, fmt.Errorf("the diagram CLI failed: %s", out.reason(err))
	}
	l, err := readCapped(filepath.Join(tmp, "d.light.svg"))
	if err != nil {
		return none, err
	}
	d, err := readCapped(filepath.Join(tmp, "d.dark.svg"))
	if err != nil {
		return none, err
	}
	// A cache that cannot be written only costs the next render time.
	if os.MkdirAll(cache, 0o700) == nil {
		_ = writeAtomic(key+".light.svg", l)
		_ = writeAtomic(key+".dark.svg", d)
	}
	return doc.DiagramSVG{Light: l, Dark: d}, nil
}

func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxOutput+1))
	if err == nil && len(b) > maxOutput {
		err = fmt.Errorf("the SVG is over %d bytes", maxOutput)
	}
	return b, err
}

func writeAtomic(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".new-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// tail keeps the last bytes a command printed.
type tail struct{ b bytes.Buffer }

func (t *tail) Write(p []byte) (int, error) {
	t.b.Write(p)
	if n := t.b.Len(); n > 8<<10 {
		t.b.Next(n - 4<<10)
	}
	return len(p), nil
}

// d2 names its own temp copy of the source in every error: only the line and column are about the doc.
var d2PathRe = regexp.MustCompile(`(?:failed to compile )?\S*in\.d2:(?: \S*in\.d2:)?`)

// reason is the first lines that say what went wrong.
func (t *tail) reason(err error) string {
	var keep []string
	for _, l := range strings.Split(d2PathRe.ReplaceAllString(t.b.String(), "line "), "\n") {
		if l = strings.TrimSpace(l); l != "" && len(keep) < 4 && !strings.HasSuffix(l, "render failed:") && !strings.HasPrefix(l, "info:") && !strings.HasPrefix(l, "Fix the source") {
			keep = append(keep, l)
		}
	}
	if len(keep) == 0 {
		return err.Error()
	}
	return strings.Join(keep, " ")
}
