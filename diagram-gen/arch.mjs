/**
 * arch.mjs — a `.arch` file to a themed architecture map of icon cards (light + dark from the pack).
 * The look: a card per part with a header tab on its top edge, a large icon, a bold name and a
 * one-line caption; square-cornered (elbow) arrows with short labels in the gaps between cards.
 *
 * Input (one item per line, `#` starts a comment):
 *   title: How a web app works                    (optional)
 *   node <id> @<col>,<row> [accent]: <tab> | <name> | <caption> | <icon path>
 *   edge <a> -> <b> [accent|dash]: <label>        (`<->` draws both heads; `//` splits a label in two lines)
 *
 * Cols and rows start at 1. An icon path is relative to the working directory; PNG or SVG.
 * Only `accent` adds purple: give it to the 1-3 cards and the one path the eye must find first.
 */
import { readFileSync, existsSync } from 'node:fs';
import { resolve, extname } from 'node:path';
import { esc, measure, wrap } from './core.mjs';

const NODE = /^node\s+([\w-]+)\s+@(\d+)\s*,\s*(\d+)((?:\s+\w+)*)\s*:\s*(.*)$/;
const EDGE = /^edge\s+([\w-]+)\s*(->|<->)\s*([\w-]+)((?:\s+\w+)*)\s*:\s*(.*)$/;

/** Parse `.arch` text. Throws an Error naming the line so the caller can self-heal. */
export function parseArch(text, { safe = false } = {}) {
  const meta = {}, nodes = [], edges = [];
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    let m;
    if ((m = line.match(/^(title|subtitle|size|start):\s*(.*)$/i))) { meta[m[1].toLowerCase()] = m[2].trim(); return; }
    if ((m = line.match(NODE))) {
      // No '|': the whole text is the name (a flowchart step).
      const [tab = '', name = '', caption = '', icon = ''] = m[5].includes('|') ? m[5].split('|').map((s) => s.trim()) : ['', m[5].trim()];
      if (!name) throw new Error(`line ${i + 1}: want "node id @col,row: tab | name | caption | icon", name is empty`);
      if (nodes.some((n) => n.id === m[1])) throw new Error(`line ${i + 1}: node "${m[1]}" is defined twice`);
      const col = +m[2], row = +m[3];
      if (col < 1 || row < 1) throw new Error(`line ${i + 1}: col and row start at 1`);
      if (nodes.some((n) => n.col === col && n.row === row)) throw new Error(`line ${i + 1}: cell @${col},${row} already holds a node`);
      let iconHref = '';
      if (icon && safe) throw new Error(`line ${i + 1}: icons are off for diagrams inside a doc (--safe); drop the icon path or render the diagram as a file`);
      if (icon) {
        const p = resolve(icon);
        if (!existsSync(p)) throw new Error(`line ${i + 1}: icon not found: ${icon}`);
        const mime = { '.png': 'image/png', '.svg': 'image/svg+xml', '.jpg': 'image/jpeg', '.jpeg': 'image/jpeg' }[extname(p).toLowerCase()];
        if (!mime) throw new Error(`line ${i + 1}: icon must be png, svg or jpg: ${icon}`);
        iconHref = `data:${mime};base64,${readFileSync(p).toString('base64')}`;
      }
      nodes.push({ id: m[1], col, row, accent: /\baccent\b/.test(m[4]), tab, name, caption, iconHref });
      return;
    }
    if ((m = line.match(EDGE))) {
      edges.push({ from: m[1], to: m[3], both: m[2] === '<->', accent: /\baccent\b/.test(m[4]), dash: /\bdash\b/.test(m[4]), label: m[5].trim(), line: i + 1 });
      return;
    }
    throw new Error(`line ${i + 1}: want "node ...", "edge ..." or "title: ...", got "${line}"`);
  });
  if (!nodes.length) throw new Error('no nodes: add lines like "node api @2,1 accent: 2. API | The API | Routes requests | icons/api.png"');
  for (const e of edges) for (const id of [e.from, e.to]) {
    if (!nodes.some((n) => n.id === id)) throw new Error(`line ${e.line}: edge names unknown node "${id}"`);
  }
  return { meta, nodes, edges };
}


const M = 70, R = 14;
// Cards: icon, name, caption. Steps (`size: flow`): a flowchart of short action boxes, where the
// rule on each arrow carries the meaning ("PIN expires 30 min after arrival").
const SIZES = { cards: { CW: 300, CH: 250, GX: 190, GY: 110 }, flow: { CW: 270, CH: 78, GX: 250, GY: 120 } };

