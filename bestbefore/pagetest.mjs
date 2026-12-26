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

// The page reads the clock for its lock and its countdown, so here the clock
// stands still and tests move it forward.
const started = Date.now();
let skew = 0;
Date.now = () => started + skew;

let doc;
// Texts of neighbors joined by a space, but none before a comma or a full stop.
const tidy = list => list.filter(Boolean).join(" ").replace(/\s+/g, " ").replace(/ ([.,;:])/g, "$1").trim();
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
  removeAttribute(k) { delete this.attrs[k]; }
  get tabIndex() { return +(this.attrs.tabindex ?? -1); }
  set tabIndex(v) { this.attrs.tabindex = String(v); }
  addEventListener(type, fn) {
    (this.handlers[type] = this.handlers[type] || []).push(fn);
    this.listeners[type] = ev => { let r; for (const f of this.handlers[type]) r = f(ev || {}); return r; };
  }
  set textContent(v) { this.ownText = String(v); this.nodes = []; }
  get textContent() { return tidy([this.ownText, ...this.nodes.map(c => c.text !== undefined ? c.text : c.textContent)]); }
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
  get offsetHeight() { return 40; }
  scrollWidth = 800;
  scrollLeft = 0;
  getBoundingClientRect() { return { left: 0, top: 0, right: 800, bottom: 100, width: 800, height: 100 }; }
  getBBox() { return { x: +this.attrs.x || 0, y: (+this.attrs.y || 0) - 10, width: this.textContent.length * 6, height: 12 }; }
  focus() {
    doc.listeners.focusout?.({ target: doc.activeElement });
    doc.activeElement = this;
    if (this.listeners.focus) this.listeners.focus({});
    doc.listeners.focusin?.({ target: this });
  }
  scrollIntoView() { this.scrolled = true; }
  showPicker() { this.picked = true; }
  createTHead() { const t = new Node_("thead"); this.append(t); return t; }
  createTBody() { const t = new Node_("tbody"); this.append(t); return t; }
  insertRow() { const r = new Node_("tr"); this.append(r); return r; }
  insertCell() { const c = new Node_("td"); this.append(c); return c; }
}

// session and local are what the browser has stored, and outlive the page. stores
// replaces either with one that fails. responses are Best Before's answers in
// order, each a response or a promise of one. fair is what Fair Share answers: the
// same, or a list with one for each read. Without it the route is missing, as on a
// proxy without the plugin. past answers the history route: it gets from and to in
// unix seconds and gives a response or a promise of one. deaf makes its answers come
// even after the page has taken the request back. rates answers the route with the
// cards' rates, and rateCalls has when each of those reads came, in seconds.
function page({ session = {}, local = {}, stores = {}, responses = [], fair = { status: 404 }, past = () => ({ status: 404 }), rates = () => ({ status: 404 }), deaf = false, hidden = false, version = "dev", speed = 10 }) {
  const els = {};
  const body = new Node_("body");
  doc = { body, activeElement: body, hidden, documentElement: new Node_("html"), listeners: {} };
  for (const [id, tag, into] of [["#signin", "form"], ["#key", "input"], ["#msg", "p"], ["#out", "main"], ["#updated", "span"], ["#next", "span"], ["#ring", "circle", "#next"], ["#words", "span", "#next"], ["#left", "span", "#next"], ["#refresh", "button"], ["#hint", "div"], ["#say", "div"], ["#time", "div"]]) {
    els[id] = new Node_(tag);
    els[id].attrs.id = id.slice(1);
    (els[into] || body).append(els[id]);
  }
  els["#signin"].hidden = els["#next"].hidden = els["#refresh"].hidden = els["#hint"].hidden = els["#time"].hidden = true;
  const onPage = n => { while (n.parent) n = n.parent; return n === body; };
  const many = {}, heard = (on, t, f) => { (many[t] = many[t] || []).push(f); on[t] = e => many[t].forEach(f => f(e)); };
  Object.assign(doc, {
    createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t),
    // Like a browser, it doesn't find what a redraw took off the page.
    querySelector: s => els[s] ? (onPage(els[s]) ? els[s] : null) : body.querySelector(s), querySelectorAll: s => body.querySelectorAll(s),
    addEventListener: (t, f) => heard(doc.listeners, t, f),
  });
  const win = { self: 1, top: 1, innerWidth: 800, scrollY: 0, listeners: {}, addEventListener: (t, f) => { win.listeners[t] = f; } };
  const calls = [], fairCalls = [], pastCalls = [], rateCalls = [], timers = [], opened = Date.now();
  const store = m => ({ getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  const env = {
    document: doc, window: win,
    sessionStorage: stores.session || store(session), localStorage: stores.local || store(local), location: { host: "proxy.example:8317" }, navigator: { userAgent: "test-agent" },
    setInterval: f => { timers.push(f); return 0; },
    // The page's own waits, ten times as fast or more. None of them keeps the tests from ending.
    setTimeout: (f, ms = 0) => { const t = setTimeout(f, ms / speed); t.unref(); return t; }, getComputedStyle: () => ({ top: "8px" }),
    fetch: async (url, opts) => {
      assert(opts.signal && opts.cache === "no-store", "every request can time out, and none is answered from the cache");
      if (url === "/v0/management/bestbefore/rates" && opts.method === "GET") {
        rateCalls.push((Date.now() - opened) / 1e3);
        const r = await rates(opts.headers.Authorization);
        if (r.throws) throw new Error(r.throws);
        return { ok: r.status === 200, status: r.status, json: async () => JSON.parse(JSON.stringify(r.body)) };
      }
      const other = url.startsWith("/v0/management/fairshare/"), q = url.match(/bestbefore\/history\?from=(\d+)&to=(\d+)$/);
      (other ? fairCalls : q ? pastCalls : calls).push({ method: opts.method, url, auth: opts.headers.Authorization, ...(q ? { signal: opts.signal } : {}) });
      // As in a browser, a request that is taken back fails at once.
      const gone = new Promise((_, no) => { if (!deaf) opts.signal.addEventListener("abort", () => no(new Error("aborted"))); });
      const r = await Promise.race([q ? past(+q[1], +q[2]) : !other ? responses.shift() : Array.isArray(fair) ? fair.shift() : fair, gone]);
      if (r.throws) throw new Error(r.throws);
      return { ok: r.status === 200, status: r.status, json: async () => JSON.parse(JSON.stringify(r.body)) };
    },
  };
  new Function(...Object.keys(env), js.replaceAll("{{version}}", version))(...Object.values(env));
  return { els, calls, fairCalls, pastCalls, rateCalls, timers, doc, win, out: els["#out"], root: doc.documentElement };
}
const tick = (ms = 0) => new Promise(r => setTimeout(r, ms));
let passed = 0;
async function test(name, f) { await f(); passed++; console.log("PASS " + name); }
async function loaded(body, more = [], fair = undefined, past = undefined, local = {}) {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [{ status: 200, body }, ...more], fair, past, local });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  return p;
}
// Refresh is locked for a minute after each read, so wait it out and click.
const again = els => { skew += 61e3; return els["#refresh"].listeners.click(); };
const byFk = (root, fk) => root.findAll(n => n.attrs["data-fk"] === fk)[0];
const lines = sum => sum.findAll(n => n.tagName === "path" && n.has("ln"));
// The text a reader sees before opening an eye button: popovers and hidden elements left out.
const seen = n => n.text !== undefined ? n.text : n.hidden || n.has("pop") ? "" : tidy([n.ownText, ...n.nodes.map(seen)]);
// The small tooltip an element shows when the mouse is on it, one text for each line.
const hintOf = (p, e) => {
  p.doc.listeners.pointerover({ target: e, pointerType: "mouse" });
  return p.els["#hint"].hidden ? [] : p.els["#hint"].children.map(n => n.textContent);
};
const pops = n => n.findAll(c => c.has("pop")).map(c => c.textContent);
const key = (k, extra = {}) => ({ key: k, preventDefault() {}, stopPropagation() {}, ...extra });

const now = "2026-12-19T20:15:00+05:30";
const at = minutes => new Date(Date.parse(now) + minutes * 60000).toISOString();
const unix = minutes => Date.parse(now) / 1000 + minutes * 60;
// pace_per_hour is the pace that leaves unused at the reset, or a 5-hour window's average so far.
const win = (used, mins, unused, source = "headers") => ({ used_percent: used, running: true, pace_per_hour: unused == null ? used / (300 - mins) * 60 : Math.max(0, 100 - unused - used) / mins * 60, resets_at: at(mins), starts_at: at(mins - (unused == null ? 300 : 10080)), projected_unused_percent: unused, source, observed_at: at(source === "headers" ? -2 / 3 : -3) });
// A day of 10-minute readings, rising to the weekly use, with a 5-hour window in the last few hours.
const timeAt = m => new Date(at(m)).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
const dateAt = m => new Date(at(m)).toLocaleDateString(undefined, { month: "short", day: "numeric" });
const zoneAt = m => new Intl.DateTimeFormat(undefined, { timeZoneName: "shortOffset" }).formatToParts(new Date(at(m))).find(p => p.type === "timeZoneName").value;
// The moment as a tooltip gives it, a few minutes or more from now.
const inFull = m => new Date(at(m)).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" }) + ", " + timeAt(m) + " " + zoneAt(m);
const day = (week, short) => Array.from({ length: 145 }, (_, i) => [unix(-1440 + i * 10), Math.round(week * (0.6 + 0.4 * i / 144) * 10) / 10, i > 120 ? short : 0]);
const ranking = {
  version: "dev", now, fetched_at: at(-1 / 6), stale: false,
  rules: { gate_5h: 90, gate_7d: 98, tie_hours: 12, refresh_seconds: 30, usage_refresh_seconds: 600 },
  routing: { read: true, session_affinity: true, strategy: "fill-first", tiers: [30, 20, 0] },
  providers: [
    { provider: "claude", quota_supported: true, next: "a", projected_switch: { at: at(34), to: "b", account: "a", window: "5-hour", gate: 90 }, places: [
      { id: "a", label: "alex@example.com", priority: 20, tier: 2, ahead_of_tier: 1, group: "ready", week: win(59, 1335, 32), five_hour: { ...win(76, 115), gate_at: at(34) }, history: day(59, 76) },
      { id: "b", label: "work@example.com", priority: 30, tier: 1, group: "ready", week: win(18, 6930, 42, "provider"), five_hour: win(12, 138, null, "provider") },
    ], not_offered: [{ id: "c", label: "backup@example.com", priority: 0, tier: 3, why: "Cooling down", usage_error: "The provider returned HTTP 429", retry_at: at(12) }] },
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
  assert.deepEqual(calls, [{ method: "GET", url: "/v0/management/bestbefore/ranking", auth: "Bearer k1" }]);
  assert(els["#signin"].hidden && !els["#refresh"].hidden);
  assert.equal(els["#updated"].textContent, "Updated 0s ago");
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
  assert.match(sum.find("tc-table").textContent, /^Time, GMT\S* Claude alex Claude work Codex team Codex studio/);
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
    assert(!tip.hidden && ["Claude alex", "Claude work", "Codex team", "Codex studio"].every(n => tip.textContent.includes(n)), "the tooltip lists every account");
    assert.match(tip.textContent, /No data: Claude alex, Claude work, Codex team, Codex studio\.$/, "the ones without a number in one line");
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
  assert.match(weekly.parent.find("pop").textContent, /^Measured At this pace.*Drag across the chart to zoom in/);
  assert.match(seen(out.find("sum")), /^Weekly use Table/, "the chart's heading has no paragraph under it");
  weekly.listeners.click();
  assert(weekly.parent.has("open"));
  doc.listeners.pointerdown({ target: out });
  assert(!weekly.parent.has("open"), "a tap elsewhere closes it");
  // On the 800px page, a popover past the right edge moves left, but never past the left one.
  const pop = weekly.parent.find("pop"), placed = (left, right) => { pop.getBoundingClientRect = () => ({ left, right }); weekly.listeners.focus(); return pop.style.left; };
  assert.deepEqual([placed(100, 420), placed(600, 920), placed(100, 900)], ["", "-134px", "-98px"]);
  assert.match(pops(out.find("summary"))[0], /Its week resets first among ready accounts|5-hour reset breaks the tie/);
});

