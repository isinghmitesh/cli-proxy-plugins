import fs from "node:fs";
const src = fs.readFileSync(process.argv[2], "utf8");
// The plugin fills in {{scripts}} and {{version}} when it serves the page.
const SCRIPTS = "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/fairshare-v9.9.9/fairshare/", VERSION = "9.9.9";
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>")).replace("{{scripts}}", SCRIPTS).replaceAll("{{version}}", VERSION);

// Selectors: groups of descendant chains of tags, ids, classes and attributes.
// :focus-visible matches an element whose ring is on, and other states never match.
function matchOne(n, part) {
  for (const [, mark, name, attr, value, state] of part.matchAll(/([#.]?)([\w-]+)|\[([\w-]+)(?:="?([^"\]]*)"?)?\]|:([\w-]+)/g)) {
    if (state) { if (state !== "focus-visible" || !n.ring) return false; }
    else if (attr) { const v = n.getAttribute(attr); if (v === null || (value !== undefined && v !== value)) return false; }
    else if (mark === "#" ? n.id !== name : mark === "." ? !String(n.className || n.class || "").split(" ").includes(name) : n.tagName !== name) return false;
  }
  return true;
}
function matches(n, sel) {
  return sel.split(",").some(group => {
    const chain = group.trim().split(/\s+/);
    if (!matchOne(n, chain.pop())) return false;
    for (let p = n.parent; chain.length && p; p = p.parent) if (matchOne(p, chain.at(-1))) chain.pop();
    return !chain.length;
  });
}
// The page draws a chart once its box has a size.
class Sized { constructor(draw) { this.draw = draw; } observe(box) { box.clientWidth = 800; this.draw(); } }
// The element that last took focus, and the page's document.
let focused = null, doc = null;
class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.style = {}; this.hidden = false; this.own = ""; this.listeners = {}; this.parent = null; }
  // A style stays an object, so the page can set one part of it later.
  setAttribute(name, value) { this[name] = name === "style" ? new String(value) : String(value); }
  getAttribute(name) { const v = this[name] ?? this[{ tabindex: "tabIndex", class: "className" }[name]]; return v === undefined ? null : String(v); }
  removeAttribute(name) { delete this[name]; if (name === "tabindex") delete this.tabIndex; }
  get textContent() { return this.own + this.children.map(c => c.textContent).join(""); }
  set textContent(v) { this.own = String(v); this.children = []; }
  get classList() {
    const list = () => String(this.className || "").split(" ").filter(Boolean);
    return { contains: c => list().includes(c), add: c => { this.className = [...new Set([...list(), c])].join(" "); }, remove: c => { this.className = list().filter(x => x !== c).join(" "); },
      toggle: (c, on = !list().includes(c)) => { this.className = [...list().filter(x => x !== c), ...(on ? [c] : [])].join(" "); return on; } };
  }
  // The places the page keeps are in the document, and what they hold.
  get isConnected() { let n = this; while (n.parent) n = n.parent; return !!n.id; }
  remove() { if (this.parent) this.parent.children = this.parent.children.filter(c => c !== this); this.parent = null; }
  scrollIntoView() {}
  focus() {
    const had = doc.activeElement;
    // One that is gone from the page lost it when it went.
    if (had && had !== this && had.isConnected) { had.onblur?.({}); doc.listeners.focusout?.({ target: had }); }
    // A browser keeps the ring for a focus that moves on from a ringed element.
    if (had?.ring) this.ring = true;
    focused = doc.activeElement = this;
    this.onfocus?.({});
    doc.listeners.focusin?.({ target: this });
  }
  select() {}
  showModal() { this.open = true; }
  close() { if (!this.open) return; this.open = false; this.listeners.close?.({}); }
  getBoundingClientRect() { return { left: 10, right: 250, top: 100, bottom: 120, width: 240 }; }
  append(...ks) { for (const k of ks) { const n = typeof k !== "object" ? Object.assign(new Node_("#text"), { own: String(k) }) : k; if (n.parent) n.remove(); n.parent = this; this.children.push(n); } }
  prepend(...ks) { const old = this.children; this.children = []; this.append(...ks); this.children.push(...old); }
  replaceChildren(...ks) { for (const c of this.children) c.parent = null; this.own = ""; this.children = []; this.append(...ks); }
  // Several handlers for one event run in turn.
  addEventListener(t, f) { const had = this.listeners[t]; this.listeners[t] = had ? e => { had(e); return f(e); } : f; }
  cloneNode() { const c = new Node_(this.tagName); Object.assign(c, this, { children: [...this.children] }); return c; }
  replaceWith(n) { const p = this.parent; if (!p) return; const i = p.children.indexOf(this); p.children[i] = n; n.parent = p; }
  get text() { return this.textContent; }
  find(pred) { if (pred(this)) return this; for (const c of this.children) { const r = c.find?.(pred); if (r) return r; } return null; }
  matches(s) { return matches(this, s); }
  closest(s) { for (let n = this; n; n = n.parent) if (n.matches(s)) return n; return null; }
  querySelectorAll(s) { return all(this, n => n !== this && n.matches(s)); }
  querySelector(s) { return this.querySelectorAll(s)[0] || null; }
}
function makeEnv({ timers = false, follows = false, stored, usageStatus = 200, putStatus = 200, weakEtag = false, conflict = false, users, me, accepted = true, prices, prefs = {}, framed = false, sized = Sized, session = {}, top = {}, last, fullStorage = false, now = Date.now(), hidden = false, faults = {}, past = () => ({ status: 404 }) }) {
  // The page's clock. Tests move it.
  const clock = { now };
  class Clock extends Date { constructor(...a) { super(...(a.length ? a : [clock.now])); } static now() { return clock.now; } }
  // faults says what requests do, by path: "down", an HTTP status, { status, error }, a promise to
  // wait for, { body: promise } to answer and send the body later, or "hang" to
  // never answer.
  const ids = {}, hanging = [];
  for (const id of ["signin", "key", "admin", "msg", "out", "editor", "who", "bar", "updated", "next", "ring", "words", "left", "refresh", "signout", "hint", "time"]) ids[id] = Object.assign(new Node_(id), { id });
  ids.hint.hidden = ids.time.hidden = true;
  const calls = [], pasts = [];
  // In a test that moves the clock, each answer is of the moment it is asked for.
  const aged = u => follows ? { ...u, as_of_ms: clock.now } : u;
  const cfg = { enabled: true, limit_5h: 40, limit_7d: 400, users: [{ name: "alice", key: "k".repeat(30) }] };
  ids.bar.hidden = ids.next.hidden = true;
  const store = { ...(stored === undefined ? {} : { "cli-proxy-auth": stored }), ...(last === undefined ? {} : { "fairshare-last": typeof last === "string" ? last : JSON.stringify(last) }), ...prefs };
  const handlers = {}, copied = [], waiting = new Map();
  const listen = (event, fn) => { const had = handlers[event]; handlers[event] = had ? e => { had(e); return fn(e); } : fn; };
  const media = { matches: false, addEventListener: listen };
  const history = { as_of_ms: 1700000250000, costs_15m: [...Array(96).fill(0), 1], requests_15m: [...Array(96).fill(0), 1], series_end_ms: 1700000400000, bucket_seconds: 600,
    series: Array.from({ length: 31 }, (_, i) => ({ cost: i === 30 ? 1 : 0, requests: i === 30 ? 1 : 0 })) };
  const env = {
    window: Object.assign({ addEventListener: listen, innerWidth: 1280, innerHeight: 900 }, framed ? { top: {} } : {}),
    matchMedia: () => media,
    Date: Clock,
    document: {
      documentElement: new Node_("html"), body: Object.assign(new Node_("body"), { id: "body" }), activeElement: null, listeners: handlers, hidden,
      addEventListener: listen,
      querySelector: s => { const id = s.slice(1); if (ids[id]) return ids[id]; return ids.out.find(n => n.id === id); },
      createElement: tag => new Node_(tag),
      createElementNS: (ns, tag) => new Node_(tag),
    },
    localStorage: { getItem: k => (k in store ? store[k] : null), setItem: (k, v) => { if (fullStorage) throw new Error("QuotaExceededError"); store[k] = String(v); }, removeItem: k => { delete store[k]; } },
    sessionStorage: { getItem: k => session[k] ?? null, setItem: (k, v) => { session[k] = String(v); }, removeItem: k => { delete session[k]; } },
    location: { origin: "http://127.0.0.1:8317", host: "127.0.0.1:8317", pathname: "/v0/resource/plugins/fairshare/usage", href: "http://127.0.0.1:8317/v0/resource/plugins/fairshare/usage" },
    fetch: async (path, opts = {}) => {
      // The history route, or a teammate's header with a window. past answers it, and pasts lists
      // what was asked. An older plugin, the default, doesn't know the route.
      const asked = path.startsWith("/v0/management/fairshare/history?") ? path.split("?")[1] : /from=/.test(opts.headers?.["X-Fairshare-Usage"] || "") ? opts.headers["X-Fairshare-Usage"] : "";
      if (asked) {
        const q = new URLSearchParams(asked), one = { from: q.get("from") * 1000, to: q.get("to") * 1000, own: path === "/v1/models", path, auth: opts.headers?.Authorization, signal: opts.signal };
        pasts.push(one);
        const a = await past({ ...one, now: clock.now });
        return { ok: !a.status || a.status < 300, status: a.status || 200, json: async () => a.status ? a.body || {} : a, headers: { get: h => one.own && !a.status && a.object !== "list" && h === "X-Fairshare-Usage" ? "1" : null } };
      }
      calls.push({ path, method: opts.method || "GET", ifMatch: opts.headers?.["If-Match"], auth: opts.headers?.Authorization, usage: opts.headers?.["X-Fairshare-Usage"], body: opts.body });
      const resp = (status, body, headers = {}) => ({ ok: status < 300, status, json: async () => { await faults[path]?.body; return body; }, text: async () => JSON.stringify(body), headers: { get: h => headers[h] || null } });
      const fault = faults[path];
      if (fault === "down") throw new TypeError("Failed to fetch");
      if (typeof fault === "number") return resp(fault, { error: "bad" });
      if (fault?.status) return resp(fault.status, { error: fault.error });
      if (fault === "hang") await new Promise((_, stop) => hanging.push({ ends: opts.signal.ends, stop }));
      await fault;
      // The plugin answers a Fair Share key's model-list request with that
      // person's usage. Other keys the core accepts get the plain model list.
      if (path === "/v1/models") {
        const a = opts.headers?.Authorization;
        if (a === "Bearer sk-team-abc") return resp(200, aged(me || { ...history, name: "zoe", spend_5h: 1, limit_5h: 40, spend_7d: 0, limit_7d: 400, requests_7d: 0, running: 0, setup: {} }), { "X-Fairshare-Usage": "1" });
        if (a === "Bearer sk-core-key") return resp(200, { object: "list", data: [] });
        return resp(401, {});
      }
      if (path === "/v0/management/fairshare/usage") return usageStatus === 200 ? resp(200, { users: (users || cfg.users.map(u => ({ ...history, name: u.name, disabled: u.disabled, spend_5h: 1, limit_5h: 40, spend_7d: 2, limit_7d: 400, requests_7d: 3, running: 0 }))).map(aged), ...(prices ? { prices } : {}), ...top }) : resp(usageStatus, { error: "bad" });
      if (path.startsWith("/v8/management/config") && (opts.method || "GET") === "GET") return resp(200, cfg, { ETag: weakEtag ? 'W/"e1"' : '"e1"' });
      if (opts.method === "PUT") {
        // The core compares If-Match strongly: W/"e1" does not match "e1".
        const im = opts.headers?.["If-Match"];
        if (conflict || (im && im !== '"e1"')) return resp(412, { error: "precondition failed" });
        if (putStatus !== 200) return resp(putStatus, { error: "write failed" });
        Object.assign(cfg, JSON.parse(opts.body)); return resp(200, {});
      }
      return resp(404, {});
    },
    navigator: { clipboard: { writeText: async value => copied.push(value) }, userAgent: "TestAgent/1.0" },
    crypto: { getRandomValues: a => a.fill(171) },
    AbortSignal: { timeout: ms => ({ ends: clock.now + ms }) },
    structuredClone, setInterval: (fn, ms) => { handlers.tick = fn; handlers.delay = ms; }, confirm: () => accepted, console, ...(sized ? { ResizeObserver: sized } : {}),
  };
  // Short timers run at once, and none that gives up on a request, or as time passes in a test that asks for that.
  let timer = 0;
  env.setTimeout = (f, ms = 0) => { if (!timers) return ms < 10000 && f(), 0; waiting.set(++timer, { f, at: clock.now + ms }); return timer; };
  env.clearTimeout = id => { waiting.delete(id); };
  const due = () => { for (const [id, t] of [...waiting]) if (t.at <= clock.now) { waiting.delete(id); t.f(); } };
  // Lets time pass the way a browser does, with a tick each second.
  const pass = async ms => { for (const end = clock.now + ms; clock.now < end;) { clock.now = Math.min(end, clock.now + 1000); due(); for (const h of hanging) if (h.ends <= clock.now) h.stop(new Error("timed out")); handlers.tick(); await flush(); } };
  doc = env.document;
  return { env, ids, calls, pasts, handlers, cfg, store, session, media, copied, clock, pass, faults };
}
async function run(name, opts, check, { asIs } = {}) {
  focused = null;
  const ctx = makeEnv({ ...opts, follows: !!opts.now && !asIs }), { env } = ctx;
  const fn = new Function(...Object.keys(env), js + "\n;return { addUser, refresh: load, invalid, stateOf, level, saveDefaults };");
  const api = fn(...Object.values(env));
  await new Promise(r => setImmediate(r)); await new Promise(r => setImmediate(r));
  try { await check({ ...ctx, api }); console.log("PASS", name); }
  catch (e) { console.log("FAIL", name, "-", e.message); process.exitCode = 1; }
}
const assert = (c, m) => { if (!c) throw new Error(m); };
const MK = JSON.stringify({ state: { managementKey: "mgmt-key-123" }, version: 0 });

const flush = () => new Promise(r => setImmediate(r));
// Times and dates the way the page writes them, in this computer's language.
const local = (t, o) => new Date(t).toLocaleString(undefined, o).replace(/(\d)\s(?=\p{L})/gu, "$1\u00a0"), HM = { hour: "2-digit", minute: "2-digit" };
const hm = t => local(t, HM), weekday = t => local(t, { weekday: "short" }), weekdayTime = t => local(t, { weekday: "short", ...HM });
const brief = t => new Date(t).toDateString() === new Date(T0).toDateString() ? hm(t) : weekdayTime(t);
const shortDate = t => local(t, { month: "short", day: "numeric" }), fullDate = t => local(t, { weekday: "short", month: "short", day: "numeric" });
const MINUTE = 60000;
// What the header says about the next refresh. Empty while it's hidden.
const timer = ids => ids.bar.hidden || ids.next.hidden ? "" : ids.words.textContent + ids.left.textContent;
const reads = calls => calls.filter(c => c.path === "/v0/management/fairshare/usage" || c.path === "/v1/models").length;
// The time control: its buttons, the name of the time shown, and the person picker for admins.
const inTime = (ids, fk) => ids.time.find(n => n.fk === fk);
const nameOf = ids => ids.time.find(n => n.id === "name");
const pickerOf = ids => ids.time.find(n => n.tagName === "select" && !n.hidden);
const clickOn = (b, e = {}) => b.listeners.click({ target: b, ...e });
// An answer of the history route for the window q. Costs and requests are spread evenly unless
// a person brings their own steps.
function windowOf(q, people, more = {}) {
  const span = (q.to - q.from) / 1000, step = span <= 21600 ? 600 : span <= 172800 ? 900 : 3600, steps = Math.ceil(span / step), row = v => Array(steps).fill(v);
  return { version: VERSION, now: Math.floor(q.now / 1000), from: q.from / 1000, to: q.to / 1000, step, since: 1, complete_since: 1,
    people: people.map(p => ({ listed: true, since: 1, limit_5h: 10, limit_7d: 100, cost: 0, requests: 0, caching_saved: 0, by_model: [], costs_by_step: row((p.cost || 0) / steps), requests_by_step: row((p.requests || 0) / steps), used_5h: row(1), used_7d: row(5), ...p })), ...more };
}
const button = (ids, label) => ids.out.find(n => n.tagName === "button" && n.text === label);
// The dialog: what is in it while open, a box by its label, and the ways to close it.
const inDlg = (ids, pred) => ids.editor.open ? ids.editor.find(pred) : null;
const dlgButton = (ids, label) => inDlg(ids, n => n.tagName === "button" && n.text === label);
const dlgLabel = (ids, label) => inDlg(ids, n => n.tagName === "label" && n.children[0]?.text === label);
const dlgBox = (ids, label) => dlgLabel(ids, label)?.children[1];
const dlgCheck = (ids, label) => inDlg(ids, n => n.tagName === "label" && n.children[1]?.children[0]?.text === label)?.children[0];
const dlgError = (ids, label) => dlgLabel(ids, label)?.children.find(c => c.className === "error").textContent;
const alertText = ids => inDlg(ids, n => n.className === "alert")?.textContent;
const submit = ids => ids.editor.find(n => n.tagName === "form").onsubmit({ preventDefault() {} });
// A browser fires cancel on Escape and closes the dialog unless a handler stops it.
const escape = ids => { let stop = false; ids.editor.listeners.cancel({ preventDefault() { stop = true; } }); if (!stop) ids.editor.close(); };
const puts = calls => calls.filter(c => c.method === "PUT").length;
// The words on the page, without the explanations behind the eye buttons.
const shown = n => n.className === "pop" ? "" : n.own + n.children.map(shown).join("");
const all = (node, pred) => { const out = []; node.find(n => { if (pred(n)) out.push(n); return false; }); return out; };

await run("app key signs in as admin", { stored: MK }, async ({ ids, calls, api, copied }) => {
  assert(calls[0]?.path === "/v0/management/fairshare/usage" && calls[0].auth === "Bearer mgmt-key-123", "first call " + JSON.stringify(calls[0]));
  assert(ids.signin.hidden === true, "sign-in form should be hidden");
  assert(ids.out.text.includes("Toward the 7-day limit") && button(ids, "Edit")?.ariaLabel === "Edit alice", "admin columns missing");
  await api.addUser("carol");
  const t = ids.out.text;
  const newKey = "sk-team-" + "ab".repeat(24);
  assert(t.split(newKey).length === 2, "the new key should show once");
  assert(!/curl|powershell|setup/i.test(t), "setup commands are back on the page");
  await ids.out.find(n => n.tagName === "button" && n.ariaLabel === "Copy carol's API key").onclick();
  assert(copied.at(-1) === newKey, "copied " + copied.at(-1));
  assert(ids.bar.hidden === false && ids.who.textContent === "Admin" && ids.signin.hidden === true, "toolbar not shown after sign-in");
  assert(calls.some(c => c.method === "PUT"), "no PUT");
});
// Team installers such as BacAlt's take the setup scripts' address from this line.
await run("the page still names this version's setup scripts", {}, async () => {
  assert(js.includes('const SCRIPTS = "' + SCRIPTS + '";'), "SCRIPTS line missing");
});
// A second function of the same name takes the place of the first without a word.
await run("no function is declared twice", {}, async () => {
  const names = [...js.matchAll(/^(?:async )?function (\w+)/gm)].map(m => m[1]);
  assert(new Set(names).size === names.length, "declared twice: " + names.filter((n, i) => names.indexOf(n) !== i));
});
await run("wrong app key shows the form again after one try", { stored: MK, usageStatus: 401 }, async ({ ids, calls }) => {
  assert(calls.length === 1, "expected exactly one request, got " + calls.length);
  assert(ids.signin.hidden === false, "form should be visible");
  assert(ids.msg.className === "err", "error message missing");
});
await run("no stored key does nothing", {}, async ({ ids, calls }) => {
  assert(calls.length === 0 && ids.signin.hidden === false, "should wait for manual sign-in");
});
await run("unreadable stored value is ignored", { stored: "enc::v1::abcdef" }, async ({ calls }) => {
  assert(calls.length === 0, "should not call with an unreadable value");
});
await run("teammate sign-in still works", {}, async ({ ids, calls }) => {
  ids.key.value = "sk-team-abc"; ids.admin.checked = false;
  ids.signin.listeners.submit({ preventDefault() {} });
  await new Promise(r => setImmediate(r));
  assert(calls[0]?.path === "/v1/models" && calls[0].auth === "Bearer sk-team-abc" && calls[0].usage === "1", "teammate call " + JSON.stringify(calls[0]));
  await new Promise(r => setImmediate(r));
  const t = ids.out.text;
  assert(t.includes("Toward the 7-day limit"), "usage missing: " + t.slice(0, 200));
  assert(!t.includes("sk-team-abc") && !/curl|powershell|set up/i.test(t), "a teammate's page shows a key or setup commands");
});
await run("a key the core accepts but Fair Share doesn't know is refused", {}, async ({ ids }) => {
  ids.key.value = "sk-core-key"; ids.admin.checked = false;
  ids.signin.listeners.submit({ preventDefault() {} });
  await new Promise(r => setImmediate(r)); await new Promise(r => setImmediate(r));
  assert(ids.signin.hidden === false && ids.msg.className === "err" && ids.msg.textContent.includes("not a Fair Share key"), "msg: " + ids.msg.textContent);
});
await run("an unknown key is refused", {}, async ({ ids }) => {
  ids.key.value = "sk-team-nope"; ids.admin.checked = false;
  ids.signin.listeners.submit({ preventDefault() {} });
  await new Promise(r => setImmediate(r)); await new Promise(r => setImmediate(r));
  assert(ids.signin.hidden === false && ids.msg.textContent === "That key was not accepted. For the management key, tick Admin.", "msg: " + ids.msg.textContent);
});

// Same scheme as the Management Center's storage obfuscation (kl/Tl in management.html).
function panelStore(json, v1) {
  const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|127.0.0.1:8317" + (v1 ? "|TestAgent/1.0" : ""));
  const b = new TextEncoder().encode(json).map((x, i) => x ^ seed[i % seed.length]);
  return (v1 ? "enc::v1::" : "enc::v2::") + btoa(String.fromCharCode(...b));
}
await run("web panel enc::v2 key signs in", { stored: panelStore(JSON.stringify({ state: { apiBase: "x", managementKey: "panel-key", rememberPassword: true }, version: 0 }), false) }, async ({ calls }) => {
  assert(calls[0]?.auth === "Bearer panel-key", "call " + JSON.stringify(calls[0]));
});
await run("web panel enc::v1 key signs in", { stored: panelStore(JSON.stringify({ state: { managementKey: "old-key" } }), true) }, async ({ calls }) => {
  assert(calls[0]?.auth === "Bearer old-key", "call " + JSON.stringify(calls[0]));
});
await run("web panel without remembered key explains why and ticks Admin", { stored: panelStore(JSON.stringify({ state: { apiBase: "x", rememberPassword: false } }), false) }, async ({ ids, calls }) => {
  assert(calls.length === 0, "should not call");
  assert(ids.msg.textContent.includes("Remember password"), "hint missing: " + ids.msg.textContent);
  assert(ids.admin.checked === true && ids.key.placeholder === "Management key", "admin not preselected");
});
await run("no panel use shows no panel hint", {}, async ({ ids }) => {
  assert(!ids.msg.textContent && !ids.admin.checked, "unexpected hint or Admin tick for a teammate");
});

await run("a fractional max running is refused before saving", { stored: MK }, async ({ ids, calls, cfg }) => {
  button(ids, "Edit").onclick();
  const running = () => dlgBox(ids, "Max running requests");
  running().value = "1.5";
  await submit(ids);
  assert(!puts(calls) && ids.editor.open, "saved anyway");
  assert(dlgError(ids, "Max running requests") === "Enter a whole number, 0 or more." && running()["aria-invalid"] === "true", "field error: " + dlgError(ids, "Max running requests"));
  assert(focused === running() && !ids.msg.textContent, "focus not on the wrong box, or the error went behind the dialog");
  running().value = "2"; dlgBox(ids, "5-hour limit ($)").value = "25";
  await submit(ids);
  assert(puts(calls) === 1 && !ids.editor.open && cfg.users[0].max_concurrent === 2 && cfg.users[0].limit_5h === 25, "valid values not saved");
});
await run("weak ETag from Cloudflare still saves", { stored: MK, weakEtag: true }, async ({ ids, calls, api }) => {
  await api.addUser("erin");
  const put = calls.find(c => c.method === "PUT");
  assert(put?.ifMatch === '"e1"', "weak or missing If-Match");
  assert(ids.out.text.includes("Added erin"), "person not added: " + ids.msg.textContent);
});
await run("conflict message survives the reload", { stored: MK, conflict: true }, async ({ ids, api }) => {
  await api.addUser("frank");
  assert(ids.msg.className === "err" && ids.msg.textContent.includes("changed somewhere else"), "message: " + ids.msg.textContent);
});
await run("name with a space gets a message", { stored: MK }, async ({ ids, calls, api }) => {
  await api.addUser("John Doe");
  assert(ids.msg.className === "err" && ids.msg.textContent.includes("letters"), "message: " + ids.msg.textContent);
  assert(!calls.some(c => c.method === "PUT"), "should not save");
});

const signIn = async (ids, key, admin = false) => { ids.key.value = key; ids.admin.checked = admin; ids.signin.listeners.submit({ preventDefault() {} }); await flush(); await flush(); };
await run("a refused key says why", {}, async ({ ids, faults }) => {
  faults["/v1/models"] = { status: 403, error: "fairshare: the key for zoe is disabled" };
  await signIn(ids, "sk-team-abc");
  assert(!ids.signin.hidden && ids.msg.className === "err" && ids.msg.text === "The key for zoe is disabled.", "disabled: " + ids.msg.text);
  faults["/v0/management/fairshare/usage"] = { status: 403, error: "IP banned due to too many failed attempts. Try again in 29m30s" };
  const at = Date.now() + 29.5 * MINUTE;
  await signIn(ids, "mgmt", true);
  const time = ids.msg.find(n => n.tagName === "time");
  assert(/^Could not load usage\. The management API is locked until .+, after 5 wrong keys\.$/.test(ids.msg.text) && Math.abs(Date.parse(time.datetime) - at) < 5000, "locked: " + ids.msg.text);
  assert(ids.key.value === "mgmt" && !ids.signin.hidden, "the key may be right, so it should stay in the box");
});
await run("a key that met an error on the way stays in the box", {}, async ({ ids, faults, session }) => {
  faults["/v1/models"] = 502;
  await signIn(ids, "sk-team-abc");
  assert(!ids.signin.hidden && ids.key.value === "sk-team-abc" && ids.msg.text === "Could not load usage. The proxy answered HTTP 502.", "after a 502: " + ids.key.value + ", " + ids.msg.text);
  assert(!session["fairshare-key"], "a key that hasn't worked is kept");
  delete faults["/v1/models"];
  ids.signin.listeners.submit({ preventDefault() {} }); await flush(); await flush();
  assert(ids.signin.hidden && ids.key.value === "" && session["fairshare-key"] === '{"key":"sk-team-abc","admin":false}', "the second try: " + JSON.stringify(session));
  ids.signout.listeners.click();
  assert(!session["fairshare-key"], "signing out keeps the key");
});
await run("a typed key lasts as long as the tab", { session: { "fairshare-key": '{"key":"sk-team-abc","admin":false}' } }, async ({ ids, calls, session }) => {
  assert(calls.length === 1 && calls[0].auth === "Bearer sk-team-abc" && ids.signin.hidden && ids.who.text === "zoe", "a teammate: " + ids.who.text);
  assert(session["fairshare-key"], "it was dropped");
});
await run("a typed management key lasts as long as the tab, before the app's", { stored: MK, session: { "fairshare-key": '{"key":"typed","admin":true}' } }, async ({ ids, calls, store }) => {
  assert(calls[0].auth === "Bearer typed" && ids.who.text === "Admin", "used " + calls[0].auth);
  assert(!store["fairshare-last"], "only the app's key leaves a copy of the numbers");
});
await run("one refusal doesn't sign a teammate out, and a second one does", { now: new Date(2026, 11, 23, 14, 32).getTime() }, async ({ ids, calls, pass, faults, session }) => {
  await signIn(ids, "sk-team-abc");
  // While the plugin is being replaced, the core refuses its keys, or answers without it.
  for (const answer of [401, { status: 200 }]) {
    faults["/v1/models"] = answer;
    await pass(10 * MINUTE);
    assert(ids.signin.hidden && ids.out.text.includes("Toward the 7-day limit") && ids.msg.className === "err" && ids.msg.text.startsWith("Could not load usage. ") && ids.msg.text.includes("These numbers are from"), "signed out by one answer: " + ids.msg.text);
    delete faults["/v1/models"];
    await pass(MINUTE);
    assert(ids.msg.text === "" && ids.signin.hidden, "the next read: " + ids.msg.text);
  }
  faults["/v1/models"] = 401;
  await pass(10 * MINUTE);
  const n = calls.length;
  await pass(MINUTE);
  assert(calls.length === n + 1 && !ids.signin.hidden && ids.msg.text.startsWith("That key was not accepted.") && !session["fairshare-key"], "still signed in after two refusals: " + ids.msg.text);
});
await run("a key that was turned off signs a teammate out at once", { now: new Date(2026, 11, 23, 14, 32).getTime() }, async ({ ids, pass, faults }) => {
  await signIn(ids, "sk-team-abc");
  faults["/v1/models"] = { status: 403, error: "fairshare: the key for zoe is disabled" };
  await pass(10 * MINUTE);
  assert(!ids.signin.hidden && ids.msg.text === "The key for zoe is disabled.", "msg: " + ids.msg.text);
});

const byTag = (ids, tag) => ids.out.find(n => n.tagName === tag);
const seriesUser = (name, multiplier) => ({
  name, as_of_ms: 1700000250000, costs_15m: Array(97).fill(multiplier), requests_15m: Array(97).fill(10 * multiplier), series_end_ms: 1700000400000, bucket_seconds: 600,
  series: Array.from({ length: 31 }, (_, i) => ({ cost: i * multiplier / 10, requests: i * multiplier })),
  spend_5h: 43.5 * multiplier, requests_5h: 435 * multiplier, limit_5h: 100,
  spend_7d: 50 * multiplier, requests_7d: 500 * multiplier, limit_7d: 200
});
const team = [seriesUser("alice", 1), seriesUser("bob", 2)];
// The chart in a part of the page: its box, what the box says about the moment it is on, its
// tooltip, its keys, and what it draws.
const boxIn = node => node.find(n => n.className === "tc-box"), tipIn = node => node.find(n => n.className === "tip");
const says = node => boxIn(node)["aria-valuetext"], drawing = node => boxIn(node).children[0];
const press = (node, ...keys) => { for (const key of keys) boxIn(node).onkeydown({ key, preventDefault() {} }); };
const point = (node, type, x, pointerType = "mouse") => drawing(node)["on" + type]({ clientX: 10 + x, pointerType, button: 0 });
const use = ids => ids.out.find(n => n.className === "use");
const barsIn = node => all(drawing(node), n => n.class === "bar"), rects = bar => bar.children.filter(n => n.tagName === "rect");
const line = node => drawing(node).find(n => n.tagName === "polyline").points.split(" ").map(p => p.split(",").map(Number));
const texts = node => all(drawing(node), n => n.tagName === "text").map(n => n.text);
// The overview's 24 bars are hours by the clock: 23 whole ones, and the quarters so far.
const quarters = t => 92 + Math.ceil(new Date(t).getMinutes() / 15);
const people = ids => ids.out.find(n => n.className === "people").children.slice(1);

const fast = { ...team[0], spend_5h: 30, limit_5h: 40, dollars_per_hour: 20, projected_5h_ms: 1700002050000 };
const localHit = hm(fast.projected_5h_ms);
const pace = node => node.find(n => n.className === "pace");
const totals = ids => ids.out.find(n => n.className === "totals");

await run("admin shows current pace and local projection per person", { stored: MK, users: [
  fast, { ...team[1], dollars_per_hour: 6 }
] }, async ({ ids, api }) => {
  const [alice, bob] = people(ids);
  assert(!pace(totals(ids)) && ids.out.text.includes("Current pace"), "team heading");
  assert(shown(pace(alice)) === "$20.00/hr5h limit around " + localHit, "local hit: " + shown(pace(alice)));
  assert(alice.find(n => n.className === "status warn").text === "5h limit around " + localHit && bob.find(n => n.className === "status warn").text === "Near limit", "status disagrees with the pace");
  assert(shown(pace(bob)) === "$6.00/hrStays under 5h limit", "safe pace");
  const picker = pickerOf(ids);
  picker.value = "alice"; picker.onchange();
  clickOn(inTime(ids, "span:5h"));
  await api.refresh();
  assert(shown(pace(totals(ids))) === shown(pace(alice)), "selected pace lost on refresh");
});

await run("idle, unlimited, blocked and disabled people have no warning", { stored: MK, users: [
  { ...team[0], dollars_per_hour: 0 },
  { ...team[0], limit_5h: 0, dollars_per_hour: .002 },
  { ...team[0], blocked_until: new Date(1700002800000).toISOString(), dollars_per_hour: 0 },
  { ...team[0], disabled: true, dollars_per_hour: 0 }
] }, async ({ ids }) => {
  const [idle, unlimited, blocked, disabled] = people(ids);
  assert(shown(pace(idle)) === "$0.00/hrIdle", "idle");
  assert(shown(pace(unlimited)) === "<$0.01/hrNo 5h limit", "unlimited or sub-cent rate");
  assert(blocked.text.includes("At limit until") && shown(pace(blocked)) === "$0.00/hrNo projection", "blocked");
  assert(disabled.text.includes("Disabled") && shown(pace(disabled)) === "$0.00/hrNo projection", "disabled");
});

await run("teammate sees their own pace in every chart view", { me: fast }, async ({ ids, calls }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  for (const period of ["day", "4h", "5h"]) {
    clickOn(inTime(ids, "span:" + period));
    assert(shown(pace(totals(ids))) === "$20.00/hr5h limit around " + localHit, "personal pace " + period);
  }
  assert(calls.length === 1 && calls[0].path === "/v1/models", "unexpected team request");
});

await run("daily totals share a dollar scale and stay visible when filtering", { stored: MK, users: team }, async ({ ids }) => {
  const [alice, bob] = people(ids), n = quarters(team[0].as_of_ms), high = node => 47 - line(node).at(-1)[1];
  assert(inTime(ids, "span:day")["aria-pressed"] === "true" && shown(totals(ids)).includes("Last 24 hours$" + 3 * n + ".00") && !use(ids).text.includes("Last 24 hours"), "default team total: " + shown(totals(ids)));
  assert(line(alice)[0][1] === 47 && Math.abs(high(bob) - 2 * high(alice)) < .3 && high(bob) > 22, "independent scales: " + high(alice) + " " + high(bob));
  assert(alice.text.includes("$" + n + ".00") && bob.text.includes("$" + 2 * n + ".00"), "daily totals");
  const picker = pickerOf(ids);
  picker.value = "bob"; picker.onchange();
  assert(use(ids).text.includes("Last 24 hours $" + 2 * n + ".00") && people(ids).length === 2, "filter affected the people list");
});

await run("the 24-hour chart stacks the people of each local hour, over its requests", { stored: MK, users: team }, async ({ ids }) => {
  const node = use(ids), bars = barsIn(node), near = (a, b) => Math.abs(a - b) < 1e-9;
  assert(bars.length === 24 && bars.every(b => rects(b).length === 3), "a bar per hour with alice, bob and the requests: " + bars.length);
  // An hour is $12 of 15: bob's $8 at the bottom, then alice's $4, with a line of a pixel between them.
  const [bob, alice, requests] = rects(bars[1]).map(r => ({ fill: r.fill, y: +r.y, height: +r.height }));
  assert(bob.fill === "var(--c2)" && alice.fill === "var(--c1)" && near(bob.height, 160 * 8 / 15 - 1) && near(alice.height, 160 * 4 / 15 - 1) && near(alice.y + alice.height + 1, bob.y), "the stack: " + JSON.stringify([bob, alice]));
  assert(requests.fill === "var(--volume)" && near(requests.height, 48 * 120 / 150), "requests: " + JSON.stringify(requests));
  for (const t of ["$0", "$7.5", "$15", "0", "150", "Requests per hour", "Now"]) assert(texts(node).includes(t), "no " + t + ": " + texts(node));
  assert(shown(node).startsWith("Use at API prices per hour") && shown(totals(ids)).includes("Last 24 hours$"), "heading: " + shown(node));
  assert(!node.find(n => n.tagName === "polyline") && people(ids).every(p => !drawing(p).find(n => n.class === "bar")), "bars and lines are mixed up");
  // The running hour is lighter and says so.
  assert(bars.every((b, i) => b.opacity === (i < 23 ? "1" : "0.5")) && says(node).includes(" to now, so far, $"), "the hour that isn't over: " + says(node));
  point(node, "pointermove", 400);
  const [when, sum, first, second] = tipIn(node).children.map(c => c.text);
  assert(!tipIn(node).hidden && /, .* to /.test(when) && sum === "$12.00, 120 requests" && first === "$8.00bob" && second === "$4.00alice", "hover: " + tipIn(node).text);
  point(node, "pointerleave");
  assert(tipIn(node).hidden, "leave");
});
await run("after a hover the chart is back on the running hour, where the arrow keys begin", { stored: MK, users: team }, async ({ ids, handlers }) => {
  for (const node of [use(ids), people(ids)[0]]) {
    const start = says(node);
    assert(start.includes("to now, so far"), "it starts at " + start);
    point(node, "pointermove", 300);
    assert(says(node) !== start, "the hover says nothing");
    point(node, "pointerleave");
    assert(says(node) === start, "a screen reader would hear " + says(node));
    press(node, "ArrowLeft");
    const before = says(node);
    press(node, "ArrowRight");
    assert(before !== start && says(node) === start, "the arrows began somewhere else: " + before);
    press(node, "ArrowLeft", "Escape");
    assert(tipIn(node).hidden && says(node) === start, "Escape");
    // The page scrolls under a mouse that rests, and WebKit calls that a move.
    handlers.pointermove({ clientX: 310, pointerType: "mouse" });
    point(node, "pointermove", 300);
    assert(tipIn(node).hidden && says(node) === start, "a mouse that rests isn't pointing at the chart");
    handlers.pointermove({ clientX: 311, pointerType: "mouse" });
  }
});
await run("dragging zooms the use chart to whole bars, and a refresh keeps the zoom", { stored: MK, users: team }, async ({ ids, api }) => {
  const reset = () => use(ids).find(n => n.text === "Reset zoom");
  assert(reset().hidden, "zoomed at the start");
  point(use(ids), "pointerdown", 300); point(use(ids), "pointermove", 420); point(use(ids), "pointerup", 420);
  // 120 of 752 pixels are close to 4 hours, so the bars become quarters of an hour.
  const n = barsIn(use(ids)).length;
  assert(!reset().hidden && n >= 16 && n <= 20 && texts(use(ids)).includes("Requests per 15 minutes"), n + " bars: " + texts(use(ids)));
  await api.refresh();
  assert(!reset().hidden && barsIn(use(ids)).length === n, "the refresh lost the zoom");
  drawing(use(ids)).ondblclick();
  assert(reset().hidden && barsIn(use(ids)).length === 24, "double click");
});

await run("local hours support hover, tap, arrows and partial hours", { stored: MK, users: team }, async ({ ids }) => {
  const alice = people(ids)[0], tip = tipIn(alice);
  const now = new Date(team[0].as_of_ms), hour = now.getHours(), sharp = h => new Date(now).setHours(h, 0, 0, 0);
  const whole = h => fullDate(sharp(h)) + ", " + hm(sharp(h)) + " to " + hm(sharp(h + 1)), current = quarters(now) - 92;
  assert(boxIn(alice)["aria-label"].startsWith("alice, ") && tip.hidden, "initial state");
  const latest = fullDate(sharp(hour)) + ", " + hm(sharp(hour)) + " to now, so far";
  point(alice, "pointermove", 799);
  assert(!tip.hidden && tip.text === latest + "$" + current + ".00, " + 10 * current + " requests", "latest: " + tip.text);
  point(alice, "pointerleave");
  assert(tip.hidden, "tooltip stayed open");
  point(alice, "pointerdown", 380, "touch"); point(alice, "pointerup", 380, "touch"); point(alice, "pointerleave", 380, "touch");
  assert(!tip.hidden && tip.text === whole(hour - 12) + "$4.00, 40 requests", "a tap stays: " + tip.text);
  press(alice, "End", "ArrowLeft");
  assert(says(alice) === whole(hour - 1) + ", $4.00, 40 requests", "keyboard: " + says(alice));
  press(alice, "Home");
  assert(tip.text === whole(hour - 23) + "$4.00, 40 requests", "oldest: " + tip.text);
  press(alice, "ArrowLeft");
  assert(tip.text.startsWith(whole(hour - 23)), "past the first hour");
  boxIn(alice).onblur();
  assert(tip.hidden, "blur");
  const hours = texts(use(ids)).filter(t => /\d:\d\d/.test(t));
  assert(hours.length >= 5 && hours.every(t => /\d:00/.test(t)), "axis missed whole hours: " + hours);
});

const onHour = new Date(1700002800000);
onHour.setMinutes(0);
await run("a day read on the hour has 24 intervals and no empty lead", { stored: MK,
  users: [{ ...team[0], as_of_ms: onHour.getTime(), costs_15m: [0, ...Array(96).fill(.001)] }] }, async ({ ids }) => {
  assert(barsIn(use(ids)).length === 24 && line(people(ids)[0]).length === 25, "intervals");
  press(use(ids), "Home");
  assert(says(use(ids)).endsWith("<$0.01, 40 requests, alice <$0.01"), "the first hour: " + says(use(ids)));
  // 23 whole hours of $0.004. The next one has just begun.
  assert(shown(totals(ids)).includes("Last 24 hours$0.09"), "lost sub-cent spend: " + use(ids).text.slice(0, 160));
});

await run("the autumn clock change keeps both hours", { stored: MK, users: [
  { ...team[0], as_of_ms: new Date(2024, 10, 3, 3).getTime(), costs_15m: [0, ...Array(96).fill(1)] }
] }, async ({ ids }) => {
  assert(barsIn(use(ids)).length === 24 && shown(totals(ids)).includes("$92.00"), "lost an elapsed hour");
  press(use(ids), "Home");
  const read = [says(use(ids))];
  for (let i = 0; i < 23; i++) { press(use(ids), "ArrowRight"); read.push(says(use(ids))); }
  assert(read.slice(0, 23).every(t => t.includes("$4.00, 40 requests")) && new Set(read).size === 24, "combined two hours: " + read.join(" / "));
  // Where the clocks change in that night, the hour before says which zone each end is in.
  const [before, after] = [1, 3].map(h => new Date(2024, 10, 3, h).getTimezoneOffset());
  assert(read.filter(t => /GMT/.test(t)).length === (before === after ? 0 : 1), "ambiguous repeated hour: " + read.filter(t => /GMT/.test(t)));
});

await run("empty day draws a flat line", { stored: MK, users: [seriesUser("idle", 0)] }, async ({ ids }) => {
  const row = people(ids)[0];
  assert(line(row).every(([, y]) => y === 47) && says(row).endsWith("$0.00, 0 requests"), "invalid zero history: " + says(row));
  assert(says(use(ids)).endsWith("$0.00, 0 requests") && barsIn(use(ids)).every(b => !rects(b).length), "empty bars");
  for (const t of ["$0", "$0.5", "$1", "0", "1", "No requests in this time"]) assert(texts(use(ids)).includes(t), "no " + t + ": " + texts(use(ids)));
});

await run("admin chart sums the last four hours and inspects aligned intervals", { stored: MK, users: team }, async ({ ids }) => {
  clickOn(inTime(ids, "span:4h")); await flush();
  const node = use(ids);
  assert(barsIn(node).length === 24 && shown(node).startsWith("Use at API prices per 10 minutes") && shown(totals(ids)).includes("Last 4 hours$"), "24 intervals, the newest still filling: " + shown(node).slice(0, 90));
  assert(says(node).includes(" to now, so far, $9.00, 90 requests"), "latest team sum: " + says(node));
  // Round local times, also where the time zone is half an hour off.
  const hours = texts(node).filter(t => /\d:\d\d/.test(t));
  assert(hours.length >= 4 && hours.every(t => /:[03]0/.test(t)) && texts(node).includes("Now"), "hour labels: " + texts(node));
  press(node, "Home");
  assert(says(node).includes("$2.10, 21 requests"), "first four-hour bucket: " + says(node));
  point(node, "pointermove", 5000);
  assert(says(node).includes("to now, so far"), "right edge not clamped");
  point(node, "pointermove", 0);
  assert(says(node).includes("$2.10, 21 requests"), "left edge not clamped");
});

await run("five-hour view and person selection survive a refresh", { stored: MK, users: team }, async ({ ids, api }) => {
  clickOn(inTime(ids, "span:5h")); await flush();
  assert(barsIn(use(ids)).length === 30 && inTime(ids, "span:5h")["aria-pressed"] === "true", "five-hour range");
  const picker = pickerOf(ids);
  picker.value = "bob"; picker.onchange();
  assert(says(use(ids)).includes("$6.00, 60 requests"), "person totals: " + says(use(ids)));
  assert(ids.out.find(n => n.className === "totals").text.includes("$87.00"), "wrong five-hour spend");
  await api.refresh();
  assert(pickerOf(ids).value === "bob" && barsIn(use(ids)).length === 30, "lost filters");
  clickOn(inTime(ids, "span:4h")); await flush();
  assert(barsIn(use(ids)).length === 24, "range did not reset");
});

await run("empty history has an explicit message and finite coordinates", { stored: MK, users: [seriesUser("idle", 0)] }, async ({ ids }) => {
  clickOn(inTime(ids, "span:4h"));
  assert(texts(use(ids)).includes("No requests in this time"), "idle message missing: " + texts(use(ids)));
  assert(!all(ids.out, n => [n.points, n.d, n.x, n.y, n.width, n.height].some(v => /NaN|Infinity|undefined/.test(String(v ?? "")))).length, "invalid chart");
});
await run("empty team still has admin controls", { stored: MK, users: [] }, async ({ ids }) => {
  assert(ids.out.text.includes("No usage history") && button(ids, "+ Add person"), "empty team");
});
await run("teammate chart uses only me, with no admin controls", {}, async ({ ids, calls }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  assert(boxIn(use(ids))["aria-label"].includes(" of zoe, ") && says(use(ids)).endsWith("to now, so far, $1.00, 1 request"), "personal day missing: " + says(use(ids)));
  clickOn(inTime(ids, "span:4h"));
  assert(says(use(ids)).endsWith("$1.00, 1 request"), "personal history missing");
  assert(!pickerOf(ids) && !button(ids, "Defaults") && calls.length === 1, "unexpected admin access");
  ids.signout.listeners.click();
  assert(!ids.signin.hidden && !ids.out.text && ids.bar.hidden, "sign out");
});
await run("manual admin sign-in and copy a new key after refresh", {}, async ({ ids, api, copied }) => {
  ids.key.value = "test-admin"; ids.admin.checked = true; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  assert(ids.who.textContent === "Admin", "manual sign-in failed");
  button(ids, "+ Add person").onclick();
  dlgBox(ids, "Name").value = "sam";
  await submit(ids); await api.refresh();
  await ids.out.find(n => n.ariaLabel === "Copy sam's API key").onclick();
  assert(copied[0] === "sk-team-" + "ab".repeat(24), "copy after refresh: " + copied[0]);
});
await run("disable, enable and remove from the dialog", { stored: MK }, async ({ ids, cfg, calls }) => {
  const enabled = () => dlgCheck(ids, "Key enabled");
  button(ids, "Edit").onclick();
  assert(enabled().checked === true, "key should start enabled");
  enabled().checked = false;
  await submit(ids);
  assert(cfg.users[0].disabled && ids.out.text.includes("Disabled") && !ids.editor.open, "disable failed");
  button(ids, "Edit").onclick();
  assert(enabled().checked === false, "dialog lost the disabled state");
  enabled().checked = true;
  await submit(ids);
  assert(!cfg.users[0].disabled, "enable failed");

  button(ids, "Edit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "55";
  const before = puts(calls);
  dlgButton(ids, "Remove person").onclick();
  assert(ids.editor.text.includes("Remove alice?") && focused === dlgButton(ids, "Back"), "no confirmation, or focus not on Back");
  dlgButton(ids, "Back").onclick();
  assert(dlgBox(ids, "5-hour limit ($)")?.value === "55" && focused === dlgButton(ids, "Remove person"), "Back lost the edits");
  dlgButton(ids, "Remove person").onclick();
  await dlgButton(ids, "Remove alice").onclick();
  assert(cfg.users.length === 0 && !ids.editor.open && ids.msg.textContent === "alice removed.", "remove failed");
  assert(puts(calls) === before + 1 && focused === button(ids, "+ Add person"), "remove saved the edits too, or focus was lost");
});
await run("Escape, Cancel, close and the backdrop never save", { stored: MK }, async ({ ids, calls }) => {
  const seven = () => ids.out.find(n => n.className === "limit" && n.ariaLabel.startsWith("Change alice's 7d limit"));
  seven().onclick(); dlgBox(ids, "7-day limit ($)").value = "999"; escape(ids);
  assert(!ids.editor.open && focused === seven(), "Escape should close and return focus");
  seven().onclick(); dlgBox(ids, "7-day limit ($)").value = "999"; dlgButton(ids, "Cancel").onclick();
  assert(!ids.editor.open, "Cancel should close");
  seven().onclick(); dlgBox(ids, "7-day limit ($)").value = "999"; inDlg(ids, n => n.ariaLabel === "Close").onclick();
  assert(!ids.editor.open, "the close button should close");
  seven().onclick(); dlgBox(ids, "7-day limit ($)").value = "999";
  ids.editor.listeners.click({ target: ids.editor });
  assert(ids.editor.open, "a backdrop click dropped typed changes");
  ids.editor.listeners.click({ target: dlgBox(ids, "7-day limit ($)") });
  assert(ids.editor.open, "a click inside closed the dialog");
  dlgBox(ids, "7-day limit ($)").value = "";
  ids.editor.listeners.click({ target: ids.editor });
  assert(!ids.editor.open && !ids.editor.children.length, "a backdrop click should close an unchanged dialog and empty it");
  assert(!puts(calls), "something was saved");
});
await run("validate limits and save defaults", { stored: MK }, async ({ api, cfg, calls }) => {
  for (const bad of [{ limit_5h: -1 }, { limit_7d: -1 }, { max_concurrent: -1 }, { rpm: -1 }, { rpm: 1.5 }, { fable_limit_5h: -1 }, { fable_limit_7d: "x" }]) await api.saveDefaults(bad);
  assert(!calls.some(c => c.method === "PUT"), "invalid defaults saved");
  await api.saveDefaults({ limit_5h: "1.25", limit_7d: "10", max_concurrent: "0", rpm: "5", fable_limit_5h: "2.5" });
  assert(cfg.limit_5h === 1.25 && cfg.limit_7d === 10 && cfg.max_concurrent === 0 && cfg.rpm === 5 && cfg.fable_limit_5h === 2.5 && !("fable" in cfg), "defaults not saved");
});
const limitButton = (ids, label) => ids.out.find(n => n.tagName === "button" && n.className === "limit" && n.ariaLabel.startsWith(label));
await run("a dollar limit opens the dialog at that limit", { stored: MK }, async ({ ids, cfg, calls }) => {
  const five = limitButton(ids, "Change alice's 5h limit");
  assert(five?.textContent === "of $40" && five.ariaLabel === "Change alice's 5h limit, now $40" && five.ariaHasPopup === "dialog", "5h button " + five?.textContent);
  five.onclick();
  const box = () => dlgBox(ids, "5-hour limit ($)");
  assert(ids.editor.open && ids.editor.text.includes("Edit alice") && focused === box(), "dialog not open at the 5h box");
  assert(!box().value && box().placeholder === "Team default", "a limit alice inherits should start empty");
  assert(ids.editor.text.includes("Team default: $40") && ids.editor.text.includes("Team default: $400") && ids.editor.text.includes("Team default: no limit"), "team defaults not shown");
  await submit(ids);
  assert(!puts(calls) && !ids.editor.open, "an unchanged form saved or stayed open");

  limitButton(ids, "Change alice's 5h limit").onclick();
  box().value = "120";
  await submit(ids);
  assert(cfg.users[0].limit_5h === 120 && cfg.limit_5h === 40, "own limit not saved: " + JSON.stringify(cfg.users[0]));
  assert(!["limit_7d", "max_concurrent", "rpm", "disabled"].some(f => f in cfg.users[0]), "untouched limits got overrides: " + JSON.stringify(cfg.users[0]));
  assert(ids.msg.className === "ok" && ids.msg.textContent === "Saved alice." && !ids.editor.open, "message: " + ids.msg.textContent);
  assert(focused === limitButton(ids, "Change alice's 5h limit"), "focus did not go back to the redrawn limit");

  limitButton(ids, "Change alice's 5h limit").onclick();
  assert(box().value === 120, "box should show alice's own limit");
  box().value = "";
  await submit(ids);
  assert(!("limit_5h" in cfg.users[0]), "clearing did not restore the team default");

  limitButton(ids, "Change alice's 5h limit").onclick();
  box().value = "40";
  await submit(ids);
  assert(cfg.users[0].limit_5h === 40, "an own limit equal to the default should stay alice's own");

  const before = puts(calls);
  limitButton(ids, "Change alice's 7d limit").onclick();
  const seven = () => dlgBox(ids, "7-day limit ($)");
  assert(focused === seven(), "the 7d limit should open at the 7d box");
  seven().value = "-5";
  await submit(ids);
  assert(puts(calls) === before && ids.editor.open && dlgError(ids, "7-day limit ($)") === "Enter an amount, 0 or more.", "negative saved");
  assert(seven().value === "-5", "a refused amount should stay in the box to fix");
  seven().value = "0";
  await submit(ids);
  assert(cfg.users[0].limit_7d === 0 && dlgError(ids, "7-day limit ($)") === undefined, "zero should mean no limit for alice");
});
await run("a failed save keeps the dialog open for another try", { stored: MK, putStatus: 500 }, async ({ ids }) => {
  limitButton(ids, "Change alice's 5h limit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "75";
  await submit(ids);
  assert(ids.editor.open && alertText(ids).startsWith("Save failed: HTTP 500") && !ids.msg.textContent.includes("Save failed"), "alert: " + alertText(ids));
  assert(dlgBox(ids, "5-hour limit ($)").value === "75" && !inDlg(ids, n => n.tagName === "fieldset").disabled, "edits lost or still locked");
  assert(!dlgButton(ids, "Save").disabled && focused === dlgButton(ids, "Save"), "Save still locked");
});
await run("a conflict keeps the dialog and its edits", { stored: MK, conflict: true }, async ({ ids }) => {
  limitButton(ids, "Change alice's 5h limit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "75";
  await submit(ids);
  assert(ids.editor.open && alertText(ids).includes("changed somewhere else") && dlgBox(ids, "5-hour limit ($)").value === "75", "alert: " + alertText(ids));
});
// After a conflict the page has the new config, and the dialog still shows the
// old limits. The next Save must not write those back.
await run("a save leaves limits that changed somewhere else alone", { stored: MK }, async ({ ids, cfg, calls }) => {
  button(ids, "Edit").onclick();
  Object.assign(cfg.users[0], { limit_7d: 500, disabled: true });
  dlgBox(ids, "5-hour limit ($)").value = "60";
  await submit(ids);
  const [alice] = cfg.users;
  assert(alice.limit_5h === 60 && alice.limit_7d === 500 && alice.disabled, "alice: " + JSON.stringify({ ...alice, key: "" }));
  button(ids, "Defaults").onclick();
  Object.assign(cfg, { limit_7d: 800, fable: false });
  dlgBox(ids, "5-hour limit ($)").value = "50";
  await submit(ids);
  const sent = JSON.parse(calls.findLast(c => c.method === "PUT").body);
  assert(sent.limit_5h === 50 && sent.limit_7d === 800 && sent.fable === false, "defaults: " + JSON.stringify({ ...sent, users: 0 }));
});
await run("a second Save or Escape while saving does nothing", { stored: MK }, async ({ ids, calls }) => {
  button(ids, "Edit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "75";
  const first = submit(ids), second = submit(ids);
  assert(dlgButton(ids, "Saving...")?.disabled, "Save not locked while saving");
  escape(ids);
  assert(ids.editor.open, "Escape closed the dialog mid-save");
  await first; await second;
  assert(puts(calls) === 1 && !ids.editor.open, "saved twice, or stayed open");
});
await run("a refresh that is due waits while the dialog is open", { stored: MK }, async ({ ids, calls, pass }) => {
  const before = calls.length;
  limitButton(ids, "Change alice's 5h limit").onclick();
  await pass(25 * MINUTE);
  assert(calls.length === before && ids.editor.open && timer(ids) === "Refresh due", "refreshed under the dialog, or " + timer(ids));
  dlgButton(ids, "Cancel").onclick();
  await pass(1000);
  assert(calls.length === before + 2 && timer(ids) === "Next refresh in 10:00", "refresh did not follow Cancel: " + timer(ids));
});
await run("turn Fable off for one person and give them a Fable limit", { stored: MK }, async ({ ids, cfg }) => {
  const fable = () => dlgCheck(ids, "Fable allowed");
  button(ids, "Edit").onclick();
  assert(fable()?.checked === true && ids.editor.text.includes("Team default: on."), "Fable should start on, following the team");
  fable().checked = false;
  dlgBox(ids, "Fable 7-day limit ($)").value = "30";
  await submit(ids);
  assert(cfg.users[0].fable === false && cfg.users[0].fable_limit_7d === 30 && !("fable_limit_5h" in cfg.users[0]), "not saved: " + JSON.stringify(cfg.users[0]));

  button(ids, "Edit").onclick();
  assert(fable().checked === false, "dialog lost Fable off");
  dlgBox(ids, "5-hour limit ($)").value = "50";
  await submit(ids);
  assert(cfg.users[0].fable === false && cfg.users[0].limit_5h === 50, "an unrelated save changed Fable");

  button(ids, "Edit").onclick();
  fable().checked = true;
  await submit(ids);
  assert(!("fable" in cfg.users[0]), "back on, alice should follow the team default again");

  cfg.fable = false;
  button(ids, "Edit").onclick();
  assert(fable().checked === false && ids.editor.text.includes("Team default: off."), "team default off not shown");
  fable().checked = true;
  await submit(ids);
  assert(cfg.users[0].fable === true, "Fable on against the team default should be alice's own");
});
await run("Fable switch and limits in the team defaults", { stored: MK }, async ({ ids, cfg, calls }) => {
  button(ids, "Defaults").onclick();
  const fable = () => dlgCheck(ids, "Fable allowed");
  assert(fable().checked === true && !dlgBox(ids, "Fable 5-hour limit ($)").value, "defaults should start with Fable on and no Fable limit");
  fable().checked = false;
  dlgBox(ids, "Fable 5-hour limit ($)").value = "10";
  await submit(ids);
  assert(cfg.fable === false && cfg.fable_limit_5h === 10 && cfg.limit_5h === 40, "not saved: " + JSON.stringify(cfg));
  button(ids, "Defaults").onclick();
  assert(fable().checked === false, "defaults lost Fable off");
  fable().checked = true;
  await submit(ids);
  // The fake PUT merges into cfg, so check what the page sent.
  assert(!("fable" in JSON.parse(calls.filter(c => c.method === "PUT").at(-1).body)), "Fable on should drop the setting, which defaults to on");
});
const fableUser = { ...seriesUser("alice", 1), fable: true, fable_spend_5h: 9, fable_limit_5h: 10, fable_spend_7d: 0, fable_limit_7d: 0 };
await run("a person's row shows Fable spend against its limit", { stored: MK, users: [fableUser, { ...seriesUser("bob", 1), fable: false }] }, async ({ ids }) => {
  const b = limitButton(ids, "Change alice's Fable 5h limit");
  assert(b?.textContent === "of $10", "Fable 5h limit button: " + b?.textContent);
  const lines = [];
  ids.out.find(n => { if (n.className === "fable") lines.push(n.text); return false; });
  assert(lines.length === 1 && lines[0].startsWith("Fable $9.00 of $10"), "Fable lines: " + JSON.stringify(lines));
  assert(ids.out.text.includes("Fable near limit") && ids.out.text.includes("Fable off"), "Fable states missing");
  b.onclick();
  assert(focused === dlgBox(ids, "Fable 5-hour limit ($)"), "the Fable limit should open at its box");
});
await run("Fable at its limit is flagged without blocking the person", { stored: MK, users: [{ ...fableUser, fable_spend_5h: 10, fable_blocked_until: new Date(Date.now() + 3600e3).toISOString() }] }, async ({ ids, api }) => {
  assert(ids.out.text.includes("Fable at limit until") && ids.out.text.includes("1 at Fable limit"), "Fable limit not flagged");
  assert(api.stateOf({ ...fableUser, spend_5h: 1, limit_5h: 100 }).text === "OK", "the Fable limit should not change the main status");
});
await run("a teammate sees their Fable limit", { stored: undefined, me: { as_of_ms: 1700000250000, costs_15m: Array(97).fill(0), requests_15m: Array(97).fill(0), series_end_ms: 1700000400000, bucket_seconds: 600,
  series: Array(31).fill({ cost: 0, requests: 0 }), name: "zoe", spend_5h: 4, limit_5h: 40, spend_7d: 4, limit_7d: 400, requests_7d: 1, running: 0, setup: {},
  fable: true, fable_spend_5h: 4, fable_limit_5h: 5, fable_spend_7d: 4, fable_limit_7d: 0 } }, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush(); await flush();
  const t = ids.out.text;
  assert(t.includes("Fable $4.00 of $5") && t.includes("Fable $4.00 · no limit") && t.includes("Fable near limit"), "teammate Fable view: " + t.slice(0, 400));
});
await run("team defaults in the dialog", { stored: MK }, async ({ ids, cfg, calls }) => {
  button(ids, "Defaults").onclick();
  const rpm = () => dlgBox(ids, "Requests per minute");
  assert(ids.editor.text.includes("Team defaults") && dlgBox(ids, "5-hour limit ($)").value === 40 && dlgBox(ids, "7-day limit ($)").value === 400 && !rpm().value, "defaults not filled");
  assert(focused === dlgBox(ids, "5-hour limit ($)"), "focus");
  rpm().value = "1.5";
  await submit(ids);
  assert(!puts(calls) && dlgError(ids, "Requests per minute") === "Enter a whole number, 0 or more.", "a fraction was accepted");
  rpm().value = "5";
  await submit(ids);
  assert(cfg.rpm === 5 && cfg.limit_5h === 40 && !ids.editor.open && ids.msg.textContent === "Defaults saved.", "defaults not saved");
  assert(focused === button(ids, "Defaults"), "focus did not go back to Defaults");
});
const keyLink = (ids, name) => ids.out.find(n => n.tagName === "button" && n.ariaLabel === "API key for " + name);
await run("add a person from the dialog", { stored: MK }, async ({ ids, calls }) => {
  button(ids, "+ Add person").onclick();
  const name = () => dlgBox(ids, "Name");
  assert(focused === name(), "name not focused");
  await submit(ids);
  assert(ids.editor.open && dlgError(ids, "Name") === "Enter a name." && !puts(calls), "empty name");
  name().value = "John Doe";
  await submit(ids);
  assert(ids.editor.open && alertText(ids).includes("letters") && !puts(calls), "bad name: " + alertText(ids));
  name().value = "sam";
  await submit(ids);
  assert(!ids.editor.open && ids.out.text.includes("Added sam") && focused?.className === "card newkey", "person not added, or focus not on the new key");
  assert(keyLink(ids, "sam"), "no API key link for newly added person");
});
await run("an admin opens a person's API key again", { stored: MK }, async ({ ids, calls, copied }) => {
  const link = keyLink(ids, "alice");
  assert(link?.text === "API key" && link.className === "link" && link.ariaHasPopup === "dialog", "no API key link in alice's row");
  link.onclick();
  const t = ids.editor.text, k = "k".repeat(30);
  assert(ids.editor.open && t.includes("API key for alice") && t.split(k).length === 2, "key dialog: " + t.slice(0, 120));
  assert(!/curl|powershell|setup/i.test(t), "setup commands in the key dialog");
  assert(!t.includes("turned off"), "an enabled key got the warning");
  assert(focused?.ariaLabel === "Copy alice's API key", "focus should start on the copy button, got " + focused?.ariaLabel);
  await focused.onclick();
  assert(copied.at(-1) === k, "copied " + copied.at(-1));
  assert(!dlgButton(ids, "Cancel") && dlgButton(ids, "Done"), "a dialog with nothing to save should only have Done");
  await submit(ids);
  assert(!ids.editor.open && focused === keyLink(ids, "alice"), "Done should close and return focus to the link");
  button(ids, "Edit").onclick();
  assert(dlgButton(ids, "Cancel"), "the edit dialog lost Cancel");
  assert(!puts(calls), "showing a key saved something");
});
await run("a turned-off API key warns first", { stored: MK }, async ({ ids, cfg, api }) => {
  cfg.users[0].disabled = true;
  await api.refresh();
  keyLink(ids, "alice").onclick();
  assert(ids.editor.text.includes("alice's key is turned off, so it won't work until you turn it on in Edit."), "no warning for a turned-off key");
});
// Burn-up charts. A steady $1 an hour for 7 days adds up to $168.
const HR = 3600000, T0 = 1700002800000;
const burner = (name, extra = {}) => ({ ...seriesUser(name, 1), as_of_ms: T0, costs_1h: [0, ...Array(168).fill(1)], costs_15m: [0, ...Array(96).fill(.25)],
  rolling_5h: Array(97).fill(5), spend_5h: 5, spend_7d: 168, limit_5h: 10, limit_7d: 336, dollars_per_hour: 1, ...extra });
const burnOf = ids => ids.out.find(n => n.className === "burn");
const inBurn = (ids, pred) => burnOf(ids).find(pred);
const burnButton = (ids, label) => inBurn(ids, n => n.tagName === "button" && (n.ariaLabel || n.text) === label);
const pickOf = (ids, name) => inBurn(ids, n => n.className === "pick" && n.find(c => c.className === "who").children[1].own === name);
// What a text with a moment in it says now.
const said = m => m.say ? m.say(m.at, Date.now()) : m;
const paths = ids => { const out = []; burnOf(ids).find(n => { if (n.tagName === "path" && String(n.class).startsWith("ln")) out.push(n); return false; }); return out; };

await run("burn-up shows each person against their 7-day limit", { stored: MK, sized: Sized, users: [
  burner("alice"),
  burner("bob", { costs_1h: [0, ...Array(144).fill(1), ...Array(24).fill(4)], spend_7d: 240 }),
  burner("carol", { limit_7d: 0 }), burner("dave", { disabled: true }),
] }, async ({ ids }) => {
  assert(pickOf(ids, "alice").text.includes("$168.00 of $336, 50% in 7 days at this pace"), "steady: " + pickOf(ids, "alice").text);
  // Bob nets $3 an hour while $1 hours drop out, so $96 of room lasts 32 hours.
  const at = weekdayTime(T0 + 32 * HR);
  assert(pickOf(ids, "bob").text.includes("reaches the limit " + at), "want " + at + ": " + pickOf(ids, "bob").text);
  assert(burnOf(ids).text.includes("Not shown: carol (no 7-day limit), dave (disabled)."), "missing people not named");
  assert(paths(ids).length === 4, "want a solid and a dashed line for two people, got " + paths(ids).length);
  assert(!paths(ids).some(p => /NaN|undefined|Infinity/.test(p.d)), "broken path");
  burnButton(ids, "Dollars").onclick();
  assert(pickOf(ids, "carol") && burnOf(ids).text.includes("Not shown: dave (disabled)."), "dollars should show people without a limit");
});
await run("burn-up hover, pin and keys read a moment, and a refresh keeps the pin", { stored: MK, sized: Sized, users: [burner("alice"), burner("bob", { limit_7d: 672 })] }, async ({ ids, api }) => {
  const box = () => inBurn(ids, n => n.className === "tc-box"), tip = () => inBurn(ids, n => n.className === "tip");
  const press = key => box().onkeydown({ key, preventDefault() {} });
  assert(tip().hidden, "tooltip open at the start");
  press("Enter");
  assert(!tip().hidden && /^\w+.*now50%\$168.00 alice25%\$168.00 bobPinned$/.test(tip().text), "at now: " + tip().text);
  await api.refresh();
  assert(!tip().hidden && tip().text.includes("Pinned"), "refresh lost the pin");
  press("Escape");
  assert(tip().hidden, "Escape should close it");
  press("End");
  assert(tip().text.includes("at this pace") && tip().text.includes("50%"), "end: " + tip().text);
  press("+");
  assert(!inBurn(ids, n => n.text === "Reset zoom").hidden, "+ should zoom in");
  press("0");
  assert(inBurn(ids, n => n.text === "Reset zoom").hidden, "0 should reset the zoom");
  pickOf(ids, "bob").onclick();
  const [a, , b] = paths(ids);
  assert(a.opacity === "0.16" && b.opacity === "1" && pickOf(ids, "bob")["aria-pressed"] === "true", "picking bob: " + a.opacity + " " + b.opacity);
  pickOf(ids, "bob").onclick();
  assert(paths(ids).every(p => p.opacity === "1") && pickOf(ids, "bob")["aria-pressed"] === "false", "a second click should bring everyone back");
});
await run("the burn-up cards stay scrolled through a pick, a toggle and a refresh", { stored: MK, sized: Sized, users: [burner("alice"), burner("bob")] }, async ({ ids, api }) => {
  const row = () => inBurn(ids, n => n.className === "picks");
  row().scrollLeft = 120;
  row().onscroll({ currentTarget: row() });
  pickOf(ids, "bob").onclick();
  assert(row().scrollLeft === 120, "a pick moved the row to " + row().scrollLeft);
  burnButton(ids, "5-hour limit").onclick();
  assert(row().scrollLeft === 120, "a toggle moved the row to " + row().scrollLeft);
  await api.refresh();
  assert(row().scrollLeft === 120, "a refresh moved the row to " + row().scrollLeft);
});
await run("burn-up over 5 hours uses the plugin's projection, and a blocked person sees what comes back", { stored: MK, sized: Sized, users: [
  burner("alice", { projected_5h_ms: T0 + 2 * HR }),
  // $0.50 every quarter of an hour is $10 in 5 hours, all of the limit.
  burner("bob", { spend_5h: 10, costs_15m: [0, ...Array(96).fill(.5)], rolling_5h: Array(97).fill(10), blocked_until: new Date(T0 + HR / 4).toISOString(), dollars_per_hour: 0 }),
] }, async ({ ids }) => {
  burnButton(ids, "5-hour limit").onclick();
  assert(pickOf(ids, "alice").text.includes("$5.00 of $10, reaches the limit around " + brief(T0 + 2 * HR)), pickOf(ids, "alice").text);
  // An hour after the first request fits again, five quarters of an hour are out of the 5 hours.
  assert(pickOf(ids, "bob").text.includes("$10.00 of $10, $2.50 free by " + brief(T0 + 5 * HR / 4)), pickOf(ids, "bob").text);
  burnButton(ids, "7-day limit").onclick();
  assert(pickOf(ids, "bob").text.includes("$2.50 of the 5h limit free by "), "beside the 7-day numbers: " + pickOf(ids, "bob").text);
  burnButton(ids, "5-hour limit").onclick();
  assert(paths(ids).length === 4 && paths(ids)[3].class === "ln dash", "a blocked person should have the dashed line of what comes back");
  burnButton(ids, "Table").onclick();
  const t = burnOf(ids).text;
  assert(t.includes("(at this pace)") && t.includes("At limit"), "table: " + t.slice(0, 200));
});
await run("someone at a limit reads what comes back, not a pace", { me: burner("zoe", { blocked_until: new Date(T0 + HR).toISOString(), dollars_per_hour: 0 }) }, async ({ ids }) => {
  await signIn(ids, "sk-team-abc");
  press(burnOf(ids), "End");
  assert(shown(burnOf(ids)).includes("Without new use") && !/pace of/.test(shown(burnOf(ids))) && says(burnOf(ids)).includes(", without new use, "), "burn-up: " + shown(burnOf(ids)));
  burnButton(ids, "Table").onclick();
  assert(burnOf(ids).text.includes("(without new use)") && !burnOf(ids).text.includes("(at this pace)"), "the table");
});
await run("different limits show in dollars, and use far above a limit isn't cut off", { stored: MK, users: [burner("alice"), burner("bob", { limit_7d: 100 })] }, async ({ ids }) => {
  const limits = () => all(drawing(burnOf(ids)), n => n.class === "limit own"), marks = () => all(drawing(burnOf(ids)), n => n.tagName === "text" && /limit/.test(n.text));
  // bob used $168 of $100, so the axis goes to a round number above that.
  assert(texts(burnOf(ids)).includes("200%") && !texts(burnOf(ids)).includes("112%"), "percent axis: " + texts(burnOf(ids)));
  burnButton(ids, "Dollars").onclick();
  assert(!shown(burnOf(ids)).includes("Even pace"), "a key for a line that isn't there");
  assert(limits().length === 2 && marks().map(n => n.text).sort().join() === "alice's limit, $336,bob's limit, $100", "limits: " + marks().map(n => n.text));
  pickOf(ids, "bob").onclick();
  const whole = marks().filter(n => n.parent.opacity === "1").map(n => n.text);
  assert(whole.join() === "bob's limit, $100", "bob's whole line shows, and nobody else's: " + whole);
});
await run("the person picker applies to the whole page, and the view outlives it", { stored: MK, users: [burner("alice"), burner("bob")] }, async ({ ids, store }) => {
  const picker = pickerOf(ids);
  picker.value = "bob"; picker.onchange();
  const [a, , b] = paths(ids);
  assert(a.opacity === "0.16" && b.opacity === "1" && pickOf(ids, "bob")["aria-pressed"] === "true", "bob's line: " + a.opacity + " " + b.opacity);
  clickOn(inTime(ids, "span:5h")); burnButton(ids, "Dollars").onclick(); burnButton(ids, "5-hour limit").onclick();
  assert(store["fairshare-view"] === '{"person":"bob","span":"5h","limit":"5h","unit":"usd"}', "kept: " + store["fairshare-view"]);
});
await run("a kept view is back after a reload", { stored: MK, users: [burner("alice"), burner("bob")], prefs: { "fairshare-view": '{"person":"bob","span":"5h","limit":"5h","unit":"usd"}' } }, async ({ ids }) => {
  assert(pickerOf(ids).value === "bob" && inTime(ids, "span:5h")["aria-pressed"] === "true" && pickOf(ids, "bob")["aria-pressed"] === "true"
    && burnButton(ids, "Dollars")["aria-pressed"] === "true" && burnButton(ids, "5-hour limit")["aria-pressed"] === "true", "the view is lost");
});
await run("time before the first record is hatched, and isn't taken for zero", { stored: MK, users: [{ ...burner("new", { since_ms: T0 - 30 * HR }), costs_15m: Array(97).fill(0) }, burner("none", { since_ms: 0, costs_15m: Array(97).fill(0) })], top: { since_ms: T0 - 6 * HR } }, async ({ ids }) => {
  const hatched = node => all(drawing(node), n => String(n.fill).startsWith("url(#stripes") && n.opacity === "0.45");
  assert(hatched(use(ids)).length === 1 && texts(use(ids)).includes("No data before " + weekdayTime(T0 - 6 * HR)), "the team: " + texts(use(ids)));
  press(use(ids), "Home");
  assert(says(use(ids)).endsWith(", No data"), "an hour before the first record: " + says(use(ids)));
  const burn = ids.out.find(n => n.className === "burn");
  assert(hatched(burn).length === 1 && texts(burn).includes("No data before " + shortDate(T0 - 30 * HR)), "the burn-up: " + texts(burn));
  const picker = pickerOf(ids);
  picker.value = "none"; picker.onchange();
  assert(hatched(use(ids)).length === 1 && texts(use(ids)).includes("No requests yet"), "someone without a request: " + texts(use(ids)));
});
await run("burn-up without any limit is in dollars", { stored: MK, sized: Sized, users: [burner("alice", { limit_5h: 0, limit_7d: 0 })] }, async ({ ids }) => {
  const t = burnOf(ids).text;
  assert(t.includes("alice $168.00 · no limit, $168.00 in 7 days at this pace") && !burnButton(ids, "Dollars") && !t.includes("Even pace"), t.slice(0, 200));
  assert(paths(ids).length === 2 && !paths(ids).some(p => /NaN|Infinity/.test(p.d)), "solo line missing or broken");
});
await run("a teammate sees their own burn-up", { sized: Sized, me: burner("zoe") }, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.admin.checked = false;
  ids.signin.listeners.submit({ preventDefault() {} });
  await flush(); await flush();
  assert(burnOf(ids)?.text.includes("zoe $168.00 of $336, 50% in 7 days at this pace"), "teammate burn-up missing");
});
await run("signing out closes the dialog", { stored: MK }, async ({ ids }) => {
  button(ids, "Edit").onclick();
  ids.signout.listeners.click();
  assert(!ids.editor.open && !ids.signin.hidden, "dialog left open after sign-out");
});
await run("a person without a limit shows no limit as the button", { stored: MK, users: [{ ...seriesUser("alice", 1), limit_5h: 0 }] }, async ({ ids }) => {
  const five = limitButton(ids, "Change alice's 5h limit");
  assert(five?.textContent === "no limit" && five.parent.find(n => n.text === " · "), "no limit button " + five?.textContent);
});
await run("teammates cannot click their limits", {}, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  assert(ids.who.textContent === "zoe" && !ids.out.find(n => n.className === "limit"), "teammate got a limit button");
});
await run("limit thresholds and status priority", {}, async ({ api }) => {
  assert(api.level(79.9) === "" && api.level(80) === "warn" && api.level(100) === "full", "thresholds");
  const u = { spend_5h: 8, limit_5h: 10 };
  assert(api.stateOf(u).text === "Near limit" && api.stateOf({ ...u, limit_5h: 0 }).text === "OK", "near limit");
  u.blocked_until = new Date(Date.now() + 1000).toISOString();
  assert(said(api.stateOf(u).text).startsWith("At limit until ") && api.stateOf({ ...u, disabled: true }).text === "Disabled", "blocked or disabled");
});
await run("panel theme and system changes", {}, async ({ env, store, handlers, media }) => {
  const current = () => env.document.documentElement["data-theme"];
  for (const theme of ["dark", "white", "auto"]) {
    store["cli-proxy-theme"] = JSON.stringify({ state: { theme } });
    handlers.storage({ key: "cli-proxy-theme" });
    assert(current() === (theme === "dark" ? "dark" : "light"), "wrong theme " + theme);
  }
  media.matches = true; handlers.change();
  assert(current() === "dark", "OS change ignored");
});
const synced = new Date().toISOString();
const priceData = (over = {}) => ({
  models_dev: { enabled: true, synced_at: synced, models: 312 }, app: { enabled: true, found: true, models: 0 },
  models: [
    { model: "claude-opus-5-5", source: "models.dev", input: 4, output: 20, cache_read: 0.2, cache_write: 5, requests_7d: 9 },
    { model: "gemini-4-hydrogen-high", source: "app", input: 1.5, output: 7.5, cache_read: 0.075, cache_write: 1.5, requests_7d: 4 },
    { model: "mystery-model", source: "fallback", input: 1, output: 5, cache_read: 0.1, cache_write: 1.25, requests_7d: 1 },
  ], ...over });
await run("model prices show each source after the people list", { stored: MK, prices: priceData() }, async ({ ids }) => {
  const t = ids.out.text;
  for (const want of ["Model prices", "per million tokens", "Prices from models.dev, downloaded ", "EasyCLIProxyAPI's price table is empty.",
    "1 model has no price and costs $1 input and $5 output per million tokens until models.dev lists it: mystery-model",
    "$4 in, $20 out, $0.20 cache read, $5 cache write", "$1.50 in, $7.50 out, $0.075 cache read, $1.50 cache write", "EasyCLIProxyAPI", "No price found"])
    assert(t.includes(want), "missing " + want);
  const kids = ids.out.children, heading = kids.findIndex(n => n.text.startsWith("Model prices"));
  assert(heading > kids.findIndex(n => n.className === "people") && heading === kids.length - 1, "prices not after the people list");
  assert(ids.out.find(n => n.text === "No price found").className === "warn", "fallback not flagged");
});
await run("a page inside the Management Center leaves room for its floating buttons", { stored: MK, framed: true }, async ({ env }) => {
  assert(env.document.documentElement["data-embedded"] === "", "framed page not marked");
});
await run("a page opened on its own keeps its normal top", { stored: MK }, async ({ env }) => {
  assert(!("data-embedded" in env.document.documentElement), "unframed page marked as embedded");
});
await run("model prices start closed and flag problems in the summary", { stored: MK, prices: priceData() }, async ({ ids }) => {
  const box = ids.out.find(n => n.tagName === "details" && n.className === "pricebox");
  assert(box && !box.open, "price list should start closed");
  const summary = box.children[0];
  assert(summary.tagName === "summary" && summary.text.startsWith("Model prices") && summary.text.includes("3 models, per million tokens"), "summary " + summary.text);
  assert(summary.find(n => n.className === "warn")?.text === "1 without a price", "problem hidden while closed");
});
await run("opening model prices survives a refresh and the next visit", { stored: MK, prices: priceData({ models: priceData().models.slice(0, 1) }) }, async ({ ids, api, store }) => {
  const box = () => ids.out.find(n => n.className === "pricebox");
  assert(!box().children[0].find(n => n.className === "warn") && box().children[0].text.includes("1 model, per"), "single model summary");
  box().open = true; box().ontoggle();
  assert(store["fairshare-prices-open"] === "1", "choice not saved");
  await api.refresh();
  assert(box().open === true, "closed again after a refresh");
  box().open = false; box().ontoggle();
  assert(store["fairshare-prices-open"] === "0", "closing not saved");
});
await run("a saved open choice opens model prices on load", { stored: MK, prices: priceData(), prefs: { "fairshare-prices-open": "1" } }, async ({ ids }) => {
  assert(ids.out.find(n => n.className === "pricebox").open === true, "saved choice ignored");
});
await run("download and app table problems show while closed", { stored: MK, prices: priceData({
  models_dev: { enabled: true, models: 0, error: "models.dev: HTTP 502" }, app: { enabled: true, found: true, models: 0, error: "locked" }, models: [] }) }, async ({ ids }) => {
  const summary = ids.out.find(n => n.className === "pricebox").children[0];
  assert(summary.text.includes("0 models") && summary.find(n => n.className === "warn").text === "download failed, app table unreadable", "summary " + summary.text);
});
await run("price errors, empty prices and missing app table", { stored: MK, prices: priceData({
  models_dev: { enabled: true, models: 0, error: "models.dev: HTTP 502" }, app: { enabled: true, found: false, models: 0 }, models: [] }) }, async ({ ids }) => {
  const t = ids.out.text;
  for (const want of ["Prices from models.dev have not been downloaded yet.", "The last models.dev download failed: models.dev: HTTP 502",
    "EasyCLIProxyAPI's price table was not found on this computer.", "No requests in the last 7 days."])
    assert(t.includes(want), "missing " + want);
});
await run("price sync off, app prices in use, and no prices for teammates", { stored: MK, prices: priceData({
  models_dev: { enabled: false, models: 0 }, app: { enabled: true, found: true, models: 1, error: "EasyCLIProxyAPI's price table could not be read" } }) }, async ({ ids }) => {
  const t = ids.out.text;
  assert(t.includes("Downloading prices from models.dev is off.") && t.includes("EasyCLIProxyAPI's price table sets 1 model.") &&
    t.includes("could not be read"), "status lines");
});
await run("teammates never see model prices", { prices: priceData() }, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  assert(ids.who.textContent === "zoe" && !ids.out.text.includes("Model prices"), "teammate saw prices");
});
await run("older plugin responses without prices still render", { stored: MK }, async ({ ids }) => {
  assert(ids.out.text.includes("People") && !ids.out.text.includes("Model prices"), "prices section without data");
});

// ---------- what the dollars are ----------
const eyes = node => all(node, n => n.className === "eye");
const popOf = eye => eye.parent.find(n => n.className === "pop");
await run("the dollars read as use at API prices, not as money spent", { stored: MK, users: [burner("alice"), burner("bob")], sized: Sized }, async ({ ids }) => {
  assert(shown(totals(ids)).startsWith("Use at API pricesLast 24 hours$") && shown(totals(ids)).includes("Toward the 5-hour limit$10.00"), "totals: " + shown(totals(ids)));
  for (const view of ["day", "4h", "5h"]) {
    clickOn(inTime(ids, "span:" + view));
    assert(!/spen[dt]/i.test(shown(ids.out)) && shown(ids.out).includes("Use at API prices"), view + " still says spend");
  }
  assert(shown(burnOf(ids)).includes("Used since 7 days ago, at API prices"), "burn-up key");
  burnButton(ids, "5-hour limit").onclick();
  assert(shown(burnOf(ids)).includes("Used in the 5 hours before, at API prices"), "5h burn-up key");
});
await run("an eye button explains API prices on focus, hover and tap", { stored: MK, users: team }, async ({ ids }) => {
  const eye = eyes(totals(ids))[0], pop = popOf(eye), box = eye.parent;
  assert(eye.tagName === "button" && eye.type === "button" && eye.ariaLabel === "About API prices" && eye["aria-describedby"] === pop.id && pop.role === "tooltip", "not reachable by keyboard or screen reader");
  assert(pop.text === "What this use would cost at the providers' pay-per-token prices. The team pays for subscriptions instead.", "words: " + pop.text);
  eye.onclick();
  assert(box.className === "about open", "a tap should open it");
  eye.onclick();
  assert(box.className === "about", "a second tap should close it");
  eye.onclick(); eye.onblur();
  assert(box.className === "about", "leaving it should close it");
  const css = src.slice(0, src.indexOf("</style>"));
  assert(css.includes(".eye:focus-visible + .pop, .about.open .pop { display: block; }") && css.includes(".about:hover .pop { display: block; }"), "focus or hover rule missing");
  const ids_ = all(ids.out, n => n.className === "pop").map(n => n.id);
  assert(new Set(ids_).size === ids_.length, "two explanations share an id");
});
await run("an explanation near the right edge moves left to fit a phone", { stored: MK, users: team }, async ({ ids, env }) => {
  env.document.documentElement.clientWidth = 390;
  const eye = eyes(totals(ids))[0], pop = popOf(eye);
  pop.getBoundingClientRect = () => ({ left: 200, right: 520 });
  eye.onfocus();
  assert(pop.style.cssText === "left:-144px", "placed at " + pop.style.cssText);
  pop.getBoundingClientRect = () => ({ left: 20, right: 340 });
  eye.onfocus();
  assert(pop.style.cssText === "", "moved without a reason");
});
await run("the pace explanation is behind an eye, not in a hover title", { stored: MK, users: team }, async ({ ids }) => {
  const heading = ids.out.find(n => n.className === "columns labels");
  assert(eyes(heading).length === 1 && popOf(eyes(heading)[0]).text.includes("last 60 minutes") && popOf(eyes(heading)[0]).text.includes("15 minutes"), "no eye in the heading");
  assert(all(ids.out, n => n.className === "pace").every(n => !n.title && eyes(n).length === 1), "hover title left, or no eye for phones");
});

// ---------- subscriptions ----------
const NOW = team[0].as_of_ms, DAYS = 86400000;
const paidBox = ids => ids.out.find(n => /^paid( unset)?$/.test(n.className));
const month = { cost_30d: 1040, cost_30d_from_ms: NOW - 30 * DAYS + 5 * 3600000, subscriptions_per_month: 200, accounts: { complete_since_ms: NOW - 31 * DAYS } };
await run("admins see how many times over the subscriptions were used", { stored: MK, users: team, top: month }, async ({ ids }) => {
  const box = paidBox(ids), widths = all(box, n => n.tagName === "i").map(n => n.style);
  assert(box.find(n => n.tagName === "strong").text === "5.2x", "multiple: " + shown(box));
  assert(shown(box) === "5.2xwhat the subscriptions costSubscriptions, $200 a monthUsed in the last 30 days, $1,040.00 at API prices", shown(box));
  assert(widths.length === 2 && widths[0].startsWith("--k:var(--volume);width:19.2") && widths[1].endsWith("width:100%"), "bars: " + widths.join(" | "));
  const picker = pickerOf(ids);
  picker.value = "alice"; picker.onchange();
  assert(!paidBox(ids), "one person compared with the team's subscriptions");
  picker.value = ""; picker.onchange();
  assert(paidBox(ids), "comparison did not come back");
});
await run("no multiple before there are 30 days of history", { stored: MK, users: team,
  top: { ...month, cost_30d_from_ms: NOW - 9 * DAYS, accounts: { complete_since_ms: NOW - 6 * DAYS } } }, async ({ ids }) => {
  const box = paidBox(ids);
  assert(shown(box).includes("Used since " + shortDate(NOW - 9 * DAYS) + ", $1,040.00 at API prices") && !box.find(n => n.tagName === "strong") && !/\dx/.test(shown(box)), shown(box));
  assert(shown(box).startsWith("From " + shortDate(NOW + 24 * DAYS) + " this shows"), "ready date: " + shown(box));
  assert(all(box, n => n.tagName === "i").length === 2, "bars missing");
});
await run("without the start of the records, the first request decides", { stored: MK, users: team, top: { ...month, accounts: undefined } }, async ({ ids }) => {
  assert(shown(paidBox(ids)).includes("Used since ") && !paidBox(ids).find(n => n.tagName === "strong"), shown(paidBox(ids)));
});
const unset = { ...month, subscriptions_per_month: 0 };
await run("a missing subscription cost is added in the team defaults", { stored: MK, users: team, top: unset }, async ({ ids, cfg, calls }) => {
  const add = button(ids, "Add what the subscriptions cost"), box = () => dlgBox(ids, "Subscriptions ($ a month)");
  assert(add && paidBox(ids).className === "paid unset" && !paidBox(ids).find(n => n.tagName === "strong"), "no button");
  add.onclick();
  assert(ids.editor.open && ids.editor.text.includes("Team defaults") && focused === box() && !box().value, "dialog not open at the box");
  box().value = "-1";
  await submit(ids);
  assert(!puts(calls) && dlgError(ids, "Subscriptions ($ a month)") === "Enter an amount, 0 or more.", "negative cost saved");
  box().value = "199.5";
  unset.subscriptions_per_month = 199.5;
  await submit(ids);
  assert(cfg.subscriptions_per_month === 199.5 && cfg.limit_5h === 40 && !ids.editor.open, "not saved: " + JSON.stringify(cfg));
  assert(shown(paidBox(ids)).includes("Subscriptions, $199.50 a month") && focused === button(ids, "Defaults"), "comparison missing, or focus lost with the button");
  button(ids, "Defaults").onclick();
  assert(box().value === 199.5 && focused === dlgBox(ids, "5-hour limit ($)"), "Defaults should show the saved cost and start at the first box");
  box().value = "";
  await submit(ids);
  assert(!("subscriptions_per_month" in JSON.parse(calls.filter(c => c.method === "PUT").at(-1).body)), "an emptied box should drop the setting");
});

// ---------- caching ----------
const savedBox = node => node.find(n => n.className === "saved");
const parts = bar => bar.find(n => n.className === "split").children;
const grow = i => Math.round(i.style.flexGrow * 1e6) / 1e6;
await run("caching savings show for the team and for one person", { stored: MK, users: [{ ...team[0], caching_saved_7d: 150 }, team[1]],
  past: q => windowOf(q, [{ name: "alice", cost: 200, caching_saved: 600 }]) }, async ({ ids }) => {
  const box = savedBox(totals(ids));
  assert(shown(box) === "Caching saved $600.00UsedSaved", shown(box));
  // For the team it is about the time shown, as the sum above it.
  assert(parts(box).length === 2 && grow(parts(box)[0]) === 25 && grow(parts(box)[1]) === 75, "split: " + parts(box).map(i => i.style));
  const picker = pickerOf(ids);
  picker.value = "alice"; picker.onchange();
  assert(shown(savedBox(totals(ids))).startsWith("Caching saved $150.00") && grow(parts(savedBox(totals(ids)))[0]) === 25, "alice: " + shown(totals(ids)));
  picker.value = "bob"; picker.onchange();
  assert(!savedBox(totals(ids)), "savings without a number");
});
await run("a teammate sees their own caching savings and models", { me: { ...burner("zoe"), caching_saved_7d: 84, by_model: [{ model: "opus", cost_7d: 126, requests_7d: 3 }, { model: "haiku", cost_7d: 42, requests_7d: 9 }] },
  past: q => windowOf(q, [{ name: "zoe", cost: 24, by_model: [{ model: "opus", cost: 18, requests: 3 }, { model: "haiku", cost: 6, requests: 9 }] }]) }, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush(); await flush();
  const t = shown(ids.out);
  assert(t.includes("Caching saved $84.00") && t.includes("Last 24 hours by modelopus $18.00 75%haiku $6.00 25%"), t.slice(0, 400));
  assert(!t.includes("by person") && !t.includes("Subscriptions"), "team parts on a teammate's page");
});
await run("caching that cost more than it saved is left out", { stored: MK, users: team, top: { caching_saved_7d: -3 } }, async ({ ids }) => {
  assert(!shown(ids.out).includes("Caching saved"), "negative savings shown");
});

