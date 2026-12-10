/**
 * Visual hierarchy for D2 (2026-10-09). Appended to every .d2 source, so any diagram can
 * write `x.class: accent` or `a -> b: "…" {class: dash}` with no setup.
 *
 * WHY: by default d2 sets every label 16px bold and every line 2px. Three panels of the
 * same weight read as one flat wall — the eye has no first stop. These classes vary SIZE,
 * WEIGHT and STROKE together, so a reader sees the main path before the detail.
 *
 * The names are the hand-authored `d-*` design language (HAND_AUTHORED_DIAGRAMS.md) minus
 * the prefix, so one vocabulary works in both paths. Each works on a node OR an edge, and
 * they compose: `class: [dim; dash]` is a faded, dashed "not there" box. `zone` and `group`
 * are D2-only (containers have no `d-*` equivalent).
 *
 * Appended (not prepended) so d2 error line numbers still match the author's file. A diagram
 * may define its own `classes: {…}`; d2 merges both maps, and a same-named class here wins —
 * so pick new names for local classes.
 *
 * VAR_* tokens resolve per theme (applyTokens). Keep them QUOTED: a token becomes `#hex`,
 * and an unquoted `#` starts a d2 comment.
 *
 * For a bold title over a regular subtitle in ONE box (the `d-head` / `d-sub` pairing), use a
 * markdown label — it stays a box only with an explicit shape:
 *   edge: { shape: rectangle; label: |md **Cloudflare edge**<br/>TLS ends here | }
 */
// Node globs go three levels deep (`*`, `*.*`, `*.*.*`), not `**`: a `**` glob also walks into
// the `vars: { d2-config … }` block render.mjs appends and fails with "style needs a value".
const SOFT_NODES = ['*', '*.*', '*.*.*'].map((g) => `${g}: {
  !&class: accent
  !&class: bad
  !&class: zone
  !&class: group
  style.stroke-width: 1
  style.stroke: "VAR_BORDER"
  style.border-radius: 6
  style.font-size: 14
  style.bold: false
}`).join('\n');

export const D2_CLASSES = `
classes: {
  # primary: the 1-3 boxes and the one path the eye must land on first.
  # Colour on the border and the text only; the fill stays neutral (soft look).
  accent: {
    style: { font-size: 14; bold: false; stroke-width: 2; stroke: "VAR_ACCENT"; font-color: "VAR_ACCENT_INK"; border-radius: 6 }
  }
  # muted: supporting actors and local hops
  dim: {
    style: { font-size: 13; bold: false; stroke-width: 1 }
  }
  # secondary or absent: lookups, responses, "not exposed"
  dash: {
    style: { font-size: 13; italic: true; stroke-width: 1; stroke-dash: 4 }
  }
  # blocked / dead end
  bad: {
    style: { font-size: 13; stroke-width: 2; stroke-dash: 5; stroke: "VAR_BLOCKED"; font-color: "VAR_BLOCKED"; border-radius: 6 }
  }
  # containers (D2 only): top-level panel, inner grouping
  zone: {
    style: { font-size: 18; bold: false; stroke-width: 1; stroke: "VAR_BORDER"; border-radius: 8 }
  }
  group: {
    style: { font-size: 14; bold: false; stroke-width: 1; stroke: "VAR_BORDER"; stroke-dash: 4; border-radius: 6 }
  }
}

# Soft base (2026-11-09, after alnovis.io's diagrams): thin low-contrast borders, 6px corners,
# 14px regular type, 1px muted lines. Globs beat classes in d2, so each one skips the classes
# that set their own stroke. A glob also beats an inline style on the same field; no .d2 under
# ~/code set one on 2026-11-09. Use a class instead of an inline stroke or font-size.
${SOFT_NODES}
(** -> **)[*]: {
  !&class: accent
  !&class: bad
  style.stroke-width: 1
  style.stroke: "VAR_LINE"
  style.font-size: 13
  style.font-color: "VAR_MUTED"
}
`;