await test("account cards: status, charts, alerts and where readings came from", async () => {
  const { out } = await loaded(ranking);
  const [a, b, c, d, e] = out.findAll(n => n.has("card"));
  assert(a.has("next") && d.has("next") && !b.has("next"));
  assert.match(seen(a), /^alex@example.com Claude · week resets .*, in 22h 15m 32% will expire Next Tier 2 Ahead of tier 1 This week 59% used · 32% unused at reset Table/);
  assert(seen(a).includes("5-hour windows, last 24 hours 76% used · reaches 90% at " + timeAt(34) + " Table"), "a 5-hour window on pace to reach its gate says when");
  assert.match(seen(b), /5-hour windows, last 24 hours 12% used · resets in 2h 18m Table/);
  // The eye beside the name explains the status and where the readings came from.
  assert.deepEqual(pops(a), ["At this pace 32% of the week is still unused when it resets in 22h 15m. Use 1.8%/h to finish it, now 0.4%/h. Readings: Last proxied response, 40s ago."]);
  assert(!a.find("held"), "red for expiring quota doesn't say the account is held back");
  assert.equal(a.findAll(n => n.tagName === "svg" && n.attrs.width).length, 2, "both charts draw");
  assert.match(b.textContent, /No data before/);
  assert.match(pops(b)[0], /Readings: Provider, 3m ago\.$/);
  assert.match(seen(c), /^backup@example.com Claude Cooling down Tier 3 Provider check failed\. The provider returned HTTP 429\. Next check in 12m\.$/);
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

await test("a reset to use now without a best time, and one without an expiry", async () => {
  for (const [extra, says] of [
    [{ worth_percent: 60, best_worth_percent: 60 }, /Use its banked reset now\. It adds 60% of a week and expires .*, in 20d 0h\. In the Codex CLI/],
    [{ worth_percent: 60, best_worth_percent: 60, expires_at: undefined }, /Use its banked reset now\. It adds 60% of a week\. In the Codex CLI/],
    [{}, /Use its banked reset now\. It expires .*, in 20d 0h\. In the Codex CLI/],
  ]) {
    const d = structuredClone(ranking);
    d.providers[1].places.at(-1).resets = [reset("use", 20 * 1440, extra)];
    const { out } = await loaded(d), card = out.findAll(n => n.has("card"))[4];
    assert.match(seen(out.find("resets")), /^Banked resets 1 to use now .*Use now/);
    assert.match(card.textContent, says);
    assert(card.findAll(n => /with a banked reset to use now\.$/.test(n.attrs["aria-label"] || "")).length, "its chart says so too");
  }
});

await test("banked resets the plugin uses by itself: the plan, what holds it up, and the result", async () => {
  const d = structuredClone(withResets);
  d.rules.auto_use_resets = true;
  const [[a, b], [, e]] = d.providers.map(p => p.places);
  Object.assign(a.resets[0], { auto_at: at(1190), auto_early: true, auto_if: "gain" });
  Object.assign(a.resets[1], { auto_at: at(30 * 1440 - 10), auto_early: true });
  Object.assign(b.resets[0], { auto_at: at(70 * 1440 - 10), auto_early: true });
  b.resets.push(reset("scoped", 9, { label: "Five-hour reset", auto_at: at(-1) }));
  Object.assign(e.resets[0], { auto_at: at(2 * 1440 - 10), auto_early: true, auto_if: "gain" });
  e.resets.push(reset("low", 8, { auto_at: at(-2), auto_if: "gain", auto_note: "Starting a new week would lose more quota than it adds" }));
  d.auto_results = [
    { at: at(-30), account: "a", label: "alex@example.com", provider: "claude", reset: "Full reset (Weekly + 5 hr)", outcome: "used", note: "The week was used up" },
    { at: at(-90), account: "gone", label: "old@example.com", provider: "codex", outcome: "lost", note: "Starting a new week would lose more quota than it adds" },
  ];
  const { out } = await loaded(d), panel = out.find("resets"), rows = panel.findAll(n => n.has("rs-row"));
  const row = (action, i = 0) => seen(rows.filter(n => n.attrs["data-action"] === action)[i]);
  assert.match(row("burn"), /Will be used automatically when the week is used up, or just before it expires, if it adds quota then/);
  assert.match(row("save"), /Will be used automatically when it adds the most, or just before it expires$/);
  assert.match(row("scoped", 1), /Will be used automatically when that model's weekly limit is used up, or just before it expires$/);
  assert.match(row("scoped", 0), /Best Before is about to use it/);
  assert.match(row("low"), /Not used automatically yet\. Starting a new week would lose more quota than it adds\./);
  assert.match(pops(panel)[0], /Best Before uses a reset by itself when the week is used up, or keeps it for the next week/);
  // The plugin does what's due. It asks for a click only when it couldn't.
  assert.match(row("use"), /^studio@example\.com .*Due now Expires .*Best Before is about to use it/);
  const card = o => o.findAll(n => n.has("card"))[4].textContent;
  assert.match(card(out), /Reset due now.*Best Before is about to use its banked reset\. It adds 100% of a week\./);
  assert(!/to use now/.test(seen(panel)) && !/Redeem reset/.test(card(out)));
  const stuck = structuredClone(d);
  Object.assign(stuck.providers[1].places.at(-1).resets[0], { auto_note: "The provider says it can't be used right now", worth_percent: null });
  const { out: held } = await loaded(stuck);
  assert.match(seen(held.find("resets")), /^Banked resets 1 to use now .*Use now Expires .*Not used automatically yet\. The provider says it can't be used right now\./);
  assert.match(card(held), /Use reset now.*Use its banked reset now\. It expires .*\/usage/);
  const done = rows.filter(n => n.attrs["data-outcome"]).map(seen);
  assert.equal(done.length, 2);
  assert.match(done[0], /alex@example\.com Claude · Full reset .*The week was used up\. Used automatically .*30m ago/);
  assert.match(done[1], /old@example\.com.*Starting a new week would lose more quota than it adds\. Expired unused/);
  // The last reset is used, and its result is all there is to show.
  const only = structuredClone(ranking);
  only.auto_results = d.auto_results;
  assert.equal((await loaded(only)).out.find("resets").findAll(n => n.has("rs-row")).length, 2);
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
  assert.deepEqual(pills, ["st-g On track", "st-a Near limit", "st-a Fast pace", "st-r Held back", "st-g Unused", "st-x 80% will expire, st-r Refused"]);
});

await test("quota about to expire: its own color, a marked card in the last day, and never for a new week", async () => {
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
    slow: "st-x 88% will expire", fine: "st-g On track", over: "st-x 11% will expire",
    last: "st-x 47% will expire", day: "st-x 78% will expire", almost: "st-g On track",
    new: "st-n New week", burst: "st-x 47% will expire", shut: "st-x 47% will expire, st-r Refused", full: "st-r At the gate",
  });
  // The cards keep the routing order, and the ones that lose quota within a day stand out in place.
  const items = out.findAll(n => n.has("sum-item")), item = id => items.find(i => i.attrs["data-k"] === id);
  assert.deepEqual(items.map(i => i.attrs["data-k"]), places.map(x => x.id));
  assert.deepEqual(items.filter(i => i.has("lose-r")).map(i => i.attrs["data-k"]), ["last", "day", "burst", "shut"]);
  // Paces read per hour in the last day and per day before it.
  assert.match(item("last").textContent, /46% used 2h 42m left Use 19%\/h to finish it, now 2\.6%\/h$/);
  assert.match(item("slow").textContent, /8% used 3d 22h left Use 23%\/day to finish it, now 1%\/day$/);
  assert(!item("full").find("need"), "nothing left to use up");
  // The hatched part of the bar runs from the projection to the gate, and the chart draws the same gap.
  const lose = item("last").find("lose");
  assert(lose.style.left === "53%" && lose.style.width === "45%");
  assert(!item("fine").find("lose"));
  const loss = out.find("sum").findAll(n => n.has("loss")).map(n => n.attrs["data-k"] + " " + n.attrs.style);
  assert(loss.includes("last stroke:var(--x)") && loss.includes("slow stroke:var(--x)") && !loss.some(l => /^(fine|new|full) /.test(l)));
  // The status strip ahead of now has the same color, for an account that is otherwise on track.
  const strip = id => out.find("sum").findAll(n => n.has("strip") && n.attrs["data-k"] === id)[0].findAll(n => n.tagName === "rect").map(n => n.attrs.style);
  assert(strip("slow").includes("fill:var(--x)") && strip("last").includes("fill:var(--x)") && !strip("fine").includes("fill:var(--x)"));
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
  assert(more.has("lose"), "a hidden account that is losing quota colors the button");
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
  const p = await loaded(body), { out } = p;
  assert.match(out.textContent, /Could not keep the full usage history on disk\. open \/x\/history\.json\.tmp: permission denied/);
  const sum = out.find("sum");
  assert.equal(lines(sum).length, 1);
  assert.equal(sum.findAll(n => n.has("proj")).length, 0, "no projection before an hour of the week");
  assert.match(sum.find("tc-box").attrs["aria-label"], /Claude fresh: 1% now, no estimate yet, resets \w+, \w+ \d+, /);
  assert.deepEqual(hintOf(p, sum.find("sum-pick").find("t").children.at(-1)), ["fresh@example.com", "Claude, number 1 in line for new sessions"], "the whole name, which the card cuts");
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

await test("where new sessions went, by account, and recent decisions", async () => {
  const { out } = await loaded(ranking);
  assert.match(out.textContent, /Session affinity on/);
  assert.match(pops(out.find("routing"))[0], /fill-first/);
  assert.match(seen(out.find("routing")), /Where the last 3 new sessions went, since \w+ \d+:\d\d \wM Claude alex 1 Codex team 1 Left to the core 1 Best Before picked 2, the core's tiers 1\.$/);
  assert.match(out.find("choices").textContent, /Antigravity Left to the core No offered account has quota data/);
  const full = await loaded({ ...ranking, decisions: Array(40).fill(ranking.decisions[0]) });
  assert.match(full.out.textContent, /Where the last 40 new sessions went, since .* Claude alex 40 Best Before picked 40, the core's tiers 0\..*Show 35 more/);
  // The largest part comes first, each in its line's color. An account that has left the proxy keeps its name.
  const pick = (chosen, label, providers, n) => Array(n).fill({ at: at(-1), providers, chosen, label, reason: "" });
  const mixed = await loaded({ ...ranking, decisions: [...pick("a", "alex@example.com", "claude", 2), ...pick("d", "team@example.com", "codex", 5), ...pick("old", "gone@example.com", "claude", 1), { at: at(-9), providers: "claude", reason: "No quota read yet" }] });
  const bar = mixed.out.find("split");
  assert.deepEqual(bar.children.map(n => n.style.flex + " " + n.style["--k"]), ["5 1 0 var(--c3)", "2 1 0 var(--c2)", "1 1 0 var(--muted)", "1 1 0 var(--axis)"]);
  assert.equal(bar.attrs["aria-label"], "Codex team 5, Claude alex 2, Claude gone 1, Left to the core 1");
  assert.equal(lines(mixed.out.find("sum")).find(p => p.attrs["data-k"] === "d").attrs.style, "stroke:var(--c3)", "the same color as the account's line");
  const single = await loaded({ ...ranking, decisions: ranking.decisions.slice(0, 1) });
  assert.match(seen(single.out.find("routing")), /Where the last new session went, since .* Claude alex 1 Best/);
});

await test("the 5-hour chart marks where it reaches the gate", async () => {
  const { out } = await loaded(ranking);
  const [a, b] = out.findAll(n => n.has("card"));
  const chart = c => c.findAll(n => /^short:/.test(n.attrs["data-chart"] || ""))[0];
  const gate = c => chart(c).findAll(n => n.tagName === "circle" && n.has("dot") && n.attrs.r === "3.5");
  assert.equal(gate(a).length, 1);
  const [mark] = gate(a), [nowDot] = chart(a).findAll(n => n.tagName === "circle" && n.has("dot") && n.attrs.r === "4.5");
  // The plot is 86px high under a 10px pad, so 90% sits 8.6px below its top.
  assert(Math.abs(+mark.attrs.cy - 18.6) < .01 && mark.attrs.style === "fill:var(--r)" && +mark.attrs.cx > +nowDot.attrs.cx);
  assert(chart(a).find("tc-box").attrs["aria-label"].includes("reaches the 90% gate about " + inFull(34)));
  assert.equal(gate(b).length, 0, "no mark for a window that stays under its gate");
});

// ---------- dollars ----------
// Fair Share's answer: 168 hourly totals that end with the hour now is in.
const hourMs = 36e5, nowMs = Date.parse(now), hoursFrom = Math.floor(nowMs / hourMs) * hourMs - 167 * hourMs;
const costs = f => Array.from({ length: 168 }, (_, i) => f((hoursFrom + i * hourMs - nowMs) / 6e4));
const fairShare = (since, list) => ({ status: 200, body: { version: "x", users: [], accounts: { complete_since_ms: nowMs + since * 6e4, hours_from_ms: hoursFrom, list } } });
// An account 100 hours into its week, used evenly up to 50%, with 30% left over at the reset.
const steady = Array.from({ length: 201 }, (_, i) => [unix(-6000 + i * 30), i / 4, 0]);
const money = (extra = {}, week = {}) => ({ ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "m", places: [{ id: "m", label: "m@example.com", group: "ready", week: { ...win(50, 4080, 30), ...week }, five_hour: win(20, 100), history: steady, ...extra }] }] });
const label = async (body, fair) => (await loaded(body, [], fair)).out.find("sum-item").find("pill").textContent;

await test("dollars on quota that will expire: cost over percent, from the same moment", async () => {
  const mine = f => [{ id: "other", provider: "claude", costs_1h: costs(() => 999) }, { id: "m", provider: "claude", costs_1h: costs(f) }];
  // Complete records start 40h ago, at 22:45 UTC, so both counts start at 23:00: 40 hourly
  // totals of $1 over 2385 of the week's 6000 minutes, 19.875 points. 30% is worth $60.38.
  const late = fairShare(-2400, mine(m => m >= -2385 ? 1 : 1000));
  assert.equal(await label(money(), late), "30% will expire, about $60");
  // Records older than the week start with the week, at 10:45 UTC, so at 11:00: 100 totals of
  // $2 over 5985 minutes, 49.875 points. The week before doesn't count.
  assert.equal(await label(money(), fairShare(-20000, mine(m => m >= -5985 ? 2 : 1000))), "30% will expire, about $120");
  // After a refill at 05:20 UTC both counts start at 06:00: 33 totals of $5 over 1965 of the
  // 2005 minutes since, 49.0025 points. The use before the refill doesn't count.
  const refilled = [...steady.filter(h => h[0] < unix(-2005)).map(([t, w, x]) => [t, w * 2, x]), ...Array.from({ length: 201 }, (_, i) => [unix(-2005 + i * 10), 50 * i * 10 / 2005, 0])];
  const refill = { refilled_at: new Date(nowMs - 2005 * 6e4 + 400).toISOString() };
  assert.equal(await label(money({ history: refilled }, refill), fairShare(-20000, mine(m => m >= -1965 ? 5 : 1000))), "30% will expire, about $101");
  // Large and tiny sums.
  assert.equal(await label(money(), fairShare(-2400, mine(() => 40))), "30% will expire, about $2,415");
  assert.equal(await label(money(), fairShare(-2400, mine(() => .01))), "30% will expire, under $1");
  // Both eyes say what the dollars are, and the tooltip and the card carry the same label.
  const { out } = await loaded(money(), [], late);
  assert.match(pops(out.find("card"))[0], /The unused part is worth about \$60 at API prices\./);
  assert.match(pops(out.find("sum"))[0], /Dollars are at API prices,/);
  assert(!/API prices/.test(seen(out)), "the explanation stays behind the eye");
  for (const part of ["summary", "card"]) assert.match(seen(out.find(part)), /30% will expire, about \$60/);
  byFk(out, "chart:sum").listeners.keydown(key("End"));
  byFk(out, "chart:sum").listeners.keydown(key("Home"));
  for (let i = 0; i < 2000 && !/will expire/.test(out.find("sum").find("tip").textContent); i++) byFk(out, "chart:sum").listeners.keydown(key("ArrowRight"));
  assert.match(out.find("sum").find("tip").textContent, /30% will expire, about \$60/);
});

// ---------- the range around the forecast ----------
const spread = (low, high) => ({ projected_unused_low_percent: low, projected_unused_high_percent: high });
const fans = n => n.findAll(c => c.tagName === "path" && c.has("fan"));

await test("the range around the forecast: on the pill, the dollars, the card, the table and the eyes", async () => {
  const fair = f => fairShare(-20000, [{ id: "m", provider: "claude", costs_1h: costs(f) }]), one = fair(m => m >= -5985 ? 1 : 1000);
  // A percent is worth $2.005 here, and the range is 10 to 48%.
  const { out } = await loaded(money({}, spread(10, 48)), [], one), pill = out.find("sum-item").find("pill");
  assert.equal(pill.textContent, "About 30% (10 to 48%) will expire, $20 to $96");
  assert.match(seen(out.find("card")), /50% used · about 30% \(10 to 48%\) unused at reset/);
  assert.match(pops(out.find("card"))[0], /At this pace about 30% of the week is still unused .* 8 in 10 weeks end between 10 and 48%\..* worth \$20 to \$96 at API prices\./);
  for (const part of ["sum", "accounts"]) assert.match(pops(out.find(part))[0], /The shaded band is where 8 in 10 weeks end\./);
  assert(!/8 in 10/.test(seen(out)), "the explanation stays behind the eye");
  assert.match(byFk(out, "chart:sum").attrs["aria-label"], /50% now, about 30% \(10 to 48%\) unused at the reset/);
  assert.match(byFk(out, "chart:week:m").attrs["aria-label"], /50% used, about 70% projected at the reset, likely 52 to 90%, /);
  const rows = out.find("card").find("tc-tablewrap").textContent;
  assert.match(rows, /\d+% \(\d+ to \d+%\)/);
  // Dollars never look more exact than the range.
  const pillOf = async (low, high, f) => (await loaded(money({}, spread(low, high)), [], fair(f))).out.find("sum-item").find("pill").textContent;
  assert.equal(await pillOf(0, 48, () => 1), "About 30% (0 to 48%) will expire, up to $96");
  assert.equal(await pillOf(10, 48, () => 40), "About 30% (10 to 48%) will expire, $800 to $3,800");
  assert.equal(await pillOf(10, 48, () => .001), "About 30% (10 to 48%) will expire, under $1");
  assert.equal(await pillOf(29, 31, () => .1), "About 30% (29 to 31%) will expire, about $6");
});

await test("the band runs from the use now to the range at the reset", async () => {
  const { out } = await loaded(money({}, spread(10, 48)));
  for (const chart of ["sum", "week:m"]) {
    const fig = out.findAll(n => n.attrs["data-chart"] === chart)[0], [fan] = fans(fig), [[x0, y0], [x1, top], [x2, low]] = fan.attrs.d.slice(1, -1).split("L").map(q => q.split(" ").map(Number));
    const [y50, y0pct] = [50, 0].map(v => +fig.findAll(n => n.tagName === "text" && n.textContent === v + "%")[0].attrs.y - 3.5), y = v => y0pct - (y0pct - y50) * v / 50;
    assert(x1 === x2 && x1 > x0, chart);
    for (const [got, use] of [[y0, 50], [top, 90], [low, 52]]) assert(Math.abs(got - y(use)) < .11, chart + ": " + got + " isn't " + use + "%");
    assert(!fan.has("ar"), "one account's band shows without pointing at it");
  }
  const tip = out.find("card").find("tip"), box = byFk(out, "chart:week:m");
  box.listeners.keydown(key("End"));
  assert.match(tip.textContent, /70% at this pace 52 to 90% likely range/);
  box.listeners.keydown(key("Home"));
  assert(!/likely/.test(tip.textContent), "what was measured has no range");
});

await test("the band holds its forecast when that reaches 100% before the reset", async () => {
  // 5% an hour from 50% is at 100% after 10 of the 48 hours.
  const { out } = await loaded(money({ history: undefined }, { ...win(50, 2880, 0), pace_per_hour: 5, ...spread(0, 30) })), card = out.find("card");
  assert.match(seen(card), /50% used · 0 to 30% unused at reset/);
  assert.equal(fans(card)[0].attrs.d.split("L").length, 4, "now, the bend, and both ends at the reset");
  const cells = [...card.find("tc-tablewrap").textContent.matchAll(/(\d+)% \((\d+) to (\d+)%\)/g)].map(m => m.slice(1).map(Number));
  assert(cells.length > 5 && cells.every(([v, low, high]) => low <= v && v <= high), JSON.stringify(cells));
});

await test("with several accounts a band shows for the one that is picked out", async () => {
  const d = structuredClone(ranking);
  Object.assign(d.providers[0].places[0].week, spread(10, 40));
  Object.assign(d.providers[1].places[0].week, spread(5, 60));
  const { out } = await loaded(d), sum = out.find("sum"), on = () => fans(sum).filter(f => f.has("on")).map(f => f.attrs["data-k"]);
  assert.deepEqual([fans(sum).map(f => f.attrs["data-k"]), fans(sum).every(f => f.has("ar")), on()], [["a", "d"], true, []]);
  byFk(out, "pick:d").listeners.click();
  assert.deepEqual(on(), ["d"]);
});

await test("no range: an older plugin, too few weeks, and a week about to end", async () => {
  for (const more of [{}, spread(null, null), spread(30, 30), spread(29, 30)]) {
    const { out } = await loaded(money({}, more));
    assert.equal(out.find("sum-item").find("pill").textContent, "30% will expire");
    assert(!fans(out).length && !/8 in 10|likely|about 70%/.test(out.textContent));
  }
});

await test("no dollars without enough to go by", async () => {
  const mine = [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }], plain = "30% will expire";
  // Records for the last 5 hours cover 2.4 points of use.
  const early = await loaded(money(), [], fairShare(-300, mine));
  assert.equal(early.out.find("sum-item").find("pill").textContent, plain);
  assert(!/API prices/.test(early.out.textContent), "no word about dollars that aren't there");
  // 45% until the last reading, then 50%, is exactly 5 points. 45.1% isn't enough.
  const step = from => steady.map(([t, , x], i) => [t, i === steady.length - 1 ? 50 : from, x]);
  assert.equal(await label(money({ history: step(45) }), fairShare(-600, mine)), "30% will expire, about $60");
  assert.equal(await label(money({ history: step(45.1) }), fairShare(-600, mine)), plain);
  assert.equal(await label(money(), fairShare(-2400, [{ id: "other", provider: "claude", costs_1h: costs(() => 1) }])), plain, "an account Fair Share doesn't list");
  assert.equal(await label(money(), fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 0) }])), plain, "no cost counted");
  assert.equal(await label(money({ history: undefined }), fairShare(-2400, mine)), plain, "no history to measure the use");
  // Without readings around 23:00, both counts move to the next hour that has them: 30 totals over 1785 minutes, 14.875 points.
  const holed = steady.filter(h => h[0] < unix(-2500) || h[0] >= unix(-1800));
  assert.equal(await label(money({ history: holed }), fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(m => m >= -1785 ? 2 : 1000) }])), "30% will expire, about $" + Math.round(30 * 60 / 14.875));
});

await test("Fair Share missing, broken, slow or gone never holds up the page or shows an error", async () => {
  const plain = "30% will expire", good = fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }]);
  const answers = [undefined, { status: 401 }, { status: 500 }, { throws: "Failed to fetch" }, { status: 200, body: null }, { status: 200, body: {} }, { status: 200, body: { accounts: null } },
    { status: 200, body: { accounts: { list: "x" } } }, { status: 200, body: { accounts: { list: [null, { id: "m" }, { id: "m", costs_1h: "x" }] } } },
    { status: 200, body: { accounts: { ...good.body.accounts, complete_since_ms: null } } }, { status: 200, body: { accounts: { ...good.body.accounts, complete_since_ms: 0 } } }, new Promise(() => {})];
  for (const fair of answers) {
    const { out, els, fairCalls } = await loaded(money(), [], fair);
    assert.equal(out.find("sum-item").find("pill").textContent, plain);
    assert(els["#msg"].textContent === "" && els["#signin"].hidden && !/API prices/.test(out.textContent));
    assert.deepEqual(fairCalls, [{ method: "GET", url: "/v0/management/fairshare/usage", auth: "Bearer k1" }]);
  }
  // Dollars go away when Fair Share does, and come back with it.
  const { out, els } = await loaded(money(), [{ status: 200, body: money() }, { status: 200, body: money() }], [good, { status: 404 }, good]);
  const shown = () => out.find("sum-item").find("pill").textContent;
  assert.equal(shown(), plain + ", about $60");
  await again(els); await tick();
  assert(shown() === plain && els["#msg"].textContent === "");
  await again(els); await tick();
  assert.equal(shown(), plain + ", about $60");
  // A refused key is sent once, and never to Fair Share.
  const refused = page({ session: { "bestbefore-key": "bad" }, responses: [{ status: 401 }], fair: good });
  await tick();
  assert(refused.calls.length === 1 && !refused.fairCalls.length);
});

await test("expired unused: a bar per account and ended week, with dollars when they're known", async () => {
  const week = (account, label, ended, used, extra = {}) => ({ account, label, provider: "claude", reset_at: at(ended), used_percent: used, unused_percent: Math.round((100 - used) * 10) / 10, read_at: at(ended - 5), stale: false, ...extra });
  const weeks = [week("m", "m@example.com", -6000, 68), week("m", "m@example.com", -16080, 90, { stale: true, read_at: at(-16080 - 540) }), week("old", "<img src=x onerror=alert(1)>", -17000, 100, { provider: "" })];
  const body = { ...money(), expired: { since: at(-30000), weeks } };
  const p = await loaded(body, [], fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }])), { out } = p;
  const panel = out.find("expired"), [total, ...rows] = panel.findAll(n => n.has("rs-row"));
  assert.equal(out.children.indexOf(panel), 1, "it follows the weekly use");
  assert(out.children[2].has("after-top"));
  // All weeks together come first: 42 of 300 points, 32 at $2.01 and 10 more at most.
  assert.equal(total.textContent, "All 3 weeks Since " + dateAt(-17000) + " 14% expired, about $85 86% used");
  assert.deepEqual([total.find("lose").style.left, total.find("lmeter").children[1].style.width], ["86%", "86%"]);
  // $40 over 19.875 points is $2.01 for each percent.
  assert.deepEqual(rows.map(r => r.find("ex-say").textContent), ["32% expired, about $64 68% used", "At most 10% expired, up to about $20 90% used", "Nothing expired 100% used"]);
  assert.equal(rows[0].find("rs-who").textContent, "m@example.com Claude · ended " + dateAt(-6000));
  assert.equal(rows[2].find("nm").textContent, "<img src=x onerror=alert(1)>", "names from the server stay text");
  assert.equal(rows[2].find("sub").textContent, "Ended " + dateAt(-17000), "an account that has left the core has no provider");
  assert(!out.findAll(n => n.html && /onerror/.test(n.html)).length);
  const parts = r => [r.find("lose"), r.find("lmeter").children[1]].map(n => [n.style.left, n.style.width, n.style.background]);
  assert.deepEqual(parts(rows[0]), [["68%", "32%", undefined], [undefined, "68%", "var(--c1)"]]);
  assert.deepEqual(parts(rows[2]), [["100%", "0%", undefined], [undefined, "100%", "var(--muted)"]]);
  assert.match(rows[1].find("lmeter").attrs["aria-label"], /^m@example\.com, week ended .*: 90% used\. At most 10% expired, up to about \$20\.$/);
  const ended = hintOf(p, rows[1].find("when"));
  assert.equal(ended[0], inFull(-16080));
  assert.match(ended[1], /^The week ended, 11d 4h ago\. Last reading .*, 9h 0m before the reset\.$/);
  assert.match(pops(panel)[0], /hatched part expired.*Counting since .*"At most" means.*Dollars are at API prices,/);

  // Percents alone without Fair Share, and no word about dollars or "at most" that isn't needed.
  const bare = (await loaded({ ...body, expired: { since: at(-30000), weeks: weeks.slice(0, 1) } })).out.find("expired");
  assert.equal(bare.find("ex-say").textContent, "32% expired 68% used", "one week needs no total");
  assert(!/API prices|At most/.test(bare.textContent));
  // A zero left out of the JSON is still a zero.
  const zeros = (await loaded({ ...body, expired: { since: at(-30000), weeks: [week("m", "m", -6000, 100, { unused_percent: undefined }), week("m", "m", -16080, 0, { used_percent: undefined })] } })).out.find("expired");
  assert.deepEqual(zeros.findAll(n => n.has("ex-say")).map(n => n.textContent), ["50% expired 50% used", "Nothing expired 100% used", "100% expired 0% used"]);
  // Weeks of an account whose price isn't known make the sum the least it can be.
  const part = (await loaded({ ...body, expired: { since: at(-30000), weeks: [week("m", "m", -6000, 68), week("old", "old", -7000, 40)] } }, [], fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }]))).out.find("expired");
  assert.equal(part.find("ex-say").textContent, "46% expired, at least $64 54% used");
  // The newest 8 show, and a button opens the rest.
  const many = (await loaded({ ...body, expired: { since: at(-90000), weeks: Array.from({ length: 11 }, (_, i) => week("m", "m@example.com", -6000 - i * 10080, 50)) } })).out.find("expired");
  assert.equal(many.children.filter(n => n.has("rs-row") && !n.has("total")).length, 8);
  assert.match(many.find("expired-more").textContent, /^Show 3 more/);
});

