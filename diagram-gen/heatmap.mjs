/**
 * heatmap.mjs — a `.heatmap` file to a themed GitHub-style calendar (light + dark from the pack).
 *
 * Input:
 *   title: Commits per day, Q1
 *   unit: commits                  (names the value in tooltips and the legend)
 *   note: Source: made-up data     (optional footer)
 *   2026-01-05, 12                 one line per day: YYYY-MM-DD, value
 * The grid runs Monday to Sunday down, weeks across, from the first to the last date given.
 * A day with no line is an EMPTY cell (hollow), not a zero. Span: at most 366 days.
 */
import { esc, measure, wrap } from './core.mjs';
const HEADERS = new Set(['title', 'unit', 'note']);
const DAY = 86400000;
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

// Dates are handled as UTC midnights so a daylight-saving change never shifts a day.
const parseDate = (s) => {
  const m = s.match(/^(\d{4})-(\d{2})-(\d{2})$/);
  if (!m) return NaN;
  const d = Date.UTC(+m[1], +m[2] - 1, +m[3]);
  return new Date(d).getUTCDate() === +m[3] ? d : NaN; // rejects 2026-02-30
};
const iso = (d) => new Date(d).toISOString().slice(0, 10);

export function parseHeatmap(text) {
  const meta = {};
  const days = new Map();
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    const h = line.match(/^([a-z]+):\s*(.*)$/i);
    if (h && HEADERS.has(h[1].toLowerCase())) { meta[h[1].toLowerCase()] = h[2].trim(); return; }
    const cells = line.split(',').map((c) => c.trim());
    if (cells.length !== 2) throw new Error(`line ${i + 1}: want "YYYY-MM-DD, value", got "${line}"`);
    const d = parseDate(cells[0]);
    if (Number.isNaN(d)) throw new Error(`line ${i + 1}: "${cells[0]}" is not a date (use YYYY-MM-DD)`);
    const value = Number(cells[1]);
    if (cells[1] === '' || !Number.isFinite(value) || value < 0) throw new Error(`line ${i + 1}: value must be a number of 0 or more, got "${cells[1]}"`);
    if (days.has(d)) throw new Error(`line ${i + 1}: ${cells[0]} appears twice`);
    days.set(d, value);
  });
  if (!days.size) throw new Error('no days: add lines like "2026-01-05, 12"');
  const keys = [...days.keys()];
  const span = (Math.max(...keys) - Math.min(...keys)) / DAY + 1;
  if (span > 366) throw new Error(`the dates span ${span} days; the most is 366`);
  return { meta, days };
}

const hex = (c) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16));
const mix = (a, b, k) => '#' + hex(a).map((v, i) => Math.round(v + (hex(b)[i] - v) * k).toString(16).padStart(2, '0')).join('');

