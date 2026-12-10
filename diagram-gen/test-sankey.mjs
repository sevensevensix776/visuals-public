#!/usr/bin/env node
/**
 * test-sankey.mjs — the sankey gate goes red on each failure mode, green on a real render.
 * Run:  node test-sankey.mjs
 */
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
import { runSankeyChecks } from './checks.mjs';
import { parseSankey, sankeyToSvg } from './sankey.mjs';
import { loadPack, DEFAULT_PACK } from './themes/index.mjs';

const pack = loadPack(DEFAULT_PACK);
const wrap = (inner) => `<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200" viewBox="0 0 400 200">${inner}</svg>`;
const band = (w) => `<path class="band" d="M10,50C100,50 100,150 200,150" fill="none" stroke="#888" stroke-width="${w}"><title>A → B</title></path>`;
const bar = '<rect class="bar" x="10" y="40" width="10" height="20"/>';
const text = (x, y, s) => `<text x="${x}" y="${y}" font-size="14">${s}</text>`;

const example = readFileSync(new URL('../docs/styles/sankey.sankey', import.meta.url), 'utf8');
const CASES = [
  { name: 'real render of the example stays green (light and dark)', pass: true,
    svg: ['light', 'dark'].map((t) => sankeyToSvg(parseSankey(example), pack, t)) },
  ...['funnel-small-nodes', 'budget-small-nodes'].map((f) => ({
    name: `small stacked nodes keep their label blocks apart (${f}, light and dark)`, pass: true,
    svg: ['light', 'dark'].map((t) => sankeyToSvg(parseSankey(readFileSync(new URL(`./test-fixtures/${f}.sankey`, import.meta.url), 'utf8')), pack, t)) })),
  { name: 'a value line colliding with the next name (block-level overlap)', code: 'label-overlap',
    svg: [wrap(band(10) + bar + '<g class="lb">' + text(100, 100, 'Dispatch') + text(100, 114, '114') + '</g><g class="lb">' + text(100, 120, 'Dev tools') + text(100, 134, '13') + '</g>')] },
  { name: 'a label running off the canvas', code: 'label-clipped', svg: [wrap(band(10) + bar + text(380, 100, 'a label far too long for this edge'))] },
  { name: 'two labels printed on top of each other', code: 'label-overlap', svg: [wrap(band(10) + bar + text(100, 100, 'Seed') + text(102, 102, 'Series A'))] },
  { name: 'a flow that drew as a hairline', code: 'empty-band', svg: [wrap(band(0.2) + bar + text(100, 100, 'ok'))] },
];

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
let failed = 0;
for (const c of CASES) {
  let codes = [];
  for (const svg of c.svg) codes.push(...(await runSankeyChecks(browser, svg)).findings.filter((f) => f.level === 'error').map((f) => f.code));
  const ok = c.pass ? codes.length === 0 : codes.includes(c.code);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${c.name}${ok ? '' : `  (got: ${codes.join(', ') || 'none'})`}`);
}
// Bad input must say which line, not render a half-picture.
{
  const p = parseSankey('suffix:  commits\nA,B,1');
  const ok = p.meta.suffix === '  commits' || p.meta.suffix === ' commits';
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} a leading space in suffix survives parsing`);
  const svg = sankeyToSvg(p, pack, 'light');
  const ok2 = svg.includes('1 commits');
  if (!ok2) failed++;
  console.log(`${ok2 ? '✓' : '✗'} a word suffix renders spaced ("1 commits")`);
}
for (const [bad, want] of [['A,B,x', /line 1.*positive number/], ['A,B', /line 1/], ['# nothing', /no flows/]]) {
  let msg = '';
  try { parseSankey(bad); } catch (e) { msg = e.message; }
  const ok = want.test(msg);
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} parse rejects ${JSON.stringify(bad)}`);
}
await browser.close();
if (failed) { console.log(`\n✗ ${failed} sankey self-tests failed.`); process.exit(1); }
console.log('\n✓ sankey self-tests passed.');
