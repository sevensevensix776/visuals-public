---
name: diagram
description: Draw a flowchart, system map, timeline, org chart, sequence, Sankey (flow with amounts), 2x2, waterfall or calendar heatmap in the 776 style with the diagram CLI (D2, `.arch` for step flowcharts and icon system maps, `.sankey`, `.quad`, `.waterfall` or `.heatmap`). Use when someone asks to diagram, draw or map a flow or a system. For an image to post, frame the result with /infographic.
argument-hint: [what to draw]
---

Rules: `$(visuals-root)/docs/STYLE.md`. Examples to copy: `$(visuals-root)/docs/styles/`.

1. **A flowchart of steps** (how a change or process behaves): write `<name>.arch` with `size: flow`, short action boxes and the RULE on every arrow ("The PIN expires 30 minutes after arrival"), a `subtitle:` with the before/after line and `start: <first id>`. Example: `$(visuals-root)/docs/styles/flow-steps.arch`. **A system map where each part needs an icon**: `<name>.arch` cards (tab, icon, name, caption), example `docs/styles/web-app.arch`. Both: STYLE.md §Architecture map. Otherwise write `<name>.d2`. Use D2, not Mermaid. For a flow with amounts (money, a funnel) write `<name>.sankey` instead: `source,target,value` per line, see `$(visuals-root)/docs/STYLE.md` §Sankey. For items ranked on two scales write `<name>.quad` (`name, x, y` per line, 0 to 10): §2x2. For a start-to-end bridge write `<name>.waterfall` (`label, +/-value`, `= total`): §Waterfall. For one number per day over weeks write `<name>.heatmap` (`YYYY-MM-DD, value`): §Calendar heatmap.
2. `diagram <name>.d2 --theme light --png --check -o <outdir>/<name>` for a doc. Use `--theme dark` for a post or a slide.
3. Non-zero exit means not done. Fix only what the findings name and rerun. After two failed repairs, stop and report.
4. Read the PNG yourself before you show it. A green check does not mean the picture is good.

## Make it read

Without classes every box and line has the same weight. Use them:

- `accent`: the 1-3 boxes and the ONE path the eye must find first. Only this adds purple.
- `dim`: supporting boxes.
- `dash`: lookups, responses. `[dim; dash]`: something absent.
- `bad`: a path that fails.
- `zone`: each top-level panel. `group`: inner containers.
- Title over detail in one box: `x: { shape: rectangle; label: |md **Title**<br/>detail | }`.
- Side by side: `grid-columns: 2`, one `zone` per side.

To post it, render dark, then `infographic render` with `figure` pointing at the SVG. See `$(visuals-root)/infographic/examples/ai-loop/`.
