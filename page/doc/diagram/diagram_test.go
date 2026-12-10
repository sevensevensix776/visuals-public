package diagram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fake writes a diagram CLI that logs its arguments and writes two SVGs holding its stdin.
func fake(t *testing.T, body string) (Runner, string) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	bin := filepath.Join(dir, "diagram")
	script := "#!/bin/sh\necho \"$1 $2 $3 $4 $5 $6\" >> " + log + "\n" + body
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return Runner{Bin: bin, Cache: filepath.Join(dir, "cache")}, log
}

const draws = `src=$(cat); echo "<svg>$src light</svg>" > "$7.light.svg"; echo "<svg>$src dark</svg>" > "$7.dark.svg"`

// The command is fixed (--safe, a known engine, both themes), the source goes on stdin only, and the same source is
// drawn once.
func TestDrawFixedArgvAndCache(t *testing.T) {
	r, log := fake(t, draws)
	for range 2 {
		got, err := r.Draw(context.Background(), "d2", "a -> $(touch /nope)")
		if err != nil || !strings.Contains(string(got.Light), "a -> $(touch /nope) light") || !strings.Contains(string(got.Dark), "dark") {
			t.Fatalf("%s %v", got.Light, err)
		}
	}
	if _, err := r.Draw(context.Background(), "d2", "other"); err != nil {
		t.Fatal(err)
	}
	calls, _ := os.ReadFile(log)
	if string(calls) != strings.Repeat("--safe --engine d2 --theme both --out\n", 2) {
		t.Fatalf("calls:\n%s", calls)
	}
	if _, err := r.Draw(context.Background(), "--png", "x"); err == nil {
		t.Fatal("an unknown engine must not reach the command line")
	}
}

// A hung renderer and its children are ended at the deadline; a failing one says why.
func TestDrawTimeoutAndFailure(t *testing.T) {
	r, _ := fake(t, "sleep 30 & wait")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := r.Draw(ctx, "d2", "x"); err == nil || !strings.Contains(err.Error(), "timed out") || time.Since(start) > 5*time.Second {
		t.Fatalf("after %v: %v", time.Since(start), err)
	}
	r, _ = fake(t, "echo 'info: font loaded' >&2; echo 'err: line 1: bad arrow' >&2; exit 1")
	if _, err := r.Draw(context.Background(), "d2", "x"); err == nil || !strings.Contains(err.Error(), "failed: err: line 1: bad arrow") {
		t.Fatalf("%v", err)
	}
}