/** Lay out and draw. Geometry depends only on the data, so light and dark share one layout. */
export function archToSvg({ meta, nodes, edges }, pack, t) {
  const flow = meta.size === 'flow';
  const { CW, CH, GX, GY } = SIZES[flow ? 'flow' : 'cards'];
  const tok = pack.tokens[t] || pack.tokens.light;
  const bg = pack.pageBg[t];
  const top = M + (meta.title ? 70 : 0) + 18 + (meta.start ? 70 : 0);
  const cols = Math.max(...nodes.map((n) => n.col)), rows = Math.max(...nodes.map((n) => n.row));
  const W = M * 2 + cols * CW + (cols - 1) * GX, H = top + rows * CH + (rows - 1) * GY + M;
  const byId = Object.fromEntries(nodes.map((n) => {
    const x = M + (n.col - 1) * (CW + GX), y = top + (n.row - 1) * (CH + GY);
    return [n.id, { ...n, x, y, cx: x + CW / 2, cy: y + CH / 2 }];
  }));

  // Pick the sides each edge leaves and enters by. Same column: bottom/top. Otherwise left/right.
  const ports = {};
  const routes = edges.map((e) => {
    const a = byId[e.from], b = byId[e.to];
    let sa, sb;
    if (a.col === b.col) [sa, sb] = a.row < b.row ? ['b', 't'] : ['t', 'b'];
    else [sa, sb] = a.col < b.col ? ['r', 'l'] : ['l', 'r'];
    const r = { e, a, b, sa, sb };
    (ports[`${a.id}:${sa}`] ||= []).push({ r, end: 'a', other: b });
    (ports[`${b.id}:${sb}`] ||= []).push({ r, end: 'b', other: a });
    return r;
  });
  // Spread several edges on one side along it, ordered by where the other end sits (no crossings).
  for (const [key, list] of Object.entries(ports)) {
    const side = key.split(':')[1];
    const vertSide = side === 'l' || side === 'r';
    list.sort((p, q) => (vertSide ? p.other.cy - q.other.cy : p.other.cx - q.other.cx));
    list.forEach((p, i) => { p.r[`o${p.end}`] = ((i + 1) / (list.length + 1) - 0.5) * (vertSide ? CH * 0.6 : CW * 0.6); });
  }
  // Same-row (or same-column) neighbours: one straight line beats a small jog, so both ends take
  // the offset of the busier side.
  for (const r of routes) {
    const straight = (r.sa === 'r' || r.sa === 'l') ? r.a.row === r.b.row : r.a.col === r.b.col;
    if (!straight) continue;
    const na = ports[`${r.a.id}:${r.sa}`].length, nb = ports[`${r.b.id}:${r.sb}`].length;
    if (na === 1) r.oa = r.ob || 0; else if (nb === 1) r.ob = r.oa || 0;
  }
  // Elbows that turn in the same gap would run on top of each other: give each its own lane.
  const lanes = {};
  for (const r of routes) {
    const horiz = r.sa === 'r' || r.sa === 'l';
    const key = horiz ? 'x' + Math.min(r.a.col, r.b.col) : 'y' + Math.min(r.a.row, r.b.row);
    (lanes[key] ||= []).push(r);
  }
  for (const list of Object.values(lanes)) {
    const bends = list.filter((r) => (r.sa === 'r' || r.sa === 'l') ? r.a.row !== r.b.row : r.a.col !== r.b.col);
    bends.sort((p, q) => Math.min(p.a.cy, p.b.cy) - Math.min(q.a.cy, q.b.cy));
    const order = bestLaneOrder(bends, at);
    order.forEach((r, i) => { r.lane = (i - (order.length - 1) / 2) * 34; });
  }
  function at(n, side, off) { return ({
    t: [n.cx + off, n.y], b: [n.cx + off, n.y + CH], l: [n.x, n.cy + off], r: [n.x + CW, n.cy + off],
  }[side]); }

  const lineCol = tok.VAR_LINE;
  const paths = [], labels = [];
  for (const r of routes) {
    const [x1, y1] = at(r.a, r.sa, r.oa || 0), [x2, y2] = at(r.b, r.sb, r.ob || 0);
    let pts, lx, ly;
    if (r.sa === 'b' || r.sa === 't') {
      const my = (y1 + y2) / 2 + (r.lane || 0);
      pts = x1 === x2 ? [[x1, y1], [x2, y2]] : [[x1, y1], [x1, my], [x2, my], [x2, y2]];
      lx = (x1 + x2) / 2; ly = my;
    } else {
      const mx = (x1 + x2) / 2 + (r.lane || 0);
      pts = Math.abs(y1 - y2) < 1 ? [[x1, y1], [x2, y2]] : [[x1, y1], [mx, y1], [mx, y2], [x2, y2]];
      lx = mx; ly = Math.abs(y1 - y2) < 1 ? y1 : (y1 + y2) / 2;
    }
    const col = r.e.accent ? tok.VAR_ACCENT : lineCol;
    const sw = r.e.accent ? 2 : 1.4;
    paths.push(`<path class="edge" d="${roundPath(pts, 12)}" fill="none" stroke="${col}" stroke-width="${sw}"${r.e.dash ? ' stroke-dasharray="6 5"' : ''} marker-end="url(#h-${r.e.accent ? 'a' : 'n'})"${r.e.both ? ` marker-start="url(#t-${r.e.accent ? 'a' : 'n'})"` : ''}/>`);
    if (r.e.label) {
      const lines = r.e.label.includes('//') ? r.e.label.split('//').map((s) => s.trim()) : wrap(r.e.label, 180, 14, 4, r.e.accent ? 500 : 400);
      const fs = 14, lh = 18;
      const w = Math.max(...lines.map((s) => measure(s, fs, r.e.accent ? 500 : 400))) + 18, h = lines.length * lh + 10;
      const ink = r.e.accent ? tok.VAR_ACCENT_INK : tok.VAR_LINE;
      labels.push(`<g class="lb"><rect x="${lx - w / 2}" y="${ly - h / 2}" width="${w}" height="${h}" rx="${h / 2 > 14 ? 10 : h / 2}" fill="${bg}"/>` +
        lines.map((s, i) => `<text x="${lx}" y="${ly - h / 2 + 5 + lh * (i + 1) - 4}" text-anchor="middle" font-size="${fs}" font-weight="${r.e.accent ? 500 : 400}" fill="${ink}">${esc(s)}</text>`).join('') + '</g>');
    }
  }

  const cards = Object.values(byId).map((n) => {
    const stroke = n.accent ? tok.VAR_ACCENT : tok.VAR_BORDER;
    const tabW = n.tab ? measure(n.tab, 15, 600) + 34 : 0, tabH = 32;
    // Tab colours come from the pack: accent tabs are purple, the rest are ink on page.
    const tabFill = n.accent ? tok.VAR_ACCENT : tok.VAR_INK;
    const tabInk = n.accent ? pack.pageBg.light : bg;
    const tab = n.tab
      ? `<g class="lb"><rect x="${n.cx - tabW / 2}" y="${n.y - tabH / 2}" width="${tabW}" height="${tabH}" rx="8" fill="${tabFill}"/>` +
        `<text x="${n.cx}" y="${n.y + 5}" text-anchor="middle" font-size="15" font-weight="600" fill="${tabInk}">${esc(n.tab)}</text></g>` : '';
    if (flow) {
      const nl = wrap(n.name, CW - 24, 16, 2, n.accent ? 600 : 500), fs = 16, lh = 21;
      const y0 = n.cy - ((nl.length - 1) * lh) / 2 + 5;
      return `<rect class="card" x="${n.x}" y="${n.y}" width="${CW}" height="${CH}" rx="10" fill="${tok.VAR_SURFACE}" stroke="${n.accent ? tok.VAR_ACCENT : tok.VAR_BORDER}" stroke-width="${n.accent ? 1.6 : 1}"/>` +
        `<g class="lb">${nl.map((s, i) => `<text x="${n.cx}" y="${y0 + i * lh}" text-anchor="middle" font-size="${fs}" font-weight="${n.accent ? 600 : 500}" fill="${tok.VAR_INK}">${esc(s)}</text>`).join('')}</g>` + tab;
    }
    const iconSize = 92;
    const icon = n.iconHref
      ? `<image href="${n.iconHref}" x="${n.cx - iconSize / 2}" y="${n.y + 34}" width="${iconSize}" height="${iconSize}" preserveAspectRatio="xMidYMid meet"${n.accent ? '' : ' opacity="0.75"'}/>` : '';
    const ty = n.y + (n.iconHref ? 160 : CH / 2 - 6);
    const name = `<g class="lb"><text x="${n.cx}" y="${ty}" text-anchor="middle" font-size="20" font-weight="600" fill="${tok.VAR_INK}">${esc(n.name)}</text></g>`;
    const cap = n.caption ? wrap(n.caption, CW - 24, 14.5, 2).map((s, i) =>
      `<text class="cap" x="${n.cx}" y="${ty + 28 + i * 19}" text-anchor="middle" font-size="14.5" fill="${tok.VAR_LINE}">${esc(s)}</text>`).join('') : '';
    return `<rect class="card" x="${n.x}" y="${n.y}" width="${CW}" height="${CH}" rx="${R}" fill="${tok.VAR_SURFACE}" stroke="${stroke}" stroke-width="${n.accent ? 1.6 : 1}"/>` +
      icon + name + (cap ? `<g class="lb">${cap}</g>` : '') + tab;
  }).join('');

  const mk = (id, col, start) => `<marker id="${id}" viewBox="0 0 10 10" refX="${start ? 1 : 9}" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0 0 L10 5 L0 10 z" fill="${col}"/></marker>`;
  const defs = `<defs>${mk('h-a', tok.VAR_ACCENT)}${mk('h-n', lineCol)}${mk('t-a', tok.VAR_ACCENT, 1)}${mk('t-n', lineCol, 1)}</defs>`;
  const title = meta.title
    ? `<text class="title" x="${M}" y="${M + 26}" font-size="34" font-weight="400" letter-spacing="-1.4" fill="${tok.VAR_INK}">${esc(meta.title.replace(/\.$/, ''))}<tspan fill="${tok.VAR_ACCENT}">.</tspan></text>` +
      (meta.subtitle ? `<text x="${M}" y="${M + 56}" font-size="15" fill="${tok.VAR_LINE}">${esc(meta.subtitle)}</text>` : '') : '';
  // `start: <id>`: a filled dot above that card with a short arrow into it, so the eye knows where to begin.
  let start = '';
  if (meta.start && byId[meta.start]) {
    const s = byId[meta.start];
    start = `<circle class="start" cx="${s.cx}" cy="${s.y - 62}" r="7" fill="${tok.VAR_ACCENT}"/>` +
      `<path d="M${s.cx} ${s.y - 55} L${s.cx} ${s.y}" stroke="${tok.VAR_ACCENT}" stroke-width="2" marker-end="url(#h-a)"/>`;
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" font-family="${esc(pack.font)}">` +
    defs + title + start + paths.join('') + cards + labels.join('') + '</svg>';
}

/** Polyline with rounded inner corners. */
function roundPath(pts, r) {
  if (pts.length === 2) return `M${pts[0][0]} ${pts[0][1]} L${pts[1][0]} ${pts[1][1]}`;
  let d = `M${pts[0][0]} ${pts[0][1]}`;
  for (let i = 1; i < pts.length - 1; i++) {
    const [px, py] = pts[i - 1], [x, y] = pts[i], [nx, ny] = pts[i + 1];
    const k1 = Math.min(r, Math.hypot(x - px, y - py) / 2), k2 = Math.min(r, Math.hypot(nx - x, ny - y) / 2);
    const ux = Math.sign(x - px), uy = Math.sign(y - py), vx = Math.sign(nx - x), vy = Math.sign(ny - y);
    d += ` L${x - ux * k1} ${y - uy * k1} Q${x} ${y} ${x + vx * k2} ${y + vy * k2}`;
  }
  const last = pts[pts.length - 1];
  return d + ` L${last[0]} ${last[1]}`;
}

/**
 * Lanes in one gap, in the order that crosses least. Each bend is three segments: a run out of one
 * card, the lane, a run into the other. A run that crosses or lies on another edge's lane costs 1.
 * Brute force: a gap rarely holds more than 4 bends.
 */
function bestLaneOrder(bends, at) {
  if (bends.length < 2 || bends.length > 6) return bends;
  const geo = (r, lane, n) => {
    const horiz = r.sa === 'r' || r.sa === 'l';
    const [x1, y1] = at(r.a, r.sa, r.oa || 0), [x2, y2] = at(r.b, r.sb, r.ob || 0);
    const off = (i) => (i - (n - 1) / 2) * 34;
    if (horiz) { const m = (x1 + x2) / 2 + off(lane); return { runs: [[x1, m, y1], [m, x2, y2]], lane: [m, Math.min(y1, y2), Math.max(y1, y2)] }; }
    const m = (y1 + y2) / 2 + off(lane); return { runs: [[y1, m, x1], [m, y2, x2]], lane: [m, Math.min(x1, x2), Math.max(x1, x2)] };
  };
  const perms = (a) => a.length <= 1 ? [a] : a.flatMap((x, i) => perms([...a.slice(0, i), ...a.slice(i + 1)]).map((p) => [x, ...p]));
  let best = bends, bestCost = Infinity;
  for (const p of perms(bends)) {
    const g = p.map((r, i) => geo(r, i, p.length));
    let cost = 0;
    for (let i = 0; i < g.length; i++) for (let j = 0; j < g.length; j++) {
      if (i === j) continue;
      const [lx, l0, l1] = g[j].lane;
      for (const [u, v, c] of g[i].runs) {
        const lo = Math.min(u, v), hi = Math.max(u, v);
        if (lx > lo + 0.5 && lx < hi - 0.5 && c >= l0 - 0.5 && c <= l1 + 0.5) cost++;
      }
    }
    if (cost < bestCost) { bestCost = cost; best = p; }
  }
  return best;
}
