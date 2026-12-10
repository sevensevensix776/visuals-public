package tokens

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Each output is derived from house.json. A hand edit to an output must fail here, with the fix named.

func TestSwiftMatchesCommitted(t *testing.T) {
	const path = "../../../cortana/clients/apple/Shared/Theme+Tokens.swift"
	have, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("cortana repo not beside visuals (%v): Swift drift is checked from cortana's own test", err)
	}
	want, err := Swift()
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != want {
		t.Fatal("Theme+Tokens.swift differs from house.json: do not edit it by hand; run `go run ./cmd/tokens` in visuals/page")
	}
}

// edited returns the source with one literal replaced; it must exist exactly once.
func edited(t *testing.T, src0 []byte, old, new string) []byte {
	t.Helper()
	src := string(src0)
	if strings.Count(src, old) != 1 {
		t.Fatalf("test setup: %q is in house.json %d times, want 1", old, strings.Count(src, old))
	}
	return []byte(strings.Replace(src, old, new, 1))
}

// withSource swaps the embedded source for one test.
func withSource(t *testing.T, b []byte) {
	t.Helper()
	t.Cleanup(UseSource(b))
}

func swiftFor(t *testing.T, src []byte) string {
	t.Helper()
	withSource(t, src)
	s, err := Swift()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The ASK card has ONE set of values: a change to a house.ask key moves the Swift (and the page CSS reads
// the same keys: see doc TestAskCSSMovesWithSource). Table-driven over every SagaAsk entry.
func TestAskKeysDriveSwift(t *testing.T) {
	orig := append([]byte(nil), Source()...)
	base := swiftFor(t, orig)
	withSource(t, orig)
	h := MustHouse()
	num := func(v float64) string { return strconv.FormatFloat(math.Round(v*1e6)/1e6, 'f', -1, 64) }
	line := func(name string, v float64) string { return fmt.Sprintf("static let %s: CGFloat = %s\n", name, num(v)) }
	for _, s := range SagaAsk {
		old := h.Ask.Get(s.Key)
		words := strings.Fields(old)
		bumped := strings.TrimSuffix(strings.TrimSuffix(old, "px"), "em")
		unit := strings.TrimPrefix(old, bumped)
		if s.Part > 0 {
			w := words[s.Part-1]
			unit = strings.TrimLeft(w, "-.0123456789")
			words[s.Part-1] = num(h.SagaValue("", s.Key, s.Part)+7) + unit
			bumped = strings.Join(words, " ")
		} else {
			bumped = num(h.SagaValue("", s.Key, 0)+7) + unit
		}
		got := swiftFor(t, edited(t, orig, `"`+s.Key+`": "`+old+`"`, `"`+s.Key+`": "`+bumped+`"`))
		if !strings.Contains(base, line(s.Swift, h.SagaValue(s.Swift, s.Key, s.Part))) {
			t.Errorf("%s: default Swift lacks %s", s.Key, s.Swift)
		}
		if want := line(s.Swift, h.SagaValue(s.Swift, s.Key, s.Part)+7); !strings.Contains(got, want) {
			t.Errorf("%s -> %s: Swift did not follow (want %q)", s.Key, s.Swift, strings.TrimSpace(want))
		}
	}
	if swiftFor(t, orig) != base {
		t.Error("default Swift is not stable")
	}
}

// Every house.ask key is drawn by the app or is on the page-only list with a reason; no stale entries.
func TestAskKeysAreMappedOrPageOnly(t *testing.T) {
	h := MustHouse()
	mapped := map[string]bool{}
	swift := map[string]bool{}
	for _, s := range SagaAsk {
		mapped[s.Key] = true
		swift[s.Swift] = true
	}
	for _, v := range h.Ask {
		if strings.HasPrefix(v.Name, "$") {
			continue
		}
		reason, only := SagaPageOnly[v.Name]
		switch {
		case !mapped[v.Name] && !only:
			t.Errorf("house.ask %s reaches neither the Swift (tokens.SagaAsk) nor SagaPageOnly: map it or say why it is page-only", v.Name)
		case mapped[v.Name] && only:
			t.Errorf("house.ask %s is both mapped and page-only", v.Name)
		case only && strings.TrimSpace(reason) == "":
			t.Errorf("house.ask %s is page-only without a reason", v.Name)
		}
	}
	for k := range SagaPageOnly {
		if h.Ask.Get(k) == "" {
			t.Errorf("SagaPageOnly lists %s, which is not in house.ask", k)
		}
	}
	for _, v := range h.AskApp {
		if !strings.HasPrefix(v.Name, "$") && !swift[v.Name] {
			t.Errorf("house.ask_app %s names no Layout.saga* constant", v.Name)
		}
	}
}

// sagaLine is --line composited over --bg, not a copied literal.
func TestSagaLineIsDerived(t *testing.T) {
	orig := append([]byte(nil), Source()...)
	base := swiftFor(t, orig)
	if !strings.Contains(base, "sagaLine      = Pair(light: 0xC9C8C1, dark: 0x323331)") {
		t.Fatal("default sagaLine changed")
	}
	got := swiftFor(t, edited(t, orig, `"--line": "rgba(16,17,16,.14)"`, `"--line": "rgba(16,17,16,.50)"`))
	if got == base || strings.Contains(got, "light: 0xC9C8C1, dark: 0x323331)   // Saga: row") {
		t.Error("changing --line did not change sagaLine")
	}
}
