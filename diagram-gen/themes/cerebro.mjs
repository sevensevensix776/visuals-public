/**
 * cerebro — the Console look: cool gray ramp + the brand purple #776bce. Matches
 * a blog and, underneath it, the app's own tokens.
 *
 * PROVENANCE: values mirror cerebro-blog/src/data/palette.ts, which itself reads from
 * cerebro-frontend/src/styles/tailwind.css. Edit there first, then re-sync here.
 *
 * THE CONTRAST RULE, carried over from the blog and inverted for dark:
 *   #776bce on white is ~4.2:1 — a FILL/RULE/MARK colour, not body text.
 *   #3c3776 on white is ~11:1  — the safe colour for links and small text on LIGHT.
 *   On the DARK ground both of those go low-contrast, so the accent lifts to a light
 *   lavender (#9a8fe0 for strokes, #c9c0f5 for text on a tint). Same brand, readable.
 */

// A clean grotesque system stack that stands in for Archivo (the blog's display face).
// It must be a face the render machine actually has — see themes/README.md. To ship
// true Archivo in the SVG we'd embed the woff2 as a data URI; a system stack keeps the
// output self-contained today.
const FONT = '"Helvetica Neue", "Archivo", system-ui, -apple-system, Arial, sans-serif';

export default {
  name: 'cerebro',
  label: 'Console — cool gray + purple #776bce (Cerebro / 776)',
  font: FONT,

  mermaid: {
    light: {
      background: 'transparent',
      primaryColor: '#ffffff', // node fill
      primaryTextColor: '#172032', // gray900 ink
      primaryBorderColor: '#bdbfc4', // gray300 hairline — depth comes from the card shadow
      lineColor: '#868a93', // gray500 edges
      secondaryColor: '#eeecfa', // light lavender tint (accents / classDef)
      tertiaryColor: '#f1f2f3', // gray100
      mainBkg: '#ffffff',
      nodeBorder: '#bdbfc4',
      nodeTextColor: '#172032',
      clusterBkg: '#f1f2f3', // gray100
      clusterBorder: '#d8dadd', // gray200
      titleColor: '#172032',
      edgeLabelBackground: '#fbfbfb', // gray0 ground
    },
    dark: {
      background: 'transparent',
      primaryColor: '#1b1e29', // slotFill — nodes sit a step above the ground
      primaryTextColor: '#f2f3f6',
      primaryBorderColor: '#3a3e4c', // hairDark (dark)
      lineColor: '#878c97', // muted (dark)
      secondaryColor: '#241f3a', // dark lavender tint
      tertiaryColor: '#17191f',
      mainBkg: '#1b1e29',
      nodeBorder: '#3a3e4c',
      nodeTextColor: '#f2f3f6',
      clusterBkg: '#17191f',
      clusterBorder: '#2a2d3a', // hair (dark)
      titleColor: '#f2f3f6',
      edgeLabelBackground: '#14161f', // ground (dark)
    },
  },

  tokens: {
    light: {
      VAR_ACCENT: '#776bce', VAR_ACCENT_TINT: '#eeecfa', VAR_ACCENT_INK: '#3c3776',
      VAR_MUTED: '#a1a5ac', VAR_LINE: '#6b707b', VAR_INK: '#172032', VAR_SURFACE: '#ffffff', VAR_BORDER: '#e3e5ea',
      VAR_BLOCKED: '#ce6b6b', VAR_BLOCKED_TINT: '#f7e7e7',
      // Extras beyond the core set — status hues as the app ships them.
      VAR_OK: '#84b55e', VAR_OK_TINT: '#eef5e7', VAR_WARN: '#ceac6b', VAR_WARN_TINT: '#f8f1e2',
    },
    dark: {
      VAR_ACCENT: '#9a8fe0', VAR_ACCENT_TINT: '#241f3a', VAR_ACCENT_INK: '#c9c0f5',
      VAR_MUTED: '#878c97', VAR_LINE: '#878c97', VAR_INK: '#f2f3f6', VAR_SURFACE: '#1b1e29', VAR_BORDER: '#2c3040',
      VAR_BLOCKED: '#e08a8a', VAR_BLOCKED_TINT: '#33222a',
      VAR_OK: '#9ecb7a', VAR_OK_TINT: '#1e2a19', VAR_WARN: '#dcbd82', VAR_WARN_TINT: '#2c2517',
    },
  },

  pageBg: { light: '#fbfbfb', dark: '#14161f' },
  // Console shadows are cooler and flatter than the warm-paper pack.
  shadow: {
    light: 'drop-shadow(0 1px 1.5px rgba(23,32,50,.06)) drop-shadow(0 6px 16px rgba(23,32,50,.06))',
    dark: 'drop-shadow(0 1px 1px rgba(0,0,0,.5)) drop-shadow(0 7px 18px rgba(0,0,0,.4))',
  },
  // Console uses tight radii (app cards are ~5px), not the pill-round warm look.
  corner: 6,

  // D2 theme ids (`d2 themes`) — approximate; 6 "Grape Soda" leans purple, 200 is dark.
  d2: { light: 6, dark: 200 },
};
