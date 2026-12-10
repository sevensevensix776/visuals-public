// Draws chart.svg, a horizontal bar chart in the 776 theme. Change ROWS, then:
//   node chart.ts && infographic render chart.json --open
// These numbers are real: image-gen spend by folder, from the spend log on 2026-11-04.
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const ROWS = [['One-off images', 0.63], ['Talk drawings', 0.13], ['Post examples', 0.09], ['Style tests', 0.07]] as const;
const format = (v: number) => `$${v.toFixed(2)}`;

const HERE = dirname(new URL(import.meta.url).pathname);
const T = JSON.parse(readFileSync(join(HERE, '../../../theme/776.json'), 'utf8'));
const W = 1472, BAR_H = 40, GAP = 34, LABEL_W = 280, VALUE_W = 110;
const max = Math.max(...ROWS.map(([, v]) => v)), H = ROWS.length * (BAR_H + GAP) - GAP;
const scale = (W - LABEL_W - VALUE_W) / max;
const text = (x: number, y: number, s: string, fill: string, extra = '') =>
  `<text x="${x}" y="${y}" font-size="24" fill="${fill}" dominant-baseline="middle" ${extra}>${s}</text>`;
const body = ROWS.map(([label, v], i) => {
  const y = i * (BAR_H + GAP), w = Math.max(2, v * scale), mid = y + BAR_H / 2;
  return text(0, mid, label, T.colors.paper)
    + `<rect x="${LABEL_W}" y="${y}" width="${w.toFixed(1)}" height="${BAR_H}" fill="${T.colors.accent}"/>`
    + text(LABEL_W + w + 16, mid, format(v), T.colors.paper, 'font-weight="500"');
}).join('');
writeFileSync(join(HERE, 'chart.svg'), `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" xmlns="http://www.w3.org/2000/svg" font-family="${T.font.family}, Helvetica Neue, sans-serif">${body}</svg>\n`);
console.log('✓ chart.svg');
