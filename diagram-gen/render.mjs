#!/usr/bin/env node
/**
 * diagram-gen — render Mermaid **or D2** into beautiful, themed SVG (light + dark) + a social PNG.
 *
 * The bet: Mermaid is the most AI-authorable diagram syntax (biggest training corpus,
 * emitted natively by Claude/GPT, self-heals via its parser). So we AUTHOR in mermaid
 * for max reliability and let this tool own the ugly part — theming it to match the
 * blog and rendering it.
 *
 * D2 (added 2026-07-20) is the graduation path: same text-authorable ergonomics, a far
 * better layout engine, cleaner output. Author in mermaid while iterating; switch the
 * engine when a diagram becomes a published asset. Same CLI, same outputs.
 *
 * Engine: the mermaid browser lib driven by Playwright — system Chrome if present, else the
 * Chromium from `npm install` (no puppeteer). D2 shells out to the `d2` binary.
 *
 *   node render.mjs <input.mmd|input.d2|input.<native type>> [-o name|path] [--pack name] [--theme light|dark|both] [--png] [--check]
 *   cat diagram.mmd | node render.mjs --out ./assets/architecture
 *   node render.mjs -e "flowchart LR; PR --> CI --> Deploy"
 *
 * On a syntax error, the parse error is printed and this exits non-zero — feed that error
 * back to the model and re-run. That IS the self-heal loop.
 *
 * `--check` extends that loop past *parse* to *picture*: it asserts on the rendered DOM
 * (clipped text, collapsed line breaks, literal markup, overlapping nodes) and exits
 * non-zero. See checks.mjs for why — a diagram can parse perfectly and still be unreadable.
 *
 * Theming is pluggable: a THEME PACK (./themes/*.mjs) owns fonts, colours, shadows, and
 * the VAR_* tokens. `--pack cerebro` renders in the Console look,
 * `--pack 776nyc` (default) in the 776 look; `--pack receipt` is the warm-paper look. `--list-packs` shows them. Add a
 * brand = drop a file in ./themes and register it; see ./themes/README.md.
 */
