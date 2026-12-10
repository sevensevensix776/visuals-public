/**
 * checks.mjs — the visual gate for diagram-gen.
 *
 * WHY THIS EXISTS (2026-07-20): render.mjs only ever failed on mermaid *parse* errors.
 * That is blind to the failures that actually reach a reader — a diagram whose syntax is
 * perfect but whose OUTPUT is wrong. Real case: a renderer silently stripped every `<br/>`,
 * so "Deterministic rules<br/>sender / subject match" rendered as "Deterministic rulessender"
 * and was then clipped by the node box. Valid mermaid, correct parse, unreadable picture.
 *
 * So: assert on the RENDERED DOM, not the source. Every check below is deterministic and
 * measurable in the page — no model call (use the cheapest tier that can SEE the
 * evidence; here the evidence is a bounding box, so no model is needed at all).
 */

import {
  collectLabelCanvasOverflow,
  collectNonFiniteAttrs,
  describeLabelCanvasOverflow,
  pointRectDistance,
  segmentRectIntersectionLength,
  segmentsIntersect,
} from './vendor/archify-geometry.mjs';

const SQUASH = (s) => (s || '').replace(/[^a-z0-9]/gi, '').toLowerCase();

/** The blog's content column. A wider diagram is scaled down to this, and so is its text. */
const COLUMN_PX = 720;
/** archify's readability floor (desktop-readability.mjs): projected text under this fails. */
const MIN_TEXT_PX = 6;
/** How far an edge's end may stop short of a node and still count as touching it. */
const ENDPOINT_PX = 12;
const MAX_PER_CODE = 5;

/**
 * Layout checks ported from archify's static gate (scripts/check-render-output.mjs).
 *
 * WHY (2026-10-05): checks 1-6 ask "is each LABEL readable?". None asks "is the LAYOUT
 * honest?" — a line through a box it doesn't connect to reads as a connection, a label
 * parked on someone else's edge names the wrong relationship, and text past the canvas
 * is clipped in every <img> embed while the markup stays perfectly well-formed. archify
 * gates all of these on geometry alone; the math is vendored verbatim in
 * vendor/archify-geometry.mjs. What's ours is the extraction: archify reads its OWN
 * markup, we pull polylines and boxes off the live mermaid/d2 DOM (measure(), step 7).
 *
 * Pure: takes the geometry measure() returned (screen px) plus the SVG string.
 */