// ---------- status ----------
const cardNames = ids => inBurn(ids, n => n.className === "picks").children.map(c => c.find(n => n.className === "who").children[1].own);
const rowOf = (ids, name) => people(ids).find(p => p.find(n => n.tagName === "h3").text === name);
const statusIn = node => node.find(n => /^status /.test(n.className));
const week = { costs_1h: [0, ...Array(144).fill(1), ...Array(24).fill(4)], spend_7d: 240 };
const weekHit = weekdayTime(T0 + 32 * HR);
await run("the status names the first limit a person reaches, everywhere", { stored: MK, sized: Sized, users: [
  burner("calm"), burner("weekly", week), burner("fast", { projected_5h_ms: T0 + 2 * HR }), burner("both", { ...week, projected_5h_ms: T0 + 3 * HR }),
  burner("stuck", { blocked_until: new Date(T0 + HR).toISOString(), projected_5h_ms: T0 + HR }), burner("off", { disabled: true, projected_5h_ms: T0 + HR }),
  burner("close", { limit_5h: 6 }),
] }, async ({ ids }) => {
  const five = h => "5h limit around " + (new Date(T0 + h * HR).toDateString() === new Date(T0).toDateString() ? hm(T0 + h * HR) : weekdayTime(T0 + h * HR));
  const want = { calm: ["ok", "OK"], weekly: ["warn", "7d limit around " + weekHit], fast: ["warn", five(2)], both: ["warn", five(3)], close: ["warn", "Near limit"] };
  for (const [name, [cls, text]] of Object.entries(want)) {
    for (const [where, node] of [["row", rowOf(ids, name)], ["card", pickOf(ids, name)]]) {
      const s = statusIn(node);
      assert(s.className === "status " + cls && s.text === text, name + " " + where + ": " + s.className + " " + s.text);
    }
  }
  assert(statusIn(rowOf(ids, "stuck")).text.startsWith("At limit until") && statusIn(rowOf(ids, "off")).text === "Disabled", "blocked or disabled changed");
  assert(cardNames(ids).join() === "stuck,fast,both,weekly,calm,close", "card order: " + cardNames(ids));
  const flags = ids.out.find(n => n.className === "flags").text;
  assert(flags === "1 at limit3 will reach a limit1 near limit", "flags: " + flags);
  const picker = pickerOf(ids);
  picker.value = "weekly"; picker.onchange();
  assert(statusIn(totals(ids)).text === "7d limit around " + weekHit, "person view: " + statusIn(totals(ids)).text);
  pickOf(ids, "both").onclick();
  assert(pickOf(ids, "both")["aria-pressed"] === "true" && all(burnOf(ids), n => n["aria-pressed"] === "true" && n.className === "pick").length === 1, "a sorted card picks someone else");
});
await run("the 7d limit wins when it comes before the 5h limit", {}, async ({ api }) => {
  const u = burner("a", { ...week, limit_7d: 241, projected_5h_ms: T0 + 4 * HR });
  assert(said(api.stateOf(u).text).startsWith("7d limit "), said(api.stateOf(u).text));
  assert(said(api.stateOf({ ...u, costs_1h: undefined }).text).startsWith("5h limit "), "no hourly costs");
  assert(api.stateOf({ ...u, limit_7d: 0, projected_5h_ms: 0 }).text === "OK", "no limit ahead");
});

