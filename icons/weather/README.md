# Weather icons (776 look)

10 line icons, 24x24, `stroke="currentColor"` so they take the text colour and work in light and dark.
Files: clear-day, clear-night, partly-cloudy, cloudy, drizzle, rain, thunder, fog, wind, snow.
Map from weather.gov `shortForecast` (lower-cased, first match wins): thunder -> thunder; snow -> snow;
drizzle -> drizzle; rain|showers -> rain; fog|haze|smoke -> fog; wind|breezy -> wind; partly|mostly sunny -> partly-cloudy;
cloudy|overcast -> cloudy; sunny|clear -> clear-day (clear-night when isDaytime is false).
Preview: preview.html.
