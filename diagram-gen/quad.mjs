/**
 * quad.mjs — a `.quad` file to a themed 2x2 SVG (light + dark from the pack, like sankey.mjs).
 *
 * Input:
 *   title: Effort vs impact
 *   x: Low effort -> High effort
 *   y: Low impact -> High impact
 *   q1: Do first          (optional q1..q4; q1 = top-right, counter-clockwise)
 *   accent: Item name     (optional: purple dot and label; every other item is grey)
 *   name, x, y            (one item per line, x and y from 0 to 10; quote a name that holds a comma)
 */
import { esc, measure } from './core.mjs';
const HEADERS = new Set(['title', 'x', 'y', 'q1', 'q2', 'q3', 'q4', 'accent']);

/** Parse `.quad` text. Throws an Error naming the line so the caller can self-heal. */
export function parseQuad(text) {
  const meta = {};
  const items = [];
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    const h = line.match(/^([a-z0-9]+):\s*(.*)$/i);
    if (h && HEADERS.has(h[1].toLowerCase())) { meta[h[1].toLowerCase()] = h[2].trim(); return; }
    const cells = [...line.matchAll(/\s*(?:"([^"]*)"|([^,]*))\s*(?:,|$)/g)].map((m) => m[1] ?? m[2]);
    // The regex also matches the empty string at the end of the line; drop that phantom cell.
    if (cells.length > 1 && cells[cells.length - 1] === '' && !line.endsWith(',')) cells.pop();
    if (cells.length !== 3) throw new Error(`line ${i + 1}: want "name, x, y", got "${line}"`);
    const name = cells[0].trim();
    const [x, y] = [Number(cells[1]), Number(cells[2])];
    if (!name) throw new Error(`line ${i + 1}: item name is empty`);
    for (const [k, v] of [['x', x], ['y', y]]) {
      if (!Number.isFinite(v) || v < 0 || v > 10) throw new Error(`line ${i + 1}: ${k} must be a number from 0 to 10, got "${cells[k === 'x' ? 1 : 2]}"`);
    }
    items.push({ name, x, y });
  });
  if (!items.length) throw new Error('no items: add lines like "Idea A, 3, 8"');
  for (const k of ['x', 'y']) {
    if (meta[k] && !/^.+->.+$/.test(meta[k])) throw new Error(`${k}: want "<low label> -> <high label>", got "${meta[k]}"`);
  }
  if (meta.accent && !items.some((it) => it.name === meta.accent)) throw new Error(`accent: "${meta.accent}" is not an item`);
  return { meta, items };
}

const FS = 15, LH = 20, GAP = 4;