export function layoutChecks(geometry, svg = '') {
  const findings = [];
  const counts = {};
  const add = (level, code, msg) => {
    counts[code] = (counts[code] || 0) + 1;
    if (counts[code] <= MAX_PER_CODE) findings.push({ level, code, msg });
  };

  // A. NaN / Infinity / undefined in a numeric attribute — a layout engine that divided by
  //    zero. Browsers render it as "nothing here", so it looks like a missing node, not a bug.
  for (const detail of collectNonFiniteAttrs(svg)) {
    add('error', 'non-finite', `Non-finite number in the SVG: ${detail.slice(0, 90)}`);
  }
  if (!geometry) return { findings, stats: {} };
  const { canvas, nodes, edges, edgeLabels, texts } = geometry;

  // B. Text past the canvas. The SVG clips at its own box, so this ships as cut-off text.
  const viewBox = [canvas.x, canvas.y, canvas.width, canvas.height];
  for (const hit of collectLabelCanvasOverflow({ labels: texts, viewBox, tolerance: 1 })) {
    add('error', 'off-canvas',
      `"${hit.label.text}" runs past the canvas's ${describeLabelCanvasOverflow(hit)} — it is cut off when embedded.`);
  }

  // Which node each edge starts/ends at. Clusters are skipped: an edge ENTERS a subgraph by design.
  const solid = nodes.filter((n) => !n.cluster);
  const endpointOf = (pt) => {
    let best = null;
    let bestDist = ENDPOINT_PX;
    solid.forEach((n, i) => {
      const d = pointRectDistance(pt, n.rect);
      if (d < bestDist) { bestDist = d; best = i; }
    });
    return best;
  };
  const ends = edges.map((e) => [endpointOf(e.points[0]), endpointOf(e.points.at(-1))]);
  const segments = (points) => points.slice(1).map((end, i) => ({ start: points[i], end }));
  const lengthInside = (points, rect) =>
    segments(points).reduce((sum, s) => sum + (segmentRectIntersectionLength(s, rect) || 0), 0);
  const shrink = (r, by) => ({ x: r.x + by, y: r.y + by, width: r.width - 2 * by, height: r.height - 2 * by });

  // C. An edge running through a node it doesn't connect to. 3px inset + 8px of travel so a
  //    curve grazing a corner doesn't count.
  edges.forEach((e, i) => {
    solid.forEach((n, j) => {
      if (ends[i].includes(j)) return;
      const len = lengthInside(e.points, shrink(n.rect, 3));
      if (len > 8) {
        add('error', 'edge-through-node',
          `An edge runs ${Math.round(len)}px through "${n.text}", a node it does not connect to — it reads as a connection.`);
      }
    });
  });

  // D. An edge label sitting on ANOTHER edge's line (its own edge runs under it by design).
  //    Unmatched label → treat the nearest edge as its own rather than skip the label.
  for (const lab of edgeLabels) {
    const centre = [lab.rect.x + lab.rect.width / 2, lab.rect.y + lab.rect.height / 2];
    let own = lab.key ? edges.findIndex((e) => e.key === lab.key) : -1;
    if (own < 0) {
      let best = Infinity;
      edges.forEach((e, i) => {
        const d = Math.min(...e.points.map((p) => Math.hypot(p[0] - centre[0], p[1] - centre[1])));
        if (d < best) { best = d; own = i; }
      });
    }
    edges.forEach((e, i) => {
      if (i === own) return;
      const len = lengthInside(e.points, shrink(lab.rect, 1));
      if (len > 4) {
        add('error', 'label-on-edge',
          `Edge label "${lab.text.slice(0, 32)}" sits on another edge (${Math.round(len)}px of its line hidden) — ` +
          `readers attach the label to the wrong relationship.`);
      }
    });
  }

  // E. Edges that cross without sharing a node. A warning: some topologies can't avoid one,
  //    but a jump in this count after an edit is the signal to re-order the source.
  const bbox = (pts) => pts.reduce((b, [x, y]) => ({
    x1: Math.min(b.x1, x), y1: Math.min(b.y1, y), x2: Math.max(b.x2, x), y2: Math.max(b.y2, y),
  }), { x1: Infinity, y1: Infinity, x2: -Infinity, y2: -Infinity });
  const boxes = edges.map((e) => bbox(e.points));
  let crossings = 0;
  for (let i = 0; i < edges.length; i++) {
    for (let j = i + 1; j < edges.length; j++) {
      const [a, b] = [boxes[i], boxes[j]];
      if (a.x2 < b.x1 || b.x2 < a.x1 || a.y2 < b.y1 || b.y2 < a.y1) continue;
      if (ends[i].some((n) => n !== null && ends[j].includes(n))) continue;
      const si = segments(edges[i].points);
      const sj = segments(edges[j].points);
      // Inclusive test, not archify's properSegmentIntersection: we SAMPLE curves, so a sample
      // vertex can land exactly on the other line, and the strict test rejects that (found by
      // test-checks.mjs: a clean + crossing read as 0). Unrelated edges touching misleads too.
      if (si.some((s) => sj.some((t) => segmentsIntersect(s.start, s.end, t.start, t.end)))) crossings++;
    }
  }
  if (crossings) {
    add('warn', 'edge-crossing',
      `${crossings} pair${crossings > 1 ? 's' : ''} of unrelated edges cross or touch. Re-ordering nodes in the source usually removes them.`);
  }

  // F. Text too small once the diagram is scaled into the column. A wide LR flow is legible
  //    at 2200px and microscopic at 720 — the checks above all measure at full size.
  const fit = canvas.width > 0 ? Math.min(1, COLUMN_PX / canvas.width) : 1;
  let minTextPx = Infinity;
  for (const t of texts) {
    const px = t.fontPx * fit;
    if (!(px > 0)) continue;
    minTextPx = Math.min(minTextPx, px);
    if (px < MIN_TEXT_PX) {
      add('error', 'tiny-text',
        `"${t.text}" renders at ${px.toFixed(1)}px in a ${COLUMN_PX}px column (floor ${MIN_TEXT_PX}px). ` +
        `Split the diagram, or switch LR to TD so it grows down instead of wide.`);
    }
  }

  // Capped like node-overlap, but say how many were hidden — a cap must not read as "only 5".
  for (const [code, n] of Object.entries(counts)) {
    if (n > MAX_PER_CODE) {
      const level = findings.find((f) => f.code === code).level;
      findings.push({ level, code, msg: `…and ${n - MAX_PER_CODE} more ${code} findings.` });
    }
  }
  return {
    findings,
    stats: {
      edges: edges.length,
      edgeLabels: edgeLabels.length,
      crossings,
      minTextPx: Number.isFinite(minTextPx) ? Math.round(minTextPx * 10) / 10 : null,
    },
  };
}

/**
 * Parse the SOURCE for labels that declare more than one line, so we can prove the
 * renderer actually produced them. Handles both encodings:
 *   markdown-string:  ["`line one
 *                       line two`"]
 *   break tag:        [line one<br/>line two]
 * Returns [{ squash, lines }] — squash is the text with all separators removed, which is
 * exactly what a break-stripping renderer collapses it to.
 */
