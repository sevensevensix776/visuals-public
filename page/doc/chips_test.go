package doc

import (
	"strings"
	"testing"
)

func TestTableChip(t *testing.T) {
	out, _ := mdBody("| Job | State |\n|---|---|\n| a | {Done} |\n| b | {Held} |\n| c | {Nope} |\n| d | {Failed} |\n")
	for _, w := range []string{`<span class="chip-s ok">Done</span>`, `<span class="chip-s warn">Held</span>`, `<span class="chip-s bad">Failed</span>`, `<td>{Nope}</td>`} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in %s", w, out)
		}
	}
	if strings.Count(out, ".chip-s.ok{") != 1 {
		t.Errorf("chip style should appear once")
	}
}

func TestTracker(t *testing.T) {
	out, _ := mdBody(":::tracker Open items\nPi gate | Held | Alex picks the model | Alex Doe\nJob a | Done | - | AA\nJob b | Held | wait | neon\n:::\n")
	for _, w := range []string{`<h3>Open items</h3>`, `<b>2</b><span>Held</span>`, `<b>1</b><span>Done</span>`, `<span class="own" title="Alex Doe">AD</span>`, `chip-s warn`} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in %s", w, out)
		}
	}
	bad, _ := mdBody(":::tracker\nx | Flying | y | z\n:::\n")
	if !strings.Contains(bad, "not one of") {
		t.Errorf("unknown state should fail visibly: %s", bad)
	}
}
