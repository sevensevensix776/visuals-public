/**
 * 776nyc: the team default. All values live in theme/776.json, the one source for the 776 look.
 * Purple is an accent, not the default border: plain boxes get a grey hairline, and only
 * `class: accent` turns a box or a path purple.
 */
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { fontPath } from '../../theme/fontdir.mjs';

const THEME_DIR = join(dirname(fileURLToPath(import.meta.url)), '../../theme');
const theme = JSON.parse(readFileSync(join(THEME_DIR, '776.json'), 'utf8'));
const font = (file) => fontPath(file); // null when Switzer is not installed

export default {
  name: '776nyc',
  label: '776NYC: ink, paper, purple accent, Switzer (the 776 team default)',
  font: `"${theme.font.family}", ${theme.font.fallback}`,
  ...theme.diagram,
  shadow: { light: 'none', dark: 'none' }, // flat: hairlines and square corners
  corner: 0,
  d2: { light: 0, dark: 200 },
  // Passed to d2 as --font-*, which embeds the type in the SVG so it travels with the file.
  d2Fonts: Object.fromEntries(Object.entries({
    regular: font(theme.font.files.regular),
    italic: font(theme.font.files.italic),
    bold: font(theme.font.files.semibold),
    semibold: font(theme.font.files.semibold),
  }).filter(([, p]) => p)), // d2 uses its own font when Switzer is missing
};