import { chromium } from 'playwright';
import { readFileSync, writeFileSync, mkdirSync, existsSync, mkdtempSync, rmSync } from 'node:fs';
import { join, dirname, basename, resolve, extname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { execFileSync } from 'node:child_process';
import { tmpdir } from 'node:os';
import { runVisualChecks, reportChecks } from './checks.mjs';
import { NATIVE, NATIVE_BY_EXT } from './native.mjs';
import { mergeThemes } from './dual.mjs';
import { createHash } from 'node:crypto';
import { loadPack, listPacks, DEFAULT_PACK } from './themes/index.mjs';
import { D2_CLASSES } from './themes/d2-classes.mjs';

const HERE = dirname(fileURLToPath(import.meta.url));
const MERMAID_UMD = join(HERE, 'node_modules', 'mermaid', 'dist', 'mermaid.min.js');

// Structural mermaid config, brand-agnostic. Colours, fonts, and shadows come from the
// theme pack (./themes/*.mjs), so the SAME renderer serves any site. `look` is chosen
// per-run (handDrawn is opt-in via --sketch), not baked in here.
const BASE = {
  startOnLoad: false,
  securityLevel: 'loose',
  htmlLabels: false, // top-level too: native <text> labels, never <foreignObject> (img-safe XML)
  handDrawnSeed: 4, // fixed seed => deterministic sketch (stable diffs)
  // htmlLabels:false → native <text>/<tspan> labels, NOT <foreignObject>. foreignObject wraps HTML
  // that serializes to invalid XML (unclosed <br>, <p> per line), which a browser rejects when the
  // SVG is embedded via <img> — so multi-line labels rendered as broken images. Native text is
  // img-safe and still handles <br/> via tspans.
  flowchart: { curve: 'basis', padding: 18, useMaxWidth: true, htmlLabels: false },
  sequence: { useMaxWidth: true },
};

// Merge a pack's per-mode mermaid vars over BASE. `fontFamily` is injected from the
// pack's font in one place so a pack never has to repeat it.
const mermaidConfig = (pack, theme) => ({
  ...BASE,
  theme: 'base',
  fontFamily: pack.font,
  themeVariables: { fontFamily: pack.font, ...pack.mermaid[theme] },
});

// Substitute the pack's VAR_* tokens per theme so the SAME source renders correctly in
// both light and dark (a hardcoded hex would only be right for one). This is the "level
// up" hook — mark the primary path with VAR_ACCENT, a dead-end with VAR_BLOCKED, etc.:
//   classDef primary stroke:VAR_ACCENT,stroke-width:2px,fill:VAR_ACCENT_TINT,color:VAR_ACCENT_INK;
//   class Node primary
//   linkStyle 2,3 stroke:VAR_ACCENT,stroke-width:2.5px;
//   linkStyle 0,1 stroke:VAR_MUTED,stroke-dasharray:5 4;
// Additive only — a diagram that uses no VAR_ token renders exactly as before.
const applyTokens = (source, pack, theme) =>
  source.replace(/VAR_[A-Z_]+/g, (m) => (pack.tokens[theme] || pack.tokens.light)[m] ?? m);

// Optional pack field `d2Overrides`: set d2's colour slots (N1-N7, B1-B6, AA*, AB*) exactly,
// instead of taking whatever the numbered d2 theme ships. Appended as a d2-config block; d2
// merges it with any `vars` the diagram declares. We pass only `--theme`, so the mode being
// rendered always goes into `theme-overrides` (never `dark-theme-overrides`).
const d2ThemeVars = (pack, theme) => {
  const o = pack.d2Overrides?.[theme] ?? pack.d2Overrides?.light;
  if (!o) return '';
  const body = Object.entries(o).map(([k, v]) => `${k}: "${v}"`).join('; ');
  return `\nvars: { d2-config: { theme-overrides: { ${body} } } }\n`;
};

// Post-render polish the theme variables can't express: rounded node corners and a whisper
// of card depth, both from the pack. Injected as an SVG <style> so it travels with the file.
function injectPolish(svg, pack, theme) {
  const shadow = pack.shadow[theme] ?? pack.shadow.light;
  const r = pack.corner ?? 11;
  const css =
    `.node rect,.cluster rect{rx:${r}px;ry:${r}px}` +
    `.node rect,.node circle,.node polygon{filter:${shadow}}`;
  return svg.replace(/(<svg\b[^>]*>)/i, (m) => `${m}<style>${css}</style>`);
}

// --- args ---
const argv = process.argv.slice(2);
const opt = {
  theme: 'both', png: false, width: 1600, scale: 2, pack: DEFAULT_PACK,
  out: null, inline: null, input: null, engine: null, check: false, sketch: false, safe: false,
};
for (let i = 0; i < argv.length; i++) {
  const a = argv[i];
  if (a === '--theme') opt.theme = argv[++i];
  else if (a === '--pack') opt.pack = argv[++i];
  else if (a === '--list-packs') { listPacksAndExit(); }
  else if (a === '--png') opt.png = true;
  else if (a === '--check') opt.check = true;
  else if (a === '--sketch') opt.sketch = true;
  else if (a === '--safe') opt.safe = true;
  else if (a === '--engine') opt.engine = argv[++i];
  else if (a === '-w' || a === '--width') opt.width = +argv[++i];
  else if (a === '-s' || a === '--scale') opt.scale = +argv[++i];
  else if (a === '-o' || a === '--out') opt.out = argv[++i];
  else if (a === '-e' || a === '--inline') opt.inline = argv[++i];
  else if (a === '-h' || a === '--help') { help(); process.exit(0); }
  else if (!a.startsWith('-')) opt.input = a;
}

// Resolve the theme pack up front so an unknown --pack fails before we spin up a browser.
let pack;
try {
  pack = loadPack(opt.pack);
} catch (e) {
  console.error(`✗ ${e.message}`);
  process.exit(2);
}

function listPacksAndExit() {
  console.log('Theme packs (--pack <name>):\n');
  for (const p of listPacks()) {
    console.log(`  ${p.name.padEnd(12)} ${p.label}${p.default ? '   [default]' : ''}`);
  }
  process.exit(0);
}
function help() {
  console.log(`diagram-gen — themed mermaid/D2 renderer (light + dark SVG, social PNG)

  node render.mjs <input.mmd|input.d2> [options]
  cat x.mmd | node render.mjs --out ./assets/architecture
  node render.mjs -e "flowchart LR; A --> B"

Options:
  -o, --out <name|path>   output basename or path (default: output/<inputname>)
      --pack <name>       theme pack: 776nyc | cerebro | ledger | receipt   (default: 776nyc)
      --list-packs        list the installed theme packs and exit
      --engine <e>        mermaid | d2 | ${Object.keys(NATIVE).join(' | ')}   (default: from file extension, else mermaid)
      --theme <t>         light | dark | both   (default: both)
      --png               also emit a high-res PNG for X/social (solid bg)
      --check             assert on the RENDERED output (clipped text, collapsed line
                          breaks, literal markup, overlaps) and exit non-zero on failure
      --safe              for source taken from a doc (page md): no d2 imports or bundled files,
                          strict mermaid, no network in the browser
      --sketch            hand-drawn look. OFF by default — it ships a handwriting
                          typeface that reads as Comic Sans. Clean type is the default.
  -w, --width <n>         PNG width  (default 1600)
  -s, --scale <n>         PNG device scale  (default 2)
  -e, --inline "<mmd>"    source inline instead of a file
  -h, --help`);
}

// --- source ---
let src = '';
if (opt.inline) src = opt.inline;
else if (opt.input) src = readFileSync(opt.input, 'utf8');
else if (!process.stdin.isTTY) src = readFileSync(0, 'utf8');
if (!src.trim()) { console.error('No source. Pass a file, --inline, or pipe stdin.\n'); help(); process.exit(2); }

// --- engine: explicit flag > file extension > mermaid ---
const engine = opt.engine || ({ '.d2': 'd2', ...NATIVE_BY_EXT }[extname(opt.input || '')] || 'mermaid');
if (!['mermaid', 'd2', ...Object.keys(NATIVE)].includes(engine)) {
  console.error(`Unknown engine "${engine}". Use mermaid, d2, ${Object.keys(NATIVE).join(', ')}.`);
  process.exit(2);
}
const native = NATIVE[engine] ?? null;
let nativeData = null;
if (native) {
  try { nativeData = native.parse(src, { safe: !!opt.safe }); } catch (e) { console.error(`✗ ${engine} input: ${e.message}`); process.exit(2); }
}
if (engine === 'mermaid' && !existsSync(MERMAID_UMD)) {
  console.error(`mermaid not installed. Run:  cd ${HERE} && npm install`);
  process.exit(2);
}
if (engine === 'd2' && !hasD2()) {
  console.error('d2 not installed. Run:  brew install d2');
  process.exit(2);
}

// --- safe mode: the source comes from a doc, not from the person at the keyboard (`page md` passes --safe) ---
// d2 can read other files (`@import`, and `icon:` copies a local file into the SVG, even with --bundle=false) and
// mermaid can run click handlers and HTML; the browser can fetch. None of that is allowed: imports and icons are
// refused (and so is any picture element in the output), mermaid is strict and the browser has no network.
const unsafeD2 = /(?<![A-Za-z0-9_+-])@/.test(src) ? 'imports (@file) are not allowed (an @ must follow a letter or digit)'
  : /\bicon\b["']?\s*[:{.]|!\[|<\s*(img|image)\b/i.test(src) ? 'icons and images are not allowed' : '';
if (opt.safe && engine === 'd2' && unsafeD2) {
  console.error(`✗ --safe mode: d2 ${unsafeD2}`);
  process.exit(2);
}

// --- output location ---
let outDir, name;
if (opt.out) { outDir = dirname(resolve(opt.out)); name = basename(opt.out).replace(/\.(svg|png|mmd|d2|sankey|quad|waterfall|heatmap|arch)$/, ''); }
else { outDir = join(HERE, 'output'); name = opt.input ? basename(opt.input).replace(/\.\w+$/, '') : 'diagram'; }
mkdirSync(outDir, { recursive: true });

const themes = opt.theme === 'both' ? ['light', 'dark'] : [opt.theme];

// --- render via Playwright driving the system Google Chrome (no browser download) ---
const browser = await launchChrome();
if (opt.safe) {
  const open = browser.newPage.bind(browser);
  browser.newPage = async (...a) => {
    const p = await open(...a);
    await p.context().route('**/*', (r) => r.abort());
    return p;
  };
}
async function launchChrome() {
  try {
    return await chromium.launch({ headless: true, channel: 'chrome' });
  } catch {
    // fall back to a Playwright-managed chromium if the system Chrome channel is unavailable
    return chromium.launch({ headless: true });
  }
}
const made = [];
let gatePassed = true;
try {
  const page = await browser.newPage();
  if (engine === 'mermaid') {
    await page.setContent('<!doctype html><meta charset="utf-8"><body><div id="host"></div></body>');
    // Inline the bundle content (a file:// <script src> is blocked by page origin).
    await page.addScriptTag({ content: readFileSync(MERMAID_UMD, 'utf8') });
  }

  // One id for every theme of this diagram. It used to be random per render, which made the
  // light and dark trees differ in every selector and blocked the dual-theme merge (dual.mjs).
  // Derived from the source, so two different diagrams on one page still get distinct ids.
  const diagramId = 'dg-' + createHash('sha1').update(src).digest('hex').slice(0, 10);

  // `look` is chosen per-run, not baked into the pack: handDrawn is opt-in via --sketch.
  const svgFor = async (t) =>
    native ? native.toSvg(nativeData, pack, t)
      : engine === 'd2'
      ? d2ToSvg(applyTokens(src + '\n' + D2_CLASSES + d2ThemeVars(pack, t), pack, t), t)
      : await mermaidToSvg(page, applyTokens(src, pack, t), { ...mermaidConfig(pack, t), look: opt.sketch ? 'handDrawn' : 'classic', ...(opt.safe ? { securityLevel: 'strict' } : {}) }, diagramId);

  const rendered = {};
  for (const t of themes) {
    // mermaid's stack is ours to assert on; d2 picks its own face, so there's nothing to compare.
    const hard = await hardenSvg(browser, await svgFor(t), (engine === 'mermaid' || native) ? pack.font : '');
    if (hard.fellBackTo.length) {
      console.warn(
        `   ⚠ requested font never applied — labels were measured in ${hard.fellBackTo.join(', ')}.\n` +
        `     check the pack's font (an unparseable/uninstalled stack is dropped silently).`
      );
    }
    const svg = injectPolish(hard.svg, pack, t);
    if (opt.safe && /<(?:[a-z]+:)?(image|img)\b/i.test(svg)) throw new Error('--safe mode: the diagram holds a picture');
    rendered[t] = svg;
    const svgPath = join(outDir, themes.length > 1 ? `${name}.${t}.svg` : `${name}.svg`);
    writeFileSync(svgPath, svg);
    made.push(svgPath);
  }

  // One SVG that themes itself (prefers-color-scheme + data-theme). The two per-theme files
  // stay: existing <picture> embeds point at them. If the trees don't line up, say so and
  // keep the two files — a merge that guessed would be wrong in the theme nobody checked.
  if (rendered.light && rendered.dark) {
    try {
      const dual = await mergeThemes(browser, rendered.light, rendered.dark);
      const dualPath = join(outDir, `${name}.svg`);
      writeFileSync(dualPath, dual.svg);
      made.push(dualPath);
    } catch (e) {
      console.warn(`   ⚠ no dual-theme ${name}.svg: ${e.message}. The .light/.dark files are complete.`);
    }
  }

  if (opt.png) {
    const t = themes.includes('dark') ? 'dark' : themes[0];
    const svg = rendered[t] ?? await svgFor(t);
    const buf = await svgToPng(browser, svg, pack.pageBg[t], opt.width, opt.scale);
    const pngPath = join(outDir, `${name}.png`);
    writeFileSync(pngPath, buf);
    made.push(pngPath);
  }

  // --- the visual gate: does the PICTURE say what the source said? ---
  if (opt.check) {
    const t = themes[0];
    const result = native ? await native.check(browser, rendered[t])
      : await runVisualChecks(browser, rendered[t], { engine, source: src });
    gatePassed = reportChecks(result, `(${engine}, ${t})`);
  }
} catch (e) {
  await browser.close();
  console.error(`\n✗ ${engine} render failed:\n`);
  console.error(cleanErr(e));
  console.error('\nFix the source above and re-run — this is the self-heal loop.');
  process.exit(1);
}
await browser.close();

console.log('✓ Rendered:');
for (const f of made) console.log('  ' + f);
if (!gatePassed) process.exit(1);

// ---- helpers ----
function hasD2() {
  try { execFileSync('d2', ['--version'], { stdio: 'ignore' }); return true; } catch { return false; }
}

/**
 * D2 shells out to the binary. --sketch is opt-in: it swaps in a handwriting typeface
 * that reads as Comic Sans. Without it d2 sets type in Source Sans Pro, which is the
 * whole reason to reach for d2 on a published diagram.
 */
function d2ToSvg(code, theme) {
  const dir = mkdtempSync(join(tmpdir(), 'diagram-gen-'));
  const inFile = join(dir, 'in.d2');
  const outFile = join(dir, 'out.svg');
  writeFileSync(inFile, code);
  try {
    execFileSync('d2', [
      '--theme', String(pack.d2[theme] ?? pack.d2.light),
      ...Object.entries(pack.d2Fonts ?? {}).flatMap(([k, file]) => [`--font-${k}`, file]),
      ...(opt.sketch ? ['--sketch'] : []),
      '--pad', '20',
      ...(opt.safe ? ['--bundle=false'] : []),
      inFile, outFile,
    ], { stdio: ['ignore', 'pipe', 'pipe'] });
    return readFileSync(outFile, 'utf8');
  } catch (e) {
    const msg = e.stderr?.toString() || e.stdout?.toString() || e.message;
    throw new Error(msg);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

/**
 * Freeze the typography INTO the emitted SVG, and stop foreignObjects from clipping.
 *
 * WHY (2026-07-29): every engine here sizes a label box by MEASURING its text, then writes
 * that width into the file. The box travels; the font does not — it rides on a `#id{...}`
 * rule inside the SVG that loses to the host page whenever it's invalid or absent. Embed the
 * file in a page with different typography and every label reflows into a box that no longer
 * fits, losing its last few characters. Cost of learning this the slow way: a published page
 * where "can THEY see it?" read "can THEY see i" while the gate reported green.
 *
 * So read the computed values HERE, in the context where they're still correct, and stamp them
 * inline where no host stylesheet can outrank them. Also set overflow:visible, so if anything
 * ever does shift, text spills (ugly, readable) instead of truncating (silent, wrong).
 *
 * Returns { svg, fellBackTo } — fellBackTo is non-empty when the requested font never applied,
 * which is worth saying out loud rather than baking a silent fallback into the output.
 */
async function hardenSvg(browser, svg, wantFont) {
  const page = await browser.newPage();
  try {
    await page.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0">${svg}</body>`);
    await page.waitForTimeout(80); // let fonts settle before reading computed values
    return await page.evaluate((want) => {
      const svgEl = document.querySelector('svg');
      const fellBackTo = new Set();
      const pin = (el) => {
        const cs = getComputedStyle(el);
        el.style.fontFamily = cs.fontFamily;
        el.style.fontSize = cs.fontSize;
        el.style.fontWeight = cs.fontWeight;
        el.style.letterSpacing = cs.letterSpacing;
        if (want && !cs.fontFamily.toLowerCase().includes(want)) {
          fellBackTo.add(cs.fontFamily.split(',')[0].trim());
        }
      };
      for (const t of svgEl.querySelectorAll('text, tspan')) pin(t);
      for (const fo of svgEl.querySelectorAll('foreignObject')) {
        fo.style.overflow = 'visible';
        for (const el of fo.querySelectorAll('*')) pin(el);
      }
      // XMLSerializer emits well-formed XML (self-closed void tags, proper namespaces); outerHTML
      // uses HTML rules and produces invalid XML that a browser rejects when the SVG is an <img>.
      return { svg: new XMLSerializer().serializeToString(svgEl), fellBackTo: [...fellBackTo] };
    }, (wantFont || '').split(',')[0].trim().replace(/^["']|["']$/g, '').toLowerCase());
  } finally {
    await page.close();
  }
}

async function mermaidToSvg(page, code, config, id) {
  return page.evaluate(async ({ code, config, id }) => {
    const ns = window.__esbuild_esm_mermaid_nm && window.__esbuild_esm_mermaid_nm.mermaid;
    const mermaid = (ns && (ns.default || ns)) || window.mermaid;
    mermaid.initialize(config);
    const { svg } = await mermaid.render(id, code);
    return svg;
  }, { code, config, id });
}

/** Let the SVG fill the PNG frame regardless of which engine sized it. */
function fitSvg(svg) {
  // mermaid's useMaxWidth caps the svg at its natural width; drop the cap so it fills the frame.
  if (/max-width:\s*[\d.]+px/.test(svg)) return svg.replace(/max-width:\s*[\d.]+px;?/, 'width:100%;');
  // d2 sets hard width/height attributes; strip them and let the wrapper drive the size.
  return svg.replace(/<svg\b([^>]*)>/, (_m, attrs) => {
    const cleaned = attrs
      .replace(/\s(width|height)="[^"]*"/g, '')
      .replace(/\sstyle="[^"]*"/g, '');
    return `<svg${cleaned} style="width:100%;height:auto">`;
  });
}

async function svgToPng(browser, svg, bg, width, scale) {
  const page = await browser.newPage({ deviceScaleFactor: scale });
  const filled = fitSvg(svg);
  const html = `<!doctype html><meta charset="utf-8">
    <body style="margin:0;background:${bg};">
      <div id="wrap" style="display:inline-block;padding:48px;width:${width}px;background:${bg};">${filled}</div>
    </body>`;
  await page.setContent(html);
  const buf = await page.locator('#wrap').screenshot({ type: 'png' });
  await page.close();
  return buf;
}

function cleanErr(e) {
  const m = (e && e.message ? e.message : String(e)).split('\n');
  // playwright wraps evaluate errors; keep the parse lines, drop the JS stack noise.
  return m.filter((l) => !/at\s|Call log|evaluate|pageFunction/.test(l)).join('\n').trim() || String(e);
}
