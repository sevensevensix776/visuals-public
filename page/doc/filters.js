(function () {
  var bar = document.querySelector('.fbar');
  var blocks = [].slice.call(document.querySelectorAll('.fb'));
  if (!blocks.length) return;
  var cubes = {}, hist = {};
  [].forEach.call(document.querySelectorAll('script.cube'), function (s) {
    var d = JSON.parse(s.textContent), ix = {};
    d.columns.forEach(function (c, i) { ix[c] = i; });
    d.ix = ix;
    // "history" rows are older days of the same query (the daily rollup): kept apart, used for deltas and strips.
    (s.getAttribute('data-role') === 'history' ? hist : cubes)[s.getAttribute('data-q')] = d;
  });
  var cfg = bar ? JSON.parse(bar.getAttribute('data-cfg')) : [];
  var state = {};
  var params = new URLSearchParams(location.search);

  function distinct(col) {
    var seen = {}, out = [];
    Object.keys(cubes).forEach(function (q) {
      var c = cubes[q], i = c.ix[col];
      if (i === undefined) return;
      c.rows.forEach(function (r) { var v = String(r[i]); if (!seen[v]) { seen[v] = 1; out.push(v); } });
    });
    return out.sort(function (a, b) { return a.toLowerCase() < b.toLowerCase() ? -1 : 1; });
  }
  // Filter values come from the URL: only a value that is one of the options is ever accepted.
  cfg.forEach(function (f) {
    f.values = f.kind === 'select' ? distinct(f.col) : null;
    var want = params.get('f_' + f.col), ok = false;
    if (f.kind === 'days') {
      ok = want !== null && f.opts.map(String).indexOf(want) >= 0;
      state[f.col] = ok ? want : String(f.def);
    } else {
      ok = want !== null && f.values.indexOf(want) >= 0;
      state[f.col] = ok ? want : '';
    }
  });

  function addDays(iso, n) {
    var p = iso.split('-'), t = Date.UTC(+p[0], +p[1] - 1, +p[2]) + n * 864e5;
    return new Date(t).toISOString().slice(0, 10);
  }
  // win: {from, to} replaces the Day filter's window (the prior window, or every day for a strip).
  function filtered(cube, win) {
    var tests = [];
    cfg.forEach(function (f) {
      var i = cube.ix[f.col];
      if (i === undefined) return;
      var v = state[f.col];
      if (f.kind === 'days') {
        if (win) { tests.push(function (r) { var d = String(r[i]); return d >= win.from && d <= win.to; }); return; }
        if (v === '0') return; // all days
        var newest = '';
        cube.rows.forEach(function (r) { if (String(r[i]) > newest) newest = String(r[i]); });
        if (!newest) return;
        var cut = addDays(newest, -(+v - 1));
        tests.push(function (r) { return String(r[i]) >= cut; });
      } else if (v !== '') {
        tests.push(function (r) { return String(r[i]) === v; });
      }
    });
    return cube.rows.filter(function (r) { return tests.every(function (t) { return t(r); }); });
  }

  function fmt(n) {
    if (typeof n !== 'number') return String(n);
    var s = String(Math.round(n * 100) / 100), neg = s[0] === '-';
    if (neg) s = s.slice(1);
    var p = s.split('.'), a = p[0], o = '';
    while (a.length > 3) { o = ',' + a.slice(-3) + o; a = a.slice(0, -3); }
    return (neg ? '-' : '') + a + o + (p[1] ? '.' + p[1] : '');
  }
  function num(v) { return typeof v === 'number' ? v : (parseFloat(v) || 0); }

  function colIx(cube, col) {
    var i = cube.ix[col];
    if (i === undefined) throw new Error('no column ' + col + ' in the query');
    return i;
  }
  // One group's accumulators: a sum or a set per aggregate.
  function aggregate(cube, rows, by, aggs) {
    var bi = by === '' ? -1 : colIx(cube, by), groups = {}, order = [], total = {};
    aggs.forEach(function (a) { colIx(cube, a.col); if (a.wcol) colIx(cube, a.wcol); if (a.col2) colIx(cube, a.col2); });
    rows.forEach(function (r) {
      var k = bi < 0 ? '' : String(r[bi]);
      var g = groups[k];
      if (!g) { g = groups[k] = { key: k, v: aggs.map(function () { return 0; }), s: aggs.map(function () { return {}; }), m: {} }; order.push(k); }
      aggs.forEach(function (a, j) {
        if (a.wcol && String(r[cube.ix[a.wcol]]) !== a.wval) return;
        var x = r[cube.ix[a.col]];
        if (a.fn === 'distinct') g.s[j][String(x)] = 1;
        else if (a.fn === 'sum' || a.fn === 'share') { g.v[j] += num(x); total[j] = (total[j] || 0) + num(x); }
        else if (a.fn === 'top') {
          var kk = String(x); g.m[j] = g.m[j] || {};
          g.m[j][kk] = (g.m[j][kk] || 0) + num(r[cube.ix[a.col2]]);
        }
      });
    });
    return order.map(function (k) {
      var g = groups[k];
      g.out = aggs.map(function (a, j) {
        if (a.fn === 'distinct') return Object.keys(g.s[j]).length;
        if (a.fn === 'share') return total[j] ? g.v[j] / total[j] : 0;
        if (a.fn === 'top') {
          var best = null, bv = -1, m = g.m[j] || {};
          Object.keys(m).forEach(function (n) { if (m[n] > bv || (m[n] === bv && n < best)) { best = n; bv = m[n]; } });
          return best === null ? '' : best;
        }
        return g.v[j];
      });
      return g;
    });
  }
  function show(a, v) { return a.fn === 'share' ? Math.round(v * 100) + '%' : (typeof v === 'number' ? fmt(v) : v); }

  function clear(el) { while (el.firstChild) el.removeChild(el.firstChild); }
  function el(tag, cls, text) { var e = document.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; }

  function sortGroups(gs, spec, ai, byTime) {
    var col = spec.sort, j = ai;
    if (col) { var k = spec.aggs.map(function (a) { return a.label; }).indexOf(col); if (k >= 0) j = k; }
    gs.sort(function (a, b) {
      if (col === spec.by || (byTime && !col)) return a.key < b.key ? -1 : a.key > b.key ? 1 : 0;
      var x = a.out[j], y = b.out[j];
      if (typeof x === 'number') return (spec.desc === false ? x - y : y - x) || (a.key < b.key ? -1 : 1);
      return x < y ? -1 : 1;
    });
    return gs;
  }

  // A click on a row or bar sets the filter on that column (a second click clears it). Only a column that has a
  // select filter, and only a value that is one of its options, ever reaches the state.
  function clickFilter(by) {
    for (var k = 0; k < cfg.length; k++) if (cfg[k].kind === 'select' && cfg[k].col === by) return cfg[k];
    return null;
  }
  function makeClickable(node, f, key) {
    if (!f || f.values.indexOf(key) < 0) return;
    var on = state[f.col] === key;
    node.className += ' fclick' + (on ? ' fsel' : '');
    node.setAttribute('role', 'button');
    node.setAttribute('tabindex', '0');
    node.setAttribute('aria-pressed', on ? 'true' : 'false');
    node.setAttribute('title', (on ? 'Click to clear ' : 'Click to filter ' + f.label + ' to ') + key);
    function go() { state[f.col] = on ? '' : key; renderAll(); }
    node.addEventListener('click', go);
    node.addEventListener('keydown', function (e) { if (e.key === 'Enter' || e.key === ' ') { if (e.preventDefault) e.preventDefault(); go(); } });
  }

  function renderTable(b, spec, cube, rows) {
    var gs = sortGroups(aggregate(cube, rows, spec.by, spec.aggs), spec, 0, false);
    var all = gs.length;
    if (spec.limit && gs.length > spec.limit) gs = gs.slice(0, spec.limit);
    var tb = b.querySelector('tbody');
    clear(tb);
    var cf = clickFilter(spec.by);
    gs.forEach(function (g) {
      var tr = document.createElement('tr');
      tr.appendChild(el('td', '', g.key));
      makeClickable(tr, cf, g.key);
      spec.aggs.forEach(function (a, j) {
        var v = g.out[j], td = el('td', typeof v === 'number' ? 'num' : '', show(a, v));
        if (typeof v === 'number') td.setAttribute('data-v', String(v));
        tr.appendChild(td);
      });
      tb.appendChild(tr);
    });
    var f = b.querySelector('.dtf');
    if (f) { f.hidden = gs.length <= 8; f.placeholder = 'Filter ' + gs.length + ' rows'; f.value = ''; }
    var ths = b.querySelectorAll('th');
    [].forEach.call(ths, function (h) { h.removeAttribute('aria-sort'); });
    var si = [spec.by].concat(spec.aggs.map(function (a) { return a.label; })).indexOf(spec.sort || '');
    if (si >= 0 && ths[si]) ths[si].setAttribute('aria-sort', spec.desc === false ? 'ascending' : 'descending');
    var note = b.querySelector('.fbnote');
    if (note) note.textContent = gs.length === 0 ? 'No rows match these filters.' : (all > gs.length ? 'Top ' + gs.length + ' of ' + all + ' rows.' : '') + (cf && gs.length ? ' Click a row to filter by ' + cf.label + '.' : '');
  }

  function renderBars(b, spec, cube, rows) {
    var gs = aggregate(cube, rows, spec.by, spec.aggs), a = spec.aggs[0];
    var body = b.querySelector('.fbody');
    clear(body);
    if (!gs.length) { body.appendChild(el('div', 'dataempty', 'No rows match these filters.')); return; }
    var byTime = spec.orient !== 'row';
    sortGroups(gs, { by: spec.by, aggs: spec.aggs, sort: spec.sort || (byTime ? spec.by : spec.aggs[0].label), desc: true }, 0, byTime);
    if (spec.limit && gs.length > spec.limit) gs = gs.slice(0, spec.limit);
    var cf = clickFilter(spec.by);
    var max = Math.max.apply(null, gs.map(function (g) { return g.out[0]; })) || 1;
    if (byTime) {
      var cols = el('div', 'fcols');
      gs.forEach(function (g) {
        var c = el('div', 'fcol'), w = el('div', 'fcw'), i = el('i');
        i.style.height = Math.max(g.out[0] ? 2 : 0, g.out[0] / max * 100) + '%';
        w.appendChild(i);
        c.appendChild(el('span', 'fcv', show(a, g.out[0])));
        c.appendChild(w);
        c.appendChild(el('span', 'fcl', g.key.length > 5 ? g.key.slice(-5) : g.key));
        c.title = g.key + ': ' + show(a, g.out[0]);
        makeClickable(c, cf, g.key);
        cols.appendChild(c);
      });
      body.appendChild(cols);
    } else {
      var list = el('div', 'frows');
      gs.forEach(function (g) {
        var r = el('div', 'frow'), t = el('span', 'frt'), i = el('i');
        i.style.width = (g.out[0] / max * 100) + '%';
        t.appendChild(i);
        r.appendChild(el('span', 'frl', g.key));
        r.appendChild(t);
        r.appendChild(el('span', 'frv', show(a, g.out[0])));
        r.setAttribute('title', g.key + ': ' + show(a, g.out[0]));
        makeClickable(r, cf, g.key);
        list.appendChild(r);
      });
      body.appendChild(list);
      if (cf) body.appendChild(el('div', 'fhint', 'Click a bar to filter by ' + cf.label + '.'));
    }
  }

  // The cube's rows plus the history's days that the cube does not hold (the cube wins for a day it has).
  function withHistory(cube, h) {
    if (!h) return cube;
    var df = null;
    cfg.forEach(function (f) { if (f.kind === 'days' && !df) df = f; });
    if (!df || cube.ix[df.col] === undefined || h.ix[df.col] === undefined) return cube;
    var have = {}, di = cube.ix[df.col];
    cube.rows.forEach(function (r) { have[String(r[di])] = 1; });
    var map = cube.columns.map(function (c) { return h.ix[c]; });
    if (map.some(function (m) { return m === undefined; })) return cube;
    var extra = [];
    h.rows.forEach(function (r) { if (!have[String(r[h.ix[df.col]])]) extra.push(map.map(function (m) { return r[m]; })); });
    return { columns: cube.columns, ix: cube.ix, rows: cube.rows.concat(extra) };
  }
  function dayBounds(cube, col) {
    var i = cube.ix[col], lo = '', hi = '';
    cube.rows.forEach(function (r) { var d = String(r[i]); if (!lo || d < lo) lo = d; if (d > hi) hi = d; });
    return { lo: lo, hi: hi };
  }
  function pct(cur, prior) { return Math.round(Math.abs(cur - prior) / prior * 100); }
  // The delta line: only when the prior window is entirely newer than the oldest day we hold (that day may be a part day).
  function deltaLine(m, v, all, df, n) {
    var d = el('div', 'tdelta none', 'no prior data');
    if (!df || !(n > 0) || typeof v !== 'number') return d;
    var bd = dayBounds(all, df.col), from = addDays(bd.hi, -(2 * n - 1)), to = addDays(bd.hi, -n);
    if (!bd.hi || from <= bd.lo) return d;
    var g = aggregate(all, filtered(all, { from: from, to: to }), '', [m.agg])[0];
    var p = g ? g.out[0] : 0, tag = n === 1 ? 'prior day' : 'prior ' + n + ' days';
    if (p === 0) return el('div', 'tdelta ' + (v === 0 ? 'flat' : 'none'), v === 0 ? 'no change vs ' + tag + ' (0)' : 'up from 0 vs ' + tag);
    var c = Math.round(pct(v, p));
    if (c === 0) return el('div', 'tdelta flat', '= no change vs ' + tag + ' (' + fmt(p) + ')');
    var up = v > p, good = up !== !!m.down_good;
    return el('div', 'tdelta ' + (good ? 'good' : 'bad'), (up ? '▲ ' : '▼ ') + c + '% vs ' + tag + ' (' + fmt(p) + ')');
  }
  // One bar per UTC day over every day we hold (last 14), the selected days dark, with the other filters applied.
  function strip(m, all, df, n) {
    var bd = dayBounds(all, df.col);
    if (!bd.hi) return null;
    var first = addDays(bd.hi, -13); if (first < bd.lo) first = bd.lo;
    var gs = aggregate(all, filtered(all, { from: first, to: bd.hi }), df.col, [m.agg]), val = {};
    gs.forEach(function (g) { val[g.key] = g.out[0]; });
    var days = [], d = first;
    while (d <= bd.hi) { days.push(d); d = addDays(d, 1); }
    var max = Math.max.apply(null, days.map(function (x) { return val[x] || 0; })) || 1;
    var cur = n > 0 ? addDays(bd.hi, -(n - 1)) : '';
    var box = el('div', 'tsp');
    box.setAttribute('aria-label', 'Daily ' + m.label + ', ' + days.length + ' days');
    days.forEach(function (x) {
      var i = el('i', cur && x < cur ? 'off' : ''), v = val[x] || 0;
      i.style.height = Math.max(v ? 8 : 4, v / max * 100) + '%';
      i.setAttribute('title', x + ': ' + fmt(v));
      box.appendChild(i);
    });
    return box;
  }
  function renderMetrics(b, spec, cube, rows, h) {
    clear(b);
    var all = withHistory(cube, h), df = null;
    cfg.forEach(function (f) { if (f.kind === 'days' && !df && cube.ix[f.col] !== undefined) df = f; });
    var n = df ? +state[df.col] : 0;
    spec.metrics.forEach(function (m) {
      var g = aggregate(cube, rows, '', [m.agg])[0];
      var v = g ? g.out[0] : (m.agg.fn === 'top' ? '' : 0);
      var t = el('div', 'tile' + (typeof v === 'number' ? '' : ' txt'));
      t.appendChild(el('b', '', v === '' ? 'None' : show(m.agg, v)));
      t.appendChild(el('span', '', m.label));
      if (spec.compare === 'prior' && typeof v === 'number') t.appendChild(deltaLine(m, v, all, df, n));
      if (spec.spark && df && (m.agg.fn === 'sum' || m.agg.fn === 'distinct')) {
        var s = strip(m, all, df, n);
        if (s) t.appendChild(s);
      }
      b.appendChild(t);
    });
  }

  function renderAll() {
    blocks.forEach(function (b) {
      var spec = JSON.parse(b.getAttribute('data-spec')), cube = cubes[b.getAttribute('data-q')];
      if (!cube) return;
      try {
        var rows = filtered(cube);
        if (spec.kind === 'table') renderTable(b, spec, cube, rows);
        else if (spec.kind === 'bars') renderBars(b, spec, cube, rows);
        else renderMetrics(b, spec, cube, rows, hist[b.getAttribute('data-q')]);
      } catch (e) {
        var t = b.querySelector('tbody,.fbody') || b;
        clear(t);
        var d = el('div', 'dataerr'); d.appendChild(el('b', '', 'Unknown. ')); d.appendChild(document.createTextNode(String(e.message || e)));
        (t.tagName === 'TBODY' ? b.querySelector('.dtw') : t).appendChild(d);
      }
    });
    var u = new URLSearchParams();
    cfg.forEach(function (f) { if (state[f.col] !== (f.kind === 'days' ? String(f.def) : '')) u.set('f_' + f.col, state[f.col]); });
    var q = u.toString();
    syncChips();
    try { history.replaceState(null, '', location.pathname + (q ? '?' + q : '') + location.hash); } catch (e) {}
  }

  var chips = [], reset = null;
  function isDef(f) { return state[f.col] === (f.kind === 'days' ? String(f.def) : ''); }
  function syncChips() {
    chips.forEach(function (c) {
      var f = c.f, on = !isDef(f), v = state[f.col], t;
      if (f.kind === 'days') t = v === '0' ? 'All days' : v === '1' ? 'Today' : 'Last ' + v + ' days';
      else t = v === '' ? (f.all || f.label + ': All') : f.label + ': ' + v;
      c.txt.textContent = t;
      c.chip.className = 'fchip' + (on ? ' on' : '');
      c.x.hidden = !on;
      c.sel.value = v;
    });
    if (reset) reset.hidden = cfg.every(isDef);
  }
  if (bar) {
    var inner = bar.querySelector('.fbarin');
    cfg.forEach(function (f) {
      var chip = el('div', 'fchip'), sel = el('select'), txt = el('span', 'fct'), x = el('button', 'fx', '×');
      var opts = f.kind === 'days'
        ? f.opts.map(function (n) { return [String(n), n === 0 ? 'All days' : n === 1 ? 'Today' : 'Last ' + n + ' days']; })
        : [['', f.all || 'All']].concat(f.values.map(function (v) { return [v, v]; }));
      opts.forEach(function (o) { var op = el('option', '', o[1]); op.value = o[0]; sel.appendChild(op); });
      sel.setAttribute('aria-label', f.label);
      sel.addEventListener('change', function () { state[f.col] = sel.value; renderAll(); });
      x.type = 'button';
      x.setAttribute('aria-label', 'Clear ' + f.label);
      x.addEventListener('click', function () { state[f.col] = f.kind === 'days' ? String(f.def) : ''; renderAll(); });
      chip.appendChild(txt); chip.appendChild(sel); chip.appendChild(x);
      inner.appendChild(chip);
      chips.push({ f: f, chip: chip, sel: sel, txt: txt, x: x });
    });
    reset = el('button', 'freset', 'Reset');
    reset.type = 'button';
    reset.addEventListener('click', function () {
      cfg.forEach(function (f) { state[f.col] = f.kind === 'days' ? String(f.def) : ''; });
      renderAll();
    });
    inner.appendChild(reset);
  }
  renderAll();
  window.__filters = { state: state, renderAll: renderAll };
})();