await test("expired unused: hidden without the data, one line before the first week ends", async () => {
  assert(!(await loaded(ranking)).out.find("expired"));
  for (const expired of [null, {}, { weeks: null }, { weeks: [] }]) assert(!(await loaded({ ...ranking, expired })).out.find("expired"));
  for (const weeks of [null, [], undefined]) {
    const { out } = await loaded({ ...ranking, expired: { since: at(-60), weeks } });
    // The soonest weekly reset of any account is a's, in 22 hours.
    assert.equal(out.find("expired").textContent, "Expired unused Counting since " + dateAt(-60) + ". The first result comes when a weekly limit resets on " + dateAt(1335) + ".");
  }
  const idle = await loaded({ ...ranking, providers: [], expired: { since: at(-60), weeks: [] } });
  assert.match(idle.out.find("expired").textContent, /The first result comes when a weekly limit resets\.$/);
});

await test("expiring quota has one color, readable in both themes and apart from the limits", async () => {
  const css = src.slice(src.indexOf("<style>"), src.indexOf("</style>"));
  const themes = [css.match(/^:root\{.*$/m)[0], css.match(/^:root\[data-theme=dark\]\{.*$/m)[0]];
  const lum = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(c => c <= .04045 ? c / 12.92 : ((c + .055) / 1.055) ** 2.4).reduce((s, c, i) => s + c * [.2126, .7152, .0722][i], 0);
  const ratio = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p); return (x + .05) / (y + .05); };
  for (const t of themes) {
    const v = k => { const h = t.match(new RegExp("--" + k + ":(#[0-9a-f]+)"))[1]; return h.length === 4 ? "#" + [...h.slice(1)].map(c => c + c).join("") : h; };
    assert(ratio(v("x"), v("panel")) >= 4.5 && ratio(v("x"), v("x-bg")) >= 4.5);
  }
  for (const rule of css.match(/^.*(lose|expiring|ex-say).*$/gm)) assert(!/var\(--[ar](-ink|-bg)?\)/.test(rule.replace(/\.lmeter b\{[^}]*\}/, "")), rule);
  assert.match(pops(await loaded(ranking).then(p => p.out.find("after-top")))[0], /Near a gate, or on pace to reach one before it resets Held back at a gate On pace to let more than 10% of the week expire/);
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
  await tick(15);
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

// ---------- reading ----------
const READ = "GET /v0/management/bestbefore/ranking", CHECK = "POST /v0/management/bestbefore/refresh", COPY = "bestbefore-last";
const ok = (body = ranking) => ({ status: 200, body });
const checking = (n, body = ranking) => ok({ ...body, checking: n });
// One account with this much of its week used, to tell answers apart.
const using = used => ({ ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "a", places: [{ id: "a", label: "a", group: "ready", week: win(used, 3000, 8), five_hour: win(20, 100) }] }] });
const used = p => { const n = p.out.find("sum-item"); return n && parseInt(n.find("m").textContent); };
const panelKey = JSON.stringify({ state: { managementKey: "panel-key" } });
const goodFair = fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }]);
const asked = p => p.calls.map(c => c.method + " " + c.url);
// The header in words: the timer, then the button.
const header = ({ els }) => {
  const b = els["#refresh"];
  return (els["#next"].hidden ? "no timer" : els["#next"].textContent) + " | " + (b.hidden ? "no button" : b.textContent + (b.attrs["aria-disabled"] === "true" ? ", locked" : ""));
};
const ring = ({ els }) => els["#ring"].attrs["stroke-dasharray"].split(" ").map(n => Math.round(n)).join(" ");
const updated = p => p.els["#updated"].textContent;
const said = p => p.els["#msg"].textContent;
const click = p => { p.els["#refresh"].listeners.click(); return tick(); };
const signIn = (p, k) => { p.els["#key"].value = k; p.els["#signin"].listeners.submit({ preventDefault() {} }); return tick(); };
// Moves the clock on, with one tick of the page at the end, or with one each second.
const later = (p, seconds) => { skew += seconds * 1e3; p.timers.forEach(f => f()); return tick(); };
const pass = async (p, seconds) => { for (let i = 0; i < seconds; i++) await later(p, 1); };
const showTab = (p, on) => { p.doc.hidden = !on; p.doc.listeners.visibilitychange?.(); return tick(); };
// Everything on the page, attributes and styles too. The numbers in generated
// ids go up with each redraw, so they're left out.
const drawn = n => n.text !== undefined ? n.text : ("<" + n.tagName + JSON.stringify([n.attrs, n.style, n.hidden]) + ">" + n.ownText + n.nodes.map(drawn).join("")).replace(/\b(tc|about)\d+/g, "$1");

// ---------- the charts ----------
const svgOf = (out, name) => byFk(out, "chart:" + name).children[0];
const hitOf = (out, name) => svgOf(out, name).children.at(-1);
const tipOf = (out, name) => byFk(out, "chart:" + name).parent.find("tip").textContent;
const rowsIn = (out, name) => byFk(out, "chart:" + name).parent.find("tc-table").findAll(n => n.tagName === "tr").map(r => r.children.map(c => c.textContent));
const under = (out, name) => svgOf(out, name).find("grid").children.filter(n => n.tagName === "text" && !/%$/.test(n.textContent)).map(n => n.textContent);
const keyOn = (out, name, k, extra) => byFk(out, "chart:" + name).listeners.keydown(key(k, extra));
// One Claude account with a week of half-hourly readings, w(minutes) and s(minutes) giving its use.
const measuredAccount = (w, s = () => 0, extra = {}) => ({ ...ranking, decisions: [], providers: [{ provider: "claude", quota_supported: true, next: "m", places: [{ id: "m", label: "m@example.com", group: "ready", week: win(50, 4080, 30), five_hour: win(20, 100),
  history: Array.from({ length: 337 }, (_, i) => -10080 + i * 30).filter(m => w(m) !== undefined).map(m => [unix(m), w(m), s(m)]), ...extra }] }] });

await test("a stretch without readings is a gap in the line, the tooltip and the table", async () => {
  const body = measuredAccount(m => m > -1500 && m < -1000 ? undefined : 40), { out } = await loaded(body);
  const d = lines(out.find("sum"))[0].attrs.d;
  assert.equal(d.split("M").length - 1, 2, "the line has two parts");
  const x = +svgOf(out, "sum").findAll(n => n.has("nowl"))[0].attrs.x1 - 1250 / 20160 * (800 - 34 - 14);
  hitOf(out, "sum").listeners.pointermove({ clientX: x, pointerType: "mouse" });
  assert.match(tipOf(out, "sum"), /No reading: Claude m\.$/);
  assert(!/%/.test(tipOf(out, "sum")), "no number is made up");
  assert(rowsIn(out, "week:m").some(r => /40%/.test(r[1])) && !rowsIn(out, "week:m").some(r => /No reading/.test(r[1])));
  const near = m => new Date(at(m)).toLocaleDateString(undefined, { month: "short", day: "numeric" });
  assert(!rowsIn(out, "short:m").some(r => r[0].includes(near(-1250)) && r[0].endsWith(timeAt(-1250))));
  // A null beside a reading isn't the reading.
  const half = await loaded(measuredAccount(m => m === -1200 ? null : 40));
  hitOf(half.out, "sum").listeners.pointermove({ clientX: x + 50 / 20160 * 752, pointerType: "mouse" });
  assert.match(tipOf(half.out, "sum"), /No reading: Claude m\.$/);
});

await test("a week that has ended stays: its line, and the last week on its card", async () => {
  // It rose to 84% and reset 3 hours ago. No request has come since.
  const body = measuredAccount(m => m >= -180 ? 0 : 20 + 64 * (m + 10080) / 9900, () => 0, { week: { used_percent: 0, running: false, observed_at: at(-3), source: "provider" }, five_hour: { used_percent: 0, running: false } });
  body.expired = { since: at(-30000), weeks: [{ account: "m", label: "m@example.com", provider: "claude", reset_at: at(-180), used_percent: 84, unused_percent: 16, read_at: at(-190) }] };
  const p = await loaded(body), { out } = p, card = out.find("card");
  assert.equal(lines(out.find("sum")).length, 1);
  assert.match(seen(out.find("sum-item")), /^1 m@example\.com .*0% used no week running$/);
  assert.match(seen(card), /Claude · no week running .*Last week 84% used · ended \w+ \d\d:\d\d \wM Table/);
  assert.deepEqual(hintOf(p, card.find("rt").find("when")), [inFull(-180), "The week ended, 3h 0m ago"]);
  assert(!card.findAll(n => n.has("proj")).length && !card.findAll(n => n.has("pl")).length, "nothing is projected, and there is no Now in it");
  // Without the database, the week ended about where the use fell to nothing.
  const { expired, ...bare } = body, q = await loaded(bare);
  assert.deepEqual(hintOf(q, q.out.find("card").find("rt").find("when")), ["About " + inFull(-180), "The week ended, 3h 0m ago"]);
  // An account that wasn't used all week has no line and no chart.
  const idle = await loaded(measuredAccount(() => 0, () => 0, { week: { used_percent: 0, running: false }, five_hour: { used_percent: 0, running: false } }));
  assert.match(idle.out.textContent, /No subscription has a weekly window running\..*No weekly window is running\. One starts on the next request\./);
});

await test("ticks have dates, tooltips and tables the whole moment", async () => {
  const { out } = await loaded(ranking), ticks = under(out, "sum");
  assert(ticks.length >= 5 && /^[A-Z][a-z]+ \d+$/.test(ticks[0]) && ticks[0] === new Date(at(-7 * 1440 + 1440)).toLocaleDateString(undefined, { month: "short", day: "numeric" }).replace(/\d+/, d => d), ticks.join());
  assert.equal(new Set(ticks).size, ticks.length, "no two ticks read the same");
  hitOf(out, "week:a").listeners.pointermove({ clientX: 300, pointerType: "mouse" });
  assert.match(tipOf(out, "week:a"), /^\w{3}, \w{3} \d+, \d\d:\d\d \wM GMT\S* (\d+d \d+h|\d+h \d+m) ago \d/);
  assert(rowsIn(out, "week:a").slice(1).every(r => /^\w{3}, \w{3} \d+, \d\d:\d\d \wM$/.test(r[0])));
});

