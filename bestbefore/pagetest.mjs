// Runs the status page script against a fake DOM. Usage: node pagetest.mjs page.go
// The fake DOM has just enough of the real one for the page: elements and SVG
// nodes, a small selector engine (tags, ids, classes, attributes, descendants),
// events, focus, and an 800px layout so the charts draw.
import fs from "node:fs";
import assert from "node:assert/strict";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

// Selectors: groups of descendant chains of compounds. :hover and other
// states never match.
function compile(sel) {
  return sel.split(",").map(g => g.trim().split(/\s+/).map(part => {
    const m = { tag: null, id: null, cls: [], attrs: [], never: false };
    const re = /([#.]?)([\w-]+)|\[([\w-]+)(?:="([^"]*)")?\]|:([\w-]+)/g;
    for (let x; (x = re.exec(part));) {
      if (x[2] != null) { if (x[1] === "#") m.id = x[2]; else if (x[1] === ".") m.cls.push(x[2]); else m.tag = x[2].toLowerCase(); }
      else if (x[3] != null) m.attrs.push([x[3], x[4]]);
      else m.never = true;
    }
    return m;
  }));
}
function matchOne(n, m) {
  if (m.never || (m.tag && n.tagName.toLowerCase() !== m.tag) || (m.id && n.attrs.id !== m.id)) return false;
  if (!m.cls.every(c => n.has(c))) return false;
  return m.attrs.every(([k, v]) => k in n.attrs && (v == null || n.attrs[k] === v));
}
function matches(n, sel) {
  return compile(sel).some(chain => {
    if (!matchOne(n, chain[chain.length - 1])) return false;
    let i = chain.length - 2;
    for (let p = n.parent; i >= 0 && p; p = p.parent) if (matchOne(p, chain[i])) i--;
    return i < 0;
  });
}

// The page reads the clock for its refresh lock, so tests can move it forward.
const realNow = Date.now;
let skew = 0;
Date.now = () => realNow() + skew;

let doc;
class Style { setProperty(k, v) { this[k] = v; } }
class Node_ {
  constructor(tag) { this.tagName = tag; this.nodes = []; this.parent = null; this.attrs = {}; this.hidden = false; this.ownText = ""; this.listeners = {}; this.handlers = {}; this.value = ""; this.style = new Style(); }
  get className() { return this.attrs.class || ""; }
  set className(v) { this.attrs.class = String(v); }
  has(cls) { return this.className.split(" ").includes(cls); }
  get classList() {
    const set = list => { this.className = list.filter(Boolean).join(" "); };
    const list = () => this.className.split(" ").filter(Boolean);
    return {
      contains: c => this.has(c),
      add: c => { if (!this.has(c)) set([...list(), c]); },
      remove: c => set(list().filter(x => x !== c)),
      toggle: (c, on = !this.has(c)) => { if (on) this.classList.add(c); else this.classList.remove(c); return on; },
    };
  }
  get dataset() {
    const name = k => "data-" + k.replace(/[A-Z]/g, c => "-" + c.toLowerCase());
    return new Proxy({}, { get: (_, k) => this.attrs[name(k)], set: (_, k, v) => { this.attrs[name(k)] = String(v); return true; } });
  }
  get children() { return this.nodes.filter(n => n.tagName); }
  append(...kids) {
    for (let k of kids) {
      if (typeof k === "string" || typeof k === "number") k = { text: String(k) };
      else if (k.parent) k.remove();
      k.parent = this;
      this.nodes.push(k);
    }
  }
  before(k) { const p = this.parent; if (k.parent) k.remove(); k.parent = p; p.nodes.splice(p.nodes.indexOf(this), 0, k); }
  remove() { if (this.parent) { this.parent.nodes.splice(this.parent.nodes.indexOf(this), 1); this.parent = null; } }
  replaceChildren(...kids) { for (const n of this.nodes) n.parent = null; this.nodes = []; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return k in this.attrs ? this.attrs[k] : null; }
  addEventListener(type, fn) {
    (this.handlers[type] = this.handlers[type] || []).push(fn);
    this.listeners[type] = ev => { let r; for (const f of this.handlers[type]) r = f(ev || {}); return r; };
  }
  set textContent(v) { this.ownText = String(v); this.nodes = []; }
  get textContent() { return [this.ownText, ...this.nodes.map(c => c.text !== undefined ? c.text : c.textContent)].filter(Boolean).join(" ").replace(/\s+/g, " ").trim(); }
  set innerHTML(v) { this.html = String(v); this.nodes = []; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return n === doc.body; }
  matches(sel) { return matches(this, sel); }
  closest(sel) { for (let n = this; n; n = n.parent) if (n.tagName && n.matches(sel)) return n; return null; }
  querySelectorAll(sel) { return this.findAll(n => n.matches(sel)); }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  findAll(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.findAll(pred, out); } return out; }
  find(cls) { return this.findAll(n => n.has(cls))[0]; }
  // Layout: everything is 800px wide unless hidden or switched to a table.
  get clientWidth() { return this.hidden || this.closest(".as-table") ? 0 : 800; }
  get offsetWidth() { return 120; }
  scrollWidth = 800;
  scrollLeft = 0;
  getBoundingClientRect() { return { left: 0, top: 0, right: 800, bottom: 100, width: 800, height: 100 }; }
  getBBox() { return { x: +this.attrs.x || 0, y: (+this.attrs.y || 0) - 10, width: this.textContent.length * 6, height: 12 }; }
  focus() { doc.activeElement = this; if (this.listeners.focus) this.listeners.focus({}); }
  scrollIntoView() { this.scrolled = true; }
  createTHead() { const t = new Node_("thead"); this.append(t); return t; }
  createTBody() { const t = new Node_("tbody"); this.append(t); return t; }
  insertRow() { const r = new Node_("tr"); this.append(r); return r; }
  insertCell() { const c = new Node_("td"); this.append(c); return c; }
}

function page({ session = {}, local = {}, responses }) {
  const els = {};
  const body = new Node_("body");
  doc = { body, activeElement: body, hidden: false, documentElement: new Node_("html"), listeners: {} };
  for (const [id, tag] of [["#signin", "form"], ["#key", "input"], ["#msg", "p"], ["#out", "main"], ["#updated", "span"], ["#refresh", "button"]]) {
    els[id] = new Node_(tag);
    els[id].attrs.id = id.slice(1);
    body.append(els[id]);
  }
  els["#signin"].hidden = els["#refresh"].hidden = true;
  Object.assign(doc, {
    createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t),
    querySelector: s => els[s] || body.querySelector(s), querySelectorAll: s => body.querySelectorAll(s),
    addEventListener: (t, f) => { doc.listeners[t] = f; },
  });
  const calls = [], timers = [];
  const store = m => ({ getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  const env = {
    document: doc, window: { self: 1, top: 1, addEventListener() {} },
    sessionStorage: store(session), localStorage: store(local), location: { host: "proxy.example:8317" }, navigator: { userAgent: "test-agent" },
    setInterval: f => { timers.push(f); return 0; },
    fetch: async (url, opts) => {
      calls.push({ url, auth: opts.headers.Authorization });
      const r = responses.shift();
      if (r.throws) throw new Error(r.throws);
      return { ok: r.status === 200, status: r.status, json: async () => JSON.parse(JSON.stringify(r.body)) };
    },
  };
  new Function(...Object.keys(env), js)(...Object.values(env));
  return { els, calls, timers, doc, out: els["#out"], root: doc.documentElement };
}
const tick = (ms = 0) => new Promise(r => setTimeout(r, ms));
let passed = 0;
async function test(name, f) { await f(); passed++; console.log("PASS " + name); }
async function loaded(body, more = []) {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [{ status: 200, body }, ...more] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  return p;
}
// Refresh is locked for a minute after each read, so wait it out and click.
const again = els => { skew += 61e3; return els["#refresh"].listeners.click(); };
const byFk = (root, fk) => root.findAll(n => n.attrs["data-fk"] === fk)[0];
const lines = sum => sum.findAll(n => n.tagName === "path" && n.has("ln"));
// The text a reader sees before opening an eye button: popovers and hidden elements left out.
const seen = n => n.text !== undefined ? n.text : n.hidden || n.has("pop") ? "" : [n.ownText, ...n.nodes.map(seen)].filter(Boolean).join(" ").replace(/\s+/g, " ").trim();
const pops = n => n.findAll(c => c.has("pop")).map(c => c.textContent);
const key = (k, extra = {}) => ({ key: k, preventDefault() {}, stopPropagation() {}, ...extra });

const now = "2026-12-19T20:15:00+05:30";
const at = minutes => new Date(Date.parse(now) + minutes * 60000).toISOString();
const unix = minutes => Date.parse(now) / 1000 + minutes * 60;
// pace_per_hour is the pace that leaves unused at the reset, or a 5-hour window's average so far.
const win = (used, mins, unused, source = "headers") => ({ used_percent: used, running: true, pace_per_hour: unused == null ? used / (300 - mins) * 60 : Math.max(0, 100 - unused - used) / mins * 60, resets_at: at(mins), starts_at: at(mins - (unused == null ? 300 : 10080)), projected_unused_percent: unused, source, observed_at: at(source === "headers" ? -2 / 3 : -3) });
// A day of 10-minute readings, rising to the weekly use, with a 5-hour window in the last few hours.
const day = (week, short) => Array.from({ length: 145 }, (_, i) => [unix(-1440 + i * 10), Math.round(week * (0.6 + 0.4 * i / 144) * 10) / 10, i > 120 ? short : 0]);
const ranking = {
  version: "dev", now, fetched_at: at(-1 / 6), stale: false,
  rules: { gate_5h: 90, gate_7d: 98, tie_hours: 12, refresh_seconds: 30, usage_refresh_seconds: 300 },
  routing: { read: true, session_affinity: true, strategy: "fill-first", tiers: [30, 20, 0] },
  providers: [
    { provider: "claude", quota_supported: true, next: "a", projected_switch: { at: at(34), to: "b", account: "a", window: "5-hour", gate: 90 }, places: [
      { id: "a", label: "alex@example.com", priority: 20, tier: 2, ahead_of_tier: 1, group: "ready", week: win(59, 1335, 32), five_hour: { ...win(76, 115), gate_at: at(34) }, history: day(59, 76) },
      { id: "b", label: "work@example.com", priority: 30, tier: 1, group: "ready", week: win(18, 6930, 42, "provider"), five_hour: win(12, 138, null, "provider") },
    ], not_offered: [{ id: "c", label: "backup@example.com", priority: 0, tier: 3, why: "Cooling down", usage_error: "The provider returned HTTP 429", retry_at: at(8) }] },
    { provider: "codex", quota_supported: true, next: "d", projected_switch: { at: at(91), account: "e", window: "5-hour", to: "e" }, places: [
      { id: "d", label: "team@example.com", priority: 30, tier: 1, group: "ready", week: win(31, 5670, 29), five_hour: win(19, 180), history: day(31, 19) },
      { id: "e", label: "studio@example.com", priority: 30, tier: 1, group: "held back", reason: "5-hour window 99% used, limit 90%", week: win(74, 2480, 2, "provider"), five_hour: win(99, 91, null, "provider") },
    ] },
    ...["antigravity", "minimax", "xai"].map(provider => ({ provider, quota_supported: false, places: [{ label: provider + "@example.com", tier: 1 }] })),
  ],
  decisions: [
    { at: at(-1), providers: "claude", chosen: "a", label: "alex@example.com", tier: 2, reason: "Ordered by weekly reset" },
    { at: at(-5), providers: "antigravity", reason: "No offered account has quota data" },
    { at: at(-8), providers: "codex", chosen: "d", label: "team@example.com", tier: 1, reason: "Ordered by weekly reset" },
  ],
};

const reset = (action, expires, extra = {}) => ({ label: "Full reset (Weekly + 5 hr)", action, expires_at: at(expires), ...extra });
const withResets = structuredClone(ranking);
{
  const [[a, b], [, e]] = withResets.providers.map(p => p.places);
  a.use_up_by = at(1000);
  a.resets = [reset("burn", 1200, { use_by: at(1000), worth_percent: 59, best_worth_percent: 95 }), reset("save", 30 * 1440, { best_week_from: at(23 * 1440), best_week_to: at(30 * 1440) })];
  b.resets = [reset("scoped", 70 * 1440, { label: "One Fable reset" })];
  e.resets = [reset("use", 2 * 1440, { use_by: at(2 * 1440), worth_percent: 100, best_worth_percent: 100 })];
  e.reset_error = "The provider returned HTTP 500";
}

await test("next accounts, status, gate forecast, reset forecast and local times", async () => {
  const { els, calls, out } = await loaded(ranking);
  assert.deepEqual(calls, [{ url: "/v0/management/bestbefore/ranking", auth: "Bearer k1" }]);
  assert(els["#signin"].hidden && !els["#refresh"].hidden);
  assert.match(els["#updated"].textContent, /10s ago/);
  const [c, x] = out.findAll(n => n.has("summary")).map(n => n.textContent);
  assert.match(c, /Claude alex@example.com 32% will expire .*22h 15m.*Weekly 59%.*5-hour 76%.*34m.*90% 5-hour gate.*work@example.com/);
  assert(c.includes(new Date(at(34)).toLocaleString(undefined, { weekday: "short", hour: "2-digit", minute: "2-digit" })));
  assert.match(x, /Codex team@example.com 29% will expire.*1h 31m.*5-hour window resets for studio@example.com/);
  assert(out.find("summary").find("ev-a") && !out.findAll(n => n.has("summary"))[1].find("ev-a"), "a gate crossing is amber, a reset is not");
  // The summary chart comes first, so "Next new session" is a heading below it.
  const kids = out.children;
  assert(kids[0].has("sum") && kids[1].has("after-top") && kids[1].textContent.startsWith("Next new session"));
});

await test("weekly use: one line per account in use, in the account's color", async () => {
  const { out } = await loaded(ranking);
  const sum = out.find("sum");
  const color = id => lines(sum).find(p => p.attrs["data-k"] === id).attrs.style;
  // Colors follow provider order, then priority, then ID: c has no weekly reading, so it takes none.
  assert.deepEqual(["b", "a", "d", "e"].map(color), ["stroke:var(--c1)", "stroke:var(--c2)", "stroke:var(--c3)", "stroke:var(--c4)"]);
  assert.equal(sum.findAll(n => n.has("sum-item")).length, 4);
  assert.equal(sum.findAll(n => n.has("strip")).length, 4);
  assert.deepEqual(sum.findAll(n => n.has("dlab")).map(n => n.textContent), ["Claude alex", "Claude work", "Codex team", "Codex studio"]);
  assert.match(sum.find("sum-idle").textContent, /Not in use: Claude backup@example.com, no week running\./);
  assert.match(sum.find("tc-box").attrs["aria-label"], /Claude alex: 59% now, 32% unused at the reset.*Codex studio: 74% now/);
  // Every card of an account in use carries its color.
  const swatch = out.findAll(n => n.has("card")).map(c => c.find("sw-line") && c.find("sw-line").style["--k"]);
  assert.deepEqual(swatch, ["var(--c2)", "var(--c1)", undefined, "var(--c3)", "var(--c4)"]);
  // The table twin lists every account at noon and midnight over the 14 days.
  assert.match(sum.find("tc-table").textContent, /Time Claude alex Claude work Codex team Codex studio/);
});

await test("picking an account brings its line forward and survives a refresh", async () => {
  const { out, els } = await loaded(ranking, [{ status: 200, body: ranking }]);
  const pick = byFk(out, "pick:d");
  pick.listeners.click();
  const check = () => {
    const sum = out.find("sum"), fig = sum.find("tc");
    assert(fig.has("focus"));
    assert(lines(sum).every(p => p.has("off") === (p.attrs["data-k"] !== "d")));
    assert(sum.findAll(n => n.has("sum-item")).every(i => i.has("on") === (i.attrs["data-k"] === "d")));
    assert.equal(byFk(sum, "pick:d").attrs["aria-pressed"], "true");
  };
  check();
  await again(els);
  check();
  byFk(out, "pick:d").listeners.click();
  assert(!out.find("sum").find("tc").has("focus"));
});

await test("pinning a moment shows every account, survives a refresh, and Escape clears it", async () => {
  const { out, els } = await loaded(ranking, [{ status: 200, body: ranking }]);
  const hit = () => { const svg = out.find("sum").find("tc-box").children[0]; return svg.children[svg.children.length - 1]; };
  hit().listeners.pointermove({ clientX: 200, pointerType: "mouse" });
  hit().listeners.click();
  const shown = () => {
    const sum = out.find("sum"), tip = sum.find("tip");
    assert(!sum.find("pinchip").hidden && /Pinned at/.test(sum.find("pinchip").textContent));
    assert(!tip.hidden && tip.findAll(n => n.has("tr")).length === 4, "the tooltip lists every account");
  };
  shown();
  const pinned = out.find("pinchip").textContent;
  await again(els);
  shown();
  assert.equal(out.find("pinchip").textContent, pinned);
  out.find("sum").find("tc-box").listeners.keydown(key("Escape"));
  assert(out.find("pinchip").hidden && out.find("sum").find("tip").hidden);
});

await test("dragging across a chart zooms into that range, survives a refresh, and resets", async () => {
  const { out, els } = await loaded(ranking, [{ status: 200, body: ranking }]);
  const fig = () => out.find("sum").find("tc");
  const hit = () => { const svg = fig().find("tc-box").children[0]; return svg.children[svg.children.length - 1]; };
  const labels = () => fig().find("tc-box").children[0].find("grid").children.filter(n => n.tagName === "text").map(n => n.textContent);
  const days = labels();
  assert(!fig().has("zoomed") && byFk(out, "zoom:sum").hidden);
  hit().listeners.pointerdown({ clientX: 200, pointerId: 1, pointerType: "mouse" });
  hit().listeners.pointermove({ clientX: 260, pointerType: "mouse" });
  const brush = fig().find("tc-brush");
  assert(brush.style.display === "" && +brush.attrs.width === 60, "the brush follows the drag");
  hit().listeners.pointerup({ clientX: 260, pointerType: "mouse" });
  hit().listeners.click();
  const zoomed = () => {
    assert(fig().has("zoomed") && !byFk(out, "zoom:sum").hidden);
    assert(labels().some(t => /\d:\d\d/.test(t)), "a zoomed axis labels hours, not just days");
    assert(out.find("pinchip").hidden, "a drag doesn't pin a moment");
  };
  zoomed();
  assert(fig().find("lines").attrs["clip-path"], "lines are cut at the plot's edges");
  await again(els);
  zoomed();
  hit().listeners.dblclick();
  assert(!fig().has("zoomed") && byFk(out, "zoom:sum").hidden);
  assert.deepEqual(labels(), days);
  // A short drag is a click, which pins.
  hit().listeners.pointerdown({ clientX: 300, pointerId: 1, pointerType: "mouse" });
  hit().listeners.pointerup({ clientX: 302, pointerType: "mouse" });
  hit().listeners.click();
  assert(!fig().has("zoomed") && !out.find("pinchip").hidden);
  // The keyboard zooms too: + in, - out, 0 back to the whole chart.
  const box = byFk(out, "chart:week:a"), week = () => box.parent;
  box.focus();
  box.listeners.keydown(key("+"));
  assert(week().has("zoomed"));
  box.listeners.keydown(key("0"));
  assert(!week().has("zoomed"));
  box.listeners.keydown(key("+"));
  byFk(out, "zoom:week:a").listeners.click();
  assert(!week().has("zoomed"));
});

await test("explanations sit behind eye buttons", async () => {
  const { out, doc } = await loaded(ranking);
  const eyes = out.findAll(n => n.has("eye"));
  assert(eyes.length >= 9, "one per section, summary and card");
  for (const e of eyes) {
    const pop = e.parent.find("pop");
    assert(pop && pop.attrs.role === "tooltip" && e.attrs["aria-describedby"] === pop.attrs.id && /^About /.test(e.attrs["aria-label"]));
  }
  const weekly = byFk(out, "about:weekly use");
  assert.match(weekly.parent.find("pop").textContent, /drag across it to zoom in.*Measured At this pace/);
  assert.match(seen(out.find("sum")), /^Weekly use Table/, "the chart's heading has no paragraph under it");
  weekly.listeners.click();
  assert(weekly.parent.has("open"));
  doc.listeners.pointerdown({ target: out });
  assert(!weekly.parent.has("open"), "a tap elsewhere closes it");
  assert.match(pops(out.find("summary"))[0], /Its week resets first among ready accounts|5-hour reset breaks the tie/);
});

await test("account cards: status, charts, alerts and where readings came from", async () => {
  const { out } = await loaded(ranking);
  const [a, b, c, d, e] = out.findAll(n => n.has("card"));
  assert(a.has("next") && d.has("next") && !b.has("next"));
  assert.match(seen(a), /^alex@example.com Claude · week resets .*, in 22h 15m 32% will expire Next Tier 2 Ahead of tier 1 This week 59% used · 32% unused at reset Table/);
  assert.match(seen(a), /5-hour windows, last 24 hours 76% used · resets in 1h 55m Table /);
  // The eye beside the name explains the status and where the readings came from.
  assert.deepEqual(pops(a), ["At this pace 32% of the week is still unused when it resets in 22h 15m. Use 1.8%/h to finish it, now 0.4%/h. Readings: Last proxied response, 40s ago."]);
  assert(!a.find("held"), "red for expiring quota doesn't say the account is held back");
  assert.equal(a.findAll(n => n.tagName === "svg" && n.attrs.width).length, 2, "both charts draw");
  assert.match(b.textContent, /No history yet/);
  assert.match(pops(b)[0], /Readings: Provider, 3m ago\.$/);
  assert.match(seen(c), /^backup@example.com Claude Cooling down Tier 3 Provider check failed\. The provider returned HTTP 429\. Next check in 8m\.$/);
  assert.match(e.textContent, /Held back Tier 1 5-hour window 99% used, limit 90%\. New sessions go elsewhere until .*\. This week/);
  assert(e.find("alert").has("held"));
  // Amber starts 10 points below the gate: d's week reaches 98% before its reset.
  assert.match(pops(out.find("accounts"))[0], /Lines turn amber 10 points below a gate/);
  assert(!/Lines turn amber/.test(seen(out)), "explanations stay behind the eye buttons");
});

await test("banked resets: what to do with each, when, and where the charts show it", async () => {
  const plain = await loaded(ranking);
  assert(!plain.out.find("resets") && !plain.out.find("gem"), "no resets, no panel");
  const { out } = await loaded(withResets);
  const panel = out.find("resets"), rows = panel.findAll(n => n.has("rs-row"));
  const when = m => new Date(at(m)).toLocaleString(undefined, { weekday: "short", hour: "2-digit", minute: "2-digit" });
  // Due ones first, then by deadline; saved ones and the ones that don't count last.
  assert.deepEqual(rows.map(n => n.attrs["data-action"] + " " + n.find("rs-who").find("nm").textContent), ["use studio@example.com", "burn alex@example.com", "save alex@example.com", "scoped work@example.com"]);
  assert.match(seen(panel), /^Banked resets 1 to use now /);
  assert.match(seen(rows[0]), /Use now Expires .*, in 2d 0h Adds 100% of a week$/);
  assert(seen(rows[1]).includes("Use up first by " + when(1000)) && /Claude · Full reset .*Adds 59% of a week, up to 95%$/.test(seen(rows[1])));
  assert.match(seen(rows[2]), /Save .* to .* Expires .*, in 30d 0h$/);
  assert.match(seen(rows[3]), /Not in the order Expires/);
  // The bar runs to the best moment, and on, fainter, to the expiry.
  assert.equal(rows[1].findAll(n => n.has("rs-seg")).length, 2);
  assert(rows[1].find("rs-gem") && rows[1].find("rs-end") && !rows[2].find("rs-gem"));
  assert.match(pops(panel)[0], /Claude keeps its weekly reset day.*Codex starts a new week.*Best Before doesn't use resets for you/);
  // The weekly chart marks each expiry in range on the account's strip, and its card marks the best moment.
  assert.deepEqual(out.find("sum").findAll(n => n.has("gem")).map(n => n.parent.attrs["data-k"]), ["a", "e"]);
  const [a, , , , e] = out.findAll(n => n.has("card"));
  assert(seen(a).includes("Reset by " + when(1000)) && a.findAll(n => n.has("pl")).map(n => n.textContent).join() === "Now,Reset by");
  assert.match(e.textContent, /Use reset now.*Use its banked reset now\. It adds 100% of a week.*\/usage/);
  assert.match(e.textContent, /Couldn't read when its banked resets expire\. The provider returned HTTP 500\./);
  assert.match(pops(out.find("summary"))[0], /banked reset, which adds the most once this week is used up/);
});

await test("after a refill the pace counts from it", async () => {
  const week = { ...win(20, 5080, null), pace_per_hour: 1.2, starts_at: at(-5000), refilled_at: at(-1000) };
  const { out } = await loaded({ ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "r", places: [{ id: "r", label: "r@example.com", group: "ready", week, five_hour: win(1, 280), history: day(20, 1) }] }] });
  // 20% in 1000 minutes is over 100% by the reset; from the week's start it would be 40%.
  assert.match(out.find("card").textContent, /100% at reset/);
  assert.deepEqual(out.find("card").findAll(n => n.has("pl")).map(n => n.textContent), ["Now", "Refilled"]);
  // Too early to call slow, though the week itself began days ago.
  assert.equal(out.find("sum-item").find("pill").textContent, "Just refilled");
});

await test("the status of each window: on track, near a gate, fast pace, at the gate", async () => {
  const p = (id, week, five) => ({ id, label: id, group: "ready", week, five_hour: five });
  const fast = { ...win(40, 3000, 0), gate_at: at(2000) };
  const body = { ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "g", places: [
    p("g", win(40, 3000, 8), win(20, 100)), p("near", win(89, 3000, 5), win(20, 100)), p("fast", fast, win(20, 100)),
    { ...p("gate", win(99, 3000, 0), win(20, 100)), group: "held back", reason: "Weekly window 99% used, limit 98%" },
    p("unused", { used_percent: 0, running: false }, { used_percent: 0, running: false }),
    p("refused", win(10, 3000, 80), { ...win(5, 100), blocked: true }),
  ] }] };
  const { out } = await loaded(body);
  const pills = out.find("accounts").findAll(n => n.has("card")).map(c => c.findAll(n => /st-/.test(n.className)).map(n => n.className.split(" ")[1] + " " + n.textContent).join(", "));
  assert.deepEqual(pills, ["st-g On track", "st-a Near limit", "st-a Fast pace", "st-r Held back", "st-g Unused", "st-a 80% will expire, st-r Refused"]);
});