export function expectedMultilineLabels(src) {
  const out = [];
  const push = (parts) => {
    const lines = parts.map((s) => s.trim()).filter(Boolean);
    if (lines.length > 1) out.push({ squash: SQUASH(lines.join('')), lines: lines.length, text: lines.join(' / ') });
  };

  // markdown strings: "`...`" (may span source lines)
  for (const m of src.matchAll(/"`([\s\S]*?)`"/g)) push(m[1].split('\n'));

  // <br>-separated labels inside [] {} () shapes
  for (const m of src.matchAll(/[[{(]([^\]})]*?<br\s*\/?>[^\]})]*?)[\]})]/g)) {
    push(m[1].split(/<br\s*\/?>/i));
  }

  // d2 (and anything using an escaped newline): "line one\nline two"
  for (const m of src.matchAll(/"((?:[^"\\]|\\.)*?\\n(?:[^"\\]|\\.)*?)"/g)) {
    push(m[1].split(/\\n/));
  }
  return out;
}

/**
 * Run the gate against a rendered SVG string. Returns { findings, stats }.
 * findings: [{ level, code, msg }] — any level 'error' should fail the build.
 */
export async function runVisualChecks(browser, svg, { engine = 'mermaid', source = '', portability = true } = {}) {
  const measured = await measure(browser, svg, NEUTRAL_HOST, { engine, source });
  // Layout is a property of the SVG, not the host, so it runs once on the neutral pass —
  // and outside the portability diff below, which only compares host-sensitive findings.
  const layout = layoutChecks(measured.geometry, svg);
  const neutral = {
    findings: [...measured.findings, ...layout.findings],
    stats: { ...measured.stats, ...layout.stats },
  };
  if (!portability) return neutral;

  // Second pass in a HOSTILE host. See HOSTILE_HOST for why this is the check that matters.
  const hostile = await measure(browser, svg, HOSTILE_HOST, { engine, source });
  const already = new Set(neutral.findings.map((f) => f.msg));
  const extra = hostile.findings
    .filter((f) => f.level === 'error' && !already.has(f.msg))
    .map((f) => ({
      level: 'error',
      code: 'not-portable',
      msg: `only when embedded in a page with different typography — ${f.msg}`,
    }));

  return {
    findings: [...neutral.findings, ...extra],
    stats: { ...neutral.stats, portability: extra.length ? 'FAILED' : 'ok' },
  };
}

/** The bare host the gate has always used: browser-default font, nothing inherited. */
const NEUTRAL_HOST = 'margin:0;background:#fff';

/**
 * A host page whose typography is deliberately nothing like the renderer's.
 *
 * WHY (2026-07-29): mermaid sizes each label box by MEASURING its text and then clips the box
 * to that width. The box is baked into the file. The font is NOT — it rides on a `#id{...}`
 * rule that loses to the host page the moment it's invalid or absent. Rendered on the bare
 * white page above, a diagram measures and displays in the SAME font, so it always fit and
 * the gate always went green. Inline that same SVG into a real page and every label reflows
 * into a box that no longer fits: "can THEY see it?" renders as "can THEY see i".
 *
 * A diagram that survives BOTH hosts carries its own typography and is safe to embed.
 */
// SINGLE quotes around the font name on purpose: this string goes into a double-quoted
// style="..." attribute, and a nested double quote truncates the attribute there — which
// silently produced a host that wasn't hostile at all and a check that always passed.
const HOSTILE_HOST =
  "margin:0;background:#fff;font-family:Georgia,'Times New Roman',serif;font-size:22px;line-height:2.1";

