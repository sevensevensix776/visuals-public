// Draws ai-meander.svg: two routes from Idea to Shipped. Each dot is one hour of work.
// The AI route wanders (long steps, few dots); the methodical route is straight (short steps, many dots).
// Run: node path.ts   then: infographic render ai-meander.json --open
// Edit AI_HOURS / SLOW_HOURS or the RAW points to change the story.
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const AI_HOURS = 8, SLOW_HOURS = 24;
const HERE = dirname(new URL(import.meta.url).pathname);
const T = JSON.parse(readFileSync(join(HERE, '../../../theme/776.json'), 'utf8'));
const C = { ink: T.colors.ink, paper: T.colors.paper, muted: T.colors.muted, sun: T.colors.accent, lav: T.colors.lavender };
const FONT = `${T.font.family}, Helvetica Neue, sans-serif`;
const CW = 1472, CH = 470;
type P = [number, number];
const START: P = [40, 410], GOAL: P = [1420, 410];

// Route drawn in a 1260x350 sketch frame (start 170,560 -> goal 1430,560), mapped into the chart box.
const RAW: P[] = [[170, 560], [300, 330], [480, 250], [600, 400], [520, 470], [430, 380], [560, 270], [760, 210],
  [900, 330], [820, 430], [980, 470], [1100, 300], [1240, 230], [1330, 380], [1200, 450], [1320, 520], [1430, 560]];
const sx = (GOAL[0] - START[0]) / 1260, sy = 360 / 350;
const wander: P[] = RAW.map(([x, y]) => [START[0] + (x - 170) * sx, START[1] - (560 - y) * sy]);

function catmull(pts: P[], n = 40): P[] {
  const p = [pts[0], ...pts, pts[pts.length - 1]], out: P[] = [];
  for (let i = 1; i < p.length - 2; i++) {
    const [p0, p1, p2, p3] = [p[i - 1], p[i], p[i + 1], p[i + 2]];
    for (let k = 0; k < n; k++) {
      const t = k / n, t2 = t * t, t3 = t2 * t;
      const f = (j: 0 | 1) => 0.5 * (2 * p1[j] + (-p0[j] + p2[j]) * t + (2 * p0[j] - 5 * p1[j] + 4 * p2[j] - p3[j]) * t2
        + (-p0[j] + 3 * p1[j] - 3 * p2[j] + p3[j]) * t3);
      out.push([f(0), f(1)]);
    }
  }
  return [...out, pts[pts.length - 1]];
}

// Points at equal distance along the line: equal time if the pace is constant.
function sample(poly: P[], count: number): P[] {
  const seg = poly.slice(1).map((b, i) => Math.hypot(b[0] - poly[i][0], b[1] - poly[i][1]));
  const total = seg.reduce((a, b) => a + b, 0), pts: P[] = [];
  let acc = 0, i = 0;
  for (let k = 0; k <= count; k++) {
    const target = (total * k) / count;
    while (i < seg.length - 1 && acc + seg[i] < target) acc += seg[i++];
    const f = seg[i] ? (target - acc) / seg[i] : 0, a = poly[i], b = poly[i + 1];
    pts.push([a[0] + (b[0] - a[0]) * f, a[1] + (b[1] - a[1]) * f]);
  }
  return pts;
}

const d = (poly: P[]) => 'M' + poly.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' L');
const ai = catmull(wander);
const lab = 'font-size="15" letter-spacing="3" font-weight="500"';
const g: string[] = [
  `<path d="${d([START, GOAL])}" stroke="${C.muted}" stroke-width="3" fill="none" stroke-linecap="round"/>`,
  ...sample([START, GOAL], SLOW_HOURS).slice(1, -1).map(([x, y]) => `<circle cx="${x.toFixed(1)}" cy="${y}" r="6" fill="${C.ink}" stroke="${C.muted}" stroke-width="2.5"/>`),
  `<path d="${d(ai)}" stroke="${C.sun}" stroke-width="5" fill="none" stroke-linecap="round" stroke-linejoin="round"/>`,
  ...sample(ai, AI_HOURS).slice(1, -1).map(([x, y]) => `<circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="10" fill="${C.lav}" stroke="${C.ink}" stroke-width="3"/>`),
  `<circle cx="${START[0]}" cy="${START[1]}" r="16" fill="${C.paper}"/>`,
  `<circle cx="${GOAL[0]}" cy="${GOAL[1]}" r="22" fill="none" stroke="${C.paper}" stroke-width="4"/>`,
  `<circle cx="${GOAL[0]}" cy="${GOAL[1]}" r="9" fill="${C.sun}"/>`,
  `<text x="${START[0]}" y="${START[1] + 50}" ${lab} fill="${C.paper}">IDEA</text>`,
  `<text x="${GOAL[0] + 22}" y="${GOAL[1] + 56}" ${lab} fill="${C.paper}" text-anchor="end">SHIPPED</text>`,
  `<text x="650" y="20" ${lab} fill="${C.lav}">TRY IT THIS WAY</text>`,
  `<text x="245" y="290" ${lab} fill="${C.lav}">DEAD END</text>`,
  `<text x="1150" y="42" ${lab} fill="${C.lav}">TANGENT</text>`,
];
const svg = `<svg viewBox="0 0 ${CW} ${CH}" width="${CW}" height="${CH}" xmlns="http://www.w3.org/2000/svg" font-family="${FONT}">${g.join('')}</svg>\n`;
const out = join(HERE, 'ai-meander.svg');
writeFileSync(out, svg);
console.log(`✓ ${out}`);
