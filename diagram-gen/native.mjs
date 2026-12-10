/**
 * native.mjs — the engines that draw their own SVG from a small text format, no mermaid or d2.
 * Each one: file extension, parse(text), toSvg(data, pack, theme), check(browser, svg).
 * render.mjs picks one by `--engine` or by extension; add a type = add one entry here.
 */
import { runSankeyChecks, runQuadChecks, runNativeChecks } from './checks.mjs';
import { parseSankey, sankeyToSvg } from './sankey.mjs';
import { parseQuad, quadToSvg } from './quad.mjs';
import { parseWaterfall, waterfallToSvg } from './waterfall.mjs';
import { parseHeatmap, heatmapToSvg } from './heatmap.mjs';
import { parseArch, archToSvg } from './arch.mjs';

export const NATIVE = {
  sankey: { ext: '.sankey', parse: parseSankey, toSvg: sankeyToSvg, check: runSankeyChecks },
  quad: { ext: '.quad', parse: parseQuad, toSvg: quadToSvg, check: runQuadChecks },
  waterfall: { ext: '.waterfall', parse: parseWaterfall, toSvg: waterfallToSvg, check: (b, s) => runNativeChecks(b, s, { shapes: 'rect.bar' }) },
  heatmap: { ext: '.heatmap', parse: parseHeatmap, toSvg: heatmapToSvg, check: (b, s) => runNativeChecks(b, s, { shapes: 'rect.cell' }) },
  arch: { ext: '.arch', parse: parseArch, toSvg: archToSvg, check: (b, s) => runNativeChecks(b, s, { shapes: 'rect.card' }) },
};
export const NATIVE_BY_EXT = Object.fromEntries(Object.entries(NATIVE).map(([k, v]) => [v.ext, k]));
