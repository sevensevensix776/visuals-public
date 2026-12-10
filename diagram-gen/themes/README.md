# Theme packs

A **theme pack** is everything that makes a rendered diagram look like it belongs to a
particular site — fonts, node/edge colours, the accent, the card shadow, the corner
radius, and the `VAR_*` tokens a diagram can reference. One pack per brand. The renderer
(`../render.mjs`) is theme-agnostic; it loads a pack by name and applies it.

```
node ../render.mjs diagram.mmd --pack cerebro --theme both --png
node ../render.mjs --list-packs
```

## Packs

| `--pack` | Look | Used by |
|---|---|---|
| `ledger` | Navy ink on cream, gold accent | A blog look |
| `receipt` | Warm paper, ink, orange accent | The original look |
| `cerebro` | Console — cool gray + purple `#776bce` | A blog look |
| `776nyc` *(default)* | Ink, paper, purple only on `accent`, Switzer, square, flat. Values in `theme/776.json` | Everything the 776 team makes |

## Writing a pack

Copy `cerebro.mjs` and change the values. A pack is a plain ES module with a default
export of this shape (every field required unless marked optional):

```js
export default {
  name: 'yourbrand',
  label: 'Your Brand — one line',   // shown by --list-packs
  font: '"Helvetica Neue", Arial, sans-serif',  // MUST be renderable at build time,
                                                 // i.e. a system stack, not a web font
                                                 // that isn't installed on the machine.

  // Mermaid themeVariables, per mode. Merged over the engine defaults; `fontFamily`
  // is injected from `font` automatically, so don't repeat it here.
  mermaid: { light: { primaryColor: '…', … }, dark: { … } },

  // The VAR_* tokens a diagram can use in classDef / linkStyle. Same keys, two modes,
  // so ONE source renders correctly light and dark. Additive: a source that uses no
  // VAR_ token is unaffected. Keep at least the core keys below so shared sources port.
  tokens: {
    light: { VAR_ACCENT:'…', VAR_ACCENT_TINT:'…', VAR_ACCENT_INK:'…',
             VAR_MUTED:'…', VAR_LINE:'…', VAR_INK:'…', VAR_SURFACE:'…',
             VAR_BLOCKED:'…', VAR_BLOCKED_TINT:'…' },
    dark:  { … same keys … },
  },

  pageBg: { light: '#…', dark: '#…' },   // solid PNG background per mode
  shadow: { light: 'drop-shadow(…)', dark: 'drop-shadow(…)' }, // card depth
  corner: 6,                              // node corner radius, px
  d2:     { light: 0, dark: 200 },        // d2 theme ids (see `d2 themes`) — approximate
  // optional: exact d2 colour slots per mode, injected as d2-config theme-overrides.
  // N1 text … N7 page; B1 border … B6 node fill; AA*/AB* container fills. See 776nyc.mjs.
  d2Overrides: { light: { N1:'#…', … }, dark: { … } },
};
```

### The one rule that bites

**`font` must be a face the render machine actually has.** The renderer measures each
label's box and freezes that width into the SVG (`hardenSvg` in `render.mjs`). If you
name a web font that isn't installed, the box is measured in the fallback while the file
claims the web font — and the label reflows and clips on any host that *does* have it.
So brand packs use a system stack that resembles the brand face. To ship the real face,
embed it as a base64 `@font-face` data URI (not done yet — a future pack field).
