# The 776 style

This is the short guide to how everything here looks. Read it once and your diagrams, charts and post images will match without effort.

The idea is simple: everything should look like it came from one place. So the look lives in one file, [`theme/776.json`](../theme/776.json), and every tool reads it. To change a colour or a font, change it there. Run `node theme/check.mjs` to catch any tool that hardcodes a colour by mistake. To make your own look, copy that file and change the values.

## Colour

| Name | Value | Use |
|---|---|---|
| Ink | `#101110` | Background |
| Panel | `#1a1a19` | Boxes and cards |
| Paper | `#e7e6de` | Text, and the background in light mode |
| Muted | `#a6a69e` | Secondary text and supporting lines |
| Purple | `#776bce` | The one thing to look at first |
| Lavender | `#aca4e1` | Small labels and points on a purple path |

Light mode, for docs: paper `#e7e6de` behind, boxes `#f4f3ee`, text ink, lines `#6f6e68`, small purple text `#3c3776`. Red `#b5544f` means a path that fails, and nothing else.

Purple is an accent. Give it to one path or two or three boxes in a picture. If everything is purple, nothing stands out.

## Type

**Switzer**, everywhere. It is a free font, but we cannot ship it. Download it from [fontshare.com](https://www.fontshare.com/fonts/switzer), put the files in `theme/fonts/` and run `./install.sh fonts`. That also installs them on your Mac, so Keynote and Figma match too. Without the files, tools fall back to your system sans-serif.

- Headlines: Regular, tracking `-.05em`. A final full stop turns purple.
- Labels: Medium, small uppercase, tracking `.2em`.
- Body: Regular. Panel titles and legends are Medium. The bold first line of a diagram box is Semibold.
- Sizes: a headline is about 3 times body size, and a label about ¾ of it. Keep margins near 4% of the width.

## Shape

Thin lines, no shadows, no gradients, plenty of empty space. The 776 mark sits bottom right on posts. A bare diagram does not need it.

Diagrams are soft: 6px corners, 1px borders only a little lighter than the box, 14px regular type, 1px muted lines. Purple goes on the border and the text of an `accent` box, never its fill. Frames and posts keep square corners.

## Pictures

Keep them simple. A few lines say more than a detailed drawing, and they age better.

- **Default to doodles.** `visuals-image "A person at a whiteboard"` makes one. Add `--style sketch` or `--style line` for the others. `line` is purple all over, so keep it small.
- **No real people.** Do not ask an image model to draw a teammate, a founder or anyone else real. Use a simple generic figure instead. Models get likenesses wrong: they draw a stranger who shares a few features, and that reflects badly on us.
- **No text inside pictures.** Models garble letters. Words go in the frame.

## Diagrams

Use D2 and the `class` names, so the eye lands in the right place. Only `accent` adds purple:

| Class | Use |
|---|---|
| `accent` | The main path, and the 1-3 boxes that matter |
| `dim` | Supporting boxes |
| `dash` | Lookups, responses, anything secondary |
| `bad` | A path that fails |
| `zone` | A top-level panel |

Dark is for posts and slides. Light is for docs: add `--theme light`.

### Sankey

Use a Sankey when the point is how an amount splits and merges: dollars from LPs through a fund to sectors, or an email funnel from sent to meeting. Band width is the amount. Do not use it for steps with no amounts (use a flowchart) or for two or three numbers (use a bar chart).

Write `<name>.sankey`, one flow per line, then `diagram <name>.sankey --theme light --png --check -o <name>`:

```
title: Where a fund's dollars go
accent: Seed
prefix: $
suffix: M
Fund,Seed,45
Seed,Consumer,20
```

Bands are grey. `accent: <node>` turns the flows into and out of that one node purple. Use at most one. `prefix` and `suffix` wrap every value. Quote a name that holds a comma. Example: `docs/styles/sankey.sankey`. Keep to about 4 columns and 6 nodes a column, and use round numbers you can source.

### 2x2 (quadrant)

Use a 2x2 to rank items on two scales, such as effort against impact. The corners name the choice ("Do first", "Skip"). Do not use it for more than about 12 items, or when the two scales are not independent.

Write `<name>.quad`, then `diagram <name>.quad --theme light --png --check -o <name>`:

```
title: Effort vs impact
x: Low effort -> High effort
y: Low impact -> High impact
q1: Big bets
accent: Saved searches
Saved searches, 2, 9
```

`q1` to `q4` name the corners, counter-clockwise from top right. Each item is `name, x, y` with x and y from 0 to 10. Quote a name that holds a comma. `accent: <item>` makes one dot and its label purple; use at most one. Labels that would touch are nudged apart with a short leader line. Example: `docs/styles/quadrant.quad`.

### Waterfall

Use a waterfall to show how a starting number becomes an ending number through steps: cash at start, burn, a raise, cash at end. Do not use it for parts of a whole (use a bar chart) or steps with no amounts.

Write `<name>.waterfall`, then `diagram <name>.waterfall --theme light --png --check -o <name>`:

```
title: Cash, start of year to end
prefix: $
suffix: M
Cash at start, 120
Payroll, -70
Seed raise, +60
= Cash at end
```

The first line is the start total and takes no sign. Every other line is a step and needs a sign: `+` draws purple, `-` draws grey. A line that starts with `=` draws a subtotal or end bar from the running sum, so the end number is never typed by hand. Totals are ink. Quote a label that holds a comma. Example: `docs/styles/waterfall.waterfall`.

### Calendar heatmap

Use a calendar heatmap for one number per day over a span of up to a year: commits, sends, meetings. It shows rhythm, gaps and streaks. Do not use it for fewer than about 4 weeks or for data that is not daily.

Write `<name>.heatmap`, then `diagram <name>.heatmap --theme light --png --check -o <name>`:

```
title: Commits per day, Q1
unit: commits
note: Source: made-up numbers
2026-01-05, 12
2026-01-06, 7
```

Weeks run across, Monday to Sunday down, from the first date to the last. A day with no line is an empty (hollow) cell, not a zero; a `0` line is a filled lightest cell. The five steps run from paper to purple, scaled to the peak day. `unit` names the value in the legend and in tooltips; `note` is an optional footer. The span is at most 366 days. Example: `docs/styles/heatmap.heatmap`.

### Architecture map (icon cards)

Use it for a system explainer a newcomer reads: each part gets a card with a tab (`1. UI`), a big icon, a bold name and one caption line, and arrows turn at right angles in the gaps. It reads better than D2 when every box needs an icon. Place cards on a grid (`@col,row`); `accent` cards and edges are the one path to follow.

Write `<name>.arch`, then `diagram <name>.arch --theme light --png --check -o <name>` (run from the folder the icon paths are relative to):

```
title: How a web app works
node ui @1,1 accent: 1. UI | The app or website | What people click and type into | icons/ui.png
node api @2,1 accent: 2. API | The traffic director | Takes each request | icons/api.png
edge ui -> api accent: Clicks // and forms
edge api <-> db dash: Reads // and writes
```

Icons: draw a set in one call each with the same style line (`image-gen-go "<subject>. Single flat line icon, thin purple #776bce strokes, lavender fills, plain #f4f3ee background, no text" -m gpt-image-2.5-flare -q medium`), then trim the background (`magick x.png -fuzz 6% -trim -transparent '#f4f3ee'`). Example with icons: `docs/styles/web-app.arch`. Several arrows turning in one gap get their own lanes, ordered to cross least.

#### Flowchart of steps (`size: flow`)

For "how does this change behave": short action boxes ("Check the recipient's PIN") and the RULE on each arrow ("The PIN expires 30 minutes after arrival"). The arrows carry the meaning, so write them as conditions, not verbs. Add `size: flow` and `start: <first id>` to a `.arch` file; a node line without `|` is just the step's name. Put the before line in `subtitle:`. Example: `docs/styles/flow-steps.arch`.