// ---------- who and what ----------
const shareOf = (ids, title) => ids.out.find(n => n.tagName === "h3" && n.text === title)?.parent;
const labels = bar => bar.find(n => n.className === "parts").children.map(n => n.text);
await run("the team view splits the time shown by person and by model", { stored: MK, sized: Sized, users: [burner("alice", { spend_7d: 60, order: 0 }), burner("bob", { spend_7d: 120, order: 4 })], top: {
  unlisted: { cost_5h: 5, cost_7d: 20, requests_7d: 4, caching_saved_7d: 0 },
  by_model: [{ model: "small", cost_7d: 1, requests_7d: 90 }, { model: "<img src=x onerror=alert(1)>", cost_7d: 199, requests_7d: 9 }, { model: "free", cost_7d: 0, requests_7d: 2 }] },
  past: q => windowOf(q, [{ name: "bob", cost: 120, by_model: [{ model: "<img src=x onerror=alert(1)>", cost: 119, requests: 9 }, { model: "small", cost: 1, requests: 90 }] }, { name: "alice", cost: 60, by_model: [{ model: "<img src=x onerror=alert(1)>", cost: 60, requests: 9 }] },
    { name: "", listed: false, cost: 20, by_model: [{ model: "<img src=x onerror=alert(1)>", cost: 20, requests: 4 }, { model: "free", cost: 0, requests: 2 }] }]) }, async ({ ids, api }) => {
  const people_ = shareOf(ids, "Last 24 hours by person"), models = shareOf(ids, "Last 24 hours by model");
  assert(labels(people_).join("|") === "bob $120.00 60%|alice $60.00 30%|Keys not on the list $20.00 10%", labels(people_).join("|"));
  assert(labels(models).join("|") === "<img src=x onerror=alert(1)> $199.00 100%|small $1.00 <1%", labels(models).join("|"));
  assert(!ids.out.find(n => n.tagName === "img") && !/innerHTML|insertAdjacentHTML|document\.write/.test(js), "server text could become markup");
  assert(parts(people_).map(grow).join() === "60,30,10", "widths: " + parts(people_).map(grow));
  // Everyone has the color they have in the burn-up, by their place in the config.
  for (const [name, i, color] of [["alice", 1, "--k:var(--c1)"], ["bob", 0, "--k:var(--c2)"]]) assert(parts(people_)[i].style.startsWith(color + ";") && String(pickOf(ids, name).style) === color, "colors differ from the burn-up: " + name);
  assert(shown(totals(ids)).includes("Plus $4.00 by removed people and $1.00 by keys not on the list") && shown(totals(ids)).includes("Plus $15.00 by removed people and $5.00 by keys not on the list"), "the total and the bar disagree: " + shown(totals(ids)));
  const picker = pickerOf(ids);
  picker.value = "alice"; picker.onchange();
  assert(!shareOf(ids, "Last 24 hours by person") && labels(shareOf(ids, "Last 24 hours by model")).join() === "<img src=x onerror=alert(1)> $60.00 100%" && !shown(totals(ids)).includes("not on the list"), "team bars in one person's view");
});
await run("the smallest people and models become Others", { stored: MK, users: Array.from({ length: 10 }, (_, i) => ({ ...seriesUser("p" + i, 1), spend_7d: 100 - i * 10 })), top: {
  by_model: [] }, past: q => windowOf(q, Array.from({ length: 10 }, (_, i) => ({ name: "p" + i, cost: 100 - i * 10, by_model: i < 6 ? [{ model: "m" + i, cost: 10, requests: 1 }] : [] }))) }, async ({ ids }) => {
  assert(labels(shareOf(ids, "Last 24 hours by person")).join("|") === "p0 $100.00 18%|p1 $90.00 16%|p2 $80.00 15%|p3 $70.00 13%|p4 $60.00 11%|p5 $50.00 9%|p6 $40.00 7%|Others $60.00 11%", labels(shareOf(ids, "Last 24 hours by person")).join("|"));
  assert(labels(shareOf(ids, "Last 24 hours by model")).length === 6 && !shareOf(ids, "Last 24 hours by model").text.includes("Others"), "six models all fit");
  const styles = parts(shareOf(ids, "Last 24 hours by model")).map(i => String(i.style));
  assert(new Set(styles).size === 6, "two models look the same: " + styles);
});