async function measure(browser, svg, hostStyle, { engine = 'mermaid', source = '' } = {}) {
  const expected = expectedMultilineLabels(source);
  const page = await browser.newPage();
  try {
    // White ground + generous viewport so nothing wraps for the wrong reason.
    await page.setViewportSize({ width: 2200, height: 1400 });
    await page.setContent(
      `<!doctype html><meta charset="utf-8"><body style="${hostStyle}">${svg}</body>`
    );
    await page.waitForTimeout(120); // let fonts settle before measuring

    return await page.evaluate(({ expected, engine }) => {
      const findings = [];
      const add = (level, code, msg) => findings.push({ level, code, msg });
      const squash = (s) => (s || '').replace(/[^a-z0-9]/gi, '').toLowerCase();
      // getClientRects() returns one rect PER LINE BOX — the cheapest true line count there is.
      const lineCount = (el) => {
        const r = document.createRange();
        r.selectNodeContents(el);
        return r.getClientRects().length || 1;
      };

      const svgEl = document.querySelector('svg');
      if (!svgEl) {
        add('error', 'no-svg', 'No <svg> element was produced.');
        return { findings, stats: {} };
      }

      // ---- 1. Markup leaked into the picture as literal text -------------------
      // The exact 2026-07-20 bug: the renderer prints "<br/>" or drops it and fuses words.
      const all = svgEl.textContent || '';
      const leak = all.match(/<\s*br\s*\/?>|&lt;\s*br|<\s*\/?\s*(b|i|strong|em)\s*>/i);
      if (leak) {
        add('error', 'literal-markup',
          `Markup printed as text: "${leak[0]}". This renderer is not interpreting inline tags — ` +
          `switch the label to a markdown string ("\`line one\\nline two\`").`);
      }

      // ---- 2. Line breaks the source asked for but the render collapsed --------
      // Node groups differ per engine:
      //   mermaid  → g.node, or g.rough-node under look:handDrawn (matching only g.node
      //              silently found ZERO nodes and no-op'd half this gate)
      //   d2       → an id-classed <g> wrapping a <g class="shape"> (no stable class name)
      const nodes = engine === 'd2'
        ? [...svgEl.querySelectorAll('g')].filter(
            (g) => g.querySelector(':scope > g.shape') && g.querySelector('text'))
        : [...svgEl.querySelectorAll('g.node, g.rough-node, g.cluster')]
            .filter((n) => (n.textContent || '').trim());

      // Every text-bearing label container we can measure.
      let labelEls = [...svgEl.querySelectorAll('foreignObject')]
        .map((fo) => fo.firstElementChild || fo)
        .filter(Boolean);
      if (!labelEls.length) labelEls = [...svgEl.querySelectorAll('text')];

      const seen = new Set();
      for (const exp of expected) {
        const hit = labelEls.find((el) => squash(el.textContent) === exp.squash);
        if (!hit) continue; // label may live in an edge or be themed away; absence is not proof
        seen.add(exp.squash);
        const got = lineCount(hit);
        if (got < exp.lines) {
          add('error', 'collapsed-breaks',
            `"${exp.text}" declared ${exp.lines} lines but rendered on ${got}. ` +
            `The renderer dropped the line break.`);
        }
      }

      // ---- 3. Label wider/taller than the shape holding it (clipped text) ------
      let clipped = 0;
      for (const n of nodes) {
        const shape = n.querySelector('g.shape, rect, polygon, ellipse, circle, path');
        const label = n.querySelector('foreignObject') || n.querySelector('text');
        if (!shape || !label) continue;
        const sb = shape.getBoundingClientRect();
        const lb = label.getBoundingClientRect();
        if (!sb.width || !lb.width) continue;
        // 4px tolerance: hand-drawn strokes and antialiasing jitter the box slightly.
        if (lb.width > sb.width + 4 || lb.height > sb.height + 4) {
          clipped++;
          const txt = (n.textContent || '').trim().slice(0, 48);
          add('error', 'label-overflows-shape',
            `Label overflows its shape (text ${Math.round(lb.width)}x${Math.round(lb.height)}px ` +
            `vs shape ${Math.round(sb.width)}x${Math.round(sb.height)}px): "${txt}"`);
        }
      }

      // ---- 4. Inner text scrolling inside a fixed label box (hard clip) --------
      // scrollWidth/clientWidth are HTML box-model properties. On an SVG <text> node
      // (what d2 emits) they are meaningless and fired on all 11 healthy labels — so
      // only run this where there is a real HTML box, i.e. foreignObject content.
      const XHTML = 'http://www.w3.org/1999/xhtml';
      for (const el of labelEls) {
        if (el.namespaceURI !== XHTML) continue;
        if (el.scrollWidth > el.clientWidth + 2 && el.clientWidth > 0) {
          add('error', 'clipped-label',
            `Text is cut off inside its label box: "${(el.textContent || '').trim().slice(0, 48)}"`);
        }
      }

      // ---- 4b. Label wider than the foreignObject that CLIPS it ----------------
      // A <foreignObject> clips its content per spec. Mermaid sizes that box from text it
      // measured in the font it *thought* it was using; if anything swaps the font afterwards
      // (a themeVariables override, a substituted stack) the box stays and the glyphs no
      // longer fit — "can THEY see it?" renders as "can THEY see i".
      // 4a only measures the inner div against ITSELF, so a div wider than its parent
      // reports scrollWidth === clientWidth and the check stays green. Measure the pair.
      for (const fo of svgEl.querySelectorAll('foreignObject')) {
        const inner = fo.firstElementChild;
        if (!inner) continue;
        // Measure the TEXT, not the div. A block div is constrained to the foreignObject's
        // width, so its own rect reads as fitting even while the glyphs run past the edge —
        // which is why measuring the box found nothing on a visibly truncated label. A Range
        // over the contents gives the real ink extent (widest line for a wrapped label).
        const range = document.createRange();
        range.selectNodeContents(inner);
        const fb = fo.getBoundingClientRect(), ib = range.getBoundingClientRect();
        if (!fb.width || !ib.width) continue;
        if (ib.width > fb.width + 2) {
          // overflow:visible means the glyphs SPILL (ugly, still readable). Hidden/auto means
          // they're cut (silent and wrong). Same measurement, very different severity.
          const spills = getComputedStyle(fo).overflow === 'visible';
          add(spills ? 'warn' : 'error', spills ? 'label-spills' : 'clipped-label',
            `Text is ${Math.round(ib.width - fb.width)}px wider than its box ` +
            `(a font changed after the box was measured): "${(inner.textContent || '').trim().slice(0, 48)}"`);
        }
      }

      // ---- 5. Overlapping nodes (unreadable layout) ---------------------------
      const boxes = nodes.map((n) => ({ n, b: n.getBoundingClientRect() })).filter((x) => x.b.width && x.b.height);
      // A subgraph legitimately contains its children, so a cluster vs anything it wraps is
      // 100% overlap BY DESIGN. `g.cluster` is in `nodes` because cluster titles can collapse
      // their own line breaks — it belongs in checks 2-4 but not in this pairwise sweep.
      // Containment-aware rather than dropping clusters outright, so two clusters that
      // genuinely collide (partial intersection) still fire.
      // d2 has no cluster class: each <g> is classed with base64(object id), and a container's
      // children are ids under it ("g" wraps "g.a"). A d2 node with a descendant id is a cluster.
      // Decode the FIRST class token only: a d2 `class: zone` appends "zone" to the attribute,
      // and decoding the whole string threw, so every styled container read as a plain node.
      const d2Id = (el) => { try { return atob(el.classList[0] || ''); } catch { return ''; } };
      const d2Ids = engine === 'd2' ? boxes.map((x) => d2Id(x.n)).filter(Boolean) : [];
      const isCluster = (el) => {
        if (el.classList.contains('cluster')) return true;
        if (engine !== 'd2') return false;
        const id = d2Id(el);
        return !!id && d2Ids.some((o) => o.startsWith(id + '.'));
      };
      const contains = (o, i) =>
        o.left <= i.left + 2 && o.right >= i.right - 2 && o.top <= i.top + 2 && o.bottom >= i.bottom - 2;
      let overlaps = 0;
      for (let i = 0; i < boxes.length; i++) {
        for (let j = i + 1; j < boxes.length; j++) {
          const a = boxes[i].b, b = boxes[j].b;
          if ((isCluster(boxes[i].n) || isCluster(boxes[j].n)) && (contains(a, b) || contains(b, a))) continue;
          const ox = Math.min(a.right, b.right) - Math.max(a.left, b.left);
          const oy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
          if (ox > 2 && oy > 2) {
            const area = ox * oy;
            const smallest = Math.min(a.width * a.height, b.width * b.height);
            // >12% of the smaller node covered = genuinely unreadable, not just a touching edge.
            if (area / smallest > 0.12) {
              overlaps++;
              if (overlaps <= 5) {
                add('error', 'node-overlap',
                  `Nodes overlap by ${Math.round((area / smallest) * 100)}%: ` +
                  `"${(boxes[i].n.textContent || '').trim().slice(0, 28)}" / ` +
                  `"${(boxes[j].n.textContent || '').trim().slice(0, 28)}"`);
              }
            }
          }
        }
      }

      // ---- 6. Empty or zero-size nodes ----------------------------------------
      for (const n of nodes) {
        const b = n.getBoundingClientRect();
        if (!b.width || !b.height) {
          add('warn', 'zero-size', `Node has no rendered size: "${(n.textContent || '').trim().slice(0, 32)}"`);
        }
      }

      // ---- 7. Raw geometry for the layout checks (run in Node, see layoutChecks) ----
      // Everything in SCREEN px via getScreenCTM, so mermaid's and d2's different
      // transform nesting both land in one coordinate space.
      const rectOf = (r) => ({ x: r.left, y: r.top, width: r.width, height: r.height });
      const toScreen = (el, x, y) => {
        const p = new DOMPoint(x, y).matrixTransform(el.getScreenCTM());
        return [p.x, p.y];
      };
      // Edges are cubic beziers in both engines; archify's math wants polylines.
      // Sample every ~6px — fine enough that a crossing can't slip between samples.
      const polyline = (path) => {
        const len = path.getTotalLength();
        if (!(len > 0)) return [];
        const n = Math.max(2, Math.min(200, Math.ceil(len / 6)));
        const pts = [];
        for (let i = 0; i <= n; i++) {
          const p = path.getPointAtLength((len * i) / n);
          pts.push(toScreen(path, p.x, p.y));
        }
        return pts;
      };
      // Edge identity per engine:
      //   mermaid → <path id="<uid>-L_A_B_0"> in g.edgePaths; its label is
      //             g.edgeLabel > g.label[data-id="L_A_B_0"]
      //   d2      → <path class="connection"> inside a <g class="base64('(a -> b)[0]')">;
      //             its label is the <text> sibling in that same <g>
      // innerText keeps the space a <br> stands for; textContent fuses "by<br>a" into "bya".
      const readable = (el) => {
        const html = el.namespaceURI === 'http://www.w3.org/1999/xhtml' ? el : el.querySelector('foreignObject > *');
        return ((html ? html.innerText : el.textContent) || '').replace(/\s+/g, ' ').trim();
      };
      const edges = [];
      const edgeLabels = [];
      if (engine === 'd2') {
        for (const path of svgEl.querySelectorAll('path.connection')) {
          const g = path.parentElement;
          const key = g?.getAttribute('class') || `edge-${edges.length}`;
          edges.push({ key, points: polyline(path) });
          const t = g?.querySelector(':scope > text');
          const b = t?.getBoundingClientRect();
          if (t && b.width && (t.textContent || '').trim()) {
            edgeLabels.push({ key, text: t.textContent.trim(), rect: rectOf(b) });
          }
        }
      } else {
        for (const path of svgEl.querySelectorAll('g.edgePaths > path, path.flowchart-link')) {
          const m = (path.id || '').match(/(L_.+)$/);
          const key = m ? m[1] : `edge-${edges.length}`;
          if (edges.some((e) => e.key === key)) continue;
          edges.push({ key, points: polyline(path) });
        }
        for (const lab of svgEl.querySelectorAll('g.edgeLabel')) {
          const inner = lab.querySelector('[data-id]');
          const b = lab.getBoundingClientRect();
          const text = readable(lab);
          if (!b.width || !b.height || !text) continue; // unlabeled edges carry an empty edgeLabel
          edgeLabels.push({ key: inner?.getAttribute('data-id') || null, text, rect: rectOf(b) });
        }
      }

      // Every piece of visible text: ink box (Range, per the 4b lesson) + projected size.
      const texts = [];
      const textEls = [
        ...[...svgEl.querySelectorAll('foreignObject')].map((fo) => fo.firstElementChild).filter(Boolean),
        ...svgEl.querySelectorAll('text'),
      ];
      for (const el of textEls) {
        const text = readable(el);
        if (!text) continue;
        const range = document.createRange();
        range.selectNodeContents(el);
        const b = range.getBoundingClientRect();
        if (!b.width || !b.height) continue;
        // getScreenCTM().a = screen px per user unit at this element; times the computed
        // font-size gives the size a reader actually sees on this page.
        const owner = el.closest('foreignObject') || el;
        const scale = Math.hypot(owner.getScreenCTM()?.a ?? 1, owner.getScreenCTM()?.b ?? 0);
        const fontPx = parseFloat(getComputedStyle(el).fontSize) * scale;
        texts.push({ text: text.slice(0, 48), rect: rectOf(b), fontPx });
      }

      const geometry = {
        canvas: rectOf(svgEl.getBoundingClientRect()),
        nodes: boxes.map(({ n, b }) => ({
          text: (n.textContent || '').trim().slice(0, 32),
          cluster: isCluster(n),
          rect: rectOf(b),
        })),
        edges: edges.filter((e) => e.points.length >= 2),
        edgeLabels,
        texts,
      };

      return {
        findings,
        geometry,
        stats: {
          nodes: nodes.length,
          labels: labelEls.length,
          multilineExpected: expected.length,
          multilineVerified: seen.size,
          clipped,
          overlaps,
        },
      };
    }, { expected, engine });
  } finally {
    await page.close();
  }
}

