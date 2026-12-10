// infographic: render a shareable image (X/Twitter, LinkedIn) in the 776NYC style from a JSON spec.
// Words are HTML (sharp, never garbled). Pictures are either files you pass or prompts that
// image-gen-go renders once (paid, logged to its spend ledger) and caches next to the spec.
// Run: infographic render <spec.json> [--open] | infographic new <dir> | infographic --help
import { createHash } from 'node:crypto';
import { execFileSync, spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { basename, dirname, join, resolve } from 'node:path';
import { homedir } from 'node:os';
import { fontPath } from '../theme/fontdir.mjs';

const HERE = dirname(new URL(import.meta.url).pathname);
const HOME = homedir();
const IMAGE_GEN = [join(HERE, '../image-gen/go/bin/image-gen-go'), join(HOME, '.local/bin/image-gen-go')].find(existsSync) ?? 'image-gen-go';
const PLAYWRIGHT_FROM = join(HERE, '../diagram-gen/package.json');

// The one source for the 776 look: colours, font and picture styles.
const THEME_DIR = join(HERE, '../theme');
const THEME = JSON.parse(readFileSync(join(THEME_DIR, '776.json'), 'utf8'));
const C = THEME.colors;
const STYLES: Record<string, string> = THEME.pictureStyles;
const FONT_STACK = `"${THEME.font.family}",${THEME.font.fallback}`;
// Switzer is not in the repo (see theme/fonts/README.md); a missing file just means the system font is used.
const face = (file: string, weight: number, style = 'normal') => {
  const p = fontPath(file);
  return p ? `@font-face{font-family:"${THEME.font.family}";src:url("file://${p}");font-weight:${weight};font-style:${style}}` : '';
};
const FONT_FACES = face(THEME.font.files.regular, 400) + face(THEME.font.files.italic, 400, 'italic')
  + face(THEME.font.files.medium, 500) + face(THEME.font.files.semibold, 600);

const SIZES = { landscape: [1600, 900], square: [1350, 1350], portrait: [1080, 1350] } as const;
type Size = keyof typeof SIZES;

interface Panel { label?: string; title?: string; items?: string[]; text?: string; image?: string; prompt?: string; dim?: boolean }
// A legend row under a figure: a purple dot (or a grey ring when dim), a bold label, then plain text.
// color: the dot's colour (a brand colour). icon: an image file shown in place of the dot (a real app icon).
// tag: a small chip after the label, in the row's colour (e.g. "New").
interface LegendItem { label: string; text?: string; dim?: boolean; color?: string; icon?: string; tag?: string }
interface Spec {
  kicker?: string; headline: string; aside?: string; panels?: Panel[]; footer?: string;
  figure?: string; legend?: LegendItem[];
  size?: Size; style?: string; mark?: boolean; out?: string;
}

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
// A trailing period on the headline turns purple, as on 776nyc.com ("The Lineup.").
const headline = (s: string) => (s.endsWith('.') ? `${esc(s.slice(0, -1))}<span class="dot">.</span>` : esc(s));

function fail(msg: string): never { console.error(`infographic: ${msg}`); process.exit(1); }

function renderImage(prompt: string, style: string, size: Size, dir: string): string {
  const full = `${prompt.trim()} ${STYLES[style] ?? STYLES.lowfi}`;
  const name = `${createHash('sha256').update(full + size).digest('hex').slice(0, 16)}.png`;
  const imgDir = join(dir, 'img');
  const file = join(imgDir, name);
  if (existsSync(file)) { console.log(`  cached  ${name}`); return file; }
  if (!existsSync(IMAGE_GEN)) fail(`${IMAGE_GEN} not found (run ./install.sh in the visuals repo)`);
  mkdirSync(imgDir, { recursive: true });
  const genSize = size === 'landscape' ? '1536x1024' : size === 'portrait' ? '1024x1536' : '1024x1024';
  console.log(`  render  ${name}  (paid, medium quality)`);
  const r = spawnSync(IMAGE_GEN, [full, '-q', 'medium', '-s', genSize, '-o', name], {
    env: { ...process.env, IMAGE_GEN_OUTPUT_DIR: imgDir }, stdio: ['ignore', 'pipe', 'inherit'], encoding: 'utf8',
  });
  if (r.status !== 0 || !existsSync(file)) fail(`image-gen-go failed for: ${prompt.slice(0, 60)}…`);
  writeFileSync(file.replace(/\.png$/, '.prompt.txt'), full + '\n');
  return file;
}

function html(spec: Spec, imgs: (string | null)[], w: number, h: number, figure = ''): string {
  const panels = spec.panels ?? [];
  const mark = spec.mark === false ? '' : readFileSync(join(HERE, 'assets/776-mark.svg'), 'utf8');
  const cols = panels.map((p, i) => `
    <section class="panel${p.dim ? ' dim' : ''}">
      ${imgs[i] ? `<div class="img" style="background-image:url('file://${imgs[i]}')">${p.label ? `<span class="cap">${esc(p.label)}</span>` : ''}</div>` : p.label ? `<div class="label">${esc(p.label)}</div>` : ''}
      <div class="body">
        ${p.title ? `<h2>${esc(p.title)}</h2>` : ''}
        ${p.text ? `<p>${esc(p.text)}</p>` : ''}
        ${p.items?.length ? `<ul>${p.items.map((t) => `<li>${esc(t)}</li>`).join('')}</ul>` : ''}
      </div>
    </section>`).join('');
  const tall = h > w;
  return `<!DOCTYPE html><html><head><meta charset="utf-8">
<style>
${FONT_FACES}
:root{--ink:${C.ink};--panel:${C.panel};--paper:${C.paper};--muted:${C.muted};--line:${C.line};--sun:${C.accent};--lav:${C.lavender};--body:${C.body};--list:${C.list};--dim-bullet:${C.dimBullet}}
*{margin:0;padding:0;box-sizing:border-box}
body{width:${w}px;height:${h}px;background:var(--ink);color:var(--paper);font-family:${FONT_STACK};
  padding:${tall ? '64px 60px' : '56px 64px'};display:flex;flex-direction:column;-webkit-font-smoothing:antialiased}
.kicker{font-size:15px;letter-spacing:.2em;text-transform:uppercase;color:var(--muted);font-weight:500}
.head{display:flex;justify-content:space-between;align-items:flex-end;gap:48px;margin-top:18px;padding-bottom:28px;border-bottom:1px solid var(--line)}
h1{font-weight:400;letter-spacing:${THEME.font.headlineTracking};line-height:1.02;font-size:${tall ? 62 : 64}px;max-width:${tall ? '100%' : '1050px'}}
.dot{color:var(--sun)}
.aside{font-size:21px;line-height:1.35;color:var(--muted);max-width:360px;text-align:right;flex:none}
${tall ? '.head{flex-direction:column;align-items:flex-start}.aside{text-align:left;max-width:none}' : ''}
.panels{display:flex;flex-direction:${tall ? 'column' : 'row'};gap:24px;margin-top:32px;flex:1;min-height:0}
.panel{flex:1;background:var(--panel);display:flex;flex-direction:column;min-height:0}
.img{flex:none;height:${tall ? 42 : 48}%;background-size:cover;background-position:center 25%;position:relative;filter:grayscale(${(spec.style ?? 'lowfi').startsWith('photo') ? 1 : 0}) contrast(1.05)}
.dim .img{filter:grayscale(1) brightness(.8)}
.cap,.label{font-size:13px;letter-spacing:.2em;text-transform:uppercase;font-weight:500}
.cap{position:absolute;left:0;bottom:0;color:var(--paper);background:var(--ink);padding:10px 18px}
.label{color:var(--lav);padding:24px 28px 0}
.body{padding:22px 28px 26px}
h2{font-weight:500;font-size:26px;letter-spacing:-.015em;margin-bottom:12px}
.dim h2,.dim li,.dim p{color:var(--muted)}
p{font-size:20px;line-height:1.45;color:var(--body)}
ul{list-style:none;font-size:20px;line-height:1.5;color:var(--list)}
li{padding-left:22px;position:relative}
li::before{content:"";position:absolute;left:0;top:.62em;width:7px;height:7px;background:var(--sun)}
.dim li::before{background:var(--dim-bullet)}
.foot{display:flex;justify-content:space-between;align-items:flex-end;gap:40px;margin-top:28px}
.foot p{font-size:20px;color:var(--muted);max-width:1100px}
.mark svg{height:26px;width:auto;display:block}
.figure{flex:1;min-height:0;display:flex;align-items:center;justify-content:center;margin-top:24px}
.figure svg{max-width:100%;max-height:100%;height:auto;display:block}
.legend{display:flex;flex-wrap:wrap;gap:12px 44px;font-size:20px;color:var(--list);margin-bottom:12px}
.legend span{display:inline-flex;align-items:center;gap:12px}
.legend b{font-weight:500;color:var(--paper)}
.legend i{width:14px;height:14px;border-radius:50%;background:var(--lav)}
.legend .dim i{width:12px;height:12px;background:none;border:2.5px solid var(--muted)}
.legend img{width:30px;height:30px;border-radius:7px;display:block;flex:none;outline:1px solid var(--line)}
.legend em{font-style:normal;font-size:12px;letter-spacing:.18em;text-transform:uppercase;font-weight:600;color:var(--ink);background:var(--lav);padding:4px 9px}
</style></head><body>
${spec.kicker ? `<div class="kicker">${esc(spec.kicker)}</div>` : ''}
<div class="head"><h1>${headline(spec.headline)}</h1>${spec.aside ? `<div class="aside">${esc(spec.aside)}</div>` : ''}</div>
${panels.length ? `<div class="panels">${cols}</div>` : ''}
${figure ? `<div class="figure">${figure}</div>` : ''}
<div class="foot"><div>${spec.legend?.length ? `<div class="legend">${spec.legend.map((l) => `<span${l.dim ? ' class="dim"' : ''}>${l.icon ? `<img src="file://${l.icon}">` : `<i${l.color ? ` style="background:${esc(l.color)}"` : ''}></i>`}<b${l.color ? ` style="color:${esc(l.color)}"` : ''}>${esc(l.label)}</b>${l.tag ? `<em${l.color ? ` style="background:${esc(l.color)}"` : ''}>${esc(l.tag)}</em>` : ''}${l.text ? `&nbsp;${esc(l.text)}` : ''}</span>`).join('')}</div>` : ''}<p>${spec.footer ? esc(spec.footer) : ''}</p></div><div class="mark">${mark}</div></div>
</body></html>`;
}

async function render(specPath: string, open: boolean) {
  const path = resolve(specPath);
  const dir = dirname(path);
  const spec = JSON.parse(readFileSync(path, 'utf8')) as Spec;
  if (!spec.headline) fail('spec needs a "headline"');
  const size: Size = spec.size ?? 'landscape';
  if (!SIZES[size]) fail(`size must be one of ${Object.keys(SIZES).join(', ')}`);
  const [w, h] = SIZES[size];
  if ((spec.panels?.length ?? 0) > 3) fail('use at most 3 panels');
  if (spec.figure && spec.panels?.length) fail('use panels OR figure, not both');
  let figure = '';
  if (spec.figure) {
    const f = resolve(dir, spec.figure);
    if (!existsSync(f)) fail(`figure not found: ${f}`);
    figure = readFileSync(f, 'utf8').replace(/<\?xml[^>]*>/, '');
    if (!figure.includes('<svg')) fail(`figure is not an SVG: ${f}`);
  }

  const imgs = (spec.panels ?? []).map((p) => {
    if (p.image) { const f = resolve(dir, p.image); if (!existsSync(f)) fail(`image not found: ${f}`); return f; }
    if (p.prompt) return renderImage(p.prompt, spec.style ?? 'lowfi', size === 'portrait' && (spec.panels?.length ?? 0) > 1 ? 'landscape' : size, dir);
    return null;
  });

  for (const l of spec.legend ?? []) {
    if (!l.icon) continue;
    l.icon = resolve(dir, l.icon);
    if (!existsSync(l.icon)) fail(`legend icon not found: ${l.icon}`);
  }
  const htmlFile = join(dir, `${basename(path, '.json')}.html`);
  writeFileSync(htmlFile, html(spec, imgs, w, h, figure));
  const out = resolve(dir, spec.out ?? `${basename(path, '.json')}.png`);

  const { chromium } = createRequire(PLAYWRIGHT_FROM)('playwright');
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: w, height: h }, deviceScaleFactor: 2 });
    await page.goto(`file://${htmlFile}`, { waitUntil: 'networkidle' });
    await page.evaluate(() => (document as any).fonts.ready);
    const font = await page.evaluate(() => (document as any).fonts.check('400 64px Switzer'));
    if (!font) console.warn('  note: Switzer is not installed, so the system font is used (see theme/fonts/README.md)');
    // Text that spills past the canvas is the common failure: say so instead of shipping a clipped image.
    const overflow = await page.evaluate(() => document.body.scrollHeight > innerHeight + 1 || document.body.scrollWidth > innerWidth + 1
      || [...document.querySelectorAll('.body')].some((b) => b.scrollHeight > (b as HTMLElement).clientHeight + 1));
    await page.screenshot({ path: out });
    if (overflow) console.warn('  warning: content overflows the canvas; cut words or use fewer items');
  } finally { await browser.close(); }

  console.log(`✓ ${out}  (${w * 2}x${h * 2})`);
  if (open) execFileSync('open', ['-a', 'Google Chrome', out]);
}

