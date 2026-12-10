#!/usr/bin/env node
/**
 * test-dual.mjs — prove the dual-theme SVG is PIXEL-identical to the per-theme renders.
 *
 * "It merged" is a self-report. The claim is "this one file looks exactly like the light file
 * in light and the dark file in dark, however it is embedded", so that is what this measures:
 * screenshot the dual file and the reference file in the same host and diff the pixels.
 *
 * Embeds covered: inline under the OS setting (both), inline forced by an ancestor
 * data-theme against the OS, inline forced on the <svg> itself, and as an <img> (the
 * <picture> replacement — an <img> SVG sees prefers-color-scheme but no page CSS).
 * Plus one red case: two DIFFERENT diagrams must refuse to merge, not merge wrongly.
 *
 * Run:  node test-dual.mjs     (needs d2 for the d2 cases; skips them without it)
 */
import { chromium } from 'playwright';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { join } from 'node:path';
import { tmpdir } from 'node:os';
import { mergeThemes } from './dual.mjs';

const HERE = new URL('.', import.meta.url).pathname;
const hasD2 = (() => { try { execFileSync('d2', ['--version'], { stdio: 'ignore' }); return true; } catch { return false; } })();

const CASES = [
  { file: 'examples/pipeline.mmd', args: [] },                    // classDef + linkStyle VAR_ tokens, coloured markers
  { file: 'examples/pipeline.mmd', args: ['--pack', 'cerebro'] },
  { file: 'examples/pipeline.mmd', args: ['--sketch'] },          // handDrawn: rough.js paths
  { file: 'examples/flow.d2', args: [], d2: true },               // d2's theme-hashed ids
  { file: 'examples/flow.d2', args: ['--pack', 'cerebro'], d2: true },
];

const dir = mkdtempSync(join(tmpdir(), 'dg-dual-'));
const browser = await chromium.launch({ channel: 'chrome' }).catch(() => chromium.launch());
let failed = 0;
const report = (ok, name, detail = '') => {
  if (!ok) failed++;
  console.log(`${ok ? '✓' : '✗'} ${name}${detail ? `\n    ${detail}` : ''}`);
};

// Screenshot `body` of a host page holding `inner`, under an emulated OS colour scheme.
async function shot(inner, scheme, htmlAttrs = '') {
  const page = await browser.newPage({ viewport: { width: 1400, height: 900 } });
  await page.emulateMedia({ colorScheme: scheme });
  await page.setContent(
    `<!doctype html><html ${htmlAttrs}><meta charset="utf-8">` +
    // A fixed frame: mermaid's svg is max-width:100%, which collapses to 0 in a shrink-to-fit box.
    `<body style="margin:0"><div id="f" style="width:1200px;background:#808080">${inner}</div></body></html>`
  );
  await page.waitForTimeout(120);
  const buf = await page.locator('#f').screenshot();
  await page.close();
  return buf;
}

// Count pixels that differ by more than a hair (anti-aliasing noise), via canvas in a page.
async function diff(a, b) {
  const page = await browser.newPage();
  const r = await page.evaluate(async ([a, b]) => {
    const load = (b64) => new Promise((res) => { const i = new Image(); i.onload = () => res(i); i.src = `data:image/png;base64,${b64}`; });
    const [x, y] = await Promise.all([load(a), load(b)]);
    if (x.width !== y.width || x.height !== y.height) return { sizeA: [x.width, x.height], sizeB: [y.width, y.height] };
    const px = (img) => {
      const c = new OffscreenCanvas(img.width, img.height);
      const g = c.getContext('2d'); g.drawImage(img, 0, 0);
      return g.getImageData(0, 0, img.width, img.height).data;
    };
    const [p, q] = [px(x), px(y)];
    let n = 0;
    for (let i = 0; i < p.length; i += 4) {
      if (Math.abs(p[i] - q[i]) + Math.abs(p[i + 1] - q[i + 1]) + Math.abs(p[i + 2] - q[i + 2]) > 6) n++;
    }
    return { differing: n, total: p.length / 4 };
  }, [a.toString('base64'), b.toString('base64')]);
  await page.close();
  return r;
}
const same = (r) => r.differing === 0;
const say = (r) => (r.sizeA ? `size ${r.sizeA} vs ${r.sizeB}` : `${r.differing} of ${r.total} pixels differ`);
const img = (svg) => `<img src="data:image/svg+xml;base64,${Buffer.from(svg).toString('base64')}">`;

