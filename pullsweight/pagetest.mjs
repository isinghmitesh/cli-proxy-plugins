// Runs the usage page script against a fake DOM. Usage: node pagetest.mjs page.go
import fs from "node:fs";
import assert from "node:assert/strict";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

// Selectors: groups of descendant chains of tags, ids, classes and attributes.
function matchOne(n, part) {
  for (const [, mark, name, attr, value] of part.matchAll(/([#.]?)([\w-]+)|\[([\w-]+)(?:="?([^"\]]*)"?)?\]/g)) {
    if (attr) { const v = n.getAttribute(attr); if (v === null || (value !== undefined && v !== value)) return false; }
    else if (mark === "#" ? n.id !== name : mark === "." ? !n.has(name) : n.tagName.toLowerCase() !== name) return false;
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
let doc = null;
class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.attrs = {}; this.className = ""; this.hidden = false; this.ownText = ""; this.listeners = {}; this.value = ""; this.style = {}; this.dataset = {}; this.open = false; this.clientWidth = 240; this.offsetWidth = 100; this.offsetHeight = 40; this.parent = null; }
  focus() { if (doc.activeElement === this) return; doc.activeElement?.blur(); doc.activeElement = this; this.listeners.focus?.({ target: this }); doc.fire("focusin", { target: this }); }
  blur() { if (doc.activeElement !== this) return; doc.activeElement = null; this.listeners.blur?.({ target: this }); doc.fire("focusout", { target: this }); }
  append(...kids) { for (const k of kids) { const n = k instanceof Node_ ? k : { text: String(k) }; if (n.parent) n.parent.children = n.parent.children.filter(c => c !== n); n.parent = this; this.children.push(n); } }
  replaceChildren(...kids) { for (const c of this.children) c.parent = null; this.children = []; this.ownText = ""; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); if (k === "class") this.className = String(v); }
  getAttribute(k) { return k.startsWith("data-") ? this.dataset[k.slice(5)] ?? this.attrs[k] ?? null : this.attrs[k] ?? null; }
  removeAttribute(k) { delete this.attrs[k]; }
  addEventListener(type, fn) { const had = this.listeners[type]; this.listeners[type] = had ? e => { had(e); fn(e); } : fn; }
  getBoundingClientRect() { return { left: 0, right: 240, top: 100, bottom: 120, width: 240 }; }
  contains(n) { for (; n; n = n.parent) if (n === this) return true; return false; }
  closest(sel) { for (let n = this; n; n = n.parent) if (matches(n, sel)) return n; return null; }
  querySelectorAll(sel) { return this.findAll(n => matches(n, sel)); }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return !!n.root; }
  set textContent(v) { this.ownText = String(v); this.children = []; }
  // Elements are a space apart, as they look on the page. A time stands inside its sentence.
  get textContent() {
    let out = this.ownText, inline = true;
    for (const c of this.children) {
      const s = c.text !== undefined ? c.text : c.textContent, now = c.text !== undefined || c.has("when");
      if (s) out += (out && !(inline && now) ? " " : "") + s;
      inline = now;
    }
    return out;
  }
  get classList() { return { toggle: (c, on) => { this.className = [...this.className.split(" ").filter(x => x && x !== c), ...(on ? [c] : [])].join(" "); } }; }
  has(cls) { return this.className.split(" ").includes(cls); }
  findAll(pred, out = []) { for (const c of this.children) { if (c.tagName) { if (pred(c)) out.push(c); c.findAll(pred, out); } } return out; }
  find(cls) { return this.findAll(n => n.has(cls))[0]; }
  tag(t) { return this.findAll(n => n.tagName === t); }
}

// page runs the script. at is the browser's clock, and storage replaces both storages.
function page({ narrow = false, session = {}, local = {}, responses, at = Date.parse(now), storage }) {
  const els = {}, on = {};
  for (const [id, tag] of [["#signin", "form"], ["#key", "input"], ["#time", "div"], ["#msg", "p"], ["#out", "main"], ["#updated", "span"], ["#refresh", "button"], ["#next", "span"], ["#words", "span"], ["#left", "span"], ["#ring", "circle"], ["#hint", "div"]]) els[id] = Object.assign(new Node_(tag), { id: id.slice(1), root: true });
  els["#signin"].hidden = els["#time"].hidden = els["#refresh"].hidden = els["#next"].hidden = els["#hint"].hidden = true;
  els["#words"].textContent = src.match(/<span id="words">(.*?)<\/span>/)[1].replace(/<[^>]+>/g, "");
  const calls = [];
  const store = m => storage || { getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } };
  class Clock extends Date {
    constructor(...a) { if (a.length) super(...a); else super(at); }
    static now() { return at; }
  }
  let timer, every, waits = [];
  const listen = (type, fn) => { const had = on[type]; on[type] = had ? e => { had(e); fn(e); } : fn; };
  const env = {
    document: doc = { createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t), documentElement: new Node_("html"), body: Object.assign(new Node_("body"), { root: true }), hidden: false, activeElement: null,
      querySelectorAll: s => Object.values(els).filter(e => e.isConnected).flatMap(e => [...(matches(e, s) ? [e] : []), ...e.querySelectorAll(s)]), querySelector: s => (els[s]?.isConnected ? els[s] : null) || doc.querySelectorAll(s)[0] || null,
      addEventListener: listen, fire: (type, e) => on[type]?.(e) },
    matchMedia: q => ({ matches: narrow && q.includes("max-width"), addEventListener() {} }),
    window: { addEventListener: listen, scrollY: 0, scrollTo() {}, scrollBy() {} },
    sessionStorage: store(session), localStorage: store(local), location: { host: "proxy.example:8317" }, navigator: { userAgent: "test-agent" }, Date: Clock,
    setInterval: (fn, ms) => { timer = fn; every = ms; },
      // The wait before a past time is read ends when the test says so, see later.
      setTimeout: (fn, ms) => { const w = { fn, ms }; waits.push(w); return w; }, clearTimeout: w => { waits = waits.filter(x => x !== w); },
      getComputedStyle: () => ({ top: "8px" }),
    fetch: async (url, opts) => {
      calls.push({ url, auth: opts.headers.Authorization });
      const r = responses.shift();
      if (!r) throw new Error("no response queued for " + url);
      if (r.wait) await r.wait;
      if (opts.signal?.aborted) throw new Error("aborted");
      if (r.throws) throw Object.assign(new Error(r.throws), { name: r.name || "TypeError" });
      // A report read later than the sample's moment is of the moment it was read.
      let body = typeof r.body === "function" ? r.body(url) : r.body;
      body = body && body.now === now && at !== Date.parse(now) ? { ...body, now: new Date(at).toISOString() } : body;
      return { ok: r.status === 200, status: r.status, headers: { get: k => r.headers?.[k] ?? null }, json: async () => { if (r.broken) throw new SyntaxError(r.broken); return body; } };
    },
  };
  new Function(...Object.keys(env), js)(...Object.values(env));
  return {
    els, calls, on, out: els["#out"], session, local, every,
    // pass moves the clock on and lets the page's timer run once.
    pass: async s => { at += s * 1000; timer(); await tick(); },
    tab: async hidden => { env.document.hidden = hidden; on.visibilitychange(); await tick(); },
    // timer is what the header says, or "" while it is hidden.
    get timer() { return els["#next"].hidden ? "" : (els["#words"].hidden ? "" : els["#words"].textContent) + els["#left"].textContent; },
    get ring() { return Math.round(Number(els["#ring"].attrs["stroke-dasharray"].split(" ")[0])); },
    // asked is what the page read since the last look: people and prices, or a report.
    asked: () => calls.splice(0).map(c => c.url.includes("/fairshare/") ? "fairshare" : (c.url.match(/range=(\w+)/) || ["", "past"])[1] + (c.url.includes("person=") ? " person" : "")),
    // key finds a button by its name for the focus, and press clicks it.
    key: k => [els["#time"], els["#out"]].flatMap(e => e.findAll(n => n.dataset.fk === k))[0],
    press: async (k, e = {}) => { doc.fire("pointerdown", { target: null }); els["#time"].findAll(n => n.dataset.fk === k)[0].listeners.click(e); await tick(); },
    pick: async span => { els["#time"].findAll(n => n.dataset.fk === "span:" + span)[0].listeners.click({}); await tick(); },
    person: async id => { const sel = els["#time"].tag("select")[0]; sel.value = id; sel.listeners.change(); await tick(); },
    // name is the time the control says, and later ends the wait before a past time is read.
    get name() { return els["#time"].findAll(n => n.id === "name")[0].textContent; },
    later: async () => { for (const w of waits.splice(0)) if (w.ms <= 150) w.fn(); await tick(); await tick(); },
    get waits() { return waits.filter(w => w.ms <= 150).length; },
    // timers are all waits in ms, and expire ends those of 30 seconds.
    get timers() { return waits.map(w => w.ms); },
    settle: () => { for (const w of waits.splice(0)) if (!w.ms) w.fn(); },
    expire: () => { for (const w of waits.filter(w => w.ms === 30000)) w.fn(); },
    // hint is what the tooltip of an element says, by pointing at it.
    hint: e => { on.pointerover({ target: e, pointerType: "mouse", clientX: 1, clientY: 1 }); const h = els["#hint"], said = h.hidden ? [] : h.children.map(c => c.textContent); on.scroll(); return said; },
    refresh: async () => { els["#refresh"].listeners.click(); await tick(); },
  };
}
const tick = () => new Promise(r => setTimeout(r, 0));
// Every test runs in three time zones, because the page shows the viewer's days. In India they
// start at half past an hour in UTC.
async function test(name, f) {
  for (const zone of ["UTC", "America/New_York", "Asia/Kolkata"]) {
    process.env.TZ = zone;
    try { await f(); } catch (e) {
      // The others still run, so one run shows all that is wrong.
      console.error("FAIL " + name + " (" + zone + ")\n" + (e.stack || e).split("\n").filter(l => !l.includes("node:")).slice(0, 14).join("\n"));
      process.exitCode = 1;
      return;
    }
  }
  console.log("PASS " + name);
}

const now = "2026-12-20T12:30:00Z", COPY = "pullsweight-last";
const hour = Math.floor(Date.parse(now) / 3600000) * 3600;
const scope = { alice: "a1".repeat(32), bob: "b2".repeat(32) };
const report = {
  version: "dev", now, range: "24h", from: "2026-12-19T13:00:00Z", data_since: "2026-12-01T09:00:00Z",
  totals: { calls: 9, errors: 1, denied: 2, bytes: 45000, chats: 3, tool_chats: 2 },
  series: { groups: ["builtin", "plugin:context-mode"], hours: [[hour, 4, 2, 0], [hour - 7200, 1, 1, 1]] },
  groups: [
    { id: "builtin", kind: "builtin", name: "Built-in tools", calls: 5, errors: 1, bytes: 30000, chats: 2, offered: 3, def_bytes: 9000,
      rows: [{ key: "Bash", name: "Bash", kind: "tool", calls: 4, errors: 1, denied: 2, bytes: 28000, chats: 2, offered: 3, def_bytes: 4000 },
             { key: "Skill", name: "Skill", kind: "tool", calls: 1, errors: 0, bytes: 2000, chats: 1, offered: 3, def_bytes: 3000 },
             { key: "Read", name: "Read", kind: "tool", calls: 0, errors: 0, bytes: 0, chats: 0, offered: 3, def_bytes: 2000 }] },
    { id: "plugin:context-mode", kind: "plugin", name: "context-mode", calls: 3, errors: 0, bytes: 12000, chats: 2, offered: 3, def_bytes: 6000,
      rows: [{ key: "mcp__plugin_context-mode_context-mode__ctx_execute", name: "ctx_execute", kind: "tool", calls: 2, errors: 0, bytes: 11000, chats: 2, offered: 3, def_bytes: 6000 },
             { key: "skill:context-mode:ctx-stats", name: "ctx-stats", kind: "skill", calls: 1, errors: 0, bytes: 1000, chats: 1, offered: 0, def_bytes: 0 }] },
    { id: "commands", kind: "commands", name: "Slash commands", calls: 1, errors: 0, bytes: 0, chats: 1, offered: 0, def_bytes: 0,
      rows: [{ key: "/model", name: "/model", kind: "command", calls: 1, errors: 0, bytes: 0, chats: 1, offered: 0, def_bytes: 0 }] },
    { id: "mcp:github", kind: "mcp", name: "github", calls: 0, errors: 0, bytes: 0, chats: 0, offered: 3, def_bytes: 15500,
      rows: [{ key: "mcp__github__get_issue", name: "get_issue", kind: "tool", calls: 0, errors: 0, bytes: 0, chats: 0, offered: 3, def_bytes: 15500 }] },
  ],
  shell: [{ name: "git", calls: 3, errors: 0, bytes: 20000, chats: 2 }, { name: "rtk go", calls: 1, errors: 1, bytes: 8000, chats: 1 }],
  skills: [{ name: "context-mode:ctx-stats", calls: 1, errors: 0, bytes: 1000, chats: 1 }],
  agents: [], commands: [{ name: "/model", calls: 1, errors: 0, bytes: 0, chats: 1 }],
  denied: [{ group: "builtin", tool: "Bash", detail: "git", agent: "Claude Code", prompt: 1, auto: 0, rule: 0, hook: 0, total: 1 },
           { group: "builtin", tool: "Bash", detail: "ssh", agent: "Claude Code", prompt: 0, auto: 1, rule: 0, hook: 0, total: 1 }],
  rtk: { rewritten: 30, passed: 10, saved_tokens: 125000, chats: 2, programs: [{ name: "git", rewritten: 20, passed: 0 }, { name: "make", rewritten: 0, passed: 6 }] },
  context_mode: { bytes_kept_out: 61500000, bytes_returned: 1100000, chats: 4, kinds: [
    { name: "read-redirected", events: 271, bytes_kept_out: 61500000, bytes_returned: 0 },
    { name: "sandbox-execute", events: 183, bytes_kept_out: 0, bytes_returned: 1100000 }] },
  people: [{ id: scope.alice, name: "alice", known: true, calls: 6, chats: 2, rtk_report: "2026-12-20T12:00:00Z", rtk_share: 0.75 },
           { id: scope.bob, name: "Key b2b2b2b2", known: false, calls: 3, chats: 1, rtk_share: 0 },
           { id: "c3".repeat(32), name: "carol", known: true, calls: 0, chats: 0, rtk_share: 0 }],
  clients: [{ name: "Claude Code", chats: 2 }, { name: "Codex", chats: 1 }],
  health: { scanned: 40, dropped: 2, failed: 1, last_error: "unexpected end of JSON input", data_file: "/home/me/.config/pullsweight/usage.db" },
};
const fairshare = { status: 200, body: { users: [{ name: "alice" }, { name: "carol" }] } };
// The rows of a panel's table, without its heading.
const rowsOf = (p, title) => panel(p.out, title).findAll(n => n.has("grid") && !n.has("th"));
// The rows of a chart's table with a bar's numbers, so without the heading and the total.
const barRows = c => c.tag("tr").filter(n => n.tag("td").length && !n.has("total"));
const panel = (out, title) => out.findAll(n => n.has("panel")).find(p => p.tag("h2")[0] && p.tag("h2")[0].textContent === title);

