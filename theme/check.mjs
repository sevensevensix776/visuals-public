// Fails if an engine file types a colour in code instead of reading it from the pack
// (theme/776.json or diagram-gen/themes/*). Files come from globs, so a new engine is covered on arrival.
// Run: node theme/check.mjs [extra files...]     (the pre-commit hook runs it)
// A real exception goes in ALLOW below, one entry per file, with the reason. No entry = no exception.
import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..');

const ls = (dir, pick) => (existsSync(join(ROOT, dir)) ? readdirSync(join(ROOT, dir)).filter(pick).map((f) => join(dir, f)) : []);
const rels = [
  ...ls('diagram-gen', (f) => f.endsWith('.mjs') && !f.startsWith('test-')), // every engine, checks, render, dual, native
  'diagram-gen/themes/776nyc.mjs', // the 776 pack must read theme/776.json; the other packs are their own palettes
  'infographic/infographic.ts',
  ...readdirSync(join(ROOT, 'infographic/examples'), { withFileTypes: true })
    .filter((d) => d.isDirectory())
    .flatMap((d) => ls(`infographic/examples/${d.name}`, (f) => /\.(ts|mjs)$/.test(f))),
];

// file -> [{ re, why }]: a line matching `re` is allowed in that file.
const ALLOW = {
  'diagram-gen/checks.mjs': [{ re: /background:#fff/, why: 'neutral white host page for the overflow probe; not a pack colour, never reaches output' }],
  'diagram-gen/preview-inline.mjs': [{ re: /./, why: 'previews a blog\'s own global.css tokens, mirrored on purpose; not the 776 pack' }],
};

const HEX = /#[0-9a-fA-F]{3,8}\b/;
const RGB = /\brgba?\(\s*\d/; // rgb(12,..) typed in code; rgb(${t.x}) is a pack read and passes
const files = [...new Set([...rels.map((f) => join(ROOT, f)), ...process.argv.slice(2)])];
let bad = 0;
for (const f of files) {
  const allow = ALLOW[relative(ROOT, f)] ?? [];
  readFileSync(f, 'utf8').split('\n').forEach((line, i) => {
    const m = line.match(HEX) || line.match(RGB);
    if (m && !allow.some((a) => a.re.test(line))) { bad++; console.log(`${f}:${i + 1}: colour typed in code: ${m[0]}`); }
  });
}
console.log(bad ? `✗ ${bad} typed colours` : `✓ ${files.length} files read their colours from the pack`);
process.exit(bad ? 1 : 0);