await test("eight colors, a dash from the ninth account on, and full names for two that read the same", async () => {
  const place = i => ({ id: "p" + i, label: i > 7 ? "team@" + ["north", "south"][i - 8] + ".example" : "p" + i + "@example.com", priority: 20 - i, group: "ready", week: win(30 + i, 3000 + i, 30), five_hour: win(20, 100) });
  const body = { ...ranking, decisions: [], providers: [{ provider: "claude", quota_supported: true, next: "p0", places: Array.from({ length: 10 }, (_, i) => place(i)) }] };
  const { out } = await loaded(body), sum = out.find("sum"), path = id => lines(sum).find(n => n.attrs["data-k"] === id);
  assert.equal(new Set(lines(sum).slice(0, 8).map(n => n.attrs.style)).size, 8);
  assert.deepEqual([path("p7"), path("p8"), path("p9")].map(n => [n.attrs.style, n.has("alt")]), [["stroke:var(--c8)", false], ["stroke:var(--c1)", true], ["stroke:var(--c2)", true]]);
  assert.deepEqual(sum.findAll(n => n.has("dlab")).slice(7).map(n => n.textContent), ["Claude p7", "Claude team@north.example", "Claude team@south.example"]);
  assert(byFk(out, "pick:p8").find("sw-line").has("alt") && !byFk(out, "pick:p7").find("sw-line").has("alt"));
  // Every color is told from the panel and from the others, with and without color vision.
  const css = src.slice(src.indexOf("<style>"), src.indexOf("</style>"));
  const lin = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(c => c <= .04045 ? c / 12.92 : ((c + .055) / 1.055) ** 2.4);
  const lab = ([r, g, b]) => { const [l, m, s] = [.4122214708 * r + .5363325363 * g + .0514459929 * b, .2119034982 * r + .6806995451 * g + .1073969566 * b, .0883024619 * r + .2817188376 * g + .6299787005 * b].map(Math.cbrt); return [.2104542553 * l + .793617785 * m - .0040720468 * s, 1.9779984951 * l - 2.428592205 * m + .4505937099 * s, .0259040371 * l + .7827717662 * m - .808675766 * s]; };
  // Machado 2009: red-blind and green-blind.
  const blind = [[[.152286, 1.052583, -.204868], [.114503, .786281, .099216], [-.003882, -.048116, 1.051998]], [[.367322, .860646, -.227968], [.280085, .672501, .047413], [-.01182, .04294, .968881]]];
  const views = c => [lab(c), ...blind.map(m => lab(m.map(r => Math.max(0, Math.min(1, r[0] * c[0] + r[1] * c[1] + r[2] * c[2])))))];
  const far = (a, b) => 100 * Math.hypot(...a.map((v, i) => v - b[i])), lum = c => .2126 * c[0] + .7152 * c[1] + .0722 * c[2];
  for (const t of [css.match(/^:root\{.*$/m)[0], css.match(/^:root\[data-theme=dark\]\{.*$/m)[0]]) {
    const v = k => { const h = t.match(new RegExp("--" + k + ":(#[0-9a-f]+)"))[1]; return lin(h.length === 4 ? "#" + [...h.slice(1)].map(c => c + c).join("") : h); };
    const panel = lum(v("panel")), all = [1, 2, 3, 4, 5, 6, 7, 8].map(i => v("c" + i));
    for (const [i, c] of all.entries()) {
      const [hi, lo] = [lum(c), panel].sort((a, b) => b - a);
      assert((hi + .05) / (lo + .05) >= 3, "c" + (i + 1) + " on the panel");
      for (const [j, e] of all.entries()) if (j < i) { const [x, y] = [views(c), views(e)]; assert(far(x[0], y[0]) >= 13 && far(x[1], y[1]) >= 8 && far(x[2], y[2]) >= 8, "c" + (i + 1) + " and c" + (j + 1)); }
    }
  }
});

await test("Shift, Command or Control with a click compares accounts", async () => {
  const { out } = await loaded(ranking), sum = out.find("sum"), on = () => lines(sum).filter(n => !n.has("off")).map(n => n.attrs["data-k"]).sort().join("");
  const click = (id, extra = {}) => byFk(out, "pick:" + id).listeners.click(extra);
  click("a");
  assert.equal(on(), "a");
  click("d", { shiftKey: true });
  assert.equal(on(), "ad");
  click("b", { metaKey: true });
  assert.equal(on(), "abd");
  click("a", { ctrlKey: true });
  assert.equal(on(), "bd");
  assert.deepEqual(["a", "b", "d"].map(id => byFk(out, "pick:" + id).attrs["aria-pressed"]), ["false", "true", "true"]);
  click("e");
  assert.equal(on(), "e", "a plain click picks one again");
  click("e");
  assert.equal(on(), "abde");
});

await test("the tooltip says what held an account back", async () => {
  // The 5-hour window was at 94% three hours ago, and at 84% five hours ago.
  const body = measuredAccount(() => 41, m => m >= -200 && m <= -150 ? 94 : m >= -320 && m <= -270 ? 84 : 10), { out } = await loaded(body);
  const now_ = +svgOf(out, "sum").findAll(n => n.has("nowl"))[0].attrs.x1, say = m => { hitOf(out, "sum").listeners.pointermove({ clientX: now_ + m / 20160 * 752, pointerType: "mouse" }); return tipOf(out, "sum"); };
  assert.match(say(-165), /41% Claude m, held back by its 5-hour window, 94%/);
  assert.match(say(-285), /41% Claude m, near the gate of its 5-hour window, 84%/);
  assert.match(say(-900), /41% Claude m$/);
});

await test("5-hour charts share one axis, crosshair and zoom", async () => {
  const { out } = await loaded(ranking), names = ["short:a", "short:b", "short:d"], x = n => +svgOf(out, n).findAll(e => e.has("nowl"))[0].attrs.x1;
  assert.equal(new Set(names.map(x)).size, 1, "now is at the same place on each");
  hitOf(out, "short:a").listeners.pointermove({ clientX: 500, pointerType: "mouse" });
  const other = svgOf(out, "short:d");
  assert(other.find("tc-hover").style.display === "" && /%/.test(other.find("tc-vlab").textContent), "the same moment, with its value");
  assert(byFk(out, "chart:short:d").parent.find("tip").hidden, "and one tooltip");
  hitOf(out, "short:a").listeners.pointerdown({ clientX: 300, pointerId: 1, pointerType: "mouse" });
  hitOf(out, "short:a").listeners.pointermove({ clientX: 400, pointerType: "mouse" });
  hitOf(out, "short:a").listeners.pointerup({ clientX: 400, pointerType: "mouse" });
  assert(names.every(n => byFk(out, "chart:" + n).parent.has("zoomed")) && !byFk(out, "chart:week:a").parent.has("zoomed"));
  byFk(out, "zoom:short:d").listeners.click();
  assert(!names.some(n => byFk(out, "chart:" + n).parent.has("zoomed")));
});

await test("status strips differ by height too", async () => {
  const { out } = await loaded(measuredAccount(m => m < -5000 ? 99 : m < -3000 ? 90 : 20));
  const rects = out.find("sum").find("strip").findAll(n => n.tagName === "rect" && /--[gar]\)/.test(n.attrs.style || "")), high = Object.fromEntries(rects.map(n => [n.attrs.style.match(/--(\w)/)[1], +n.attrs.height]));
  assert(high.g < high.a && high.a < high.r, JSON.stringify(high));
});

await test("an old reading says its age, and its line is dotted since", async () => {
  const old = (m, extra = {}) => measuredAccount(() => 50, () => 20, { week: { ...win(50, 4080, 30), observed_at: at(-m) }, five_hour: { ...win(20, 100), observed_at: at(-m) }, ...extra });
  const { out } = await loaded(old(1200));
  assert.match(seen(out.find("sum-item")), /50% used, read 20h 0m ago 2d 20h left/);
  assert.match(seen(out.find("card")), /This week 50% used, read 20h 0m ago · 30% unused at reset Table .* 5-hour windows, last 24 hours 20% used, read 20h 0m ago · resets in 1h 40m/);
  assert(["sum", "week:m", "short:m"].every(n => svgOf(out, n).findAll(e => e.has("old")).length === 1));
  hitOf(out, "week:m").listeners.pointermove({ clientX: +svgOf(out, "week:m").findAll(n => n.has("nowl"))[0].attrs.x1 - 20, pointerType: "mouse" });
  assert.match(tipOf(out, "week:m"), /No newer reading since /);
  // Two checks are 20 minutes here.
  for (const [m, says] of [[20, false], [21, true]]) assert.equal(/read \d+m ago/.test(seen((await loaded(old(m))).out.find("card"))), says);
});

await test("a banked reset's end draws the pointer and says what it is", async () => {
  const { out } = await loaded(withResets), gem = out.find("sum").findAll(n => n.has("gem"))[1], x = +gem.attrs.d.match(/^M([\d.]+)/)[1];
  hitOf(out, "sum").listeners.pointermove({ clientX: x + 5, pointerType: "mouse" });
  assert(tipOf(out, "sum").startsWith(inFull(2 * 1440)), "the expiry itself, not the nearest half hour");
  assert.match(tipOf(out, "sum"), /Codex studio's banked reset expires\./);
  // A reset of the week and a gate have words too.
  hitOf(out, "sum").listeners.pointermove({ clientX: +svgOf(out, "sum").findAll(n => n.has("nowl"))[0].attrs.x1 + 1335 / 20160 * 752 + 3, pointerType: "mouse" });
  assert.match(tipOf(out, "sum"), /Claude alex resets\./);
});

await test("tables have round hours, and a row for each peak, gate, reset and now", async () => {
  // 94% of the 5-hour window for 30 minutes between two rows.
  const body = measuredAccount(() => 41, m => m === -180 ? 94 : m < -180 && m > -400 ? 60 : 3);
  body.providers[0].places[0].history.push(...[-185, -175].map(m => [unix(m), 41, m === -185 ? 93 : 94]));
  body.providers[0].places[0].history.sort((a, b) => a[0] - b[0]);
  const { out } = await loaded(body), rows = rowsIn(out, "short:m").slice(1);
  const plain = rows.filter(r => !r[2] || r[2] === "projected"), marked = rows.filter(r => r[2] && r[2] !== "projected");
  assert(plain.every(r => /:00 \wM$/.test(r[0])), "round local hours");
  assert.deepEqual(marked.map(r => r.slice(1)), [["93%", "reaches 90%"], ["94%", "highest before the reset"], ["3%", "now"], ["30%", "projected, the window resets"]]);
  assert.equal(marked[2][0], new Date(now).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" }) + ", " + timeAt(0));
  const week = rowsIn((await loaded(ranking)).out, "sum").slice(1);
  assert(week.some(r => /^projected, Claude alex resets$/.test(r.at(-1))) && week.some(r => r.at(-1) === "now"));
});

await test("the keyboard: zoom keeps its moment, days, values read out, and named table buttons", async () => {
  const p = await loaded(measuredAccount(m => 40 + m / 1000)), { out, els } = p, title = () => tipOf(out, "sum").match(/^.*?GMT\S*/)[0];
  // The crosshair moves on a grid of 10 minutes, so it's a day back to within 5.
  const day = m => inFull(m).split(", ").slice(0, 2).join(", ");
  byFk(out, "chart:sum").focus();
  keyOn(out, "sum", "PageUp");
  keyOn(out, "sum", "PageUp");
  assert(title().startsWith(day(-2880)), title());
  assert(els["#say"].textContent.startsWith(title()) && /37% Claude m/.test(els["#say"].textContent), els["#say"].textContent);
  const was = title();
  keyOn(out, "sum", "+");
  keyOn(out, "sum", "+");
  assert(byFk(out, "chart:sum").parent.has("zoomed") && title() === was, "zoomed in on the same moment");
  keyOn(out, "sum", "-");
  assert.equal(title(), was);
  keyOn(out, "sum", "0");
  assert(!byFk(out, "chart:sum").parent.has("zoomed") && title() === was);
  keyOn(out, "sum", "PageDown");
  assert(title().startsWith(day(-1440)));
  // Shift with an arrow isn't the chart's.
  let stopped = false;
  byFk(out, "chart:sum").listeners.keydown({ ...key("ArrowLeft"), shiftKey: true, stopPropagation() { stopped = true; }, preventDefault() { stopped = true; } });
  assert(!stopped && title().startsWith(day(-1440)));
  const names = out.findAll(n => /^table:/.test(n.attrs["data-fk"] || "")).map(n => n.attrs["aria-label"]);
  assert.deepEqual(names, ["Weekly use as a table", "m@example.com, this week, as a table", "m@example.com, 5-hour windows as a table"]);
  assert.equal(byFk(out, "chart:sum").attrs.role, "application", "a screen reader leaves it the arrow keys");
});

await test("a zoom that no longer fits is dropped, a double-click leaves no pin, and only the first button works", async () => {
  // The week resets, and the zoom was inside the old one.
  const old = measuredAccount(() => 41), next = measuredAccount(() => 0, () => 0, { week: win(0, 10000, 90), history: [[unix(-1), 0, 0]] });
  const p = await loaded(old, [ok(next)]), { out } = p;
  byFk(out, "chart:week:m").focus();
  keyOn(out, "week:m", "Home");
  keyOn(out, "week:m", "+");
  keyOn(out, "week:m", "+");
  assert(byFk(out, "chart:week:m").parent.has("zoomed"));
  p.doc.activeElement = p.doc.body;
  await again(p.els);
  assert(!byFk(out, "chart:week:m").parent.has("zoomed"));
  // The pointer moves a little between the clicks of a double-click.
  const q = (await loaded(ranking)).out, on = (type, clientX, extra = {}) => hitOf(q, "sum").listeners[type]({ clientX, pointerId: 1, pointerType: "mouse", ...extra });
  const pair = () => { on("pointermove", 300); on("click", 300, { detail: 1 }); on("pointermove", 306); on("click", 306, { detail: 2 }); on("dblclick", 306); };
  pair();
  assert(q.find("pinchip").hidden);
  on("pointermove", 200);
  on("click", 200, { detail: 1 });
  const pin = q.find("pinchip").textContent;
  pair();
  assert.equal(q.find("pinchip").textContent, pin, "an earlier pin is still there");
  on("pointerdown", 200, { button: 2 });
  on("pointermove", 400);
  on("pointerup", 400);
  assert(!byFk(q, "chart:sum").parent.has("zoomed"), "the right button doesn't zoom");
});

await test("a tap shows a moment without a pin, and the tooltip leaves a narrow chart in sight", async () => {
  const p = await loaded(ranking), { out } = p, tap = type => hitOf(out, "sum").listeners[type]({ clientX: 300, pointerId: 1, pointerType: "touch" });
  tap("pointerdown");
  tap("pointerup");
  tap("click");
  tap("pointerleave");
  const fig = byFk(out, "chart:sum").parent, tip = fig.find("tip");
  assert(!tip.hidden && out.find("pinchip").hidden, "a chip would push the chart away under the finger");
  p.doc.listeners.pointerdown({ target: out, pointerType: "touch" });
  assert(tip.hidden);
  // The fake chart is 800 px wide and 342 high, and the tooltip is 40 high.
  assert.equal(tip.style.top, "26px");
  Object.defineProperty(fig, "clientWidth", { get: () => 300 });
  const at = (top, high) => { p.win.innerHeight = high; fig.getBoundingClientRect = () => ({ top, left: 0, right: 300, bottom: top + 342 }); hitOf(out, "sum").listeners.pointermove({ clientX: 120, pointerType: "mouse" }); return tip.style.top; };
  assert.deepEqual([at(100, 900), at(400, 700), at(10, 300)], ["346px", "-44px", "346px"], "below it, above it, and below when neither fits");
});

await test("closed explanations take up no room", () => {
  const rule = src.match(/^\.about \.pop\{[^}]*\}/m)[0];
  assert(/display:none/.test(rule) && !/visibility/.test(rule), "a hidden box still widens the page");
});

// ---------- the time shown ----------
// What the history route answers: these accounts with a reading each hour at the week's
// and the 5-hour window's use, and whatever else a test needs.
const days = n => n * 1440;
const history = (from, to, accounts = { m: () => [30, 5] }, extra = {}) => {
  const rows = f => { const out = []; for (let t = Math.ceil(from / 3600) * 3600; t < to; t += 3600) { const v = f((t - unix(0)) / 60); if (v) out.push([t, ...v]); } return out; };
  const list = Object.entries(accounts).map(([id, f]) => ({ id, label: id + "@example.com", provider: "claude", listed: true, since: unix(days(-60)), samples: rows(f), week_resets: [], short_resets: [], ...(f.extra || {}) }));
  return { status: 200, body: { version: "dev", now, from, to, since: unix(days(-60)), step: 3600, rules: { gate_5h: 90, gate_7d: 98 }, accounts: list, weeks: [], sessions: { total: 0, core: 0, accounts: [] }, ...extra } };
};
// Local midnight some days from the fixture's day, in unix seconds.
const midnightAt = n => { const d = new Date(now); return new Date(d.getFullYear(), d.getMonth(), d.getDate() + n).getTime() / 1000; };
const stored = body => ({ ...body, history_since: unix(days(-60)) });
const pressed = p => p.els["#time"].findAll(n => n.attrs["aria-pressed"] === "true").map(n => n.textContent).join();
const shownName = p => byFk(p.els["#time"], "name").textContent;
const setSpan = (p, k) => byFk(p.els["#time"], "span:" + k).listeners.click();
const asks = p => p.pastCalls.map(c => c.url.match(/from=(\d+)&to=(\d+)/).slice(1).map(Number));

await test("at now a week shows, and Day changes the main chart only, without a request", async () => {
  const p = await loaded(stored(ranking)), { out } = p, week = under(out, "sum"), cards = drawn(out.find("accounts"));
  assert.deepEqual([shownName(p), pressed(p), p.els["#time"].hidden], ["Last 7 days, next 7", "Week", false]);
  const ends = m => new Date(at(m)).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" }) + ", " + timeAt(m);
  assert.deepEqual(hintOf(p, byFk(p.els["#time"], "name")), [ends(days(-7)) + " to " + ends(days(7)) + ", " + zoneAt(days(7)), "Click to pick a date."]);
  byFk(p.els["#time"], "span:day").focus();
  setSpan(p, "day");
  assert.deepEqual([shownName(p), pressed(p)], ["Last 24 hours, next 24", "Day"]);
  assert(under(out, "sum").some(t => /\d:\d\d/.test(t)) && under(out, "sum").filter(t => /\d:\d\d/.test(t)).every(t => /:00/.test(t)), "round local hours");
  assert.equal(p.doc.activeElement, byFk(p.els["#time"], "span:day"), "the button keeps the focus");
  assert.equal(drawn(out.find("accounts")), cards, "the account cards don't change");
  setSpan(p, "week");
  assert.deepEqual([under(out, "sum"), p.pastCalls.length], [week, 0]);
});

await test("a month at now: the older days from the database, joined to the live ones", async () => {
  let answer;
  const body = stored(measuredAccount(() => 40)), local = {}, p = await loaded(body, [ok(body)], undefined, () => new Promise(r => { answer = r; }), local), { out } = p, week = lines(out.find("sum"))[0].attrs.d;
  setSpan(p, "month");
  assert.deepEqual([shownName(p), pressed(p)], ["Last 30 days, next 7", "Month"], "the control answers at once");
  assert(out.has("waiting") && out.attrs["aria-busy"] === "true" && lines(out.find("sum"))[0].attrs.d === week, "the old chart stays, dimmed");
  await tick(25);
  assert.deepEqual(asks(p), [[midnightAt(-30), midnightAt(-5)]]);
  answer(history(...asks(p)[0], { m: () => [30, 5] }));
  await tick();
  assert(!out.has("waiting") && out.attrs["aria-busy"] === "false");
  const d = lines(out.find("sum"))[0].attrs.d, xs = [...d.matchAll(/[ML]([\d.]+)/g)].map(m => +m[1]);
  assert.equal(d.split("M").length - 1, 1, "one line without a break where they meet");
  assert(xs.every((x, i) => !i || x >= xs[i - 1]) && xs[0] < 36, "from 30 days ago, in order");
  // The live answer has the last 7 days, at 40%.
  const nowX = +svgOf(out, "sum").findAll(n => n.has("nowl"))[0].attrs.x1, say = day => { hitOf(out, "sum").listeners.pointermove({ clientX: nowX + day * 752 / 37, pointerType: "mouse" }); return tipOf(out, "sum"); };
  assert(/ 30% Claude m/.test(say(-20)) && / 40% Claude m/.test(say(-3)), say(-20));
  assert(p.els["#time"].hidden === false && local["bestbefore-span"] === "month");
  // The next live answer needs no new request, and neither does coming back to Month.
  hitOf(out, "sum").listeners.pointerleave({ pointerType: "mouse" });
  await again(p.els);
  setSpan(p, "week");
  setSpan(p, "month");
  await tick(25);
  assert.equal(p.pastCalls.length, 1);
});

await test("a page opened on Month draws at once, and says when the older days can't be loaded", async () => {
  const body = stored(measuredAccount(() => 40)), answers = [{ status: 503, body: { error: "The plugin can't read the database." } }], local = { "bestbefore-span": "month" };
  const p = await loaded(body, [], undefined, (a, b) => answers.shift() || history(a, b), local), { out } = p;
  await tick(20);
  assert.equal(lines(out.find("sum")).length, 1);
  assert(out.find("sum").findAll(n => n.tagName === "text").some(n => n.textContent === "Couldn't load these days"));
  const says = out.find("sum").find("missing");
  assert.match(says.textContent, /^Couldn't load Nov 19 to Dec 13\. The plugin can't read the database\. Try again$/);
  byFk(out, "again").focus();
  byFk(out, "again").listeners.click();
  await tick(20);
  assert(!out.find("sum").find("missing") && p.pastCalls.length === 2);
  assert.equal(p.doc.activeElement, byFk(p.els["#time"], "name"), "the button is gone, and the focus isn't lost");
  // Without a database there is nothing to ask for.
  const q = await loaded(measuredAccount(() => 40), [], undefined, undefined, { "bestbefore-span": "month" });
  await tick(20);
  assert(q.pastCalls.length === 0 && q.out.find("sum").findAll(n => n.tagName === "text").some(n => /^No data before /.test(n.textContent)));
  assert.equal(shownName(await loaded(ranking, [], undefined, undefined, { "bestbefore-span": "year" })), "Last 7 days, next 7", "a span it doesn't know");
});

const control = (p, fk) => byFk(p.els["#time"], fk);
const move = async (p, fk, e) => { control(p, fk).listeners.click(e); await tick(25); };
const span = (a, b) => dateAt(days(a)) + " to " + dateAt(days(b));
const hintAt = (p, fk) => { const says = hintOf(p, control(p, fk)); p.doc.listeners.keydown({ key: "Escape" }); return says; };
// The live answer has an account at 50%, whose last days were at 40%. In the past it was at 33%.
const live = stored(measuredAccount(() => 40)), was = (a, b, extra) => history(a, b, { m: () => [33, 7] }, extra);
// What only a page about now has.
const nowOnly = /Now\b|will expire|unused at reset|\bleft\b|Next|On track|Fast pace|Order for new|Banked|Recent choices|50%.used|40%|resets in/;

await test("the arrows move by what shows, or by a day with Shift, and a past page has nothing about now", async () => {
  const p = await loaded(live, [], undefined, was), { out } = p, page_ = () => out.children.map(drawn).join(""), before = page_();
  assert.deepEqual([control(p, "forth").attrs["aria-disabled"], control(p, "back").attrs["aria-disabled"], control(p, "tonow").hidden], ["true", "false", true]);
  assert.deepEqual([hintAt(p, "back"), hintAt(p, "forth")], [["Previous week", "Hold Shift for one day."], ["The time shown ends now"]]);
  setSpan(p, "day");
  assert.deepEqual(hintAt(p, "back"), ["Previous day"], "where Shift changes nothing");
  setSpan(p, "week");
  await move(p, "forth");
  assert.equal(shownName(p), "Last 7 days, next 7");
  await move(p, "back");
  assert.equal(shownName(p), span(-13, -7));
  assert.deepEqual(asks(p), [[midnightAt(-13), midnightAt(-6)]], "whole local days");
  assert.deepEqual(p.pastCalls[0].auth, "Bearer k1");
  assert(!nowOnly.test(seen(out).replace(/50% (?=\d)/g, "")), seen(out).slice(0, 300));
  assert(!out.findAll(n => n.has("proj") || n.has("nowl") || n.has("pl") || n.has("pill")).length, "no projection, no Now and no status");
  assert.deepEqual(out.findAll(n => n.tagName === "h2").map(n => n.textContent), ["Weekly use", "Expired unused", "Where new sessions went", "Accounts"]);
  assert.match(seen(out.find("sum-item")), /^m@example\.com 33% highest no week ended$/);
  assert.match(seen(out.find("card")), /Weekly use 33% highest .*5-hour windows 7% highest/);
  hitOf(out, "sum").listeners.pointermove({ clientX: 300, pointerType: "mouse" });
  assert.match(tipOf(out, "sum"), / 33% Claude m$/);
  hitOf(out, "sum").listeners.pointerleave({ pointerType: "mouse" });
  await move(p, "forth");
  assert.deepEqual([shownName(p), p.pastCalls.length], ["Last 7 days, next 7", 1]);
  assert.equal(page_(), before, "back at now, as it was");
  await move(p, "back", { shiftKey: true });
  assert.equal(shownName(p), span(-7, -1));
  await move(p, "back", { shiftKey: true });
  await move(p, "forth", { shiftKey: true });
  assert.equal(shownName(p), span(-7, -1));
  // Another span keeps the last day.
  setSpan(p, "day");
  assert.equal(shownName(p), "Yesterday");
  setSpan(p, "month");
  assert.equal(shownName(p), span(-30, -1));
  await tick(25);
  assert.match(out.textContent, /5-hour windows, highest in each 6 hours/);
  assert.match(hintAt(p, "name")[0], /^\w+, \w+ \d+, 12:00 AM to \w+, \w+ \d+, 12:00 AM, GMT\S*$/);
  await move(p, "tonow");
  assert.deepEqual([shownName(p), control(p, "tonow").hidden, p.doc.activeElement], ["Last 30 days, next 7", true, control(p, "name")]);
});

await test("ten quick clicks make one request, and going back over them none", async () => {
  const p = await loaded(live, [], undefined, was), back = control(p, "back"), names = [];
  back.focus();
  for (let i = 0; i < 6; i++) { back.listeners.click(); names.push(shownName(p)); }
  assert.deepEqual([names[0], names[5], p.pastCalls.length], [span(-13, -7), span(-48, -42), 0], "the name moves with each click");
  await tick(25);
  assert.deepEqual(asks(p), [[midnightAt(-48), midnightAt(-41)]]);
  assert.equal(p.doc.activeElement, back, "the focus stays on the arrow");
  await move(p, "forth");
  await move(p, "back");
  assert.equal(p.pastCalls.length, 2, "an answer is kept for the visit");
  assert(!Object.keys(p.els).includes("nothing") && !p.out.has("waiting"));
});

await test("an answer for another time never shows, whatever the order", async () => {
  for (const deaf of [false, true]) {
    const waiting = new Map(), body = (a, b, w) => history(a, b, { m: () => [w, 7] });
    const session = { "bestbefore-key": "k1" }, p = page({ session, responses: [ok(live), ok(stored(measuredAccount(() => 40, () => 0, { week: win(77, 4080, 10) })))], past: (a, b) => new Promise(r => waiting.set(a, w => r(body(a, b, w)))), deaf });
    await tick();
    const top = () => seen(p.out.find("sum-item")), one = midnightAt(-13), two = midnightAt(-20);
    await move(p, "back");
    await move(p, "back");
    assert.equal(p.pastCalls[0].signal.aborted, true, "a new request takes the old one back");
    waiting.get(two)(22);
    await tick();
    assert.match(top(), /22% highest/);
    waiting.get(one)(11);
    await tick();
    assert.match(top(), /22% highest/, "the late answer is dropped");
    // Back at now before the answer comes.
    await move(p, "back");
    await move(p, "tonow");
    waiting.get(midnightAt(-27))(44);
    await tick();
    assert.match(top(), /50% used/);
    // A live answer while the past shows changes nothing on it, and only live ones are stored.
    await move(p, "back");
    await move(p, "back");
    if (!/22%/.test(top())) { waiting.get(two)(22); await tick(); }
    const past = drawn(p.out);
    await again(p.els);
    await tick();
    assert.equal(drawn(p.out), past);
    const copy = JSON.parse(session[COPY]);
    assert.deepEqual([copy.data.providers[0].places[0].week.used_percent, "samples" in copy.data, /"samples"/.test(session[COPY])], [77, false, false]);
    assert.match(updated(p), /Updated 0s ago/);
    await move(p, "tonow");
    assert.match(top(), /77% used/, "and now has the new numbers");
  }
});

await test("a past time has no forecast, so it has no range", async () => {
  const p = await loaded(stored(measuredAccount(() => 40, () => 0, { week: { ...win(50, 4080, 30), ...spread(10, 48) } })), [], undefined, (a, b) => history(a, b)), { out } = p;
  assert(fans(out).length === 2 && /About 30% \(10 to 48%\)/.test(out.textContent));
  await move(p, "back");
  assert(p.pastCalls.length === 1 && /Expired unused/.test(out.textContent));
  assert(!fans(out).length && !/10 to 48%|8 in 10|likely/.test(out.textContent));
});

await test("a time that can't be loaded says so, and tries again", async () => {
  const answers = [{ status: 503, body: { error: "The plugin is stopping." } }, { throws: "Failed to fetch" }, { status: 404, body: "x" }];
  const p = await loaded(live, [], undefined, (a, b) => answers.shift() || was(a, b)), { out } = p, says = () => seen(out);
  await move(p, "back");
  assert.equal(says(), "Weekly use Couldn't load " + span(-13, -7) + ". The plugin is stopping. Try again");
  assert(!out.has("waiting") && control(p, "back").attrs["aria-disabled"] === "false", "the control still works");
  byFk(out, "again").listeners.click();
  assert(out.has("waiting"));
  await tick(20);
  assert.match(says(), /Failed to fetch Try again$/);
  byFk(out, "again").listeners.click();
  await tick(20);
  assert.match(says(), /HTTP 404\. Try again$/, "a plugin without the route");
  byFk(out, "again").listeners.click();
  await tick(20);
  assert.match(says(), /33% highest/);
  // An answer that doesn't say which time it is for, or another one, is a failure.
  for (const change of [{ from: undefined }, { to: undefined }, { from: 1 }, { accounts: undefined }]) {
    const q = await loaded(live, [], undefined, (a, b) => { const r = was(a, b); Object.assign(r.body, change); return r; });
    await move(q, "back");
    assert.match(seen(q.out), /^Weekly use Couldn't load .*\. The plugin answered for another time\. Try again$/);
  }
  // An older plugin ignores the question and sends its live answer.
  const old = await loaded(live, [], undefined, () => ok(live));
  await move(old, "back");
  assert(!/%/.test(seen(old.out)), "live numbers never show under a past date");
  // One day has one name.
  const day = await loaded(live, [], undefined, () => ({ status: 503, body: { error: "Busy." } }));
  setSpan(day, "day");
  await move(day, "back");
  assert.equal(seen(day.out), "Weekly use Couldn't load " + dateAt(days(-1)) + ". Busy. Try again");
  // A refused key signs out.
  const out401 = await loaded(live, [], undefined, () => ({ status: 401 }));
  await move(out401, "back");
  assert(!out401.els["#signin"].hidden && out401.els["#time"].hidden && !out401.out.children.length && said(out401) === "That management key was refused.");
});

await test("both ends: no arrow past now or before the first reading", async () => {
  const body = { ...live, history_since: unix(days(-17)) }, p = await loaded(body, [], undefined, was), back = control(p, "back");
  await move(p, "back");
  assert.equal(back.attrs["aria-disabled"], "false");
  await move(p, "back");
  assert.deepEqual([shownName(p), back.attrs["aria-disabled"], hintAt(p, "back")], [span(-20, -14), "true", ["No data before " + dateAt(days(-17))]]);
  await move(p, "back");
  assert.equal(shownName(p), span(-20, -14));
  // Without a stored reading there is nothing to go back to.
  const none = await loaded(measuredAccount(() => 40));
  await move(none, "back");
  assert.deepEqual([shownName(none), control(none, "back").attrs["aria-disabled"], hintAt(none, "back")], ["Last 7 days, next 7", "true", ["Nothing is stored to go back to"]]);
});

await test("on touch, a button's tooltip shows only what a tap doesn't", async () => {
  const p = await loaded({ ...live, history_since: unix(days(-10)) }, [], undefined, was), box = p.els["#hint"];
  const tap = fk => { const target = control(p, fk); for (const type of ["pointerdown", "pointerup"]) p.doc.listeners[type]({ target, pointerType: "touch" }); target.listeners.click({}); return box.hidden ? "" : box.children[0].textContent; };
  assert.equal(tap("back"), "", "no word about Shift");
  await tick(25);
  assert.equal(tap("back"), "No data before " + dateAt(days(-10)), "why it's off now");
  assert.match(tap("name"), /, 12:00 AM to .*, GMT/, "the exact ends, beside the calendar");
});

await test("Shift with an arrow key moves the time, and the date picker goes to a day", async () => {
  const p = await loaded(live, [], undefined, was), press = (target, extra = {}) => p.doc.listeners.keydown({ key: "ArrowLeft", shiftKey: true, target, preventDefault() {}, ...extra });
  press(p.els["#key"]);
  press(p.out, { shiftKey: false });
  press(p.out, { metaKey: true });
  assert.equal(shownName(p), "Last 7 days, next 7", "not while typing, and not without Shift");
  press(p.out);
  press(byFk(p.out, "chart:sum"));
  assert.equal(shownName(p), span(-20, -14), "on a chart too");
  press(p.out, { key: "ArrowRight" });
  assert.equal(shownName(p), span(-13, -7));
  const input = p.els["#time"].findAll(n => n.tagName === "input")[0], iso = n => { const d = new Date(at(days(n))), two = v => String(v).padStart(2, "0"); return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()); };
  control(p, "name").listeners.click();
  assert.deepEqual([input.picked, input.min, input.max, input.value], [true, iso(-60), iso(0), iso(-7)]);
  input.value = iso(-30);
  input.listeners.change();
  assert.equal(shownName(p), span(-36, -30), "the day picked is the last one shown");
  input.value = iso(0);
  input.listeners.change();
  assert.equal(shownName(p), "Last 7 days, next 7");
  input.value = "";
  input.listeners.change();
  assert.equal(shownName(p), "Last 7 days, next 7");
});

await test("a past page: what ended and expired, who left, gaps, one crosshair and one zoom", async () => {
  // m reset 9 days ago at 60%. g left the pool, and came to it 10 days ago. For 14 hours nothing was read.
  const reset = -days(9), quiet = m => m > -days(11) && m < -days(11) + 840;
  const use = m => quiet(m) ? undefined : [m < reset ? 60 : 20, 95], gone = m => m < -days(10) ? undefined : [80, 5];
  gone.extra = { listed: false, provider: "", label: "claude-old", since: unix(-days(10)) };
  const p = await loaded(live, [], fairShare(-2400, [{ id: "m", provider: "claude", costs_1h: costs(() => 1) }]), (a, b) => {
    const r = history(a, b, { m: use, g: gone }, { weeks: [{ account: "m", label: "m@example.com", provider: "claude", reset_at: at(reset), used_percent: 60, unused_percent: 40, read_at: at(reset - 5) }], sessions: { since: unix(-days(40)), total: 12, core: 2, accounts: [{ id: "m", label: "m@example.com", provider: "claude", count: 7 }, { id: "g", label: "claude-old", provider: "", count: 3 }] } });
    r.body.accounts[0].week_resets = [unix(reset)];
    const gap = -days(11);
    r.body.accounts[0].samples.push([unix(gap + 400), null, null]);
    r.body.accounts[0].samples.sort((x, y) => x[0] - y[0]);
    return r;
  }), { out } = p;
  await move(p, "back");
  const items = out.findAll(n => n.has("sum-item")).map(seen);
  assert.match(items[0], /^m@example\.com 60% highest 40% expired, about \$\d+$/);
  assert.match(items[1], /^claude-old 80% highest no week ended$/);
  assert.deepEqual(out.findAll(n => n.has("sum-prov")).map(n => n.find("sub").textContent), ["Claude", "No longer in the pool"]);
  assert.match(seen(out.find("expired")), /m@example\.com Claude · ended \w+ \d+ 40% expired, about \$\d+ 60% used$/);
  assert.match(seen(out.find("went")), /^Where new sessions went Claude m 7 claude-old 3 Left to the core 2 Best Before picked 10, the core's tiers 2\.$/);
  const sum = svgOf(out, "sum");
  assert.equal(sum.findAll(n => n.has("loss")).length, 1, "what expired has its bar at the reset");
  assert.equal(new Set(lines(out.find("sum")).map(n => n.attrs.style)).size, 2, "an account that left has a color of its own");
  const words_ = name => svgOf(out, name).findAll(n => n.tagName === "text").map(n => n.textContent);
  assert(words_("week:m").includes("No readings") && words_("week:g").some(t => t === "No data before " + dateAt(-days(10))) && words_("week:m").includes("60%"));
  assert.equal(svgOf(out, "week:m").findAll(n => n.has("pace")).length, 1);
  assert.match(seen(out.findAll(n => n.has("card"))[0]), /5-hour windows 95% highest · \d+d \d+h at the gate/);
  // One crosshair and one zoom for the whole page.
  hitOf(out, "week:m").listeners.pointermove({ clientX: 600, pointerType: "mouse" });
  assert(["sum", "short:m", "week:g", "short:g"].every(n => svgOf(out, n).find("tc-hover").style.display === ""));
  hitOf(out, "short:g").listeners.pointerdown({ clientX: 500, pointerId: 1, pointerType: "mouse" });
  hitOf(out, "short:g").listeners.pointermove({ clientX: 560, pointerType: "mouse" });
  hitOf(out, "short:g").listeners.pointerup({ clientX: 560, pointerType: "mouse" });
  const all = ["sum", "week:m", "short:m", "week:g", "short:g"], zoomed = () => all.filter(n => byFk(out, "chart:" + n)?.parent.has("zoomed")).length;
  assert.equal(zoomed(), 5);
  await move(p, "back");
  assert.equal(zoomed(), 0, "moving clears the zoom");
  assert.match(seen(out.find("sum-item")), /60% highest/);
  // Choices that were recorded for a part of the time only.
  const late = await loaded(live, [], undefined, (a, b) => was(a, b, { sessions: { since: a + 86400, total: 1, core: 0, accounts: [{ id: "m", label: "m@example.com", provider: "claude", count: 1 }] } }));
  await move(late, "back");
  assert.match(seen(late.out.find("went")), new RegExp("tiers 0\\. Choices are recorded since " + dateAt(days(-12)) + "\\.$"));
});

await test("an answer from before the plugin knows its accounts isn't kept", async () => {
  // Every account is called gone, under its ID.
  const early = (a, b) => { const r = was(a, b, { weeks: [{ account: "m", label: "m", provider: "", reset_at: at(-days(9)), used_percent: 60, unused_percent: 40 }] }); r.body.accounts.forEach(x => Object.assign(x, { listed: false, label: x.id, provider: "" })); return r; };
  const answers = [early, early, was], p = await loaded(live, [ok(live), ok(live)], undefined, (a, b) => answers.shift()(a, b)), { out } = p;
  await move(p, "back");
  assert.match(seen(out.find("sum-item")), /^m@example\.com 33% highest/, "the page knows better");
  assert.equal(out.find("sum-prov").find("sub").textContent, "Claude");
  assert.match(seen(out.find("expired")), /m@example\.com Claude · ended/);
  // It asks again with the next live answer, and when someone comes back to this time.
  await again(p.els);
  await tick(25);
  assert.equal(p.pastCalls.length, 2);
  await move(p, "forth");
  await move(p, "back");
  assert.equal(p.pastCalls.length, 3);
  await move(p, "forth");
  await move(p, "back");
  assert.equal(p.pastCalls.length, 3, "a sure answer is kept");
});

await test("a week of an account without a reading in that time, and one that a banked reset cut short", async () => {
  const p = await loaded(live, [], undefined, (a, b) => {
    const r = was(a, b, { weeks: [{ account: "old", label: "claude-old", provider: "", reset_at: at(-days(12)), used_percent: 50, unused_percent: 50 }] });
    r.body.accounts[0].week_resets = [unix(-days(9))];
    return r;
  }), { out } = p;
  await move(p, "back");
  assert.match(seen(out.find("expired")), /claude-old Ended \w+ \d+ 50% expired 50% used$/);
  assert.notEqual(out.find("expired").find("sw-line").style["--k"], "var(--muted)", "with a color of its own");
  assert.equal(svgOf(out, "week:m").findAll(n => n.has("pace")).length, 0, "no even pace for a week that didn't run its course");
  assert(rowsIn(out, "week:m").some(r => r[2] === "a new week starts") && rowsIn(out, "sum").some(r => r.at(-1) === "Claude m starts a new week"));
});

await test("a past time without any reading", async () => {
  const p = await loaded(live, [], undefined, (a, b) => history(a, b, {}, { sessions: { total: 0, core: 0, accounts: [] } }));
  await move(p, "back");
  assert.equal(seen(p.out), "Weekly use No readings in this time. Expired unused No weekly limit reset in this time. Where new sessions went No choice was recorded yet.");
});

// The fixture's account in a past time, hour by hour from the start of the window: f gives
// its weekly and 5-hour use.
const hourly = f => (a, b) => history(a, b, { m: m => f(Math.floor((unix(m) - a) / 3600 + 1e-6)) });
const cardAt = p => p.out.find("card").findAll(n => n.has("chart-h")).map(seen).join(" "), tableRows = (p, chart) => byFk(p.out, "chart:" + chart).parent.findAll(n => n.tagName === "tr").slice(1).map(r => r.children.map(c => c.textContent));

await test("a past card's numbers: the highest use, the time at the gate, and the steps of a month", async () => {
  // At the gate for three readings in a row, and later for a single one.
  const peak = h => [h < 15 ? 30 + h : 2, { 10: 95, 11: 97, 12: 93, 20: 92 }[h] ?? 5], p = await loaded(live, [], undefined, hourly(peak));
  setSpan(p, "day");
  await move(p, "back");
  assert.match(cardAt(p), /Weekly use 44% highest Table 5-hour windows 97% highest · 2h 0m at the gate Table/);
  assert.match(byFk(p.out, "chart:short:m").attrs["aria-label"], /Highest 97%, 2h 0m at the gate\.$/);
  // A month's 5-hour chart has the highest use of each 6 hours, and so has its table.
  setSpan(p, "month");
  await tick(25);
  assert.match(cardAt(p), /5-hour windows, highest in each 6 hours 97% highest/);
  const rows = tableRows(p, "short:m").map(r => r[1]);
  assert(rows.length >= 119 && rows.length <= 121, rows.length + " rows for 30 days");
  assert.deepEqual([rows.filter(v => v !== "5%"), rows[1], rows[2], rows[3]], [["97%", "93%", "92%"], "97%", "93%", "92%"]);
  hitOf(p.out, "short:m").listeners.pointermove({ clientX: 34 + 752 / 120 * 1.5, pointerType: "mouse" });
  assert.match(tipOf(p.out, "short:m"), /97% of the 5-hour window used/);
});

await test("a past card's weeks: what they lost on average, and the even pace of each", async () => {
  const half = 3.5 * 86400, ended = (a, used, at, stale) => ({ account: "m", label: "m@example.com", provider: "claude", reset_at: new Date((a + at) * 1000).toISOString(), used_percent: used, unused_percent: 100 - used, stale });
  let stale = false;
  const p = await loaded(live, [], undefined, (a, b) => { const r = history(a, b, { m: () => [30, 5] }, { weeks: [ended(a, 10, half + 7 * 86400, false), ended(a, 30, half, stale)] }); r.body.accounts[0].week_resets = [a + half, a + half + 7 * 86400].filter(t => t < b); r.body.weeks = r.body.weeks.filter(w => Date.parse(w.reset_at) / 1000 < b); return r; });
  await move(p, "back");
  assert.match(seen(p.out.find("sum-item")), /30% highest 70% expired$/);
  // Halfway through its week when the window begins, so the even pace is at 50%, and rises.
  const tipAt = day => { hitOf(p.out, "week:m").listeners.pointermove({ clientX: 34 + 752 / 7 * day, pointerType: "mouse" }); return tipOf(p.out, "week:m"); };
  assert.match(tipAt(0), /50% even pace/);
  assert.match(tipAt(2), /7[89]% even pace/);
  stale = true;
  setSpan(p, "month");
  await tick(25);
  assert.match(seen(p.out.find("sum-item")), /at most 80% expired$/, "the average of two weeks, one read long before its end");
  assert.deepEqual(svgOf(p.out, "sum").findAll(n => n.has("loss")).map(n => n.has("thin")), [true, true], "a month's bars are faint");
});

await test("where use falls, the reset decides which week a number is from, and tables end with the last reading", async () => {
  const say = (p, t) => { byFk(p.out, "chart:sum").parent._hover.at(t * 1000); return tipOf(p.out, "sum").match(/(\d+)% Claude m/)[1] + "%"; };
  // Whether a line falls straight down, and not from one reading to the next.
  const plumb = (p, c) => { const at = [...lines(svgOf(p.out, c))[0].attrs.d.matchAll(/[ML]([\d.]+) ([\d.]+)/g)]; return at.some((q, i) => i && q[1] === at[i - 1][1] && q[2] - at[i - 1][2] > 50); };
  // Two readings around 6 AM on the window's second day, and the reset beside the one that is
  // nearer to 6 AM. Going by the nearer reading would give the other week's number.
  for (const [before, behind, off, week, short] of [[2400, 600, 300, "60%", "80%"], [600, 2400, -300, "1%", "3%"]]) for (const span of ["week", "month"]) {
    let six;
    const p = await loaded(live, [], undefined, (a, b) => {
      const r = was(a, b), m = r.body.accounts[0];
      six = a + 30 * 3600;
      m.samples = [[a, 60, 80], [six - before, 60, 80], [six + behind, 1, 3], [b - 300, 42, 9]];
      m.week_resets = m.short_resets = [six + off];
      return r;
    });
    setSpan(p, span);
    // A past week, and the older days of a month at now.
    if (span === "week") await move(p, "back"); else await tick(25);
    assert.equal(say(p, six), week, span);
    assert(plumb(p, "sum"), span);
    if (span === "month") continue;
    assert.equal(say(p, six + off), "60%", "the week ends with what it used");
    assert(plumb(p, "week:m") && plumb(p, "short:m"));
    const rows = ["week:m", "short:m"].map(c => tableRows(p, c));
    assert.deepEqual(rows.map(t => t.filter(r => /\b0?6:00 AM$/.test(r[0]))[1][1]), [week, short]);
    assert.deepEqual([tableRows(p, "sum"), ...rows].map(t => t.at(-1)[1]), ["42%", "42%", "9%"]);
  }
  // At now, the week that runs began 6,000 minutes ago. The crosshair stops within 5 minutes
  // of the moment asked for, which is nearer to the new week's first reading there.
  // The week before it ended 8,000 minutes ago, which the list of ended weeks says.
  const body = stored({ ...measuredAccount(() => 40), expired: { since: at(-30000), weeks: [{ account: "m", label: "m@example.com", provider: "claude", reset_at: at(-8000), used_percent: 70, unused_percent: 30, read_at: at(-8030) }] } });
  body.providers[0].places[0].history = [[unix(-9000), 70, 0], [unix(-8030), 70, 0], [unix(-7995), 5, 0], [unix(-6030), 60, 0], [unix(-5995), 1, 0]];
  const p = await loaded(body);
  assert.deepEqual([say(p, unix(-8006)), say(p, unix(-6006))], ["70%", "60%"]);
});

await test("a request that was taken back leaves the page waiting for the next one", async () => {
  const p = await loaded(live, [], undefined, () => new Promise(() => {})), { out } = p;
  await move(p, "back");
  control(p, "back").listeners.click();
  await tick(5);
  assert(p.pastCalls.length === 1 && p.pastCalls[0].signal.aborted);
  assert(out.has("waiting") && out.attrs["aria-busy"] === "true" && !out.find("missing"), "still dimmed, without an error");
  // Nobody waits longer than 30 seconds for one.
  const q = page({ session: { "bestbefore-key": "k1" }, responses: [ok(live)], past: () => new Promise(() => {}), speed: 1000 });
  await tick(5);
  await move(q, "back");
  await tick(60);
  assert.match(seen(q.out), /Couldn't load .* The plugin didn't answer within 30 seconds\. Try again/);
});

await test("clicks that follow each other make one request, 150 ms after the last", async () => {
  const p = await loaded(live, [], undefined, was);
  for (let i = 0; i < 6; i++) { control(p, "back").listeners.click(); await tick(1); }
  assert.equal(p.pastCalls.length, 0);
  await tick(40);
  assert.deepEqual(asks(p), [[midnightAt(-48), midnightAt(-41)]]);
});

await test("24 past answers are kept for the visit, and none after a refused key", async () => {
  const p = await loaded(live, [{ status: 401 }, ok(live)], undefined, was);
  setSpan(p, "day");
  for (let i = 0; i < 26; i++) await move(p, "back");
  for (let i = 0; i < 23; i++) await move(p, "forth");
  assert.equal(p.pastCalls.length, 26, "the last 24 days need no request");
  await move(p, "forth");
  assert.equal(p.pastCalls.length, 27, "the one before them does");
  await again(p.els);
  assert.equal(p.els["#signin"].hidden, false);
  p.els["#key"].value = "k2";
  p.els["#signin"].listeners.submit({ preventDefault() {} });
  await tick();
  await move(p, "back");
  await move(p, "back");
  await move(p, "back");
  assert.deepEqual([p.pastCalls.length, p.pastCalls.at(-1).auth], [30, "Bearer k2"], "another key reads for itself");
});

await test("yesterday gets its date after midnight, which the charts' labels have from the start", async () => {
  const p = await loaded(live, [{ throws: "x" }, { throws: "x" }, { throws: "x" }], undefined, was), label = () => byFk(p.out, "chart:sum").attrs["aria-label"];
  setSpan(p, "day");
  await move(p, "back");
  assert.equal(shownName(p), "Yesterday");
  assert(!/Yesterday/.test(label()) && label().includes(dateAt(days(-1))), label());
  await later(p, 86400);
  assert.match(shownName(p), new RegExp(dateAt(days(-1)) + "$"));
});

await test("moving in time drops the zoom and the pin, and one chart has the button to zoom out", async () => {
  const p = await loaded(live, [], undefined, was), { out } = p, at = x => ({ clientX: x, pointerType: "mouse", button: 0 }), zoomed = () => out.findAll(n => n.has("zoomed")).length;
  const drag = chart => { const l = hitOf(out, chart).listeners; l.pointerdown(at(200)); l.pointermove(at(400)); l.pointerup(at(400)); l.click(at(400)); };
  await move(p, "back");
  hitOf(out, "sum").listeners.pointermove(at(300));
  hitOf(out, "sum").listeners.click(at(300));
  assert.equal(out.find("pinchip").hidden, false);
  drag("short:m");
  assert.equal(zoomed(), 3, "all three charts");
  assert.deepEqual(out.findAll(n => n.has("tc-zoom") && !n.hidden).map(n => n.attrs["data-fk"]), ["zoom:short:m"]);
  // Both would still fit the week that begins a day earlier.
  await move(p, "back", { shiftKey: true });
  assert.deepEqual([zoomed(), out.find("pinchip").hidden], [0, true]);
  drag("sum");
  byFk(out, "zoom:sum").listeners.click();
  assert.equal(zoomed(), 0);
});

await test("a redraw keeps what the viewer looks at in place", async () => {
  const p = await loaded(live, [], undefined, was), { out, win } = p, moved = [], rect = Object.getPrototypeOf(out).getBoundingClientRect, first = out.children[0];
  // The card is 120 px under the control's bottom, and 70 px higher after the redraw.
  Object.getPrototypeOf(out).getBoundingClientRect = function () {
    const base = { "week:m": 220, "short:m": 420, m: 180 }[this.attrs["data-chart"] ?? this.attrs["data-acct"]];
    return this === p.els["#time"] ? { top: 8, bottom: 64 } : { left: 0, right: 800, width: 800, height: 100, top: (base ?? -500) - (out.children[0] === first ? 0 : 70), bottom: 0 };
  };
  win.scrollBy = (x, y) => { moved.push(y); win.scrollY += y; };
  try {
    await move(p, "back");
    assert.deepEqual(moved, [], "nothing moves at the top of the page");
    await move(p, "forth");
    win.scrollY = 900;
    moved.length = 0;
    const now = out.children[0], real = Object.getPrototypeOf(out).getBoundingClientRect;
    Object.getPrototypeOf(out).getBoundingClientRect = function () { const r = real.call(this); return { ...r, top: r.top + (out.children[0] === now ? 70 : 0) }; };
    await move(p, "back");
    assert.deepEqual(moved, [-70]);
  } finally { Object.getPrototypeOf(out).getBoundingClientRect = rect; }
});

await test("a redraw keeps a chart that the control cuts off, and moves nothing while the page's top shows", async () => {
  const p = await loaded(live, [], undefined, was), { out, win } = p, proto = Object.getPrototypeOf(out), rect = proto.getBoundingClientRect, moved = [];
  // Each redraw puts the main chart and its panel 81 px lower, and leaves the rest where it is.
  let before = out.children[0], top = -60;
  proto.getBoundingClientRect = function () {
    if (this === p.els["#time"]) return { top: 8, bottom: 64 };
    const y = this === out ? top - 100 : this.tagName === "section" || this.attrs["data-chart"] === "sum" ? top + (out.children[0] === before ? 0 : 81) : 600;
    return { left: 0, right: 800, width: 800, height: 400, top: y, bottom: y + 400 };
  };
  win.scrollBy = (x, y) => moved.push(y);
  win.scrollY = 240;
  try {
    await move(p, "back");
    assert.deepEqual(moved, [81]);
    [before, top] = [out.children[0], 170];
    await move(p, "back");
    assert.deepEqual(moved, [81]);
  } finally { proto.getBoundingClientRect = rect; }
});

await test("an account that was silent at the end doesn't hold the crosshair back", async () => {
  const p = await loaded(live, [], undefined, (a, b) => {
    const r = history(a, b, { m: () => [30, 5], g: () => [20, 5] }), [m, g] = r.body.accounts;
    m.samples = [[a + 300, 31, 5], [a + 3600, 35, 5], [b - 3600, 40, 5], [b - 300, 44, 5]];
    g.samples = [[a + 3900, 20, 5], [b - 3900, 22, 5]];
    return r;
  });
  await move(p, "back");
  for (const [k, use] of [["Home", "31%"], ["End", "44%"]]) { keyOn(p.out, "sum", k); assert(tipOf(p.out, "sum").includes(use + " Claude m"), tipOf(p.out, "sum")); }
});

await test("when the chart that was dragged is gone, the others have the button to zoom out", async () => {
  const less = JSON.parse(JSON.stringify(ranking)), [x] = less.providers[0].places.splice(0, 1);
  const p = await loaded(ranking, [ok(less)]), { out } = p, at = x => ({ clientX: x, pointerType: "mouse", button: 0 }), l = hitOf(out, "short:" + x.id).listeners;
  const buttons = () => out.findAll(n => n.has("tc-zoom") && !n.hidden).length, zoomed = () => out.findAll(n => n.has("zoomed")).length;
  l.pointerdown(at(200)); l.pointermove(at(400)); l.pointerup(at(400)); l.click(at(400)); l.pointerleave(at(900));
  assert(buttons() === 1 && zoomed() > 1);
  await again(p.els);
  assert(!svgOf(out, "sum") || !byFk(out, "chart:short:" + x.id));
  assert(zoomed() > 0 && buttons() === zoomed(), buttons() + " of " + zoomed());
});

await test("tooltips stay off the time control, give way to the row under them, and show a name only when it's cut off", async () => {
  const weeks = [1, 2].map(n => ({ account: "m", label: "m@example.com", provider: "claude", reset_at: at(-days(8 + n)), used_percent: 60, unused_percent: 40 }));
  const p = await loaded(live, [], undefined, (a, b) => was(a, b, { weeks })), name = control(p, "name"), box = p.els["#hint"];
  // On a phone the control has two lines, and the name is in the second one.
  p.els["#time"].getBoundingClientRect = () => ({ left: 8, right: 382, top: 60, bottom: 150 });
  name.getBoundingClientRect = () => ({ left: 20, right: 200, top: 110, bottom: 140 });
  hintOf(p, name);
  const top = parseFloat(box.style.top);
  assert(top + 40 <= 60 || top >= 150, "it's 40 px high and starts at " + top);
  await move(p, "back");
  const rows = p.out.find("expired"), [first, second] = rows.findAll(n => n.tagName === "time").slice(-2);
  const under_ = hintOf(p, second), over = hintOf(p, first);
  assert.notDeepEqual(over, under_);
  p.doc.elementsFromPoint = () => [box, second];
  box.listeners.pointermove({ clientX: 5, clientY: 5 });
  assert.deepEqual(box.children.map(n => n.textContent), under_);
  const label = rows.findAll(n => n.tagName === "b" && n.attrs["data-hint"] !== undefined)[0];
  assert.deepEqual(hintOf(p, label), []);
  label.scrollWidth = 900;
  assert.deepEqual(hintOf(p, label), ["m@example.com"]);
});

await test("an explanation stays for a moment after the pointer has left it, each time", async () => {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [ok(live)], speed: 2 });
  await tick(5);
  const box = p.els["#out"].find("about"), leave = () => box.listeners.pointerleave({ pointerType: "mouse" });
  leave();
  await tick(120);
  leave();
  await tick(120);
  assert(box.has("linger"), "200 ms from the second time on");
  await tick(150);
  assert(!box.has("linger"));
});

await test("styles that keep the page calm and readable", () => {
  for (const [rule, why] of [
    [/^main\{.*main\.waiting\{[^}]*transition:opacity \.2s \.6s\}/m, "a quick answer doesn't dim the page"],
    [/^\[data-embedded\] \.time\{top:22px\}/m, "in the Management Center the control is on the line of its buttons"],
    [/\.tc-table td:last-child\{white-space:normal\}/, "a table's notes wrap"],
  ]) assert.match(src, rule, why);
});

await test("a week that begins a moment ahead of the plugin's clock draws like any other", async () => {
  const body = JSON.parse(JSON.stringify(ranking)), x = body.providers[0].places[0];
  Object.assign(x, { history: [], week: { ...x.week, used_percent: 0, starts_at: new Date(Date.parse(now) + 5000).toISOString(), resets_at: at(days(7)) } });
  const p = await loaded(body), count = q => q.out.findAll(n => n.has("card")).length;
  assert.equal(count(p), count(await loaded(ranking)));
  assert(svgOf(p.out, "week:" + x.id));
});

await test("an account keeps its color and line when the page opened before the plugin knew it", async () => {
  const colors = p => p.out.findAll(n => n.has("sw-line")).map(n => [n.style["--k"], n.has("alt")]), plain = colors(await loaded(live));
  const early = (a, b) => { const r = was(a, b); r.body.accounts.forEach(x => Object.assign(x, { listed: false, label: x.id, provider: "" })); return r; };
  const p = await loaded(stored({ ...live, fetched_at: undefined, providers: [] }), [ok(live)], undefined, early);
  await move(p, "back");
  assert.match(seen(p.out.find("accounts")), /Waiting for the account list 1 account/);
  assert(!/No longer in the pool/.test(seen(p.out)));
  await again(p.els);
  await move(p, "forth");
  assert.deepEqual(colors(p), plain);
});

await test("a stretch without readings is hatched at now too, and the crosshair stops at the first and last reading", async () => {
  const rows = []; for (let m = -days(7) + 5; m <= 0; m += 30) if (m < -days(3) || m > -days(2)) rows.push([unix(m), 40, 5]);
  const body = stored(measuredAccount(() => 40)); body.providers[0].places[0].history = rows;
  const p = await loaded(body), { out } = p, hatched = name => svgOf(out, name).find("xbands").children.filter(n => /h\)$/.test(n.style.fill || n.attrs.style)).length;
  assert.deepEqual([hatched("sum"), hatched("week:m")], [1, 1]);
  // Its words, where there is room for them, stay clear of the 50% line.
  const [text] = svgOf(out, "week:m").findAll(n => n.has("blank")), fifty = svgOf(out, "week:m").find("grid").children.filter(n => n.has("gl") && !n.has("v")).map(n => +n.attrs.y1);
  assert(text.textContent === "No readings" && fifty.length && fifty.every(y => Math.abs(y - text.attrs.y + 4) > 12));
  const box = byFk(out, "chart:sum");
  box.listeners.keydown(key("Home"));
  assert.match(tipOf(out, "sum"), /40% Claude m/);
  const q = await loaded(live, [], undefined, (a, b) => { const r = was(a, b); r.body.accounts[0].samples = r.body.accounts[0].samples.map(([t, ...v]) => [t + 300, ...v]); return r; });
  await move(q, "back");
  for (const k of ["Home", "End"]) { byFk(q.out, "chart:sum").listeners.keydown(key(k)); assert.match(tipOf(q.out, "sum"), /33% Claude m/, k); }
});