/** Pretty-print the gate result. Returns true if the diagram passed. */
export function reportChecks({ findings, stats }, label = '') {
  const errors = findings.filter((f) => f.level === 'error');
  const warns = findings.filter((f) => f.level === 'warn');

  console.log(`\n── visual gate ${label}`.trim());
  console.log(
    `   ${stats.nodes ?? 0} nodes · ${stats.labels ?? 0} labels · ` +
    `${stats.multilineVerified ?? 0}/${stats.multilineExpected ?? 0} multi-line labels verified · ` +
    `${stats.edges ?? 0} edges · ${stats.crossings ?? 0} crossings · min text ${stats.minTextPx ?? '?'}px` +
    (stats.portability ? ` · embed-portability ${stats.portability}` : '')
  );

  for (const f of warns) console.log(`   ⚠ ${f.code}: ${f.msg}`);
  for (const f of errors) console.log(`   ✗ ${f.code}: ${f.msg}`);

  if (errors.length) {
    console.log(`\n✗ visual gate FAILED — ${errors.length} problem${errors.length > 1 ? 's' : ''} in the rendered output.`);
    return false;
  }
  console.log('   ✓ no clipped text, collapsed breaks, overlaps, off-canvas text, or lines through nodes.');
  return true;
}

/**
 * Gate for a rendered sankey (sankey.mjs). The mermaid/d2 checks above read engine DOM we do
 * not have here, so these are the three ways a sankey goes wrong:
 *   empty-band      a flow drew as a hairline or nothing (zero width, NaN path)
 *   label-overlap   two labels print on top of each other
 *   label-clipped   a label runs past the canvas, which every <img> embed cuts off
 * Measured on real text boxes in the browser, with the font the file carries.
 */
