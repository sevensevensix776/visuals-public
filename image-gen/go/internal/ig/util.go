// Package ig is the Go port of image-gen (generate.mjs, generate-video.mjs,
// generate-video-veo.mjs). It keeps the JS flags, output text, exit codes and
// output file locations. Each Run* function takes its I/O so tests can drive it.
package ig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

// Env is the process environment lookup (injected in tests).
type Env func(string) string

// IO bundles the streams and the sleep hook for a run.
type IO struct {
	Stdout io.Writer
	Stderr io.Writer
	Sleep  func(time.Duration)
	Env    Env
}

func (io *IO) out(f string, a ...any) { fmt.Fprintf(io.Stdout, f, a...) }
func (io *IO) err(f string, a ...any) { fmt.Fprintf(io.Stderr, f, a...) }
func (io *IO) println(s string)       { fmt.Fprintln(io.Stdout, s) }
func (io *IO) eprintln(s string)      { fmt.Fprintln(io.Stderr, s) }

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)
var edgeDash = regexp.MustCompile(`^-|-$`)

// slugify mirrors the JS slugify: lowercase, collapse non-alnum to "-",
// trim one dash at each end, cut at 50 chars.
func slugify(text string) string {
	s := nonAlnum.ReplaceAllString(strings.ToLower(text), "-")
	s = edgeDash.ReplaceAllString(s, "")
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}

// timestamp mirrors new Date().toISOString().replace(/[:.]/g,"-").slice(0,19).
func timestamp(t time.Time) string {
	return strings.NewReplacer(":", "-", ".", "-").Replace(t.UTC().Format("2006-01-02T15:04:05.000Z"))[:19]
}

// jsSlice is String.prototype.slice(0, n), counted in UTF-16 units.
func jsSlice(s string, n int) string {
	u := utf16.Encode([]rune(s))
	if len(u) <= n {
		return s
	}
	return string(utf16.Decode(u[:n]))
}

func jsLen(s string) int { return len(utf16.Encode([]rune(s))) }

var intPrefix = regexp.MustCompile(`^\s*[+-]?[0-9]+`)

// jsParseInt mirrors parseInt(s, 10); ok=false means NaN.
func jsParseInt(s string) (int, bool) {
	m := intPrefix.FindString(s)
	if m == "" {
		return 0, false
	}
	var n int
	fmt.Sscanf(strings.TrimSpace(m), "%d", &n)
	return n, true
}

func kb(n int) string { return fmt.Sprintf("%d", int(math.Floor(float64(n)/1024+0.5))) }

func resolveOutput(outputFlag, defaultName string, env Env) string {
	if strings.Contains(outputFlag, "/") && outputFlag != "" {
		return outputFlag
	}
	name := outputFlag
	if name == "" {
		name = defaultName
	}
	return filepath.Join(outputDir(env), name)
}

// outputDir is where the JS scripts write (their own dir's output/).
// IMAGE_GEN_OUTPUT_DIR overrides it (Go-only, used by tests).
func outputDir(env Env) string {
	if d := env("IMAGE_GEN_OUTPUT_DIR"); d != "" {
		return d
	}
	return filepath.Join(imageGenDir(), "output")
}

// imageGenDir finds image-gen/ from the running binary (<image-gen>/go/bin/<name>), so a clone
// anywhere writes next to itself. A binary copied out of the repo gets ~/.local/share/image-gen.
func imageGenDir() string {
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			bin := filepath.Dir(real)
			if filepath.Base(bin) == "bin" && filepath.Base(filepath.Dir(bin)) == "go" {
				return filepath.Dir(filepath.Dir(bin))
			}
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "image-gen")
}

func writeOutput(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// apiMessage mirrors body?.error?.message || JSON.stringify(body).slice(0,200).
func apiMessage(raw []byte) string {
	var b struct {
		Error struct {
			Message any `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &b) == nil {
		if s, ok := b.Error.Message.(string); ok && s != "" {
			return s
		}
	}
	var c bytes.Buffer
	if len(raw) == 0 || json.Compact(&c, raw) != nil {
		return "{}"
	}
	return jsSlice(c.String(), 200)
}
