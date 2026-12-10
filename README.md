# visuals

Describe a picture in plain words. Get a PNG with a consistent look.

visuals draws flowcharts, system maps, charts, doodles, share images for X or LinkedIn, and simple report pages. They all use the same colours, the same font and the same rules. That look lives in one file, [`theme/776.json`](theme/776.json). Change the file and every tool follows.

It runs on your Mac. Nothing posts by itself. You get a file and decide what to do with it.

![Describe the image. Claude builds it.](docs/gallery/one-sentence.png)

## Quick start

You need `node` (22 or newer), `go` and `d2`. On a Mac: `brew install node go d2`.

```bash
# 1. Install. This builds the tools and links them into ~/.local/bin.
./install.sh

# 2. Draw your first diagram. The files land in diagram-gen/output/.
diagram docs/styles/flow-steps.arch

# 3. Make your first share image from a spec.
infographic render infographic/examples/chart/chart.json --open
```

Want a report page too? `page example > spec.json && page render spec.json` writes `spec.html`.

Add `~/.local/bin` to your `PATH` if the installer tells you to.

**Fonts.** The look uses the free font Switzer. Its licence does not let us ship the files, so get them from [fontshare.com/fonts/switzer](https://www.fontshare.com/fonts/switzer), put the four `.ttf` files in `theme/fonts/`, and run `./install.sh fonts`. Without them everything still works. You get your system sans-serif instead, and text widths are estimates. More in [`theme/fonts/README.md`](theme/fonts/README.md).

## API keys and quality levels

Most of visuals is free and needs no key. You add a key only for the level you want.

| Level | What you get | Key | Cost |
|---|---|---|---|
| 0. No key | Diagrams, charts, Sankeys, 2x2s, report pages, share images with text only | none | free |
| 1. AI pictures | Doodles, icons, the pictures inside share images | `OPENAI_API_KEY` | about $0.01 an image at medium quality |
| 2. AI video | Short clips | `OPENAI_API_KEY` (Sora) or `GEMINI_API_KEY` (Veo) | $0.05 to $0.60 a second |

**Set a key** in your shell profile (`~/.zshrc`), never in a file in this repo:

```bash
export OPENAI_API_KEY=sk-...     # level 1 and Sora video
export GEMINI_API_KEY=...        # Veo video only
```

Get them at [platform.openai.com/api-keys](https://platform.openai.com/api-keys) and [aistudio.google.com/apikey](https://aistudio.google.com/apikey).

**Picture fidelity** is how much drawing goes into a picture. Pick it with `--style`, least to most. Same subject, four styles:

![The same desk scene drawn at quick, faces, lowfi and illustration fidelity](docs/gallery/fidelity-ladder.png)

| | Style | What you get | Use it for |
|---|---|---|---|
| <img src="docs/gallery/fidelity-quick.png" width="160"> | `quick` | Thin grey pencil doodle, a few strokes, dot eyes | A fast idea sketch |
| <img src="docs/gallery/fidelity-faces.png" width="160"> | `faces` | Same doodle with friendly faces | People-centred ideas |
| <img src="docs/gallery/fidelity-lowfi.png" width="160"> | `lowfi` (default) | Coloured pencil doodle, mostly outlines, soft purple accents | Most posts and docs |
| <img src="docs/gallery/fidelity-illustration.png" width="160"> | `illustration` | Detailed coloured pencil, shading and depth | A hero image |

Off the ladder: `sketch` (loose pencil, cross-hatching), `line` (one continuous purple line), `photo` and `photo-accent` (black and white documentary look). `visuals-style` lists them all; the prompt text for each lives in `theme/776.json`.

**Picture quality** is a separate dial on level 1. `visuals-image` uses medium, which is right for doodles and post pictures. Pass `--quality low` for quick drafts (cheaper) or `--quality high` for an icon or a hero image (costs more). The default model, `gpt-image-2.5-flare`, costs about a third of `gpt-image-2.6-flare`; pick 2.6 with `--model` only when 2.5 fails you.

**See what you spent:** `image-gen-go spend`. Every paid call is logged on your Mac, and your provider's bill is the final word.

## Use it with an AI assistant

Open Claude Code, Codex or any assistant in a folder and ask in plain words:

- "Make me a share image of this idea: coding with AI wanders, but it still gets there first."
- "Turn these three points into a LinkedIn graphic."
- "Draw how our sign-up flow works."
- "Make a doodle of a person handing a stack of paper to a robot."

The assistant reads [`AGENTS.md`](AGENTS.md), picks the tool, renders the image and opens it. Ask for changes the same way: "shorter headline", "make it square", "drop the second point". In Claude Code you can also call a skill by name: `/infographic`, `/diagram`, `/image-gen`.

To set it up, paste this to your assistant: *"Clone this repo, install anything missing (node, go, d2), run `./install.sh`, and read `AGENTS.md`. Follow it whenever I ask for a diagram, chart or image. Then draw a small test flowchart and show it to me."*

## Pick the tool by what you are making

![Pick the tool by what you are making.](docs/gallery/visuals-stack.png)

| You want | Tool | Costs |
|---|---|---|
| An image to post on X or LinkedIn | `infographic` | Free, unless a panel asks for an AI picture |
| Boxes and arrows, charts, timelines | `diagram` | Free |
| A doodle, icon or illustration | `visuals-image` | About $0.01 to $0.06 each. See [What it costs](#what-it-costs) |
| A report or a document as a web page | `page` | Free. See [`page/README.md`](page/README.md) |

## Examples

Run these from the repo root. Diagram files take `--check`, which fails on clipped text or overlaps.

| What | File | Render |
|---|---|---|
| Step flowchart | `docs/styles/flow-steps.arch` | `diagram docs/styles/flow-steps.arch` |
| System map with icons | `docs/styles/web-app.arch` | `node diagram-gen/render.mjs docs/styles/web-app.arch --check` |
| Flowchart, timeline, tree, sequence (D2) | `docs/styles/flowchart.d2`, `timeline.d2`, `tree.d2`, `sequence.d2` | `diagram docs/styles/flowchart.d2` |
| Sankey (flow with amounts) | `docs/styles/sankey.sankey` | `diagram docs/styles/sankey.sankey` |
| 2x2 quadrant | `docs/styles/quadrant.quad` | `diagram docs/styles/quadrant.quad` |
| Waterfall | `docs/styles/waterfall.waterfall` | `diagram docs/styles/waterfall.waterfall` |
| Calendar heatmap | `docs/styles/heatmap.heatmap` | `diagram docs/styles/heatmap.heatmap` |
| Share image with a drawn 2x2 | `infographic/examples/category-founder/` | `cd infographic/examples/category-founder && node matrix.ts && infographic render category-founder.json` |
| Share image from a spec (chart) | `infographic/examples/chart/` | `cd infographic/examples/chart && infographic render chart.json` |
| Document page | `page/examples/doc-shape.md` | `page md --check page/examples/doc-shape.md`, then `PAGE_NO_DOCKET=1 page md page/examples/doc-shape.md -o out.html` |
| Page from a JSON spec | `page example` prints one | `page example > spec.json && page render spec.json` |

Each share image has its spec next to it in `infographic/examples/`. Copy one and change the words. The AI pictures are saved in the repo too, so re-rendering costs nothing until you change a prompt.

### A drawn idea

![It wanders. It still gets there first.](docs/gallery/ai-meander.png)

A short script draws the path as an SVG, and the spec frames it. The hours in this one are illustrative.

```bash
cd infographic/examples/ai-meander
node path.ts
infographic render ai-meander.json --open
```

### Two panels with AI pictures

![The doorman fallacy](docs/gallery/doorman-fallacy.png)

The whole image comes from a JSON file. This one is cut down to show the shape:

```json
{
  "kicker": "The doorman fallacy",
  "headline": "Swap the doorman for an automatic door and you save a salary.",
  "aside": "You also lose whatever else he was doing.",
  "panels": [
    { "label": "The doorman", "title": "What he did all day",
      "items": ["Knew the regulars", "Got you a cab in the rain"],
      "prompt": "A friendly doorman hailing a cab for a guest." },
    { "label": "The door", "title": "What it does", "dim": true,
      "items": ["Opens", "Closes"],
      "prompt": "An automatic sliding glass door at a building entrance." }
  ],
  "footer": "One or two plain sentences go here."
}
```

The words stay real text, because image models garble letters. A final `.` in the headline turns purple. Sizes are `landscape`, `square` and `portrait`. All the fields are in [`infographic/README.md`](infographic/README.md).

### A diagram in the frame

![Most of the work is the loop.](docs/gallery/ai-loop.png)

Write the boxes and arrows in D2, draw them dark, then frame them.

```d2
you -> ai: ask { class: accent }
ai -> check: { class: accent }
check -> you: not quite { class: dash }
check -> ship: good { class: accent }
```

```bash
diagram ai-loop.d2 --theme dark --check -o ./ai-loop
infographic render ai-loop.json --open
```

For a doc, skip the frame and use light mode: `diagram flow.d2 --theme light --png`.

## Gallery

The styles that ship. Pick by what you are making, and ask for it by name.

### Flowchart

| Light, for docs | Dark, for posts and slides |
|---|---|
| ![Flowchart, light](docs/gallery/flowchart.png) | ![Flowchart, dark](docs/gallery/flowchart-dark.png) |

Ask: "Draw a flowchart of how an intro request moves." Source: [`docs/styles/flowchart.d2`](docs/styles/flowchart.d2).

### System map

| Light | Dark |
|---|---|
| ![System map, light](docs/gallery/system.png) | ![System map, dark](docs/gallery/system-dark.png) |

Ask: "Draw how these tools connect." Source: [`docs/styles/system.d2`](docs/styles/system.d2).

### Timeline and org chart

| Timeline | Org chart |
|---|---|
| ![Timeline](docs/gallery/timeline-dark.png) | ![Org chart](docs/gallery/tree-dark.png) |

Ask: "Draw these milestones as a timeline." or "Draw this team as an org chart." Sources: [`timeline.d2`](docs/styles/timeline.d2), [`tree.d2`](docs/styles/tree.d2). The names and dates in these are placeholders.

### Sequence

![Sequence diagram](docs/gallery/sequence-dark.png)

Ask: "Show the back and forth between these three, as a sequence." Source: [`docs/styles/sequence.d2`](docs/styles/sequence.d2).

### Chart

![33 images cost us 92 cents.](docs/gallery/chart.png)

Ask: "Chart these numbers." Copy [`infographic/examples/chart/`](infographic/examples/chart/), change the numbers at the top of `chart.ts`, and render. Use real numbers, and name where they came from.

### Doodles (the default picture style)

| | | |
|---|---|---|
| ![Reconciliation before and after](docs/gallery/doodle-reconciliation.png) | ![Levels ladder](docs/gallery/doodle-ladder.png) | ![Project planning before and after](docs/gallery/doodle-planning.png) |

```bash
visuals-image "A person climbing a staircase of tools"
```

Images land in `image-gen/output/`.

### Sketch and line

| Sketch | Line |
|---|---|
| ![Sketch](docs/gallery/style-sketch.png) | ![Line](docs/gallery/style-line.png) |
| `visuals-image "..." --style sketch` | `visuals-image "..." --style line` |

Use these for a slide or a one-off. For a post, stay with doodles so a feed looks like one thing. `line` is purple all over, so keep it small.

## What it costs

Diagrams, charts and pages are free. AI pictures cost real money. A log of 35 images came to **$0.94 in total**.

| Setting | Cost each |
|---|---|
| Medium, 1536x1024 (what `visuals-image` uses) | $0.01 to $0.03, usually $0.01 |
| High, 1024x1024 (what plain `image-gen-go` uses) | $0.06 |

These are estimates. The tool multiplies the tokens OpenAI reports by rates borrowed from an older model, so your OpenAI bill is the real number. Run `image-gen-go spend` to see your own total. Each Mac keeps its own log.

## Before you post

- Read the image. The tool checks layout, not whether the words are true.
- Check the numbers. If a number is illustrative, say so or take it out.
- Read the copy rules in [`infographic/README.md`](infographic/README.md). Plain words beat a slogan.
- Leave out anything that is not public.
- Do not draw real people. See [`docs/STYLE.md`](docs/STYLE.md).

## How it is organised

| Folder | What it is |
|---|---|
| `theme/` | The look: colours, fonts, picture styles. Start with `776.json` |
| `diagram-gen/` | D2, Mermaid and the native engines (arch, sankey, quad, waterfall, heatmap) to SVG and PNG, with a check for clipped text |
| `infographic/` | The share-image frame and the example specs |
| `image-gen/` | Image and video generation, with a log of what each call cost |
| `page/` | `page`, a Go tool that turns Markdown or a JSON spec into one self-contained HTML page |
| `docs/` | The style rules ([`STYLE.md`](docs/STYLE.md)), example sources and the gallery images |
| `icons/` | Weather icons for pages |
| `skills/` | The Claude Code skills that `install.sh` links in |
| `hooks/` | A pre-commit hook that runs the tests |

## Tests

```bash
cd diagram-gen && npm install && for t in test-*.mjs; do node $t; done   # diagram engines
node theme/check.mjs                                                       # no hard-coded colours
cd page && go test ./...                                                   # page renderer and golden files
```

## License and notice

The code is MIT licensed. See [`LICENSE`](LICENSE).

Some things are not covered by that licence:

- **Artwork.** The pictures under `docs/gallery/`, `infographic/examples/`, `docs/styles/arch-icons/` and the weather icons are examples. Do not reuse them as your own.
- **The 776 mark and name.** `infographic/assets/776-mark.svg`, `page/doc/assets/776-mark.svg` and the "776" name belong to their owner. Swap them out when you fork.
- **Third-party logos.** None are shipped. If you add a company logo to an example, you need that company's permission.
- **Switzer.** Not included. It is licensed by the Indian Type Foundry under the [ITF Free Font License](https://www.fontshare.com/licenses/itf-ffl). Get it yourself.
- **Fjalla One** (`theme/fonts/FjallaOne-Regular.ttf`) is under the SIL Open Font License. Its licence text is next to it in `FjallaOne-OFL.txt`.