await test("quota about to expire: amber, red in the last day, and never for a new week", async () => {
  const p = (id, week, five = win(20, 100)) => ({ id, label: id, group: "ready", week, five_hour: five });
  const places = [
    p("slow", win(8, 5640, 88)), p("fine", win(80, 3000, 10)), p("over", win(80, 3000, 11)),
    p("last", win(46, 162, 47)), p("day", win(22, 1440, 78)), p("almost", win(85, 162, 9)),
    p("new", { ...win(0, 9240, 100), starts_at: at(-840) }),
    p("burst", win(46, 162, 47), { ...win(82, 100), gate_at: at(30) }),
    p("shut", win(46, 162, 47), { ...win(5, 100), blocked: true }),
    p("full", win(99, 162, 1)),
  ];
  const { out } = await loaded({ ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "slow", places }] });
  const pills = Object.fromEntries(out.find("accounts").findAll(n => n.has("card")).map(c => [c.attrs["data-acct"], c.findAll(n => n.has("pill") && /st-/.test(n.className)).map(n => n.className.split(" ")[1] + " " + n.textContent).join(", ")]));
  assert.deepEqual(pills, {
    slow: "st-a 88% will expire", fine: "st-g On track", over: "st-a 11% will expire",
    last: "st-r 47% will expire", day: "st-r 78% will expire", almost: "st-g On track",
    new: "st-n New week", burst: "st-r 47% will expire", shut: "st-r 47% will expire, st-r Refused", full: "st-r At the gate",
  });
  // The cards keep the routing order, and red ones stand out in place.
  const items = out.findAll(n => n.has("sum-item")), item = id => items.find(i => i.attrs["data-k"] === id);
  assert.deepEqual(items.map(i => i.attrs["data-k"]), places.map(x => x.id));
  assert.deepEqual(items.filter(i => i.has("lose-r")).map(i => i.attrs["data-k"]), ["last", "day", "burst", "shut"]);
  // Paces read per hour in the last day and per day before it.
  assert.match(item("last").textContent, /46% used 2h 42m left Use 19%\/h to finish it, now 2\.6%\/h$/);
  assert.match(item("slow").textContent, /8% used 3d 22h left Use 23%\/day to finish it, now 1%\/day$/);
  assert(!item("full").find("need"), "nothing left to use up");
  // The hatched part of the bar runs from the projection to the gate, and the chart draws the same gap.
  const lose = item("last").find("lose");
  assert(lose.style.left === "53%" && lose.style.width === "45%" && lose.style["--lose"] === "var(--r)");
  assert(!item("fine").find("lose"));
  const loss = out.find("sum").findAll(n => n.has("loss")).map(n => n.attrs["data-k"] + " " + n.attrs.style);
  assert(loss.includes("last stroke:var(--r)") && loss.includes("slow stroke:var(--a)") && !loss.some(l => /^(fine|new|full) /.test(l)));
});

