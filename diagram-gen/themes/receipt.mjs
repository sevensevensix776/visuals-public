/**
 * receipt: warm paper, ink, and an orange accent. The original diagram-gen look,
 * extracted verbatim from render.mjs when theming became pluggable; values are unchanged,
 * so existing diagrams render identically.
 */
const FONT =
  'ui-sans-serif, system-ui, -apple-system, "Segoe UI", Helvetica, Arial, sans-serif';

export default {
  name: 'receipt',
  label: 'Warm paper + ink + orange (the original look)',
  font: FONT,

  mermaid: {
    light: {
      background: 'transparent',
      primaryColor: '#ffffff',
      primaryTextColor: '#121216', // ink
      primaryBorderColor: '#c4bcac', // soft warm border; depth comes from the card shadow
      lineColor: '#6e6e7a', // muted gray edges
      secondaryColor: '#ffedd5', // orange-50 tint (accents / classDef)
      tertiaryColor: '#fef3e2',
      mainBkg: '#ffffff',
      nodeBorder: '#c4bcac',
      nodeTextColor: '#121216',
      clusterBkg: '#f3efe9',
      clusterBorder: '#e2dfd9',
      titleColor: '#121216',
      edgeLabelBackground: '#fdfbf8',
    },
    dark: {
      background: 'transparent',
      primaryColor: '#1a1a20',
      primaryTextColor: '#f0f0f5',
      primaryBorderColor: '#423c30', // soft warm border to match the light theme
      lineColor: '#9494a0',
      secondaryColor: '#3a2416', // dark orange tint
      tertiaryColor: '#241a12',
      mainBkg: '#1a1a20',
      nodeBorder: '#423c30',
      nodeTextColor: '#f0f0f5',
      clusterBkg: '#17171c',
      clusterBorder: '#2c2c35',
      titleColor: '#f0f0f5',
      edgeLabelBackground: '#0f0f12',
    },
  },

  tokens: {
    light: {
      VAR_ACCENT: '#ea580c', VAR_ACCENT_TINT: '#fff3e9', VAR_ACCENT_INK: '#9a3412',
      VAR_MUTED: '#a8a29a', VAR_LINE: '#78716c', VAR_INK: '#121216', VAR_SURFACE: '#ffffff', VAR_BORDER: '#e7e5e2',
      VAR_BLOCKED: '#b4462f', VAR_BLOCKED_TINT: '#fbe8e2',
    },
    dark: {
      VAR_ACCENT: '#fb923c', VAR_ACCENT_TINT: '#3a2416', VAR_ACCENT_INK: '#fdba74',
      VAR_MUTED: '#8a857c', VAR_LINE: '#a8a29a', VAR_INK: '#f0f0f5', VAR_SURFACE: '#1a1a20', VAR_BORDER: '#2e2e36',
      VAR_BLOCKED: '#e0876a', VAR_BLOCKED_TINT: '#3a201a',
    },
  },

  pageBg: { light: '#fdfbf8', dark: '#0f0f12' },
  shadow: {
    light: 'drop-shadow(0 1px 1.5px rgba(80,60,30,.08)) drop-shadow(0 7px 18px rgba(80,60,30,.07))',
    dark: 'drop-shadow(0 1px 1px rgba(0,0,0,.45)) drop-shadow(0 7px 18px rgba(0,0,0,.35))',
  },
  corner: 11,

  // D2 theme ids (`d2 themes`). 101 "Orange Creamsicle" is the closest match to the accent.
  d2: { light: 101, dark: 200 },
};
