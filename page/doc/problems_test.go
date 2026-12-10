package doc

import (
	"strings"
	"testing"
)

// The pupil's sheet carries no answer, step or watch note anywhere in the page, not even when the block is broken and
// shows its source; the key carries them.
func TestProblemsKeepAnswersOffTheSheet(t *testing.T) {
	body := "watch: SECRETW\n### 1\nHow many?\n**Answer:** SECRETA\n**Steps:** SECRETS\n"
	render := func(arg, body string) string {
		out, err := Render([]byte("# T\n\n:::problems "+arg+"\n"+body+":::\n"), Options{})
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	for _, arg := range []string{"", "key=false", "sheet"} {
		if out := render(arg, body); strings.Contains(out, "SECRET") || !strings.Contains(out, "How many?") {
			t.Errorf("%q leaks or lost the question", arg)
		}
	}
	for _, bad := range [][2]string{{"key=yes", body}, {"", body + "### 3\nq\n**Answer:** SECRET3\n"}, {"", body + "SECRETtail\n"},
		{"", "### 1\nq <b>x</b>\nanswer: SECRETlow\n"}} {
		out := render(bad[0], bad[1])
		if !strings.Contains(out, "<b>Unknown.</b>") || strings.Contains(out, "SECRET") {
			t.Errorf("%q %q: not refused, or an answer shows", bad[0], bad[1])
		}
	}
	if out := render("key=true", body); !strings.Contains(out, "SECRETA") || !strings.Contains(out, "SECRETS") || !strings.Contains(out, "SECRETW") {
		t.Error("the key lost an answer, a step or the watch note")
	}
}
