/**
 * dual.mjs — merge a light and a dark render of ONE diagram into ONE SVG that themes itself.
 *
 * WHY (2026-10-05): we shipped two files and a <picture> to swap them. That breaks on any
 * page whose theme is a toggle rather than the OS setting (the <picture> media query only
 * sees the OS), and every embed has to know about two paths. archify ships one SVG that
 * carries both palettes (its serializeSvg, assets/template.html:5976-6173). Same idea here,
 * different mechanics: archify owns its renderer and writes CSS variables from the start;
 * mermaid and d2 bake literal colours, so we DIFF the two renders instead.
 *
 * How: both renders come from the same source and the same fonts, so their element trees
 * match one-for-one and only colour-bearing values differ. Walk both trees in parallel;
 * every value that differs becomes a CSS variable `--dg-N` with a light and a dark value.
 * The light value is the default, then:
 *   @media (prefers-color-scheme: dark)        → dark      (an <img> embed, or a bare page)
 *   [data-theme="light|dark"] on any ancestor  → forced    (an inline embed with a theme toggle)
 *   data-theme on the <svg> itself             → forced
 *
 * Anything that differs and is NOT a colour-like value (a different element, different text,
 * an attribute only one theme has) throws. The caller falls back to two files, because a
 * merge that guessed would ship a diagram that is wrong in one theme and looks fine in the
 * other, which is the theme you happened to check.
 */

/** Presentation attributes that hold paint. Anything else that differs is a structural mismatch. */
const PAINT_ATTRS = ['fill', 'stroke', 'stop-color', 'flood-color', 'lighting-color', 'color', 'opacity', 'fill-opacity', 'stroke-opacity', 'filter'];