export function heatmapToSvg({ meta, days }, pack, t) {
  const tok = pack.tokens[t] || pack.tokens.light;
  const ink = pack.mermaid[t].primaryTextColor;
  const keys = [...days.keys()];
  const first = Math.min(...keys), last = Math.max(...keys);
  const dow = (d) => (new Date(d).getUTCDay() + 6) % 7; // Monday = 0
  const gridStart = first - dow(first) * DAY;
  const weeks = Math.floor((last - gridStart) / DAY / 7) + 1;
  const L = 70, R = 40, TOP = 120;
  const max = Math.max(...days.values());
  const unit = meta.unit ? ` ${meta.unit}` : '';
  const moreText = `More (peak ${max.toLocaleString('en-US')}${unit})`;
  // The canvas follows the grid: cells grow up to CAP for a short span, and shrink to fit 1000px
  // for a full year (53 columns gives the same 16.8px as before). A floor keeps the title and
  // legend inside the canvas.
  const CAP = 44, MAX_W = 1000;
  const pitch = Math.min(CAP, (MAX_W - L - R) / weeks);
  const legendW = 22 + measure('No data', 13) + 28 + measure('Less', 13) + 10 + 5 * 18 + 6 + measure(moreText, 13);
  const titleW = meta.title ? measure(meta.title, 22, 600) * 1.08 : 0;
  const W = Math.round(Math.min(MAX_W, Math.max(L + weeks * pitch + R, L + Math.max(legendW, titleW) + R, 480)));
  const cell = pitch - 3;
  const level = (v) => (v <= 0 || max <= 0 ? 0 : 1 + Math.min(3, Math.floor((v / max) * 4 - 1e-9)));
  const steps = [0, 0.25, 0.5, 0.75, 1].map((k) => mix(tok.VAR_SURFACE, tok.VAR_ACCENT, k));
  const edge = `stroke="${tok.VAR_MUTED}" stroke-opacity="0.3" stroke-width="1"`;

  const parts = [];
  for (let d = first; d <= last; d += DAY) {
    const col = Math.floor((d - gridStart) / DAY / 7), row = dow(d);
    const x = L + col * pitch, y = TOP + row * pitch;
    const has = days.has(d);
    const fill = has ? steps[level(days.get(d))] : 'none';
    parts.push(`<rect class="cell" x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${cell.toFixed(1)}" height="${cell.toFixed(1)}" fill="${fill}" ${edge}><title>${iso(d)}: ${has ? `${days.get(d)}${esc(unit)}` : 'no data'}</title></rect>`);
  }
  // Month label over the week that holds the 1st (or the first day shown). Skip one that would
  // sit under 3 columns from the previous label, so two months never print on top of each other.
  let lastCol = -9;
  const months = [];
  for (let d = first; d <= last; d += DAY) {
    const dt = new Date(d);
    if (dt.getUTCDate() !== 1 && d !== first) continue;
    const col = Math.floor((d - gridStart) / DAY / 7);
    months.push({ col, name: MONTHS[dt.getUTCMonth()], isFirst: d === first && dt.getUTCDate() !== 1 });
  }
  // A partial first month yields to the next month's label when they would collide.
  const shown = months.filter((m, i) => !(m.isFirst && months[i + 1] && months[i + 1].col - m.col < 3));
  for (const m of shown) {
    if (m.col - lastCol < 3) continue;
    lastCol = m.col;
    parts.push(`<text class="chk" x="${(L + m.col * pitch).toFixed(1)}" y="${TOP - 10}" font-size="13" fill="${tok.VAR_LINE}">${m.name}</text>`);
  }
  [[0, 'Mon'], [2, 'Wed'], [4, 'Fri']].forEach(([row, s]) =>
    parts.push(`<text class="chk" x="${L - 10}" y="${(TOP + row * pitch + cell * 0.75).toFixed(1)}" text-anchor="end" font-size="13" fill="${tok.VAR_LINE}">${s}</text>`));

  // Legend, under the grid: hollow = no data, then the five steps.
  const gridB = TOP + 7 * pitch;
  const ly = gridB + 34;
  let lx = L;
  parts.push(`<rect class="swatch" x="${lx}" y="${ly - 12}" width="14" height="14" fill="none" ${edge}/>`);
  parts.push(`<text class="chk" x="${lx + 22}" y="${ly}" font-size="13" fill="${tok.VAR_LINE}">No data</text>`);
  lx += 22 + measure('No data', 13) + 28;
  parts.push(`<text class="chk" x="${lx}" y="${ly}" font-size="13" fill="${tok.VAR_LINE}">Less</text>`);
  lx += measure('Less', 13) + 10;
  steps.forEach((c, i) => parts.push(`<rect class="swatch" x="${lx + i * 18}" y="${ly - 12}" width="14" height="14" fill="${c}" ${edge}/>`));
  lx += 5 * 18 + 6;
  parts.push(`<text class="chk" x="${lx}" y="${ly}" font-size="13" fill="${tok.VAR_LINE}">${esc(moreText)}</text>`);

  let H = ly + 36;
  if (meta.note) {
    const lines = wrap(meta.note, W - L - R, 13);
    lines.forEach((ln, i) => parts.push(`<text class="chk" x="${L}" y="${ly + 40 + i * 20}" font-size="13" fill="${tok.VAR_LINE}">${esc(ln)}</text>`));
    H = ly + 50 + lines.length * 20;
  }
  const title = meta.title ? `<text class="title chk" x="${L}" y="48" font-size="22" font-weight="600" fill="${ink}">${esc(meta.title)}</text>` : '';
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" font-family="${esc(pack.font)}">${parts.join('')}${title}</svg>`;
}