export async function runSankeyChecks(browser, svg) {
  const page = await browser.newPage();
  try {
    await page.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0">${svg}</body>`);
    await page.waitForTimeout(80);
    const m = await page.evaluate(() => {
      const root = document.querySelector('svg');
      const vb = root.viewBox.baseVal;
      const box = (el, s) => { const b = el.getBBox(); return { s, x: b.x, y: b.y, w: b.width, h: b.height }; };
      const texts = [...root.querySelectorAll('text')].map((t) => box(t, t.textContent));
      // A node's label is TWO lines (name + value) in a <g class="lb">. Overlap is judged on
      // the whole block, so a value line colliding with the next node's name is caught.
      const blocks = [...root.querySelectorAll('g.lb')].map((g) => box(g, [...g.querySelectorAll('text')].map((t) => t.textContent).join(' ')));
      const bands = [...root.querySelectorAll('path.band')].map((p) => ({
        w: parseFloat(p.getAttribute('stroke-width')),
        len: p.getTotalLength?.() ?? 0,
        t: p.querySelector('title')?.textContent ?? '',
      }));
      const bars = [...root.querySelectorAll('rect.bar')].length;
      return { vb: { w: vb.width, h: vb.height }, texts, blocks: blocks.length ? blocks : texts, bands, bars };
    });
    const findings = [];
    if (!m.bands.length || !m.bars) findings.push({ level: 'error', code: 'empty-band', msg: 'no bands or no nodes drew' });
    for (const b of m.bands) {
      if (!(b.w >= 1) || !(b.len > 1)) findings.push({ level: 'error', code: 'empty-band', msg: `band "${b.t}" is empty (width ${b.w}, length ${Math.round(b.len)})` });
    }
    for (const t of m.texts) {
      if (t.w < 1) findings.push({ level: 'error', code: 'label-clipped', msg: `label "${t.s}" has no width` });
      else if (t.x < -0.5 || t.y < -0.5 || t.x + t.w > m.vb.w + 0.5 || t.y + t.h > m.vb.h + 0.5) {
        findings.push({ level: 'error', code: 'label-clipped', msg: `label "${t.s}" runs past the canvas` });
      }
    }
    // GAP: two label blocks closer than this vertically read as one label even when they do not touch.
    const GAP = 4;
    for (let i = 0; i < m.blocks.length; i++) for (let j = i + 1; j < m.blocks.length; j++) {
      const a = m.blocks[i], b = m.blocks[j];
      const ox = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x);
      const oy = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y);
      if (ox > 1 && oy > -GAP) findings.push({ level: 'error', code: 'label-overlap', msg: `labels "${a.s}" and "${b.s}" overlap or sit under ${GAP}px apart` });
    }
    return { findings, stats: { labels: m.texts.length, bands: m.bands.length, nodes: m.bars } };
  } finally {
    await page.close();
  }
}

