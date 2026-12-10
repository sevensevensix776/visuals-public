# What we took from archify

[archify](https://github.com/tt-a1i/archify) (MIT, v3.0.1, read at `73aaa06` on 2026-10-05) is
an agent skill: the model writes typed JSON, a Node CLI renders an interactive HTML diagram
and gates it. It is a different pipeline from ours (we render Mermaid/D2, it owns every
coordinate), so most of its code does not transfer. Its **checks** and its **prompt contract**
do.

## Taken (in this repo now)

| What | Where | Notes |
|---|---|---|
| Segment/rect geometry, canvas overflow, NaN guard | `vendor/archify-geometry.mjs` | Verbatim bodies, MIT notice kept. Wrap, don't edit, so a re-sync stays a copy. |
| 6 layout checks | `checks.mjs` → `layoutChecks()` | `edge-through-node`, `label-on-edge`, `off-canvas`, `tiny-text`, `non-finite`, `edge-crossing` (warn). |
| Red self-tests for each | `test-checks.mjs` | 15 cases. One found a real bug in the port (below). |
| Dual-theme single SVG | `dual.mjs`, `test-dual.mjs` | Pixel-diffed against the per-theme files, 7 embed modes. |
| Repair contract | `README.md` → The AI loop, step 5 | Compare by code + subject; two focused repairs, then report. |

**The one non-verbatim choice.** Crossings use the inclusive `segmentsIntersect`, not archify's
strict `properSegmentIntersection`. archify has exact polylines. We **sample** bezier curves, so
a sample vertex can land exactly on the other line, and the strict test rejects that. The
self-test for a clean `+` crossing read 0 crossings until this changed.

**Our part is the extraction.** archify parses its own markup. We read the live DOM
(`measure()` step 7): mermaid edges are `g.edgePaths > path#<uid>-L_<from>_<to>_<n>` with
labels at `g.edgeLabel [data-id]`; d2 edges are `path.connection` inside a `<g>` whose class is
base64 of `(a -> b)[0]`. Each edge's ends are matched to nodes by distance (12px), not by id,
so one rule works for both engines.

## Skipped, and why

| archify piece | Why not |
|---|---|
| Edge router (`routing.mjs`, `route-quality.mjs`, ~1,600 LOC) | Mermaid and D2 route for us. Only useful if we owned coordinates. |
| JSON IR + schemas | Mermaid/D2 text is our IR. A second IR is a second source of truth. |
| CDP-over-pipe Chrome launcher (~250 LOC) | We already have Playwright. Worth it only to drop that dependency. |
| Viewer page chrome (13.7K-line template) | Bound to its own DOM ids and i18n. The *ideas* are below. |
| Corridor / border-run / route-rhythm checks | Built for orthogonal routes. Our curves would false-positive. |

## Next candidates (not built)

Ranked by value for the blog. Each starts from one shared step: **stamp `data-node-id` and
`data-edge-from` / `data-edge-to` on the SVG** in `render.mjs` (the extraction above already
knows both).

1. ~~**One SVG, both themes.**~~ **Built 2026-10-05** as `dual.mjs` + `test-dual.mjs`.
   archify writes CSS variables from the start (`serializeSvg`, `assets/template.html:5976-6173`).
   Mermaid and d2 bake literal colors, so we diff the two renders instead. Traps: mermaid's
   render id was random (now a hash of the source); d2's ids hash the theme; mermaid names
   colored arrowhead markers after their hex. All three are handled by an id map.
2. **Focus / reach / route on inline SVG.** `#focus=id&reach=downstream` and `#route=a~b` are a
   BFS over those data attributes plus about 30 lines of dim CSS (`template.html:7547-7600`,
   `:12008-12076`, CSS `:4327-4360`). About 200 lines of plain JS, which suits the
   hand-authored hero diagrams in `HAND_AUTHORED_DIAGRAMS.md`.
3. **Before/after delta.** Match two renders by node id; colour added, removed and changed;
   ghost the removed (`delta/architecture-delta.mjs`). Good for "how the system changed"
   posts.

## Prompt patterns worth reusing in any skill

From `archify/SKILL.md` and `references/*.md`:

- Write the complete output, then run the one validating command. Do not run help or doctor
  first, make temp drafts, or plan coordinates in prose.
- Examples teach shape, not facts. Read the schema before you use a field. Never invent one.
- Every fact about real code cites `path:line` at a pinned commit, and a citation proves only
  what is visible at that line. Write unknowns down beside the claim.
- Read a reference file only when its stated trigger fires. SKILL.md stays a router, and a
  test caps it at 160 lines.
- Report each status separately. Never claim a visual review you did not do.