await test("expiring quota: disabled accounts, a low gate and a fast pace", async () => {
  const one = (x, rules = {}) => ({ ...ranking, rules: { ...ranking.rules, ...rules }, providers: [{ provider: "claude", quota_supported: true, places: [{ id: "far", label: "far", group: "ready", week: win(8, 5640, 88), five_hour: win(20, 100) }], not_offered: [], ...x }] });
  const off = await loaded(one({ not_offered: [{ id: "off", label: "off", why: "Disabled", week: win(46, 162, 47), five_hour: win(20, 100) }] }));
  const items = off.out.findAll(n => n.has("sum-item"));
  assert.deepEqual(items.map(i => i.attrs["data-k"]), ["far", "off"], "a disabled account comes last");
  assert.deepEqual(items.map(i => i.find("sum-n")?.textContent), ["1", undefined], "a disabled account gets no sessions, so it has no number");
  assert(!items[1].has("lose-r") && items[1].find("pill").textContent === "Disabled");
  const status = async (week, gate_7d) => (await loaded(one({ places: [{ id: "x", label: "x", group: "ready", week, five_hour: win(20, 100) }] }, { gate_7d }))).out.find("sum-item").find("pill").textContent;
  assert.equal(await status(win(40, 3000, 20), 80), "On track", "a week that ends at a gate of 80% isn't slow");
  assert.equal(await status(win(40, 3000, 35), 80), "35% will expire");
  assert.equal(await status({ ...win(40, 3000, 15), gate_at: at(2500) }, 80), "Fast pace");
});

