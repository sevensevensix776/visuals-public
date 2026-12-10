# diagram-gen

Turn Mermaid **or D2** into **beautiful, on-brand diagrams** for blogs, docs and PRDs, in light
**and** dark, plus a high-res PNG. The brand is a **swappable theme pack**
(`--pack`): `776nyc` (the team default, values in `theme/776.json`), `cerebro` (a cool gray and purple Console look), `ledger` (navy, cream and gold), `marquee` (black, signal red, condensed type) or `plum` (plum night, orange, amber). Adding a brand is one file — see [`themes/README.md`](themes/README.md).

**Posting to X or LinkedIn? This tool draws the diagram; it does not make the post image.**
Render with `--pack 776nyc --theme dark`, then frame the SVG with `infographic` (`figure` field):
headline, footer, 776 mark and the X size come from there.
Worked example: `infographic/examples/ai-loop/`.

**Why mermaid first:** it's the most *AI-authorable* diagram syntax — biggest training
corpus, emitted natively by Claude, and its parser means a bad diagram fails loudly so the
model can self-heal. Author in mermaid while iterating.

**Why D2 too** (added 2026-07-20): same text-authorable ergonomics, a far better layout
engine, cleaner output. It's the **graduation path** — switch engines when a diagram stops
being a scratch sketch and becomes a published asset. Same CLI, same outputs, no re-theming.

> Rule of thumb: **author in mermaid, ship in D2.** Reach past both (hand-authored SVG /
> HTML+CSS) only when you need pixel control an auto-layout engine will always fight you on.

**Engine:** the mermaid browser lib driven by **Playwright** — it uses your **system Chrome**
if present, otherwise the Chromium `npm install` pulls in. No puppeteer. D2 shells out to `d2`.

## Setup (once)

Run `./install.sh` from the repo root.

**For the 776 look, use D2.** Mermaid renders, but it has no `accent`, `dim` or `dash` classes, so it looks weaker and does not match.

## Use

```bash
# a file -> output/pipeline.light.svg + output/pipeline.dark.svg + output/pipeline.png
node render.mjs examples/pipeline.mmd --png

# straight into your site's assets, both themes
cat myflow.mmd | node render.mjs --out ./assets/architecture

# quick inline
node render.mjs -e "flowchart LR; PR --> CI --> Deploy"

# the Cerebro Console look, both themes + PNG
node render.mjs myflow.mmd --pack cerebro --png

# for a share image: dark 776NYC SVG, then frame it with infographic
node render.mjs loop.d2 --pack 776nyc --theme dark --check -o ./loop
```

| Flag | Default | Meaning |
|---|---|---|
| `-o, --out <name\|path>` | `output/<inputname>` | output basename or path |
| `--pack <name>` | `776nyc` | theme pack (brand): `776nyc` \| `cerebro` \| `ledger` \| `receipt` (warm paper and orange) \| `marquee` \| `plum` |
| `--list-packs` | — | list installed theme packs and exit |
| `--engine mermaid\|d2\|sankey\|quad\|waterfall\|heatmap` | from file extension | which renderer (`.d2` ⇒ d2, `.sankey` ⇒ sankey, else mermaid). Sankey is `sankey.mjs` on d3-sankey, themed from the pack; the 2x2 is `quad.mjs`, the waterfall `waterfall.mjs`, the calendar `heatmap.mjs`; `native.mjs` lists them. Formats in `docs/STYLE.md` |
| `--theme light\|dark\|both` | `both` | which theme(s) to emit |
| `--png` | off | also emit a high-res PNG (solid bg, for X) |
| `--check` | off | **visual gate** — assert on the rendered output, exit non-zero on failure |
| `--sketch` | off | hand-drawn look (see Theme — it costs you the typography) |
| `--safe` | off | for source taken from a doc (`page md` `:::diagram` passes it): d2 `@` imports, `icon:` and images refused (d2 copies a local `icon:` file into the SVG even with `--bundle=false`), mermaid `securityLevel: strict`, no network in the browser |
| `-w, --width <n>` | `1600` | PNG width |
| `-s, --scale <n>` | `2` | PNG device scale |
| `-e, --inline "<src>"` | — | source inline instead of a file |

## The AI loop

