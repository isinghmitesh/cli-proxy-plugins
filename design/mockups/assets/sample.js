/* Sample ranking JSON, shaped like GET /v0/management/resetfirst/ranking.
   The reset times and percentages follow a real snapshot from Sun Dec 20,
   21:56; the emails are placeholders. History is 7 days of 10-minute samples,
   built from a seeded activity pattern so every draft draws the same lines.
   The plugin sends 10-minute samples for the last day and half-hourly ones
   before that. Times are local, so the page reads the same in any time zone. */
(function () {
  "use strict";
  const RN = (window.RN = window.RN || {});
  const M = 6e4, H = 36e5, D = 864e5, STEP = 10 * M;
  const T = (mo, d, h, m) => new Date(2026, mo, d, h, m).getTime();
  const NOW = T(11, 20, 21, 56);
  const iso = t => new Date(t).toISOString();
  const r1 = v => Math.round(v * 10) / 10;
  const ceil = t => NOW - Math.floor((NOW - t) / STEP) * STEP; // first 10-minute step at or after t

  function prng(seed) {
    let s = seed >>> 0 || 1;
    return () => { s ^= s << 13; s >>>= 0; s ^= s >>> 17; s ^= s << 5; s >>>= 0; return s / 4294967296; };
  }
  // How busy each local hour is, before the day's own factor.
  const HOURS = [.35, .15, 0, 0, 0, 0, 0, 0, .05, .45, .8, .85, .4, .75, 1, 1, .95, .85, .55, .4, .6, .85, .8, .6];

  function activity(seed, from) {
    const r = prng(seed), out = new Map();
    let run = 0;
    for (let t = ceil(from); t <= NOW; t += STEP) {
      const dt = new Date(t), h = dt.getHours(), wd = dt.getDay();
      const day = wd === 0 ? .55 : wd === 6 ? .7 : 1;
      if (run === 0) run = r() < .5 ? 2 + Math.floor(r() * 10) : -(1 + Math.floor(r() * 8));
      let a = 0;
      if (run > 0) { a = HOURS[h] * day * (.45 + r()); run--; } else run++;
      out.set(t, a);
    }
    return out;
  }

  // An account's history: [unix seconds, weekly %, 5-hour %], oldest first.
  function history(spec) {
    const from = NOW - 7 * D;
    const act = activity(spec.seed, from - 9 * D);
    const times = [...act.keys()];
    for (const [a, b] of spec.quiet || []) for (const t of times) if (t >= a && t < b) act.set(t, 0);
    const short = new Map(), inWin = new Set(), cur = spec.short;
    const stop = cur ? cur.start : Infinity;
    let ws = null, cum = 0;
    for (const t of times) {
      if (t >= stop) break;
      if (ws != null && t >= ws + 5 * H) ws = null;
      const a = act.get(t);
      if (ws == null && a > 0 && t + 5 * H <= stop) { ws = t; cum = 0; }
      if (ws != null) { cum += a; inWin.add(t); short.set(t, Math.min(100, cum * spec.k)); }
    }
    if (cur) {
      const ts = times.filter(t => t >= cur.start);
      if (!cur.used) for (const t of ts) act.set(t, 0);
      const total = ts.reduce((s, t) => s + act.get(t), 0);
      let c = 0;
      for (const t of ts) {
        c += act.get(t);
        inWin.add(t);
        short.set(t, total ? cur.used * c / total : cur.used * (t - cur.start) / (NOW - cur.start));
      }
    }
    // A request opens a 5-hour window, so there is no use outside one.
    for (const t of times) if (!inWin.has(t)) act.set(t, 0);
    const week = new Map();
    for (const w of spec.weeks) {
      const ts = times.filter(t => t >= w.start && t < w.end);
      const total = ts.reduce((s, t) => s + act.get(t), 0);
      let c = 0;
      for (const t of ts) {
        c += act.get(t);
        week.set(t, total ? w.final * c / total : w.final * (t - w.start) / (Math.min(w.end, NOW) - w.start));
      }
    }
    return times.filter(t => t >= from).map(t => [t / 1000, r1(week.get(t) || 0), r1(short.get(t) || 0)]);
  }

  // Mirrors forecast.go: projected unused share and the gate crossing.
  function project(w, gate, minimum) {
    if (!w.running || w.missing_use || !w.starts_at || w.blocked) return;
    const start = Date.parse(w.starts_at), end = Date.parse(w.resets_at), elapsed = NOW - start;
    if (elapsed < minimum) return;
    const span = end - start, used = w.used_percent * span / elapsed;
    w.projected_unused_percent = Math.round(Math.max(0, 100 - used));
    if (w.used_percent < gate && used > gate) w.gate_at = iso(start + span * gate / used);
  }
  function view(spec, kind) {
    const v = { source: spec.src[0], observed_at: iso(NOW - spec.src[1] * M) };
    if (kind === "week") {
      const w = spec.weeks[spec.weeks.length - 1], running = w.end > NOW;
      Object.assign(v, { used_percent: running ? w.final : 0, running });
      if (running) { v.resets_at = iso(w.end); v.starts_at = iso(w.start); project(v, 98, H); }
    } else {
      const s = spec.short;
      Object.assign(v, { used_percent: s ? s.used : 0, running: !!s });
      if (s) { v.resets_at = iso(s.end); v.starts_at = iso(s.start); project(v, 90, 5 * M); }
    }
    return v;
  }
  const place = (spec, extra) => Object.assign({
    id: spec.id, provider: spec.provider, label: spec.label, priority: spec.priority, tier: spec.tier,
    group: "ready", reason: "Ordered by weekly reset",
    week: view(spec, "week"), five_hour: view(spec, "short"), history: history(spec),
  }, extra);

  function accounts() {
    return {
      cw: { id: "claude-work", provider: "claude", label: "work@example.com", priority: 10, tier: 1, seed: 11, k: 4.3, src: ["provider", 4],
        weeks: [{ start: T(11, 7, 16, 30), end: T(11, 14, 16, 30), final: 91 }, { start: T(11, 14, 16, 30), end: T(11, 21, 16, 30), final: 63 }],
        short: { start: T(11, 20, 20, 10), end: T(11, 21, 1, 10), used: 0 } },
      ch: { id: "claude-home", provider: "claude", label: "home@example.com", priority: 0, tier: 2, seed: 22, k: 3.4, src: ["headers", 1],
        weeks: [{ start: T(11, 12, 8, 30), end: T(11, 19, 8, 30), final: 76 }, { start: T(11, 19, 8, 30), end: T(11, 26, 8, 30), final: 14 }],
        short: { start: T(11, 20, 19, 50), end: T(11, 21, 0, 50), used: 2 } },
      xw: { id: "codex-work", provider: "codex", label: "work@example.com", priority: 10, tier: 1, seed: 33, k: 4.6, src: ["headers", 2],
        weeks: [{ start: T(11, 13, 4, 10), end: T(11, 20, 4, 10), final: 62 }, { start: T(11, 20, 5, 23), end: T(11, 27, 5, 23), final: 10 }],
        short: { start: T(11, 20, 20, 28), end: T(11, 21, 1, 28), used: 12 } },
      xh: { id: "codex-home", provider: "codex", label: "home@example.com", priority: 0, tier: 2, seed: 44, k: 3.9, src: ["provider", 6],
        weeks: [{ start: T(11, 11, 11, 0), end: T(11, 18, 11, 0), final: 47 }], short: null, quiet: [[T(11, 18, 11, 0), NOW + 1]] },
    };
  }

  function scenario(kind) {
    const s = accounts();
    if (kind === "held") {
      s.cw.weeks[1].final = 93;
      s.cw.short.used = 92;
      s.ch.weeks[1].final = 15;
      s.ch.short = { start: T(11, 20, 21, 10), end: T(11, 21, 2, 10), used: 9 };
    }
    const held = kind === "held";
    const cw = place(s.cw, held ? { group: "held back", reason: "5-hour window 92% used, limit 90%" } : {});
    const ch = place(s.ch);
    const xw = place(s.xw);
    const xh = place(s.xh, { reason: "No weekly window running" });
    if (kind === "short") for (const p of [cw, ch, xw, xh]) p.history = p.history.filter(h => h[0] * 1000 >= T(11, 20, 19, 10));
    const claude = held
      ? { provider: "claude", quota_supported: true, next: ch.id, projected_switch: { at: cw.five_hour.resets_at, to: cw.id, account: cw.id, window: "5-hour" }, places: [ch, cw] }
      : { provider: "claude", quota_supported: true, next: cw.id, projected_switch: { at: cw.week.resets_at, to: ch.id, account: cw.id, window: "weekly" }, places: [cw, ch] };
    const codex = { provider: "codex", quota_supported: true, next: xw.id, projected_switch: { at: xw.week.gate_at, to: xh.id, account: xw.id, window: "weekly", gate: 98 }, places: [xw, xh] };
    const agy = { provider: "antigravity", quota_supported: false, places: [{ id: "agy-1", provider: "antigravity", label: "agy@example.com", priority: 10, tier: 1, group: "no data", reason: "No quota reading" }] };
    const pick = (min, prov, x, reason, group) => ({
      at: iso(NOW - min * M), providers: prov,
      candidates: prov === "claude" ? [cw.id, ch.id] : [xw.id, xh.id],
      chosen: x ? x.id : "", label: x ? x.label : "", group: x ? group || "ready" : "", tier: x ? x.tier : 0,
      reason: x ? reason || "Ordered by weekly reset" : reason,
    });
    const decisions = held
      ? [pick(1, "claude", ch), pick(4, "claude", ch), pick(9, "codex", xw), pick(21, "claude", cw), pick(34, "claude", cw), pick(52, "codex", xw), pick(71, "claude", cw), pick(98, "claude", cw), pick(126, "codex", xw)]
      : [pick(3, "claude", cw), pick(11, "codex", xw), pick(26, "claude", cw), pick(41, "claude", cw), pick(58, "codex", xw), pick(64, "claude", null, "The last quota read is 2m10s old"), pick(90, "claude", cw), pick(122, "codex", xw)];
    return {
      version: "0.4.0", now: iso(NOW), fetched_at: iso(NOW - 20e3), stale: false,
      management_url: "http://127.0.0.1:8317", key_source: "file",
      rules: { gate_5h: 90, gate_7d: 98, tie_hours: 12, usage_refresh_seconds: 300, refresh_seconds: 30 },
      routing: { read: true, session_affinity: true, strategy: "fill-first", tiers: [10, 0] },
      providers: [claude, codex, agy],
      decisions,
    };
  }

  RN.samples = { now: scenario("now"), held: scenario("held"), short: scenario("short") };
})();