await test("an account held back by its 5-hour window still warns", async () => {
  const held = { group: "held back", reason: "5-hour window 93% used, limit 90%", five_hour: win(93, 100) };
  const places = [{ id: "fine", label: "fine", group: "ready", week: win(80, 3000, 10), five_hour: win(20, 100) },
    { id: "later", label: "later", week: win(8, 5640, 88), ...held }, { id: "soon", label: "soon", week: win(56, 111, 33), ...held }];
  const { out } = await loaded({ ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "fine", places }] });
  const items = out.findAll(n => n.has("sum-item")), labels = i => i.findAll(n => n.has("pill")).map(n => n.textContent);
  assert.deepEqual(items.map(i => [i.attrs["data-k"], i.has("lose-r"), ...labels(i)]), [
    ["fine", false, "On track", "Next"], ["later", false, "88% will expire", "Held back"], ["soon", true, "33% will expire", "Held back"]]);
  assert.match(out.findAll(n => n.attrs["data-acct"] === "soon")[0].find("held").textContent, /93% used, limit 90%\. New sessions go elsewhere/, "its card still says why");
});

await test("cards run in session order, numbered for each provider", async () => {
  const { out } = await loaded(ranking);
  const provs = out.findAll(n => n.has("sum-prov"));
  assert.deepEqual(provs.map(p => [p.find("sub").textContent, ...p.findAll(n => n.has("sum-item")).map(i => i.find("sum-n").textContent + " " + i.attrs["data-k"])]),
    [["Claude", "1 a", "2 b"], ["Codex", "1 d", "2 e"]]);
  assert.deepEqual(provs.map(p => p.style["--n"]), [2, 2], "a provider's share of the strip follows its number of accounts");
  assert.deepEqual(out.findAll(n => n.has("sum-n") && n.has("first")).map(n => n.textContent), ["1", "1"]);
  // The strip sits under the chart, which has the panel's full width and its own height.
  const kids = out.find("sum").children.map(n => n.className.split(" ")[0]);
  assert.deepEqual(kids.slice(0, 3), ["sum-head", "tc", "sum-order"]);
  assert.equal(byFk(out, "chart:sum").style.height, "342px", "four accounts: a 250px plot, its axis and four strips");
});

