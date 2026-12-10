package main

import (
	"strings"
	"testing"
)

const deckFeedFixture = `{"decisions":[
 {"id":"a","title":"plain one","tone":"ok","effort":"at_mac","at":"2026-12-08T10:00:00Z"},
 {"id":"b","title":"</script><img src=x onerror=alert(1)>","detail":"d","tone":"ok","effort":"one_tap","at":"2026-12-08T09:00:00Z",
  "ask":{"question":"</script><img src=x onerror=alert(1)>","options":[{"n":1,"label":"Yes & go","recommended":true}]}},
 {"id":"c","title":"urgent","tone":"warn","pill":"DECIDE NOW","effort":"at_mac","at":"2026-12-07T09:00:00Z","ask":{"question":"urgent?","options":[]}}
]}`

func deckFor(t *testing.T) (string, []deckItem) {
	t.Helper()
	items, err := parseDeck([]byte(deckFeedFixture))
	if err != nil {
		t.Fatal(err)
	}
	out, err := deckHTML(items)
	if err != nil {
		t.Fatal(err)
	}
	return out, items
}

// A title with a closing script tag must stay inside the data block.
func TestDeckDataCannotBreakOut(t *testing.T) {
	out, _ := deckFor(t)
	i := strings.Index(out, `id="deck-data">`)
	if i < 0 {
		t.Fatal("no data block")
	}
	block := out[i:]
	block = block[:strings.Index(block, "</script>")]
	if strings.Contains(block, "<img") || strings.Contains(strings.ToLower(block), "</script") {
		t.Fatalf("raw markup in data block: %q", block)
	}
	if strings.Count(out, "</script>") != 2 {
		t.Fatalf("want exactly 2 closing script tags (data + code), got %d", strings.Count(out, "</script>"))
	}
}

// The preview must not be able to send: no network calls, no answer endpoint.
func TestDeckCannotSend(t *testing.T) {
	out, _ := deckFor(t)
	for _, bad := range []string{"fetch(", "XMLHttpRequest", "/domain-sessions/answer", "sendBeacon", "WebSocket"} {
		if strings.Contains(out, bad) {
			t.Errorf("deck contains %q", bad)
		}
	}
}

// Warn first, then one_tap, then newest; empty options fall back to the title.
func TestDeckOrder(t *testing.T) {
	_, items := deckFor(t)
	if got := items[0].ID + items[1].ID + items[2].ID; got != "cba" {
		t.Fatalf("order = %s, want cba", got)
	}
	if items[2].Question != "plain one" || len(items[2].Options) != 0 {
		t.Fatalf("fallback wrong: %+v", items[2])
	}
}

// Review 2026-12-08: a double tap or a held key answered cards the user never saw. The guards must ship in the page.
// Behaviour is checked in a browser by e2e/_review2-probe-fixed.mjs (held 1 = 1 pick, double tap = 1 pick).
func TestDeckGuardsRepeatAndDoubleTap(t *testing.T) {
	out, _ := deckFor(t)
	for _, want := range []string{"e.repeat", "function pick(d,o){if(locked())return;", "function skip(d){if(locked())return;", "Object.create(null)"} {
		if !strings.Contains(out, want) {
			t.Errorf("deck is missing guard %q", want)
		}
	}
}
