/**
 * core.mjs: the pieces every native engine (sankey, quad, waterfall, heatmap, arch) shares.
 *   esc(s)                            XML-escape text for an SVG node
 *   measure(text, px, weight)         advance width in px: exact from the Switzer font files when installed (theme/fonts, see theme/fonts/README.md), else an estimate
 *   wrap(text, maxWidthPx, px, maxLines, weight)   word wrap by measured width
 * Font files come from theme/776.json (font.files). Parsed once, cached. Weight maps to the nearest file:
 * under 500 is Regular, 500 is Medium, 600 and up is Semibold. Letter-spacing is not included; add it at the call site.
 */
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import opentype from 'opentype.js';
import { fontPath } from '../theme/fontdir.mjs';

const THEME_DIR = fileURLToPath(new URL('../theme/', import.meta.url));
const FONT_FILES = JSON.parse(readFileSync(`${THEME_DIR}776.json`, 'utf8')).font.files;
const cache = new Map();

function fontFor(weight) {
  const key = weight >= 600 ? 'semibold' : weight >= 500 ? 'medium' : 'regular';
  let f = cache.get(key);
  if (f === undefined) {
    const path = fontPath(FONT_FILES[key]);
    if (path) {
      const buf = readFileSync(path);
      f = opentype.parse(buf.buffer.slice(buf.byteOffset, buf.byteOffset + buf.byteLength));
    } else f = null; // no Switzer installed: measure() estimates
    cache.set(key, f);
  }
  return f;
}

// Average advance width as a share of the font size, for text measured without the font file (Helvetica-like).
const NARROW = /[iljtfI.,;:'!|() ]/, WIDE = /[mwMW@%]/;
function estimate(text, px, weight) {
  let em = 0;
  for (const ch of text) em += NARROW.test(ch) ? 0.3 : WIDE.test(ch) ? 0.85 : /[A-Z0-9]/.test(ch) ? 0.64 : 0.54;
  return em * px * (weight >= 600 ? 1.04 : 1);
}

export const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export function measure(text, px, weight = 400) {
  const f = fontFor(weight);
  return f ? f.getAdvanceWidth(String(text), px, { kerning: true }) : estimate(String(text), px, weight);
}

/** Wrap to `maxWidthPx`. A word wider than the line stays whole (the gate will say if it clips). Extra lines past `maxLines` are dropped. */
export function wrap(text, maxWidthPx, px, maxLines = Infinity, weight = 400) {
  const lines = [];
  for (const word of String(text).split(/\s+/).filter(Boolean)) {
    const cur = lines[lines.length - 1];
    if (cur !== undefined && measure(`${cur} ${word}`, px, weight) <= maxWidthPx) lines[lines.length - 1] = `${cur} ${word}`;
    else lines.push(word);
  }
  return lines.slice(0, maxLines);
}