await test("the card strip scrolls sideways, counts what is hidden and keeps its place", async () => {
  const places = Array.from({ length: 7 }, (_, i) => ({ id: "p" + i, label: "p" + i, group: "ready", week: i === 6 ? win(46, 162, 47) : win(40, 3000 + i, 30), five_hour: win(20, 100) }));
  const body = { ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "p0", places }] };
  const { out, els } = await loaded(body, [{ status: 200, body }]);
  assert(out.find("sum-more").hidden, "no button until the cards overflow");
  // Seven 256px cards with 10px gaps in an 800px strip.
  const layout = left => {
    const legend = out.find("sum-legend"), more = out.find("sum-more");
    legend.scrollWidth = 1852;
    if (left != null) legend.scrollLeft = left;
    legend.findAll(n => n.has("sum-item")).forEach((c, i) => { c.getBoundingClientRect = () => ({ left: i * 266 - legend.scrollLeft, right: i * 266 + 256 - legend.scrollLeft }); });
    legend.scrollTo = o => { legend.scrollLeft = Math.min(o.left, 1052); legend.listeners.scroll(); };
    out.find("sum-order")._fit();
    return { legend, more };
  };
  let { legend, more } = layout();
  assert(!more.hidden && legend.has("more"));
  assert.equal(more.textContent, "4 more, 1 expiring");
  assert(more.has("lose"), "a hidden account that is losing quota turns the button red");
  more.listeners.click();
  assert.equal(legend.scrollLeft, 640);
  assert.equal(more.textContent, "2 more, 1 expiring");
  more.listeners.click();
  assert.equal(more.textContent, "Back to the first");
  assert(more.has("end") && !more.has("lose"));
  await again(els);
  ({ legend, more } = layout());
  assert.equal(legend.scrollLeft, 1052, "a refresh keeps the strip where it was");
  more.listeners.click();
  assert.equal(legend.scrollLeft, 0);
});

