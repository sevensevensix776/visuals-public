/**
 * marquee — black stage, signal red, white type. A film-studio poster look:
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
  name: 'marquee',
  label: 'Black + signal red + condensed type (studio poster)',
  font: FONT,
  d2Fonts: { regular: FJALLA, italic: FJALLA, bold: FJALLA, semibold: FJALLA },

  mermaid: {
    light: {
      background: 'transparent',
      primaryColor: '#ffffff', primaryTextColor: '#111111', primaryBorderColor: '#d9d6d2',
      lineColor: '#555555', secondaryColor: '#fde8e7', tertiaryColor: '#f9f9f9',
      mainBkg: '#ffffff', nodeBorder: '#d9d6d2', nodeTextColor: '#111111',
      clusterBkg: '#f9f9f9', clusterBorder: '#e6e3df', titleColor: '#111111', edgeLabelBackground: '#f9f9f9',
    },
    dark: {
      background: 'transparent',
      primaryColor: '#141414', primaryTextColor: '#ffffff', primaryBorderColor: '#2e2e2e',
      lineColor: '#9a9a9a', secondaryColor: '#3a1110', tertiaryColor: '#1c0d0c',
      mainBkg: '#141414', nodeBorder: '#2e2e2e', nodeTextColor: '#ffffff',
      clusterBkg: '#0b0b0c', clusterBorder: '#262626', titleColor: '#ffffff', edgeLabelBackground: '#030305',
    },
  },

  tokens: {
    light: {
      VAR_ACCENT: '#d93d3d', VAR_ACCENT_TINT: '#fde8e7', VAR_ACCENT_INK: '#9e2121',
      VAR_MUTED: '#9a9690', VAR_LINE: '#555555', VAR_INK: '#111111', VAR_SURFACE: '#ffffff', VAR_BORDER: '#e6e3df',
      VAR_BLOCKED: '#6b6b6b', VAR_BLOCKED_TINT: '#eeeeee',
    },
    dark: {
      VAR_ACCENT: '#e8403b', VAR_ACCENT_TINT: '#3a1110', VAR_ACCENT_INK: '#ff8a85',
      VAR_MUTED: '#7a7a7a', VAR_LINE: '#9a9a9a', VAR_INK: '#ffffff', VAR_SURFACE: '#141414', VAR_BORDER: '#2e2e2e',
      VAR_BLOCKED: '#8a8a8a', VAR_BLOCKED_TINT: '#222222',
    },
  },

  pageBg: { light: '#f9f9f9', dark: '#030305' },
  shadow: {
    light: 'drop-shadow(0 1px 1.5px rgba(0,0,0,.06)) drop-shadow(0 6px 16px rgba(0,0,0,.06))',
    dark: 'drop-shadow(0 1px 1px rgba(0,0,0,.6)) drop-shadow(0 6px 16px rgba(0,0,0,.5))',
  },
  corner: 10,

  // Neutral black surfaces (D2 theme 200 alone is navy-mauve, off-look for this pack).
  d2Overrides: {
    light: { N1: '#111111', N2: '#2a2a2a', N3: '#6b6b6b', N4: '#ffffff', N5: '#d9d6d2', N6: '#f2f0ed', N7: '#f9f9f9',
      B1: '#555555', B2: '#9a9690', B3: '#bdb9b3', B4: '#ece9e5', B5: '#f2f0ed', B6: '#f9f9f9',
      AA2: '#d93d3d', AA4: '#f9f9f9', AA5: '#f2f0ed', AB4: '#ece9e5', AB5: '#f2f0ed' },
    dark: { N1: '#ffffff', N2: '#e6e6e6', N3: '#9a9a9a', N4: '#141414', N5: '#3a3a3a', N6: '#141414', N7: '#030305',
      B1: '#6b6b6b', B2: '#3a3a3a', B3: '#2a2a2a', B4: '#141414', B5: '#0e0e0f', B6: '#141414',
      AA2: '#e8403b', AA4: '#141414', AA5: '#0e0e0f', AB4: '#141414', AB5: '#0e0e0f' },
  },

  // D2 theme ids (`d2 themes`): 1 "Neutral Grey" light, 200 "Dark Mauve" dark; tokens carry the red.
  d2: { light: 1, dark: 200 },
};
