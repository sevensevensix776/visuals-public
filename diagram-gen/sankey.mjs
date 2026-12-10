/**
 * sankey.mjs — a `.sankey` file to a themed SVG, laid out with d3-sankey.
 *
 * WHY d3-sankey directly and not Mermaid's `sankey-beta` (2026-11-06): sankey-beta takes
 * its colours from a fixed d3 scheme and sets labels in its own font, and the theme pack
 * cannot reach either. Here every paint comes from the pack (VAR_* tokens, text colour,
 * page background, font), so light and dark render from one source and merge into the
 * dual-theme SVG like every other type.
 *
 * Input, one flow per line:   source,target,value      (# starts a comment)
 * Optional header lines:      title: ...   accent: Node name   prefix: $   suffix: M
 *   accent  = the one node whose flows (in and out) turn purple. Purple is an
 *             accent, so there is one. Without it every band is grey.
 *   prefix/suffix = unit text around each value ("$" + "M" gives $120M).
 */
import { sankey as d3sankey, sankeyLeft, sankeyRight, sankeyJustify } from 'd3-sankey';
import { esc, measure } from './core.mjs';

// A label block is name + value: about 34px tall. Blocks in one column keep MIN_PITCH between centres.
const MIN_PITCH = 44;
const HEADERS = new Set(['title', 'accent', 'prefix', 'suffix']);

/** Parse `.sankey` text. Throws an Error naming the line, so the caller can self-heal. */
export function parseSankey(text) {
  const meta = {};
  const flows = [];
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    const h = raw.match(/^\s*([a-z]+):(.*)$/i);
    if (h && HEADERS.has(h[1].toLowerCase())) {
      const key = h[1].toLowerCase();
      // prefix/suffix keep their spaces ("suffix:  commits" is " commits"); one space after the colon is style.
      meta[key] = key === 'prefix' || key === 'suffix' ? h[2].replace(/^ /, '').replace(/\s+$/, '') : h[2].trim();
      return;
    }
    // Names may be quoted to hold a comma: "Seed, A",Fund,10
    const cells = [...line.matchAll(/\s*(?:"([^"]*)"|([^,]*))\s*(?:,|$)/g)].map((m) => m[1] ?? m[2]);
    // The regex also matches the empty string at the end of the line; drop that phantom cell.
    if (cells.length > 1 && cells[cells.length - 1] === '' && !line.endsWith(',')) cells.pop();
    if (cells.length !== 3) throw new Error(`line ${i + 1}: want "source,target,value", got "${line}"`);
    const [source, target, v] = cells.map((c) => c.trim());
    const value = Number(v);
    if (!source || !target) throw new Error(`line ${i + 1}: source and target must not be empty`);
    if (!Number.isFinite(value) || value <= 0) throw new Error(`line ${i + 1}: value must be a positive number, got "${v}"`);
    if (source === target) throw new Error(`line ${i + 1}: "${source}" flows to itself`);
    flows.push({ source, target, value });
  });
  if (!flows.length) throw new Error('no flows: add lines like "LPs,Fund,100"');
  if (meta.accent && !flows.some((f) => f.source === meta.accent || f.target === meta.accent)) {
    throw new Error(`accent: "${meta.accent}" is not a node in any flow`);
  }
  return { meta, flows };
}


/** Links that touch `name`, in or out. One hop: purple marks one node's flows, not the whole chart. */
const accentSet = (links, name) => new Set(links.filter((l) => l.source.name === name || l.target.name === name));

/**
 * Lay out and draw. `pack` is a theme pack, `t` is 'light' | 'dark'.
 * Both themes get the same geometry (it depends only on the data), which the dual merge needs.
 */