function scaffold(target: string) {
  const dir = resolve(target);
  mkdirSync(dir, { recursive: true });
  const f = join(dir, `${basename(dir)}.json`);
  if (existsSync(f)) fail(`${f} exists`);
  writeFileSync(f, JSON.stringify({ kicker: 'Your topic', headline: 'Say the thing plainly.', aside: 'One short line.',
    panels: [{ label: 'First', title: 'A point', items: ['A detail', 'Another detail'] }, { label: 'Second', title: 'Another point', items: ['A detail'] }],
    footer: 'One or two plain sentences.' }, null, 2) + '\n');
  console.log(`✓ ${f}\n  edit it, then: infographic render ${f} --open`);
}

const [cmd, arg, ...rest] = process.argv.slice(2);
if (cmd === 'render' && arg) await render(arg, rest.includes('--open'));
else if (cmd === 'new' && arg) scaffold(arg);
else {
  console.log(`infographic: 776NYC-style share images from a JSON spec

  infographic new <dir>                 start a spec
  infographic render <spec.json> [--open]   render <spec>.png next to the spec

Spec fields: headline (required; a final "." turns purple), kicker, aside, footer,
  size landscape|square|portrait, style ${Object.keys(STYLES).join('|')}, mark (776 logo, default true), out,
  panels[] (max 3): label, title, items[], text, dim, and image (file) OR prompt (generated once, cached in img/).
  figure (an SVG file drawn in 776 colours, full width; instead of panels), legend[]: label, text, dim.
Runbook: ${join(HERE, 'README.md')}`);
  if (cmd && cmd !== '--help' && cmd !== '-h') process.exit(1);
}