export async function mergeThemes(browser, light, dark) {
  const page = await browser.newPage();
  try {
    await page.setContent('<!doctype html><meta charset="utf-8"><body></body>');
    return await page.evaluate(({ light, dark, PAINT_ATTRS }) => {
      // d2 names its ids after a hash that includes the theme (d2-1528493021 vs d2-2987054219).
      // Same diagram, same structure — rename dark's id to light's before comparing.
      const d2Ids = (s) => [...new Set(s.match(/\bd2-\d+\b/g) || [])];
      const [li, di] = [d2Ids(light), d2Ids(dark)];
      if (li.length === 1 && di.length === 1) dark = dark.split(di[0]).join(li[0]);

      const parse = (s, which) => {
        const doc = new DOMParser().parseFromString(s, 'image/svg+xml');
        if (doc.querySelector('parsererror')) throw new Error(`${which} SVG is not well-formed XML`);
        return doc.documentElement;
      };
      const L = parse(light, 'light');
      const D = parse(dark, 'dark');

      const vars = new Map(); // "light\0dark" -> { name, light, dark }
      const varFor = (l, d) => {
        const key = `${l}\u0000${d}`;
        if (!vars.has(key)) vars.set(key, { name: `--dg-${vars.size}`, light: l, dark: d });
        return `var(${vars.get(key).name})`;
      };

      // "a:b;c:d(e;f) !important" -> [[prop, value]], splitting only on top-level semicolons.
      const decls = (text) => {
        const out = [];
        let depth = 0, cur = '';
        for (const ch of text) {
          if (ch === '(') depth++;
          if (ch === ')') depth--;
          if (ch === ';' && depth === 0) { out.push(cur); cur = ''; } else cur += ch;
        }
        out.push(cur);
        return out.map((d) => d.trim()).filter(Boolean).map((d) => {
          const i = d.indexOf(':');
          return [d.slice(0, i).trim(), d.slice(i + 1).trim()];
        });
      };
      const mergeStyleAttr = (a, b, where) => {
        const [da, db] = [decls(a), decls(b)];
        if (da.length !== db.length || da.some(([p], i) => p !== db[i][0])) {
          throw new Error(`style properties differ on ${where}: "${a}" vs "${b}"`);
        }
        return da.map(([p, v], i) => {
          const w = db[i][1];
          if (v === w) return `${p}:${v}`;
          const imp = / !important$/;
          const bang = imp.test(v) ? ' !important' : '';
          return `${p}:${varFor(v.replace(imp, ''), w.replace(imp, ''))}${bang}`;
        }).join(';');
      };

      // <style> blocks: compare rule-by-rule through the CSSOM, var-ify differing properties.
      const mergeSheet = (a, b) => {
        if (a === b) return a;
        const sa = new CSSStyleSheet(); sa.replaceSync(a);
        const sb = new CSSStyleSheet(); sb.replaceSync(b);
        const walk = (ra, rb, where) => {
          if (ra.length !== rb.length) throw new Error(`<style> rule count differs ${where} (${ra.length} vs ${rb.length})`);
          for (let i = 0; i < ra.length; i++) {
            const [x, y] = [ra[i], rb[i]];
            if (x.constructor !== y.constructor) throw new Error(`<style> rule ${i} differs in kind ${where}`);
            if (x instanceof CSSStyleRule) {
              if (x.selectorText !== y.selectorText) throw new Error(`selector differs: ${x.selectorText} vs ${y.selectorText}`);
              const props = [...x.style];
              const propsB = [...y.style];
              if (props.join() !== propsB.join()) throw new Error(`properties differ in "${x.selectorText}"`);
              for (const p of props) {
                const [v, w] = [x.style.getPropertyValue(p), y.style.getPropertyValue(p)];
                if (v !== w) x.style.setProperty(p, varFor(v, w), x.style.getPropertyPriority(p));
              }
              if (x.cssRules?.length) walk(x.cssRules, y.cssRules, `in ${x.selectorText}`);
            } else if (x.cssRules) {
              walk(x.cssRules, y.cssRules, `in ${x.cssText.slice(0, 40)}`);
            } else if (x.cssText !== y.cssText) {
              throw new Error(`non-style rule differs: ${x.cssText.slice(0, 60)}`);
            }
          }
        };
        walk(sa.cssRules, sb.cssRules, 'at top level');
        return [...sa.cssRules].map((r) => r.cssText).join('\n');
      };

      const le = [L, ...L.querySelectorAll('*')];
      const de = [D, ...D.querySelectorAll('*')];
      if (le.length !== de.length) throw new Error(`element count differs (${le.length} vs ${de.length})`);

      // Some ids carry a colour: mermaid makes one arrowhead <marker> per linkStyle stroke and
      // names it after the hex (…pointEnd__b4462f vs …pointEnd__e0876a). The elements still pair
      // up one-for-one, so map dark id → light id and read every dark reference through the
      // map. The marker's own fill then differs like any other paint and becomes a variable.
      const idMap = new Map();
      for (let i = 0; i < le.length; i++) {
        const [x, y] = [le[i].getAttribute('id'), de[i].getAttribute('id')];
        if (x && y && x !== y) idMap.set(y, x);
      }
      const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
      const idRe = idMap.size
        ? new RegExp(`#(${[...idMap.keys()].map(esc).join('|')})(?![\\w-])`, 'g')
        : null;
      const viaMap = (v) => (idRe && v ? v.replace(idRe, (_, id) => `#${idMap.get(id)}`) : v);

      const attrRules = [];
      let tagged = 0;
      for (let i = 0; i < le.length; i++) {
        const [a, b] = [le[i], de[i]];
        const where = `<${a.tagName}> #${i}`;
        if (a.tagName !== b.tagName) throw new Error(`element ${i} is <${a.tagName}> in light, <${b.tagName}> in dark`);
        if (a.tagName.toLowerCase() === 'style') {
          a.textContent = mergeSheet(a.textContent, viaMap(b.textContent));
          continue;
        }
        if (!a.childElementCount && a.textContent !== b.textContent) throw new Error(`text differs in ${where}`);

        const paint = [];
        const names = new Set([...a.getAttributeNames(), ...b.getAttributeNames()]);
        for (const n of names) {
          const va = a.getAttribute(n);
          const vb = n === 'id' && idMap.has(b.getAttribute(n)) ? va : viaMap(b.getAttribute(n));
          if (va === vb) continue;
          if (va === null || vb === null) throw new Error(`attribute ${n} exists in only one theme on ${where}`);
          if (n === 'style') a.setAttribute('style', mergeStyleAttr(va, vb, where));
          else if (PAINT_ATTRS.includes(n)) paint.push(`${n}:${varFor(va, vb)}`);
          else throw new Error(`attribute ${n} differs on ${where}: "${va}" vs "${vb}"`);
        }
        // A presentation attribute loses to EVERY author rule. :where() has zero specificity,
        // so this rule overrides the attribute and still loses to the engine's own CSS — the
        // same cascade position the attribute had. The light value stays in the attribute as
        // the fallback for anything that can't read CSS variables.
        if (paint.length) {
          const tag = `t${tagged++}`;
          a.setAttribute('data-dg', tag);
          attrRules.push(`:where([data-dg="${tag}"]){${paint.join(';')}}`);
        }
      }

      if (!L.id) L.id = 'dg-root';
      const scope = `#${CSS.escape(L.id)}`;
      const block = (which) => [...vars.values()].map((v) => `${v.name}:${v[which]}`).join(';');
      const css = [
        `${scope}{${block('light')}}`,
        `@media (prefers-color-scheme: dark){${scope}{${block('dark')}}}`,
        `[data-theme="light"] ${scope},${scope}[data-theme="light"]{${block('light')}}`,
        `[data-theme="dark"] ${scope},${scope}[data-theme="dark"]{${block('dark')}}`,
        ...attrRules,
      ].join('\n');
      const style = document.createElementNS('http://www.w3.org/2000/svg', 'style');
      style.setAttribute('data-dg', 'themes');
      style.textContent = css;
      L.insertBefore(style, L.firstChild);

      return { svg: new XMLSerializer().serializeToString(L), vars: vars.size, attrs: attrRules.length };
    }, { light, dark, PAINT_ATTRS });
  } finally {
    await page.close();
  }
}