// ---------- older plugins ----------
await run("an older plugin's answer hides every new part for admins", { stored: MK, users: team }, async ({ ids }) => {
  const t = shown(ids.out);
  assert(!/Caching saved|by model|not on the list|Subscriptions|a month|Used since|undefined|NaN/.test(t) && !paidBox(ids), "new part without data: " + t.slice(0, 500));
  assert(/^bob \$\S+ 67%\|alice \$\S+ 33%$/.test(labels(shareOf(ids, "Last 24 hours by person")).join("|")), "people need no new field: " + labels(shareOf(ids, "Last 24 hours by person")));
  assert(statusIn(rowOf(ids, "alice")).text === "OK", "status without the hourly costs");
  button(ids, "Defaults").onclick();
  assert(!dlgBox(ids, "Subscriptions ($ a month)") && dlgBox(ids, "5-hour limit ($)"), "a box for a setting the plugin doesn't know");
  await submit(ids);
});
await run("an older plugin's answer hides every new part for teammates", {}, async ({ ids }) => {
  ids.key.value = "sk-team-abc"; ids.signin.listeners.submit({ preventDefault() {} }); await flush();
  const t = shown(ids.out);
  assert(ids.who.textContent === "zoe" && t.includes("Toward the 7-day limit") && !/Caching saved|by model|by person|not on the list|Subscriptions|undefined|NaN/.test(t), t.slice(0, 400));
});
await run("signing out forgets the team's numbers", { stored: MK, users: team, top: { ...month, by_model: [{ model: "opus", cost_7d: 9, requests_7d: 1 }] },
  past: q => q.own ? { status: 404 } : windowOf(q, [{ name: "bob", cost: 9, by_model: [{ model: "opus", cost: 9, requests: 1 }] }]) }, async ({ ids }) => {
  assert(paidBox(ids) && shareOf(ids, "Last 24 hours by model"), "setup");
  ids.signout.listeners.click();
  ids.key.value = "sk-team-abc"; ids.admin.checked = false; ids.signin.listeners.submit({ preventDefault() {} }); await flush(); await flush();
  assert(ids.who.textContent === "zoe" && !paidBox(ids) && !shareOf(ids, "Last 24 hours by model"), "team numbers left for a teammate");
});

