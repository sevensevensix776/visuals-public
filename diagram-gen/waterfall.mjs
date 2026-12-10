/**
 * waterfall.mjs — a `.waterfall` file to a themed bridge chart (light + dark from the pack).
 *
 * Input:
 *   title: Cash, start of year to end
 *   prefix: $        suffix: M
 *   Cash at start, 100     first line: the start total (unsigned)
 *   Burn, -60              signed lines are steps: + purple, - grey
 *   Raise, +80
 *   = Cash at end          a subtotal or end bar. Its height is the running sum, never typed.
 * Quote a label that holds a comma.
 */
import { esc, wrap } from './core.mjs';
const HEADERS = new Set(['title', 'prefix', 'suffix']);

export function parseWaterfall(text) {
  const meta = {};
  const rows = [];
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    const h = raw.match(/^\s*([a-z]+):(.*)$/i);
    if (h && HEADERS.has(h[1].toLowerCase())) {
      const key = h[1].toLowerCase();
      meta[key] = key === 'title' ? h[2].trim() : h[2].replace(/^ /, '').replace(/\s+$/, '');
      return;
    }
    if (line.startsWith('=')) {
      const label = line.slice(1).trim();
      if (!label) throw new Error(`line ${i + 1}: "=" needs a label, like "= Cash at end"`);
      if (!rows.length) throw new Error(`line ${i + 1}: a total needs a start line before it`);
      rows.push({ kind: 'total', label });
      return;
    }
    const cells = [...line.matchAll(/\s*(?:"([^"]*)"|([^,]*))\s*(?:,|$)/g)].map((m) => m[1] ?? m[2]);
    if (cells.length > 1 && cells[cells.length - 1] === '' && !line.endsWith(',')) cells.pop();
    if (cells.length !== 2) throw new Error(`line ${i + 1}: want "label, value", got "${line}"`);
    const label = cells[0].trim();
    const v = cells[1].trim();
    const value = Number(v);
    if (!label) throw new Error(`line ${i + 1}: label is empty`);
    if (v === '' || !Number.isFinite(value)) throw new Error(`line ${i + 1}: value must be a number, got "${v}"`);
    const signed = /^[+-]/.test(v);
    if (!rows.length) {
      if (signed) throw new Error(`line ${i + 1}: the start total takes no sign, got "${v}"`);
      rows.push({ kind: 'start', label, value });
    } else {
      if (!signed) throw new Error(`line ${i + 1}: a step needs a sign ("+${v}" or "-${v}"), got "${v}"`);
      rows.push({ kind: 'step', label, value });
    }
  });
  if (rows.length < 2) throw new Error('want a start line and at least one step, like "Cash at start, 100" then "Burn, -60"');
  return { meta, rows };
}


export function waterfallToSvg({ meta, rows }, pack, t) {
  const tok = pack.tokens[t] || pack.tokens.light;
  const ink = pack.mermaid[t].primaryTextColor;
  const bg = pack.pageBg[t];
  const W = 1000, FS = 14;
  const P = { l: 40, r: 960, t: 90 };
  const num = (v) => (Number.isInteger(v) ? Math.abs(v).toLocaleString('en-US') : String(+Math.abs(v).toFixed(1)));
  const money = (v, signed) => `${v < 0 ? '-' : signed ? '+' : ''}${meta.prefix ?? ''}${num(v)}${/^[A-Za-z]{2,}/.test(meta.suffix ?? '') ? ` ${meta.suffix}` : (meta.suffix ?? '')}`;

  // Running sum: every bar gets [from, to]. Totals always stand on zero.
  let run = 0;
  const bars = rows.map((r) => {
    if (r.kind === 'start') { run = r.value; return { ...r, from: 0, to: run, shown: run }; }
    if (r.kind === 'total') return { ...r, from: 0, to: run, shown: run };
    const from = run; run += r.value;
    return { ...r, from, to: run, shown: r.value };
  });
  const levels = bars.flatMap((b) => [b.from, b.to]).concat(0);
  const lo = Math.min(...levels), hi = Math.max(...levels);
  const colW = (P.r - P.l) / bars.length;
  const bw = Math.min(colW * 0.62, 120);
  const catLines = bars.map((b) => wrap(b.label, colW - 12, FS));
  const catH = Math.max(...catLines.map((l) => l.length)) * 18;
  const plotB = 90 + 380;
  const H = plotB + 24 + catH + 40;
  const pad = (hi - lo) * 0.08 || 1; // headroom for the value labels above the tallest bar
  const y = (v) => plotB - ((v - lo) / (hi - lo + pad)) * (plotB - P.t);

  const halo = `stroke="${bg}" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`;
  const out = [];
  bars.forEach((b, i) => {
    const x = P.l + colW * i + (colW - bw) / 2;
    const top = Math.min(y(b.from), y(b.to)), bot = Math.max(y(b.from), y(b.to));
    const h = Math.max(bot - top, 2);
    const fill = b.kind === 'step' ? (b.value >= 0 ? tok.VAR_ACCENT : tok.VAR_MUTED) : tok.VAR_INK;
    out.push(`<rect class="bar" x="${x.toFixed(1)}" y="${top.toFixed(1)}" width="${bw.toFixed(1)}" height="${h.toFixed(1)}" fill="${fill}"/>`);
    // Connector: from this bar's closing level to the next bar's opening level (same y).
    if (i < bars.length - 1) {
      const yy = y(b.to).toFixed(1);
      out.push(`<line class="conn" x1="${(x + bw).toFixed(1)}" y1="${yy}" x2="${(P.l + colW * (i + 1) + (colW - bw) / 2).toFixed(1)}" y2="${yy}" stroke="${tok.VAR_LINE}" stroke-width="1"/>`);
    }
    const label = money(b.shown, b.kind === 'step');
    const hot = b.kind === 'step' && b.value >= 0;
    out.push(`<g class="lb"><text class="val" x="${(x + bw / 2).toFixed(1)}" y="${(top - 9).toFixed(1)}" text-anchor="middle" font-size="15" font-weight="600" fill="${hot ? tok.VAR_ACCENT_INK : ink}" ${halo}>${esc(label)}</text></g>`);
    const cy0 = plotB + 26;
    out.push(`<g class="lb"><text class="cat" x="${(P.l + colW * i + colW / 2).toFixed(1)}" y="${cy0}" text-anchor="middle" font-size="${FS}" fill="${tok.VAR_LINE}">` +
      catLines[i].map((ln, k) => `<tspan x="${(P.l + colW * i + colW / 2).toFixed(1)}" dy="${k ? 18 : 0}">${esc(ln)}</tspan>`).join('') + '</text></g>');
  });
  const axisY = y(0).toFixed(1);
  const title = meta.title ? `<text class="title" x="${P.l}" y="44" font-size="22" font-weight="600" fill="${ink}">${esc(meta.title)}</text>` : '';
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" font-family="${esc(pack.font)}">` +
    `<line x1="${P.l}" y1="${axisY}" x2="${P.r}" y2="${axisY}" stroke="${tok.VAR_MUTED}" stroke-width="1"/>` +
    out.join('') + title + '</svg>';
}
