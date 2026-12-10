package doc

import (
	"strconv"
	"strings"

	"visuals/page/tokens"
)

// The ASK card (page md and the answer row) takes every size, spacing, radius and tracking from
// tokens/house.json "house.ask": the same keys drive the Cortana app card (tokens/swift.go).
// A template writes $(--ask-question); askCSS fills it. $(next-pull) is the Next row's left pull
// (minus the bar and the padding), so the bar sits in the gutter.
var (
	mdExtCSS  = askCSS(mdExtTemplate)
	answerCSS = askCSS(answerTemplate)
)

func askCSS(tmpl string) string {
	ask := tokens.MustHouse().Ask
	pairs := make([]string, 0, 2*len(ask)+2)
	for _, v := range ask {
		if strings.HasPrefix(v.Name, "$") {
			continue
		}
		pairs = append(pairs, "$("+v.Name+")", v.Value)
	}
	pull := -(px(ask.Get("--ask-next-bar")) + px(ask.Get("--ask-next-pad")))
	pairs = append(pairs, "$(next-pull)", strconv.FormatFloat(pull, 'f', -1, 64)+"px")
	out := strings.NewReplacer(pairs...).Replace(tmpl)
	if i := strings.Index(out, "$("); i >= 0 {
		panic("askCSS: no house.ask value for " + out[i:min(len(out), i+30)])
	}
	return out
}

// px reads "12px" as 12.
func px(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
	if err != nil {
		panic("askCSS: bad px value " + s)
	}
	return f
}
