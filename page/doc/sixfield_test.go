package doc

import (
	"strings"
	"testing"
)

// A new doc's four-label decision is warned about and still passes; all six, or an older doc, say nothing.
func TestSixFieldWarning(t *testing.T) {
	check := func(updated, extra string) (warned string, errs int) {
		md := "---\ntitle: T\nowner: o\nstatus: draft\nupdated: " + updated + "\n---\n\n# T\nOne.\nTwo.\nThree.\n\n> [!ASK]\n> **What happened**\n> - a\n> **Proposal**\n> - b\n> **Risk**\n> - c\n> **Next**\n> - d\n" + extra
		ps := CheckDoc(md)
		for _, p := range ps {
			if strings.Contains(p.Msg, "six-field") {
				warned = p.Msg
			}
		}
		return warned, Errors(ps)
	}
	if w, n := check("2026-11-27", ""); !strings.HasPrefix(w, warnPrefix) || !strings.Contains(w, "**What it is**, **If you say no** (") || n != 0 {
		t.Errorf("new doc: %q, %d errors", w, n)
	}
	if w, n := check("2027-01-05", ""); w == "" || n != 0 {
		t.Errorf("after the warning month it is still only a warning: %q, %d", w, n)
	}
	if w, _ := check("2026-11-27", "> - **What it is:** x\n> - **If you say no:** y\n"); w != "" {
		t.Errorf("all six: %q", w)
	}
	if w, n := check("2026-11-26", ""); w != "" || n != 0 {
		t.Errorf("older doc: %q, %d", w, n)
	}
}