await test("texts for people: a proxy that doesn't answer, an old copy, long names", async () => {
  const p = await loaded(live, [], undefined, () => Promise.reject(Object.assign(new Error("Failed to fetch"), { name: "TypeError" })));
  await move(p, "back");
  assert.match(seen(p.out), /Couldn't load .*\. The proxy didn't answer\. Try again/);
  // A copy from another day isn't about now.
  const local = { "cli-proxy-auth": panelKey }, plate = q => svgOf(q.out, "sum").findAll(n => n.has("pl"))[0].textContent;
  page({ local, responses: [ok(live)] });
  await tick();
  skew += 864e5;
  assert.match(plate(page({ local, responses: [new Promise(() => {})] })), /^As of /);
  const body = JSON.parse(JSON.stringify(live));
  body.providers[0].places[0].label = "a-very-long-shared-mailbox-of-the-whole-platform-team@example.com";
  const names = svgOf((await loaded(body)).out, "sum").findAll(n => n.has("dlab")).map(n => n.textContent);
  assert.deepEqual(names, ["Claude a-very-long\u2026atform-team"]);
});

await test("a window with a clock change names both zones, and Page Down keeps the time of day", async () => {
  const p = await loaded(live, [], undefined, was), input = p.els["#time"].findAll(n => n.tagName === "input")[0];
  input.value = "2026-11-03";
  input.listeners.change();
  await tick(25);
  const [from, to] = asks(p)[0].map(t => zoneAt((t - unix(0)) / 60)), [says] = hintAt(p, "name"), [first] = tableRows(p, "week:m");
  if (from === to) assert(says.endsWith(", " + to) && !says.includes(" " + from + " to ") && !first[0].includes(from));
  else assert(says.endsWith(" " + to) && says.includes(" " + from + " to ") && first[0].endsWith(" " + from));
  const box = byFk(p.out, "chart:week:m"), time = () => tipOf(p.out, "week:m").match(/^\w+, (\w+ \d+), (\d+:\d+ [AP]M)/).slice(1);
  box.listeners.keydown(key("Home"));
  const [day, clock] = time();
  for (let i = 0; i < 5; i++) box.listeners.keydown(key("PageDown"));
  assert.deepEqual([day, time()], ["Oct 28", ["Nov 2", clock]]);
});