// ---------- when the page reads ----------
const USAGE = "/v0/management/fairshare/usage", CONFIG = "/v8/management/config/plugins/configs/fairshare";
const NOON = new Date(2026, 11, 23, 14, 32).getTime();
const kept = store => store["fairshare-last"] && JSON.parse(store["fairshare-last"]);
const answer = (cost = 7, at = NOON) => ({ users: [{ ...seriesUser("alice", 1), order: 1, spend_7d: cost, as_of_ms: at }, { ...seriesUser("bob", 1), order: 0, as_of_ms: at }] });
const copy = (age, extra = {}) => ({ version: VERSION, at: NOON - age, data: answer(7, NOON - age), ...extra });
const chartOf = ids => boxIn(use(ids));

await run("the page reads by itself every 10 minutes and counts down to it", { stored: MK, now: NOON }, async ({ ids, calls, pass, handlers }) => {
  assert(handlers.delay === 1000 && reads(calls) === 1 && ids.updated.textContent === "Updated " + hm(NOON), "start: " + handlers.delay + ", " + ids.updated.textContent);
  assert(timer(ids) === "Next refresh in 10:00" && ids.ring["stroke-dasharray"] === "100.0 100", "start: " + timer(ids));
  await pass(139000);
  assert(timer(ids) === "Next refresh in 7:41" && ids.ring["stroke-dasharray"] === "76.8 100", timer(ids) + ", ring " + ids.ring["stroke-dasharray"]);
  await pass(10 * MINUTE - 139000 - 1000);
  assert(reads(calls) === 1 && timer(ids) === "Next refresh in 0:01", "read early: " + reads(calls) + ", " + timer(ids));
  await pass(1000);
  assert(reads(calls) === 2 && timer(ids) === "Next refresh in 10:00" && ids.updated.textContent === "Updated " + hm(NOON + 10 * MINUTE), "at 10 minutes: " + reads(calls) + ", " + timer(ids));
  await pass(60 * MINUTE);
  assert(reads(calls) === 8, "in the next hour: " + reads(calls));
});
await run("typed keys get the timer and no copy", { now: NOON, last: copy(MINUTE) }, async ({ ids, calls, pass, store }) => {
  assert(!kept(store) && timer(ids) === "" && ids.bar.hidden, "a load without a key kept the copy, or shows a timer");
  for (const [key, admin] of [["sk-team-abc", false], ["typed-admin", true]]) {
    const before = reads(calls);
    await signIn(ids, key, admin);
    assert(timer(ids) === "Next refresh in 10:00" && reads(calls) === before + 1, key + ": " + timer(ids));
    await pass(10 * MINUTE);
    assert(reads(calls) === before + 2 && !("fairshare-last" in store), key + ": " + reads(calls) + " reads, copy " + store["fairshare-last"]);
    ids.signout.listeners.click();
    assert(timer(ids) === "" && ids.next.hidden, "timer on the sign-in form");
  }
  await pass(20 * MINUTE);
  assert(reads(calls) === 4, "read without a key");
});
await run("Refresh reads at once and starts the 10 minutes again", { stored: MK, now: NOON }, async ({ ids, calls, pass, faults }) => {
  await pass(4 * MINUTE);
  let go;
  faults[USAGE] = new Promise(r => { go = r; });
  ids.refresh.listeners.click(); await flush();
  assert(reads(calls) === 2 && timer(ids) === "Refreshing...", "during the read: " + timer(ids));
  ids.refresh.listeners.click(); await pass(2000);
  assert(reads(calls) === 2, "a second click read twice");
  go(); await flush(); await flush();
  assert(timer(ids) === "Next refresh in 10:00" && ids.updated.textContent === "Updated " + hm(NOON + 4 * MINUTE), "after: " + timer(ids) + ", " + ids.updated.textContent);
  await pass(10 * MINUTE - 1000);
  assert(reads(calls) === 2, "read before the 10 minutes");
});
await run("a hidden tab reads when it's shown again", { stored: MK, now: NOON }, async ({ ids, calls, pass, env, handlers }) => {
  env.document.hidden = true;
  await pass(30 * MINUTE);
  assert(reads(calls) === 1, "read while hidden");
  env.document.hidden = false;
  handlers.visibilitychange(); await flush(); await flush();
  assert(reads(calls) === 2 && ids.updated.textContent === "Updated " + hm(NOON + 30 * MINUTE), "not on show: " + reads(calls));
  env.document.hidden = true; await pass(MINUTE); env.document.hidden = false;
  handlers.visibilitychange(); await flush();
  assert(reads(calls) === 2 && timer(ids) === "Next refresh in 9:00", "showing the tab read early: " + timer(ids));
});
await run("a failed read keeps the numbers and tries again after a minute", { stored: MK, now: NOON }, async ({ ids, calls, pass, faults, store }) => {
  for (const [fault, why] of [["down", "Check the connection and try again."], [502, "The proxy answered HTTP 502."], [404, "The proxy answered HTTP 404."]]) {
    const before = reads(calls), at = ids.updated.textContent;
    faults[USAGE] = fault;
    ids.refresh.listeners.click(); await flush(); await flush();
    assert(ids.msg.className === "err" && ids.msg.textContent === "Could not load usage. " + why + " These numbers are from " + at.slice(8) + ".", ids.msg.textContent);
    assert(ids.out.text.includes("People") && ids.updated.textContent === at && timer(ids) === "Next refresh in 1:00" && kept(store), "lost the page: " + timer(ids));
    await pass(MINUTE - 1000);
    assert(reads(calls) === before + 1, fault + ": tried again early");
    delete faults[USAGE];
    await pass(1000);
    assert(reads(calls) === before + 2 && timer(ids) === "Next refresh in 10:00" && !ids.msg.textContent, fault + ": " + timer(ids) + ", " + ids.msg.textContent);
  }
});
await run("a read that hangs ends after 30 seconds", { stored: MK, now: NOON }, async ({ ids, calls, pass, faults }) => {
  faults[USAGE] = "hang";
  ids.refresh.listeners.click(); await pass(29000);
  assert(timer(ids) === "Refreshing...", "after 29 seconds: " + timer(ids));
  delete faults[USAGE];
  await pass(1000);
  assert(timer(ids) === "Next refresh in 1:00" && ids.msg.textContent.startsWith("Could not load usage."), "after 30: " + timer(ids) + ", " + ids.msg.textContent);
  await pass(MINUTE);
  assert(reads(calls) === 3 && timer(ids) === "Next refresh in 10:00", "a minute later: " + reads(calls) + " reads, " + timer(ids));
});
await run("setting the computer's clock back doesn't stop the timer", { stored: MK, now: NOON }, async ({ ids, calls, pass, clock }) => {
  await pass(2 * MINUTE);
  ids.out.listeners.pointermove({ target: chartOf(ids), pointerType: "mouse" }); // and the mouse stays there
  clock.now -= 60 * MINUTE;
  await pass(1000);
  assert(reads(calls) === 2 && timer(ids) === "Next refresh in 10:00" && ids.updated.textContent === "Updated " + hm(NOON - 58 * MINUTE), reads(calls) + " reads, " + timer(ids) + ", " + ids.updated.textContent);
});
await run("a failed first read tries again by itself for the Management Center's key", { stored: MK, now: NOON, faults: { [USAGE]: "down" } }, async ({ ids, calls, pass, faults }) => {
  assert(ids.signin.hidden && !ids.bar.hidden && timer(ids) === "" && ids.msg.textContent === "Could not load usage. Check the connection and try again.", "after the failure: " + ids.msg.textContent);
  delete faults[USAGE];
  await pass(MINUTE - 1000);
  assert(reads(calls) === 1, "tried again early");
  await pass(1000);
  assert(reads(calls) === 2 && ids.out.text.includes("People") && timer(ids) === "Next refresh in 10:00" && !ids.msg.textContent, "no second try: " + timer(ids));
});
await run("a failed sign-in with a typed key goes back to the form", { now: NOON, faults: { "/v1/models": "down" } }, async ({ ids, calls, pass }) => {
  await signIn(ids, "sk-team-abc", false);
  assert(!ids.signin.hidden && ids.bar.hidden && ids.msg.textContent.startsWith("Could not load usage."), ids.msg.textContent);
  await pass(5 * MINUTE);
  assert(reads(calls) === 1, "went on trying with a key that isn't stored");
});

// ---------- exact times ----------
// Every time on the page, as [text, tooltip lines].
const times = root => all(root, n => n["data-hint"] !== undefined).map(n => [n.text, n._hint(n.now ?? T0), n]);
const tipOf = (ids, text) => times(ids.out).find(([t]) => t === text)?.[1].join(" | ");
const move = (handlers, type, target, pointerType = "mouse") => handlers[type]({ target, pointerType });

await run("every time shows its whole moment, and what happens then", { stored: MK, sized: Sized, prefs: { "fairshare-prices-open": "1" }, users: [
  burner("fast", { projected_5h_ms: T0 + 2 * HR }), burner("stuck", { blocked_until: new Date(T0 + 30 * HR).toISOString() }), burner("fable", { fable_blocked_until: new Date(T0 + HR).toISOString() }), burner("calm"),
], prices: priceData({ app: { enabled: true, found: true, models: 4, read_at: new Date(T0 - HR).toISOString() }, models_dev: { enabled: true, synced_at: new Date(T0 - 50 * HR).toISOString() } }) }, async ({ ids }) => {
  const zone = new Intl.DateTimeFormat(undefined, { timeZoneName: "shortOffset" }).formatToParts(new Date(T0)).find(p => p.type === "timeZoneName").value;
  const whole = t => fullDate(t) + ", " + hm(t) + " " + zone;
  const want = (text, tip) => assert(tipOf(ids, text) === tip, text + ": " + tipOf(ids, text) + ", want " + tip);
  want("At limit until " + brief(T0 + 30 * HR), whole(T0 + 30 * HR) + " | Below the limit again, in 1d 6h");
  want("Fable at limit until " + brief(T0 + HR), whole(T0 + HR) + " | Below the Fable limit again, in 1h 0m");
  want("5h limit around " + brief(T0 + 2 * HR), "About " + whole(T0 + 2 * HR) + " | Reaches the 5-hour limit at this pace, in 2h 0m");
  want("in 7 days", whole(T0 + 168 * HR) + " | This projection ends, in 7d 0h");
  want("1 at limit", "stuck until " + whole(T0 + 30 * HR) + ", in 1d 6h");
  want("1 will reach a limit", "fast: 5-hour limit about " + whole(T0 + 2 * HR) + ", in 2h 0m");
  want(shortDate(T0 - 50 * HR) + " at " + hm(T0 - 50 * HR), whole(T0 - 50 * HR) + " | The plugin downloaded these prices, 2d 2h ago");
  assert(ids.out.text.includes("price table sets 4 models, read "), "the app's price table doesn't say when it was read");
  // The other windows have both ends.
  want("Toward the 5-hour limit", fullDate(T0 - 5 * HR) + ", " + hm(T0 - 5 * HR) + " to " + fullDate(T0) + ", " + hm(T0) + ", " + zone + " | What the 5-hour limit counts");
  for (const [text, , n] of times(ids.out)) {
    // The parts of a bar are for the mouse. The words under the bar say the same.
    if (n.closest("[aria-hidden]")) continue;
    assert(n.closest("button") ? n.tabindex === undefined : n.tabindex === "0", text + ": in the Tab order " + n.tabindex);
    if (n.tagName === "time") assert(new Date(n.datetime).toISOString() === n.datetime, text + ": no datetime");
  }
});
await run("the tooltip opens on hover, focus and tap, and closes on leaving, Escape, scrolling and a tap elsewhere", { stored: MK, timers: true, users: [{ ...fast, blocked_until: new Date(T0 + HR).toISOString() }] }, async ({ ids, handlers, env, pass }) => {
  const [, , t] = times(ids.out).find(([text]) => text.startsWith("At limit")), open = () => !ids.hint.hidden, tick = () => pass(1000);
  move(handlers, "pointerover", t);
  assert(open() && ids.hint.text.includes("Below the limit again"), "hover: " + ids.hint.text);
  move(handlers, "pointerover", ids.out); move(handlers, "pointerover", ids.hint); await tick();
  assert(open(), "it closed under the pointer");
  move(handlers, "pointerover", ids.out); assert(open(), "it closed before the pointer could reach it"); await tick();
  assert(!open(), "it stayed after leaving");
  handlers.keydown({ key: "Tab" }); t.focus();
  assert(open() && t["aria-describedby"] === "hint", "focus");
  handlers.scroll(); assert(open(), "Tab scrolls to a time, and its tooltip has to stay");
  handlers.keydown({ key: "Escape" }); assert(!open() && t["aria-describedby"] === undefined, "Escape");
  move(handlers, "pointerdown", t, "touch"); move(handlers, "pointerup", t, "touch"); assert(open(), "a tap");
  move(handlers, "pointerdown", t, "touch"); move(handlers, "pointerup", t, "touch"); assert(!open(), "a second tap");
  move(handlers, "pointerdown", t, "touch"); move(handlers, "pointerup", t, "touch"); move(handlers, "pointerdown", ids.out, "touch"); assert(!open(), "a tap elsewhere");
  move(handlers, "pointerover", t); handlers.scroll(); assert(!open(), "scrolling");
  handlers.pointerdown({ target: t, pointerType: "mouse" }); t.focus(); assert(!open(), "a click isn't the keyboard");
});
await run("the ring of the next refresh has the tooltip of its countdown", { stored: MK, now: NOON }, async ({ ids, handlers, pass, faults }) => {
  await pass(MINUTE);
  move(handlers, "pointerover", ids.next);
  assert(!ids.hint.hidden && ids.hint.text.includes(hm(NOON + 10 * MINUTE)) && ids.hint.text.endsWith("The page reads usage again, in 9m"), "ring: " + ids.hint.text);
  faults[USAGE] = "hang";
  ids.refresh.listeners.click(); await flush();
  move(handlers, "pointerover", ids.out); move(handlers, "pointerover", ids.next);
  assert(ids.hint.text === "Reading usage now", "while it reads: " + ids.hint.text);
});
await run("times go on between reads, by the plugin's clock", { stored: MK, now: NOON, sized: Sized, users: [
  burner("soon", { projected_5h_ms: NOON + 5 * MINUTE }), burner("stuck", { blocked_until: new Date(NOON + 6 * MINUTE).toISOString() }),
] }, async ({ ids, calls, pass, faults }) => {
  const pill = name => statusIn(rowOf(ids, name)).text;
  assert(pill("soon") === "5h limit around " + hm(NOON + 5 * MINUTE) && pill("stuck") === "At limit until " + hm(NOON + 6 * MINUTE), pill("soon") + ", " + pill("stuck"));
  const line = rowOf(ids, "soon");
  await pass(7 * MINUTE);
  assert(reads(calls) === 1 && rowOf(ids, "soon") === line, "the page read or redrew");
  assert(pill("soon") === "5h limit expected at " + hm(NOON + 5 * MINUTE) && pill("stuck") === "Was at limit until " + hm(NOON + 6 * MINUTE), pill("soon") + ", " + pill("stuck"));
});
await run("after a failed read, the charts say as of when they are", { stored: MK, now: NOON, users: [burner("alice"), burner("bob")] }, async ({ ids, pass, faults, clock }) => {
  const nows = () => all(ids.out, n => n.class === "now" || n.className === "nowrow").map(n => n.text).join("|");
  assert(nows() === "Now|Now" && says(burnOf(ids)).includes(", now, "), "after a read: " + nows() + ", " + says(burnOf(ids)));
  faults[USAGE] = 502;
  await pass(10 * MINUTE);
  assert(nows() === ("As of " + hm(NOON) + "|").repeat(2).slice(0, -1), "after a failed one: " + nows());
  assert(says(use(ids)).includes(" to " + hm(NOON) + ", so far") && says(burnOf(ids)).includes(", 10m ago, "), "it still says now: " + says(use(ids)) + " / " + says(burnOf(ids)));
  burnButton(ids, "Table").onclick();
  assert(ids.out.find(n => n.className === "nowrow").text === "As of ", "the table");
  delete faults[USAGE];
  await pass(MINUTE);
  assert(nows() === "Now|Now, ", "after the next read: " + nows());
});
await run("a wrong clock on the viewer's computer changes no time on the page", { stored: MK, now: NOON + 3 * 3600000, users: [{ ...fast, as_of_ms: NOON }] }, async ({ ids, pass, env }) => {
  env.document.hidden = false;
  assert(ids.updated.text === "Updated " + hm(NOON), "the read is at the plugin's time: " + ids.updated.text);
}, { asIs: true });

