#!/usr/bin/env node
/**
 * preview-inline.mjs — render a hand-authored inline SVG diagram exactly as it appears on the blog
 * (the Figure frame + the d-* design language + the theme tokens), to a PNG you can look at.
 *
 *   node preview-inline.mjs <svg-file> [--theme light|dark] [--out out.png] [--pack receipt|cerebro]
 *
 * The token sets mirror each blog's global.css; the .d-* classes mirror Figure.astro. Keep in sync.
 */
import { chromium } from 'playwright';
import { readFileSync, writeFileSync } from 'node:fs';

const argv = process.argv.slice(2);
const opt = { theme: 'light', out: null, pack: 'receipt', input: null };
for (let i = 0; i < argv.length; i++) {
  const a = argv[i];
  if (a === '--theme') opt.theme = argv[++i];
  else if (a === '--out') opt.out = argv[++i];
  else if (a === '--pack') opt.pack = argv[++i];
  else if (!a.startsWith('-')) opt.input = a;
}
if (!opt.input) { console.error('usage: preview-inline.mjs <svg-file> [--theme light|dark]'); process.exit(2); }
const svg = readFileSync(opt.input, 'utf8');
const out = opt.out || opt.input.replace(/\.svg$/, '') + `.${opt.theme}.png`;

// Token sets, mirroring each blog's global.css. "R,G,B" triplets used via rgb()/rgba().
const PACKS = {
  receipt: {
    font: "'Atkinson Hyperlegible', ui-sans-serif, system-ui, sans-serif",
    light: { accent:'234,88,12', accentDark:'194,65,12', accentHex:'#ea580c', black:'18,18,22', gray:'110,110,122', grayLight:'233,231,226', border:'226,223,217', surface:'255,255,255', bg:'253,251,248' },
    dark:  { accent:'251,146,60', accentDark:'253,186,116', accentHex:'#fb923c', black:'240,240,245', gray:'148,148,160', grayLight:'36,36,43', border:'44,44,53', surface:'23,23,28', bg:'15,15,18' },
  },
  // Console. Mirrors a blog palette (THEME) and its
  // Figure.astro token resolution: --brand (#776bce) is the accent stroke/tint in BOTH
  // modes; --brandDark is the accent-ink (dark purple on light, light lavender on dark).
  cerebro: {
    font: "'Archivo', ui-sans-serif, system-ui, -apple-system, sans-serif",
    subFont: "'DM Mono', ui-monospace, Menlo, Consolas, monospace", // d-sub/d-mark use mono on Console
    light: { accent:'119,107,206', accentDark:'60,55,118',   accentHex:'#776bce', black:'23,32,50',    gray:'107,112,123', grayLight:'241,242,243', border:'216,218,221', surface:'255,255,255', bg:'251,251,251' },
    dark:  { accent:'119,107,206', accentDark:'180,169,242', accentHex:'#776bce', black:'242,243,246', gray:'135,140,151', grayLight:'20,22,31',    border:'58,62,76',    surface:'27,30,41',    bg:'20,22,31' },
  },
};
const pack = PACKS[opt.pack] || PACKS.receipt;
const t = pack[opt.theme] || pack.light;
const subFont = pack.subFont || pack.font; // blogs whose d-sub uses a different face (e.g. mono) set subFont

const page = `<!doctype html><meta charset="utf-8">
<style>
  :root{ --accent:${t.accentHex}; --accent-rgb:${t.accent}; --accent-dark:rgb(${t.accentDark});
    --black:${t.black}; --gray:${t.gray}; --gray-light:${t.grayLight}; --border:${t.border}; --surface:${t.surface};
    --box-shadow:0 1px 2px rgba(0,0,0,.06),0 6px 20px rgba(0,0,0,.08); }
  body{ margin:0; padding:32px; background:rgb(${t.bg}); }
  .svgfig__frame{ width:720px; max-width:100%; border:1px solid rgb(${t.border}); border-radius:12px;
    background:rgb(${t.surface}); box-shadow:var(--box-shadow); padding:22px 20px; }
  .svgfig__frame svg{ display:block; width:100%; height:auto; }
  .d-card{ fill:rgb(${t.surface}); stroke:rgb(${t.gray}); stroke-width:1.5; filter:drop-shadow(0 1px 1px rgba(0,0,0,.05)) drop-shadow(0 5px 11px rgba(0,0,0,.06)); }
  .d-card.d-accent{ fill:rgba(${t.accent},.10); stroke:${t.accentHex}; stroke-width:2; filter:drop-shadow(0 1px 1px rgba(0,0,0,.05)) drop-shadow(0 4px 14px rgba(${t.accent},.25)); }
  .d-card.d-dim{ fill:rgb(${t.grayLight}); stroke:rgb(${t.border}); filter:none; }
  .d-wall{ fill:url(#dg-hatch); stroke:rgb(${t.gray}); stroke-width:1.5; }
  .d-hatch-bg{ fill:rgb(${t.grayLight}); }
  .d-hatch-line{ stroke:rgb(${t.gray}); stroke-width:1.2; opacity:.7; }
  .d-icon{ fill:none; stroke:rgb(${t.gray}); stroke-width:1.7; stroke-linecap:round; stroke-linejoin:round; }
  .d-icon.d-accent{ stroke:${t.accentHex}; }
  .d-icon.d-ink{ stroke:rgb(${t.black}); }
  .d-edge{ stroke:rgb(${t.gray}); stroke-width:2; fill:none; }
  .d-edge.d-accent{ stroke:${t.accentHex}; stroke-width:2.5; }
  .d-dash{ stroke-dasharray:6 5; }
  .d-txt{ fill:rgb(${t.black}); font-family:${pack.font}; font-weight:700; }
  .d-sub{ fill:rgb(${t.gray}); font-family:${subFont}; font-weight:400; }
  .d-txt.d-accent{ fill:rgb(${t.accentDark}); }
  .d-mark{ fill:rgb(${t.gray}); font-family:${pack.font}; font-weight:700; }
</style>
<div class="svgfig__frame">${svg}</div>`;

const browser = await chromium.launch({ headless: true, channel: 'chrome' }).catch(() => chromium.launch({ headless: true }));
const p = await browser.newPage({ deviceScaleFactor: 2 });
await p.setContent(page);
await p.waitForTimeout(150);
const el = await p.$('.svgfig__frame');
await el.screenshot({ path: out });
await browser.close();
console.log('wrote', out);
