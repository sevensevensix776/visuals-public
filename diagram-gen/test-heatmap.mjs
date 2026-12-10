#!/usr/bin/env node
/** test-heatmap.mjs — the calendar gate goes red on each failure mode; a missing day is empty, not zero. Run: node test-heatmap.mjs */
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
import { runNativeChecks } from './checks.mjs';
import { parseHeatmap, heatmapToSvg } from './heatmap.mjs';
import { loadPack, DEFAULT_PACK } from './themes/index.mjs';

const pack = loadPack(DEFAULT_PACK);
const render = (text) => ['light', 'dark'].map((t) => heatmapToSvg(parseHeatmap(text), pack, t));
const wrap = (inner) => `<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200" viewBox="0 0 400 200">${inner}</svg>`;
const cell = (x, w = 14) => `<rect class="cell" x="${x}" y="60" width="${w}" height="${w}"/>`;
const chk = (x, y, s) => `<text class="chk" x="${x}" y="${y}" font-size="13">${s}</text>`;

// A full year with a value every day: 53 week columns and a month label every few columns.
const day = (i) => new Date(Date.UTC(2026, 0, 1) + i * 86400000).toISOString().slice(0, 10);
const fullYear = Array.from({ length: 365 }, (_, i) => `${day(i)}, ${(i * 7) % 13}`).join('\n');
const example = readFileSync(new URL('../docs/styles/heatmap.heatmap', import.meta.url), 'utf8');

const CASES = [
  { name: 'real render of the example stays green (light and dark)', pass: true, svg: render(example) },
  { name: 'a 5-week span with a long title and note stays green (small canvas)', pass: true, svg: render(readFileSync(new URL('./test-fixtures/short-span.heatmap', import.meta.url), 'utf8')) },
  { name: 'a full year (53 weeks, 12 month labels) stays green', pass: true, svg: render(fullYear) },
  { name: 'two month labels printed on top of each other', code: 'label-overlap', svg: [wrap(cell(20) + chk(20, 40, 'Jan') + chk(30, 42, 'Feb'))] },
  { name: 'a cell that drew as nothing', code: 'empty-shape', svg: [wrap(cell(20, 0.2) + chk(20, 40, 'Jan'))] },
  { name: 'a label running off the canvas', code: 'label-clipped', svg: [wrap(cell(20) + chk(380, 40, 'More (peak 20 commits)'))] },
];

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
let failed = 0;
for (const c of CASES) {
  const codes = [];
  for (const svg of c.svg) codes.push(...(await runNativeChecks(browser, svg, { shapes: 'rect.cell' })).findings.filter((f) => f.level === 'error').map((f) => f.code));
  const ok = c.pass ? codes.length === 0 : codes.includes(c.code);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${c.name}${ok ? '' : `  (got: ${[...new Set(codes)].join(', ') || 'none'})`}`);
}
// The canvas follows the span: 5 weeks is narrow, a year is 1000 wide, and neither clips.
{
  const width = (txt) => +heatmapToSvg(parseHeatmap(txt), pack, 'light').match(/viewBox="0 0 (\d+)/)[1];
  const short = readFileSync(new URL('./test-fixtures/short-span.heatmap', import.meta.url), 'utf8');
  const [ws, wy] = [width(short), width(fullYear)];
  const ok = ws <= wy - 150 && wy === 1000;
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} canvas width follows the span (5 weeks ${ws}px, full year ${wy}px)`);
}
// 3 days, Mon-Wed, the middle one missing: 3 cells, one hollow. A zero stays filled.
{
  const svg = heatmapToSvg(parseHeatmap('2026-01-05, 4\n2026-01-07, 0'), pack, 'light');
  const cells = [...svg.matchAll(/<rect class="cell"[^>]*fill="([^"]+)"/g)].map((m) => m[1]);
  const ok = cells.length === 3 && cells[1] === 'none' && cells[0] !== 'none' && cells[2] !== 'none';
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} a missing day is a hollow cell, a zero is a filled one (${cells.join(' ')})`);
}
for (const [bad, want] of [['2026-02-30, 3', /line 1.*not a date/], ['2026-01-01, x', /line 1.*number/], ['2026-01-01, 3\n2026-01-01, 4', /line 2.*twice/], ['2026-01-01, 1\n2027-01-05, 1', /span 370 days.*366/], ['# none', /no days/], ['2026-01-01', /line 1/]]) {
  let msg = '';
  try { parseHeatmap(bad); } catch (e) { msg = e.message; }
  const ok = want.test(msg);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} parse rejects ${JSON.stringify(bad)}`);
}
await browser.close();
if (failed) { console.log(`\n✗ ${failed} heatmap self-tests failed.`); process.exit(1); }
console.log('\n✓ heatmap self-tests passed.');
