#!/usr/bin/env node
/**
 * test-checks.mjs — prove the visual gate actually goes RED.
 *
 * A gate you have only ever seen pass is not a gate. Each case below is a hand-authored
 * SVG that reproduces one real failure mode; the test asserts the matching check fires
 * (and that the healthy case stays green, so we know it isn't just always-red).
 *
 * Run:  node test-checks.mjs
 */
import { chromium } from 'playwright';
import { runVisualChecks } from './checks.mjs';

const svgWrap = (inner, w = 900, h = 400) =>
  `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">${inner}</svg>`;

const node = ({ x, y, w, h, fow, foh, html, cls = 'node' }) => `
  <g class="${cls}">
    <rect x="${x}" y="${y}" width="${w}" height="${h}" fill="#eee" stroke="#333"/>
    <foreignObject x="${x}" y="${y}" width="${fow ?? w}" height="${foh ?? h}">
      <div xmlns="http://www.w3.org/1999/xhtml" style="font:14px sans-serif;">${html}</div>
    </foreignObject>
  </g>`;

const edge = (key, d) =>
  `<g class="edgePaths"><path id="t0-${key}" d="${d}" fill="none" stroke="#333" stroke-width="2"/></g>`;

const edgeLabel = (key, x, y, text) => `
  <g class="edgeLabels"><g class="edgeLabel" transform="translate(${x}, ${y})">
    <g class="label" data-id="${key}">
      <rect width="40" height="20" fill="#fff"/>
      <text x="20" y="14" text-anchor="middle" font-size="12" font-family="Helvetica">${text}</text>
    </g>
  </g></g>`;