await test("a window with a clock change in it has whole days and right ticks", async () => {
  // November 1, 2026, when clocks go back in the United States. Other zones have a plain week.
  const p = await loaded(live, [], undefined, was), { out } = p, input = p.els["#time"].findAll(n => n.tagName === "input")[0], day = (m, d) => new Date(2026, m - 1, d).getTime() / 1000;
  const pick = async v => { input.value = v; input.listeners.change(); await tick(25); };
  await pick("2026-11-03");
  assert.deepEqual([shownName(p), asks(p).at(-1)], ["Oct 28 to Nov 3", [day(10, 28), day(11, 4)]]);
  assert.deepEqual(under(out, "sum"), ["Oct 28", "Thu 29", "Fri 30", "Sat 31", "Nov 1", "Mon 2", "Tue 3"]);
  setSpan(p, "day");
  await pick("2026-11-01");
  assert.deepEqual([shownName(p), asks(p).at(-1)], ["Sun, Nov 1", [day(11, 1), day(11, 2)]]);
  const hours = under(out, "sum");
  assert(hours[0] === "Nov 1" && hours.length >= 5 && hours.slice(1).every(t => /^\d\d:00 [AP]M$/.test(t) && +t.slice(0, 2) % 3 === 0), hours.join());
});

// ---------- times ----------
const everything = { ...withResets, error: "timeout", error_at: at(-12), expired: { since: at(-30000), weeks: [{ account: "a", label: "alex@example.com", provider: "claude", reset_at: at(-6000), used_percent: 68, unused_percent: 32, read_at: at(-6005) }] } };

await test("every time on the page shows its moment in full", async () => {
  for (const body of [everything, { ...everything, stale: true, expired: { since: at(-60), weeks: [] } }]) {
    const p = await loaded(body), times = p.doc.body.findAll(n => n.tagName === "time");
    assert(times.length > 40);
    for (const t of times) {
      const [first, then] = hintOf(p, t), when = new Date(t.attrs.datetime);
      assert(!isNaN(when), t.textContent);
      const seconds = Math.abs(when - Date.parse(now)) < 12e4 ? { second: "2-digit" } : {};
      const year = when.getFullYear() === new Date(now).getFullYear() ? {} : { year: "numeric" };
      assert.equal(first.replace(/^About /, ""), when.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric", ...year }) + ", " + when.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit", ...seconds }) + " " + zoneAt((when - Date.parse(now)) / 6e4), t.textContent);
      assert.match(then, /^[A-Z].*?, (in (\d+d \d+h|\d+h \d+m|\d+m|under 1m)|(\d+d \d+h|\d+h \d+m|\d+m|\d+s) ago)(\.|$)/, t.textContent);
      // In a button the button has the focus, and labels on an axis have none.
      assert.equal(t.tabIndex, t.closest("button") || t.closest(".rs-days") ? -1 : 0, t.textContent);
    }
    assert(!p.doc.body.findAll(n => n.title).length, "nothing is left to the browser's own slow tooltip");
  }
  const p = await loaded(everything), { out } = p, a = out.findAll(n => n.has("card"))[0], b = out.findAll(n => n.has("card"))[1];
  const say = (root, text) => hintOf(p, root.findAll(n => n.tagName === "time" && n.textContent === text)[0]);
  assert.deepEqual(say(out.find("sum"), "22h 15m left"), [inFull(1335), "The weekly limit resets, in 22h 15m"]);
  assert.deepEqual(say(a, timeAt(34)), ["About " + inFull(34), "It reaches the 90% gate at this pace, in 34m"]);
  assert.deepEqual(say(b, "resets in 2h 18m"), [inFull(138), "The 5-hour window resets, in 2h 18m"]);
  assert.match(say(out.find("summary"), "In about 34m · " + inFull(34).slice(0, 4).replace(",", "") + " " + timeAt(34)).join(" | "), /^About .* \| New sessions go to work@example\.com, in 34m\. This account reaches the 90% 5-hour gate\.$/);
  // Reasons and states had only a slow title before.
  assert.deepEqual(hintOf(p, a.find("expiring")), [inFull(1335), "At this pace 32% of the week is still unused when it resets in 22h 15m. Use 1.8%/h to finish it, now 0.4%/h."]);
  assert.deepEqual(hintOf(p, out.find("mini")), ["On track. At this pace it stays under 98% until it resets."]);
  assert(out.findAll(n => n.has("mini")).every(m => m.tabIndex === 0), "the keyboard gets to these too");

  assert.match(hintOf(p, out.find("resets").find("rs-end")).join(" | "), /^\w+, \w+ \d+, .* GMT\S* \| This reset expires, in 2d 0h$/);
});

