---
name: infographic
description: Make a share image for X or LinkedIn in the 776NYC style from a small JSON spec. Use when someone asks for a post image, a share image, a graphic, or "a picture of this idea".
argument-hint: [the idea]
---

# Share images

Docs: `$(visuals-root)/infographic/README.md`. Read its Copy rules before you write the words.

1. `infographic new <dir>` starts a spec. Or write `<name>.json` by hand.
2. Pick the body:
   - **Two or three points:** `panels`. A panel `prompt` makes a low-fi doodle (paid, about $0.01, cached).
   - **An idea with a shape** (a path, a curve): write a small script that emits an SVG in the 776 colours. Set `figure` and `legend`. See `examples/ai-meander/`.
   - **A system** (boxes and arrows): `diagram loop.d2 --theme dark --check -o ./loop`, then set `figure` to `loop.svg`. See `examples/visuals-stack/`.
3. `infographic render <name>.json --open`.
4. Look at the PNG before you say it is done. Fix any warning from the tool.

Follow `$(visuals-root)/docs/STYLE.md`. Never draw a real person: use a simple generic figure. Do not invent numbers. If the picture needs a number you do not have, say it is illustrative.
