package tokens

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Swift renders Theme+Tokens.swift from the Field palette in house.json.
func Swift() (string, error) {
	top, err := ordered(houseJSON)
	if err != nil {
		return "", err
	}
	sec := map[string]json.RawMessage{}
	for _, e := range top {
		sec[e.key] = e.raw
	}
	h, err := LoadHouse()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// GENERATED from visuals/page/tokens/house.json by `go run ./cmd/tokens` (run in visuals/page). Do not edit by hand.\n")
	b.WriteString("// Theme.swift is the public API (Theme.bg, .ink, .gold, fonts); this file is only the values.\n\n")
	b.WriteString("import SwiftUI\n\n")
	b.WriteString("/// The \"Field\" design tokens, v1. Colours are light/dark pairs that resolve per appearance.\n")
	b.WriteString("enum DesignTokens {\n")
	b.WriteString("    struct Pair: Equatable { let light: UInt32; let dark: UInt32 }\n\n")

	// Colors
	colors, err := ordered(sec["color"])
	if err != nil {
		return "", err
	}
	w := 0
	for _, c := range colors {
		w = max(w, len(c.key))
	}
	b.WriteString("    enum Colors {\n")
	for _, c := range colors {
		var p struct{ Light, Dark, Role string }
		if err := json.Unmarshal(c.raw, &p); err != nil {
			return "", fmt.Errorf("color.%s: %w", c.key, err)
		}
		l, err1 := hex(h.resolve(p.Light, false))
		d, err2 := hex(h.resolve(p.Dark, true))
		if strings.HasPrefix(p.Light, "~") || strings.HasPrefix(p.Dark, "~") {
			l, err1 = h.opaque(p.Light, false)
			d, err2 = h.opaque(p.Dark, true)
		}
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("color.%s: want #RRGGBB", c.key)
		}
		fmt.Fprintf(&b, "        static let %-*s = Pair(light: 0x%s, dark: 0x%s)   // %s\n", w, c.key, l, d, p.Role)
	}
	b.WriteString("    }\n\n")

	group := func(doc, name, typ string, skipKeys ...string) error {
		items, err := ordered(sec[name])
		if err != nil {
			return err
		}
		if doc != "" {
			b.WriteString("    /// " + doc + "\n")
		}
		fmt.Fprintf(&b, "    enum %s {\n", strings.ToUpper(name[:1])+name[1:])
		for _, it := range items {
			if strings.HasPrefix(it.key, "$swift:") {
				var s string
				json.Unmarshal(it.raw, &s)
				b.WriteString("        // " + s + "\n")
				if it.key == "$swift:saga" {
					b.WriteString(h.sagaLayout())
				}
				continue
			}
			if strings.HasPrefix(it.key, "$") || contains(skipKeys, it.key) {
				continue
			}
			fmt.Fprintf(&b, "        static let %s: %s = %s\n", it.key, typ, strings.TrimSpace(string(it.raw)))
		}
		b.WriteString("    }\n\n")
		return nil
	}
	if err := group("Spacing on a 4 pt grid.", "space", "CGFloat"); err != nil {
		return "", err
	}
	if err := group("Corner radii. Nest concentrically: inner = outer - padding.", "radius", "CGFloat"); err != nil {
		return "", err
	}
	if err := group("", "layout", "CGFloat"); err != nil {
		return "", err
	}
	if err := group("Seconds (spring response / damping fraction for the two spring values).", "motion", "Double"); err != nil {
		return "", err
	}
	if err := group("", "glass", "Double", "webBlur", "webSaturate"); err != nil {
		return "", err
	}

	// Type scale
	types, err := ordered(sec["type"])
	if err != nil {
		return "", err
	}
	weights := map[int]string{400: "regular", 500: "medium", 600: "semibold", 700: "bold"}
	b.WriteString("    /// Semantic text styles: the Dynamic Type style each role maps to, and its weight.\n")
	b.WriteString("    enum TypeScale {\n")
	for _, t := range types {
		if strings.HasPrefix(t.key, "$") {
			continue
		}
		var p struct {
			Style  string
			Weight int
			Mono   bool
		}
		if err := json.Unmarshal(t.raw, &p); err != nil {
			return "", err
		}
		wt, ok := weights[p.Weight]
		if !ok {
			return "", fmt.Errorf("type.%s: weight %d has no Swift name", t.key, p.Weight)
		}
		design := ""
		if p.Mono {
			design = ", design: .monospaced"
		}
		fmt.Fprintf(&b, "        static let %s = Font.system(.%s%s).weight(.%s)\n", t.key, p.Style, design, wt)
	}
	b.WriteString("    }\n}\n")
	return b.String(), nil
}

func contains(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

// hex turns "#F6F7FC" into "F6F7FC" (upper case) and rejects anything else.
func hex(s string) (string, error) {
	if len(s) != 7 || s[0] != '#' {
		return "", fmt.Errorf("bad hex %q", s)
	}
	if _, err := strconv.ParseUint(s[1:], 16, 32); err != nil {
		return "", err
	}
	return strings.ToUpper(s[1:]), nil
}

// resolve turns "@--accent" into the house value of that variable (dark falls back to light where the
// dark block does not set it), so a Saga app colour follows the page token instead of copying it.
func (h House) resolve(v string, dark bool) string {
	if !strings.HasPrefix(v, "@") {
		return v
	}
	name := v[1:]
	if dark {
		if x := h.Dark.Get(name); x != "" {
			return x
		}
	}
	return h.Light.Get(name)
}