/**
 * Gate for a rendered 2x2 (quad.mjs). Measured on real text boxes:
 *   label-overlap   two item labels, or a label and a quadrant/axis name, touch or sit under 4px apart
 *   label-clipped   text runs past the canvas
 *   dot-outside     a dot's centre is outside the plot rectangle (a wrong coordinate reads as a wrong answer)
 */
export async function runQuadChecks(browser, svg) {
  const page = await browser.newPage();
  try {
    await page.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0">${svg}</body>`);
    await page.waitForTimeout(80);
    const m = await page.evaluate(() => {
      const root = document.querySelector('svg');
      const vb = root.viewBox.baseVal;
      const box = (el, s) => { const b = el.getBBox(); return { s, x: b.x, y: b.y, w: b.width, h: b.height }; };
      const plot = root.querySelector('rect.plot');
      return {
        vb: { w: vb.width, h: vb.height },
        plot: plot ? { x: +plot.getAttribute('x'), y: +plot.getAttribute('y'), w: +plot.getAttribute('width'), h: +plot.getAttribute('height') } : null,
        texts: [...root.querySelectorAll('text')].map((t) => box(t, t.textContent)),
        blocks: [...root.querySelectorAll('g.lb, text.qname, text.axis')].map((e) => box(e, e.textContent)),
        dots: [...root.querySelectorAll('circle.dot')].map((d, i) => ({ i, x: +d.getAttribute('cx'), y: +d.getAttribute('cy') })),
      };
    });
    const findings = [];
    if (!m.plot || !m.dots.length) findings.push({ level: 'error', code: 'dot-outside', msg: 'no plot or no dots drew' });
    for (const d of m.dots) {
      if (m.plot && (!(d.x >= m.plot.x && d.x <= m.plot.x + m.plot.w) || !(d.y >= m.plot.y && d.y <= m.plot.y + m.plot.h))) {
        findings.push({ level: 'error', code: 'dot-outside', msg: `dot ${d.i + 1} at (${Math.round(d.x)}, ${Math.round(d.y)}) is outside the plot` });
      }
    }
    for (const t of m.texts) {
      if (t.w < 1 || t.x < -0.5 || t.y < -0.5 || t.x + t.w > m.vb.w + 0.5 || t.y + t.h > m.vb.h + 0.5) {
        findings.push({ level: 'error', code: 'label-clipped', msg: `label "${t.s}" is empty or runs past the canvas` });
      }
    }
    const GAP = 4;
    for (let i = 0; i < m.blocks.length; i++) for (let j = i + 1; j < m.blocks.length; j++) {
      const a = m.blocks[i], b = m.blocks[j];
      const ox = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x);
      const oy = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y);
      if (ox > 1 && oy > -GAP) findings.push({ level: 'error', code: 'label-overlap', msg: `labels "${a.s}" and "${b.s}" overlap or sit under ${GAP}px apart` });
    }
    return { findings, stats: { labels: m.texts.length, dots: m.dots.length } };
  } finally {
    await page.close();
  }
}