await test("signs in with the saved key, sends Fair Share names and the time zone, and shows the totals", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  assert.equal(p.calls.length, 2);
  assert.deepEqual(p.calls[0], { url: "/v0/management/fairshare/usage", auth: "Bearer k1" });
  assert.match(p.calls[1].url, /^\/v0\/management\/pullsweight\/report\?from=\d+&to=\d+&range=24h&tz=-?\d+&name=alice&name=carol$/);
  assert(p.els["#signin"].hidden && !p.els["#refresh"].hidden);
  const tiles = p.out.findAll(n => n.has("tile")).map(n => n.textContent);
  assert.deepEqual(tiles, [
    "Tool calls 9 in 2 of 3 chats, 1 failed",
    "Results sent to the model 45 KB 5.0 KB per call on average",
    "Not approved 2 22% of calls didn't run",
    "rtk rewrote 75% of shell commands, saving 125K tokens",
  ]);
  assert.match(p.out.textContent, /Chats by agent: Claude Code 2, Codex 1/);
});

await test("the chart has 24 hourly bars that add up to the totals, a legend and a table", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const chart = panel(p.out, "Tool calls per hour");
  assert(chart, "chart panel");
  assert.equal(chart.find("legend").textContent, "Built-in tools context-mode Other");
  const rects = chart.tag("rect");
  assert.equal(rects.length, 5, "one segment per non-zero value");
  assert(rects.every(r => Number(r.attrs.height) > 0));
  const rows = barRows(chart);
  assert.equal(rows.length, 2, "two hours with calls");
  assert.equal(rows[1].textContent.split(" ").pop(), "6");
  assert.equal(chart.tag("tr").at(-1).textContent, "Total 5 3 1 9");
  const plot = chart.find("plot");
  plot.listeners.keydown({ key: "ArrowLeft", preventDefault() {} });
  const tip = plot.find("area").find("tip");
  assert.equal(plot.findAll(n => n.has("ylab")).length > 0, true);
  assert(!tip.hidden);
  assert.match(tip.textContent, /6 calls/);
  assert.equal(tip.style.left, "140px", "above the bar on a small chart, and inside it");
  plot.find("area").listeners.pointermove({ clientX: 0 });
  assert.match(tip.textContent, /: 0 calls/);
  assert.equal(tip.style.left, "0px");
  plot.find("area").listeners.pointerleave({ pointerType: "mouse" });
  assert(tip.hidden);
});

await test("plugins and servers list their tools, mark unused ones and add up what unused definitions cost", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const g = panel(p.out, "Plugins and MCP servers");
  const groups = () => rowsOf(p, "Plugins and MCP servers");
  assert.equal(groups().length, 2, "built-in tools and slash commands have their own panels");
  assert.match(groups()[0].textContent, /^context-mode Plugin 12 KB 3 2 of 3 6.0 KB/);
  assert.match(groups()[1].textContent, /^github MCP server dead weight 0 0 of 3 16 KB/);
  assert.match(g.find("pop").textContent, /1 is dead weight: offered but never called, adding 16 KB to each request/);
  groups()[0].find("twist").listeners.click();
  assert.deepEqual(groups().map(r => r.has("child")), [false, true, true, false]);
  assert.match(groups()[2].textContent, /^skill ctx-stats 1.0 KB 1 1/);
  assert.equal(groups()[0].find("twist").attrs["aria-expanded"], "true");
  const b = panel(p.out, "Built-in tools");
  assert.match(b.textContent, /Read dead weight 0 0 of 3/);
  assert.match(b.textContent, /Bash not approved 2 28 KB 4 2 of 3 4.0 KB 1 \(25%\)/);
});

await test("shell commands explain why rtk hook rewrites are invisible, and the small lists and people render", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const sh = panel(p.out, "Shell commands");
  assert.match(sh.textContent, /git 20 KB 3 2/);
  assert.match(sh.textContent, /rtk go 8.0 KB 1 1 1 \(100%\)/);
  assert.match(sh.find("pop").textContent, /The rtk panel counts those/);
  assert.match(panel(p.out, "Skills").textContent, /context-mode:ctx-stats 1 1/);
  assert.match(panel(p.out, "Slash commands").textContent, /\/model 1 1/);
  assert.equal(panel(p.out, "Subagents"), undefined);
  const people = panel(p.out, "People");
  assert.match(people.textContent, /alice 6 2 75%/);
  assert.match(people.textContent, /Key b2b2b2b2 3 1 no reports/);
  assert.match(people.find("note").textContent, /no Fair Share person/);
  assert.match(p.out.find("foot").textContent, /Read 40 requests.*2 went uncounted.*1 couldn't be read, most recently: unexpected end of JSON input.*Keeps everything in \/home\/me\/.config\/pullsweight\/usage.db/);
});

await test("not approved lists each tool, agent and reason, and rtk says who reports", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const na = panel(p.out, "Not approved");
  assert.match(na.textContent, /Bash git Claude Code 1 1/);
  assert.match(na.textContent, /Bash ssh Claude Code 1 1/);
  assert.match(na.find("pop").textContent, /Auto mode: Claude Code's auto mode classifier denied it/);
  const rtk = panel(p.out, "rtk");
  assert.match(rtk.find("lede").textContent, /rtk rewrote 30 of 40 shell commands \(75%\) in 2 chats and saved about 125K tokens/);
  assert.match(rtk.textContent, /git 20 0 100%/);
  assert.match(rtk.find("pop").textContent, /Last reports: alice 30m ago\. No reports from carol\./);
});

await test("a share under one percent says so instead of 0%", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: { ...report, totals: { ...report.totals, calls: 4455, denied: 19 } } }] });
  await tick();
  assert.match(p.out.findAll(n => n.has("tile"))[2].textContent, /<1% of calls didn't run/);
});

await test("context-mode's savings show with readable names", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const c = panel(p.out, "context-mode");
  assert.match(c.find("lede").textContent, /context-mode kept 62 MB out of the model's context in 4 chats/);
  assert.match(c.textContent, /Reads it sent to its sandbox 271 62 MB/);
  assert.match(c.textContent, /Sandbox runs 183 1\.1 MB/);
});

await test("without rtk reports the panel and tile say how to get them", async () => {
  const none = { ...report, rtk: { rewritten: 0, passed: 0, saved_tokens: 0, chats: 0, programs: [] }, context_mode: { bytes_kept_out: 0, bytes_returned: 0, chats: 0, kinds: [] }, denied: [],
    people: report.people.map(x => ({ ...x, rtk_report: undefined })) };
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: none }] });
  await tick();
  assert.equal(panel(p.out, "Not approved"), undefined);
  assert.match(p.out.findAll(n => n.has("tile"))[3].textContent, /rtk rewrote No reports from any teammate yet/);
  assert.match(panel(p.out, "rtk").textContent, /on each teammate's computer.*Run the setup command of Fair Share.*No rtk reports yet\./);
  assert.equal(panel(p.out, "context-mode"), undefined);
});

await test("a range button and a person reload the report with them", async () => {
  const local = {};
  const p = page({ session: { "pullsweight-key": "k1" }, local, responses: [fairshare, { status: 200, body: report }, { status: 200, body: { ...report, range: "7d" } }, { status: 200, body: { ...report, range: "7d" } }] });
  await tick();
  const buttons = ["day", "week", "month"].map(s => p.key("span:" + s));
  assert.deepEqual(buttons.map(b => b.attrs["aria-pressed"]), ["true", "false", "false"]);
  buttons[1].listeners.click();
  await tick();
  assert.equal(local["pullsweight-span"], "week");
  assert.match(p.calls[2].url, /range=7d/);
  assert(panel(p.out, "Tool calls per day"));
  assert.equal(panel(p.out, "Tool calls per day").tag("rect").length, 3, "both hours fall on one day");
  const sel = p.els["#time"].tag("select")[0];
  sel.value = scope.bob;
  sel.listeners.change();
  await tick();
  assert.match(p.calls[3].url, new RegExp("range=7d&tz=-?\\d+&person=" + scope.bob + "&name=alice"));
  assert.equal(p.calls.length, 4, "Fair Share names are fetched once");
});

await test("a click during a refresh loads again afterwards with the new range", async () => {
  let release;
  const slow = new Promise(r => { release = r; });
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }, fairshare, { wait: slow, status: 200, body: report }, { status: 200, body: { ...report, range: "30d" } }] });
  await tick();
  p.els["#refresh"].listeners.click();
  await tick();
  await p.pick("month");
  await tick();
  assert.equal(p.calls.length, 4, "the click waits for the refresh");
  assert.equal(p.timer, "Refreshing...");
  release();
  await tick(); await tick();
  assert.equal(p.calls.length, 5);
  assert.match(p.calls[4].url, /range=30d/);
  assert(panel(p.out, "Tool calls per day"));
  assert.equal(p.timer, "Next refresh in 10:00");
});

await test("without Fair Share the report still loads, and an empty range says so", async () => {
  const empty = { ...report, totals: { calls: 0, errors: 0, bytes: 0, chats: 0, tool_chats: 0 }, groups: [], shell: [], skills: [], commands: [], people: [], clients: [], series: { groups: [], hours: [] } };
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [{ status: 404, body: {} }, { status: 200, body: empty }] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  assert.match(p.calls[1].url, /report\?from=\d+&to=\d+&range=24h&tz=-?\d+$/);
  assert.match(p.out.textContent, /No chats yet in the last 24 hours/);
  assert(p.els["#time"].tag("select")[0].hidden);
});

await test("a refused key goes back to the sign-in form, and signing in retries", async () => {
  const p = page({ session: { "pullsweight-key": "bad" }, responses: [{ status: 401, body: {} }, { status: 401, body: {} }, fairshare, { status: 200, body: report }] });
  await tick();
  assert(!p.els["#signin"].hidden);
  assert.equal(p.els["#msg"].textContent, "The proxy refused that management key.");
  assert.equal(p.session["pullsweight-key"], undefined);
  p.els["#key"].value = " good ";
  p.els["#signin"].listeners.submit({ preventDefault() {} });
  await tick();
  assert.equal(p.calls[3].auth, "Bearer good");
  assert.equal(p.session["pullsweight-key"], "good");
  assert(p.els["#signin"].hidden);
});

await test("the key from EasyCLIProxyAPI signs in by itself, and a network error is shown", async () => {
  const p = page({ local: { "cli-proxy-auth": JSON.stringify({ state: { managementKey: "app-key" } }) }, responses: [{ throws: "offline" }, { throws: "offline" }] });
  await tick();
  assert.equal(p.calls[0].auth, "Bearer app-key");
  assert.match(p.els["#msg"].textContent, /^Couldn't load the last 24 hours: the proxy didn't answer\. Next try at \d/);
  assert.match(p.hint(p.els["#msg"].tag("time")[0]).join(" / "), /^Sun, Dec 20, .+ \/ The page tries again, in 1m$/);
});

await test("with no key the sign-in form shows", async () => {
  const p = page({ responses: [] });
  await tick();
  assert(!p.els["#signin"].hidden);
  assert.equal(p.calls.length, 0);
});