/** Lay out and draw. Geometry depends only on the data, so light and dark merge into one SVG. */
export function quadToSvg({ meta, items }, pack, t) {
  const tok = pack.tokens[t] || pack.tokens.light;
  const ink = pack.mermaid[t].primaryTextColor;
  const bg = pack.pageBg[t];
  const W = 1000, H = 760;
  const P = { l: 150, r: 950, t: 90, b: 670 };
  const [xLo, xHi] = (meta.x || 'Low -> High').split('->').map((s) => s.trim());
  const [yLo, yHi] = (meta.y || 'Low -> High').split('->').map((s) => s.trim());
  const px = (v) => P.l + (v / 10) * (P.r - P.l);
  const py = (v) => P.b - (v / 10) * (P.b - P.t);
  const cx = (P.l + P.r) / 2, cy = (P.t + P.b) / 2;

  // Item labels sit right of the dot, or left of it near the right edge. Then push apart any
  // two label boxes that touch: lower one moves down (a leader joins it to its dot).
  const pts = items.map((it) => {
    const x = px(it.x), y = py(it.y), w = measure(it.name, FS, 600);
    // Right of the dot unless the label would cross the centre line (it would read as the other
    // quadrant) or the plot edge; then it goes left of the dot.
    const wall = x < (P.l + P.r) / 2 ? (P.l + P.r) / 2 : P.r;
    const left = x + 12 + w > wall - 6;
    return { it, x, y, w, left, ly: y, lx: left ? x - 12 : x + 12 };
  });
  const box = (p) => ({ x0: p.left ? p.lx - p.w : p.lx, x1: p.left ? p.lx : p.lx + p.w, y0: p.ly - LH / 2, y1: p.ly + LH / 2 });
  for (let pass = 0; pass < 60; pass++) {
    let moved = false;
    const order = [...pts].sort((a, b) => a.ly - b.ly);
    for (let i = 0; i < order.length; i++) for (let j = i + 1; j < order.length; j++) {
      const a = box(order[i]), b = box(order[j]);
      const ox = Math.min(a.x1, b.x1) - Math.max(a.x0, b.x0);
      if (ox > 0 && a.y1 + GAP > b.y0 && b.y1 > a.y0) { order[j].ly += a.y1 + GAP - b.y0; moved = true; }
    }
    if (!moved) break;
  }

  const hair = `stroke="${tok.VAR_MUTED}" stroke-width="1"`;
  const small = (x, y, s, anchor, extra = '') =>
    `<text class="qname" x="${x}" y="${y}" text-anchor="${anchor}" font-size="12" font-weight="600" letter-spacing="2.4" fill="${tok.VAR_LINE}" ${extra}>${esc(s.toUpperCase())}</text>`;
  const axis = (cls, x, y, s, anchor) =>
    `<text class="axis" x="${x}" y="${y}" text-anchor="${anchor}" font-size="14" fill="${tok.VAR_LINE}">${esc(s)}</text>`;
  const names = [meta.q1, meta.q2, meta.q3, meta.q4];
  const corners = [
    [P.r - 14, P.t + 26, 'end'], [P.l + 14, P.t + 26, 'start'],
    [P.l + 14, P.b - 14, 'start'], [P.r - 14, P.b - 14, 'end'],
  ];
  const qnames = names.map((n, i) => (n ? small(corners[i][0], corners[i][1], n, corners[i][2]) : '')).join('');

  const halo = `stroke="${bg}" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`;
  const dots = pts.map((p) => {
    const hot = meta.accent === p.it.name;
    const dot = hot ? tok.VAR_ACCENT : tok.VAR_LINE;
    const nudged = Math.abs(p.ly - p.y) > 8;
    const leader = nudged
      ? `<line class="tick" x1="${p.x + (p.left ? -6 : 6)}" y1="${p.y}" x2="${p.lx + (p.left ? -2 : 2)}" y2="${p.ly}" stroke="${tok.VAR_LINE}" stroke-width="1"/>` : '';
    return `<circle class="dot" cx="${p.x}" cy="${p.y}" r="7" fill="${dot}"/>${leader}` +
      `<g class="lb"><text class="item" x="${p.lx}" y="${p.ly + 5}" text-anchor="${p.left ? 'end' : 'start'}" font-size="${FS}" font-weight="${hot ? 600 : 500}" fill="${hot ? tok.VAR_ACCENT_INK : ink}" ${halo}>${esc(p.it.name)}</text></g>`;
  }).join('');

  const title = meta.title
    ? `<text class="title" x="${P.l}" y="44" font-size="22" font-weight="600" fill="${ink}">${esc(meta.title)}</text>` : '';
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" font-family="${esc(pack.font)}">` +
    `<rect class="plot" x="${P.l}" y="${P.t}" width="${P.r - P.l}" height="${P.b - P.t}" fill="none" stroke="${tok.VAR_MUTED}" stroke-opacity="0.35" stroke-width="1"/>` +
    `<line x1="${cx}" y1="${P.t}" x2="${cx}" y2="${P.b}" ${hair}/><line x1="${P.l}" y1="${cy}" x2="${P.r}" y2="${cy}" ${hair}/>` +
    qnames + axis('x', P.l, P.b + 30, xLo, 'start') + axis('x', P.r, P.b + 30, xHi, 'end') +
    axis('y', P.l - 14, P.t + 5, yHi, 'end') + axis('y', P.l - 14, P.b, yLo, 'end') +
    dots + title + '</svg>';
}
