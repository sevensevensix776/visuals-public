package main

import (
	"fmt"
	"strings"
	"time"
)

// feedHTML draws the dated feed: one h2 per day, then that day's cards. A day's ships (ship-* pages, often
// dozens) fold under one "N ships" line so the day's other pages stay in view. rows must be sorted newest first.
func feedHTML(rows []*idxRow) (string, error) {
	var out []string
	flush := func(ships []string) {
		if len(ships) > 0 {
			out = append(out, fmt.Sprintf(`<details class="ships"><summary>%d ship%s</summary><div class="gal-grid">%s</div></details>`,
				len(ships), map[bool]string{true: "", false: "s"}[len(ships) == 1], strings.Join(ships, "\n")))
		}
	}
	cur := ""
	var ships []string
	for _, r := range rows {
		if r.day != cur {
			if cur != "" {
				out = append(out, "</div>")
				flush(ships)
				ships = nil
			}
			cur = r.day
			d, err := time.Parse("2006-01-02", cur)
			if err != nil {
				return "", fmt.Errorf("bad day %q in %s", cur, r.name)
			}
			out = append(out, fmt.Sprintf(`<h2>%s</h2><div class="gal-grid">`, d.Format("Monday Jan 2")))
		}
		var media string
		switch {
		case r.img != "":
			media = fmt.Sprintf(`<img loading="lazy" src="%s" alt="">`, pyEscape(r.img))
		case r.video != "":
			media = fmt.Sprintf(`<video src="%s" muted preload="metadata"></video>`, pyEscape(r.video))
		default:
			media = `<div class="gblank"></div>`
		}
		card := fmt.Sprintf(`<a class="gcard" href="%s"><div class="gthumb">%s</div>`+
			`<div class="gmeta"><span class="k">%s</span><span class="m">%s</span></div>`+
			`<div class="gt">%s</div></a>`, pyEscape(r.href), media, r.kind, r.mt.Format("15:04"), pyEscape(r.title))
		if strings.HasPrefix(r.name, "ship-") {
			ships = append(ships, card)
		} else {
			out = append(out, card)
		}
	}
	if cur != "" {
		out = append(out, "</div>")
		flush(ships)
	}
	return strings.Join(out, "\n"), nil
}