await test("a redraw after a tooltip inside an explanation leaves the page its tooltip", async () => {
  const p = await loaded(everything), box = p.els["#hint"], over = target => p.doc.listeners.pointerover({ target, pointerType: "mouse" });
  const inside = p.out.findAll(n => n.has("about")).map(a => a.findAll(n => n.attrs["data-hint"] !== undefined)[0]).find(Boolean);
  over(inside);
  assert(!box.hidden && box.closest(".about"), "the tooltip is in the explanation");
  setSpan(p, "day");
  assert(!box.isConnected && box.hidden, "the redraw took it off the page");
  over(p.out.find("card").find("when"));
  assert(!box.hidden && box.isConnected);
});

await test("the tooltip: hover, focus and tap open it; leaving, Escape, scrolling and a tap elsewhere close it", async () => {
  const p = await loaded(everything), { out, doc, win, els } = p, box = els["#hint"];
  const time = out.find("card").find("when"), other = out.findAll(n => n.has("card"))[1].find("when");
  const over = (target, pointerType = "mouse") => doc.listeners.pointerover({ target, pointerType });
  over(time);
  assert(!box.hidden && /^The weekly limit resets, /.test(box.children[1].textContent));
  // Onto the tooltip and back off it.
  over(out);
  over(box);
  await tick(25);
  assert(!box.hidden, "the pointer can move onto the tooltip");
  over(out);
  await tick(25);
  assert(box.hidden);
  over(time);
  doc.listeners.keydown(key("Escape"));
  assert(box.hidden);
  over(time);
  win.listeners.scroll();
  assert(box.hidden);
  // Keyboard focus, and the time in a focused button. Focus after a click shows nothing.
  doc.listeners.keydown(key("Tab"));
  time.focus();
  assert(!box.hidden && time.attrs["aria-describedby"] === "hint", "a screen reader reads it with the time");
  win.listeners.scroll();
  assert(!box.hidden, "Tab scrolls the page to the time");
  const pick = byFk(out, "pick:a");
  pick.focus();
  assert(!("aria-describedby" in time.attrs) && pick.attrs["aria-describedby"] === "hint" && box.children[0].textContent === inFull(1335));
  byFk(out, "table:sum").focus();
  assert(box.hidden);
  doc.listeners.pointerdown({ target: pick, pointerType: "mouse" });
  pick.focus();
  assert(box.hidden);
  // Touch: a tap opens it, another closes it, and so does a tap elsewhere. A swipe does neither.
  const tap = target => { over(target, "touch"); doc.listeners.pointerdown({ target, pointerType: "touch" }); doc.listeners.pointerup({ target, pointerType: "touch" }); };
  over(time, "touch");
  assert(box.hidden);
  tap(time);
  assert(!box.hidden);
  tap(time);
  assert(box.hidden);
  tap(time);
  tap(other);
  assert(!box.hidden && box.children[0].textContent === inFull(6930));
  tap(out);
  assert(box.hidden);
  // It stays inside the window and goes below a time at the top.
  const at = (left, right, top, bottom) => { time.getBoundingClientRect = () => ({ left, right, top, bottom }); doc.listeners.keydown(key("Escape")); over(time); return [box.style.left, box.style.top]; };
  assert.deepEqual([at(0, 40, 300, 320), at(780, 800, 300, 320), at(300, 400, 20, 40)], [["8px", "253px"], ["672px", "253px"], ["290px", "47px"]]);
});

await test("countdowns go on between reads, by the plugin's clock", async () => {
  // The browser's clock is years or days off the plugin's here, which the page doesn't show.
  const p = await loaded(ranking, [{ throws: "Failed to fetch" }, { throws: "Failed to fetch" }]), { out } = p;
  const b = out.findAll(n => n.has("card"))[1], short = () => seen(b).match(/12% used · (.*?) Table/);
  assert.equal(short()[1], "resets in 2h 18m");
  hintOf(p, b.findAll(n => n.textContent === "resets in 2h 18m").at(-1));
  await later(p, 570);
  assert.equal(short()[1], "resets in 2h 9m", "without a request");
  assert.equal(p.calls.length, 1);
  assert.equal(p.els["#hint"].children[1].textContent, "The 5-hour window resets, in 2h 9m", "an open tooltip goes on too");
  p.doc.listeners.keydown(key("Escape"));
  assert.match(seen(out.find("choices")), /Recent choices 11m ago/);
  assert.match(seen(out.find("summary")), /In about 25m/);
  assert.match(seen(out.find("sum-item")), /22h 6m left/);
  // While reads fail, a moment can pass.
  await later(p, 3 * 3600);
  await tick(15);
  assert.match(seen(out.findAll(n => n.has("card"))[1]), /12% used · reset 52m ago Table/);
  assert.match(seen(out.find("summary")), /Due 2h 36m ago · /);
});

await test("a read comes just after the next moment the page knows about", async () => {
  const one = week => ({ ...ranking, providers: [{ ...ranking.providers[0], projected_switch: undefined, not_offered: [], places: [{ id: "a", label: "a", group: "ready", week, five_hour: win(20, 100) }] }] });
  const p = await loaded(one(win(40, 4, 60)), [ok(one(win(40, .5, 60))), ok(one(win(0, 3000, 60))), ok()]);
  assert.equal(header(p), "Next refresh in 4:02 | Wait 60s, locked", "the week resets in 4 minutes");
  await later(p, 241);
  assert.equal(p.calls.length, 1);
  await later(p, 1);
  assert.deepEqual([p.calls.length, header(p)], [2, "Next refresh in 1:00 | Wait 60s, locked"], "once a minute at most");
  await later(p, 60);
  assert.deepEqual([p.calls.length, header(p)], [3, "Next refresh in 10:00 | Wait 60s, locked"]);
  // A gate, a switch and the next check of a failed account count too, and a past one doesn't.
  const due = async body => header(await loaded(body)).slice(16, 20);
  const x = win(40, 3000, 8);
  assert.equal(await due(one({ ...x, gate_at: at(7) })), "7:02");
  assert.equal(await due({ ...one(x), providers: [{ ...one(x).providers[0], projected_switch: { at: at(5), to: "a", account: "a", window: "5-hour" } }] }), "5:02");
  assert.equal(await due({ ...one(x), providers: [{ ...one(x).providers[0], not_offered: [{ id: "c", label: "c", why: "Cooling down", usage_error: "x", retry_at: at(3) }] }] }), "3:02");
  assert.equal(await due(one({ ...x, gate_at: at(-3) })), "10:0");
});

await test("the header counts down to a read every 10 minutes", async () => {
  let answer;
  const p = await loaded(ranking, [new Promise(r => { answer = r; })]);
  assert.deepEqual([header(p), ring(p), updated(p)], ["Next refresh in 10:00 | Wait 60s, locked", "100 100", "Updated 0s ago"]);
  await later(p, 1);
  assert.equal(header(p), "Next refresh in 9:59 | Wait 59s, locked");
  await later(p, 138);
  assert.deepEqual([header(p), ring(p), updated(p)], ["Next refresh in 7:41 | Refresh", "77 100", "Updated 2m ago"]);
  await later(p, 460);
  assert.deepEqual([header(p), ring(p)], ["Next refresh in 0:01 | Refresh", "0 100"]);
  assert.deepEqual(asked(p), [READ], "no read before 10 minutes");
  await later(p, 1);
  assert.deepEqual(asked(p), [READ, READ], "the page's own read never asks for provider checks");
  assert.deepEqual([header(p), ring(p)], ["Refreshing... | Refresh, locked", "0 100"]);
  await later(p, 5);
  assert.equal(p.calls.length, 2, "one read at a time");
  // The 10 minutes start with the answer, and the lock with the question.
  answer(ok());
  await tick();
  assert.equal(header(p), "Next refresh in 10:00 | Wait 55s, locked");
  // The fake page doesn't read the HTML, so check that it has the markup the three pages share.
  assert(src.includes('<span id="updated"></span><span id="next" role="timer" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words">Next refresh in </span><span id="left"></span></span></span><button id="refresh" type="button" hidden>'));
  assert(src.includes("#next[hidden]{display:none}"), "its display rule would beat the hidden attribute");
});

await test("Refresh checks quota with the providers, once a minute at most", async () => {
  const p = await loaded(ranking, [ok(), ok()]);
  await later(p, 59);
  assert.equal(header(p), "Next refresh in 9:01 | Wait 1s, locked");
  await click(p);
  assert.equal(p.calls.length, 1, "a click during the lock doesn't read");
  await later(p, 1);
  assert.equal(header(p), "Next refresh in 9:00 | Refresh");
  await click(p);
  assert.deepEqual(asked(p), [READ, CHECK]);
  assert.equal(p.calls[1].auth, "Bearer k1");
  assert.equal(header(p), "Next refresh in 10:00 | Wait 60s, locked", "a click starts the 10 minutes over");
  await later(p, 599);
  assert.equal(p.calls.length, 2);
  await later(p, 1);
  assert.deepEqual(asked(p), [READ, CHECK, READ]);
});

await test("while checks run, the page reads every 2 seconds and draws each answer", async () => {
  let answer;
  const p = await loaded(using(40), [checking(3, using(41)), checking(2, using(42)), new Promise(r => { answer = r; }), ok(using(44)), ok()]);
  await later(p, 60);
  await click(p);
  assert.deepEqual([header(p), ring(p), used(p)], ["Checking 3 accounts... | Refresh, locked", "0 100", 41]);
  await later(p, 1);
  assert.equal(p.calls.length, 2, "not after 1 second");
  await later(p, 1);
  assert.deepEqual([header(p), used(p)], ["Checking 2 accounts... | Refresh, locked", 42]);
  await click(p);
  // A slow answer holds up the next read, and the header doesn't change to "Refreshing...".
  await pass(p, 5);
  assert.deepEqual([header(p), p.calls.length], ["Checking 2 accounts... | Refresh, locked", 4]);
  answer(checking(1, using(43)));
  await tick();
  assert.deepEqual([header(p), used(p)], ["Checking 1 account... | Refresh, locked", 43]);
  await later(p, 1);
  assert.deepEqual([header(p), used(p)], ["Next refresh in 10:00 | Wait 60s, locked", 44]);
  assert.deepEqual(asked(p), [READ, CHECK, READ, READ, READ], "one click asks for checks once");
  assert.equal(p.fairCalls.length, 2, "Fair Share is read with the first answer, not with each");
  await later(p, 599);
  assert.equal(p.calls.length, 5);
  await later(p, 1);
  assert.equal(p.calls.length, 6);
});

await test("checks that don't finish are followed for a minute", async () => {
  const p = await loaded(ranking, Array.from({ length: 40 }, () => checking(2)));
  await later(p, 60);
  await click(p);
  await pass(p, 59);
  assert.deepEqual([header(p), p.calls.length], ["Checking 2 accounts... | Refresh, locked", 31]);
  await pass(p, 11);
  assert.deepEqual([header(p), p.calls.length], ["Next refresh in 9:50 | Wait 50s, locked", 32]);
  await later(p, 50);
  assert.equal(header(p), "Next refresh in 9:00 | Refresh");
  // Another tab's click can have checks running at the page's own read. It follows them too.
  await later(p, 540);
  assert.deepEqual([header(p), asked(p).filter(a => a === CHECK).length], ["Checking 2 accounts... | Refresh, locked", 1]);
  await pass(p, 2);
  assert.equal(p.calls.length, 34);
});

await test("a failed read is tried again after a minute", async () => {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [{ throws: "Failed to fetch" }, { status: 502 }, ok(using(40)), { status: 503 }, ok(using(50)), checking(2, using(51)), { status: 500 }, ok(using(52))] });
  await tick();
  assert.equal(header(p), "no timer | no button", "nothing to count down to beside an error alone");
  assert.equal(said(p), "Couldn't load the account order: Failed to fetch. The page tries again in a minute.");
  await later(p, 59);
  assert.equal(p.calls.length, 1);
  await later(p, 1);
  assert.match(said(p), /HTTP 502/);
  await later(p, 60);
  assert.deepEqual([header(p), said(p), used(p)], ["Next refresh in 10:00 | Wait 60s, locked", "", 40]);
  // With an answer on screen, the page keeps it, and "Now" becomes the time it's from.
  const texts = () => p.out.findAll(n => n.tagName === "text").map(n => n.textContent), before = texts();
  assert.equal(before.filter(t => t === "Now").length, 3, "the weekly chart and both of the account's charts");
  await later(p, 600);
  assert.deepEqual([header(p), ring(p), updated(p), used(p)], ["Next refresh in 1:00 | Wait 60s, locked", "10 100", "Updated 10m ago", 40]);
  assert.equal(said(p), "Couldn't refresh the account order: HTTP 503. This is the last update.");
  assert.deepEqual(texts().filter(t => /^(Now|As of .*)$/.test(t)), Array(3).fill("As of " + timeAt(0)));
  await later(p, 59);
  assert.equal(p.calls.length, 4);
  await later(p, 1);
  assert.deepEqual([header(p), said(p), used(p)], ["Next refresh in 10:00 | Wait 60s, locked", "", 50]);
  assert.equal(texts().filter(t => t === "Now").length, 3);
  // A failure in the middle of the checks ends the reads every 2 seconds.
  await later(p, 60);
  await click(p);
  await pass(p, 2);
  assert.deepEqual([header(p), used(p)], ["Next refresh in 1:00 | Wait 60s, locked", 51]);
  await pass(p, 59);
  assert.equal(p.calls.length, 7);
  await later(p, 1);
  assert.deepEqual([asked(p).at(-1), header(p), used(p)], [READ, "Next refresh in 10:00 | Wait 60s, locked", 52]);
});

await test("a page opened right after the plugin starts fills in by itself", async () => {
  // The plugin has no account list yet. That's no answer to keep for 10 minutes.
  const waiting = { ...ranking, fetched_at: null, error: "connection refused", providers: [], decisions: [] };
  const local = { "cli-proxy-auth": panelKey }, p = page({ local, responses: [ok(waiting), checking(2, using(40)), checking(1, using(41)), ok(using(42))] });
  await tick();
  assert.deepEqual([header(p), updated(p)], ["Next refresh in 1:00 | Wait 60s, locked", "No update yet"]);
  const back = page({ local: { ...local }, responses: [ok(using(40))] });
  assert.equal(header(back), "Refreshing... | Refresh, locked", "coming back reads again");
  await later(p, 59);
  assert.equal(p.calls.length, 1);
  // Then it checks each account once, and the page follows without a click.
  await later(p, 1);
  assert.deepEqual([header(p), used(p)], ["Checking 2 accounts... | Refresh, locked", 40]);
  await pass(p, 2);
  assert.deepEqual([header(p), used(p)], ["Checking 1 account... | Refresh, locked", 41]);
  await pass(p, 2);
  assert.deepEqual([header(p), used(p), asked(p)], ["Next refresh in 10:00 | Wait 60s, locked", 42, [READ, READ, READ, READ]]);
  // Later it may lose the account list. The old numbers stay, and a read is due in a minute.
  const q = await loaded(using(40), [ok({ ...using(40), error: "HTTP 500" }), ok(using(41))]);
  await later(q, 600);
  assert.deepEqual([header(q), used(q)], ["Next refresh in 1:00 | Wait 60s, locked", 40]);
  await later(q, 60);
  assert.deepEqual([header(q), used(q)], ["Next refresh in 10:00 | Wait 60s, locked", 41]);
});

await test("setting the computer's clock back doesn't lock the page", async () => {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [ok(using(40)), ok(using(41))] });
  await tick();
  await later(p, 120);
  assert.equal(header(p), "Next refresh in 8:00 | Refresh");
  await later(p, -3600);
  assert.deepEqual([header(p), used(p)], ["Next refresh in 10:00 | Wait 60s, locked", 41]);
});

await test("a hidden tab doesn't read until it's shown", async () => {
  const p = page({ session: { "bestbefore-key": "k1" }, responses: [ok(), ok(), checking(2), ok()], hidden: true });
  await tick();
  await later(p, 5);
  assert.equal(p.calls.length, 0, "a tab opened in the background waits too");
  await showTab(p, true);
  assert.equal(p.calls.length, 1);
  await showTab(p, false);
  await later(p, 599);
  await showTab(p, true);
  assert.equal(p.calls.length, 1, "showing the tab isn't a reason to read");
  await showTab(p, false);
  await later(p, 900);
  assert.deepEqual([p.calls.length, header(p), updated(p)], [1, "Refresh due | Refresh", "Updated 25m ago"]);
  await showTab(p, true);
  assert.deepEqual([asked(p), header(p)], [[READ, READ], "Next refresh in 10:00 | Wait 60s, locked"]);
  // The same goes for following checks.
  await later(p, 60);
  await click(p);
  await showTab(p, false);
  await pass(p, 90);
  assert.equal(p.calls.length, 3);
  await showTab(p, true);
  assert.deepEqual([asked(p).at(-1), header(p)], [READ, "Next refresh in 10:00 | Wait 60s, locked"]);
});

await test("coming back within 10 minutes: the same page, no request, and the countdown goes on", async () => {
  const local = { "cli-proxy-auth": panelKey }, first = page({ local, responses: [ok({ ...money(), decisions: ranking.decisions })], fair: goodFair });
  await tick();
  assert(drawn(first.out).includes("30% will expire, about $60"));
  // The page left open has the same times on it 20 seconds later.
  await later(first, 20);
  const before = drawn(first.out);
  const soon = page({ local });
  assert.equal(drawn(soon.out), before, "drawn at once, dollars too");
  assert.deepEqual([header(soon), ring(soon), updated(soon), said(soon)], ["Next refresh in 9:40 | Wait 40s, locked", "97 100", "Updated 20s ago", ""]);
  assert(soon.els["#signin"].hidden);
  await tick();
  await click(soon);
  assert.deepEqual([soon.calls, soon.fairCalls], [[], []], "the lock goes on too");
  // The countdown is still the first read's, however often the page is opened.
  skew += 119e3;
  const back = page({ local, responses: [ok()] });
  assert.deepEqual([header(back), updated(back)], ["Next refresh in 7:41 | Refresh", "Updated 2m ago"]);
  await later(back, 460);
  assert.deepEqual([back.calls, back.fairCalls], [[], []]);
  await later(back, 1);
  assert.deepEqual([asked(back), header(back)], [[READ], "Next refresh in 10:00 | Wait 60s, locked"]);
});