/**
 * Shared gate for the waterfall and the calendar heatmap (waterfall.mjs, heatmap.mjs).
 * Measured on real boxes, like the sankey and 2x2 gates:
 *   label-overlap   two labels (`g.lb` or `text.chk`) touch or sit under 4px apart
 *   label-clipped   text is empty or runs past the canvas
 *   empty-shape     a `shapes` element (a bar, a cell) has under 1px of width or height, or none drew
 */
export async function runNativeChecks(browser, svg, { shapes = 'rect.bar' } = {}) {
  const page = await browser.newPage();
  try {
    await page.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0">${svg}</body>`);
    await page.waitForTimeout(80);
    const m = await page.evaluate((shapes) => {
      const root = document.querySelector('svg');
      const vb = root.viewBox.baseVal;
      const box = (el, s) => { const b = el.getBBox(); return { s, x: b.x, y: b.y, w: b.width, h: b.height }; };
      return {
        vb: { w: vb.width, h: vb.height },
        texts: [...root.querySelectorAll('text')].map((t) => box(t, t.textContent)),
        blocks: [...root.querySelectorAll('g.lb, text.chk')].map((e) => box(e, e.textContent.replace(/\s+/g, ' ').trim())),
        shapes: [...root.querySelectorAll(shapes)].map((e, i) => ({ i, ...box(e, '') })),
      };
    }, shapes);
    const findings = [];
    if (!m.shapes.length) findings.push({ level: 'error', code: 'empty-shape', msg: `no ${shapes} drew` });
    for (const s of m.shapes) {
      if (!(s.w >= 1) || !(s.h >= 1)) findings.push({ level: 'error', code: 'empty-shape', msg: `${shapes} ${s.i + 1} is empty (${s.w.toFixed(1)} x ${s.h.toFixed(1)})` });
    }
    for (const t of m.texts) {
      if (t.w < 1 || t.x < -0.5 || t.y < -0.5 || t.x + t.w > m.vb.w + 0.5 || t.y + t.h > m.vb.h + 0.5) {
        findings.push({ level: 'error', code: 'label-clipped', msg: `label "${t.s}" is empty or runs past the canvas` });
      }
    }
    const GAP = 4;
    for (let i = 0; i < m.blocks.length; i++) for (let j = i + 1; j < m.blocks.length; j++) {
      const a = m.blocks[i], b = m.blocks[j];
      const ox = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x);
      const oy = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y);
      if (ox > 1 && oy > -GAP) findings.push({ level: 'error', code: 'label-overlap', msg: `labels "${a.s}" and "${b.s}" overlap or sit under ${GAP}px apart` });
    }
    return { findings, stats: { labels: m.texts.length, shapes: m.shapes.length } };
  } finally {
    await page.close();
  }
}