await test("a week that began minutes ago has no estimate yet", async () => {
  const fresh = { used_percent: 1, running: true, starts_at: at(-20), resets_at: at(10080 - 20), source: "headers", observed_at: at(-1) };
  const body = { ...ranking, history_error: "open /x/history.json.tmp: permission denied", providers: [{ provider: "claude", quota_supported: true, next: "f", places: [{ id: "f", label: "fresh@example.com", group: "ready", week: fresh, five_hour: win(1, 280) }] }] };
  const { out } = await loaded(body);
  assert.match(out.textContent, /Could not keep the full usage history on disk\. open \/x\/history\.json\.tmp: permission denied/);
  const sum = out.find("sum");
  assert.equal(lines(sum).length, 1);
  assert.equal(sum.findAll(n => n.has("proj")).length, 0, "no projection before an hour of the week");
  assert.match(sum.find("sum-pick").title, /1% now · no estimate yet/);
  assert.match(sum.find("sum-pick").textContent, /New week Next 1% used 6d 23h left Use 14%\/day to finish it$/);
  assert.match(out.find("card").textContent, /This week 1% used Table/);
});

await test("missing quota, disabled accounts and headers-only mode", async () => {
  const p = { provider: "claude", quota_supported: true, places: [{ id: "1", label: "First", group: "no data" }, { id: "2", label: "Second", group: "no data", usage_error: "The core's api-call route returned HTTP 404" }, { id: "k", label: "Key", group: "no data", api_key: true }], not_offered: [{ id: "3", label: "Third", why: "Disabled" }] };
  const { out } = await loaded({ ...ranking, providers: [p] });
  assert.match(seen(out), /Weekly use No subscription has a weekly window running\..*The core decides.*No account has a quota reading.*First.*background.*Second.*HTTP 404.*Key.*API keys report quota only on proxied responses.*Third Claude Disabled/);
  assert(!lines(out).length && !out.find("next"));
  const off = await loaded({ ...ranking, providers: [p], rules: { ...ranking.rules, usage_refresh_seconds: 0 } });
  assert.match(off.out.textContent, /Provider checks are off/);
});

