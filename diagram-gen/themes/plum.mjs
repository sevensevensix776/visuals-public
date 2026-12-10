/**
 * plum — Modern Magic workshop palette (from the Across the Spider-Verse poster): plum night, orange, amber. Flat.
 * condensed headline type (Fjalla One), Inter for labels. Dark is the main mode;
 * light is red on warm white for printed handouts.
 */
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const FONT = '"Fjalla One", Inter, "Helvetica Neue", Helvetica, Arial, sans-serif';
// D2 ignores CSS fonts and falls back to Source Sans unless given a file (--font-*).
// Fjalla One has one weight (OFL, theme/fonts/FjallaOne-OFL.txt), so every slot uses it.
const FJALLA = join(dirname(fileURLToPath(import.meta.url)), '../../theme/fonts/FjallaOne-Regular.ttf');

export default {
  name: 'plum',
  label: 'Plum night + orange + amber, flat (Modern Magic 2026-11)',
  font: FONT,
  d2Fonts: { regular: FJALLA, italic: FJALLA, bold: FJALLA, semibold: FJALLA },

  mermaid: {
    light: {
      background: 'transparent',
      primaryColor: '#F6E6E2', primaryTextColor: '#111111', primaryBorderColor: '#d9d6d2',
      lineColor: '#555555', secondaryColor: '#fde8e7', tertiaryColor: '#f9f9f9',
      mainBkg: '#F6E6E2', nodeBorder: '#d9d6d2', nodeTextColor: '#111111',
      clusterBkg: '#f9f9f9', clusterBorder: '#e6e3df', titleColor: '#111111', edgeLabelBackground: '#f9f9f9',
    },
    dark: {
      background: 'transparent',
      primaryColor: '#24112B', primaryTextColor: '#F6E6E2', primaryBorderColor: '#3A2440',
      lineColor: '#B9A3B8', secondaryColor: '#3A1A12', tertiaryColor: '#2A1410',
      mainBkg: '#24112B', nodeBorder: '#3A2440', nodeTextColor: '#F6E6E2',
      clusterBkg: '#1A0C1E', clusterBorder: '#262626', titleColor: '#F6E6E2', edgeLabelBackground: '#120813',
    },
  },

  tokens: {
    light: {
      VAR_ACCENT: '#d93d3d', VAR_ACCENT_TINT: '#fde8e7', VAR_ACCENT_INK: '#9e2121',
      VAR_MUTED: '#9a9690', VAR_LINE: '#555555', VAR_INK: '#111111', VAR_SURFACE: '#F6E6E2', VAR_BORDER: '#e6e3df',
      VAR_BLOCKED: '#6E5A70', VAR_BLOCKED_TINT: '#eeeeee',
    },
    dark: {
      VAR_ACCENT: '#EC6114', VAR_ACCENT_TINT: '#3A1A12', VAR_ACCENT_INK: '#F4A633',
      VAR_MUTED: '#8E7A8D', VAR_LINE: '#B9A3B8', VAR_INK: '#F6E6E2', VAR_SURFACE: '#24112B', VAR_BORDER: '#3A2440',
      VAR_BLOCKED: '#8a8a8a', VAR_BLOCKED_TINT: '#2A1832',
    },
  },

  pageBg: { light: '#f9f9f9', dark: '#120813' },
  shadow: {
    light: 'drop-shadow(0 1px 1.5px rgba(0,0,0,.06)) drop-shadow(0 6px 16px rgba(0,0,0,.06))',
    dark: 'drop-shadow(0 1px 1px rgba(0,0,0,.6)) drop-shadow(0 6px 16px rgba(0,0,0,.5))',
  },
  corner: 10,

  // Neutral black surfaces (D2 theme 200 alone is navy-mauve, off-look for this pack).
  d2Overrides: {
    light: { N1: '#111111', N2: '#2F1A36', N3: '#6E5A70', N4: '#F6E6E2', N5: '#d9d6d2', N6: '#f2f0ed', N7: '#f9f9f9',
      B1: '#555555', B2: '#9a9690', B3: '#bdb9b3', B4: '#ece9e5', B5: '#f2f0ed', B6: '#f9f9f9',
      AA2: '#d93d3d', AA4: '#f9f9f9', AA5: '#f2f0ed', AB4: '#ece9e5', AB5: '#f2f0ed' },
    dark: { N1: '#F6E6E2', N2: '#EADAD6', N3: '#B9A3B8', N4: '#24112B', N5: '#3A2440', N6: '#24112B', N7: '#120813',
      B1: '#6E5A70', B2: '#3A2440', B3: '#2F1A36', B4: '#24112B', B5: '#1A0C1E', B6: '#24112B',
      AA2: '#EC6114', AA4: '#24112B', AA5: '#1A0C1E', AB4: '#24112B', AB5: '#1A0C1E' },
  },

  // D2 theme ids (`d2 themes`): 1 "Neutral Grey" light, 200 "Dark Mauve" dark; tokens carry the red.
  d2: { light: 1, dark: 200 },
};