for (const c of CASES) {
  const label = `${c.file} ${c.args.join(' ')}`.trim();
  if (c.d2 && !hasD2) { console.log(`- skip ${label} (no d2)`); continue; }
  const out = join(dir, 'x');
  try {
    execFileSync('node', [join(HERE, 'render.mjs'), join(HERE, c.file), ...c.args, '--out', out], { stdio: 'pipe' });
  } catch (e) {
    report(false, label, `render failed: ${e.stderr}`);
    continue;
  }
  let dual;
  try { dual = readFileSync(`${out}.svg`, 'utf8'); } catch {
    report(false, `${label}: dual file was written`, 'render.mjs fell back to two files (see its ⚠ line)');
    continue;
  }
  const light = readFileSync(`${out}.light.svg`, 'utf8');
  const dark = readFileSync(`${out}.dark.svg`, 'utf8');
  const forced = (t) => dual.replace(/<svg\b/, `<svg data-theme="${t}"`);

  const checks = [
    ['inline, OS light', shot(dual, 'light'), shot(light, 'light')],
    ['inline, OS dark', shot(dual, 'dark'), shot(dark, 'dark')],
    ['inline, page data-theme=dark beats OS light', shot(dual, 'light', 'data-theme="dark"'), shot(dark, 'light')],
    ['inline, page data-theme=light beats OS dark', shot(dual, 'dark', 'data-theme="light"'), shot(light, 'dark')],
    ['inline, <svg data-theme=dark> beats OS light', shot(forced('dark'), 'light'), shot(dark, 'light')],
    ['<img>, OS light', shot(img(dual), 'light'), shot(img(light), 'light')],
    ['<img>, OS dark', shot(img(dual), 'dark'), shot(img(dark), 'dark')],
  ];
  for (const [name, a, b] of checks) {
    const r = await diff(await a, await b);
    report(same(r), `${label} · ${name}`, same(r) ? '' : say(r));
  }
  // Guard against a vacuous pass: light and dark must actually LOOK different.
  const r = await diff(await shot(light, 'light'), await shot(dark, 'light'));
  report(!same(r), `${label} · light and dark references really differ (so the diffs above mean something)`);
}

// Red case: different diagrams must refuse to merge rather than produce a hybrid.
{
  const out = join(dir, 'y');
  execFileSync('node', [join(HERE, 'render.mjs'), '-e', 'flowchart LR; A --> B', '--theme', 'light', '--out', `${out}a`], { stdio: 'pipe' });
  execFileSync('node', [join(HERE, 'render.mjs'), '-e', 'flowchart LR; A --> B --> C', '--theme', 'dark', '--out', `${out}b`], { stdio: 'pipe' });
  let threw = null;
  try { await mergeThemes(browser, readFileSync(`${out}a.svg`, 'utf8'), readFileSync(`${out}b.svg`, 'utf8')); } catch (e) { threw = e.message; }
  report(Boolean(threw), 'two different diagrams refuse to merge', threw ? '' : 'mergeThemes returned a hybrid');
}

await browser.close();
rmSync(dir, { recursive: true, force: true });
if (failed) { console.log(`\n✗ ${failed} dual-theme checks failed.`); process.exit(1); }
console.log('\n✓ dual-theme SVG is pixel-identical to the per-theme renders in every embed mode.');
