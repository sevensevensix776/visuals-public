#!/usr/bin/env node
/** test-waterfall.mjs — the waterfall gate goes red on each failure mode; totals come from the running sum. Run: node test-waterfall.mjs */
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
import { runNativeChecks } from './checks.mjs';
import { parseWaterfall, waterfallToSvg } from './waterfall.mjs';
import { loadPack, DEFAULT_PACK } from './themes/index.mjs';

const pack = loadPack(DEFAULT_PACK);
const render = (text) => ['light', 'dark'].map((t) => waterfallToSvg(parseWaterfall(text), pack, t));
const wrap = (inner) => `<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200" viewBox="0 0 400 200">${inner}</svg>`;
const bar = (x, w = 40, h = 80) => `<rect class="bar" x="${x}" y="60" width="${w}" height="${h}"/>`;
const lb = (x, y, s) => `<g class="lb"><text x="${x}" y="${y}" font-size="14">${s}</text></g>`;

const example = readFileSync(new URL('../docs/styles/waterfall.waterfall', import.meta.url), 'utf8');
const CASES = [
  { name: 'real render of the example stays green (light and dark)', pass: true, svg: render(example) },
  { name: 'a long label wraps instead of colliding (ten bars, long names)', pass: true,
    svg: render('Opening balance, 500\n' + Array.from({ length: 8 }, (_, i) => `Quarterly infrastructure item ${i}, ${i % 2 ? '+' : '-'}${20 + i}`).join('\n') + '\n= Closing balance') },
  { name: 'two value labels on top of each other', code: 'label-overlap', svg: [wrap(bar(50) + lb(60, 50, '$120M') + lb(64, 54, '-$70M'))] },
  { name: 'a bar that drew as nothing', code: 'empty-shape', svg: [wrap(bar(50, 40, 0.2) + lb(60, 50, 'ok'))] },
  { name: 'a label running off the canvas', code: 'label-clipped', svg: [wrap(bar(50) + lb(370, 50, '$1,000,000M'))] },
];

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
let failed = 0;
for (const c of CASES) {
  const codes = [];
  for (const svg of c.svg) codes.push(...(await runNativeChecks(browser, svg, { shapes: 'rect.bar' })).findings.filter((f) => f.level === 'error').map((f) => f.code));
  const ok = c.pass ? codes.length === 0 : codes.includes(c.code);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${c.name}${ok ? '' : `  (got: ${[...new Set(codes)].join(', ') || 'none'})`}`);
}
// The end bar is computed: 100 - 60 + 80 = 120. Nobody types it.
{
  const svg = waterfallToSvg(parseWaterfall('Start, 100\nBurn, -60\nRaise, +80\n= End'), pack, 'light');
  const ok = svg.includes('>$120<') === false && svg.includes('>120<');
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} the "= End" bar shows the running sum (120)`);
}
for (const [bad, want] of [['A, 100\nB, 5', /line 2.*needs a sign/], ['A, +100\nB, -5', /line 1.*no sign/], ['A, 100', /start line and at least one step/], ['= End\nA, 1', /line 1.*start line/], ['A, 100\nB, x', /line 2.*number/]]) {
  let msg = '';
  try { parseWaterfall(bad); } catch (e) { msg = e.message; }
  const ok = want.test(msg);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} parse rejects ${JSON.stringify(bad)}`);
}
await browser.close();
if (failed) { console.log(`\n✗ ${failed} waterfall self-tests failed.`); process.exit(1); }
console.log('\n✓ waterfall self-tests passed.');
