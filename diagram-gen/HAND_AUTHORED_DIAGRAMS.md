# Hand-authored diagrams (the elevated look)

Two ways to make a blog diagram now. Pick by what the diagram is for.

| | **Hand-authored inline SVG** (elevated) | **Mermaid via `render.mjs`** (auto) |
|---|---|---|
| Look | fully art-directed — composed lanes, a hatched wall, a ✕, deliberate layout | generic flowchart, auto-laid-out |
| Renders as | **inline `<svg>` in the page** (real page fonts, no `<img>`, no foreignObject) | committed `.light/.dark.svg`, embedded via `<img>`/`<picture>` |
| Themes | automatically, via the blog's CSS tokens | via the theme pack at render time |
| Effort | manual: you place the shapes | you write mermaid, the tool lays it out |
| Use for | the **one or two hero diagrams** that carry a post | routine flows, quick illustrations |

Inline SVG also sidesteps a whole class of bugs: `<img>`-embedded mermaid can render as broken images when a label uses `<foreignObject>` HTML that serializes to invalid XML. Inline SVG has none of that.

## The design language (the `d-*` classes)

Every hand-authored diagram composes the SAME small class set, wired to the blog's tokens so it themes light/dark and uses the page font. **Author with these, never with hardcoded colors:**

| class | what it is | compose with |
|---|---|---|
| `d-card` | a node box (fill surface, gray border) | `d-accent` (primary), `d-dim` (muted), `d-dash` (dashed) |
| `d-edge` | a connector (`fill:none`) | `d-accent` (primary path), `d-dash` (dead-end / secondary) |
| `d-txt` | a label | `d-sub` (secondary text), `d-accent` (accent-ink) |
| `d-mark` | a glyph like ✕ | — |
| `d-wall` | a hatched barrier / blocked region (needs the `dg-hatch` pattern) | — |
| `d-icon` | a small ~16–18px line glyph above a node (phone, lock, server, chat) | `d-accent`, `d-ink` |

**Depth & texture (the elevated look).** Real cards get a soft drop-shadow; `d-card d-accent`
gets a brand-tinted glow; `d-dim` stays flat. This is in each `Figure.astro`, so you get it
for free — author with the classes and the depth follows. For a hatched wall, add the pattern
to the SVG's `<defs>` and give the barrier `class="d-wall"`:

```html
<defs><pattern id="dg-hatch" width="7" height="7" patternTransform="rotate(45)" patternUnits="userSpaceOnUse">
  <rect class="d-hatch-bg" width="7" height="7"/><line class="d-hatch-line" x1="0" y1="0" x2="0" y2="7"/>
</pattern></defs>
```

Arrowheads match their edge color automatically via `context-stroke`. Put this `<defs>` once per SVG:

```html
<defs><marker id="dg-arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7"
  orient="auto-start-reverse"><path d="M0 0 L10 5 L0 10 z" fill="context-stroke"/></marker></defs>
```

Convention that reads at a glance: **primary/working path = `d-accent`** (solid, accent color), **dead-end/blocked = `d-edge d-dash`** ending in a `d-mark` ✕, **neutral = plain `d-card`/`d-edge`**.

## The `Figure` component (per blog)

Each blog has a `Figure` component that (1) frames the SVG in a themed card with a caption, (2) carries the `d-*` CSS mapped to that blog's tokens, (3) adds click-to-zoom. Authoring a diagram is then:

```mdx
import Figure from '../../components/Figure.astro';

<Figure label="accessible description of the whole diagram" caption="the one-line takeaway">
  <svg viewBox="0 0 760 250" xmlns="http://www.w3.org/2000/svg">
    <defs>…dg-arrow marker…</defs>
    <path class="d-edge d-accent" d="…" marker-end="url(#dg-arrow)"/>
    <rect class="d-card d-accent" x=… y=… width=… height=… rx="11"/>
    <text class="d-txt" x=… y=… text-anchor="middle" font-size="15">Label</text>
    …
  </svg>
</Figure>
```

Reference implementations: copy a `Figure.astro` component from your own site, swap its token names for yours, and the design language comes with it. `preview-inline.mjs` ships two token sets (`receipt`, warm paper and orange; `cerebro`, cool gray and purple) to show the idea.

## Seeing it before you ship — `preview-inline.mjs`

You cannot eyeball inline SVG from a terminal. This renders it exactly as it appears on the page (frame + `d-*` classes + tokens) to a PNG:

```bash
cd diagram-gen
# --pack picks the palette (defaults to receipt)
node preview-inline.mjs path/to/diagram.svg --pack cerebro --theme light --out /tmp/d-light.png   # and --theme dark
```

`--pack receipt` (default, warm paper) and **`--pack cerebro`** (Console, purple `#776bce`) both ship. A pack whose `d-sub` uses a different face than `d-txt` (cerebro sets `d-sub` in DM Mono) declares a `subFont`. **Add a pack for a new blog** in the `PACKS` map at the top of `preview-inline.mjs` — copy an existing block, paste your blog's `global.css` `R,G,B` token triplets (+ `font`, and `subFont` if your sub-labels use a second face).

## Adopting this on another blog

For a new blog:

1. Create `Figure.astro` from your own site's component, swapping token names to your `global.css`. Keep the `d-*` class names identical so an SVG authored on any blog is portable.
2. Add your token pack to `preview-inline.mjs` `PACKS` (with `subFont` if needed).
3. Convert hero diagrams: author the SVG with the `d-*` classes, preview both themes (`--pack <yours>`), drop it into the post inside `<Figure>`. Keep mermaid (`render.mjs --pack <yours>`) for routine flows.
