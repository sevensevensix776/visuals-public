/**
 * Where the Switzer font files are. They are not in this repo (the licence does not allow redistributing them).
 * Search order: $VISUALS_FONT_DIR (when set it is the only place), then theme/fonts, then ~/Library/Fonts.
 * fontPath(file) returns the full path of a font file, or null when none of those folders has it.
 * Every tool treats null as "use the system font" and carries on.
 */
import { existsSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const REPO_FONTS = fileURLToPath(new URL('./fonts/', import.meta.url));

export function fontDirs() {
  const env = process.env.VISUALS_FONT_DIR;
  return env !== undefined ? [env] : [REPO_FONTS, join(homedir(), 'Library', 'Fonts')];
}

export function fontPath(file) {
  for (const d of fontDirs()) {
    const p = join(d, file);
    if (existsSync(p)) return p;
  }
  return null;
}