// A report from a plugin with every field, and Fair Share's prices.
const rates = { from_ms: 0, requests: 900, new_per_m: 4.75, reread_per_m: 0.4, rereads: 7 };
const priced = r => ({ status: 200, body: { ...fairshare.body, rates: r } });
const daysAgo = n => Date.parse(now) / 1000 - n * 86400;
const [builtin, ctxGroup, commands, github] = report.groups;
const full = {
  ...report, data_since: "2026-11-01T09:00:00Z",
  saved: { rtk_tokens: 800000, ctx_tokens: 20000000, bars: [{ start: hour - 7200, rtk_tokens: 0, ctx_tokens: 15800000 }, { start: hour, rtk_tokens: 800000, ctx_tokens: 4200000 }] },
  sent_series: { groups: ["builtin:Bash", "plugin:context-mode"], hours: [[hour, 20000, 8000, 1000], [hour - 7200, 8000, 4000, 4000]] },
  dead_weight: { tools: 1, bytes_per_request: 15500, first_bytes: 4000000, resent_bytes: 200000000 },
  groups: [
    { ...builtin, idle: false, last_used: daysAgo(0), rows: builtin.rows.map(r => ({ ...r, idle: false, last_used: daysAgo(r.calls ? 0 : 12.5) })) },
    { ...ctxGroup, idle: false, last_used: daysAgo(0), rows: ctxGroup.rows.map(r => ({ ...r, idle: false, last_used: daysAgo(0) })) }, commands,
    { ...github, idle: true, last_used: 0, idle_first_bytes: 3600000, idle_resent_bytes: 180000000, rows: github.rows.map(r => ({ ...r, idle: true, last_used: 0, idle_first_bytes: 3600000, idle_resent_bytes: 180000000 })) },
  ],
  people: report.people.map(p => p.name === "alice" ? { ...p, saved_tokens: 20800000 } : p),
};
// For 7 and 30 days the plugin sends a bar per day, from midnight where the viewer is.
const daily = range => ({ ...full, range, saved: { ...full.saved, bars: full.saved.bars.map((b, i) => ({ ...b, start: new Date(2026, 11, 19 + i) / 1000 })) } });
const open = async (body, r = rates, more = []) => {
  // A person who used "7 days" before the update still has it.
  const p = page({ session: { "pullsweight-key": "k1" }, local: { "pullsweight-range": body.range }, responses: [r ? priced(r) : fairshare, { status: 200, body }, ...more] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  return p;
};
const tileOf = (p, title) => p.out.findAll(n => n.has("tile")).find(t => t.tag("h3")[0].textContent === title);
const value = t => t.tag("b")[0].textContent;
const cells = row => row.children.map(c => c.textContent);

await test("the first tile gives the saved dollars as a range, with the tokens and who reports", async () => {
  const p = await open(full), t = p.out.find("tile");
  assert.equal(t, tileOf(p, "Saved, at API prices"));
  // 20.8M x 4.75 = 98.80, and 20.8M x 7 x 0.40 = 58.24 more.
  assert.equal(value(t), "$99 to $157");
  assert.equal(t.find("sub").textContent, "20.8M tokens, reports from 1 of 2 people");
  assert.match(t.find("pop").textContent, /The low number counts each token once\. The high number adds the times agents would have sent it again\./);
  assert.equal(tileOf(p, "Chats"), undefined);
});

await test("without usable prices the page shows tokens and no dollar sign", async () => {
  for (const r of [null, { ...rates, new_per_m: 0 }, { ...rates, reread_per_m: 0 }, { ...rates, rereads: undefined }, { ...rates, new_per_m: "4.75" }]) {
    const p = await open(full, r), t = tileOf(p, "Saved");
    assert.equal(value(t), "20.8M tokens");
    assert.match(t.find("pop").textContent, /Dollars need prices from Fair Share 0\.18\.0 or newer\./);
    assert.equal(value(tileOf(p, "Dead weight")), "51.0M tokens");
    assert.match(tileOf(p, "Dead weight").find("pop").textContent, /Fair Share 0\.18\.0/);
    assert(!p.out.textContent.includes("$"), "no dollars");
    assert(!p.out.findAll(n => String(n.title || "").includes("$")).length, "no dollars on hover");
  }
});

await test("the saved tile says when nobody reports, and names the person picked", async () => {
  const none = { ...full, saved: { rtk_tokens: 0, ctx_tokens: 0, bars: [] }, people: full.people.map(x => ({ ...x, rtk_report: undefined, saved_tokens: undefined })) };
  let p = await open(none);
  assert.equal(value(tileOf(p, "Saved")), "No reports");
  assert.match(tileOf(p, "Saved").find("pop").textContent, /Install sqlite3/);
  assert.equal(panel(p.out, "Saved per hour"), undefined);
  p = await open(full, rates, [{ status: 200, body: full }]);
  const sel = p.els["#time"].tag("select")[0];
  sel.value = scope.alice;
  sel.listeners.change();
  await tick();
  assert.equal(tileOf(p, "Saved, at API prices").find("sub").textContent, "20.8M tokens, for alice");
});

await test("saved per hour stacks rtk and context-mode in dollars, with tokens on hover", async () => {
  const p = await open(full), c = panel(p.out, "Saved per hour");
  assert.equal(c.find("legend").textContent, "rtk $3.80 context-mode $95");
  assert.equal(c.tag("rect").length, 3);
  assert.deepEqual(c.findAll(n => n.has("ylab")).map(n => n.textContent), ["$50", "$100"]);
  c.find("plot").listeners.keydown({ key: "ArrowLeft", preventDefault() {} });
  // 5.0M x 4.75 = 23.75, split 3.80 and 19.95.
  assert.match(c.find("tip").textContent, /so far, 30 minutes in: \$24, 5\.0M tokens context-mode \$20, 4\.2M tokens rtk \$3\.80, 800K tokens/);
  const [a, b] = c.tag("rect").slice(1).map(r => Number(r.attrs.height));
  assert(Math.abs(b / (a + 2) - 4.2 / 0.8) < 0.01, "heights follow the tokens, with a gap between the two");
  const days = panel((await open(daily("7d"))).out, "Saved per day").tag("tr").slice(1, 3);
  assert.deepEqual(days.map(r => r.children[0].textContent.match(/\d+/)[0]), ["19", "20"], "each bar is on its own day");
  const iso = { ...full.saved, bars: full.saved.bars.map(b => ({ ...b, start: new Date(b.start * 1000).toISOString() })) };
  assert.equal(panel((await open({ ...full, saved: iso })).out, "Saved per hour").tag("rect").length, 3, "a start can be a time too");
  const swatch = (chart, name) => chart.find("legend").children.find(s => s.textContent.startsWith(name)).children[0].style.background;
  assert.equal(swatch(c, "context-mode"), swatch(panel(p.out, "Sent to the model per hour"), "context-mode"), "one color in both charts");
});

await test("People shows what each person saved, and how to set up the rest", async () => {
  const p = await open(full), rows = panel(p.out, "People").findAll(n => n.has("grid"));
  assert.deepEqual(cells(rows[0]), ["Person", "Saved", "Calls", "Chats", "rtk"]);
  assert.deepEqual(cells(rows[1]), ["alice", "$99", "6", "2", "75%"]);
  assert.deepEqual(p.hint(rows[1].children[1]), ["20.8M tokens, $99 to $157 at API prices"]);
  assert.equal(rows[1].find("bar").children[0].style.width, "100%");
  assert.match(rows[3].children[1].textContent, /^not set up .*Install sqlite3.*Run the setup command of Fair Share 0\.12\.0 or newer/);
  assert.match(rows[2].children[1].textContent, /^not set up .*This key belongs to no Fair Share person/);
  const old = panel((await open(report)).out, "People").findAll(n => n.has("grid"));
  assert.deepEqual(cells(old[0]), ["Person", "Calls", "Chats", "rtk"], "an older plugin has no Saved column");
});

await test("dead weight comes from 30 days of use, with its cost", async () => {
  const p = await open(full), t = tileOf(p, "Dead weight");
  // 1M tokens x 4.75 + 50M tokens x 0.40 = 4.75 + 20.
  assert.equal(value(t), "$25");
  assert.equal(t.find("sub").textContent, "in 30 days, about 16 KB in an average request");
  const g = panel(p.out, "Plugins and MCP servers"), row = rowsOf(p, "Plugins and MCP servers").find(x => x.textContent.startsWith("github"));
  assert.match(row.textContent, /^github MCP server never used in 30 days 0/);
  // 0.9M x 4.75 + 45M x 0.40 = 4.28 + 18.
  assert.equal(row.children[4].textContent, "$22");
  assert.deepEqual(p.hint(row.children[4]), ["16 KB in each request", "About $22 in 30 days, at API prices"]);
  assert(row.children[4].find("bar").has("idle"));
  assert.match(panel(p.out, "Built-in tools").textContent, /Read last used 12 days ago 0/);
  assert(!p.out.textContent.includes("is dead weight: offered"));
  const young = await open({ ...full, data_since: "2026-12-08T09:00:00Z" });
  assert.match(young.out.textContent, /github MCP server never used in 12 days/, "never claims more history than there is");
  assert.equal(value(tileOf(await open({ ...full, dead_weight: { tools: 0, bytes_per_request: 0, first_bytes: 0, resent_bytes: 0 } }), "Dead weight")), "None");
  const old = await open(report);
  assert.equal(tileOf(old, "Dead weight"), undefined);
  assert.match(panel(old.out, "Built-in tools").textContent, /Read dead weight 0/);
});

await test("the main chart starts with bytes sent and switches to calls", async () => {
  const p = await open(full), c = panel(p.out, "Sent to the model per hour");
  assert.equal(c.find("legend").textContent, "Bash context-mode Other");
  c.find("plot").listeners.keydown({ key: "ArrowLeft", preventDefault() {} });
  assert.match(c.find("tip").textContent, /: 29 KB Other 1\.0 KB context-mode 8\.0 KB Bash 20 KB/);
  const [sent, calls] = c.find("seg").tag("button");
  assert.deepEqual([sent.attrs["aria-pressed"], calls.attrs["aria-pressed"]], ["true", "false"]);
  calls.listeners.click();
  assert.equal(panel(p.out, "Sent to the model per hour"), undefined);
  assert.equal(panel(p.out, "Tool calls per hour").find("legend").textContent, "Built-in tools context-mode Other");
  assert.equal(p.calls.length, 2, "switching loads nothing");
  assert.equal(panel((await open(report)).out, "Tool calls per hour").find("seg"), undefined, "no switch without sent_series");
});

await test("the axis labels hours and days, with fewer on a phone", async () => {
  const labels = c => c.find("xaxis").children;
  const hours = labels(panel((await open(full)).out, "Sent to the model per hour"));
  assert.equal(hours.length, 8);
  assert.equal(hours.filter(s => !s.has("wide")).length, 4);
  const week = labels(panel((await open(daily("7d"))).out, "Sent to the model per day"));
  assert.equal(week.length, 7);
  assert.equal(week[6].textContent, "Today");
  assert.equal(labels(panel((await open(daily("30d"))).out, "Sent to the model per day")).length, 10);
});

await test("dragging across the chart zooms in, and Reset zoom goes back", async () => {
  const p = await open(full), main = () => panel(p.out, "Sent to the model per hour"), rows = () => barRows(main()).length;
  const drag = (a, b) => {
    const on = main().find("area").listeners;
    on.pointerdown({ clientX: a, button: 0 });
    on.pointermove({ clientX: b });
    assert.equal(main().find("brush").hidden, Math.abs(a - b) <= 4);
    on.pointerup({ clientX: b });
  };
  const reset = () => main().tag("button").find(b => b.textContent === "Reset zoom");
  assert.equal(rows(), 2);
  drag(200, 203);
  assert.equal(reset(), undefined, "a click doesn't zoom");
  drag(225, 238); // the last two of 24 bars, 10px each
  assert(reset());
  assert.equal(rows(), 1, "the earlier hour is out of view");
  assert.equal(barRows(panel(p.out, "Saved per hour")).length, 1, "the saved chart follows");
  reset().listeners.click();
  assert.equal(reset(), undefined);
  assert.equal(rows(), 2);
  main().find("plot").listeners.keydown({ key: "+", preventDefault() {} });
  assert(reset());
  main().find("plot").listeners.keydown({ key: "0", preventDefault() {} });
  assert.equal(reset(), undefined);
});

await test("zooming into one day of a week shows its hours, and a new range drops the zoom", async () => {
  const p = await open(daily("7d"), rates, [{ status: 200, body: full }]);
  const plus = () => p.out.findAll(n => n.has("plot"))[1].listeners.keydown({ key: "+", preventDefault() {} });
  plus();
  assert(panel(p.out, "Sent to the model per day"), "three days");
  plus();
  assert(panel(p.out, "Sent to the model per hour"), "one day, by the keyboard");
  p.out.tag("button").find(b => b.textContent === "Reset zoom").listeners.click();
  const on = panel(p.out, "Sent to the model per day").find("area").listeners;
  on.pointerdown({ clientX: 210, button: 0 });
  on.pointermove({ clientX: 230 });
  on.pointerup({ clientX: 230 });
  const c = panel(p.out, "Sent to the model per hour");
  assert.equal(barRows(c).length, 2, "both hours of today");
  await p.pick("day");
  await tick();
  assert(!p.out.textContent.includes("Reset zoom"));
});

await test("tables sort by what was sent, with bars, averages on hover and failure rates", async () => {
  const p = await open({ ...full, shell: [...report.shell].reverse() });
  const sh = panel(p.out, "Shell commands").findAll(n => n.has("grid"));
  assert.deepEqual(cells(sh[0]), ["Program", "Sent to the model", "Calls", "Chats", "Failed"]);
  assert.deepEqual(cells(sh[1]), ["git", "20 KB", "3", "2", ""]);
  assert.deepEqual(p.hint(sh[1].children[1]), ["6.7 KB per call on average"]);
  assert.equal(sh[2].find("bar").children[0].style.width, "40%");
  const bash = panel(p.out, "Built-in tools").findAll(n => n.has("grid"))[1];
  assert.equal(cells(bash)[5], "1 (25%)");
  assert.deepEqual(rowsOf(p, "Plugins and MCP servers").map(x => x.children[1].textContent), ["12 KB", ""]);
});

await test("eye buttons are labelled, stay open when tapped, and hold the old notes", async () => {
  const p = await open(full, rates, [priced(rates), { status: 200, body: full }]);
  const abouts = p.out.findAll(n => n.has("about"));
  for (const a of abouts) {
    const [b, pop] = a.children;
    assert.match(b.attrs["aria-label"], /^About /);
    assert.equal(b.attrs["aria-describedby"], pop.attrs.id);
  }
  assert.equal(new Set(abouts.map(a => a.children[1].attrs.id)).size, abouts.length, "ids are unique");
  const eye = () => tileOf(p, "Saved, at API prices").find("about");
  assert(!eye().has("open"));
  eye().children[0].listeners.click();
  assert(eye().has("open"));
  p.els["#refresh"].listeners.click();
  await tick();
  assert(eye().has("open"), "a refresh keeps it open");
  eye().children[0].listeners.keydown({ key: "Escape" });
  assert(!eye().has("open"));
  assert.equal(p.out.findAll(n => n.has("note")).length, 1, "only the note about unnamed keys is left");
});

await test("nothing from the server is parsed as HTML", async () => {
  assert(!/innerHTML|insertAdjacentHTML|outerHTML/.test(js));
  const bad = "<img src=x onerror=alert(1)>";
  const p = await open({ ...full, people: full.people.map(x => ({ ...x, name: bad })), shell: [{ ...report.shell[0], name: bad }] });
  assert(panel(p.out, "Shell commands").textContent.includes(bad));
  assert.equal(p.out.tag("img").length, 0);
});

// ---------- exact times ----------

const ok = body => ({ status: 200, body });
const app = { "cli-proxy-auth": JSON.stringify({ state: { managementKey: "app-key" } }) };
const later = minutes => Date.parse(now) + minutes * 60000;
// visit opens the page with the Management Center's key and what the browser kept.
const visit = async (local, minutes, responses = [], more = {}) => { const p = page({ local, responses, at: later(minutes), ...more }); await tick(); return p; };
const unix = t => Date.parse(t) / 1000;
// An answer to from and to, with the fields that are about now.
const live = {
  ...full, range: undefined, window: { from: unix("2026-12-19T13:00:00Z"), to: unix("2026-12-20T13:00:00Z") }, saved_since: unix("2026-12-05T10:00:00Z"),
  saved: { rtk_tokens: 800000, ctx_tokens: 20000000, hours: [[hour - 7200, 0, 15800000], [hour, 800000, 4200000]] },
  dead_weight: { ...full.dead_weight, from: unix("2026-11-21T00:00:00Z") },
  health: { ...report.health, started_at: "2026-12-18T09:12:00Z", last_error_at: "2026-12-20T08:00:00Z", save_error: "disk full", save_error_at: "2026-12-20T12:10:00Z" },
};
const FULL = /^(Sun|Mon|Tue|Wed|Thu|Fri|Sat), \w{3} \d+, \d\d:\d\d(:\d\d)?\s?[AP]M .*(GMT|UTC)/;

await test("every time shows its whole moment and what happened then, and every stretch both ends", async () => {
  const p = await open(live), all = [...p.out.findAll(n => n.has("when")), p.els["#updated"].children[1], p.els["#next"]];
  const said = all.map(e => [e.textContent, ...p.hint(e)]).filter(([text]) => !text.startsWith("$"));
  for (const [text, first, second] of said) {
    assert.match(first, FULL, text);
    assert(second, text + " says what it is");
  }
  const by = start => said.find(x => x[0].startsWith(start));
  assert.match(by("last used 12 days ago").join(" | "), /The last call, 12d 12h ago$/);
  assert.match(by("Updated")?.join(" | ") || said.at(-2).join(" | "), /The page read this report, just now$/);
  assert.match(said.at(-1).slice(1).join(" | "), /The page reads the report again, in 10m \| Last read .*, just now$/);
  assert.match(by("30 days")[1], / to .*, GMT|UTC/);
  assert.match(p.out.find("foot").textContent, /requests since .* 1 couldn't be read, most recently at .*: unexpected end.* Saving the usage file has failed since .*: disk full\. .*starting Sun, Nov 1\./);
  assert.match(p.hint(p.key("name")).join(" | "), / to Sun, Dec 20, .* \| Click to pick a date\.$/);
});

await test("times move on between reads, by the plugin's clock", async () => {
  // The browser's clock is an hour behind.
  const p = page({ session: { "pullsweight-key": "k1" }, at: Date.parse(now) - 3600000, responses: [priced(rates), ...[1, 2].map(() => ok({ ...live, now: "2026-12-20T12:30:00.000Z" }))] });
  await tick();
  const used = () => p.out.findAll(n => n.tagName === "time" && /^last used/.test(n.textContent))[0];
  assert.equal(used().textContent, "last used 12 days ago");
  assert.match(p.hint(p.els["#next"])[0], /, 12:40|, 07:40|, 06:10/, "the next read by the plugin's clock");
  p.on.pointerover({ target: used(), pointerType: "mouse" });
  await p.pass(120);
  assert.match(p.els["#hint"].textContent, /12d 12h ago/);
  await p.tab(true);
  await p.pass(12 * 3600);
  assert.equal(used().textContent, "last used 13 days ago");
});

await test("the tooltip opens by keyboard and tap, and Escape, scrolling and a tap elsewhere close it", async () => {
  const p = await open(live), h = p.els["#hint"], t = p.els["#updated"].children[1];
  t.focus();
  assert(h.hidden, "only the keyboard's focus shows it");
  t.blur();
  p.on.keydown({ key: "Tab" });
  t.focus();
  assert(!h.hidden && t.attrs["aria-describedby"] === "hint");
  p.on.scroll();
  assert(!h.hidden, "Tab scrolls to what it reaches");
  p.on.keydown({ key: "Escape" });
  assert(h.hidden && !t.attrs["aria-describedby"]);
  const tap = e => { p.on.pointerdown({ target: e, pointerType: "touch" }); p.on.pointerup({ target: e, pointerType: "touch" }); };
  tap(t);
  assert(!h.hidden);
  tap(t);
  assert(h.hidden, "a second tap closes it");
  tap(t);
  tap(p.out);
  assert(h.hidden);
});

await test("the page asks for the exact time it shows, across a clock change and with a clock that is behind", async () => {
  const asked = url => ["from", "to"].map(k => Number(url.match(new RegExp(k + "=(\\d+)"))[1]) * 1000);
  const at = new Date(2026, 10, 3, 9, 20).getTime(), at0 = new Date(at).toISOString();
  const p = page({ session: { "pullsweight-key": "k1" }, local: { "pullsweight-range": "7d" }, at, responses: [priced(rates), ok({ ...live, now: at0 })] });
  await tick();
  // New York's clocks went back on November 1.
  assert.deepEqual(asked(p.calls[1].url), [new Date(2026, 9, 28).getTime(), new Date(2026, 10, 4).getTime()]);
  const late = page({ session: { "pullsweight-key": "k1" }, at: Date.parse(now) - 7200000, responses: [priced(rates), ok({ ...live, now: "2026-12-20T12:30:00.000Z", window: { from: hour - 25 * 3600, to: hour - 3600 } }), ok({ ...live, now: "2026-12-20T12:30:00.000Z" })] });
  await tick();
  assert.equal(late.calls.length, 3, "that time was over, so it asks once more");
  assert.deepEqual(asked(late.calls[2].url), [(hour + 3600) * 1000 - 864e5, (hour + 3600) * 1000]);
  const bad = await visit({ ...app }, 0, [priced(rates), { status: 503, body: { error: "The usage file can't be read." } }]);
  assert.match(bad.els["#msg"].textContent, /^Couldn't load the last 24 hours: The usage file can't be read\. Next try at/);
});

// ---------- charts and tables ----------

// The 30 days as a plugin with every field sends them, with a server that is used and has an
// unused tool, one that is new, a tool with two spellings, and people who left or stopped.
const tool = (key, name, more) => ({ key, name, kind: "tool", calls: 0, errors: 0, bytes: 0, chats: 0, offered: 3, def_bytes: 4000, idle: false, last_used: 0, def_first_bytes: 400000, def_resent_bytes: 4000000, ...more });
const rich = {
  ...live,
  dead_weight: { from: unix("2026-11-20T12:30:00Z"), tools: 2, bytes_per_request: 6300, first_bytes: 1200000, resent_bytes: 40000000, list: [
    { group: "mcp:github", server: "github", key: "mcp__github__get_issue", name: "get_issue", def_bytes: 15500, first_bytes: 200000, resent_bytes: 30000000, chats: 9, last_used: 0, first_offered: unix("2026-12-01T10:00:00Z") },
    { group: "builtin", server: "Built-in tools", key: "Read", name: "Read", def_bytes: 2000, first_bytes: 1000000, resent_bytes: 10000000, chats: 12, last_used: unix("2026-10-30T10:00:00Z"), first_offered: unix("2026-10-01T10:00:00Z") }] },
  groups: [
    { ...full.groups[0], rows: [tool("Bash", "Bash", { calls: 4, errors: 1, bytes: 28000, chats: 2, agent: "Claude Code" }), tool("bash", "bash", { calls: 9, bytes: 900, chats: 1, agent: "OpenCode" })] },
    { id: "mcp:github", kind: "mcp", name: "github", calls: 5, errors: 0, bytes: 7000, chats: 2, offered: 3, def_bytes: 15500, idle: false, last_used: daysAgo(0), def_first_bytes: 900000, def_resent_bytes: 40000000, rows: [
      tool("mcp__github__search", "search", { calls: 5, bytes: 7000, chats: 2 }), tool("mcp__github__get_issue", "get_issue", { idle: true, first_offered: unix("2026-12-01T10:00:00Z") })] },
    { id: "mcp:tracker", kind: "mcp", name: "tracker", calls: 0, errors: 0, bytes: 0, chats: 0, offered: 1, def_bytes: 900, idle: true, new: true, first_offered: unix("2026-12-20T11:30:00Z"), last_used: 0, rows: [tool("mcp__tracker__add", "add", { idle: true, new: true, first_offered: unix("2026-12-20T11:30:00Z") })] },
  ],
  sent_series: { groups: ["builtin:Bash", "builtin:bash", "mcp:github"], hours: [[hour, 20000, 900, 5000, 0], [hour - 7200, 8000, 0, 2000, 0]] },
  people: [{ ...full.people[0], last_call: hour, rtk_commands: 40 }, { id: scope.bob, name: "bob", known: true, calls: 3, chats: 1, rtk_share: 0, rtk_report: "2026-12-12T09:00:00Z", saved_tokens: 0, last_call: hour },
    { id: "d4".repeat(32), name: "hugo", known: true, former: true, calls: 2, chats: 1, rtk_share: 0 }],
};
const click = async e => { for (let n = e; n; n = n.parent) n.listeners?.click?.({ target: e }); await tick(); };
const byFk = (p, fk) => p.out.findAll(n => n.dataset.fk === fk)[0];
const chartOf = (p, id) => byFk(p, "chart:" + id);

await test("the dead weight tile opens a list of the unused tools, the most expensive first", async () => {
  const p = await open(rich), t = tileOf(p, "Dead weight");
  assert.equal(t.find("sub").textContent, "in 30 days, about 6.3 KB in an average request");
  assert.equal(panel(p.out, "Dead weight"), undefined);
  assert.match(t.find("pop").textContent, /1 unused tool is less than 7 days old and not counted\./);
  await click(byFk(p, "dead"));
  assert.equal(byFk(p, "dead").attrs["aria-expanded"], "true");
  // 0.05M x 4.75 + 7.5M x 0.40 = 3.24, and 0.25M x 4.75 + 2.5M x 0.40 = 2.19.
  assert.deepEqual(rowsOf(p, "Dead weight").map(cells), [["get_issue github", "$3.24", "16 KB", "9", "never"], ["Read Built-in tools", "$2.19", "2.0 KB", "12", "Oct 30"]]);
  await click(byFk(p, "dead"));
  assert.equal(panel(p.out, "Dead weight"), undefined);
});

// One tool that Claude Code calls and Gemini CLI only carries, and one that neither calls.
const pairOf = (name, a, b, more) => ({ ...tool("mcp__linear__" + name, name), offered: 6, def_first_bytes: 800000, def_resent_bytes: 8000000, ...more,
  names: [tool("mcp__linear__" + name, name, { agent: "Claude Code", ...a }), tool("linear__" + name, name, { agent: "Gemini CLI", ...b })] });
const find = pairOf("find", { calls: 5, bytes: 7000, chats: 2, last_used: hour }, { idle: true }, { calls: 5, bytes: 7000, chats: 2, last_used: hour, unused_in: "Gemini CLI" });
const linear = { id: "mcp:linear", kind: "mcp", name: "linear", calls: 5, errors: 0, bytes: 7000, chats: 2, offered: 6, def_bytes: 16000, idle: false, last_used: hour, def_first_bytes: 1600000, def_resent_bytes: 16000000,
  rows: [find, pairOf("save", { idle: true }, { idle: true }, { idle: true })] };
const twoNames = { ...rich, groups: [rich.groups[0], linear], dead_weight: { ...rich.dead_weight, tools: 1,
  list: [{ group: "mcp:linear", server: "linear", key: "mcp__linear__save", name: "save", def_bytes: 4000, first_bytes: 800000, resent_bytes: 8000000, chats: 6, last_used: 0, first_offered: unix("2026-10-01T10:00:00Z") }],
  part: [{ group: "mcp:linear", server: "linear", key: "linear__find", name: "find", def_bytes: 4000, first_bytes: 400000, resent_bytes: 4000000, chats: 3, last_used: hour, first_offered: unix("2026-10-01T10:00:00Z"), unused_in: "Gemini CLI" }] } };

await test("a tool with two names has one row, which opens to both", async () => {
  const p = await open(twoNames), g = () => rowsOf(p, "Plugins and MCP servers"), firsts = () => g().slice(1).map(r => r.children[0].textContent);
  // Only the tool that nobody calls is unused.
  assert.match(g()[0].textContent, /^linear MCP server 1 unused tool 7\.0 KB 5/);
  await click(g()[0].find("twist"));
  assert.deepEqual(firsts(), ["find unused in Gemini CLI", "save never used in 30 days"]);
  assert.match(g()[1].textContent, /7\.0 KB 5 2 of 6 \$1\.75/); // 0.2M x 4.75 + 2M x 0.40
  assert.match(p.hint(g()[1].children[4])[0], /^Up to 4\.0 KB in each request$/);
  await click(g()[1].find("twist"));
  assert.deepEqual(firsts(), ["find unused in Gemini CLI", "mcp__linear__find Claude Code", "linear__find Gemini CLI never used in 30 days", "save never used in 30 days"]);
  assert.match(g()[2].textContent, /7\.0 KB 5 2 of 3/);
  assert.match(g()[3].textContent, / 0 0 of 3 /);
  // Sorting keeps the names under their tool.
  await click(byFk(p, "sort:groups:name"));
  assert.deepEqual(firsts().map(x => x.split(" ")[0]), ["find", "linear__find", "mcp__linear__find", "save"]);
  assert.match(panel(p.out, "Plugins and MCP servers").find("pop").textContent, /Such a tool has one row\./);
  assert(!/one row/.test(panel((await open(rich)).out, "Plugins and MCP servers").find("pop").textContent));
});

await test("the search finds a tool by each of its full names", async () => {
  const p = await open(twoNames), type = async q => { const f = p.out.findAll(n => n.dataset.fk === "find")[0]; f.value = q; f.listeners.input(); await tick(); };
  const found = async q => { await type(q); return rowsOf(p, "Plugins and MCP servers").map(r => r.children[0].textContent.split(" ")[0]); };
  assert.deepEqual(await found("linear__find"), ["linear", "find", "mcp__linear__find", "linear__find"]);
  assert.deepEqual(await found("mcp__linear__find"), ["linear", "find", "mcp__linear__find", "linear__find"]);
  assert.deepEqual(await found("find"), ["linear", "find"], "the short name needs no explanation");
  assert.deepEqual(await found("linear"), ["linear", "find", "save"], "a server's name opens the server and not its tools");
  const q = await open(rich), f = q.out.findAll(n => n.dataset.fk === "find")[0];
  f.value = "mcp__github__search"; f.listeners.input(); await tick();
  assert.deepEqual(rowsOf(q, "Plugins and MCP servers").map(r => r.children[0].textContent.split(" ")[0]), ["github", "search"], "a tool with one name too");
  await type("mcp__nothing");
  assert.equal(panel(p.out, "Plugins and MCP servers"), undefined);
  await type("mcp");
  assert.equal(panel(p.out, "Plugins and MCP servers"), undefined, "a prefix that most tools have finds none of them");
});

await test("dead weight has the cost of a definition that only some agents send for nothing", async () => {
  const p = await open(twoNames), t = tileOf(p, "Dead weight");
  assert.equal(byFk(p, "dead").textContent, "1 unused tool, 1 in some agents");
  assert.match(t.find("pop").textContent, /1 tool is used in one agent, while others send a definition of their own for nothing\./);
  await click(byFk(p, "dead"));
  assert.match(panel(p.out, "Dead weight").textContent, /Definitions nobody used in 30 days/);
  assert.deepEqual(rowsOf(p, "Dead weight").map(r => [r.children[0].textContent, r.children[4].textContent]), [["save linear", "never"], ["find linear unused in Gemini CLI", "Dec 20"]]);
  // Without a tool that nobody uses there is still something to see.
  const q = await open({ ...twoNames, dead_weight: { ...twoNames.dead_weight, tools: 0, list: [] } });
  assert.equal(byFk(q, "dead").textContent, "1 tool unused in some agents");
  assert(!/0 tools/.test(tileOf(q, "Dead weight").textContent));
  assert.match(tileOf(q, "Dead weight").textContent, /\$/);
  // Codex may have called it.
  const c = await open({ ...twoNames, groups: [rich.groups[0], { ...linear, rows: [pairOf("find", { calls: 5, last_used: hour }, { unseen: true }, { calls: 5, last_used: hour, unseen_in: "Codex" })] }],
    dead_weight: { from: rich.dead_weight.from, tools: 0, bytes_per_request: 0, first_bytes: 0, resent_bytes: 0, list: [], unseen: { tools: 2, part: 1, first_bytes: 400000, resent_bytes: 4000000 } } });
  assert.match(tileOf(c, "Dead weight").textContent, /2 tools had no call the plugin saw, 1 tool had none in some agents, and cost \$0\.88\. .* None no unused tools/);
  await click(rowsOf(c, "Plugins and MCP servers")[0].find("twist"));
  assert.equal(rowsOf(c, "Plugins and MCP servers")[1].children[0].textContent, "find no call seen in Codex");
});

await test("rows say what is unused, new or another agent's, and every definition has a price", async () => {
  const p = await open(rich), g = () => rowsOf(p, "Plugins and MCP servers");
  assert.match(g()[0].textContent, /^github MCP server 1 unused tool 7\.0 KB 5 2 of 3 \$5\.07/);
  assert.match(g()[1].textContent, /^tracker MCP server new, not used yet 0/);
  await click(g()[0].find("twist"));
  assert(!/unused tool/.test(g()[0].textContent), "an open row shows them");
  assert.match(g()[2].textContent, /^get_issue never used since Dec 1 0/);
  assert.deepEqual(rowsOf(p, "Built-in tools").map(r => r.children[0].textContent), ["Bash Claude Code", "bash OpenCode"]);
  assert.match(chartOf(p, "main").attrs["aria-valuetext"], /Bash, Claude Code 20 KB/);
  // In a time that is over nothing says anything about now.
  const { dead_weight, ...rest } = rich, past = await open({ ...rest, groups: rest.groups.map(({ idle, ...x }) => ({ ...x, new: undefined, rows: x.rows.map(({ idle, ...r }) => ({ ...r, new: undefined })) })) });
  assert(!/dead weight|unused|never used|last used/i.test(past.out.find("tables").textContent + past.out.find("tiles").textContent));
});

await test("a computer that stopped reporting says so, and someone who left needs no setup", async () => {
  const p = await open(rich), sub = tileOf(p, "Saved, at API prices").find("sub");
  assert.equal(sub.textContent, "20.8M tokens, reports from 2 of 2 people, 1 stopped");
  assert.match(p.hint(sub.find("when"))[0], /^bob, last report 8 days ago, Sat, Dec 12, .+ (GMT|UTC)\S*$/);
  const row = n => rowsOf(p, "People").find(r => r.textContent.includes(n));
  assert.deepEqual(cells(row("bob")), ["bob", "last report 8 days ago", "3", "1", ""]);
  assert.deepEqual(cells(row("hugo")), ["hugo removed", "", "2", "1", ""]);
  const q = await open(full), sent = page({ session: { "pullsweight-key": "k1" }, responses: [{ status: 200, body: { ...fairshare.body, former: ["hugo", "alice"] } }, ok(rich)] });
  await tick();
  assert.match(sent.calls[1].url, /&name=carol&former=hugo$/, "names that are on the list again aren't former");
  assert(q.out);
});

await test("the rtk tile tells nobody ever apart from nothing now", async () => {
  const quiet = { ...rich, rtk: { rewritten: 0, passed: 0, saved_tokens: 0, chats: 0, programs: [] } }, p = await open(quiet, rates, [ok(quiet)]);
  assert.match(tileOf(p, "rtk rewrote").textContent, /None shell commands in the last 24 hours$/);
  await p.person("d4".repeat(32));
  assert.match(tileOf(p, "rtk rewrote").textContent, /No reports from hugo yet$/);
});

await test("a tool keeps its color for the visit, and teal and yellow are only rtk's and context-mode's", async () => {
  const group = (...ids) => ({ ...full, sent_series: { groups: ids, hours: [[hour, ...ids.map((_, i) => 100 - i), 0]] } });
  const p = await open(group("builtin:Bash", "plugin:context-mode", "builtin:Grep"), rates, [ok({ ...group("mcp:a", "mcp:b", "mcp:c", "builtin:Grep", "mcp:d", "builtin:Bash"), range: "7d" })]);
  const colors = () => Object.fromEntries(panel(p.out, panel(p.out, "Sent to the model per day") ? "Sent to the model per day" : "Sent to the model per hour").find("legend").children.map(b => [b.textContent, b.children[0].style.background + (b.children[0].style.opacity < 1 ? " lighter" : "")]));
  const one = colors();
  assert.deepEqual(one, { Bash: "var(--s2)", Grep: "var(--s1)", "context-mode": "var(--s4)" });
  await p.pick("week");
  const two = colors();
  assert.equal(two.Grep, one.Grep);
  assert.equal(new Set(Object.values(two)).size, Object.keys(two).length, "no two alike");
  assert(!Object.values(two).some(c => /--s3|--s4/.test(c)));
  await p.pick("day");
  assert.deepEqual(colors(), one);
});

await test("both charts share the zoom and the bar pointed at, and the label has the hours", async () => {
  const p = await open(rich), on = chartOf(p, "saved").find("area").listeners;
  assert.match(panel(p.out, "Saved per hour").textContent, /Drag to zoom/);
  on.pointerdown({ clientX: 201, button: 0 });
  on.pointermove({ clientX: 235 });
  assert.equal(p.out.findAll(n => n.has("tip") && !n.hidden).length, 2, "a tooltip in each");
  assert.deepEqual(p.out.findAll(n => n.has("band")).map(n => n.hidden), [false, false]);
  on.pointerup({ clientX: 235 });
  const label = title => panel(p.out, title).find("head").find("row").find("sub").textContent;
  assert.equal(label("Saved per hour"), label("Sent to the model per hour"));
  assert.match(label("Saved per hour"), /^Sun, Dec 20, \d\d:\d\d\s[AP]M to \d\d:\d\d\s[AP]M$/);
  await click(byFk(p, "unzoom:saved"));
  assert.equal(doc.activeElement.dataset.fk, "chart:saved");
  assert(!byFk(p, "unzoom:main"));
});

await test("the running bar is lighter, time before the records is hatched, and a small bar is seen", async () => {
  const p = await open({ ...rich, data_since: "2026-12-19T22:00:00Z", sent_series: { groups: ["builtin:Bash"], hours: [[hour, 1e6, 0], [hour - 3600, 10, 0]] } }), c = panel(p.out, "Sent to the model per hour");
  assert.deepEqual(c.tag("g").map(g => Number(g.attrs.opacity)).filter(o => o < 1), [.5]);
  assert.equal(c.find("hatch").style.width, "37.5%");
  assert.match(c.find("hatch").textContent, /^No data before /);
  assert.deepEqual(c.tag("rect").map(r => Number(r.attrs.height) >= 2), [true, true]);
  const plot = chartOf(p, "main");
  plot.listeners.keydown({ key: "Home", preventDefault() {} });
  assert.match(plot.find("tip").textContent, /: No data before /);
  assert.match(plot.attrs["aria-valuetext"], /No data before/, "a screen reader hears it too");
  assert.equal(panel(p.out, "Saved per hour").find("hatch"), undefined, "savings began earlier");
});

await test("the legend shows one series alone from the base line, and a second click brings all back", async () => {
  const p = await open(full), c = () => panel(p.out, "Sent to the model per hour"), rects = c().tag("rect").length;
  c().find("legend").children[0].listeners.pointerenter({});
  assert.deepEqual([...new Set(c().tag("rect").map(r => String(r.attrs.opacity)))].sort(), ["0.2", "1"]);
  const fk = c().find("legend").children[1].dataset.fk;
  await click(byFk(p, fk));
  assert.equal(byFk(p, fk).attrs["aria-pressed"], "true");
  assert(c().tag("rect").length < rects);
  assert(c().tag("rect").every(r => Math.abs(Number(r.attrs.y) + Number(r.attrs.height) - 170) < 0.01));
  await click(byFk(p, fk));
  assert.equal(c().tag("rect").length, rects);
});

await test("tables sort by any column, remember it, and one field finds a tool in all of them", async () => {
  const local = { "cli-proxy-auth": JSON.stringify({ state: { managementKey: "app-key" } }) }, p = await visit(local, 0, [priced(rates), ok(rich)]);
  const names = () => rowsOf(p, "Built-in tools").map(r => r.children[0].textContent.split(" ")[0]);
  await click(byFk(p, "sort:builtins:calls"));
  assert.deepEqual(names(), ["bash", "Bash"]);
  assert.equal(byFk(p, "sort:builtins:calls").parent.attrs["aria-sort"], "descending");
  await click(byFk(p, "sort:builtins:calls"));
  assert.deepEqual(names(), ["Bash", "bash"]);
  assert.deepEqual(JSON.parse(local["pullsweight-sorts"]), { builtins: ["calls", 1] });
  const field = p.out.tag("input")[0], find = t => { field.value = t; field.listeners.input({}); };
  find("GET_ISS");
  assert.deepEqual(rowsOf(p, "Plugins and MCP servers").map(r => r.children[0].find("twist") ? "server" : r.children[0].textContent.split(" ")[0]), ["server", "get_issue"]);
  assert.equal(panel(p.out, "Shell commands"), undefined);
  find("zzz");
  assert.match(p.out.find("find").textContent, /No tool has "zzz" in its name/);
  await p.refresh();
  assert.equal(p.out.tag("input")[0], field, "a refresh leaves the field alone");
  find("");
  assert(panel(p.out, "Shell commands"));
});

await test("long lists end with how many more there are", async () => {
  const p = await open({ ...rich, skills: Array.from({ length: 23 }, (_, i) => ({ name: "skill-" + i, calls: 40 - i, errors: 0, bytes: 0, chats: 1 })) });
  assert.equal(rowsOf(p, "Skills").length, 15);
  await click(p.out.tag("button").find(b => b.textContent === "Show 8 more"));
  assert.equal(rowsOf(p, "Skills").length, 23);
});

await test("a phone shows the hidden columns of a row that opens", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, narrow: true, responses: [priced(rates), ok(rich)] });
  await tick();
  const row = rowsOf(p, "Built-in tools")[0];
  assert.equal(p.out.find("facts"), undefined);
  await click(row.find("twist"));
  assert.match(p.out.find("facts").textContent, /^Chats 2 of 3 Definition, 30 days \$0\.88 Failed 1 \(25%\)$/);
  assert.equal(p.timer, "Next refresh in 10:00");
  assert.match(src, /#words i\{display:none\}/, "a phone says \"in 10:00\"");
});

await test("the first read says that it is loading, and a failed one can be tried again", async () => {
  let release;
  const p = await visit({ ...app }, 0, [priced(rates), { status: 503, body: {}, wait: new Promise(r => { release = r; }) }, priced(rates), ok(rich)]);
  assert.equal(p.els["#msg"].textContent, "Loading the usage report...");
  assert(!p.els["#refresh"].hidden);
  release();
  await tick(); await tick();
  assert.match(p.els["#msg"].textContent, /^Couldn't load the last 24 hours: the proxy answered HTTP 503\. Next try at .* Try again$/);
  await click(p.els["#msg"].tag("button")[0]);
  assert.equal(p.els["#msg"].textContent, "");
  assert(tileOf(p, "Tool calls"));
});

await test("a picked range is pressed at once, over the old numbers, dimmed until the answer", async () => {
  let release;
  const p = await open(full, rates, [{ status: 502, wait: new Promise(r => { release = r; }) }]);
  await p.pick("month");
  const state = () => [p.out.className, p.out.attrs["aria-busy"], ["day", "week", "month"].map(s => p.key("span:" + s).attrs["aria-pressed"]).join()];
  assert.deepEqual(state(), ["old", "true", "false,false,true"]);
  release();
  await tick(); await tick();
  assert.deepEqual(state(), ["old", "false", "false,false,true"], "the old numbers never pass for the new time's");
  assert.match(p.els["#msg"].textContent, /^Couldn't load the last 30 days: /);
  await p.pick("day");
  assert.equal(p.out.className, "");
});

await test("someone without data in a time keeps their name, with a way back to everyone", async () => {
  const none = { ...full, people: full.people.filter(x => x.name !== "carol"), totals: { calls: 0, errors: 0, denied: 0, bytes: 0, chats: 0, tool_chats: 0 }, saved: { rtk_tokens: 0, ctx_tokens: 0, bars: [] } };
  const p = await open(full, rates, [ok(none), ok(full)]);
  await p.person("c3".repeat(32));
  assert.match(p.out.textContent, /No chats from carol in the last 24 hours Show everyone/);
  assert.deepEqual(p.els["#time"].tag("option").filter(o => o.value === p.els["#time"].tag("select")[0].value).map(o => o.textContent), ["carol"]);
  assert(rowsOf(p, "People").some(r => r.find("current")?.textContent === "carol"));
  await click(byFk(p, "everyone"));
  assert(tileOf(p, "Tool calls"));
});

await test("focus and the moment under the keyboard survive a refresh", async () => {
  const again = [priced(rates), ok(full)], p = await open(full, rates, [...again, ...again, ...again, ...again]);
  byFk(p, "sort:shell:calls").focus();
  await p.refresh();
  assert.equal(doc.activeElement, byFk(p, "sort:shell:calls"));
  byFk(p, "table-main").focus();
  await p.refresh();
  assert.equal(doc.activeElement, byFk(p, "table-main"));
  byFk(p, "table-main").focus();
  p.els["#updated"].tag("time")[0].focus();
  await p.pass(600);
  assert.equal(doc.activeElement, p.els["#updated"].tag("time")[0]);
  const c = chartOf(p, "main");
  c.focus();
  c.listeners.keydown({ key: "ArrowLeft", preventDefault() {} });
  const said = c.find("tip").textContent;
  await p.refresh();
  assert(chartOf(p, "main") !== c && doc.activeElement === chartOf(p, "main"));
  assert.equal(chartOf(p, "main").find("tip").textContent, said);
  c.listeners.keydown({ key: "ArrowLeft", shiftKey: true, preventDefault() { throw new Error("Shift and an arrow move the time shown"); } });
});

await test("hours are labelled at round local times, wherever the hours of the data begin", async () => {
  const p = await open(live);
  const labels = panel(p.out, "Sent to the model per hour").find("xaxis").children.map(x => x.textContent);
  assert(labels.length >= 6 && labels.every(x => /^\d\d:00\s[AP]M$|^Dec 20$/.test(x)), labels.join());
});

// ---------- when the page reads ----------

// kept is the browser's copy after one visit.
const kept = async (body = full) => { const local = { ...app }; await visit(local, 0, [priced(rates), ok(body)]); return local; };

await test("the page reads 10 minutes after the last read and not before, and the header counts down", async () => {
  const p = await open(full, rates, [priced(rates), ok({ ...full, totals: { ...full.totals, calls: 77 } })]);
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(p.every, 1000);
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 10:00", 100]);
  await p.pass(139);
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 7:41", 77]);
  await p.pass(460);
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 0:01", 0]);
  assert.deepEqual(p.asked(), []);
  await p.pass(1);
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(value(tileOf(p, "Tool calls")), "77");
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 10:00", 100]);
});

await test("a click on Refresh reads at once and starts the 10 minutes again", async () => {
  let release;
  const p = await open(full, rates, [priced(rates), { ...ok(full), wait: new Promise(r => { release = r; }) }]);
  await p.pass(300);
  p.asked();
  await p.refresh();
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(p.timer, "Refreshing...");
  release();
  await tick();
  assert.equal(p.timer, "Next refresh in 10:00");
  await p.pass(599);
  assert.deepEqual(p.asked(), []);
});

await test("a failed read tries again after a minute and keeps the report on screen", async () => {
  const p = await open(full, rates, [priced(rates), { status: 502 }, priced(rates), ok(full)]);
  await p.pass(600);
  assert.match(p.els["#msg"].textContent, /^Couldn't load the last 24 hours: the proxy answered HTTP 502\. Next try at /);
  assert(tileOf(p, "Tool calls"));
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 1:00", 10]);
  p.asked();
  await p.pass(59);
  assert.deepEqual(p.asked(), []);
  await p.pass(1);
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(p.els["#msg"].textContent, "");
  assert.equal(p.timer, "Next refresh in 10:00");
});

await test("setting the computer's clock back doesn't stop the timer", async () => {
  const p = await open(full, rates, [priced(rates), ok(full)]);
  await p.pass(120);
  p.asked();
  await p.pass(-3600);
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(p.timer, "Next refresh in 10:00");
});

await test("a first read that fails shows no timer and tries again after a minute too", async () => {
  const p = await visit({ ...app }, 0, [{ throws: "offline" }, { throws: "offline" }, priced(rates), ok(full)]);
  assert.equal(p.timer, "");
  await p.pass(59);
  assert.equal(p.calls.length, 2);
  await p.pass(1);
  assert.equal(p.calls.length, 4);
  assert.equal(p.timer, "Next refresh in 10:00");
});

await test("a hidden tab reads nothing, and a read that came due happens when the tab shows", async () => {
  const p = await open(full, rates, [priced(rates), ok(full)]);
  p.asked();
  await p.tab(true);
  await p.pass(300);
  await p.tab(false);
  assert.deepEqual(p.asked(), [], "not due yet");
  assert.equal(p.timer, "Next refresh in 5:00");
  await p.tab(true);
  await p.pass(4000);
  assert.deepEqual(p.asked(), []);
  await p.tab(false);
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
});

await test("coming back within 10 minutes draws the copy, dollars and all, without a request", async () => {
  const local = { ...app }, first = await visit(local, 0, [priced(rates), ok(full)]);
  const p = await visit(local, 4);
  assert.deepEqual(p.asked(), []);
  const still = t => t.replace(/\d+m ago/g, "ago");
  assert.equal(still(p.out.textContent), still(first.out.textContent));
  assert.match(value(tileOf(p, "Saved, at API prices")), /^\$99/);
  assert.equal(p.els["#updated"].textContent, first.els["#updated"].textContent, "the time of the read, not of the visit");
  assert(p.els["#signin"].hidden && !p.els["#refresh"].hidden);
  assert.deepEqual([p.timer, p.ring], ["Next refresh in 6:00", 60]);
  await p.pass(359);
  assert.deepEqual(p.asked(), []);
  await p.pass(1);
  assert.deepEqual(p.asked(), ["fairshare", "24h"], "10 minutes after the read");
});

await test("coming back after 10 minutes draws the old copy first and then reads once", async () => {
  const local = await kept();
  let release;
  const p = await visit(local, 10, [priced(rates), { ...ok({ ...full, totals: { ...full.totals, calls: 77 } }), wait: new Promise(r => { release = r; }) }]);
  assert.equal(value(tileOf(p, "Tool calls")), "9");
  assert.equal(p.timer, "Refreshing...");
  release();
  await tick(); await tick();
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert.equal(value(tileOf(p, "Tool calls")), "77");
  assert.equal(p.els["#updated"].textContent, "Updated " + new Date(later(10)).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" }).replace(/\s(?=\p{L})/u, "\u00a0"));
  const old = await visit(await kept(), 3 * 1440, [{ throws: "offline" }, { throws: "offline" }]);
  assert.match(old.els["#updated"].textContent, /^Updated .*20.*, \d/, "a copy from another day says which");
  assert.match(old.els["#msg"].textContent, /^Couldn't load the last 24 hours: the proxy didn't answer\. /);
});

await test("the copy lives where its key does, with the version, the time and no key", async () => {
  const typed = await visit({}, 0, [priced(rates), ok(full)]), local = await kept();
  typed.els["#key"].value = "k1";
  typed.els["#signin"].listeners.submit({ preventDefault() {} });
  await tick();
  assert.equal(typed.local[COPY], undefined);
  for (const text of [typed.session[COPY], local[COPY]]) {
    const c = JSON.parse(text);
    assert.equal(c.version, "{{version}}");
    assert.deepEqual(c.views.day, { at: Date.parse(now), data: { ...full, win: { span: "day", end: null } } });
    assert(!/"k1"|app-key/.test(text));
  }
  const p = page({ session: typed.session, responses: [], at: later(5) });
  await tick();
  assert.equal(p.timer, "Next refresh in 5:00", "a typed key finds its copy again");
});

await test("a copy that is broken, from another version or from the future is ignored", async () => {
  const text = (await kept())[COPY];
  for (const bad of ["{", "null", "[]", text.replace("{{version}}", "0.0.1"), text.replaceAll(String(Date.parse(now)), String(later(6)))]) {
    let release;
    const p = await visit({ ...app, [COPY]: bad }, 5, [{ ...priced(rates), wait: new Promise(r => { release = r; }) }, ok(full)]);
    assert.equal(p.out.textContent, "", "nothing from " + bad.slice(0, 30));
    release();
    await tick();
    assert.deepEqual(p.asked(), ["fairshare", "24h"]);
    assert.equal(p.timer, "Next refresh in 10:00");
  }
});

await test("a refused key and a visit without a key remove the copy and the timer", async () => {
  for (const status of [401, 403]) {
    const local = await kept(), session = { [COPY]: local[COPY] };
    const p = await visit(local, 11, [{ status }, { status }], { session });
    assert(!p.els["#signin"].hidden);
    assert.deepEqual([p.timer, p.out.textContent, local[COPY], session[COPY]], ["", "", undefined, undefined]);
    await p.pass(3600);
    assert.equal(p.calls.length, 2, "a refused key isn't tried again");
  }
  const { [COPY]: text } = await kept(), local = { [COPY]: text }, session = { [COPY]: text };
  const p = await visit(local, 1, [], { session });
  assert.deepEqual([p.timer, p.out.textContent, local[COPY], session[COPY]], ["", "", undefined, undefined]);
  assert(!p.els["#signin"].hidden);
  assert.match(src, /#next\[hidden\]\{display:none\}/, "display:inline-flex would beat the hidden attribute");
});

await test("the page works when storage throws or is full", async () => {
  const no = () => { throw new Error("denied"); };
  let p = await visit({}, 0, [], { storage: { getItem: no, setItem: no, removeItem: no } });
  assert(!p.els["#signin"].hidden);
  p = await visit({}, 0, [priced(rates), ok(full), ok(daily("7d"))], { storage: { getItem: k => app[k] || null, setItem: no, removeItem() {} } });
  assert.equal(p.els["#msg"].textContent, "");
  await p.pick("week");
  await p.pick("day");
  assert.deepEqual(p.asked(), ["fairshare", "24h", "7d"], "the copies in memory still work");
  assert.equal(p.timer, "Next refresh in 10:00");
});

await test("a range or person read in the last 10 minutes draws at once, and the timer follows the view", async () => {
  const p = await open(full, rates, [ok(daily("7d")), ok(full), priced(rates), ok(full), ok({ ...daily("7d"), totals: { ...full.totals, calls: 77 } })]);
  const updated = p.els["#updated"].textContent;
  p.asked();
  await p.pass(240);
  await p.pick("week");
  assert.deepEqual(p.asked(), ["7d"], "a pick doesn't ask Fair Share");
  assert.equal(p.timer, "Next refresh in 10:00");
  await p.pick("day");
  assert.deepEqual([p.asked(), p.timer, p.els["#updated"].textContent], [[], "Next refresh in 6:00", updated]);
  assert(panel(p.out, "Sent to the model per hour"));
  await p.person(scope.bob);
  assert.deepEqual([p.asked(), p.timer], [["24h person"], "Next refresh in 10:00"]);
  await p.person("");
  assert.deepEqual([p.asked(), p.timer], [[], "Next refresh in 6:00"]);
  await p.pass(360);
  assert.deepEqual(p.asked(), ["fairshare", "24h"], "only the view on screen is read again");
  await p.pick("week");
  assert.deepEqual([p.asked(), p.timer], [[], "Next refresh in 4:00"]);
  await p.pick("day");
  await p.pass(240);
  await p.pick("week");
  assert.deepEqual([p.asked(), p.timer], [["7d"], "Next refresh in 10:00"], "10 minutes old, so read");
  assert.equal(value(tileOf(p, "Tool calls")), "77");
});

await test("the browser keeps the three ranges for everyone and no single person", async () => {
  const local = { ...app }, p = await visit(local, 0, [priced(rates), ok(full), ok(daily("7d")), ok(daily("30d")), ok({ ...daily("30d"), totals: { ...full.totals, calls: 1 } })]);
  await p.pick("week");
  await p.pass(60);
  await p.pick("month");
  await p.person(scope.alice);
  const views = JSON.parse(local[COPY]).views;
  assert.deepEqual(Object.keys(views), ["day", "week", "month"]);
  assert.equal(views.month.data.totals.calls, 9, "not alice's");
  const back = await visit(local, 5, [ok(full)]);
  assert.equal(back.timer, "Next refresh in 6:00", "30 days, read a minute later");
  await back.pick("day");
  await back.pick("week");
  assert.deepEqual([back.asked(), back.timer], [[], "Next refresh in 5:00"]);
  await back.person(scope.alice);
  assert.match(back.calls[0].url, /range=7d&.*person=.*&name=alice&name=carol$/, "with the names from the copy");
  assert.deepEqual(back.asked(), ["7d person"]);
});

await test("each refresh asks Fair Share again, and an error there keeps the earlier names and prices", async () => {
  const p = await open(full, rates, [{ status: 500 }, ok(full), priced({ ...rates, new_per_m: 9.5 }), ok(full), { status: 404 }, ok(full)]);
  await p.refresh();
  assert.match(p.calls[3].url, /&name=alice&name=carol$/);
  assert.equal(value(tileOf(p, "Saved, at API prices")), "$99 to $157");
  await p.pass(600);
  assert.equal(value(tileOf(p, "Saved, at API prices")), "$198 to $256");
  await p.refresh();
  assert.equal(value(tileOf(p, "Saved")), "20.8M tokens", "the proxy has no Fair Share any more");
});

await test("a pick during a read isn't overwritten by it", async () => {
  let release;
  const p = await open(full, rates, [ok(daily("7d")), { ...priced(rates), wait: new Promise(r => { release = r; }) }, ok(full)]);
  await p.pick("week");
  await p.pass(60);
  await p.pick("day");
  p.asked();
  await p.refresh();
  await p.pick("week");
  assert(panel(p.out, "Sent to the model per day"), "the copy shows during the read");
  assert.equal(p.timer, "Next refresh in 9:00");
  release();
  await tick();
  assert.deepEqual(p.asked(), ["fairshare", "24h"]);
  assert(panel(p.out, "Sent to the model per day"));
  assert.equal(p.timer, "Next refresh in 9:00");
  await p.pick("day");
  assert.deepEqual([p.asked(), p.timer], [[], "Next refresh in 10:00"], "what that read brought is kept");
});

await test("a read that fails after another pick says nothing, and one click on Refresh during a read reads again", async () => {
  let fail, release;
  const p = await open(full, rates, [ok(daily("7d")), priced(rates), { throws: "offline", wait: new Promise(r => { fail = r; }) }, { ...priced(rates), wait: new Promise(r => { release = r; }) }, ok(full), priced(rates), ok(full)]);
  await p.pick("week");
  await p.pick("day");
  await p.refresh();
  await p.pick("week");
  fail();
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  await p.pick("day");
  p.asked();
  await p.refresh();
  await p.refresh();
  release();
  await tick(); await tick();
  assert.deepEqual(p.asked(), ["fairshare", "24h", "fairshare", "24h"]);
  assert.equal(p.timer, "Next refresh in 10:00");
});

// ---------- the time shown ----------

const midnights = (...days) => days.map(d => new Date(2026, 11, d).getTime() / 1000).join("-");
const wanted = p => p.calls.filter(c => !c.url.includes("/fairshare/")).map(c => { const q = new URLSearchParams(c.url.split("?")[1]); return q.has("range") ? q.get("range") : q.get("from") + "-" + q.get("to"); });
// A report of a time that is over, for whatever time the page asks for.
const past = (more = {}) => ({ status: 200, body: url => {
  const q = new URLSearchParams(url.split("?")[1]), from = Number(q.get("from")), to = Number(q.get("to")), { range, dead_weight, ...rest } = full;
  const over = ({ idle, last_used, ...r }) => ({ ...r, ...(r.rows ? { rows: r.rows.map(over) } : {}) });
  return { ...rest, groups: rest.groups.map(over), window: { from, to }, saved: { rtk_tokens: 3e5, ctx_tokens: 2e6, hours: [[from + 7200, 3e5, 2e6]] }, saved_since: Date.parse("2026-12-05T00:00:00Z") / 1000,
    series: { groups: full.series.groups, hours: [[from + 7200, 4, 2, 0]] }, sent_series: { groups: full.sent_series.groups, hours: [[from + 7200, 3e4, 2e3, 0]] }, ...more };
} });
const slow = answer => { let release; const wait = new Promise(r => { release = r; }); return [{ ...answer, wait }, async () => { release(); await tick(); await tick(); }]; };

await test("the arrows go back and forward by what shows, or by a day with Shift, in whole local days", async () => {
  const p = await open(full, rates, [past(), past(), past(), past(), past(), past(), ok({ ...full, range: "30d" })]);
  const go = async (k, e) => { await p.press(k, e); await p.later(); return [p.name, wanted(p).at(-1)]; };
  assert.deepEqual([p.name, p.key("tonow").hidden, p.key("forth").attrs["aria-disabled"]], ["Last 24 hours", true, "true"]);
  assert.deepEqual(await go("back"), ["Yesterday", midnights(19, 20)]);
  assert.equal(p.key("tonow").hidden, false);
  assert(!/range=|tz=/.test(p.calls.at(-1).url), "nothing that an older plugin could take for a time up to now");
  assert.match(p.calls.at(-1).url, /&name=alice&name=carol/);
  assert.deepEqual(await go("back"), ["Fri, Dec 18", midnights(18, 19)]);
  assert.deepEqual(await go("span:week"), ["Dec 12 to Dec 18", midnights(12, 19)], "another span keeps the last day");
  assert.deepEqual(await go("back", { shiftKey: true }), ["Dec 11 to Dec 17", midnights(11, 18)]);
  assert.deepEqual(await go("back"), ["Dec 4 to Dec 10", midnights(4, 11)]);
  assert.deepEqual(p.hint(p.key("back")), ["Previous week", "Hold Shift for one day."]);
  assert.match(p.hint(p.key("name"))[0], /^Fri, Dec 4, 12:00\sAM to Fri, Dec 11, 12:00\sAM, \S+$/);
  assert.deepEqual(await go("span:month"), ["Nov 11 to Dec 10", new Date(2026, 10, 11) / 1000 + "-" + new Date(2026, 11, 11) / 1000]);
  await p.press("tonow");
  assert.deepEqual([p.name, wanted(p).at(-1), doc.activeElement === p.key("name")], ["Last 30 days", "30d", true]);
});

await test("the arrows stop at now and at the first records, and say why", async () => {
  const p = await open({ ...full, data_since: "2026-12-18T09:00:00Z", saved_since: Date.parse("2026-12-18T20:00:00Z") / 1000 }, rates, Array(2).fill(past({ saved_since: Date.parse("2026-12-18T20:00:00Z") / 1000 })));
  const off = k => p.key(k).attrs["aria-disabled"] === "true";
  assert(off("forth") && !off("back"));
  assert.deepEqual(p.hint(p.key("forth")), ["The time shown ends now"]);
  await p.press("forth");
  assert.equal(p.name, "Last 24 hours");
  await p.press("back"); await p.press("back"); await p.press("back"); await p.later();
  assert.equal(p.name, "Fri, Dec 18");
  assert(off("back") && !off("forth"));
  assert.deepEqual(p.hint(p.key("back")), ["No data before Dec 18"]);
  await p.press("forth"); await p.later();
  assert.equal(p.name, "Yesterday");
  await p.press("forth");
  assert.equal(p.name, "Last 24 hours", "the step after yesterday is now");
  // Savings from before the plugin was there count too.
  const q = await open({ ...full, data_since: "2026-12-18T09:00:00Z", saved_since: Date.parse("2026-12-10T12:00:00Z") / 1000 });
  assert.equal((await q.press("span:week"), q.key("back").attrs["aria-disabled"]), "false");
});

await test("quick clicks make one request, the old page stays dimmed, and what was read isn't read again", async () => {
  const [answer, release] = slow(past()), p = await open(full, rates, [answer]);
  for (let i = 0; i < 10; i++) await p.press("back");
  assert.deepEqual([p.name, p.calls.length, p.waits, p.out.className, p.out.attrs["aria-busy"]], ["Thu, Dec 10", 2, 1, "old", "true"]);
  await p.later();
  assert.deepEqual([p.calls.length, wanted(p).at(-1)], [3, midnights(10, 11)]);
  assert(p.els["#time"].has("busy") && tileOf(p, "Tool calls"));
  await release();
  assert.deepEqual([p.out.className, p.out.attrs["aria-busy"], p.els["#time"].has("busy")], ["", "false", false]);
  await p.press("tonow"); await p.pick("day");
  for (let i = 0; i < 10; i++) await p.press("back");
  assert.deepEqual([p.calls.length, p.waits, p.out.className], [3, 0, ""], "drawn from the copy at once");
});

await test("a late answer for another time or person is dropped", async () => {
  const [first, one] = slow(past({ totals: { ...full.totals, calls: 111 } })), [second, two] = slow(past({ totals: { ...full.totals, calls: 222 } })), [third, three] = slow(past({ totals: { ...full.totals, calls: 333 } }));
  const p = await open(full, rates, [first, second, third]), calls = () => value(tileOf(p, "Tool calls"));
  await p.press("back"); await p.later();
  await p.press("back"); await p.later();
  await one();
  assert.deepEqual([calls(), p.out.className], ["9", "old"], "not the numbers of yesterday");
  await p.person(scope.alice); await p.later();
  await two();
  assert.equal(p.out.className, "old");
  await three();
  assert.deepEqual([calls(), p.out.className, p.name], ["333", "", "Fri, Dec 18"]);
  assert.match(p.calls.at(-1).url, new RegExp("person=" + scope.alice));
});

await test("a time that can't be read says so, with another try, and never shows numbers about now", async () => {
  const bad = [[{ status: 503, body: { error: "The database can't be read" } }, /The database can't be read\./], [{ throws: "Failed to fetch" }, /The proxy didn't answer\./], [{ ...past(), broken: "Unexpected token '<'" }, /The proxy's answer isn't a usage report\./],
    [ok(full), /older than this page and can't go back in time\./], [past({ window: { from: 1, to: 2 } }), /answered for another time\./]];
  for (const [answer, why] of bad) {
    const p = await open(daily("7d"), rates, [answer, past()]);
    await p.press("back"); await p.later();
    assert.equal(p.name, "Dec 7 to Dec 13");
    const box = p.out.find("missing");
    assert.match(box.textContent, /^Couldn't load Dec 7 to Dec 13\. /);
    assert.match(box.textContent, why);
    assert.deepEqual([p.out.children.length, p.out.className, p.out.attrs["aria-busy"]], [1, "", "false"]);
    p.key("again").focus();
    p.key("again").listeners.click(); await tick(); await tick();
    assert(tileOf(p, "Tool calls") && !p.out.find("missing"));
    assert.equal(doc.activeElement, p.key("name"), "the focus goes to the control");
  }
});

await test("Shift with an arrow key moves the time, and the date picker goes to a day", async () => {
  const p = await open(full, rates, [past(), past()]), key = async (k, more = {}) => { let kept = true; doc.fire("keydown", { key: k, shiftKey: true, target: p.out, preventDefault() { kept = false; }, ...more }); await p.later(); return kept; };
  assert.equal(await key("ArrowLeft"), false);
  assert.equal(p.name, "Yesterday");
  for (const more of [{ shiftKey: false }, { metaKey: true }, { target: p.els["#key"] }]) assert(await key("ArrowLeft", more));
  await key("ArrowRight");
  assert.equal(p.name, "Last 24 hours");
  const date = p.els["#time"].tag("input")[0];
  let opened = 0;
  date.showPicker = () => { opened++; };
  p.key("name").listeners.click();
  assert.deepEqual([opened, date.min, date.max, date.value], [1, "2026-11-01", "2026-12-20", "2026-12-20"]);
  date.value = "2026-12-08";
  date.listeners.change(); await p.later();
  assert.equal(p.name, "Tue, Dec 8");
  date.value = "";
  date.listeners.change();
  assert.equal(p.name, "Tue, Dec 8");
});

await test("a refresh leaves the past as it is, and tries again what is missing", async () => {
  const p = await open(full, rates, [past({ totals: { ...full.totals, calls: 5 } }), priced(rates), ok({ ...full, totals: { ...full.totals, calls: 70 } }), { status: 503, body: {} }, priced(rates), ok(full), past()]);
  await p.press("back"); await p.later();
  const tiles = p.out.find("tiles");
  await p.pass(600);
  assert.deepEqual([wanted(p).slice(2), p.timer, p.out.find("tiles") === tiles], [["24h"], "Next refresh in 10:00", true]);
  await p.press("back"); await p.later();
  assert(p.out.find("missing"));
  await p.refresh(); await tick(); await tick();
  assert.deepEqual([p.name, wanted(p).at(-1), !!p.out.find("missing")], ["Fri, Dec 18", midnights(18, 19), false]);
});

await test("yesterday gets its date after midnight, and is read again until its last hour is over", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, at: new Date(2026, 11, 20, 0, 10).getTime(), responses: [priced(rates), ok({ ...full, now: new Date(2026, 11, 20, 0, 10).toISOString() }),
    past({ now: new Date(2026, 11, 20, 0, 10).toISOString() }), priced(rates), ok({ ...full, now: new Date(2026, 11, 20, 0, 40).toISOString() }), past({ now: new Date(2026, 11, 20, 0, 40).toISOString() })] });
  await tick();
  await p.press("back"); await p.later();
  assert.equal(p.name, "Yesterday");
  const half = new Date(2026, 11, 20).getTime() % 36e5 !== 0;
  await p.pass(1800); await tick();
  assert.equal(wanted(p).length, half ? 4 : 3, "in India the last hour of a day ends at half past midnight");
  assert.match(p.out.textContent, /Sat, Dec 19|Saved per hour/);
});

await test("the span is remembered, the one from before 0.5.0 too, and 24 past answers are kept", async () => {
  for (const [was, now] of [["7d", "week"], ["30d", "month"], ["odd", null]]) {
    const local = { "pullsweight-range": was }, p = page({ session: { "pullsweight-key": "k1" }, local, responses: [fairshare, ok(full)] });
    await tick();
    assert.deepEqual([local["pullsweight-span"] ?? null, local["pullsweight-range"], p.name], [now, undefined, { week: "Last 7 days", month: "Last 30 days" }[now] || "Last 24 hours"]);
  }
  const p = await open({ ...full, data_since: "2026-10-01T00:00:00Z" }, rates, Array.from({ length: 27 }, () => past()));
  for (let i = 0; i < 25; i++) { await p.press("back"); await p.later(); }
  assert.equal(p.calls.length, 27);
  for (let i = 0; i < 23; i++) { await p.press("forth"); await p.later(); }
  assert.equal(p.calls.length, 27, "24 are kept");
  await p.press("forth"); await p.later();
  assert.equal(p.calls.length, 28, "the oldest one is not");
  assert(!JSON.stringify(p.local).includes("window"), "nor are they written to the browser's storage");
});

await test("moving drops a zoom, and a refresh in the middle of a drag waits for its end", async () => {
  const p = await open(full, rates, [priced(rates), ok({ ...full, totals: { ...full.totals, calls: 70 } }), past()]), calls = () => value(tileOf(p, "Tool calls"));
  const area = () => p.out.findAll(n => n.has("area"))[1], at = (x, more) => ({ clientX: x, clientY: x, pointerId: 1, button: 0, pointerType: "mouse", ...more });
  const box = area();
  box.listeners.pointerdown(at(100));
  box.listeners.pointermove(at(160));
  await p.refresh(); await tick();
  assert.deepEqual([area() === box, box.find("brush").hidden, calls()], [true, false, "9"], "the chart under the pointer stays");
  box.listeners.pointerup(at(160));
  assert.equal(calls(), "70");
  assert(p.key("unzoom:main"), "and the drag zooms");
  await p.press("back"); await p.later();
  assert.equal(p.key("unzoom:main"), undefined);
});

await test("a window across a clock change has whole local days, and names both zones", async () => {
  if (process.env.TZ !== "America/New_York") return;
  const at = Date.parse("2026-11-20T12:30:00Z"), p = page({ session: { "pullsweight-key": "k1" }, at, local: { "pullsweight-span": "month" }, responses: [priced(rates), ok({ ...full, data_since: "2026-09-01T00:00:00Z" }), past({ data_since: "2026-09-01T00:00:00Z" }), past()] });
  await tick();
  await p.press("back"); await p.later();
  assert.equal(wanted(p).at(-1), new Date(2026, 8, 22) / 1000 + "-" + new Date(2026, 9, 22) / 1000);
  for (let i = 0; i < 18; i++) await p.press("forth", { shiftKey: true });
  await p.later();
  assert.equal(p.name, "Oct 10 to Nov 8");
  assert.equal(wanted(p).at(-1), new Date(2026, 9, 10) / 1000 + "-" + new Date(2026, 10, 9) / 1000);
  assert.match(p.hint(p.key("name"))[0], /GMT-4 to Mon, Nov 9, 12:00\sAM GMT-5$/);
});

const goBack = async (p, k = "back") => { await p.press(k); await p.later(); };
const tilesOf = p => p.out.findAll(n => n.has("tile")).map(n => n.textContent);

await test("a past time has tiles with their change, and nothing about now", async () => {
  const p = await open({ ...live, range: "7d" }, rates, [past({ before: { calls: 8, errors: 1, denied: 4, bytes: 45000, rtk_tokens: 1e6, ctx_tokens: 3.6e6 }, people: [{ ...full.people[0], rtk_report: undefined, saved_tokens: 2.3e6, rtk_commands: 40 }, { id: scope.bob, name: "bob", known: true, calls: 3, chats: 1, rtk_share: 0 }] })]);
  assert(tileOf(p, "Dead weight"), "at now it is there");
  assert(!/than the/.test(p.out.find("tiles").textContent), "a time that isn't over isn't compared");
  await goBack(p);
  assert.equal(tileOf(p, "Dead weight"), undefined);
  assert(!/dead weight|unused|never used|last report|not set up|so far/.test(p.out.textContent));
  assert.match(tileOf(p, "Saved, at API prices").textContent, /50% less than the week before 2\.3M tokens, reports from 1 of 2 people/);
  assert.match(tileOf(p, "Saved, at API prices").textContent, /Dollars use this week's average price\./);
  assert.match(tileOf(p, "Tool calls").textContent, /^Tool calls 9 13% more than the week before in 2 of 3 chats, 1 failed$/);
  assert.match(tileOf(p, "Results sent to the model").textContent, /The same as the week before/);
  assert.match(tileOf(p, "Not approved").textContent, /50% less than the week before/);
  const said = p.hint(tileOf(p, "Tool calls").find("change").children[0]);
  assert.equal(said[0], "8 calls the week before");
  assert.match(said[1], /^Mon, Nov 30, .* to Mon, Dec 7, /);
  assert.match(panel(p.out, "People").textContent, /alice \$\d+ 6 2 75% bob no reports 3 1 no reports/);
});

await test("chat numbers that aren't exact say so, with the range and why", async () => {
  const wide = { chats_exact_since: Date.parse("2026-12-19T12:00:00Z") / 1000, totals: { ...full.totals, chats: 21, chats_max: 24, tool_chats: 20, tool_chats_max: 23 }, clients: [{ name: "Codex", chats: 0, chats_max: 3 }],
    rtk: { ...full.rtk, chats: 1, chats_max: 2 }, shell: [{ ...full.shell[0], chats_max: 5 }, full.shell[1]], people: [{ ...full.people[0], chats_max: 4 }, ...full.people.slice(1)],
    groups: full.groups.map(g => g.id === "builtin" ? { ...g, rows: g.rows.map((r, i) => i ? r : { ...r, chats: 2, chats_max: 3, offered: 3, offered_max: 4 }) } : g) };
  const p = await open(full, rates, [past(wide)]);
  assert(!/about \d+ of|up to \d/.test(tilesOf(p).join()), "exact at now");
  await goBack(p);
  const t = tileOf(p, "Tool calls");
  assert.match(t.textContent, /in about 20 of 21 chats, 1 failed/);
  assert.deepEqual(p.hint(t.find("when")), ["20 to 23 of 21 to 24 chats", "The exact number isn't known. Until Dec 19 the plugin kept only when a chat began, when it ended and when it last used each tool."]);
  assert.match(p.out.textContent, /Chats by agent: Codex up to 3/);
  assert.match(panel(p.out, "rtk").find("lede").textContent, /in about 1 chats and saved/);
  const cell = (title, text) => rowsOf(p, title)[0].findAll(n => n.has("hinted")).find(c => c.textContent === text);
  assert.equal(p.hint(cell("Built-in tools", "about 2 of 3"))[0], "2 to 3 of 3 to 4 chats");
  assert.equal(p.hint(cell("Shell commands", "about 2"))[0], "2 to 5 chats");
  assert.match(panel(p.out, "People").textContent, /alice.*about 2/);
  assert.match(panel(p.out, "Built-in tools").textContent, /Bash/);
  const defs = panel(p.out, "Built-in tools").findAll(n => n.has("hinted")).map(c => p.hint(c)[0]);
  assert(defs.includes("Up to 4.0 KB in each request"), "the largest set of the chat's life");
});

await test("a panel without data in a past time stays, with one line", async () => {
  const nothing = { totals: { calls: 0, errors: 0, denied: 0, bytes: 0, chats: 0, tool_chats: 0 }, series: { groups: [], hours: [] }, sent_series: { groups: [], hours: [] }, groups: [], shell: [], skills: [], agents: [], commands: [], denied: [], people: [{ ...full.people[0], rtk_report: undefined, calls: 0, chats: 0, saved_tokens: 0 }], clients: [],
    rtk: { rewritten: 0, passed: 0, saved_tokens: 0, chats: 0, programs: [] }, context_mode: { bytes_kept_out: 0, bytes_returned: 0, chats: 0, kinds: [] }, saved: { rtk_tokens: 0, ctx_tokens: 0, hours: [] } };
  const p = await open({ ...full, agents: [], people: full.people.slice(0, 2) }, rates, [past(nothing), past({ ...nothing, data_since: "2026-12-19T09:00:00Z" })]), titles = () => p.out.tag("h2").map(h => h.textContent), before = titles();
  await goBack(p);
  assert.deepEqual(titles(), before.filter(t => t !== "People"));
  for (const [title, says] of [["Saved per hour", "Nothing saved on Sat, Dec 19."], ["Sent to the model per hour", "No tool calls on Sat, Dec 19."], ["Not approved", "Every call was approved on Sat, Dec 19."], ["rtk", "rtk saw no shell commands on Sat, Dec 19."], ["Skills", "None used on Sat, Dec 19."]])
    assert.equal(panel(p.out, title).findAll(n => n.has("sub")).at(-1).textContent, says);
  assert.equal(titles().includes("Subagents"), false, "one that was never there doesn't turn up");
  assert.match(p.out.textContent, /^No chats on Sat, Dec 19/);
  assert.equal(p.els["#time"].tag("select")[0].hidden, false, "or the arrows would move");
  await goBack(p);
  assert.match(tileOf(p, "Tool calls").textContent, /No data before Dec 19/, "that isn't zero");
  for (const title of ["Sent to the model per hour", "Not approved", "Skills"]) assert.match(panel(p.out, title).textContent, /No data before Dec 19\./);
});

await test("two names of one tool are told apart, and rtk's share is empty without commands", async () => {
  const row = (key, chats) => ({ key, name: "get_issue", kind: "tool", calls: chats, errors: 0, bytes: chats * 10, chats, offered: 5, def_bytes: 800 });
  const github = { ...full.groups.at(-1), rows: [row("mcp__github__get_issue", 3), row("github__get_issue", 2), { ...row("mcp__github__list", 1), name: "list" }] };
  const p = await open({ ...full, groups: [github], people: [{ ...full.people[0], rtk_share: 0, rtk_commands: 0 }, full.people[1]] });
  rowsOf(p, "Plugins and MCP servers")[0].find("twist").listeners.click();
  assert.deepEqual(rowsOf(p, "Plugins and MCP servers").slice(1).map(r => r.children[0].textContent), ["get_issue mcp__github__get_issue", "get_issue github__get_issue", "list"]);
  assert(!/75%|0%/.test(rowsOf(p, "People")[0].textContent));
});

await test("the hatch ends before the bar of the day the records began", async () => {
  const since = new Date(2026, 11, 10, 15), p = await open(daily("7d"), rates, [past({ data_since: since.toISOString(), saved_since: since / 1000 })]);
  await p.press("back"); await p.later();
  assert.equal(p.name, "Dec 7 to Dec 13");
  for (const title of ["Saved per day", "Sent to the model per day"]) assert.equal(Math.round(parseFloat(panel(p.out, title).find("hatch").style.width)), 43, "three days of seven");
});

// ---------- what the reviews of 0.5.0 found ----------

await test("a redraw leaves the page its tooltip, also after one inside an explanation", async () => {
  const p = await open(rich, rates, [priced(rates), ok(rich)]), h = p.els["#hint"], inside = () => tileOf(p, "Dead weight").find("pop").find("when");
  p.on.pointerover({ target: inside(), pointerType: "mouse" });
  assert(!h.hidden && inside().closest(".about").contains(h));
  await p.refresh(); await tick();
  assert.equal(p.els["#msg"].textContent, "");
  assert(h.hidden, "its text is gone");
  assert.match(p.hint(p.els["#updated"].tag("time")[0]).join(), /The page read this report/);
  p.hint(inside());
  await click(byFk(p, "dead"));
  assert.match(p.hint(p.key("name")).join(), /Click to pick a date/);
  assert(h.isConnected);
});

await test("a tooltip closes when a redraw removes its text", async () => {
  const p = await open(rich, rates, [priced(rates), ok(rich)]);
  p.on.pointerover({ target: p.out.find("foot").find("when"), pointerType: "mouse" });
  assert(!p.els["#hint"].hidden);
  await p.refresh(); await tick();
  assert(p.els["#hint"].hidden);
});

await test("no tool is called by more chats than were offered it", async () => {
  const rows = [{ chats: 3, offered: 2, offered_max: 3 }, { chats: 1, offered: 0, offered_max: 2 }, { chats: 0, offered: 0, offered_max: 2 }, { chats: 0, chats_max: 2, offered: 1, offered_max: 1 }];
  const g = { ...full.groups[0], rows: rows.map((x, i) => ({ key: "t" + i, name: "t" + i, kind: "tool", calls: 9 - i, errors: 0, bytes: 900 - i, def_bytes: 800, ...x })) };
  const p = await open(full, rates, [past({ groups: [g] })]);
  await goBack(p);
  const cell = i => rowsOf(p, "Built-in tools")[i].children[3];
  assert.deepEqual(rows.map((_, i) => cell(i).textContent), ["3 of 3", "1 of 1", "0 of up to 2", "up to 2 of 1"]);
  assert.deepEqual([1, 2, 3].map(i => p.hint(cell(i))[0]), ["1 of 1 to 2 chats", "0 of 0 to 2 chats", "0 to 2 of 1 to 2 chats"]);
});

await test("today can be zoomed into before its first full hour", async () => {
  const at = new Date(2026, 11, 20, 0, 10).getTime(), p = page({ session: { "pullsweight-key": "k1" }, at, local: { "pullsweight-span": "week" }, responses: [priced(rates), ok({ ...full, now: new Date(at).toISOString() })] });
  await tick();
  const on = chartOf(p, "main").find("area").listeners;
  on.pointerdown({ clientX: 212, button: 0 });
  on.pointermove({ clientX: 230 });
  on.pointerup({ clientX: 230 });
  assert(panel(p.out, "Sent to the model per hour"));
  assert.equal(chartOf(p, "main").attrs["aria-valuemax"], "1");
});

await test("across a clock change, days are whole and the time before has as many hours", async () => {
  if (process.env.TZ !== "America/New_York") return;
  const p = page({ session: { "pullsweight-key": "k1" }, at: Date.parse("2026-11-11T12:30:00Z"), local: { "pullsweight-span": "week" }, responses: [priced(rates), ok({ ...full, data_since: "2026-09-01T00:00:00Z" }), past({ data_since: "2026-09-01T00:00:00Z", before: { calls: 8 } })] });
  await tick();
  await p.press("back"); await p.press("forth", { shiftKey: true }); await p.press("back", { shiftKey: true }); await p.later();
  assert.equal(p.name, "Oct 29 to Nov 4");
  assert.equal(chartOf(p, "main").attrs["aria-valuemax"], "7");
  assert.match(p.hint(tileOf(p, "Tool calls").find("change").children[0])[1], /^Wed, Oct 21, 11:00\sPM to Thu, Oct 29, 12:00\sAM, GMT-4$/);
});

await test("a time up to now isn't compared with a whole one", async () => {
  const p = await open({ ...live, before: { calls: 8, errors: 1, denied: 4, bytes: 45000, rtk_tokens: 1e6, ctx_tokens: 3.6e6 } });
  assert(!p.out.find("tiles").find("change") && !/ than | the day before/.test(p.out.find("tiles").textContent));
});

await test("names that come later replace the keys in reports about the past", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [{ throws: "offline" }, ok(full), past(), fairshare, ok(full), past()] });
  await tick();
  await goBack(p);
  assert(!/name=/.test(p.calls.at(-1).url));
  await p.refresh(); await tick(); await tick();
  assert.deepEqual([p.calls.length, wanted(p).at(-1)], [6, midnights(19, 20)]);
  assert.match(p.calls.at(-1).url, /&name=alice&name=carol/);
});

await test("the left arrow goes by the records of the person picked in the past", async () => {
  const early = { saved_since: Date.parse("2026-12-10T12:00:00Z") / 1000 };
  const p = await open({ ...full, data_since: "2026-12-19T09:00:00Z", saved_since: 0 }, rates, [past({ saved_since: 0 }), past(early)]);
  await goBack(p);
  assert.equal(p.key("back").attrs["aria-disabled"], "true");
  await p.person(scope.bob); await p.later();
  assert.equal(p.key("back").attrs["aria-disabled"], "false");
});

await test("a clock that is ahead costs one more request", async () => {
  const real = Date.parse(now), told = ok({ ...daily("7d"), window: { from: Number(midnights(14)), to: Number(midnights(21)) }, now: "2026-12-20T12:30:00.000Z" });
  for (const [days, first] of [[3, { status: 400, body: { error: "from is in the future" }, headers: { Date: new Date(real).toUTCString() } }], [1, told]]) {
    const p = page({ session: { "pullsweight-key": "k1" }, local: { "pullsweight-span": "week" }, at: real + days * 864e5, responses: [priced(rates), first, told] });
    await tick(); await tick();
    assert.equal(p.els["#msg"].textContent, "");
    assert.deepEqual([p.calls.length, new URLSearchParams(p.calls[2]?.url.split("?")[1]).get("to")], [3, midnights(21)]);
  }
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [priced(rates), { status: 400, body: { error: "too long" }, headers: { Date: new Date(real).toUTCString() } }] });
  await tick(); await tick();
  assert.match(p.els["#msg"].textContent, /too long/, "another mistake isn't tried twice");
});

await test("the person picker comes before the arrows, and after them on a phone", async () => {
  const p = await open(full), bar = p.els["#time"].children;
  assert.deepEqual([bar[0].tagName, bar[1].className], ["select", "seg"]);
  assert.match(src, /\.time select\{width:160px;/, "a longer name in another time doesn't move the arrows");
  assert.match(src, /@media\(max-width:1120px\)\{\[data-embedded\] \.time\{top:82px\}\}/, "all of the bar needs 913 px beside the Management Center's 200");
  assert.match(src.slice(src.indexOf("@media(max-width:640px){.wrap")), /\.time select\{order:1;/);
});

await test("rtk and context-mode each say what they saved in dollars, with the tokens on hover", async () => {
  const body = { ...full, rtk: { ...full.rtk, saved_tokens: 800000 } }, p = await open(body), c = panel(p.out, "Saved per hour");
  const legend = c.find("legend").children;
  assert.deepEqual(legend.map(b => [b.textContent, ...p.hint(b)]), [["rtk $3.80", "800K tokens"], ["context-mode $95", "20.0M tokens"]]);
  assert.equal(c.tag("tr").at(-1).textContent, "Total $3.80, 800K tokens $95, 20.0M tokens $99, 20.8M tokens");
  const tile = tileOf(p, "rtk rewrote");
  assert.equal(tile.textContent, "rtk rewrote 75% of shell commands, saving $3.80 to $6.04");
  assert.deepEqual(p.hint(tile.find("when")), ["800K tokens"]);
  assert.match(panel(p.out, "rtk").find("lede").textContent, /and saved about \$3\.80 to \$6\.04, by rtk's own count\.$/);
  const ctx = panel(p.out, "context-mode").find("lede");
  assert.equal(ctx.textContent, "context-mode saved about $95 to $151 in 4 chats, by its own count.");
  assert.deepEqual(p.hint(ctx.find("when")), ["20.0M tokens", "62 MB kept out of the model's context"]);
  const q = await open(body, null);
  assert.equal(panel(q.out, "Saved per hour").find("legend").textContent, "rtk 800K tokens context-mode 20.0M tokens");
  assert.match(panel(q.out, "context-mode").find("lede").textContent, /kept 62 MB out of the model's context/);
  assert.match(tileOf(q, "rtk rewrote").textContent, /saving 800K tokens$/);
});

await test("a tool without a call that the plugin can't be sure about says so, with the cost behind the eye", async () => {
  const odd = { calls: 0, idle: false, unseen: true }, g = rich.groups[1];
  const body = { ...rich, dead_weight: { ...rich.dead_weight, unseen: { tools: 3, first_bytes: 400000, resent_bytes: 4000000 } },
    groups: [rich.groups[0], { ...g, rows: [...g.rows, tool("a", "search_code", odd), tool("b", "older", { ...odd, last_used: unix("2026-10-12T10:00:00Z") }), tool("c", "young", { ...odd, new: true, first_offered: unix("2026-12-19T10:00:00Z") })] }, rich.groups[2]] };
  const p = await open(body), why = () => tileOf(p, "Dead weight").find("pop").textContent;
  await click(rowsOf(p, "Plugins and MCP servers")[0].find("twist"));
  const row = n => rowsOf(p, "Plugins and MCP servers").find(r => r.children[0].textContent.startsWith(n)).children[0].textContent;
  assert.deepEqual(["search_code", "older", "young"].map(row), ["search_code no call seen", "older no call seen since Oct 12", "young new, no call seen"]);
  // 0.1M x 4.75 + 1M x 0.40.
  assert.match(why(), /3 more had no call the plugin saw, and cost \$0\.88\. .* so they aren't in the sum\./);
  assert.match(why(), /1 unused tool is less than 7 days old/);
  assert.equal(value(tileOf(p, "Dead weight")), "$5.42", "the sum is only about the list");
  const none = await open({ ...body, dead_weight: { ...body.dead_weight, tools: 0, list: [], unseen: { tools: 1, first_bytes: 400000, resent_bytes: 0 } } });
  assert.match(tileOf(none, "Dead weight").find("pop").textContent, /^1 tool had no call the plugin saw, and cost \$0\.47\. .* so it isn't in the sum\.$/);
});

await test("the last report has room in its cell, and who stopped can be reached by keyboard", async () => {
  const p = await open(rich), cell = rowsOf(p, "People").find(r => r.textContent.includes("bob")).children[1];
  assert(cell.has("wraps"));
  assert.match(src, /\.cell\.wraps\{white-space:normal\}/);
  assert.equal(tileOf(p, "Saved, at API prices").find("sub").find("when").attrs.tabindex, "0");
});

await test("a refresh moves the focus from a time in an explanation to its eye button", async () => {
  const p = await open(rich, rates, [priced(rates), ok(rich)]), pop = () => tileOf(p, "Dead weight").find("pop"), eye = () => tileOf(p, "Dead weight").find("eye");
  const was = eye();
  pop().find("when").focus();
  await p.refresh(); await tick();
  assert(eye() !== was, "the page was drawn again");
  assert(doc.activeElement === eye(), "the focus is lost");
});

await test("an explanation stays open for the focus on a time in it, and Escape closes it", async () => {
  assert.match(src, /\.about\.held \.pop[^{}]*\{display:block\}/);
  const p = await open(rich), about = () => tileOf(p, "Dead weight").find("about");
  about().children[0].listeners.click();
  const time = about().find("pop").find("when");
  about().listeners.focusin({});
  assert(!about().has("held"), "a click holds nothing");
  p.on.keydown({ key: "Tab" });
  about().listeners.focusin({});
  time.focus();
  about().listeners.focusout({}); p.settle();
  assert(about().has("held"), "the focus is still inside");
  about().children[1].listeners.keydown({ key: "Escape" });
  assert(!about().has("open") && !about().has("held") && doc.activeElement !== time);
  about().listeners.focusin({});
  about().listeners.focusout({}); p.settle();
  assert(!about().has("held"), "the focus went on");
});

await test("a tooltip inside a tile keeps its own size", async () => {
  assert.match(src, /\.tile b\{[^}]*font-size:24px/);
  assert.match(src, /#hint b\{[^}]*font:inherit;[^}]*\}/);
});

await test("the person picked stands out in People", async () => {
  const p = await open(full, rates, [ok(full)]), picked = () => rowsOf(p, "People").filter(r => r.has("picked")).map(r => r.children[0].textContent);
  assert.deepEqual(picked(), []);
  await p.person(scope.alice);
  assert.deepEqual(picked(), ["alice"]);
  assert.match(src, /\.people \.picked\{background:/);
});

await test("someone who never reported has no reports, and not nothing saved", async () => {
  const carol = { ...full, saved: { rtk_tokens: 0, ctx_tokens: 0, bars: [] }, rtk: { rewritten: 0, passed: 0, saved_tokens: 0, chats: 0, programs: [] }, context_mode: { kinds: [] } };
  const p = await open(full, rates, [ok(carol), past(carol)]), line = title => panel(p.out, title).findAll(n => n.has("sub")).at(-1).textContent;
  await p.person("c3".repeat(32));
  assert.deepEqual(["Saved per hour", "rtk"].map(line), ["No reports from carol yet.", "No reports from carol yet."]);
  await goBack(p);
  assert.deepEqual(["Saved per hour", "rtk", "context-mode"].map(line), Array(3).fill("No reports from carol by then."));
});

await test("a read that takes too long ends with words, now and in the past", async () => {
  const p = await visit({ ...app }, 0, [priced(rates), { throws: "signal timed out", name: "TimeoutError" }]);
  assert.match(p.els["#msg"].textContent, /hours: the proxy didn't answer within 30 seconds\. Next/);
  let release;
  const q = await open(full, rates, [{ ...past(), wait: new Promise(r => { release = r; }) }]);
  await goBack(q);
  q.expire(); release(); await tick(); await tick();
  assert.match(q.out.find("missing").textContent, /The plugin didn't answer within 30 seconds\./);
  assert.equal(q.out.className, "");
});

await test("contrast themes keep the arrows of rows that open", async () => {
  assert.match(src.slice(src.indexOf("@media(forced-colors:active)")), /\.twist::before\{forced-color-adjust:none;border-color:transparent transparent transparent CanvasText\}/);
});

await test("moving in time ends a drag, and a drag that ends without a zoom draws what waited", async () => {
  const calls = n => ({ totals: { ...full.totals, calls: n } }), p = await open(full, rates, [past(calls(5)), priced(rates), ok({ ...full, ...calls(70) }), priced(rates), ok({ ...full, ...calls(71) }), priced(rates), ok({ ...full, ...calls(72) })]), shows = () => value(tileOf(p, "Tool calls"));
  const down = () => { const on = chartOf(p, "main").find("area").listeners; on.pointerdown({ clientX: 100, button: 0 }); return on; };
  down();
  await goBack(p);
  assert.equal(shows(), "5");
  await p.press("tonow");
  for (const [end, n] of [["pointerup", "70"], ["pointercancel", "71"], ["pointermove", "72"]]) {
    const on = down(), was = shows();
    await p.refresh(); await tick();
    assert.equal(shows(), was);
    on[end]({ clientX: 100, buttons: 0 });
    assert.equal(shows(), n, end);
  }
});

await test("a zoom is cut to the time shown when that moves on", async () => {
  const w = live.window, p = await open(live, rates, [priced(rates), ok({ ...live, window: { from: w.from + 7200, to: w.to + 7200 } })]), on = chartOf(p, "main").find("area").listeners;
  on.pointerdown({ clientX: 5, button: 0 });
  on.pointermove({ clientX: 25 });
  on.pointerup({ clientX: 25 });
  assert.equal(chartOf(p, "main").attrs["aria-valuemax"], "3");
  await p.refresh(); await tick();
  assert.equal(chartOf(p, "main").attrs["aria-valuemax"], "1");
});

await test("signing out forgets the past, and a past time is read 150 ms after the last click", async () => {
  const p = await open(full, rates, [past(), { status: 401 }, { status: 401 }, priced(rates), ok(full), past()]);
  await p.press("back");
  assert.deepEqual(p.timers, [150]);
  await p.later();
  await p.press("tonow");
  await p.refresh(); await tick();
  assert(!p.els["#signin"].hidden);
  p.els["#key"].value = "k2";
  p.els["#signin"].listeners.submit({ preventDefault() {} });
  await tick(); await tick();
  p.asked();
  await goBack(p);
  assert.deepEqual([p.calls.length, p.calls[0]?.auth], [1, "Bearer k2"]);
});