// ---------- coming back to the page ----------
await run("coming back within 10 minutes draws the copy and reads only the config", { stored: MK, now: NOON, sized: Sized, last: copy(4 * MINUTE) }, async ({ ids, calls, pass, cfg, store }) => {
  assert(calls.length === 1 && calls[0].path === CONFIG && calls[0].method === "GET", "requests: " + calls.map(c => c.path));
  assert(ids.signin.hidden && ids.out.text.includes("$7.00") && !ids.msg.textContent, "the copy isn't on the page");
  assert(ids.updated.textContent === "Updated " + hm(NOON - 4 * MINUTE) && timer(ids) === "Next refresh in 6:00", ids.updated.textContent + ", " + timer(ids));
  button(ids, "Edit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "55";
  escape(ids);
  await pass(6 * MINUTE - 1000);
  assert(calls.length === 1, "read early");
  await pass(1000);
  assert(reads(calls) === 1 && ids.updated.textContent === "Updated " + hm(NOON + 6 * MINUTE) && kept(store).at === NOON + 6 * MINUTE && cfg.users.length === 1, "not at 10 minutes: " + ids.updated.textContent);
});
await run("a copy is on screen before the config, in the right colors", { stored: MK, now: NOON, sized: Sized, last: copy(MINUTE), faults: { [CONFIG]: new Promise(() => {}) } }, async ({ ids, calls }) => {
  assert(ids.out.text.includes("People") && timer(ids) === "Next refresh in 9:00" && calls.length === 1, "waits for the config: " + timer(ids));
  const colors = parts(shareOf(ids, "Last 24 hours by person")).map(i => i.style.split(";")[0]);
  assert(colors.join() === "--k:var(--c2),--k:var(--c1)", "alice, then bob, who is first in the config and so blue: " + colors);
  for (const open of [() => button(ids, "Edit").onclick(), () => button(ids, "Defaults").onclick(), () => button(ids, "+ Add person").onclick(), () => keyLink(ids, "alice").onclick()]) {
    ids.msg.textContent = "";
    open();
    assert(!ids.editor.open && ids.msg.textContent === "The plugin config isn't loaded yet. Try again in a moment.", "without the config: " + ids.msg.textContent);
  }
});
await run("without the config the copy stays and everything is read again a minute later", { stored: MK, now: NOON, last: copy(MINUTE), faults: { [CONFIG]: 500 } }, async ({ ids, calls, pass, faults }) => {
  assert(ids.out.text.includes("People") && ids.msg.textContent === "Could not read the plugin config. The proxy answered HTTP 500." && timer(ids) === "Next refresh in 1:00", ids.msg.textContent + " " + timer(ids));
  delete faults[CONFIG];
  await pass(MINUTE);
  assert(reads(calls) === 1 && !ids.msg.textContent && timer(ids) === "Next refresh in 10:00", ids.msg.textContent + " " + timer(ids));
  button(ids, "Defaults").onclick();
  assert(ids.editor.open, "the config didn't arrive");
});
let answerNow;
await run("an older copy is on screen while the page reads", { stored: MK, now: NOON, last: copy(3 * 24 * 60 * MINUTE), faults: { [USAGE]: new Promise(go => { answerNow = go; }) } }, async ({ ids, calls }) => {
  assert(ids.out.text.includes("$7.00") && calls.length === 1 && calls[0].path === USAGE, "the copy isn't on screen, or no read started");
  assert(ids.updated.textContent === "Updated " + shortDate(NOON - 3 * 864e5) + " at " + hm(NOON) && timer(ids) === "Refreshing...", ids.updated.textContent + ", " + timer(ids));
  answerNow(); await flush(); await flush(); await flush();
  assert(!ids.out.text.includes("$7.00") && ids.updated.textContent === "Updated " + hm(NOON) && timer(ids) === "Next refresh in 10:00", "after the read: " + ids.updated.textContent);
});
await run("an older copy that can't be replaced says how old it is", { stored: MK, now: NOON, last: copy(3 * 24 * 60 * MINUTE), faults: { [USAGE]: "down" } }, async ({ ids, store }) => {
  assert(ids.updated.textContent === "Updated " + shortDate(NOON - 3 * 864e5) + " at " + hm(NOON) && timer(ids) === "Next refresh in 1:00" && ids.out.text.includes("$7.00") && kept(store), ids.updated.textContent + ", " + timer(ids));
  assert(ids.msg.textContent === "Could not load usage. Check the connection and try again. These numbers are from " + shortDate(NOON - 3 * 864e5) + " at " + hm(NOON) + ".", ids.msg.textContent);
});
await run("an old copy in a hidden tab waits until the tab is shown", { stored: MK, now: NOON, last: copy(11 * MINUTE), hidden: true }, async ({ ids, calls, env, handlers }) => {
  assert(calls.length === 0 && ids.out.text.includes("$7.00") && timer(ids) === "Refresh due", "requests: " + calls.map(c => c.path) + ", " + timer(ids));
  env.document.hidden = false;
  handlers.visibilitychange(); await flush();
  assert(reads(calls) === 1 && timer(ids) === "Next refresh in 10:00", timer(ids));
});
for (const [what, last] of [["text that isn't JSON", "{nope"], ["null", "null"], ["another version", copy(MINUTE, { version: "9.9.8" })], ["a time in the future", copy(-1000)],
  ["no time", copy(0, { at: undefined })], ["no data", copy(MINUTE, { data: undefined })], ["data it can't draw", copy(MINUTE, { data: { users: [{ name: "x", series: 5 }] } })]]) {
  await run("a copy is ignored: " + what, { stored: MK, now: NOON, last }, async ({ ids, calls, store }) => {
    assert(calls.map(c => c.path).join() === USAGE + "," + CONFIG, "requests: " + calls.map(c => c.path));
    assert(ids.out.text.includes("People") && !ids.out.text.includes("$7.00") && timer(ids) === "Next refresh in 10:00" && !ids.msg.textContent, "page: " + ids.msg.textContent + " " + timer(ids));
    assert(kept(store).version === VERSION && kept(store).at === NOON, "not replaced");
  });
}
await run("the copy is the usage answer and holds no key", { stored: MK, now: NOON, users: answer().users, top: { by_model: [] } }, async ({ ids, store, api, cfg }) => {
  assert(JSON.stringify(kept(store)) === JSON.stringify({ version: VERSION, at: NOON, data: { ...answer(), by_model: [] } }), store["fairshare-last"].slice(0, 200));
  await api.addUser("carol");
  const newKey = "sk-team-" + "ab".repeat(24), all = Object.entries(store).filter(([k]) => k !== "cli-proxy-auth").map(([, v]) => v).join();
  assert(cfg.users[1].key === newKey && ids.out.text.includes(newKey), "setup");
  for (const secret of ["mgmt-key-123", "k".repeat(30), newKey]) assert(!all.includes(secret), "a key is in the browser's storage");
});
await run("signing out removes the copy", { stored: MK, now: NOON }, async ({ ids, calls, store, pass }) => {
  assert(kept(store), "setup");
  ids.signout.listeners.click();
  assert(!("fairshare-last" in store) && ids.next.hidden && !ids.signin.hidden, "copy or timer left");
  await signIn(ids, "mgmt-key-123", true);
  await pass(10 * MINUTE);
  assert(reads(calls) === 3 && !("fairshare-last" in store), "a key typed after signing out left a copy");
});
for (const status of [401, 403]) for (const path of [USAGE, CONFIG]) {
  await run("a key refused with " + status + " by " + (path === USAGE ? "the usage route" : "the config route") + " removes the copy", { stored: MK, now: NOON, last: copy(path === USAGE ? 11 * MINUTE : MINUTE), faults: { [path]: status } }, async ({ ids, calls, store, pass }) => {
    assert(!("fairshare-last" in store) && !ids.signin.hidden && ids.bar.hidden && !ids.out.text && ids.msg.textContent.startsWith(status === 401 ? "That management key was not accepted." : "Bad."), ids.msg.textContent);
    await pass(20 * MINUTE);
    assert(calls.length === 1, "tried a refused key again");
  });
}
for (const [what, fault] of [["a read", p => p], ["an answer", body => ({ body })]]) for (const stored of [MK, undefined]) {
  await run(what + " that ends after " + (stored ? "an admin" : "a teammate") + " signs out brings nothing back", { stored, now: NOON }, async ({ ids, store, faults }) => {
    let go;
    if (!stored) await signIn(ids, "sk-team-abc", false);
    faults[stored ? USAGE : "/v1/models"] = fault(new Promise(r => { go = r; }));
    ids.refresh.listeners.click(); await flush();
    ids.signout.listeners.click();
    go(); await flush(); await flush();
    assert(!("fairshare-last" in store) && !ids.out.text && ids.next.hidden && !ids.msg.textContent, "signed out, but the page or the copy came back");
  });
}
await run("a copy that can't be drawn leaves no time behind", { stored: MK, now: NOON, last: copy(MINUTE, { data: { users: [{ name: "x", series: 5 }] } }), faults: { [USAGE]: "down" } }, async ({ ids }) => {
  assert(timer(ids) === "" && !ids.updated.textContent && ids.msg.textContent === "Could not load usage. Check the connection and try again.", timer(ids) + " " + ids.updated.textContent + " " + ids.msg.textContent);
});
await run("full storage only costs the copy", { stored: MK, now: NOON, last: copy(11 * MINUTE), fullStorage: true }, async ({ ids, calls, store, pass }) => {
  assert(!("fairshare-last" in store) && ids.out.text.includes("People") && !ids.msg.textContent && timer(ids) === "Next refresh in 10:00", "page: " + ids.msg.textContent + " " + timer(ids));
  await pass(10 * MINUTE);
  assert(reads(calls) === 2, "stopped refreshing");
});
await run("numbers from a copy don't claim to be from now", { stored: MK, now: NOON, last: { version: VERSION, at: NOON - 30 * 24 * 60 * MINUTE, data: { ...answer(), users: [], ...{ subscriptions_per_month: 200, cost_30d: 100, cost_30d_from_ms: NOON - 40 * 24 * 60 * MINUTE } } }, faults: { [USAGE]: "down" } }, async ({ ids }) => {
  // Ten days of history when it was read. By today's clock it would be 40.
  assert(shown(paidBox(ids)).includes("Used since ") && !shown(ids.out).includes("running now"), shown(ids.out).slice(0, 300));
});

// ---------- saving and waiting ----------
await run("a save reads at once, starts the 10 minutes again and is the new copy", { stored: MK, now: NOON }, async ({ ids, calls, pass, store, cfg }) => {
  await pass(4 * MINUTE);
  button(ids, "Edit").onclick();
  dlgBox(ids, "5-hour limit ($)").value = "55";
  await submit(ids);
  assert(cfg.users[0].limit_5h === 55 && reads(calls) === 2 && kept(store).at === NOON + 4 * MINUTE && timer(ids) === "Next refresh in 10:00", "after the save: " + timer(ids));
  await pass(10 * MINUTE - 1000);
  assert(reads(calls) === 2, "read before the 10 minutes");
});
await run("a new person's key stays on screen through refreshes and a conflict", { stored: MK, now: NOON }, async ({ ids, calls, pass, api, copied, faults }) => {
  await api.addUser("carol");
  const box = () => ids.out.find(n => n.ariaLabel === "Copy carol's API key"), old = box();
  await pass(10 * MINUTE);
  assert(reads(calls) === 3 && box() === old, "the automatic refresh dropped the key");
  let go;
  faults[CONFIG] = new Promise(r => { go = r; });
  ids.refresh.listeners.click(); await flush();
  assert(box() === old, "the key is gone while the config is read");
  go(); await flush();
  await box().onclick();
  assert(copied.at(-1) === "sk-team-" + "ab".repeat(24), "copied " + copied.at(-1));
});
for (const [what, target] of [["a chart", chartOf], ["the burn-up chart", ids => inBurn(ids, n => n.className === "tc-box")], ["an explanation", ids => eyes(totals(ids))[0]]]) {
  await run("a refresh that is due waits while someone uses " + what, { stored: MK, now: NOON, sized: Sized, users: [burner("alice"), burner("bob")] }, async ({ ids, calls, pass }) => {
    const send = (type, node, pointerType = "mouse") => ids.out.listeners[type]({ target: node, pointerType });
    await pass(9 * MINUTE);
    for (let i = 0; i < 6; i++) { send("pointermove", target(ids)); await pass(30000); }
    assert(reads(calls) === 1 && timer(ids) === "Refresh due" && ids.ring["stroke-dasharray"] === "0.0 100", "while the mouse moves: " + reads(calls) + " reads, " + timer(ids));
    send("pointermove", ids.out.find(n => n.tagName === "h1")); await pass(1000);
    assert(reads(calls) === 2, "not once they pointed elsewhere");
    await pass(9 * MINUTE + 50000); send("pointermove", target(ids)); await pass(30000);
    assert(reads(calls) === 2, "second wait");
    send("pointerleave", ids.out); await pass(1000);
    assert(reads(calls) === 3, "not once the mouse left the page");
    await pass(9 * MINUTE + 50000); send("pointerdown", target(ids), "touch"); send("pointerleave", ids.out, "touch"); await pass(30000);
    assert(reads(calls) === 3, "a lifted finger ended the reading");
    await pass(31000);
    assert(reads(calls) === 4, "a minute without input still holds the refresh back");
  });
}
await run("a refresh that is due waits for the keyboard, and then keeps its place", { stored: MK, now: NOON, sized: Sized, users: [burner("alice"), burner("bob")] }, async ({ ids, calls, pass, env }) => {
  const charts = [ids => use(ids), ids => people(ids)[1], ids => burnOf(ids)];
  for (const [i, node] of charts.map(c => ids => boxIn(c(ids))).entries()) {
    const old = env.document.activeElement = Object.assign(node(ids), { ring: true }), chart = charts[i];
    if (chart) press(chart(ids), "ArrowLeft", "ArrowLeft", "ArrowLeft");
    const heard = chart && says(chart(ids)).split(", ").slice(0, 3).join();
    await pass(9 * MINUTE + 30000);
    ids.out.listeners.keydown({ target: old });
    await pass(59000);
    assert(reads(calls) === i + 1 && timer(ids) === "Refresh due", old.tagName + ": " + reads(calls) + ", " + timer(ids));
    focused = null;
    await pass(1000);
    assert(reads(calls) === i + 2 && focused === node(ids) && focused !== old, old.tagName + ": the new copy didn't get the focus");
    assert(!chart || (says(chart(ids)).startsWith(heard.split(",").join(", ")) && !tipIn(chart(ids)).hidden), "the chart went to another moment: " + heard + " / " + (chart && says(chart(ids))));
    if (chart) boxIn(chart(ids)).onblur();
  }
  env.document.activeElement = Object.assign(button(ids, "Edit"), { ring: false });
  focused = null;
  await pass(10 * MINUTE);
  assert(!focused, "a button used with the mouse got a focus ring");
});

// ---------- the time shown ----------
const midnightOf = (t, days = 0) => { const d = new Date(t); return new Date(d.getFullYear(), d.getMonth(), d.getDate() + days).getTime(); };
const dayName = t => fullDate(t), daysName = (a, b) => shortDate(a) + " to " + shortDate(b);
// A team with 60 days of records, and what the history route says about any time.
const SINCE = midnightOf(NOON, -60) + 9 * HR;
const crew = [burner("alice", { order: 0, since_ms: SINCE }), burner("bob", { order: 1, since_ms: SINCE })], crewTop = { since_ms: SINCE, former: ["hugo"], subscriptions_per_month: 100 };
const crewPast = q => windowOf(q, [
  { name: "bob", since: SINCE / 1000, cost: 60, requests: 600, caching_saved: 30, before: { cost: 50, requests: 500 }, by_model: [{ model: "opus", cost: 60, requests: 600 }] },
  { name: "hugo", listed: false, since: SINCE / 1000, limit_5h: undefined, limit_7d: undefined, cost: 30, requests: 300, by_model: [{ model: "haiku", cost: 30, requests: 300 }] },
  { name: "", listed: false, since: SINCE / 1000, cost: 10, requests: 100, by_model: [{ model: "haiku", cost: 10, requests: 100 }] },
  { name: "alice", since: SINCE / 1000, cost: 0, requests: 0 }],
  { since: SINCE / 1000, complete_since: SINCE / 1000, before: { cost: 80, requests: 900 } });
let answersNow = crewPast;
const crewOpts = { stored: MK, now: NOON, sized: Sized, users: crew, top: crewTop, past: crewPast };
const arrowTo = async (ids, fk, e) => { clickOn(inTime(ids, fk), e); await flush(); await flush(); };
const hintText = (ids, e) => { e.focus(); return ids.hint.children.map(n => n.text); };
const off = (ids, fk) => inTime(ids, fk)["aria-disabled"] === "true";

await run("the time control asks for whole local days, and for the clock's ten minutes", crewOpts, async ({ ids, pasts }) => {
  assert(!ids.time.hidden && nameOf(ids).text === "Last 24 hours" && inTime(ids, "span:day")["aria-pressed"] === "true" && off(ids, "forth") && !off(ids, "back") && inTime(ids, "tonow").hidden, "at now: " + nameOf(ids).text);
  for (const [span, from, to, name] of [["day", NOON - 32 * MINUTE - 23 * HR, NOON + 28 * MINUTE, "Last 24 hours"], ["week", midnightOf(NOON, -6), midnightOf(NOON, 1), "Last 7 days"], ["month", midnightOf(NOON, -29), midnightOf(NOON, 1), "Last 30 days"],
    ["4h", NOON + 8 * MINUTE - 4 * HR, NOON + 8 * MINUTE, "Last 4 hours"], ["5h", NOON + 8 * MINUTE - 5 * HR, NOON + 8 * MINUTE, "Last 5 hours"]]) {
    await arrowTo(ids, "span:" + span);
    const q = pasts.at(-1);
    assert(q.from === from && q.to === to && nameOf(ids).text === name, span + ": " + new Date(q.from) + " to " + new Date(q.to) + ", " + nameOf(ids).text);
    assert(shown(totals(ids)).includes(name + "$100.00") && !shown(use(ids)).includes(name) && shareOf(ids, name + " by model"), span + " isn't what the overview shows: " + shown(use(ids)).slice(0, 120));
  }
});
await run("the arrows go by what shows, and a past page has nothing about now", crewOpts, async ({ ids, pasts, store }) => {
  await arrowTo(ids, "span:week");
  await arrowTo(ids, "back");
  const from = midnightOf(NOON, -13), to = midnightOf(NOON, -6), name = daysName(from, midnightOf(to, -1));
  assert(pasts.at(-1).from === from && pasts.at(-1).to === to && nameOf(ids).text === name, nameOf(ids).text + ", want " + name);
  assert(!off(ids, "forth") && !inTime(ids, "tonow").hidden && JSON.parse(store["fairshare-view"]).span === "week", "the control in the past");
  const t = shown(ids.out);
  assert(!/People|Model prices|Current pace|running|Toward|\bNow\b|so far|at this pace|Not yet|undefined|NaN/.test(t), "something about now: " + t.slice(0, 600));
  assert(t.includes("$100.00") && t.includes("1,000 requests") && t.includes("25% more than the week before") && t.includes("Caching saved $30.00"), "totals: " + t.slice(0, 300));
  assert(t.includes(name + " by person") && t.includes("Keys not on the list $10.00 10%") && t.includes("hugo $30.00 30%") && t.includes(name + " by model"), "shares: " + t);
  await arrowTo(ids, "back", { shiftKey: true });
  assert(pasts.at(-1).to === midnightOf(NOON, -7) && pasts.at(-1).from === midnightOf(NOON, -14), "Shift moves one day");
  await arrowTo(ids, "forth"); await arrowTo(ids, "forth");
  assert(nameOf(ids).text === "Last 7 days" && shown(ids.out).includes("People"), "back at now: " + nameOf(ids).text);
  await arrowTo(ids, "back"); await arrowTo(ids, "span:day");
  assert(nameOf(ids).text === dayName(midnightOf(NOON, -7)), "Day shows the last day that was on screen: " + nameOf(ids).text);
  await arrowTo(ids, "tonow");
  assert(nameOf(ids).text === "Last 24 hours" && inTime(ids, "tonow").hidden && focused === nameOf(ids), "Back to now");
  await arrowTo(ids, "back");
  assert(nameOf(ids).text === "Yesterday" && shown(ids.out).includes(dayName(midnightOf(NOON, -1)) + " by person") && shown(ids.out).includes("than the day before"), "yesterday: " + nameOf(ids).text);
});
await run("4 and 5 hours page by their own length", crewOpts, async ({ ids, pasts }) => {
  await arrowTo(ids, "span:5h"); await arrowTo(ids, "back");
  const end = NOON + 8 * MINUTE - 5 * HR;
  assert(pasts.at(-1).from === end - 5 * HR && pasts.at(-1).to === end && nameOf(ids).text === shortDate(end) + ", " + hm(end - 5 * HR) + " to " + hm(end), "5 hours before: " + nameOf(ids).text);
  await arrowTo(ids, "back");
  const early = end - 10 * HR;
  assert(nameOf(ids).text === shortDate(early) + ", " + hm(early) + " to " + shortDate(end) + ", " + hm(end - 5 * HR), "over midnight: " + nameOf(ids).text);
  await arrowTo(ids, "forth"); await arrowTo(ids, "back", { shiftKey: true });
  const d = new Date(end); d.setDate(d.getDate() - 1);
  assert(pasts.at(-1).to === d.getTime(), "Shift is the same time a day before");
  await arrowTo(ids, "span:4h");
  assert(pasts.at(-1).to === d.getTime() && pasts.at(-1).from === d - 4 * HR, "4 hours end where 5 did");
  await arrowTo(ids, "span:day");
  assert(pasts.at(-1).to === midnightOf(NOON), "Day shows that day");
  await arrowTo(ids, "span:5h");
  assert(pasts.at(-1).to === midnightOf(NOON) && pasts.at(-1).from === midnightOf(NOON) - 5 * HR, "5 hours are that day's last");
});
await run("both ends of the time control say why they are off", { ...crewOpts, prefs: { "fairshare-view": JSON.stringify({ span: "month" }) } }, async ({ ids, pasts, env }) => {
  env.document.listeners.keydown({ key: "Tab", target: ids.out });
  assert(hintText(ids, inTime(ids, "forth")).join() === "The time shown ends now", ids.hint.text);
  assert(hintText(ids, inTime(ids, "back")).join("|") === "Previous month|Hold Shift for one day.", ids.hint.text);
  await arrowTo(ids, "back"); await arrowTo(ids, "back");
  assert(off(ids, "back") && shown(ids.out).includes("No data before " + shortDate(SINCE)), "the first records are in this month: " + nameOf(ids).text);
  const n = pasts.length, name = nameOf(ids).text;
  await arrowTo(ids, "back");
  assert(pasts.length === n && nameOf(ids).text === name, "went on past the first record");
  inTime(ids, "forth").focus();
  assert(hintText(ids, inTime(ids, "back")).join() === "No data before " + shortDate(SINCE), ids.hint.text);
  assert(hintText(ids, nameOf(ids))[0].startsWith(fullDate(midnightOf(NOON, -89)) + ", " + hm(midnightOf(NOON, -89)) + " "), "exact ends: " + ids.hint.text);
});
await run("ten quick clicks make one request, and going back over them none", { ...crewOpts, timers: true }, async ({ ids, pasts, pass }) => {
  const n = pasts.length;
  for (let i = 0; i < 10; i++) clickOn(inTime(ids, "back"));
  assert(nameOf(ids).text === dayName(midnightOf(NOON, -10)) && ids.out["aria-busy"] === "true" && ids.out.classList.contains("waiting") && shown(ids.out).includes("People"), "the name changes at once, and the old page stays: " + nameOf(ids).text);
  await pass(1000); await flush();
  assert(pasts.length === n + 1 && pasts.at(-1).from === midnightOf(NOON, -10) && ids.out["aria-busy"] === "false", "requests: " + (pasts.length - n));
  clickOn(inTime(ids, "forth")); await pass(1000); clickOn(inTime(ids, "back")); await flush();
  assert(pasts.length === n + 2 && shown(ids.out).includes(dayName(midnightOf(NOON, -10)) + " by person"), "asked again for a time it has");
});
let holds = [];
await run("a late answer for another time is dropped", { ...crewOpts, past: async q => { if (q.to <= midnightOf(NOON)) await new Promise(go => holds.push({ go, q })); return crewPast(q); } }, async ({ ids }) => {
  clickOn(inTime(ids, "back")); await flush(); clickOn(inTime(ids, "back")); await flush();
  assert(holds.length === 2 && holds[0].q.signal.aborted && !holds[1].q.signal.aborted, "the first request goes on");
  holds[1].go(); await flush(); await flush();
  const t = shown(ids.out), want = dayName(midnightOf(NOON, -2)) + " by person";
  holds[0].go(); await flush(); await flush();
  assert(t.includes(want) && shown(ids.out) === t, "an old answer was drawn");
});
await run("a time that can't be loaded says so, and never shows other numbers", { ...crewOpts, past: q => (q.to <= midnightOf(NOON) ? answersNow : crewPast)(q) }, async ({ ids, pasts }) => {
  const day = dayName(midnightOf(NOON, -1));
  for (const [answer, why] of [[() => ({ status: 503, body: { error: "the database can't be read" } }), "The database can't be read."], [() => ({ status: 404 }), "The proxy answered HTTP 404."],
    [q => { const { from, to, ...old } = crewPast(q); return old; }, "The plugin answered for another time."], [q => ({ ...crewPast(q), to: q.to / 1000 + 86400 }), "The plugin answered for another time."], [() => { throw new TypeError("Failed to fetch"); }, "Check the connection and try again."]]) {
    answersNow = answer;
    if (nameOf(ids).text !== "Yesterday") await arrowTo(ids, "back");
    else { button(ids, "Try again").onclick(); await flush(); await flush(); }
    const t = shown(ids.out);
    assert(t.includes("Couldn't load " + day + ". " + why) && !/\$\d/.test(t), "after " + why + ": " + t);
  }
  answersNow = crewPast;
  const n = pasts.length;
  button(ids, "Try again").onclick(); await flush(); await flush();
  assert(pasts.length === n + 1 && shown(ids.out).includes(day + " by person"), "Try again");
});
await run("a refresh leaves a past page alone, and tries one that failed again", { ...crewOpts, past: q => (q.to <= midnightOf(NOON) ? answersNow : crewPast)(q) }, async ({ ids, pasts, calls, pass }) => {
  answersNow = crewPast;
  await arrowTo(ids, "back");
  const n = pasts.length, chart = boxIn(use(ids)), r = reads(calls);
  await pass(10 * MINUTE);
  assert(reads(calls) === r + 1 && pasts.length === n && boxIn(use(ids)) === chart, "the past was read or drawn again");
  answersNow = () => ({ status: 503 });
  await arrowTo(ids, "back");
  assert(button(ids, "Try again"), "no failure");
  answersNow = crewPast;
  await pass(10 * MINUTE);
  assert(!button(ids, "Try again") && shown(ids.out).includes(dayName(midnightOf(NOON, -2)) + " by person"), "not tried again");
});
await run("Shift with an arrow key moves the time, and the calendar goes to a day", crewOpts, async ({ ids, env, pasts }) => {
  const key = async (target, more = {}) => { let stop = false; env.document.listeners.keydown({ key: "ArrowLeft", shiftKey: true, target, preventDefault() { stop = true; }, ...more }); await flush(); await flush(); return stop; };
  assert(await key(ids.out) && nameOf(ids).text === "Yesterday", "Shift and the left arrow");
  assert(!await key(ids.out, { shiftKey: false }) && !await key(pickerOf(ids)) && nameOf(ids).text === "Yesterday", "a plain arrow, or one in a field");
  await key(ids.out, { key: "ArrowRight" });
  button(ids, "Edit").onclick();
  assert(!await key(ids.out) && nameOf(ids).text === "Last 24 hours", "moved behind the dialog");
  dlgButton(ids, "Cancel").onclick();
  const date = ids.time.find(n => n.tagName === "input"), two = n => String(n).padStart(2, "0"), day = t => { const d = new Date(t); return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()); };
  let opened = 0; date.showPicker = () => { opened++; };
  clickOn(nameOf(ids));
  assert(opened === 1 && date.min === day(SINCE) && date.max === day(NOON) && date.value === day(NOON), "the calendar: " + [date.min, date.max, date.value]);
  await arrowTo(ids, "span:week");
  date.value = day(midnightOf(NOON, -20)); date.listeners.change({}); await flush(); await flush();
  assert(pasts.at(-1).to === midnightOf(NOON, -19) && nameOf(ids).text === daysName(midnightOf(NOON, -26), midnightOf(NOON, -20)), "the week that ends there: " + nameOf(ids).text);
  date.value = day(NOON); date.listeners.change({}); await flush(); await flush();
  assert(nameOf(ids).text === "Last 7 days", "today is now");
});
await run("the burn-up of a past time: the highest use and when, and who is left out", { ...crewOpts, users: [crew[0], { ...crew[1], limit_7d: 100 }], past: q => {
  const h = crewPast(q), n = h.people[0].used_7d.length;
  h.people[0].used_7d = Array.from({ length: n }, (_, i) => i === 40 ? 120 : 20); h.people.push({ ...h.people[3], name: "dan", used_7d: Array(n).fill(0), used_5h: Array(n).fill(0) });
  return h;
} }, async ({ ids }) => {
  await arrowTo(ids, "back");
  const at = midnightOf(NOON, -1) + 41 * 15 * MINUTE, bob = () => pickOf(ids, "bob");
  assert(shown(bob()).includes("Reached the 7d limit") && shown(bob()).includes("Highest about $120.00 of $100" + brief(at)), "bob: " + shown(bob()));
  assert(!pickOf(ids, "hugo") && !pickOf(ids, "dan") && /Not shown: (hugo \(removed\), dan \(no use\)|dan \(no use\), hugo \(removed\))\./.test(shown(burnOf(ids))), "left out: " + shown(burnOf(ids)));
  assert(says(burnOf(ids)) && shown(burnOf(ids)).includes("Limit of today") && !shown(burnOf(ids)).includes("Even pace"), "keys: " + shown(burnOf(ids)));
  burnButton(ids, "Dollars").onclick();
  // Nobody knows the use at the very start, so the time of a peak is never that.
  assert(shown(pickOf(ids, "hugo")).includes("Highest about $5.00" + brief(midnightOf(NOON, -1) + 15 * MINUTE)), "hugo in dollars: " + shown(pickOf(ids, "hugo")));
  assert(boxIn(burnOf(ids))["aria-label"].includes("bob: highest about $120.00, " + brief(at)), boxIn(burnOf(ids))["aria-label"]);
  button(ids, "Table").onclick();
  assert(all(burnOf(ids), n => n.tagName === "tr").length === 25 && !shown(burnOf(ids)).includes("NaN"), "rows: " + all(burnOf(ids), n => n.tagName === "tr").length);
});
await run("the picker and the past: one person, and one without a request there", crewOpts, async ({ ids }) => {
  await arrowTo(ids, "back");
  const pick = name => { const p = pickerOf(ids); p.value = name; p.onchange(); return shown(ids.out); };
  const bob = pick("bob");
  assert(bob.startsWith("bob's usage") && bob.includes("$60.00") && bob.includes("20% more than the day before") && !bob.includes("by person") && !bob.includes("hugo"), bob.slice(0, 300));
  const alice = pick("alice");
  assert(alice.includes("$0.000 requests") && alice.includes("No requests in this time") && !/NaN|undefined/.test(alice), alice.slice(0, 300));
});
await run("the subscriptions show for a month that is recorded in full", { ...crewOpts, prefs: { "fairshare-view": JSON.stringify({ span: "month" }) } }, async ({ ids }) => {
  assert(shown(paidBox(ids)).includes("Used in the last 30 days, $100.00 at API prices") && shown(totals(ids)).includes("Last 30 days$100.00"), "two sums for the last 30 days: " + shown(paidBox(ids)));
  await arrowTo(ids, "back");
  assert(paidBox(ids) && shown(paidBox(ids)).startsWith("1xwhat the subscriptions cost"), "a full month: " + (paidBox(ids) && shown(paidBox(ids))));
  await arrowTo(ids, "span:week");
  assert(!paidBox(ids), "a week next to the cost of a month");
  await arrowTo(ids, "span:month"); await arrowTo(ids, "back");
  assert(!paidBox(ids), "a month with days before the first record");
});
await run("a teammate has the same control over their own history", { now: NOON, sized: Sized, me: { ...burner("zoe"), since_ms: SINCE }, past: q => answersNow(q) }, async ({ ids, pasts, calls, session, clock }) => {
  answersNow = q => windowOf(q, [{ name: "zoe", cost: 12, requests: 40, by_model: [{ model: "opus", cost: 12, requests: 40 }] }], { since: SINCE / 1000 });
  await signIn(ids, "sk-team-abc"); await flush();
  assert(!pickerOf(ids) && !ids.time.hidden, "the control");
  await arrowTo(ids, "back");
  const t = shown(ids.out);
  assert(pasts.at(-1).own && pasts.at(-1).auth === "Bearer sk-team-abc" && t.startsWith("Your usage") && t.includes("$12.00") && !/by person|People|Subscriptions/.test(t), t.slice(0, 300));
  answersNow = () => ({ error: "that window is longer than 32 days" });
  await arrowTo(ids, "back");
  assert(shown(ids.out).includes("That window is longer than 32 days."), "an error with HTTP 200: " + shown(ids.out));
  answersNow = () => ({ status: 401 });
  button(ids, "Try again").onclick(); await flush(); await flush();
  button(ids, "Try again").onclick(); await flush(); await flush();
  assert(ids.signin.hidden && shown(ids.out).includes("The proxy did not accept your key."), "refusals in the same moment sign out");
  clock.now += MINUTE;
  button(ids, "Try again").onclick(); await flush(); await flush();
  assert(!ids.signin.hidden && ids.time.hidden && !ids.out.children.length && !session["fairshare-key"], "a second one doesn't");
  answersNow = crewPast;
});
await run("a 403 for a past time signs out at once", { now: NOON, me: { ...burner("zoe"), since_ms: SINCE }, past: q => q.to > NOON ? { status: 404 } : { status: 403, body: { error: "your key is disabled" } } }, async ({ ids }) => {
  await signIn(ids, "sk-team-abc"); await arrowTo(ids, "back");
  assert(!ids.signin.hidden && ids.msg.text === "Your key is disabled.", ids.msg.text);
});
await run("a past time in which the clocks change has whole days", { ...crewOpts, now: new Date(2026, 10, 9, 12).getTime(), prefs: { "fairshare-view": JSON.stringify({ span: "week" }) }, top: { ...crewTop, since_ms: 1 } }, async ({ ids, pasts }) => {
  await arrowTo(ids, "back");
  const q = pasts.at(-1);
  assert(q.from === new Date(2026, 9, 27).getTime() && q.to === new Date(2026, 10, 3).getTime(), new Date(q.from) + " to " + new Date(q.to));
  // 4-hour bars by the clock: 42 of them also in the week with one more hour.
  assert(barsIn(use(ids)).length === 42 && !/NaN|undefined/.test(shown(ids.out)), "bars: " + barsIn(use(ids)).length);
});
await run("answers about the past are kept, 24 at most, until a save", crewOpts, async ({ ids, pasts, api }) => {
  for (let i = 0; i < 25; i++) await arrowTo(ids, "back");
  let n = pasts.length;
  for (let i = 0; i < 23; i++) await arrowTo(ids, "forth");
  assert(pasts.length === n, "asked again for " + (pasts.length - n));
  await arrowTo(ids, "forth");
  assert(pasts.length === n + 1, "the oldest is still kept");
  await arrowTo(ids, "tonow"); await api.addUser("carol"); await flush();
  n = pasts.length;
  await arrowTo(ids, "back");
  assert(pasts.length === n + 1, "a save left answers with the old limits");
});
await run("yesterday gets its date after midnight", crewOpts, async ({ ids, clock, handlers }) => {
  await arrowTo(ids, "back");
  clock.now = midnightOf(NOON, 1) + 1000; handlers.tick();
  assert(nameOf(ids).text === dayName(midnightOf(NOON, -1)), nameOf(ids).text);
});
await run("moving clears the zoom, the pin and the arrow keys' place", crewOpts, async ({ ids }) => {
  press(use(ids), "ArrowLeft", "Enter", "+");
  assert(!all(use(ids), n => n.fk === "unzoom:use")[0].hidden, "not zoomed");
  await arrowTo(ids, "back");
  assert(all(use(ids), n => n.fk === "unzoom:use")[0].hidden && tipIn(use(ids)).hidden, "the zoom or the pin went along");
});
await run("a press never lands on the crosshair, which the press replaces", crewOpts, async ({ ids }) => {
  for (const chart of [use(ids), burnOf(ids)]) {
    press(chart, "ArrowLeft");
    const mark = boxIn(chart).find(n => ["over", "cross"].includes(n.class));
    assert(mark && mark.parent["pointer-events"] === "none", "the pointer can hit " + (mark && mark.class));
  }
});

