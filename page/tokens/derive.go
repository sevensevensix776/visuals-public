package tokens

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// SagaAsk maps each app-side Layout.saga* constant to its house.ask key. The app card and the page card
// read the same value (px = pt, em = a fraction of the font size). Part picks one word of a two-word
// value ("6px 14px": 1 = top and bottom, 2 = left and right); 0 takes the whole value. Where the phone
// keeps a different value today, house.ask_app holds an explicit offset for the constant (SagaApp).
var SagaAsk = []struct {
	Swift, Key string
	Part       int
}{
	{"sagaKicker", "--ask-kicker", 0},
	{"sagaQuestion", "--ask-question", 0},
	{"sagaRowLabel", "--ask-row-label", 0},
	{"sagaValue", "--ask-value", 0},
	{"sagaButton", "--ask-button", 0},
	{"sagaButtonRadius", "--ask-button-radius", 0},
	{"sagaButtonPadH", "--ask-button-pad", 2},
	{"sagaNextBar", "--ask-next-bar", 0},
	{"sagaNextPad", "--ask-next-pad", 0},
	{"sagaNextRadius", "--ask-next-radius", 0},
	{"sagaTopRule", "--ask-top-rule", 0},
	{"sagaPadTop", "--ask-pad-top", 0},
	{"sagaKickerTracking", "--ask-kicker-tracking", 0},
	{"sagaQuestionTracking", "--ask-question-tracking", 0},
	{"sagaQuestionTop", "--ask-question-top", 0},
	{"sagaRowsTop", "--ask-rows-top", 0},
	{"sagaRowGap", "--ask-row-gap", 0},
	{"sagaRowPad", "--ask-row-pad", 0},
	{"sagaListGap", "--ask-list-gap", 0},
	{"sagaReplyGap", "--ask-reply-gap", 0},
	{"sagaChipTop", "--ask-chip-top", 0},
	{"sagaChipPadV", "--ask-chip-pad", 1},
	{"sagaChipPadH", "--ask-chip-pad", 2},
	{"sagaHint", "--ask-hint", 0},
}

// SagaPageOnly lists the house.ask keys the app card does not read (or reads only in part), each with
// the reason. A test fails for a house.ask key that is neither in SagaAsk nor here.
var SagaPageOnly = map[string]string{
	"--ask-below":           "the page gap under a whole card; the app screen sets its own column spacing",
	"--ask-number-col":      "the page numbers each card in a left column; the app card has no number",
	"--ask-col-gap":         "gap between that number column and the card",
	"--ask-number":          "the number's size (page only)",
	"--ask-number-tracking": "the number's tracking (page only)",
	"--ask-meta-gap":        "page kicker row holds a right-aligned date; the app joins the by-line into the kicker text",
	"--ask-label-col":       "page rows put the label in a left column; the app stacks label over value",
	"--ask-list-indent":     "page bullets are an indented list; the app draws a bullet glyph in an HStack",
	"--ask-reply-top":       "page 'reply' line sits under the rows; the app lists Reply in words inside the Next panel, spaced by --ask-reply-gap",
	"--ask-m-number-col":    "page narrow-screen layout (media query); the app is always the stacked layout",
	"--ask-m-col-gap":       "page narrow-screen layout",
	"--ask-m-number":        "page narrow-screen layout",
	"--ask-m-row-gap":       "page narrow-screen layout",
}

// SagaValue is the Layout.saga* number for one SagaAsk entry in house h: the house.ask number (one word
// of it for a pair) plus the house.ask_app offset, if any.
func (h House) SagaValue(swift, key string, part int) float64 {
	v := h.Ask.Get(key)
	if part > 0 {
		f := strings.Fields(v)
		if len(f) < part {
			panic(fmt.Sprintf("house.ask %s: want %d words, got %q", key, part, v))
		}
		v = f[part-1]
	}
	n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(v, "px"), "em"), 64)
	if v == "" || err != nil {
		panic(fmt.Sprintf("house.ask %s: want a px or em number, got %q", key, v))
	}
	if off := h.AskApp.Get(swift); off != "" {
		d, err := strconv.ParseFloat(strings.TrimSuffix(off, "px"), 64)
		if err != nil {
			panic(fmt.Sprintf("house.ask_app %s: want a px number, got %q", swift, off))
		}
		n += d
	}
	return math.Round(n*1e6) / 1e6
}

// sagaLayout renders the Layout.saga* lines from house.ask and house.ask_app.
func (h House) sagaLayout() string {
	var b strings.Builder
	for _, s := range SagaAsk {
		fmt.Fprintf(&b, "        static let %s: CGFloat = %s\n", s.Swift, strconv.FormatFloat(h.SagaValue(s.Swift, s.Key, s.Part), 'f', -1, 64))
	}
	return b.String()
}

// opaque turns "~--line" into the hex of that house variable drawn over the page --bg of the same mode.
func (h House) opaque(ref string, dark bool) (string, error) {
	if !strings.HasPrefix(ref, "~") {
		return hex(h.resolve(ref, dark))
	}
	fg, err := parseColor(h.resolve("@"+ref[1:], dark))
	if err != nil {
		return "", err
	}
	bg, err := parseColor(h.resolve("@--bg", dark))
	if err != nil {
		return "", err
	}
	var out [3]int
	for i := range out {
		out[i] = int(math.Round(fg[i]*fg[3] + bg[i]*(1-fg[3])))
	}
	return fmt.Sprintf("%02X%02X%02X", out[0], out[1], out[2]), nil
}

// parseColor reads #rgb, #rrggbb or rgba(r,g,b,a) into r, g, b (0-255) and alpha (0-1).
func parseColor(s string) ([4]float64, error) {
	s = strings.TrimSpace(s)
	var c [4]float64
	c[3] = 1
	switch {
	case strings.HasPrefix(s, "#") && (len(s) == 4 || len(s) == 7):
		if len(s) == 4 {
			s = "#" + strings.Repeat(string(s[1]), 2) + strings.Repeat(string(s[2]), 2) + strings.Repeat(string(s[3]), 2)
		}
		for i := 0; i < 3; i++ {
			n, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
			if err != nil {
				return c, err
			}
			c[i] = float64(n)
		}
		return c, nil
	case strings.HasPrefix(s, "rgba(") && strings.HasSuffix(s, ")"):
		parts := strings.Split(s[5:len(s)-1], ",")
		if len(parts) != 4 {
			break
		}
		for i, p := range parts {
			n, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil {
				return c, err
			}
			c[i] = n
		}
		return c, nil
	}
	return c, fmt.Errorf("cannot read colour %q", s)
}
