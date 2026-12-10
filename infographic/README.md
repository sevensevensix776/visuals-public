# infographic

Makes share images (X, LinkedIn) in the 776NYC style from a small JSON spec.

## Run

```bash
infographic new ~/somewhere/my-post             # copies the example spec
infographic render ~/somewhere/my-post/my-post.json --open
```

The PNG is written next to the spec at 2x (3200x1800 for landscape). `--open` opens it in Chrome.
Example: `examples/doorman-fallacy/`.

## Spec

| Field | Notes |
|---|---|
| `headline` | Required. A final `.` turns purple, as on 776nyc.com ("The Lineup."). |
| `kicker` | Small uppercase label above the headline. |
| `aside` | Short grey text to the right of the headline (above it in portrait). |
| `panels[]` | 0 to 3. Each has `label`, `title`, `items[]` or `text`, `dim` (greys it out: the "after" side), and `image` (a file path) or `prompt`. |
| `footer` | One or two plain sentences. The 776 mark sits at the right (`"mark": false` hides it). |
| `size` | `landscape` 1600x900 (X default), `square` 1350, `portrait` 1080x1350. |
| `figure` | An SVG file (path next to the spec), drawn full width in place of `panels`. Use it for a concept picture (a path, a curve, a map). Use panels OR figure, not both. |
| `legend[]` | Rows above the footer: `label` (bold), `text`, `dim` (grey ring instead of a purple dot), `color` (dot and label in a brand colour), `icon` (an image file, e.g. a real app icon, in place of the dot), `tag` (a small chip such as "New"). |
| `style` | Picture style for prompts: `lowfi` (simple line doodle on paper, purple accents, the default; matches `image-gen/776-lowfi/`), `sketch` (detailed pencil + purple ink), `photo` (B&W documentary), `photo-accent` (B&W + one purple light). |

## Pictures

- A `prompt` is rendered once by `image-gen-go` at medium quality (about $0.01-0.05 each). It is logged to `image-gen/data/spend.jsonl` and cached in `img/<hash>.png` next to the spec, with the full prompt in `<hash>.prompt.txt`. Re-rendering costs nothing until you change the prompt, style or size.
- The tool adds the style text and "no text, no letters, no logos". All words go in the HTML. Image models garble text.
- Photos are greyscaled in the page as well, so a stray colour cast never breaks the look.

## Figures

When the idea is a shape, not a list, draw it. Write a small script that emits an SVG in the 776 colours (purple `#776bce` for the path the eye must follow, lavender `#aca4e1` for its points and labels, grey `#8f8e88` for the comparison, paper `#e7e6de` for start and end), with small tracked uppercase labels. Set `figure` to the SVG and render as usual. The headline, aside, legend, footer and mark stay HTML.

A system diagram (boxes and arrows) comes from `diagram-gen` instead: write D2, render `diagram loop.d2 --theme dark --check -o ./loop`, and set `figure` to `loop.svg`. Example: `examples/ai-loop/`.

Worked example: `examples/ai-meander/` ("It wanders. It still gets there first."). `node path.ts` writes the SVG: one wandering path and one straight path, where each dot is one hour of work. Then `infographic render ai-meander.json --open`. The hour counts in it are illustrative, not data.

## The style (from 776nyc.com and `776nyc-door/public/door.css`)

All colours, Switzer and the picture styles come from `theme/776.json` and `theme/fonts/`. The rules are in `docs/STYLE.md`.
Regular weight, tight tracking.
Small tracked uppercase labels, hairline rules, square corners, square purple bullets, low-fidelity line doodles with small purple accents.

## Copy rules (the part that made v1 fail)

AI-sounding copy gets rejected fast. Before you render, check the words against this list:

- No slogan headline ("The door was never the job."). Say the thing plainly.
- No staccato triplets ("Costs drop. So does the hotel.").
- No strikethrough gimmicks or a highlighted moral at the bottom.
- Lists should be uneven: 5 and 2 items, not 4 and 4. Use specific details ("which ones tipped").
- Contractions and plain words are fine. Credit an idea to its author, but do not make up a quote.

## Checks the tool does

- Warns when content spills past the canvas or out of a panel. Cut words, do not shrink the type.
- Warns when Switzer did not load from `theme/fonts/`.
- Fails if a panel `image` file is missing or `image-gen-go` fails. It never ships an empty picture box.

Still look at the PNG before you post it. The tool cannot judge a bad crop (a cut-off head). Fix that by changing the prompt or moving `background-position` in `infographic.ts`.

## Files

`infographic.ts` (the whole tool, run by Node's type stripping), `assets/776-mark.svg` , `examples/`. The launcher is `bin/infographic`, linked into `~/.local/bin` by `install.sh`.
