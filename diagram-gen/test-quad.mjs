#!/usr/bin/env node
/** test-quad.mjs — the 2x2 gate goes red on each failure mode, green on real renders. Run: node test-quad.mjs */
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
import { runQuadChecks } from './checks.mjs';
import { parseQuad, quadToSvg } from './quad.mjs';
import { loadPack, DEFAULT_PACK } from './themes/index.mjs';

const pack = loadPack(DEFAULT_PACK);
const render = (text) => ['light', 'dark'].map((t) => quadToSvg(parseQuad(text), pack, t));
const wrap = (inner) => `<svg xmlns="http://www.w3.org/2000/svg" width="400" height="300" viewBox="0 0 400 300"><rect class="plot" x="20" y="20" width="360" height="260"/>${inner}</svg>`;
const dot = (x, y) => `<circle class="dot" cx="${x}" cy="${y}" r="6"/>`;
const lb = (x, y, s) => `<g class="lb"><text x="${x}" y="${y}" font-size="14">${s}</text></g>`;

const example = readFileSync(new URL('../docs/styles/quadrant.quad', import.meta.url), 'utf8');
const CASES = [
  { name: 'real render of the example stays green (light and dark)', pass: true, svg: render(example) },
  { name: 'items on the very same point are nudged apart, not stacked', pass: true,
    svg: render('A idea, 5, 5\nB idea, 5, 5\nC idea, 5, 5\nD idea, 5.1, 5\nE idea, 4.9, 5.1') },
  { name: 'a dot outside the plot', code: 'dot-outside', svg: [wrap(dot(400, 100) + lb(100, 100, 'ok'))] },
  { name: 'two item labels printed on top of each other', code: 'label-overlap', svg: [wrap(dot(50, 100) + lb(60, 100, 'Saved') + dot(52, 104) + lb(62, 104, 'Search'))] },
  { name: 'a label running off the canvas', code: 'label-clipped', svg: [wrap(dot(300, 100) + lb(380, 100, 'a long label off the edge'))] },
];

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
let failed = 0;
for (const c of CASES) {
  const codes = [];
  for (const svg of c.svg) codes.push(...(await runQuadChecks(browser, svg)).findings.filter((f) => f.level === 'error').map((f) => f.code));
  const ok = c.pass ? codes.length === 0 : codes.includes(c.code);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${c.name}${ok ? '' : `  (got: ${[...new Set(codes)].join(', ') || 'none'})`}`);
}
for (const [bad, want] of [['A, 11, 3', /line 1.*0 to 10/], ['A, 3', /line 1/], ['# none', /no items/], ['x: Low\nA,1,1', /want "<low label> -> <high label>"/], ['accent: Z\nA,1,1', /not an item/]]) {
  let msg = '';
  try { parseQuad(bad); } catch (e) { msg = e.message; }
  const ok = want.test(msg);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} parse rejects ${JSON.stringify(bad)}`);
}
await browser.close();
if (failed) { console.log(`\n✗ ${failed} quad self-tests failed.`); process.exit(1); }
console.log('\n✓ quad self-tests passed.');