const CASES = [
  {
    name: 'healthy diagram stays green',
    expectPass: true,
    source: 'flowchart TD\n  A["`line one\nline two`"]',
    svg: svgWrap(
      node({ x: 20, y: 20, w: 240, h: 70, fow: 200, foh: 50, html: 'line one<br/>line two' }) +
      node({ x: 400, y: 20, w: 200, h: 60, html: 'solo' })
    ),
  },
  {
    name: 'literal <br/> printed as text  (the 2026-07-20 artifact bug)',
    expectCode: 'literal-markup',
    source: 'flowchart TD\n  A[line one<br/>line two]',
    svg: svgWrap(node({ x: 20, y: 20, w: 300, h: 60, html: 'line one&lt;br/&gt;line two' })),
  },
  {
    name: 'declared line breaks collapsed to one line',
    expectCode: 'collapsed-breaks',
    source: 'flowchart TD\n  A["`Deterministic rules\nsender / subject match`"]',
    // renderer fused the two lines — exactly what the artifact host did
    svg: svgWrap(node({ x: 20, y: 20, w: 400, h: 60, html: 'Deterministic rulessender / subject match' })),
  },
  {
    name: 'label overflows the shape holding it',
    expectCode: 'label-overflows-shape',
    source: 'flowchart TD\n  A[wide]',
    svg: svgWrap(node({ x: 20, y: 20, w: 100, h: 40, fow: 420, foh: 40, html: 'a label far wider than its box' })),
  },
  {
    name: 'text hard-clipped inside a fixed label box',
    expectCode: 'clipped-label',
    source: 'flowchart TD\n  A[clip]',
    svg: svgWrap(
      `<g class="node">
         <rect x="20" y="20" width="200" height="40" fill="#eee"/>
         <foreignObject x="20" y="20" width="200" height="40">
           <div xmlns="http://www.w3.org/1999/xhtml"
                style="font:14px sans-serif;width:80px;white-space:nowrap;overflow:hidden;">
             this text is far too long for eighty pixels
           </div>
         </foreignObject>
       </g>`
    ),
  },
  {
    // The 2026-07-29 bug. This SVG is PERFECT on a bare page: the label box was measured in
    // whatever font the host supplies, so it always fits and every earlier check went green.
    // Inline it in a page that sets its own font and the text reflows out of a box that is
    // baked to a fixed width. No `font` declared anywhere = nothing holding the label steady.
    name: 'label survives a bare page but reflows out of its box when embedded',
    expectCode: 'not-portable',
    source: 'flowchart TD\n  A[can THEY see it?]',
    svg: svgWrap(
      `<g class="node">
         <rect x="20" y="20" width="150" height="40" fill="#eee" stroke="#333"/>
         <foreignObject x="20" y="20" width="150" height="40" style="overflow:hidden">
           <div xmlns="http://www.w3.org/1999/xhtml" style="white-space:nowrap">can THEY see it?</div>
         </foreignObject>
       </g>`
    ),
  },
  {
    // Same geometry, but the typography is stamped inline the way hardenSvg() does it.
    // Proves the gate isn't just always-red on narrow boxes.
    name: 'the same label with its font pinned inline stays green',
    expectPass: true,
    source: 'flowchart TD\n  A[can THEY see it?]',
    svg: svgWrap(
      `<g class="node">
         <rect x="20" y="20" width="150" height="40" fill="#eee" stroke="#333"/>
         <foreignObject x="20" y="20" width="150" height="40" style="overflow:visible">
           <div xmlns="http://www.w3.org/1999/xhtml"
                style="white-space:nowrap;font-family:Helvetica,Arial,sans-serif;font-size:13px">can THEY see it?</div>
         </foreignObject>
       </g>`
    ),
  },
  {
    name: 'nodes overlapping enough to be unreadable',
    expectCode: 'node-overlap',
    source: 'flowchart TD\n  A[a] --> B[b]',
    svg: svgWrap(
      node({ x: 40, y: 40, w: 200, h: 80, html: 'node one' }) +
      node({ x: 90, y: 60, w: 200, h: 80, html: 'node two' })
    ),
  },

  // ---- layout checks (ported from archify, 2026-10-05) ----------------------------------
  // Edges use mermaid's real markup: g.edgePaths > path#<uid>-L_<from>_<to>_<n>, labels in
  // g.edgeLabel > g.label[data-id]. So these also prove the extraction selectors, not just the math.
  {
    // Own-edge exclusion: a label sitting on ITS OWN edge is how every engine draws labels.
    // If this goes red, label-on-edge is matching labels to the wrong edge.
    name: 'labelled edges with no crossings stay green',
    expectPass: true,
    source: 'flowchart LR\n  A -->|calls| B',
    svg: svgWrap(
      node({ x: 20, y: 80, w: 100, h: 40, html: 'A' }) +
      node({ x: 480, y: 80, w: 100, h: 40, html: 'B' }) +
      edge('L_A_B_0', 'M120 100 L480 100') +
      edgeLabel('L_A_B_0', 280, 90, 'calls')
    ),
  },
  {
    name: 'edge runs straight through a node it does not connect to',
    expectCode: 'edge-through-node',
    source: 'flowchart LR\n  A --> C',
    svg: svgWrap(
      node({ x: 20, y: 80, w: 100, h: 40, html: 'A' }) +
      node({ x: 300, y: 80, w: 100, h: 40, html: 'B' }) +
      node({ x: 580, y: 80, w: 100, h: 40, html: 'C' }) +
      edge('L_A_C_0', 'M120 100 L580 100')
    ),
  },
  {
    name: "edge label parked on another edge's line",
    expectCode: 'label-on-edge',
    source: 'flowchart LR\n  A -->|calls| B\n  C --> D',
    svg: svgWrap(
      node({ x: 20, y: 80, w: 100, h: 40, html: 'A' }) +
      node({ x: 480, y: 80, w: 100, h: 40, html: 'B' }) +
      node({ x: 250, y: 0, w: 100, h: 40, html: 'C' }) +
      node({ x: 250, y: 300, w: 100, h: 40, html: 'D' }) +
      edge('L_A_B_0', 'M120 100 L480 100') +
      edge('L_C_D_0', 'M300 40 L300 300') +
      edgeLabel('L_A_B_0', 280, 90, 'calls')
    ),
  },
  {
    name: 'unrelated edges cross (warning, not error)',
    expectWarn: 'edge-crossing',
    source: 'flowchart LR\n  A --> B\n  C --> D',
    svg: svgWrap(
      node({ x: 20, y: 80, w: 100, h: 40, html: 'A' }) +
      node({ x: 480, y: 80, w: 100, h: 40, html: 'B' }) +
      node({ x: 250, y: 0, w: 100, h: 40, html: 'C' }) +
      node({ x: 250, y: 300, w: 100, h: 40, html: 'D' }) +
      edge('L_A_B_0', 'M120 100 L480 100') +
      edge('L_C_D_0', 'M300 40 L300 300')
    ),
  },
  {
    // Fine on the page that measured it; cut off in every <img> embed, because the SVG
    // clips at its own box. Valid markup, so nothing upstream notices.
    name: 'label runs off the edge of the canvas',
    expectCode: 'off-canvas',
    source: 'flowchart LR\n  A[a label that runs off the canvas]',
    svg: svgWrap(
      `<g class="node">
         <rect x="700" y="20" width="200" height="40" fill="#eee"/>
         <foreignObject x="700" y="20" width="200" height="40" style="overflow:visible">
           <div xmlns="http://www.w3.org/1999/xhtml"
                style="white-space:nowrap;font:14px Helvetica,Arial,sans-serif;width:200px">a label that runs well off the canvas edge</div>
         </foreignObject>
       </g>`
    ),
  },
  {
    // 14px is fine at full size. A 4000px-wide LR flow shrinks to 18% in a 720px column.
    name: 'text microscopic once a wide diagram is scaled into the column',
    expectCode: 'tiny-text',
    source: 'flowchart LR\n  A[tiny]',
    svg: svgWrap(node({ x: 20, y: 20, w: 200, h: 40, html: 'tiny' }), 4000, 400),
  },
  {
    name: 'NaN coordinate from a layout engine',
    expectCode: 'non-finite',
    source: 'flowchart LR\n  A[a]',
    svg: svgWrap(node({ x: 20, y: 20, w: 200, h: 40, html: 'a' }) + '<rect x="NaN" y="0" width="10" height="10"/>'),
  },
];

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
let failed = 0;

for (const c of CASES) {
  const { findings, stats } = await runVisualChecks(browser, c.svg, { engine: 'mermaid', source: c.source });
  const codes = findings.filter((f) => f.level === 'error').map((f) => f.code);
  const warns = findings.filter((f) => f.level === 'warn').map((f) => f.code);

  let ok;
  if (c.expectPass) ok = codes.length === 0;
  else if (c.expectWarn) ok = warns.includes(c.expectWarn) && codes.length === 0;
  else ok = codes.includes(c.expectCode);

  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${c.name}`);
  if (!ok) {
    console.log(`    expected: ${c.expectPass ? 'no errors' : c.expectWarn ? `warn ${c.expectWarn}, no errors` : c.expectCode}`);
    console.log(`    got:      ${codes.length ? codes.join(', ') : '(none)'}${warns.length ? ` · warns: ${warns.join(', ')}` : ''}`);
    console.log(`    stats:    ${JSON.stringify(stats)}`);
  }
}

await browser.close();

if (failed) {
  console.log(`\n✗ ${failed}/${CASES.length} gate self-tests failed — the gate is not trustworthy.`);
  process.exit(1);
}
console.log(`\n✓ all ${CASES.length} gate self-tests passed — the gate goes red on every failure mode and green on a healthy diagram.`);
