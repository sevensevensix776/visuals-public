/**
 * ledger — navy ink on cream paper with a gold accent. A blog look. Values: --paper, --box, --ink,
 * --muted, --gold, --gold-text (light and dark). Structure copies receipt.mjs.
 */
const FONT =
  'ui-sans-serif, system-ui, -apple-system, "Segoe UI", Helvetica, Arial, sans-serif';

export default {
  name: 'ledger',
  label: 'Navy ink + cream paper + gold',
  font: FONT,

  mermaid: {
    light: {
      background: 'transparent',
      primaryColor: '#fffdf6', // --box
      primaryTextColor: '#072357', // --ink
      primaryBorderColor: '#cfd0c8', // soft navy-tinted warm grey
      lineColor: '#5d6783', // --muted
      secondaryColor: '#f6ecc9', // gold tint (accents / classDef)
      tertiaryColor: '#f1ecda',
      mainBkg: '#fffdf6',
      nodeBorder: '#cfd0c8',
      nodeTextColor: '#072357',
      clusterBkg: '#f1ecda',
      clusterBorder: '#dcdcd2',
      titleColor: '#072357',
      edgeLabelBackground: '#faf7ec', // --paper
    },
    dark: {
      background: 'transparent',
      primaryColor: '#0c1e46', // --box
      primaryTextColor: '#f4efdc', // --ink
      primaryBorderColor: '#2c3a5e',
      lineColor: '#9aa4c2', // --muted
      secondaryColor: '#3a3014', // dark gold tint
      tertiaryColor: '#0a1a3d',
      mainBkg: '#0c1e46',
      nodeBorder: '#2c3a5e',
      nodeTextColor: '#f4efdc',
      clusterBkg: '#0a1a3d',
      clusterBorder: '#1c2c52',
      titleColor: '#f4efdc',
      edgeLabelBackground: '#071432', // --paper
    },
  },

  tokens: {
    light: {
      VAR_ACCENT: '#c99a2a', VAR_ACCENT_TINT: '#f6ecc9', VAR_ACCENT_INK: '#7f5d0c',
      VAR_MUTED: '#8a91a8', VAR_LINE: '#5d6783', VAR_INK: '#072357', VAR_SURFACE: '#fffdf6', VAR_BORDER: '#d6d6cc',
      VAR_BLOCKED: '#a63d40', VAR_BLOCKED_TINT: '#f6e1de',
    },
    dark: {
      VAR_ACCENT: '#e0b445', VAR_ACCENT_TINT: '#3a3014', VAR_ACCENT_INK: '#f0cb6e',
      VAR_MUTED: '#6f7a9c', VAR_LINE: '#9aa4c2', VAR_INK: '#f4efdc', VAR_SURFACE: '#0c1e46', VAR_BORDER: '#2c3a5e',
      VAR_BLOCKED: '#e08585', VAR_BLOCKED_TINT: '#3a1f2a',
    },
  },

  pageBg: { light: '#faf7ec', dark: '#071432' },
  shadow: {
    light: 'drop-shadow(0 1px 1.5px rgba(7,35,87,.08)) drop-shadow(0 7px 18px rgba(7,35,87,.07))',
    dark: 'drop-shadow(0 1px 1px rgba(0,0,0,.45)) drop-shadow(0 7px 18px rgba(0,0,0,.35))',
  },
  corner: 11,

  // Set d2's colour slots exactly, so no numbered d2 theme (101 is orange) leaks into the SVG.
  d2Overrides: {
    light: { N1: '#072357', N2: '#26324f', N3: '#5d6783', N4: '#e9e6d6', N5: '#d6d6cc', N6: '#f1ecda', N7: '#fffdf6',
      B1: '#26324f', B2: '#8a91a8', B3: '#cfd0c8', B4: '#f1ecda', B5: '#f6ecc9', B6: '#fffdf6',
      AA2: '#a63d40', AA4: '#f6ecc9', AA5: '#f1ecda', AB4: '#f1ecda', AB5: '#f6ecc9' },
    dark: { N1: '#f4efdc', N2: '#e2dcc8', N3: '#9aa4c2', N4: '#0c1e46', N5: '#2c3a5e', N6: '#0c1e46', N7: '#071432',
      B1: '#9aa4c2', B2: '#2c3a5e', B3: '#1c2c52', B4: '#0c1e46', B5: '#0a1a3d', B6: '#0c1e46',
      AA2: '#e08585', AA4: '#3a3014', AA5: '#0a1a3d', AB4: '#0c1e46', AB5: '#0a1a3d' },
  },

  // D2 theme ids (`d2 themes`): 1 "Neutral Grey" light, 200 "Dark Mauve" dark; overrides carry the navy and gold.
  d2: { light: 1, dark: 200 },
};
