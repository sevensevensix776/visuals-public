/**
 * Theme-pack registry. Add a pack = drop a `<name>.mjs` in this dir (default export of
 * the shape in ./README.md) and register it below. The renderer stays theme-agnostic.
 */
import receipt from './receipt.mjs';
import cerebro from './cerebro.mjs';
import nyc776 from './776nyc.mjs';
import marquee from './marquee.mjs';
import plum from './plum.mjs';
import ledger from './ledger.mjs';

// Insertion order = display order in --list-packs. First entry is the default.
const PACKS = [nyc776, cerebro, receipt, marquee, plum, ledger];

export const DEFAULT_PACK = PACKS[0].name;

const byName = new Map(PACKS.map((p) => [p.name, p]));

/** Load a pack by name. Throws a listing-aware error on an unknown name. */
export function loadPack(name) {
  const pack = byName.get(name);
  if (!pack) {
    const known = PACKS.map((p) => p.name).join(', ');
    throw new Error(`Unknown theme pack "${name}". Available: ${known}.`);
  }
  return pack;
}

export function listPacks() {
  return PACKS.map((p) => ({ name: p.name, label: p.label, default: p.name === DEFAULT_PACK }));
}