1. Describe a system → Claude writes the mermaid/d2.
2. `render.mjs` themes + renders it.
3. Syntax error? the parse error prints and the command exits non-zero — feed it
   back, fix, re-run. (Same self-heal shape as image-gen's model chain.)
4. `--check` extends that loop past *parse* to *picture* (below).
5. **Repair contract** (from archify): a non-zero exit is never success. Edit only the
   neighbourhood the findings name, rerun the whole command, and compare findings by
   **code + subject**, not by count. After two focused repairs, stop and report the
   concrete gap instead of nudging blind.

## `--check` — the visual gate

A diagram can parse perfectly and still be unreadable. **Real case (2026-07-20):** a
renderer silently stripped every `<br/>`, so `Deterministic rules<br/>sender / subject match`
rendered as `Deterministic rulessender` and got clipped by the node box. Valid syntax,
clean parse, garbage picture — and three rounds of "looks weird" before anyone measured it.

`--check` asserts on the **rendered DOM**, not the source:

| Check | Catches |
|---|---|
| `collapsed-breaks` | source declared N lines, render produced fewer (**the bug above**) |
| `literal-markup` | `<br/>` / `<b>` printed as visible text |
| `label-overflows-shape` | text bigger than the box holding it |
| `clipped-label` | text hard-cut inside a fixed label box |
| `label-spills` | text past its box, but `overflow:visible` so it's readable (warn, not error) |
| `not-portable` | fits on a bare page, breaks when embedded in one with its own fonts |
| `node-overlap` | two nodes covering >12% of each other |
| `zero-size` | a node that rendered to nothing |
| `edge-through-node` | a line running through a box it doesn't connect to — reads as a connection |
| `label-on-edge` | an edge label sitting on *another* edge's line — names the wrong relationship |
| `off-canvas` | text past the SVG's own box — clipped in every `<img>` embed |
| `tiny-text` | text under 6px once the diagram is scaled into a 720px column |
| `non-finite` | `NaN`/`Infinity` in a coordinate — renders as "nothing here" |
| `edge-crossing` | unrelated edges crossing or touching (warn, with the count in the stats line) |

The last six (2026-10-05) are geometry checks ported from
[archify](https://github.com/tt-a1i/archify) — math vendored verbatim in
[`vendor/archify-geometry.mjs`](vendor/archify-geometry.mjs) (MIT); the extraction off
mermaid/d2 DOM is ours. Their first run on `output/` found two real bugs: in `forge`, two
edges cut through `#forge-ai alerts` and `Morning briefing`, and in `ks`, the `SUPERSEDE`
label sits on the long edge down to PRDs. What else was taken, and what was skipped:
[`ARCHIFY_PATTERNS.md`](ARCHIFY_PATTERNS.md).

**`not-portable` and the second host (2026-07-29).** Every engine sizes a label box by
*measuring* its text, then writes that width into the file. The box travels; the font doesn't —
it rides on a `#id{font-family:…}` rule that loses to the host page whenever it's invalid or
absent. The gate used to render on a bare white page, where a diagram measured and displayed in
the *same* font, so it always fit. Inline that file into a real page and every label reflows
into a box baked to the wrong width: `can THEY see it?` renders as `can THEY see i`.

So the gate now measures twice — the bare host, then a deliberately hostile one (Georgia, 22px,
loose leading). A finding that appears only in the second pass is a portability failure.
Two gotchas paid for in that session:

- **Measure the text, not the box.** A block label div is constrained to its `foreignObject`
  width, so its own rect reads as fitting while the glyphs run past the edge. Only a `Range`
  over the contents gives the real ink extent. Measuring the div found *nothing* on a visibly
  truncated label.
- **The hostile host's own `style` attribute broke it.** `font-family:Georgia,"Times New
  Roman",serif` inside a double-quoted `style="…"` truncates at the nested quote, so the
  "hostile" host wasn't hostile and the new check passed everything. Single quotes inside.

`render.mjs` now closes the hole at the source: **`hardenSvg()`** reads the computed font off
every label where it's still correct and stamps it inline, and sets `overflow:visible` on every
`foreignObject` so a future mismatch spills (ugly, readable) instead of truncating (silent,
wrong). It also warns when the requested font never applied at all — an unparseable stack is
dropped silently, which is how the original bug got in:

```
⚠ requested font never applied — labels were measured in Times.
  check the fontFamily value (an unparseable stack is dropped silently).
```

All deterministic — bounding boxes and line-box counts, **no model call** (use the
cheapest tier that can *see* the evidence; here nothing needs a model at all).

```bash
node render.mjs examples/pipeline.mmd --check # exits 1 if the picture is wrong
node test-checks.mjs                          # proves the gate still goes RED
```

`test-checks.mjs` is the important half: it feeds hand-authored broken SVGs (one per
failure mode) plus one healthy diagram and asserts each check fires. **A gate you have only
ever seen pass is not a gate** — run it after touching `checks.mjs` or bumping mermaid/d2.

> Gotcha worth keeping: the node selector is engine-specific. mermaid emits `g.node`, but
> `g.rough-node` under `look: handDrawn`; d2 emits an id-classed `<g>` wrapping `g.shape`.
> The first version matched only `g.node`, found **zero** nodes, and silently no-op'd half
> the gate while still printing ✓. Likewise `scrollWidth`/`clientWidth` are HTML box-model
> properties and are meaningless on d2's SVG `<text>` — they false-positived on 11 healthy
> labels. Both are covered by the self-tests now.

## Visual hierarchy in D2 — the built-in classes

By default d2 sets every label at 16px bold and every line at 2px. A comparison of three panels
then reads as one flat wall, and the eye has no first stop. Every `.d2` render now gets these
classes (`themes/d2-classes.mjs`, appended to the source). They vary size, weight and stroke
together. The names are the hand-authored `d-*` language ([`HAND_AUTHORED_DIAGRAMS.md`](HAND_AUTHORED_DIAGRAMS.md))
without the prefix, so one vocabulary covers both paths.

| Class | Node | Edge | Use for |
|---|---|---|---|
| `accent` | 18px bold, 3px accent stroke | 3px accent | the 1-3 boxes and the one path the eye must find first |
| `dim` | 13px regular, 1px | 1px | supporting actors (Visitor, App), local hops |
| `dash` | 13px italic, dashed | 1px dashed | lookups, responses, secondary paths |
| `bad` | red dashed | red dashed | a path that fails ("scans find nothing") |
| `zone` | container: 24px bold | — | top-level panels (each side of a comparison) |
| `group` | container: 15px regular, 1px | — | inner groupings |

```d2
fw.class: accent
v -> fw: "HTTPS 443" {class: accent}
ssh.class: [dim; dash]          # compose: a faded "not there" box
edge: { shape: rectangle; label: |md **Cloudflare edge**<br/>TLS ends here | }   # head + sub in one box
```

- A markdown label needs an explicit `shape`, or d2 renders it as a bare text block with a
  heading underline. Use `**bold**<br/>plain`, not `## heading`.
- Quote colour tokens (`stroke: "VAR_ACCENT"`). The token becomes `#hex`, and an unquoted `#`
  starts a d2 comment.
- A diagram's own `classes:` merge with these, and a built-in name wins. Pick new names.
- `dash` is 13px, not 12: at 12px a two-panel diagram scaled into a 720px column fails `tiny-text`.
- `--check` gap: an edge can still cross a container TITLE. Read the PNG.


## Theme packs

The renderer is **brand-agnostic**; the look comes from a **theme pack** in
[`themes/`](themes/) selected with `--pack`. A pack owns the font, the node/edge colours
(light + dark), the accent, the card shadow, the corner radius, and the `VAR_*` tokens.

| `--pack` | Look | Site |
|---|---|---|
| `776nyc` *(default)* | The 776 look, from `theme/776.json` | Everything the 776 team makes |
| `ledger` | Navy ink + cream paper + gold | A blog look |
| `receipt` | Warm paper + ink + orange, the original look | none |
| `cerebro` | Console — cool gray + brand purple `#776bce` (light lavender on dark) | A blog look |
| `marquee` | Black + signal red + condensed type (Fjalla One, embedded in D2 output) | studio poster look |
| `plum` | Plum night + orange + amber, flat | A workshop look |

`node render.mjs --list-packs` lists them. **Add a brand = drop a `themes/<name>.mjs`**
(default export of the documented shape) and register it in `themes/index.mjs`. Full
contract + the one font gotcha: [`themes/README.md`](themes/README.md). SVGs render on a
**transparent** background so they sit on the page; the PNG gets a solid themed bg.

### `VAR_*` tokens — one source, both themes

A pack exposes tokens a diagram can reference in `classDef` / `linkStyle`; the renderer
substitutes the right value per theme, so the **same source** is correct in light and dark
(a hardcoded hex would only be right for one). Core keys every pack defines: `VAR_ACCENT`,
`VAR_ACCENT_TINT`, `VAR_ACCENT_INK`, `VAR_MUTED`, `VAR_LINE`, `VAR_INK`, `VAR_SURFACE`,
`VAR_BLOCKED`, `VAR_BLOCKED_TINT`. Additive — a source using no `VAR_` renders as before.

```
classDef primary stroke:VAR_ACCENT,stroke-width:2px,fill:VAR_ACCENT_TINT,color:VAR_ACCENT_INK;
class Start primary
linkStyle 0 stroke:VAR_MUTED,stroke-dasharray:5 4;
```

**Type is clean by default** (changed 2026-07-20). Both engines used to force a hand-drawn
look, which also swaps in a **handwriting typeface that reads as Comic Sans** — fine for a
napkin sketch, wrong for anything you publish. Defaults now:

- mermaid → `look: classic`, type in the system UI stack (SF Pro on macOS)
- d2 → **Source Sans Pro**, d2's built-in humanist sans

Pass `--sketch` to get the old hand-drawn look back on either engine. Note what it costs:
the sketch font is the point of the look, so you can't have the sketch shapes *and* clean
type — pick one per diagram.

Embed in a post (adapts to light/dark). With `--theme both` (the default) you also get
**`<name>.svg`, one file that themes itself** (2026-10-05, idea from archify). It follows
the OS setting in an `<img>`, and inline it obeys a `data-theme="light|dark"` on any
ancestor or on the `<svg>`, so a site toggle works too:

```html
<img src="/assets/architecture.svg" alt="architecture" />
```

`dual.mjs` diffs the light and dark renders, which pair up element for element, and turns
each color that differs into a CSS variable. If anything other than a color differs, it
refuses, prints why, and keeps the two files. `node test-dual.mjs` proves the merged file is
**pixel-identical** to each per-theme file in 7 embed modes, on both engines and both packs.
The per-theme files below are still written, so existing embeds keep working:

```html
<picture>
  <source srcset="/assets/architecture.dark.svg" media="(prefers-color-scheme: dark)" />
  <img src="/assets/architecture.light.svg" alt="architecture" />
</picture>
```