await test("no account list, stale data and disabled or unknown routing", async () => {
  const empty = await loaded({ ...ranking, fetched_at: null, providers: [], decisions: [] });
  assert.match(empty.out.textContent, /Waiting for the first account list.*None yet/);
  assert(!empty.out.find("sum"));
  for (const body of [{ stale: true, error: "timeout" }, { routing: { read: true, session_affinity: false } }]) {
    const { out } = await loaded({ ...ranking, ...body });
    assert.match(out.textContent, body.stale ? /timeout.*too old.*Last known accounts/ : /Session affinity is off/);
    assert(!out.find("next") && !out.find("event") && !out.find("nextp"));
  }
  const unknown = await loaded({ ...ranking, routing: { read: false, error: "HTTP 404" } });
  assert.match(unknown.out.textContent, /routing settings.*HTTP 404/);
});

await test("no forecast, all held, one account, no reset and refusal", async () => {
  const held = ranking.providers[1].places[1];
  const p = { provider: "codex", quota_supported: true, next: held.id, places: [held, { ...held, id: "f", week: { used_percent: 99, running: false } }] };
  const { out } = await loaded({ ...ranking, providers: [p] });
  assert.match(out.textContent, /Every account is held back.*No switch.*99% used · reset time unknown.*The weekly reset time is unknown/);
  const fresh = await loaded({ ...ranking, providers: [{ ...p, places: [{ ...held, group: "ready", week: null, five_hour: { used_percent: 0, running: false } }, { ...held, id: "f" }] }] });
  assert.match(fresh.out.textContent, /Not enough usage or reset data.*No reading for the weekly window yet.*No window running/);
  const one = await loaded({ ...ranking, providers: [{ ...p, places: [held] }] });
  assert.match(one.out.textContent, /only one available account/);
});