// ---------- what the reviews of 0.20.0 found ----------
const mineNow = { now: NOON, sized: Sized, me: { ...burner("zoe"), since_ms: SINCE }, past: q => answersNow(q) };
const zoePast = q => windowOf(q, [{ name: "zoe", cost: 12, requests: 40, by_model: [{ model: "opus", cost: 12, requests: 40 }] }], { since: SINCE / 1000 });
const pickPerson = (ids, name) => { const p = pickerOf(ids); p.value = name; p.onchange(); };
// An answer that waits until the test lets it go, or until the page gives up on it.
const held = (q, list) => new Promise((go, stop) => { list.push({ q, go: () => go(crewPast(q)) }); q.signal.addEventListener("abort", () => stop(new Error("aborted"))); });
const span = name => ({ "fairshare-view": JSON.stringify({ span: name }) });

await run("the time control's tooltip never covers the arrows, and a tap or a picked date closes it", crewOpts, async ({ ids, env, handlers }) => {
  const at = (top, bottom) => () => ({ left: 8, right: 380, top, bottom, width: 372 });
  ids.time.getBoundingClientRect = at(200, 290); nameOf(ids).getBoundingClientRect = at(250, 286); ids.hint.offsetHeight = 50;
  const tap = target => { handlers.pointerdown({ target, pointerType: "touch" }); handlers.pointerup({ target, pointerType: "touch" }); };
  for (const [width, top] of [[390, "297px"], [1280, "143px"]]) {
    env.window.innerWidth = width;
    tap(nameOf(ids));
    assert(!ids.hint.hidden && ids.hint.style.top === top, width + " px wide: " + ids.hint.style.top);
    handlers.pointerdown({ target: ids.hint, pointerType: "touch" }); ids.hint.listeners.click({ target: ids.hint });
    assert(ids.hint.hidden, "a tap on it leaves it open");
  }
  ids.time.getBoundingClientRect = at(22, 60);
  tap(nameOf(ids));
  assert(ids.hint.style.top === "67px", "under a bar at the top: " + ids.hint.style.top);
  const date = ids.time.find(n => n.tagName === "input");
  date.value = "2026-01-01"; date.listeners.change({});
  assert(ids.hint.hidden, "a picked date leaves it open");
});
await run("a refresh waits for a drag across a chart", { ...crewOpts, timers: true }, async ({ ids, handlers, faults, clock }) => {
  for (const [chart, name] of [[use, "use"], [burnOf, "burn"]]) for (const fault of [undefined, "down"]) {
    let go; clock.now += 1000;
    faults[USAGE] = new Promise((r, stop) => { go = fault ? () => stop(new TypeError("Failed to fetch")) : r; });
    ids.refresh.listeners.click(); await flush();
    const box = boxIn(chart(ids)), root = box.children[0], drag = x => ({ button: 0, pointerId: 1, pointerType: "mouse", clientX: x, clientY: 40 });
    handlers.pointerdown({ target: root, pointerType: "mouse" });
    root.onpointerdown(drag(300)); root.onpointermove(drag(400));
    go(); for (let i = 0; i < 20; i++) await flush();
    assert(boxIn(chart(ids)) === box && box.children[0] === root, name + ": redrawn while someone drags");
    root.onpointermove(drag(500)); root.onpointerup(drag(500)); handlers.pointerup({ target: root, pointerType: "mouse" });
    assert(!all(chart(ids), n => n.fk === "unzoom:" + name)[0].hidden, name + ": the drag didn't zoom");
    if (!fault) assert(boxIn(chart(ids)) !== box, name + ": the new numbers never came");
    all(chart(ids), n => n.fk === "unzoom:" + name)[0].onclick();
  }
});
await run("a drag whose end a menu took is over when the pointer moves again", { ...crewOpts, timers: true }, async ({ ids, faults, clock }) => {
  for (const [chart, name] of [[use, "use"], [burnOf, "burn"]]) {
    let go; clock.now += 1000;
    faults[USAGE] = new Promise(r => { go = r; });
    ids.refresh.listeners.click(); await flush();
    const box = boxIn(chart(ids)), root = box.children[0], at = (x, buttons) => ({ button: 0, buttons, pointerId: 1, pointerType: "mouse", clientX: x, clientY: 40 });
    root.onpointerdown(at(300, 1)); root.onpointermove(at(400, 1));
    go(); for (let i = 0; i < 20; i++) await flush();
    assert(boxIn(chart(ids)) === box, name + ": redrawn while someone drags");
    root.onpointermove(at(500, 0));
    assert(boxIn(chart(ids)) !== box, name + ": the new numbers never came");
    assert(all(chart(ids), n => n.fk === "unzoom:" + name)[0].hidden, name + ": it zoomed");
  }
});
await run("keyboard focus on a card shows each time in it", { ...crewOpts, users: [burner("alice", { order: 0, since_ms: SINCE }), burner("bob", { order: 1, since_ms: SINCE, blocked_until: new Date(NOON + HR).toISOString(), spend_5h: 99, limit_5h: 12 })] }, async ({ ids, env }) => {
  env.document.listeners.keydown({ key: "Tab", target: ids.out });
  const times = pickOf(ids, "bob").querySelectorAll("time"), lines = hintText(ids, pickOf(ids, "bob"));
  assert(times.length === 2 && lines.length === 4 && times.every(t => lines.includes(t._hint(NOON)[1])), times.length + " times, " + lines.join("|"));
});
await run("signing out closes the tooltip and ends the read under way", { now: NOON }, async ({ ids, calls, handlers, faults }) => {
  await signIn(ids, "mgmt", true);
  handlers.pointerover({ target: ids.out.find(n => n._hint), pointerType: "mouse" });
  assert(!ids.hint.hidden, "no tooltip to begin with");
  let go; faults[USAGE] = new Promise(r => { go = r; });
  ids.refresh.listeners.click({}); await flush();
  ids.signout.listeners.click({});
  assert(ids.hint.hidden, "the tooltip outlives the sign-out");
  const n = calls.length;
  await signIn(ids, "sk-team-abc");
  assert(calls.length > n && ids.who.textContent === "zoe", "the sign-in did nothing");
  go(); await flush(); await flush();
  assert(ids.who.textContent === "zoe" && !ids.msg.textContent && timer(ids).startsWith("Next refresh"), "the old read came back: " + ids.who.textContent + ids.msg.textContent);
});
await run("a refused read of a key that signed out doesn't sign out the next one", { now: NOON }, async ({ ids, faults }) => {
  await signIn(ids, "mgmt", true);
  let go; faults[USAGE] = { status: 403, error: "bad", body: new Promise(r => { go = r; }) };
  ids.refresh.listeners.click({}); await flush();
  ids.signout.listeners.click({});
  await signIn(ids, "sk-team-abc");
  go(); await flush(); await flush();
  assert(ids.signin.hidden && ids.who.textContent === "zoe", "signed out: " + ids.msg.textContent);
});
{
  let broken = false, cost = 60;
  const flaky = q => broken ? { status: 503, body: { error: "the usage database can't be read" } }
    : windowOf(q, [{ name: "bob", cost, requests: 6, by_model: [{ model: "opus", cost, requests: 6 }] }], { since: SINCE / 1000, complete_since: SINCE / 1000 });
  await run("at now, each refresh brings new history, and a failed read says so", { ...crewOpts, past: flaky }, async ({ ids, pass }) => {
    assert(shown(ids.out).includes("$60.00"), "at first");
    cost = 70; await pass(10 * MINUTE);
    assert(shown(ids.out).includes("$70.00") && !shown(ids.out).includes("$60.00"), "the chart stays with the first read");
    broken = true; await pass(10 * MINUTE);
    let t = shown(ids.out);
    assert(t.includes("Couldn't load the models. The usage database can't be read.") && !t.includes("$70.00"), "old numbers pass for now: " + t.slice(0, 400));
    await arrowTo(ids, "span:week");
    assert(shown(ids.out).includes("Couldn't load the last 7 days."), "a week: " + shown(ids.out).slice(0, 300));
    broken = false;
    button(ids, "Try again").onclick(); await flush(); await flush();
    assert(!shown(ids.out).includes("Couldn't load") && shown(ids.out).includes("$70.00"), "Try again");
    await arrowTo(ids, "back");
    await pass(26 * 60 * MINUTE);
    broken = true;
    await arrowTo(ids, "tonow");
    assert(shown(ids.out).includes("Couldn't load the last 7 days."), "the week of a day ago passes for now");
    broken = false;
  });
}
{
  const list = [];
  await run("a refresh asks again when the history of the one before is still on its way", { ...crewOpts, past: q => held(q, list) }, async ({ ids, pass }) => {
    await pass(10 * MINUTE);
    assert(list.length === 2 && list[0].q.signal.aborted && !list[1].q.signal.aborted, list.length + " reads");
  });
}
{
  const list = [];
  await run("a history read ends after 30 seconds", { ...crewOpts, timers: true, past: q => held(q, list) }, async ({ ids, pass }) => {
    clickOn(inTime(ids, "back")); await pass(1000);
    assert(ids.out["aria-busy"] === "true", "not waiting");
    await pass(31000);
    assert(ids.out["aria-busy"] === "false" && shown(ids.out).includes("Fair Share didn't answer within 30 seconds."), shown(ids.out).slice(0, 200));
  });
}
{
  const list = [];
  await run("the old page stays while a past time loads, also when someone picks a person", { ...crewOpts, past: q => q.to <= midnightOf(NOON) ? held(q, list) : crewPast(q) }, async ({ ids }) => {
    clickOn(inTime(ids, "back")); await flush();
    pickPerson(ids, "bob");
    assert(shown(ids.out).includes("People"), "a blank page: " + shown(ids.out).slice(0, 200));
    list.at(-1).go(); await flush(); await flush();
    assert(shown(ids.out).startsWith("bob's usage") && !shown(ids.out).includes("People"), "the past of bob: " + shown(ids.out).slice(0, 200));
  });
}
{
  const late = async q => { for (let i = 0; i < 3; i++) await flush(); return crewPast(q); };
  await run("a refresh draws the page once, with its history", { ...crewOpts, timers: true, past: late }, async ({ ids, clock }) => {
    let draws = 0;
    clock.now += 1000;
    const { replaceChildren } = ids.out;
    ids.out.replaceChildren = function (...kids) { draws++; return replaceChildren.apply(this, kids); };
    ids.refresh.listeners.click(); for (let i = 0; i < 12; i++) await flush();
    assert(draws === 1, draws + " redraws");
  });
}
await run("quick clicks with time between them make one request", { ...crewOpts, timers: true }, async ({ ids, pasts, pass }) => {
  const n = pasts.length;
  for (let i = 0; i < 5; i++) { clickOn(inTime(ids, "back")); await pass(100); }
  assert(pasts.length === n, (pasts.length - n) + " requests while someone still clicks");
  await pass(100);
  assert(pasts.length === n + 1 && pasts.at(-1).from === midnightOf(NOON, -5), (pasts.length - n) + " requests after that");
});
await run("two refusals within a second don't sign a teammate out, and an answer in between starts anew", mineNow, async ({ ids, clock }) => {
  answersNow = zoePast;
  await signIn(ids, "sk-team-abc"); await flush();
  answersNow = () => ({ status: 401 });
  await arrowTo(ids, "back"); await arrowTo(ids, "back");
  assert(ids.signin.hidden, "signed out within the same second: " + ids.msg.text);
  answersNow = zoePast;
  await arrowTo(ids, "back");
  clock.now += 2 * MINUTE;
  answersNow = () => ({ status: 401 });
  await arrowTo(ids, "back");
  assert(ids.signin.hidden, "the refusals of before still count");
  answersNow = crewPast;
});
for (const past of [false, true]) {
  const list = [...crew];
  await run("someone removed elsewhere " + (past ? "while their past is on screen" : "while they are picked"), { ...crewOpts, users: list }, async ({ ids, pass }) => {
    pickPerson(ids, "bob");
    if (past) await arrowTo(ids, "back");
    list.pop();
    await pass(10 * MINUTE);
    assert(pickerOf(ids).value === "" && shown(ids.out).startsWith("Team usage"), "the picker says " + (pickerOf(ids).value || "Whole team") + ", the page " + shown(ids.out).slice(0, 40));
  });
}
{
  const list = [burner("alice", { order: 0, since_ms: SINCE }), burner("bob", { order: 1, since_ms: SINCE, limit_7d: 10 })];
  await run("a limit changed elsewhere shows on a past page, also on one seen before", { ...crewOpts, users: list, past: q => windowOf(q, [{ name: "bob", cost: 60, requests: 6, limit_7d: 10, used_7d: Array(96).fill(9) }], { since: SINCE / 1000 }) }, async ({ ids, pass, pasts }) => {
    await arrowTo(ids, "back");
    assert(shown(burnOf(ids)).includes("$9.00 of $10"), "before: " + shown(burnOf(ids)));
    list[1] = { ...list[1], limit_7d: 500 };
    const n = pasts.length;
    await pass(10 * MINUTE);
    assert(shown(burnOf(ids)).includes("$9.00 of $500") && pasts.length === n, "after: " + shown(burnOf(ids)));
  });
}
const zones = process.env.TZ;
process.env.TZ = "Asia/Kathmandu"; // 45 minutes off, so its ten minutes aren't those of UTC
await run("in Nepal too, the bars of 4 and 5 hours are the steps of the answer", { ...crewOpts, prefs: span("5h"), past: q => {
  const h = windowOf(q, [{ name: "bob", cost: 1, requests: 30 }]);
  h.people[0].costs_by_step = Array.from({ length: 30 }, (_, i) => i === 29 ? 7 : 1);
  return h;
} }, async ({ ids, pasts }) => {
  assert(new Date(pasts.at(-1).to).getMinutes() % 10 === 0, "ends at " + new Date(pasts.at(-1).to));
  press(use(ids), "End");
  assert(barsIn(use(ids)).length === 30 && says(use(ids)).includes("$7.00"), barsIn(use(ids)).length + " bars, the newest: " + says(use(ids)));
});
if (zones === undefined) delete process.env.TZ; else process.env.TZ = zones;
await run("a month with days before every key was recorded isn't compared with the subscriptions", { ...crewOpts, prefs: span("month"), past: q => ({ ...crewPast(q), complete_since: q.from / 1000 + 86400 }) }, async ({ ids }) => {
  assert(!shown(ids.out).includes("$100.00 at API prices"), "a multiple of an incomplete month: " + shown(ids.out));
});
await run("the app's key and a signed-out person's name stay out of storage", crewOpts, async ({ ids, session, store }) => {
  assert(!("fairshare-key" in session), "the app's key is in sessionStorage");
  pickPerson(ids, "bob");
  assert(store["fairshare-view"].includes("bob"), "the picked person isn't remembered");
  ids.signout.listeners.click({});
  assert(!store["fairshare-view"].includes("bob"), "a name stays behind: " + store["fairshare-view"]);
});
await run("when the core answers in place of the plugin, a past time says so", mineNow, async ({ ids }) => {
  answersNow = zoePast;
  await signIn(ids, "sk-team-abc"); await flush();
  answersNow = () => ({ object: "list", data: [] });
  await arrowTo(ids, "back");
  assert(shown(ids.out).includes("Fair Share did not answer."), shown(ids.out));
  answersNow = crewPast;
});
await run("an older plugin's page leaves out what it doesn't have, without an error", { now: NOON, sized: Sized, me: burner("zoe"), past: q => ({ ...burner("zoe"), as_of_ms: q.now }) }, async ({ ids }) => {
  await signIn(ids, "sk-team-abc"); await flush();
  const t = shown(ids.out);
  assert(!/Couldn't|by model|Try again/.test(t) && t.includes("Last 24 hours") && off(ids, "back"), "a teammate's day: " + t.slice(0, 400));
  await arrowTo(ids, "span:week");
  assert(shown(ids.out).includes("Couldn't load the last 7 days. This needs Fair Share 0.20.0 or newer."), "a teammate's week: " + shown(ids.out).slice(0, 400));
});
await run("the same for an admin", { stored: MK, now: NOON, sized: Sized, users: [burner("alice"), burner("bob")] }, async ({ ids }) => {
  assert(!/Couldn't|Try again/.test(shown(ids.out)) && shown(ids.out).includes("Last 24 hours"), shown(ids.out).slice(0, 400));
});

const dated = t => fullDate(t) + ", " + hm(t); // how the page writes a moment six days off or more
// What the plugin says about its peaks: bob was at his 5-hour limit at 17:20, between two full hours.
const stoppedAt = midnightOf(NOON, -9) + 17 * HR + 20 * MINUTE;
const peaksPast = q => {
  const h = crewPast(q), n = h.people[0].used_5h.length, at = Math.floor((stoppedAt - q.from) / 1000 / h.step), inside = stoppedAt >= q.from && stoppedAt < q.to;
  Object.assign(h.people[0], { used_5h: Array.from({ length: n }, (_, i) => i === at ? 7 : 1), most_5h: Array.from({ length: n }, (_, i) => i === at ? 12.5 : 1.5), peak_5h: inside ? [stoppedAt / 1000, 12.5] : [q.from / 1000, 1.5], peak_7d: [stoppedAt / 1000 + 60, 9] });
  Object.assign(h.people[3], { used_5h: Array(n).fill(2), most_5h: Array(n).fill(3), peak_5h: [q.from / 1000 + 90, 3], peak_7d: [q.to / 1000 - 30, 8] });
  return h;
};
const limitsOf = more => [burner("alice", { order: 0, since_ms: SINCE, limit_5h: 20, limit_7d: 200 }), burner("bob", { order: 1, since_ms: SINCE, limit_5h: 12, limit_7d: 200, ...more })];
const weekBefore = async ids => { await arrowTo(ids, "span:week"); await arrowTo(ids, "back"); };
await run("a past time says who reached which limit and when, in either view, and first", { ...crewOpts, users: limitsOf(), past: peaksPast }, async ({ ids, env }) => {
  await weekBefore(ids);
  const cards = () => all(burnOf(ids), n => n.className === "pick").map(shown);
  assert(cards()[0].startsWith("bobReached the 5h limit " + dated(stoppedAt)) && cards()[0].includes("Highest $9.00 of $200" + dated(stoppedAt + MINUTE)) && !cards()[1].includes("Reached"), "7d: " + cards().join(" / "));
  burnButton(ids, "5-hour limit").onclick();
  assert(cards()[0] === "bobReached the 5h limitHighest $12.50 of $12" + dated(stoppedAt), "5h: " + cards().join(" / "));
  const at = pickOf(ids, "bob").querySelector("time");
  assert(at.datetime === new Date(stoppedAt).toISOString(), "when: " + at.datetime);
  // The line goes through the peak, and the dot is on it.
  boxIn(burnOf(ids)).children[0].onpointermove({ clientX: 10 + 38 + (stoppedAt - midnightOf(NOON, -13)) / (7 * 24 * HR) * (800 - 38 - 96), clientY: 20, pointerType: "mouse" });
  assert(says(burnOf(ids)).includes("bob 104%, $12.50"), "the chart at the peak: " + says(burnOf(ids)));
  pickPerson(ids, "bob");
  assert(shown(burnOf(ids)).includes("bob highest $12.50 of $12, " + dated(stoppedAt) + "Reached the 5h limit"), "bob alone: " + shown(burnOf(ids)).slice(0, 200));
  burnButton(ids, "7-day limit").onclick();
  assert(shown(burnOf(ids)).includes("Reached the 5h limit " + dated(stoppedAt)), "bob alone in the 7-day view");
});
await run("someone without a 7-day limit is named with the limit they reached", { ...crewOpts, users: limitsOf({ limit_7d: 0 }), past: peaksPast }, async ({ ids }) => {
  await weekBefore(ids);
  assert(shown(burnOf(ids)).includes("bob, reached the 5h limit (no 7-day limit)"), shown(burnOf(ids)));
});
await run("a past table has the highest since the row above", { ...crewOpts, users: limitsOf(), past: peaksPast }, async ({ ids }) => {
  for (const [span, rows] of [["week", 28], ["month", 30], ["day", 24]]) {
    await arrowTo(ids, "tonow"); await arrowTo(ids, "span:" + span); await arrowTo(ids, "back");
    if (span === "day") for (let i = 0; i < 8; i++) await arrowTo(ids, "back");
    if (!button(ids, "Chart")) { burnButton(ids, "5-hour limit").onclick(); button(ids, "Table").onclick(); }
    const table = burnOf(ids).find(n => n.className === "tc-table"), trs = all(table, n => n.tagName === "tr");
    const inMonth = span !== "month", bob = trs.slice(1).filter(tr => shown(tr).includes("104%"));
    assert(shown(trs[0]).startsWith("Highest since the row above") && trs.length === rows + 1, span + ": " + trs.length + " rows, " + shown(trs[0]));
    assert(bob.length === (inMonth ? 1 : 0), span + ": the peak is in " + bob.length + " rows");
    if (span === "week") assert(shown(trs[5]).includes("15%"), "alice's highest between two full hours: " + shown(trs[5]));
    burnButton(ids, "7-day limit").onclick();
    const seven = shown(all(burnOf(ids).find(n => n.className === "tc-table"), n => n.tagName === "tr")[0]);
    assert(seven.startsWith("About the highest since the row above"), "only the full hours are known: " + seven);
    burnButton(ids, "5-hour limit").onclick();
    if (span === "week") assert(shown(bob[0]).startsWith(fullDate(stoppedAt) + ", " + hm(midnightOf(NOON, -9) + 12 * HR) + " to " + hm(midnightOf(NOON, -9) + 18 * HR)), shown(bob[0]));
  }
});
await run("without the plugin's peaks, a value at the very end has a time inside the window", { ...crewOpts, past: q => { const h = crewPast(q), n = h.people[0].used_7d.length; h.people[0].used_7d = Array.from({ length: n }, (_, i) => i); return h; } }, async ({ ids }) => {
  await weekBefore(ids);
  assert(shown(pickOf(ids, "bob")).includes("Highest about $167.00") && shown(pickOf(ids, "bob")).endsWith(dated(midnightOf(NOON, -6) - 1)), shown(pickOf(ids, "bob")));
});
await run("at now, the team's big number is the time picked, and one person's are their limits", { ...crewOpts, users: limitsOf(), top: { ...crewTop, unlisted: { cost_5h: 0, cost_7d: 12, requests_7d: 4 } } }, async ({ ids }) => {
  const big = () => all(totals(ids), n => n.tagName === "strong").map(shown);
  for (const span of ["span:day", "span:week"]) {
    await arrowTo(ids, span);
    assert(big().join() === "$100.00" && shown(totals(ids)).includes("Toward the 7-day limit$") && !shown(use(ids)).includes("$100.00"), span + ": " + shown(totals(ids)));
  }
  assert(shown(totals(ids)).includes("Plus $7.00 by removed people and $5.00 by keys not on the list"), "the others: " + shown(totals(ids)));
  pickPerson(ids, "bob");
  assert(big().length === 3 && !shown(totals(ids)).includes("Last 7 days") && shown(use(ids)).includes("Last 7 days $60.00"), "bob: " + shown(totals(ids)));
});
await run("a limit someone will reach is announced once in their totals, as an estimate", { now: NOON, me: burner("zoe", { limit_5h: 40, dollars_per_hour: 20, projected_5h_ms: NOON + HR }) }, async ({ ids }) => {
  await signIn(ids, "sk-team-abc");
  const t = shown(totals(ids));
  assert(t.split("5h limit").length === 2 && t.includes("5h limit around " + hm(NOON + HR)), t);
});
await run("the month beside the subscriptions reads as a sentence", { ...crewOpts, prefs: span("month") }, async ({ ids }) => {
  await arrowTo(ids, "back");
  assert(shown(paidBox(ids)).includes("Used " + nameOf(ids).text + ", $100.00 at API prices"), shown(paidBox(ids)));
});
// The page has one tooltip. Inside a part that is redrawn it would be gone with the next refresh.
await run("the tooltip never moves into the page, and works after every redraw", { ...crewOpts, users: limitsOf(), past: peaksPast }, async ({ ids, handlers, clock }) => {
  const home = ids.hint.parent, table = () => { if (!button(ids, "Chart")) button(ids, "Table").onclick(); };
  for (const go of [() => {}, table, () => ids.refresh.listeners.click(), () => arrowTo(ids, "back"), () => arrowTo(ids, "tonow")]) {
    clock.now += 1000;
    await go(); await flush(); await flush();
    const times = [...all(ids.out, n => n._hint), ...all(ids.time, n => n._hint)];
    assert(times.length > 9, times.length + " tooltips");
    for (const target of times) {
      handlers.pointerover({ target, pointerType: "mouse" });
      assert(!ids.hint.hidden && ids.hint.parent === home, "moved into " + ids.hint.parent?.className);
    }
  }
});

// ---------- refused requests ----------
// Refused blocks as the plugin sends them, and the notes the page makes of them.
const refusedBlock = (reason, from, until, requests = 1) => ({ reason, from: from / 1000, until: until / 1000, requests });
const notes = node => all(node, n => n.className === "blocked").map(shown);
const hintOn = (handlers, ids, target) => { handlers.pointerover({ target, pointerType: "mouse" }); return ids.hint.children.map(n => n.text); };
const noteOf = (node, words) => all(node, n => n.className === "blocked").find(n => shown(n).includes(words)).children[0];
const marksIn = node => all(drawing(node), n => n.class === "refused");
const recordedAt = midnightOf(NOON, -30);
// Three times by the 5-hour limit, one of them still going on, and two of them side by side.
const bobRefused = [refusedBlock("limit_5h", NOON - 3 * 24 * HR, NOON - 3 * 24 * HR + 90 * MINUTE, 40), refusedBlock("limit_5h", NOON - HR, NOON + 2 * HR, 3), refusedBlock("limit_5h", NOON - 3 * 24 * HR + HR, NOON - 3 * 24 * HR + 2 * HR, 2),
  refusedBlock("rpm", NOON - 5 * HR, NOON - 5 * HR, 7), refusedBlock("fable_limit_7d", NOON - 30 * HR, NOON - 29 * HR, 5), refusedBlock("models", NOON - 2 * HR, NOON - 2 * HR, 1)];
const refusedCrew = [burner("alice", { order: 0, since_ms: SINCE, refused_since: recordedAt / 1000 }),
  burner("bob", { order: 1, since_ms: SINCE, refused_since: recordedAt / 1000, refused: bobRefused, fable: true, fable_spend_7d: 3, fable_limit_7d: 4 })];
const refusedPast = q => { const h = crewPast(q); h.refused_since = recordedAt / 1000; h.people[0].refused = bobRefused.filter(b => b.from * 1000 < q.to && b.until * 1000 > q.from); return h; };
const refusedOpts = { ...crewOpts, users: refusedCrew, past: refusedPast };

await run("the people list says beside each limit how often and how long it blocked someone", refusedOpts, async ({ ids, handlers }) => {
  const [alice, bob] = people(ids), meters = all(bob, n => n.className === "meter");
  assert(!notes(alice).length, "alice: " + notes(alice));
  assert(notes(meters[0]).join() === "Blocked 3x, 3h 0m", "5 hours: " + notes(meters[0]));
  assert(notes(meters[1]).join() === "Blocked 1x, 1h 0m", "Fable, 7 days: " + notes(meters[1]));
  assert(notes(bob.find(n => n.className === "metric")).join() === "Refused 1x" && notes(bob.find(n => n.className === "identity")).join() === "Refused 1x", "the other reasons: " + notes(bob));
  const said = hintOn(handlers, ids, noteOf(meters[0], "Blocked"));
  assert(said[0] === "5-hour limit: 3x, 3h 0m, 45 requests refused" && said.length === 4 && said[1].startsWith(fullDate(NOON - HR) + ", " + hm(NOON - HR) + " to ") && said[1].includes(hm(NOON + 2 * HR)), "the tooltip: " + said.join(" / "));
  assert(hintOn(handlers, ids, noteOf(bob.find(n => n.className === "identity"), "Refused"))[0] === "Model not allowed: 1x, 1 request refused", "why: " + ids.hint.text);
  assert(ids.out.find(n => n.ariaLabel === "About refused requests"), "what is counted isn't explained");
});
await run("the team's total says how many people were blocked, now and in the past", refusedOpts, async ({ ids, handlers }) => {
  assert(notes(totals(ids)).join("/") === "Blocked 1x, 1 person/Refused 2x for other reasons", "a day: " + notes(totals(ids)).join("/"));
  await arrowTo(ids, "span:week");
  assert(notes(totals(ids))[0] === "Blocked 4x, 1 person" && hintOn(handlers, ids, noteOf(totals(ids), "Blocked"))[0] === "bob: 4x, 4h 0m, 50 requests refused", "a week: " + notes(totals(ids)) + ids.hint.text);
  await arrowTo(ids, "back");
  assert(notes(ids.out.find(n => n.className === "totals past")).join() === "Nobody was blocked", "the week before: " + notes(ids.out));
});
await run("a time without records of refusals never passes for one without refusals", refusedOpts, async ({ ids }) => {
  await arrowTo(ids, "span:month"); await arrowTo(ids, "back");
  const past = () => notes(ids.out.find(n => n.className === "totals past")).join();
  // The recording began on the last day of this month.
  assert(past() === "Nobody was blocked since " + dated(recordedAt), "in part: " + past());
  await arrowTo(ids, "back");
  assert(past() === "Refused requests weren't recorded yet" && !shown(ids.out).includes("Nobody was"), "before: " + past());
});
const refusedSoon = (NOON - 3 * HR) / 1000, soonOnly = p => ({ ...p, refused: p.refused?.filter(b => b.from >= refusedSoon) });
await run("the team's total says since when it counts, if that is less than the time shown", { ...refusedOpts, users: refusedCrew.map(u => ({ ...soonOnly(u), refused_since: refusedSoon })),
  past: q => { const h = refusedPast(q); return { ...h, refused_since: refusedSoon, people: h.people.map(soonOnly) }; } }, async ({ ids }) => {
  assert(notes(totals(ids)).join("/") === "Blocked 1x, 1 person since " + hm(NOON - 3 * HR) + "/Refused 1x for other reasons", notes(totals(ids)).join("/"));
});
await run("with an older plugin the page doesn't mention refused requests", crewOpts, async ({ ids }) => {
  for (const go of [async () => {}, () => arrowTo(ids, "span:week"), () => arrowTo(ids, "back")]) {
    await go();
    assert(!notes(ids.out).length && !/[Bb]locked|[Rr]efused/.test(shown(ids.out)) && !marksIn(use(ids)).length, notes(ids.out).join());
  }
});
await run("a teammate sees how often they were blocked, or since when they weren't", { ...mineNow, me: { ...refusedCrew[1], name: "zoe" }, past: refusedPast }, async ({ ids }) => {
  await signIn(ids, "sk-team-abc");
  assert(notes(totals(ids)).join("/") === "Blocked 3x in 7 days, 3h 0m/Blocked 1x in 7 days, 1h 0m/Refused 2x in 7 days for other reasons", notes(totals(ids)).join("/"));
  assert(all(totals(ids), n => n.ariaLabel === "About refused requests").length === 1, "explained once");
});
const gapped = { ...refusedBlock("limit_5h", NOON - 10 * HR, NOON - HR, 0), full: [[NOON - 10 * HR, NOON - 9 * HR], [NOON - 90 * MINUTE, NOON - HR]].map(f => f.map(t => t / 1000)) };
await run("only the time a limit was full counts as blocked, and no requests aren't named", { ...mineNow, me: burner("zoe", { since_ms: SINCE, refused_since: recordedAt / 1000, refused: [gapped] }),
  past: q => { const h = answersNow(q); h.refused_since = recordedAt / 1000; h.people = [{ ...h.people[0], name: "zoe", refused: [gapped] }]; return h; } }, async ({ ids, handlers }) => {
  await signIn(ids, "sk-team-abc");
  assert(notes(totals(ids)).join("/") === "Blocked 1x in 7 days, 1h 30m", notes(totals(ids)).join("/"));
  assert(hintOn(handlers, ids, noteOf(totals(ids), "Blocked"))[0] === "5-hour limit: 1x, 1h 30m", "the tooltip: " + ids.hint.text);
  assert(marksIn(use(ids)).length === 2, marksIn(use(ids)).length + " marks");
  burnButton(ids, "5-hour limit").onclick();
  assert(all(drawing(burnOf(ids)), n => n.class === "ln stopped").length === 2, "the burn-up");
});
for (const [what, since, want] of [["long", recordedAt, "Not blocked in the last 7 days"], ["just", NOON - 3 * HR, "Not blocked since " + hm(NOON - 3 * HR)]])
  await run("someone without a refusal, recorded for " + what, { ...mineNow, me: burner("zoe", { since_ms: SINCE, refused_since: since / 1000 }) }, async ({ ids }) => {
    await signIn(ids, "sk-team-abc");
    assert(notes(totals(ids)).join("/") === want, notes(totals(ids)).join("/"));
  });
await run("the charts mark when someone was blocked, and say it", refusedOpts, async ({ ids }) => {
  const marks = marksIn(use(ids)), red = marks.filter(m => m.fill === "var(--bad)"), from = NOON - 32 * MINUTE - 23 * HR, x = t => 46 + (t - from) / (24 * HR) * (800 - 48);
  assert(marks.length === 3 && red.length === 1, marks.length + " marks, " + red.length + " red");
  assert(Math.abs(red[0].x - x(NOON - HR)) < 1 && Math.abs(red[0].width - (x(NOON) - x(NOON - HR))) < 1, "from " + red[0].x + ", " + red[0].width + " wide, and it ends now");
  const say = "bob, 5-hour limit, " + hm(NOON - HR) + " to " + hm(NOON + 2 * HR) + ", 3 refused";
  press(use(ids), "End");
  assert(says(use(ids)).endsWith(say) && shown(tipIn(use(ids))).includes(say), "this hour: " + says(use(ids)));
  press(use(ids), "ArrowLeft", "ArrowLeft", "ArrowLeft");
  assert(!says(use(ids)).includes("5-hour limit"), "three hours ago: " + says(use(ids)));
  const row = people(ids)[1];
  assert(marksIn(row).length === 3 && !marksIn(people(ids)[0]).length, "the rows: " + marksIn(row).length);
  press(row, "End");
  assert(says(row).includes("5-hour limit, " + hm(NOON - HR)) && !says(row).includes("bob"), "bob's row: " + says(row));
});
await run("the burn-up is red where its own limit blocked someone", refusedOpts, async ({ ids }) => {
  const red = () => all(drawing(burnOf(ids)), n => n.class === "ln stopped"), key = () => shown(burnOf(ids).find(n => n.className === "keys")).includes("Blocked");
  assert(!red().length && !key(), "the 7-day limit blocked nobody");
  burnButton(ids, "5-hour limit").onclick();
  assert(red().length === 1 && key(), red().length + " in the last day");
  press(burnOf(ids), "ArrowLeft");
  assert(says(burnOf(ids)).includes(" blocked " + fullDate(NOON - HR) + ", " + hm(NOON - HR) + " to "), says(burnOf(ids)));
  await arrowTo(ids, "span:4h"); await arrowTo(ids, "span:day"); await arrowTo(ids, "back"); await arrowTo(ids, "back"); await arrowTo(ids, "back");
  assert(red().length === 2 && shown(pickOf(ids, "bob")).endsWith("Blocked 2x, 2h 0m"), "three days ago: " + red().length + ", " + shown(pickOf(ids, "bob")));
  burnButton(ids, "7-day limit").onclick();
  assert(!red().length && shown(pickOf(ids, "bob")).endsWith("5-hour limit: blocked 2x, 2h 0m"), "in the other view: " + shown(pickOf(ids, "bob")));
});