await test("coming back after 10 minutes: the old answer first, then one read", async () => {
  const local = { "cli-proxy-auth": panelKey };
  page({ local, responses: [ok(using(40))] });
  await tick();
  skew += 600e3;
  const p = page({ local, responses: [ok(using(50))] });
  assert.deepEqual([used(p), header(p), updated(p), said(p)], [40, "Refreshing... | Refresh, locked", "Updated 10m ago", ""]);
  await tick();
  assert.deepEqual([asked(p), used(p), header(p), updated(p)], [[READ], 50, "Next refresh in 10:00 | Wait 60s, locked", "Updated 0s ago"]);
  // A failed read leaves the old answer, with its age, and keeps the copy.
  for (let i = 1; i <= 2; i++) {
    skew += 864e5;
    const q = page({ local, responses: [{ status: 502 }] });
    await tick();
    assert.deepEqual([used(q), header(q), updated(q)], [50, "Next refresh in 1:00 | Wait 60s, locked", "Updated " + i + "d 0h ago"]);
    assert.match(said(q), /HTTP 502\. This is the last update\.$/);
  }
});

await test("leaving before Fair Share answers: only Fair Share is asked on the way back", async () => {
  const local = { "cli-proxy-auth": panelKey }, label = p => p.out.find("sum-item").find("pill").textContent;
  page({ local, responses: [ok(money())], fair: new Promise(() => {}) });
  await tick();
  const back = page({ local, fair: goodFair });
  assert.equal(label(back), "30% will expire");
  await tick();
  assert.deepEqual([back.calls.length, back.fairCalls.length, label(back)], [0, 1, "30% will expire, about $60"]);
  const again = page({ local });
  await tick();
  assert.deepEqual([again.calls.length, again.fairCalls.length, label(again)], [0, 0, "30% will expire, about $60"]);
  // An answer that Fair Share isn't there is an answer too.
  const without = { "cli-proxy-auth": panelKey };
  page({ local: without, responses: [ok(money())] });
  await tick();
  const plain = page({ local: without });
  await tick();
  assert.deepEqual([plain.calls.length, plain.fairCalls.length, label(plain)], [0, 0, "30% will expire"]);
});

await test("leaving while checks run: one read on the way back, which goes on following them", async () => {
  const local = { "cli-proxy-auth": panelKey }, first = page({ local, responses: [ok(using(40)), checking(3, using(41)), checking(2, using(42))] });
  await tick();
  await later(first, 60);
  await click(first);
  await pass(first, 2);
  skew += 4e3;
  const p = page({ local, responses: [checking(1, using(43)), ok(using(44))] });
  assert.deepEqual([used(p), header(p)], [42, "Refreshing... | Refresh, locked"]);
  await tick();
  assert.deepEqual([used(p), header(p)], [43, "Checking 1 account... | Refresh, locked"]);
  await pass(p, 2);
  assert.deepEqual([used(p), header(p), asked(p)], [44, "Next refresh in 10:00 | Wait 60s, locked", [READ, READ]]);
  // The checks are over, so this copy is fresh.
  const q = page({ local });
  await tick();
  assert.deepEqual([used(q), q.calls.length], [44, 0]);
});

await test("the copy is kept where its key is, and has no key in it", async () => {
  const secret = { ...goodFair, body: { ...goodFair.body, config: { users: [{ name: "x", key: "sk-secret" }] } } };
  // A typed key ends with the tab, and so does its copy.
  const session = {}, local = {}, p = page({ session, local, responses: [ok(money())], fair: secret });
  await signIn(p, "typed-key");
  assert.deepEqual([Object.keys(session).sort(), Object.keys(local)], [["bestbefore-key", COPY], []]);
  const copy = JSON.parse(session[COPY]);
  assert.deepEqual([copy.version, copy.at, copy.data, copy.spend], ["dev", Date.now(), JSON.parse(JSON.stringify(money())), goodFair.body.accounts]);
  assert(!/typed-key|sk-secret/.test(session[COPY]));
  const back = page({ session, local });
  await tick();
  assert.deepEqual([back.calls.length, back.fairCalls.length], [0, 0]);
  // The Management Center's key is in localStorage.
  const panel = { session: {}, local: { "cli-proxy-auth": panelKey } };
  page({ ...panel, responses: [ok(using(40))], fair: secret });
  await tick();
  assert.deepEqual([Object.keys(panel.session), Object.keys(panel.local).sort()], [[], [COPY, "cli-proxy-auth"]]);
  assert(!/panel-key|sk-secret/.test(panel.local[COPY]));
  // Neither key draws the other's copy.
  const typed = page({ session: { "bestbefore-key": "typed-key" }, local: panel.local, responses: [ok(using(70))] });
  assert(!typed.out.children.length);
  await tick();
  assert.deepEqual([typed.calls[0].auth, used(typed), JSON.parse(panel.local[COPY]).data.providers[0].places[0].week.used_percent], ["Bearer typed-key", 70, 40]);
  const other = page({ session: { [COPY]: session[COPY] }, local: { "cli-proxy-auth": panelKey }, responses: [ok(using(70))] });
  assert(!other.out.children.length);
  await tick();
  assert.deepEqual([other.calls[0].auth, used(other)], ["Bearer panel-key", 70]);
});

await test("a refused key, or none, removes the copy", async () => {
  const gone = p => {
    assert.deepEqual([header(p), updated(p), p.out.children.length, p.els["#signin"].hidden], ["no timer | no button", "", 0, false]);
  };
  for (const status of [401, 403]) for (const where of ["session", "local"]) for (const how of ["on opening", "on Refresh"]) {
    const kept = { session: where === "session" ? { "bestbefore-key": "k1" } : {}, local: where === "local" ? { "cli-proxy-auth": panelKey } : {} };
    const first = page({ ...kept, responses: [ok(), { status }] });
    await tick();
    assert(COPY in kept[where]);
    let p = first;
    if (how === "on Refresh") { await later(p, 60); await click(p); }
    else { skew += 600e3; p = page({ ...kept, responses: [{ status }] }); await tick(); }
    gone(p);
    assert.equal(said(p), "That management key was refused.");
    assert(!(COPY in kept.session) && !(COPY in kept.local) && !("bestbefore-key" in kept.session), status + " " + where + " " + how);
    const n = p.calls.length;
    await later(p, 700);
    assert.equal(p.calls.length, n, "a refused key isn't sent again");
    gone(p);
  }
  // Refused in the middle of checks, with an answer waiting for the viewer to leave a chart.
  const q = page({ local: { "cli-proxy-auth": panelKey }, responses: [ok(money()), checking(3, money()), { status: 401 }, ok(money())], fair: [goodFair, goodFair, new Promise(() => {})] });
  await later(q, 60);
  byFk(q.out, "chart:sum").focus();
  await click(q);
  await pass(q, 10);
  gone(q);
  assert.equal(q.calls.length, 3);
  await signIn(q, "k2");
  assert.deepEqual([header(q), q.out.find("sum-item").find("pill").textContent], ["Next refresh in 10:00 | Wait 60s, locked", "30% will expire"], "a new key starts from nothing");
  // Signed out of the Management Center, or a tab that never had a key.
  const copy = JSON.stringify({ version: "dev", at: Date.now(), data: ranking, spend: null }), left = { session: { [COPY]: copy }, local: { [COPY]: copy } };
  const p = page(left);
  await later(p, 700);
  gone(p);
  assert.deepEqual([p.calls.length, left], [0, { session: {}, local: {} }]);
});

await test("a copy the page can't use is ignored", async () => {
  const good = { version: "dev", at: Date.now() - 60e3, data: money(), spend: null };
  const open = copy => page({ local: { "cli-proxy-auth": panelKey, [COPY]: typeof copy === "string" ? copy : JSON.stringify(copy) }, responses: [ok()] });
  assert(open(good).out.children.length, "this one is fine");
  const plain = drawn((await loaded(ranking)).out);
  const bad = {
    "no JSON": "{", "nothing": "null", "a number": "7", "a list": "[]", "another version": { ...good, version: "0.11.0" }, "no version": { ...good, version: undefined },
    "the future": { ...good, at: Date.now() + 1 }, "no time": { ...good, at: undefined }, "a word for a time": { ...good, at: "soon" }, "a zero time": { ...good, at: 0 },
    "no data": { ...good, data: undefined }, "empty data": { ...good, data: {} }, "half the data": { ...good, data: { ...money(), providers: [{ quota_supported: true }] } }, "data that fails halfway down the page": { ...good, data: { ...money(), decisions: null } },
    "broken dollars": { ...good, spend: { complete_since_ms: 1, hours_from_ms: 1 } },
  };
  for (const [name, copy] of Object.entries(bad)) {
    const p = open(copy);
    assert.deepEqual([p.out.children.length, header(p), updated(p), said(p)], [0, "no timer | no button", "", "Loading the account order..."], name);
    await tick();
    assert.deepEqual([asked(p), header(p), said(p)], [[READ], "Next refresh in 10:00 | Wait 60s, locked", ""], name);
    assert.equal(drawn(p.out), plain, name);
  }
});

await test("storage that fails or is full: the page works without a copy", async () => {
  const denied = new Proxy({}, { get() { throw new Error("denied"); } });
  const p = page({ stores: { session: denied, local: denied }, responses: [ok(money()), ok(money()), { status: 401 }], fair: goodFair });
  assert(!p.els["#signin"].hidden);
  await signIn(p, "typed-key");
  assert.match(p.out.textContent, /30% will expire, about \$60/);
  assert.deepEqual([header(p), said(p)], ["Next refresh in 10:00 | Wait 60s, locked", ""]);
  await later(p, 600);
  assert.deepEqual([asked(p), header(p), said(p)], [[READ, READ], "Next refresh in 10:00 | Wait 60s, locked", ""]);
  await later(p, 60);
  await click(p);
  assert.deepEqual([said(p), p.els["#signin"].hidden], ["That management key was refused.", false]);
  // Once storage is full, an older copy would bring old numbers back.
  const local = { "cli-proxy-auth": panelKey };
  page({ local, responses: [ok(using(40))] });
  await tick();
  assert(COPY in local);
  const full = { getItem: k => local[k] ?? null, setItem() { throw new Error("full"); }, removeItem: k => { delete local[k]; } };
  const q = page({ stores: { local: full }, responses: [ok(using(50))] });
  await later(q, 60);
  await click(q);
  assert.deepEqual([used(q), said(q), COPY in local], [50, "", false]);
});

await test("reads every 2 seconds keep the pin, zoom, picked account, tables and focus", async () => {
  const p = await loaded(ranking, [checking(3), checking(2), checking(1), ok(), ok()]), { out, doc } = p;
  const box = name => byFk(out, "chart:" + name), hit = () => { const svg = box("sum").children[0]; return svg.children[svg.children.length - 1]; };
  byFk(out, "pick:d").listeners.click();
  hit().listeners.pointermove({ clientX: 200, pointerType: "mouse" });
  hit().listeners.click();
  box("week:a").listeners.keydown(key("+"));
  byFk(out, "table:week:b").listeners.click();
  const table = () => box("week:b").parent.find("tc-tablewrap");
  table().scrollTop = 120;
  const other = out.find("other");
  other.open = true;
  other.listeners.toggle();
  byFk(out, "table:sum").focus();
  const pinned = out.find("pinchip").textContent;
  let sum = out.find("sum");
  const check = () => {
    assert(byFk(out, "pick:d").attrs["aria-pressed"] === "true" && box("sum").parent.has("focus"), "the picked account");
    assert(!out.find("pinchip").hidden && out.find("pinchip").textContent === pinned, "the pin");
    assert(box("week:a").parent.has("zoomed") && !box("week:b").parent.has("zoomed"), "the zoom");
    assert(box("week:b").parent.has("as-table") && table().scrollTop === 120, "the table, where it was scrolled to");
    assert(out.find("other").open, "the open list");
    assert(doc.activeElement === byFk(out, "table:sum") && doc.activeElement.isConnected, "focus");
  };
  check();
  await later(p, 60);
  await click(p);
  for (const left of ["Checking 3 accounts...", "Checking 2 accounts...", "Checking 1 account...", "Next refresh in 10:00"]) {
    assert(header(p).startsWith(left) && out.find("sum") !== sum, "redrawn");
    sum = out.find("sum");
    check();
    if (left !== "Next refresh in 10:00") await pass(p, 2);
  }
  // A card the viewer jumped to keeps the focus as well.
  byFk(out, "card:d").listeners.click();
  const card = () => out.findAll(n => n.attrs["data-acct"] === "d")[0], old = card();
  assert.equal(doc.activeElement, old);
  await later(p, 600);
  assert(card() !== old && doc.activeElement === card());
});

await test("a redraw waits while an explanation is open or a chart is in use, for two minutes at most", async () => {
  const p = await loaded(using(40), [checking(2, using(41)), checking(1, using(42)), ok(using(43)), ok(using(44)), ok(using(45))]), { out, doc } = p;
  const eye = () => byFk(out, "about:weekly use");
  eye().listeners.click();
  await later(p, 60);
  await click(p);
  await pass(p, 2);
  assert(eye().parent.has("open"), "reading an explanation isn't cut short");
  assert.deepEqual([used(p), header(p)], [40, "Checking 1 account... | Refresh, locked"], "the header goes on");
  doc.listeners.keydown({ key: "Escape" });
  await later(p, 1);
  assert.equal(used(p), 42, "the newest answer is drawn once it's closed");
  await later(p, 1);
  assert.equal(used(p), 43);
  // With the keyboard on a chart, an answer waits two minutes, not until the next read.
  byFk(out, "chart:week:a").focus();
  await later(p, 600);
  assert.equal(used(p), 43);
  await later(p, 119);
  assert.equal(used(p), 43);
  await later(p, 1);
  assert.equal(used(p), 44);
  assert.equal(p.calls.length, 5);
});

// ---------- the rates on the cards ----------
// What the rates route says seconds after the page opened: the use and pace of one account.
const rated = (seconds, used, pace, id = "a") => {
  const mins = 1335, week = { ...win(used, mins, 32), pace_per_hour: pace, projected_unused_percent: Math.round(Math.max(0, 100 - used - pace * mins / 60)) };
  return { status: 200, body: { now: new Date(Date.parse(now) + seconds * 1e3).toISOString(), accounts: { [id]: { week, five_hour: win(20, 100) } } } };
};
const rateOf = p => p.out.findAll(n => n.has("sum-item")).find(i => i.attrs["data-k"] === "a").find("need").textContent;
const opened = (rates, more = {}) => { const p = page({ session: { "bestbefore-key": "k1" }, responses: [ok()], rates, ...more }); return tick().then(() => p); };

await test("the cards get new rates every 10 seconds, in place, without a provider check or a full read", async () => {
  const answers = [rated(10, 59, .4), rated(20, 60, 1.26), rated(30, 60, 1.26)];
  const p = await opened(() => answers.shift()), { out } = p;
  const cards = () => out.findAll(n => n.has("sum-item")), card = () => cards().find(i => i.attrs["data-k"] === "a"), age = () => out.find("rates-age").textContent;
  const sum = out.find("sum"), before = cards(), other = drawn(cards().find(i => i.attrs["data-k"] === "d")), title = card().find("t");
  assert.equal(rateOf(p), "Use 1.8%/h to finish it, now 0.4%/h");
  assert.equal(age(), "Rates updated 0s ago");
  await pass(p, 9);
  assert.deepEqual([p.rateCalls, age()], [[], "Rates updated 9s ago"]);
  // The pointer rests on the cards, which holds a redraw of the page back but not the rates.
  p.doc.querySelector = s => s.includes(".sum-legend:hover") ? card() : p.els[s] || p.doc.body.querySelector(s);
  await pass(p, 1);
  assert.deepEqual([p.rateCalls, age(), rateOf(p)], [[10], "Rates updated 0s ago", "Use 1.8%/h to finish it, now 0.4%/h"]);
  const need = card().find("need");
  await pass(p, 10);
  assert.deepEqual([p.rateCalls, rateOf(p)], [[10, 20], "Use 1.7%/h to finish it, now 1.3%/h"]);
  assert.match(seen(card()), /12% will expire.*60% used/, "the label and the use go with the rate");
  assert(card().find("need") !== need && card().find("t") === title);
  const same = card().find("need");
  await pass(p, 10);
  assert(card().find("need") === same, "a card that says the same isn't written again");
  assert(out.find("sum") === sum && cards().every((c, i) => c === before[i]), "nothing else is drawn again");
  assert.equal(drawn(cards().find(i => i.attrs["data-k"] === "d")).replace(/\d+[a-z]+ (\d+[a-z]+ )?left/g, ""), other.replace(/\d+[a-z]+ (\d+[a-z]+ )?left/g, ""), "an account without new rates keeps its card");
  assert(card().findAll(n => n.tagName === "time").every(t => t.tabIndex === -1), "the button keeps the focus for the time in it");
  // No provider is asked: the only other request is the first read, and its countdown goes on.
  assert.deepEqual([asked(p), header(p), updated(p)], [[READ], "Next refresh in 9:30 | Wait 30s, locked", "Updated 30s ago"]);
  assert(!/api\.anthropic\.com|chatgpt\.com|api\.openai\.com/.test(js), "the page itself knows no provider's address");
});

await test("a redraw between full reads keeps the newest rates, and a full read replaces them", async () => {
  const p = await opened(() => rated(10, 60, 1.26), { responses: [ok(), ok(), new Promise(() => {})] });
  await later(p, 10);
  assert.equal(rateOf(p), "Use 1.7%/h to finish it, now 1.3%/h");
  // Back from the past, the page draws everything from what it has.
  byFk(p.els["#time"], "span:week")?.listeners.click();
  await tick(20);
  assert.equal(rateOf(p), "Use 1.7%/h to finish it, now 1.3%/h");
  assert.match(p.out.findAll(n => n.has("card"))[0].textContent, /60% used/, "the account's own card agrees");
  await later(p, 50);
  await click(p);
  assert.deepEqual([asked(p), rateOf(p)], [[READ, CHECK], "Use 1.8%/h to finish it, now 0.4%/h"]);
});

await test("rates are read only while the page is visible, shows now and isn't reading anyway", async () => {
  const p = await opened(() => rated(10, 60, 1.26), { responses: [ok(), checking(2), checking(1), ok(), ok()] });
  await showTab(p, false);
  await pass(p, 60);
  assert.deepEqual(p.rateCalls, [], "a hidden tab asks for nothing");
  await showTab(p, true);
  assert.deepEqual(p.rateCalls, [60], "and catches up as soon as it's shown");
  // While it follows provider checks, it reads everything every 2 seconds.
  await click(p);
  await pass(p, 2);
  assert.deepEqual([p.rateCalls, p.calls.length], [[60], 3]);
  await pass(p, 2);
  await pass(p, 9);
  assert.deepEqual([p.rateCalls, p.calls.length], [[60], 4]);
  await pass(p, 1);
  assert.deepEqual(p.rateCalls, [60, 74]);
  // One at a time, however slow, and a late one doesn't undo a newer full read.
  let answer;
  const slow = await opened(() => new Promise(r => { answer = r; }), { responses: [ok(), ok()] });
  await pass(slow, 45);
  assert.deepEqual(slow.rateCalls, [10]);
  await pass(slow, 15);
  await click(slow);
  answer(rated(10, 90, 9));
  await tick();
  assert.equal(rateOf(slow), "Use 1.8%/h to finish it, now 0.4%/h");
});

await test("rates that can't be read: the old ones stay with their age, and a refused key isn't sent again", async () => {
  const answers = [rated(10, 60, 1.26), { throws: "Failed to fetch" }, { status: 502 }, { status: 200, body: {} }, rated(50, 61, 1.5)];
  const p = await opened(() => answers.shift());
  await pass(p, 40);
  assert.deepEqual([p.rateCalls, rateOf(p), said(p)], [[10, 20, 30, 40], "Use 1.7%/h to finish it, now 1.3%/h", ""]);
  assert.equal(p.out.find("rates-age").textContent, "Rates updated 30s ago");
  await pass(p, 10);
  assert.deepEqual([rateOf(p), p.out.find("rates-age").textContent], ["Use 1.7%/h to finish it, now 1.5%/h", "Rates updated 0s ago"]);
  for (const status of [401, 403]) {
    const q = await opened(() => ({ status }));
    await pass(q, 60);
    assert.deepEqual([q.rateCalls, q.calls.length, said(q), q.els["#signin"].hidden], [[10], 1, "That management key was refused.", false]);
  }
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
