/* Chart toolkit for the mockups: a time chart (line, area, projection, bands,
   reference lines), a heatmap, one tooltip style, keyboard and touch hover,
   and a table view. Lines and fills that show quota take their color from the
   level they reach: green below the amber band, amber within WARN points of
   the gate, red at the gate. */
(function () {
  "use strict";
  const RN = (window.RN = window.RN || {});
  const NS = "http://www.w3.org/2000/svg";
  const M = 6e4, H = 36e5, D = 864e5;
  let uid = 0;

  function S(tag, attrs, ...kids) {
    const e = document.createElementNS(NS, tag);
    if (attrs) for (const k in attrs) if (attrs[k] != null) e.setAttribute(k, attrs[k]);
    for (const k of kids) if (k != null) e.append(k);
    return e;
  }
  RN.S = S;
  RN.WARN = 10;
  RN.levelOf = (v, gate, warn = RN.WARN) => (v == null ? null : v >= gate ? "r" : v >= gate - warn ? "a" : "g");
  const RANK = { g: 1, a: 2, r: 3 };
  RN.worst = (...lv) => lv.filter(Boolean).reduce((a, b) => (!a || RANK[b] > RANK[a] ? b : a), null);
  RN.VAR = { g: "var(--g)", a: "var(--a)", r: "var(--r)" };
  RN.LABEL = { g: "On track", a: "Near a gate", r: "Held back" };

  RN.fmt = {
    day: t => new Date(t).toLocaleDateString(undefined, { weekday: "short" }),
    date: t => new Date(t).toLocaleDateString(undefined, { weekday: "short", day: "numeric" }),
    time: t => new Date(t).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" }),
    when: t => new Date(t).toLocaleString(undefined, { weekday: "short", hour: "2-digit", minute: "2-digit" }),
    pct: v => (v == null ? "?" : (v < 10 && v % 1 ? v.toFixed(1) : Math.round(v)) + "%"),
  };
  RN.dayTicks = (x0, x1) => {
    const out = [], d = new Date(x0);
    d.setHours(0, 0, 0, 0);
    while (d.getTime() <= x1) {
      if (d.getTime() >= x0) out.push(d.getTime());
      d.setDate(d.getDate() + 1);
    }
    return out;
  };
  RN.hourTicks = (x0, x1, every) => {
    const out = [], d = new Date(x0);
    d.setMinutes(0, 0, 0);
    for (let t = d.getTime(); t <= x1; t += H) if (t >= x0 && new Date(t).getHours() % every === 0) out.push(t);
    return out;
  };

  // History as [{t, w, s}] in ms, oldest first.
  RN.series = x => (x.history || []).map(h => ({ t: h[0] * 1000, w: h[1], s: h[2] }));
  RN.valueAt = (pts, t) => {
    if (!pts.length || t < pts[0][0] || t > pts[pts.length - 1][0]) return null;
    let lo = 0, hi = pts.length - 1;
    while (hi - lo > 1) { const m = (lo + hi) >> 1; if (pts[m][0] <= t) lo = m; else hi = m; }
    const [ta, va] = pts[lo], [tb, vb] = pts[hi];
    if (va == null || vb == null) return va ?? vb;
    if (tb === ta || vb < va - 1) return t - ta < tb - t ? va : vb; // a reset: don't blend across the drop
    return va + (vb - va) * (t - ta) / (tb - ta);
  };
  RN.nearest = (arr, t) => {
    let lo = 0, hi = arr.length - 1;
    if (hi < 0) return -1;
    while (hi - lo > 1) { const m = (lo + hi) >> 1; if (arr[m] <= t) lo = m; else hi = m; }
    return Math.abs(arr[lo] - t) <= Math.abs(arr[hi] - t) ? lo : hi;
  };
  // A window's straight-line projection from now, as the plugin computes it.
  // Like the plugin, it waits for minimum of the window to pass before it
  // estimates (est), and a refused window stays refused.
  RN.pace = (w, now, minimum = 0) => {
    if (!w || !w.running || w.missing_use || !w.starts_at) return null;
    const start = Date.parse(w.starts_at), end = Date.parse(w.resets_at), el = now - start;
    const est = !w.blocked && el >= minimum && el > 0;
    const rate = est ? w.used_percent / el : 0;
    return { start, end, used: w.used_percent, rate, est, at: t => w.used_percent + rate * (t - now), blocked: !!w.blocked };
  };

  RN.thresholdGrad = (id, Y, gate, warn = RN.WARN) => {
    const g = S("linearGradient", { id, gradientUnits: "userSpaceOnUse", x1: 0, x2: 0, y1: Y(0), y2: Y(100) });
    const a = Math.max(0, (gate - warn) / 100), r = gate / 100;
    for (const [o, c] of [[0, "g"], [a, "g"], [a, "a"], [r, "a"], [r, "r"], [1, "r"]]) g.append(S("stop", { offset: o, style: "stop-color:" + RN.VAR[c] }));
    return g;
  };
  const runs = (pts, gap) => {
    const out = [];
    let run = [], last = null;
    for (const [t, v] of pts) {
      if (v == null || (last != null && t - last > gap)) { if (run.length) out.push(run); run = []; if (v == null) { last = null; continue; } }
      run.push([t, v]);
      last = t;
    }
    if (run.length) out.push(run);
    return out;
  };
  RN.pathOf = (pts, X, Y, gap = 30 * M) => runs(pts, gap).map(r => r.map(([t, v], i) => (i ? "L" : "M") + X(t).toFixed(1) + " " + Y(v).toFixed(1)).join("")).join("");
  RN.areaOf = (pts, X, Y, base, gap = 30 * M) => runs(pts, gap).map(r =>
    "M" + X(r[0][0]).toFixed(1) + " " + base + r.map(([t, v]) => "L" + X(t).toFixed(1) + " " + Y(v).toFixed(1)).join("") + "L" + X(r[r.length - 1][0]).toFixed(1) + " " + base + "Z").join("");

  // Tooltip content: {title, rows: [{v, l, k: "g"|"a"|"r"|"m"|"s3"..., color, dash, sq}], note}.
  // color is a series identity color for the key. Text goes in with textContent.
  RN.tipFill = (tip, c) => {
    tip.replaceChildren();
    const t = document.createElement("div");
    t.className = "tt";
    t.textContent = c.title;
    tip.append(t);
    for (const r of c.rows || []) {
      const row = document.createElement("div"), k = document.createElement("i"), b = document.createElement("b"), s = document.createElement("span");
      row.className = "tr";
      k.className = "k " + (r.k || "m") + (r.dash ? " dash" : "") + (r.sq ? " sq" : "");
      if (r.sq && /^s\d$/.test(r.k)) k.style.background = "var(--" + r.k + ")";
      if (r.color) k.style.background = r.dash ? "repeating-linear-gradient(90deg," + r.color + " 0 4px,transparent 4px 7px)" : r.color;
      b.textContent = r.v;
      s.textContent = r.l || "";
      row.append(k, b, s);
      tip.append(row);
    }
    if (c.note) {
      const n = document.createElement("div");
      n.className = "tn";
      n.textContent = c.note;
      tip.append(n);
    }
  };
  RN.tipPlace = (host, tip, px, py, side) => {
    tip.hidden = false;
    const hw = host.clientWidth, tw = tip.offsetWidth;
    let left = side === "center" ? px - tw / 2 : px + 14;
    if (left + tw > hw) left = side === "center" ? hw - tw : px - 14 - tw;
    tip.style.left = Math.max(0, left) + "px";
    tip.style.top = py + "px";
  };

  // Charts on the same time axis. Hovering one draws the same moment in the
  // others, with each one's value beside its dot. A click pins the moment until
  // it's clicked again, cleared, or Escape is pressed.
  RN.syncGroup = () => {
    const g = { list: new Map(), pin: null, owner: null, onPin: null };
    g.add = (host, ctl) => g.list.set(host, ctl);
    g.others = (host, fn) => { for (const [h, c] of g.list) if (h !== host && h.isConnected) fn(c); };
    g.setPin = (t, host) => {
      g.pin = t;
      g.owner = t == null ? null : host;
      for (const [h, c] of g.list) if (h.isConnected) c.rest();
      if (g.onPin) g.onPin(t);
    };
    return g;
  };

  // Crosshair hover over a time axis, shared by the time chart and custom charts.
  RN.hover = o => {
    const grp = o.group;
    const crosses = (o.crossSvgs || [o.svg]).map(svg => {
      const ln = S("line", { class: "tc-cross", y1: o.top, y2: o.bottom });
      const g = S("g", { class: "tc-hover", style: "display:none" }, ln);
      const dots = S("g");
      g.append(dots);
      svg.append(g);
      return { g, ln, dots, svg };
    });
    for (const c of crosses) {
      const hit = S("rect", { x: o.x0px, y: 0, width: Math.max(0, o.x1px - o.x0px), height: c.svg.getAttribute("height"), fill: "transparent", style: "cursor:crosshair" });
      c.svg.append(hit);
      const at = e => RN.nearest(o.snaps, o.xInv(e.clientX - c.svg.getBoundingClientRect().left));
      hit.addEventListener("pointermove", e => show(at(e), e));
      hit.addEventListener("pointerdown", e => show(at(e), e));
      hit.addEventListener("pointerleave", e => { if (e.pointerType === "mouse") hide(); });
      if (grp) hit.addEventListener("click", () => togglePin());
    }
    const tip = o.tip;
    let idx = -1;
    // A ghost draws the crosshair and labelled dots without the tooltip.
    function draw(i, ghost, e) {
      i = Math.max(0, Math.min(o.snaps.length - 1, i));
      idx = i;
      const t = o.snaps[i], px = o.X(t);
      const dots = o.dots ? o.dots(t) : [];
      const flip = px > o.x1px - 44;
      crosses.forEach((c, j) => {
        c.ln.setAttribute("x1", px);
        c.ln.setAttribute("x2", px);
        c.dots.replaceChildren(...dots.filter(d => (d.lane ?? 0) === j).flatMap(d => [
          S("circle", { cx: px, cy: d.y, r: 4.5, class: "tc-hdot", "data-k": d.key, style: "fill:" + (d.color || RN.VAR[d.lv] || "var(--ink)") }),
          ghost && d.label ? S("text", { x: px + (flip ? -8 : 8), y: d.y < o.top + 14 ? d.y + 15 : d.y - 7, "text-anchor": flip ? "end" : "start", class: "tc-vlab" }, d.label) : null,
        ].filter(Boolean)));
        c.g.style.display = "";
      });
      if (ghost) { tip.hidden = true; return; }
      RN.tipFill(tip, o.content(t));
      const y = typeof o.tipY === "function" ? o.tipY(e) : o.tipY || 0;
      RN.tipPlace(o.host, tip, px + (o.offsetX || 0), y);
    }
    function clear() {
      crosses.forEach(c => (c.g.style.display = "none"));
      tip.hidden = true;
      idx = -1;
    }
    const pinned = () => (grp ? grp.pin : o.pin);
    // Back to the pinned moment, or to nothing.
    function rest() {
      const p = pinned();
      if (p == null) clear();
      else draw(RN.nearest(o.snaps, p), grp ? grp.owner !== o.host : false);
    }
    function show(i, e) {
      if (i < 0) return;
      draw(i, false, e);
      if (grp) { const t = o.snaps[idx]; grp.others(o.host, c => c.ghost(t)); }
    }
    function ghost(t) {
      if (t < o.snaps[0] || t > o.snaps[o.snaps.length - 1]) clear();
      else draw(RN.nearest(o.snaps, t), true);
    }
    function hide() {
      rest();
      if (grp) grp.others(o.host, c => c.rest());
    }
    function togglePin() {
      if (idx < 0) return;
      const i = idx, t = o.snaps[i];
      grp.setPin(grp.pin === t && grp.owner === o.host ? null : t, o.host);
      show(i);
    }
    const ctl = {
      show, hide, ghost, rest,
      key(e) {
        const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
        if (step) { e.preventDefault(); e.stopPropagation(); show((idx < 0 ? RN.nearest(o.snaps, o.focusAt ?? o.snaps[o.snaps.length - 1]) : idx) + step * (e.shiftKey ? 6 : 1)); }
        else if (e.key === "Home") { e.preventDefault(); show(0); }
        else if (e.key === "End") { e.preventDefault(); show(o.snaps.length - 1); }
        else if (grp && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); if (idx < 0) show(RN.nearest(o.snaps, o.focusAt ?? o.snaps[0])); togglePin(); }
        else if (e.key === "Escape") { if (grp && grp.pin != null) grp.setPin(null); hide(); }
      },
      focus() { if (idx < 0) show(RN.nearest(o.snaps, o.focusAt ?? o.snaps[o.snaps.length - 1])); },
    };
    if (grp) grp.add(o.host, ctl);
    if (pinned() != null) rest();
    return ctl;
  };

  function wire(fig, box) {
    box.addEventListener("keydown", e => fig._hover && fig._hover.key(e));
    box.addEventListener("focus", () => fig._hover && fig._hover.focus());
    box.addEventListener("blur", () => fig._hover && fig._hover.hide());
  }
  RN.wire = wire;

  // The table twin of a chart: {cols: [...], rows: [[...], ...]}.
  function tableOf(t) {
    const wrap = document.createElement("div");
    wrap.className = "tc-tablewrap";
    const table = document.createElement("table");
    table.className = "tc-table";
    const head = table.createTHead().insertRow();
    for (const c of t.cols) { const th = document.createElement("th"); th.textContent = c; head.append(th); }
    const body = table.createTBody();
    for (const r of t.rows) { const tr = body.insertRow(); for (const c of r) tr.insertCell().textContent = c; }
    wrap.append(table);
    return wrap;
  }
  RN.tableButton = (fig, labels = ["Table", "Chart"]) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "tbtn";
    b.textContent = labels[0];
    b.addEventListener("click", () => {
      const on = fig.classList.toggle("as-table");
      b.textContent = on ? labels[1] : labels[0];
      b.setAttribute("aria-pressed", on);
      if (!on) { fig._w = 0; fig._draw && fig._draw(); }
    });
    return b;
  };

  // A time chart. spec: x [t0, t1], y [0, 100], height, pad, series [{pts, gate, area, dash}],
  // bands [{from, to, lv}], xbands, refs, vrefs, dots, texts, strip or strips, xTicks, yTicks,
  // tip(t), hoverDots(t), snaps, pin, group (RN.syncGroup), onDraw(svg), label, table.
  // A series, dot or text with a key carries it as data-k, so a page can pick one out.
  RN.timeChart = spec => {
    const fig = document.createElement("div");
    fig.className = "tc" + (spec.cls ? " " + spec.cls : "");
    fig.dataset.chart = "";
    const box = document.createElement("div");
    box.className = "tc-box";
    box.tabIndex = 0;
    box.setAttribute("role", "img");
    box.setAttribute("aria-label", spec.label || "Chart");
    box.style.height = (spec.height || 160) + "px";
    const tip = document.createElement("div");
    tip.className = "tip";
    tip.hidden = true;
    fig.append(box, tip);
    if (spec.table) fig.append(tableOf(spec.table));
    wire(fig, box);
    fig._draw = () => drawTime(fig, box, tip, spec);
    return fig;
  };

  function drawTime(fig, box, tip, spec) {
    const W = Math.round(box.clientWidth);
    if (!W || W === fig._w) return;
    fig._w = W;
    const HH = spec.height || 160;
    const pad = Object.assign({ l: 36, r: 14, t: 12, b: 24 }, spec.pad || {});
    const [x0, x1] = spec.x, [y0, y1] = spec.y || [0, 100];
    const pw = W - pad.l - pad.r, ph = HH - pad.t - pad.b;
    const X = t => pad.l + (t - x0) / (x1 - x0) * pw;
    const Xi = px => x0 + (px - pad.l) / pw * (x1 - x0);
    const Y = v => pad.t + (1 - (Math.max(y0, Math.min(y1, v)) - y0) / (y1 - y0)) * ph;
    const id = "tc" + ++uid;
    const svg = S("svg", { width: W, height: HH, viewBox: "0 0 " + W + " " + HH, "aria-hidden": "true" });
    const defs = S("defs");
    svg.append(defs);
    const grads = new Map();
    const grad = (gate, warn = RN.WARN) => {
      const k = gate + "/" + warn;
      if (!grads.has(k)) { const gid = id + "g" + grads.size; defs.append(RN.thresholdGrad(gid, Y, gate, warn)); grads.set(k, gid); }
      return "url(#" + grads.get(k) + ")";
    };
    const fade = id + "f";
    defs.append(S("linearGradient", { id: fade + "l", x1: 0, x2: 0, y1: 0, y2: 1 },
      S("stop", { offset: 0, "stop-color": "#fff", "stop-opacity": spec.fadeTop ?? 0.36 }),
      S("stop", { offset: 1, "stop-color": "#fff", "stop-opacity": 0.04 })));
    defs.append(S("mask", { id: fade, maskUnits: "userSpaceOnUse", x: 0, y: 0, width: W, height: HH },
      S("rect", { x: 0, y: pad.t, width: W, height: ph, fill: "url(#" + fade + "l)" })));
    const hatch = id + "h";
    defs.append(S("pattern", { id: hatch, width: 6, height: 6, patternUnits: "userSpaceOnUse", patternTransform: "rotate(45)" },
      S("line", { x1: 0, y1: 0, x2: 0, y2: 6, style: "stroke:var(--line);stroke-width:2" })));
    const layer = cls => { const g = S("g", { class: cls }); svg.append(g); return g; };
    const L = { xb: layer("xbands"), bands: layer("bands"), grid: layer("grid"), area: layer("areas"), ref: layer("refs"), line: layer("lines"), mark: layer("marks"), lab: layer("labels") };

    for (const b of spec.xbands || []) {
      const a = X(Math.max(x0, b.from)), c = X(Math.min(x1, b.to));
      if (c > a) L.xb.append(S("rect", { x: a, y: pad.t, width: c - a, height: ph, style: b.hatch ? "fill:url(#" + hatch + ")" : "fill:var(--grid);opacity:" + (b.op ?? 0.55) }));
      if (b.label && c - a > 60) L.xb.append(S("text", { x: (a + c) / 2, y: pad.t + ph / 2 + 4, "text-anchor": "middle" }, b.label));
    }
    for (const b of spec.bands || []) {
      const top = Y(Math.min(y1, b.to)), bot = Y(b.from);
      L.bands.append(S("rect", { x: pad.l, y: top, width: pw, height: Math.max(0, bot - top), style: "fill:" + RN.VAR[b.lv] + ";opacity:" + (b.op ?? 0.09) }));
    }
    for (const v of spec.yTicks || []) {
      L.grid.append(S("line", { class: v === y0 ? "ax" : "gl", x1: pad.l, x2: W - pad.r, y1: Y(v), y2: Y(v) }));
      if (spec.yLabels !== false) L.grid.append(S("text", { x: pad.l - 6, y: Y(v) + 3.5, "text-anchor": "end" }, (spec.yFmt || (n => n + "%"))(v)));
    }
    const minGap = spec.tickGap || 34;
    let lastLab = -Infinity;
    const xTicks = typeof spec.xTicks === "function" ? spec.xTicks(X, W) : spec.xTicks || [];
    for (const tk of xTicks) {
      const px = X(tk.at);
      if (spec.vgrid) L.grid.append(S("line", { class: "gl", x1: px, x2: px, y1: pad.t, y2: pad.t + ph }));
      if (tk.label && px - lastLab >= minGap && px >= pad.l - 1 && px <= W - pad.r + 1) {
        const anchor = tk.anchor || (px < pad.l + 12 ? "start" : px > W - pad.r - 12 ? "end" : "middle");
        L.grid.append(S("text", { x: px + (tk.dx || 0), y: HH - 7, "text-anchor": anchor, class: tk.cls || null }, tk.label));
        lastLab = px;
      }
    }
    for (const r of spec.refs || []) {
      L.ref.append(S("line", { class: r.cls || "ref", x1: X(r.from ?? x0), x2: X(r.to ?? x1), y1: Y(r.y0 ?? r.y), y2: Y(r.y1 ?? r.y) }));
      if (r.label) L.lab.append(S("text", { x: r.lx ?? W - pad.r, y: Y(r.y ?? r.y1) + (r.ly ?? -5), "text-anchor": r.anchor || "end" }, r.label));
    }
    for (const v of spec.vrefs || []) {
      const px = X(v.t);
      L.ref.append(S("line", { class: v.cls || "nowl", x1: px, x2: px, y1: pad.t - (v.up || 0), y2: pad.t + ph }));
      if (v.label) L.lab.append(S("text", { x: px + (v.dx ?? 4), y: pad.t + (v.dy ?? 9), "text-anchor": v.anchor || "start", class: v.lcls || "" }, v.label));
    }
    for (const s of spec.series || []) {
      if (!s.pts || !s.pts.length) continue;
      const paint = s.gate != null ? grad(s.gate, s.warn) : s.color || "var(--bar)";
      const gap = s.gap ?? (s.dash ? Infinity : 30 * M); // a projection is drawn from sparse points
      if (s.area) { const d = RN.areaOf(s.pts, X, Y, Y(y0), gap); if (d) L.area.append(S("path", { d, class: s.area === true ? null : s.area, "data-k": s.key, style: "fill:" + paint, mask: "url(#" + fade + ")" })); }
      const d = RN.pathOf(s.pts, X, Y, gap);
      if (d) L.line.append(S("path", { d, class: s.dash ? "proj" : "ln", "data-k": s.key, style: "stroke:" + paint + (s.width ? ";stroke-width:" + s.width : "") }));
    }
    for (const m of spec.dots || []) {
      const cx = X(m.t), cy = Y(m.v), fill = m.color || RN.VAR[m.lv] || "var(--ink)";
      if (m.pulse) L.mark.append(S("circle", { cx, cy, r: 4.5, class: "pulse", "data-k": m.key, style: "fill:" + fill }));
      L.mark.append(S("circle", { cx, cy, r: m.r || 4.5, class: "dot", "data-k": m.key, style: "fill:" + fill }));
      if (m.label) {
        const right = m.side ? m.side === "left" : cx > W - pad.r - 96;
        L.lab.append(S("text", { x: cx + (right ? -9 : 9), y: cy + (m.dy ?? -7), "text-anchor": right ? "end" : "start", class: "tc-lab" }, m.label));
      }
    }
    for (const tx of spec.texts || []) {
      // flip: the label moves to the other side of its point when it would run past the plot.
      let x = (tx.x ?? X(tx.t)) + (tx.dx || 0), anchor = tx.anchor || "start";
      if (tx.flip && anchor === "start" && x + tx.flip > W - pad.r) { x -= 2 * (tx.dx || 0); anchor = "end"; }
      L.lab.append(S("text", { x, y: (tx.y ?? Y(tx.v)) + (tx.dy || 0), "text-anchor": anchor, "data-k": tx.key, class: (tx.cls || "") + (tx.avoid ? " avoid" : "") }, tx.text));
    }
    // Status strips under the plot, one per lane: strips [{segs: [{from, to, lv}], color, key}],
    // or strip: segs for a single lane. A lane with a color gets a key mark in the left gutter.
    // A short spell is at least 2px wide and drawn over calmer levels, so ten minutes at a
    // gate still shows. Wider spells get a 2px surface gap where the level changes.
    let bottom = pad.t + ph;
    const lanes = spec.strips || (spec.strip ? [{ segs: spec.strip }] : []);
    lanes.forEach((lane, li) => {
      const sh = 6, sy = pad.t + ph + 5 + li * (sh + 4);
      const g = S("g", { class: "strip", "data-k": lane.key }, S("rect", { x: pad.l, y: sy, width: pw, height: sh, rx: 2, class: "strip-track" }));
      if (lane.color) g.append(S("line", { x1: pad.l - 26, x2: pad.l - 10, y1: sy + sh / 2, y2: sy + sh / 2, class: "strip-key", style: "stroke:" + lane.color }));
      const segs = lane.segs.filter(sg => sg.to > x0 && sg.from < x1).map(sg => ({ lv: sg.lv, a: X(Math.max(x0, sg.from)), c: X(Math.min(x1, sg.to)) }));
      const calm = segs.map((sg, i) => i).sort((i, j) => (RANK[segs[i].lv] || 0) - (RANK[segs[j].lv] || 0));
      for (const i of calm) {
        const sg = segs[i];
        let a = sg.a, c = sg.c;
        if (c - a < 2) { const m = (a + c) / 2; a = m - 1; c = m + 1; }
        g.append(S("rect", { x: a, y: sy, width: c - a, height: sh, style: "fill:" + (RN.VAR[sg.lv] || "var(--track)") }));
      }
      segs.forEach((sg, i) => {
        const next = segs[i + 1];
        if (next && next.lv !== sg.lv && next.a - sg.c < 1 && sg.c - sg.a >= 4 && next.c - next.a >= 4) g.append(S("rect", { x: sg.c - 1, y: sy, width: 2, height: sh, class: "strip-gap" }));
      });
      L.mark.before(g);
      bottom = sy + sh;
    });
    box.replaceChildren(svg);
    // A label marked avoid moves down a line while it overlaps an earlier one.
    const placed = [];
    for (const t of svg.querySelectorAll("text.avoid")) {
      const b = t.getBBox();
      let dy = 0;
      while (dy < 40 && placed.some(p => b.x < p.x + p.width + 6 && b.x + b.width + 6 > p.x && b.y + dy < p.y + p.height && b.y + dy + b.height > p.y)) dy += 13;
      if (dy) t.setAttribute("y", +t.getAttribute("y") + dy);
      placed.push({ x: b.x, y: b.y + dy, width: b.width, height: b.height });
    }
    if (spec.onDraw) spec.onDraw(svg, fig);
    const snaps = spec.snaps || [...new Set((spec.series || []).flatMap(s => (s.pts || []).filter(p => p[1] != null).map(p => p[0])))].sort((a, b) => a - b);
    fig._hover = null;
    if (snaps.length && spec.tip) fig._hover = RN.hover({
      host: fig, tip, svg, snaps, X, xInv: Xi, x0px: pad.l, x1px: W - pad.r, top: pad.t, bottom,
      content: spec.tip, tipY: spec.tipY ?? 0, pin: spec.pin, focusAt: spec.focusAt, group: spec.group,
      dots: t => (spec.hoverDots ? spec.hoverDots(t) : []).filter(d => d.v != null).map(d => ({ y: Y(d.v), lv: d.lv, label: d.label, color: d.color, key: d.key })),
    });
  }

  // A heatmap: rows of cells, each {v, bucket, tip, future}. Arrow keys move between cells.
  RN.heatmap = spec => {
    const fig = document.createElement("div");
    fig.className = "hm";
    fig.dataset.chart = "";
    const grid = document.createElement("div");
    grid.className = "hm-grid";
    grid.setAttribute("role", "grid");
    grid.setAttribute("aria-label", spec.label);
    grid.style.setProperty("--cols", spec.cols);
    const tip = document.createElement("div");
    tip.className = "tip";
    tip.hidden = true;
    const cells = [];
    const head = document.createElement("div");
    head.className = "hm-row hm-head";
    head.append(Object.assign(document.createElement("span"), { className: "hm-lab" }));
    for (let c = 0; c < spec.cols; c++) {
      const s = document.createElement("span");
      s.className = "hm-col";
      s.textContent = spec.colLabel ? spec.colLabel(c) : "";
      head.append(s);
    }
    head.append(Object.assign(document.createElement("span"), { className: "hm-tot", textContent: spec.totalHead || "" }));
    grid.append(head);
    spec.rows.forEach((row, r) => {
      const line = document.createElement("div");
      line.className = "hm-row";
      line.setAttribute("role", "row");
      line.append(Object.assign(document.createElement("span"), { className: "hm-lab", textContent: row.label }));
      row.cells.forEach((cell, c) => {
        const e = document.createElement("span");
        e.className = "hm-cell" + (cell.future ? " fut" : "") + (cell.mark ? " mk" : "");
        e.setAttribute("role", "gridcell");
        e.tabIndex = -1;
        if (!cell.future) e.style.background = "var(--s" + cell.bucket + ")";
        e.setAttribute("aria-label", cell.aria || "");
        e._cell = cell;
        e._rc = [r, c];
        line.append(e);
        (cells[r] = cells[r] || [])[c] = e;
      });
      const tot = document.createElement("span");
      tot.className = "hm-tot";
      const bar = document.createElement("i");
      bar.style.width = Math.max(0, Math.min(100, row.totalPct || 0)) + "%";
      const num = document.createElement("b");
      num.textContent = row.total;
      tot.append(bar, num);
      line.append(tot);
      grid.append(line);
    });
    fig.append(grid, tip);
    let cur = null;
    const show = e => {
      if (!e || !e._cell) return;
      if (cur) cur.classList.remove("hot");
      cur = e;
      e.classList.add("hot");
      RN.tipFill(tip, e._cell.tip);
      const fr = fig.getBoundingClientRect(), er = e.getBoundingClientRect();
      RN.tipPlace(fig, tip, er.left - fr.left + er.width / 2, er.bottom - fr.top + 6, "center");
    };
    const hide = () => {
      if (spec.pin) { show(cells[spec.pin[0]] && cells[spec.pin[0]][spec.pin[1]]); return; }
      if (cur) cur.classList.remove("hot");
      cur = null;
      tip.hidden = true;
    };
    grid.addEventListener("pointerover", e => { const c = e.target.closest(".hm-cell"); if (c) show(c); });
    grid.addEventListener("pointerdown", e => { const c = e.target.closest(".hm-cell"); if (c) show(c); });
    grid.addEventListener("pointerleave", e => { if (e.pointerType === "mouse") hide(); });
    const first = () => { const r = cells.length - 1; return cells[r][Math.max(0, cells[r].findIndex(c => c._cell.future) - 1)]; };
    grid.tabIndex = 0;
    grid.addEventListener("focus", () => { if (!cur) show(first()); });
    grid.addEventListener("blur", hide);
    grid.addEventListener("keydown", e => {
      const mv = { ArrowLeft: [0, -1], ArrowRight: [0, 1], ArrowUp: [-1, 0], ArrowDown: [1, 0] }[e.key];
      if (mv) {
        e.preventDefault();
        e.stopPropagation();
        const [r, c] = cur ? cur._rc : [cells.length - 1, 0];
        const nr = Math.max(0, Math.min(cells.length - 1, r + mv[0])), nc = Math.max(0, Math.min(spec.cols - 1, c + mv[1]));
        show(cells[nr][nc]);
      } else if (e.key === "Escape") hide();
    });
    fig._hover = { hide };
    fig._draw = () => { if (spec.pin && !cur) show(cells[spec.pin[0]][spec.pin[1]]); };
    return fig;
  };

  // Draw the charts in the state on show, and again when the width changes.
  RN.drawIn = root => { for (const f of root.querySelectorAll("[data-chart]")) if (f._draw) f._draw(); };
  document.addEventListener("mock:show", e => requestAnimationFrame(() => RN.drawIn(e.detail.view)));
  let rt = 0;
  window.addEventListener("resize", () => {
    clearTimeout(rt);
    rt = setTimeout(() => { const v = document.querySelector(".state-view.on"); if (v) RN.drawIn(v); }, 120);
  });
  // A tap outside a chart closes its tooltip on touch screens.
  document.addEventListener("pointerdown", e => {
    if (e.target.closest(".tc-box, .hm-grid, .tl, .lanes")) return;
    for (const f of document.querySelectorAll("[data-chart]")) if (f._hover) f._hover.hide();
  });
})();