await test("routing totals and recent decisions", async () => {
  const { out } = await loaded(ranking);
  assert.match(out.textContent, /Session affinity on/);
  assert.match(out.find("routing").textContent, /fill-first.*Best Before picked 2.*Core tiers picked 1/);
  assert.match(out.find("choices").textContent, /Antigravity Left to the core No offered account has quota data/);
  const full = await loaded({ ...ranking, decisions: Array(40).fill(ranking.decisions[0]) });
  assert.match(full.out.textContent, /Last 40 routing requests.*Show 35 more/);
});

await test("tables, focus and a redraw that waits for the keyboard", async () => {
  const { out, els, doc } = await loaded(ranking, [{ status: 200, body: ranking }, { status: 200, body: ranking }, { status: 200, body: ranking }]);
  byFk(out, "table:sum").listeners.click();
  assert(out.find("sum").find("tc").has("as-table"));
  const go = byFk(out, "card:d");
  go.listeners.click();
  assert(out.findAll(n => n.has("card"))[3].scrolled && doc.activeElement === out.findAll(n => n.has("card"))[3]);
  byFk(out, "pick:b").focus();
  await again(els);
  assert(out.find("sum").find("tc").has("as-table") && byFk(out, "table:sum").textContent === "Chart", "the table stays a table");
  assert(doc.activeElement === byFk(out, "pick:b") && doc.activeElement.isConnected, "focus comes back to the same button");
  // With focus on a chart, a refresh waits until focus leaves it.
  byFk(out, "table:sum").listeners.click();
  const box = byFk(out, "chart:week:a"), before = out.find("sum");
  box.focus();
  await again(els);
  assert.equal(out.find("sum"), before, "no redraw under the keyboard");
  doc.activeElement = doc.body;
  out.listeners.focusout();
  await tick(100);
  assert.notEqual(out.find("sum"), before);
  assert(!out.find("sum").find("tc").has("as-table"));
});

await test("preserves other providers across refreshes and keeps last result on error", async () => {
  const { out, els } = await loaded(ranking, [{ status: 200, body: ranking }, { throws: "Failed to fetch" }]);
  const other = out.find("other");
  assert.match(other.textContent, /3 accounts.*Antigravity.*MiniMax.*xAI/);
  other.open = true; other.listeners.toggle();
  await again(els);
  assert(out.find("other") !== other && out.find("other").open);
  await again(els);
  assert.match(els["#msg"].textContent, /Failed to fetch/);
  assert.match(out.textContent, /alex@example.com/);
});

await test("refresh is locked for a minute and the page rereads every 10 minutes", async () => {
  const { els, calls, timers, doc } = await loaded(ranking, [{ status: 200, body: ranking }, { status: 200, body: ranking }]);
  const b = els["#refresh"], second = () => timers.forEach(f => f());
  assert(b.disabled && b.textContent === "Refresh in 60s");
  await b.listeners.click();
  assert.equal(calls.length, 1, "a click during the lock doesn't read");
  skew += 30e3; second();
  assert(b.disabled && b.textContent === "Refresh in 30s");
  assert.match(els["#updated"].textContent, /^Updated 40s ago$/);
  skew += 31e3; second();
  assert(!b.disabled && b.textContent === "Refresh");
  assert.equal(calls.length, 1, "no reread before 10 minutes");
  await b.listeners.click();
  assert(calls.length === 2 && b.disabled);
  doc.hidden = true;
  skew += 11 * 60e3; second(); await tick();
  assert.equal(calls.length, 2, "a hidden tab doesn't reread");
  assert.match(els["#updated"].textContent, /^Updated 11m/);
  doc.hidden = false;
  second(); await tick();
  assert(calls.length === 3 && b.disabled, "a shown tab rereads once it's due");
});

await test("sign-in, typed key and 401 cleanup", async () => {
  const session = {};
  const { els, calls, out } = page({ session, responses: [{ status: 200, body: ranking }, { status: 401 }] });
  assert(!els["#signin"].hidden && !calls.length);
  els["#key"].value = " typed ";
  els["#signin"].listeners.submit({ preventDefault() {} }); await tick();
  assert(calls[0].auth === "Bearer typed" && session["bestbefore-key"] === "typed" && els["#signin"].hidden && !els["#key"].value);
  await again(els);
  assert(!els["#signin"].hidden && els["#refresh"].hidden && !("bestbefore-key" in session) && !out.children.length);
});

await test("Management Center remembered key and theme", async () => {
  const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|proxy.example:8317");
  const plain = new TextEncoder().encode(JSON.stringify({ state: { managementKey: "panel-key" } }));
  const enc = "enc::v2::" + btoa(String.fromCharCode(...plain.map((b, i) => b ^ seed[i % seed.length])));
  for (const theme of ["dark", "white"]) {
    const { calls, root } = page({ local: { "cli-proxy-auth": enc, "cli-proxy-theme": JSON.stringify({ state: { theme } }) }, responses: [{ status: 200, body: ranking }] });
    await tick();
    assert.equal(calls[0].auth, "Bearer panel-key");
    assert.equal(root.attrs["data-theme"], theme === "dark" ? "dark" : "light");
  }
});

console.log(passed + " tests passed");
