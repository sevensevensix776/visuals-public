// Draws category-founder.svg: a 2x2 of the founder (jockey) against the category (horse).
// Run: node matrix.ts   then: infographic render category-founder.json --open
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const HERE = dirname(new URL(import.meta.url).pathname);
const T = JSON.parse(readFileSync(join(HERE, '../../../theme/776.json'), 'utf8'));
const C = T.colors;
const FONT = `${T.font.family}, Helvetica Neue, sans-serif`;

const CW = 1880, CH = 660, LEFT = 84, BOTTOM = 76, GAP = 8;
const gridW = CW - LEFT, gridH = CH - BOTTOM;
const cellW = (gridW - GAP) / 2, cellH = (gridH - GAP) / 2;
const col = [LEFT, LEFT + cellW + GAP], row = [0, cellH + GAP];
const lab = 'font-size="15" letter-spacing="3" font-weight="500"';

function cell(c: 0 | 1, r: 0 | 1, title: string, sub: string, hot = false) {
  const x = col[c], y = row[r];
  return `<rect x="${x}" y="${y}" width="${cellW}" height="${cellH}" fill="${hot ? C.accent : C.panel}"/>` +
    `<text x="${x + 32}" y="${y + 68}" font-size="48" letter-spacing="-2" fill="${C.paper}">${title}</text>` +
    `<text x="${x + 32}" y="${y + 116}" font-size="28" letter-spacing="-.4" fill="${hot ? C.paper : C.body}">${sub}</text>`;
}

// One flame, base centred on (x, y), h tall, with an inner lick.
function flame(x: number, y: number, h: number) {
  const w = h * 0.62;
  const shape = (s: number) => {
    const H = h * s, W = w * s;
    return `M${x},${y} C${x - W * 0.75},${y} ${x - W * 0.7},${y - H * 0.45} ${x - W * 0.2},${y - H * 0.6} ` +
      `C${x - W * 0.25},${y - H * 0.8} ${x - W * 0.05},${y - H * 0.9} ${x + W * 0.1},${y - H} ` +
      `C${x + W * 0.1},${y - H * 0.75} ${x + W * 0.7},${y - H * 0.5} ${x + W * 0.55},${y - H * 0.2} ` +
      `C${x + W * 0.48},${y - H * 0.05} ${x + W * 0.25},${y} ${x},${y} Z`;
  };
  return `<path d="${shape(1)}" fill="${C.ink}" stroke="${C.paper}" stroke-width="3" stroke-linejoin="round"/>` +
    `<path d="${shape(0.45)}" fill="none" stroke="${C.muted}" stroke-width="2.5" stroke-linejoin="round"/>`;
}

const floor = row[1] + cellH - 14;
const flames = [[90, 70], [250, 120], [430, 150], [610, 100], [770, 64]]
  .map(([dx, h]) => flame(col[0] + dx, floor, h));

// Both axes start at the bad/bad corner and point at the good/good corner.
const ox = LEFT - 16, oy = gridH + 16, arrow = 11;
const axes = `<path d="M${ox},${oy} H${CW - 2} M${ox},${oy} V2" stroke="${C.muted}" stroke-width="2.5" fill="none"/>` +
  `<path d="M${CW - arrow - 2},${oy - arrow * 0.6} L${CW},${oy} L${CW - arrow - 2},${oy + arrow * 0.6} Z" fill="${C.muted}"/>` +
  `<path d="M${ox - arrow * 0.6},${arrow + 2} L${ox},0 L${ox + arrow * 0.6},${arrow + 2} Z" fill="${C.muted}"/>`;

const xText = (x: number, anchor: string, fill: string, s: string) =>
  `<text x="${x}" y="${oy + 36}" ${lab} fill="${fill}" text-anchor="${anchor}">${s}</text>`;
const yText = (y: number, anchor: string, fill: string, s: string) =>
  `<text transform="translate(${ox - 22} ${y}) rotate(-90)" ${lab} fill="${fill}" text-anchor="${anchor}">${s}</text>`;

const g = [
  cell(0, 0, 'The pivot', 'Slack started as a video game.'),
  cell(1, 0, 'Back up the truck', 'Google in search.', true),
  cell(0, 1, 'Bonfire', 'Juicero, the $699 Wi-Fi juicer.'),
  cell(1, 1, 'You fund someone else’s win', 'Pets.com died. Chewy won.'),
  ...flames,
  axes,
  xText(LEFT, 'start', C.muted, 'BAD'),
  xText(LEFT + gridW / 2, 'middle', C.lavender, 'CATEGORY'),
  xText(CW - 2, 'end', C.muted, 'GOOD'),
  yText(gridH, 'start', C.muted, 'BAD'),
  yText(gridH / 2, 'middle', C.lavender, 'FOUNDER'),
  yText(0, 'end', C.muted, 'GOOD'),
];
const out = join(HERE, 'category-founder.svg');
writeFileSync(out, `<svg viewBox="0 0 ${CW} ${CH}" width="${CW}" height="${CH}" xmlns="http://www.w3.org/2000/svg" font-family="${FONT}">${g.join('')}</svg>\n`);
console.log(`wrote ${out}`);