export function sankeyToSvg({ meta, flows }, pack, t) {
  const tok = pack.tokens[t] || pack.tokens.light;
  const ink = pack.mermaid[t].primaryTextColor;
  const bg = pack.pageBg[t];
  const W = 1000, FS = 15, FS_VAL = 13;
  // A word suffix ("commits") gets a space automatically; a unit letter ("M", "k", "%") hugs the number.
  const suffix = /^[A-Za-z]{2,}/.test(meta.suffix ?? '') ? ` ${meta.suffix}` : (meta.suffix ?? '');
  const fmt = (v) => `${meta.prefix ?? ''}${Number.isInteger(v) ? v.toLocaleString('en-US') : +v.toFixed(1)}${suffix}`;

  const names = [...new Set(flows.flatMap((f) => [f.source, f.target]))];
  const nodes = names.map((name) => ({ name }));
  const links = flows.map((f) => ({ source: names.indexOf(f.source), target: names.indexOf(f.target), value: f.value }));

  // Pass 1 finds the columns; the margins then fit the widest first- and last-column label.
  const build = (left, right, H) =>
    d3sankey().nodeId((d) => d.index).nodeWidth(16).nodePadding(22)
      .nodeAlign(sankeyJustify).extent([[left, 56], [W - right, H - 24]])({
        nodes: nodes.map((n) => ({ ...n })), links: links.map((l) => ({ ...l })),
      });
  const probe = build(10, 10, 400);
  const maxDepth = Math.max(...probe.nodes.map((n) => n.depth));
  const labelW = (n) => Math.max(measure(n.name, FS, 600), measure(fmt(n.value), FS_VAL)) + 12;
  const left = Math.max(10, ...probe.nodes.filter((n) => n.depth === 0).map(labelW));
  const right = Math.max(10, ...probe.nodes.filter((n) => n.depth === maxDepth).map(labelW));
  // Middle labels sit right of their node; leave room before the next column's bars.
  const colCount = {};
  probe.nodes.forEach((n) => { colCount[n.depth] = (colCount[n.depth] || 0) + 1; });
  const H = Math.max(380, Math.max(...Object.values(colCount)) * 62 + 90);
  const g = build(left + 12, right + 12, H);

  const hot = meta.accent ? accentSet(g.links, meta.accent) : new Set();
  const bands = g.links.map((l) => {
    const on = hot.has(l);
    const d = `M${l.source.x1},${l.y0}C${(l.source.x1 + l.target.x0) / 2},${l.y0} ${(l.source.x1 + l.target.x0) / 2},${l.y1} ${l.target.x0},${l.y1}`;
    return `<path class="band" d="${d}" fill="none" stroke="${on ? tok.VAR_ACCENT : tok.VAR_MUTED}" stroke-opacity="${on ? 0.55 : 0.4}" stroke-width="${Math.max(l.width, 1).toFixed(2)}"><title>${esc(l.source.name)} → ${esc(l.target.name)}: ${esc(fmt(l.value))}</title></path>`;
  }).join('');

  // Label centres: the node's own centre unless a small neighbour is closer than MIN_PITCH,
  // then nudge apart (down, then back up from the bottom edge). A tick joins a nudged label to its bar.
  const lc = new Map(g.nodes.map((n) => [n, (n.y0 + n.y1) / 2]));
  const cols = {};
  // Group by drawn x, not depth: justify alignment moves dead-end nodes to the last column.
  g.nodes.forEach((n) => (cols[Math.round(n.x0)] ||= []).push(n));
  for (const col of Object.values(cols)) {
    col.sort((a, b) => lc.get(a) - lc.get(b));
    col.forEach((n, i) => { if (i) lc.set(n, Math.max(lc.get(n), lc.get(col[i - 1]) + MIN_PITCH)); });
    const floor = H - 22;
    if (col.length && lc.get(col[col.length - 1]) > floor) {
      lc.set(col[col.length - 1], floor);
      for (let i = col.length - 2; i >= 0; i--) lc.set(col[i], Math.min(lc.get(col[i]), lc.get(col[i + 1]) - MIN_PITCH));
    }
  }
  const touched = new Set([...hot].flatMap((l) => [l.source, l.target]));
  const bars = g.nodes.map((n) => {
    // First column labels sit left of the bar, every other one right of it. Only the last
    // column has clear air on the right; middle labels sit over the bands, hence the halo.
    const firstCol = n.depth === 0;
    const x = firstCol ? n.x0 - 8 : n.x1 + 8;
    const anchor = firstCol ? 'end' : 'start';
    const cy = lc.get(n);
    const ny = (n.y0 + n.y1) / 2;
    const tick = Math.abs(cy - ny) > 10
      ? `<line class="tick" x1="${firstCol ? n.x0 : n.x1}" y1="${ny}" x2="${x + (firstCol ? 4 : -4)}" y2="${cy}" stroke="${tok.VAR_LINE}" stroke-width="1"/>` : '';
    const halo = `stroke="${bg}" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`;
    return `<rect class="bar" x="${n.x0}" y="${n.y0}" width="${n.x1 - n.x0}" height="${Math.max(n.y1 - n.y0, 1)}" fill="${touched.has(n) ? tok.VAR_ACCENT : tok.VAR_INK}"/>` +
      tick + `<g class="lb"><text class="label" x="${x}" y="${cy - 3}" text-anchor="${anchor}" font-size="${FS}" font-weight="600" fill="${ink}" ${halo}>${esc(n.name)}</text>` +
      `<text class="value" x="${x}" y="${cy + 14}" text-anchor="${anchor}" font-size="${FS_VAL}" fill="${tok.VAR_LINE}" ${halo}>${esc(fmt(n.value))}</text></g>`;
  }).join('');

  const title = meta.title
    ? `<text class="title" x="${left + 12}" y="30" font-size="20" font-weight="600" fill="${ink}">${esc(meta.title)}</text>` : '';
  const font = esc(pack.font);
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" font-family="${font}">` +
    `<g class="bands">${bands}</g><g class="nodes">${bars}</g>${title}</svg>`;
}
