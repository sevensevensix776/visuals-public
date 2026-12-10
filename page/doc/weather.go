package doc

import (
	"html/template"
	"strings"
)

// weatherIcon returns one embedded weather icon (assets/weather/<name>.svg) as inline SVG. Icons use
// stroke=currentColor, so they take the text colour of the cell that holds them.
func weatherIcon(name string) (template.HTML, bool) {
	if name == "" || strings.ContainsAny(name, "/.\\") {
		return "", false
	}
	b, err := assets.ReadFile("assets/weather/" + name + ".svg")
	if err != nil {
		return "", false
	}
	return template.HTML(strings.Replace(strings.TrimSpace(string(b)), "<svg ", `<svg class="wx" aria-hidden="true" `, 1)), true
}

func iconHTML(name string) template.HTML {
	h, _ := weatherIcon(name)
	return h
}

// WeatherIconSVG is the embedded icon for other renderers (the printed sheet): inline SVG, stroke=currentColor,
// no size attributes (the caller sizes it in CSS). ok is false for an unknown name.
func WeatherIconSVG(name string) (template.HTML, bool) { return weatherIcon(name) }
