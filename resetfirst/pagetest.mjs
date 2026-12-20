// Runs the status page's script against a small fake DOM and checks what it
// renders. Usage: node pagetest.mjs page.go
// The fake DOM has no CSS, so check layout and hidden elements in a browser.
import fs from "node:fs";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.attrs = {}; this.className = ""; this.hidden = false; this.ownText = ""; this.listeners = {}; this.value = ""; }
  append(...kids) { for (const k of kids) this.children.push(typeof k === "string" ? { text: k } : k); }
  replaceChildren(...kids) { this.children = []; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(type, fn) { this.listeners[type] = fn; }
  set textContent(v) { this.ownText = String(v); this.children = []; }
  get textContent() { return [this.ownText, ...this.children.map(c => c.text !== undefined ? c.text : c.textContent)].filter(Boolean).join(" "); }
  has(cls) { return this.className.split(" ").includes(cls); }
  findAll(pred, out = []) { for (const c of this.children) { if (c.tagName) { if (pred(c)) out.push(c); c.findAll(pred, out); } } return out; }
  find(pred) { return this.findAll(pred)[0]; }
}

function page({ session = {}, local = {}, responses }) {
  const els = {};
  for (const [id, tag] of [["#signin", "form"], ["#key", "input"], ["#msg", "p"], ["#out", "main"], ["#updated", "span"], ["#refresh", "button"]]) els[id] = new Node_(tag);
  els["#signin"].hidden = els["#refresh"].hidden = true;
  const calls = [];
  const store = m => ({ getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  const env = {
    document: { querySelector: s => els[s], createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t), documentElement: new Node_("html"), hidden: false },
    sessionStorage: store(session),
    localStorage: store(local),
    location: { host: "proxy.example:8317" },
    navigator: { userAgent: "test-agent" },
    setInterval: () => 0,
    fetch: async (url, opts) => {
      calls.push({ url, auth: opts.headers.Authorization });
      const r = responses.shift();
      if (r.throws) throw new Error(r.throws);
      return { ok: r.status === 200, status: r.status, json: async () => r.body };
    },
  };
  const fn = new Function(...Object.keys(env), js);
  fn(...Object.values(env));
  return { els, calls, root: env.document.documentElement };
}

const tick = () => new Promise(r => setTimeout(r, 0));
let failed = 0;
async function test(name, f) {
  try { await f(); console.log("PASS " + name); } catch (e) { failed++; console.log("FAIL " + name + ": " + e.message); }
}
function assert(c, m) { if (!c) throw new Error(m); }
const fills = r => r.findAll(n => n.has("fill")).map(n => n.className.replace("fill", "").trim()).join(",");
async function loaded(body, more = []) {
  const p = page({ session: { "resetfirst-key": "k1" }, responses: [{ status: 200, body }, ...more] });
  await tick(); await tick();
  return p;
}

const now = "2026-12-19T20:15:00+05:30";
const win = (used, resets) => ({ used_percent: used, running: true, resets_at: resets });
const ranking = {
  version: "0.2.0", now, fetched_at: "2026-12-19T20:14:50+05:30", stale: false,
  management_url: "http://127.0.0.1:8317", key_source: "management_key_file",
  rules: { gate_5h: 90, gate_7d: 98, tie_hours: 12, refresh_seconds: 30 },
  routing: { read: true, session_affinity: true, strategy: "fill-first", tiers: [30, 20, 0] },
  providers: [
    { provider: "claude", quota_supported: true, next: "claude-1.json", places: [
      { id: "claude-1.json", provider: "claude", label: "one@example.com", priority: 20, tier: 2, ahead_of_tier: 1, group: "ready", reason: "Ordered by weekly reset",
        week: win(4, "2026-12-26T08:30:00+05:30"), five_hour: win(4, "2026-12-19T23:50:00+05:30") },
      { id: "claude-2.json", provider: "claude", label: "two@example.com", priority: 30, tier: 1, group: "held back", reason: "5-hour window 99% used, limit 90%",
        week: win(40, "2026-12-21T16:30:00+05:30"), five_hour: win(99, "2026-12-20T00:10:00+05:30") },
      { id: "claude-3.json", provider: "claude", label: "three@example.com", group: "no data", reason: "No quota headers seen yet" },
    ], not_offered: [{ id: "claude-4.json", label: "four@example.com", tier: 3, why: "Cooling down" }] },
    { provider: "codex", quota_supported: true, next: "codex-1.json", places: [
      { id: "codex-1.json", provider: "codex", label: "Codex Plus", group: "ready", reason: "No weekly window running",
        week: { used_percent: 0, running: false }, five_hour: { used_percent: 0, running: false } },
    ] },
    { provider: "xai", quota_supported: false, places: [
      { id: "xai-1.json", provider: "xai", label: "grok@example.com", group: "no data", reason: "No quota headers seen yet" },
    ] },
  ],
  decisions: [
    { at: "2026-12-19T20:14:00+05:30", providers: "claude", candidates: ["claude-1.json", "claude-2.json"], chosen: "claude-1.json", label: "one@example.com", group: "ready", tier: 2, reason: "Ordered by weekly reset" },
    { at: "2026-12-19T20:10:00+05:30", providers: "antigravity", candidates: ["a", "b"], reason: "No offered account has quota data" },
  ],
};

await test("renders each provider's ranking", async () => {
  const { els, calls } = await loaded(ranking);
  assert(calls.length === 1 && calls[0].url === "/v0/management/resetfirst/ranking" && calls[0].auth === "Bearer k1", "fetch: " + JSON.stringify(calls));
  assert(els["#signin"].hidden && !els["#refresh"].hidden, "sign-in hidden, refresh shown");
  assert(els["#updated"].textContent === "Quota read 10 s ago", "updated: " + els["#updated"].textContent);
  const out = els["#out"];
  const t = out.textContent;
  const heads = out.findAll(n => n.tagName === "h1" || n.tagName === "h2").map(n => n.textContent);
  assert(heads.join("|") === "Account order|Routing|Claude|Codex|Other providers|Recent choices", "headings: " + heads);
  assert(t.includes("less than 12 hours apart") && t.includes("90% of its 5-hour window or 98% of its weekly window") && t.includes("every 30 seconds"), "rules: " + t.slice(0, 900));
  const rows = out.findAll(n => n.has("acct"));
  assert(rows.length === 4, "account rows: " + rows.length);
  const [one, two, three, codex] = rows.map(r => r.textContent);
  assert(rows[0].has("next") && one.includes("Next") && one.includes("4% used") && one.includes("6d 12h left") && one.includes("Soonest weekly reset"), "row 1: " + one);
  assert(!rows[1].has("next") && two.includes("Held back") && two.includes("3h 55m left") && two.includes("5-hour window 99% used, limit 90%"), "row 2: " + two);
  assert(fills(rows[1]) === ",full", "row 2 bars: " + fills(rows[1]));
  assert(three.includes("No quota data yet") && three.includes("Waiting for quota") && !three.includes("Next"), "row 3: " + three);
  assert(codex.includes("Not started") && codex.includes("Starts on the next request") && codex.includes("No weekly window running"), "codex: " + codex);
  assert(t.includes("1 unavailable account") && t.includes("four@example.com Tier 3 Cooling down"), "unavailable accounts");
  assert(t.includes("xAI doesn't send quota data") && t.includes("xAI grok@example.com Available"), "other providers");
  assert(t.includes("Left to the tiers") && t.includes("No offered account has quota data") && t.includes("Antigravity"), "declined decision");
  assert(t.includes("60 s ago") && t.includes("5 min ago"), "decision times");
});

await test("a provider without quota data yet is left to the tiers", async () => {
  const body = { ...ranking, providers: [{ provider: "codex", quota_supported: true, places: [
    { id: "c1", provider: "codex", label: "a@example.com", group: "no data", reason: "No quota headers seen yet" },
    { id: "c2", provider: "codex", label: "b@example.com", group: "no data", reason: "No quota headers seen yet" },
  ] }] };
  const { els } = await loaded(body);
  const out = els["#out"];
  assert(out.findAll(n => n.has("acct")).length === 0, "no account grid");
  const t = out.textContent;
  assert(t.includes("Tiers pick") && t.includes("Show 2 accounts") && t.includes("a@example.com Available"), "waiting card: " + t);
  assert(!t.includes("Other providers"), "no other providers card");
});

await test("shows who picked the account for recent new sessions", async () => {
  let { els } = await loaded(ranking);
  let strip = els["#out"].find(n => n.has("routing"));
  let t = strip.textContent;
  assert(strip.find(n => n.has("pill")).textContent === "Session affinity on" && strip.find(n => n.has("pill")).has("on"), "pill: " + t);
  const widths = strip.find(n => n.has("split")).children.map(c => c.className + " " + c.attrs.style).join(", ");
  assert(widths === "mine width:50.0%, tiers width:50.0%", "split: " + widths);
  assert(t.includes("Resets Next picked 1") && t.includes("Tiers picked 1") && t.includes("2 new sessions since the plugin started"), "legend: " + t);
  assert(t.includes("the tiers on Access & Routing > Routing pick with the Fill first strategy.") && !t.includes("Couldn't read"), "explanation: " + t);

  ({ els } = await loaded({ ...ranking, decisions: Array.from({ length: 40 }, () => ranking.decisions[0]) }));
  t = els["#out"].find(n => n.has("routing")).textContent;
  assert(t.includes("Resets Next picked 40") && t.includes("Tiers picked 0") && t.includes("Last 40 new sessions"), "40 sessions: " + t);

  ({ els } = await loaded({ ...ranking, decisions: [] }));
  t = els["#out"].find(n => n.has("routing")).textContent;
  assert(t.includes("No new sessions since the plugin started.") && !els["#out"].find(n => n.has("split")), "no sessions: " + t);
});

await test("warns when session affinity is off", async () => {
  const { els } = await loaded({ ...ranking, routing: { ...ranking.routing, session_affinity: false } });
  const strip = els["#out"].find(n => n.has("routing"));
  assert(strip.find(n => n.has("pill")).has("off") && strip.textContent.includes("Session affinity off"), "pill: " + strip.textContent);
  assert(strip.textContent.includes("the core never asks Resets Next") && !strip.find(n => n.has("split")), "off: " + strip.textContent);
});

await test("says when the routing settings couldn't be read", async () => {
  const { els } = await loaded({ ...ranking, routing: { read: false, error: "management API answered HTTP 404: not found", tiers: [] } });
  const strip = els["#out"].find(n => n.has("routing"));
  assert(!strip.find(n => n.has("pill")), "no pill without the settings");
  assert(strip.textContent.includes("Couldn't read the core's routing settings, so tier numbers may not match the Routing page. Error: management API answered HTTP 404: not found"), "error: " + strip.textContent);
  assert(strip.find(n => n.has("split")) && !strip.textContent.includes(" strategy."), "bar without a strategy: " + strip.textContent);
});

await test("marks each account's tier and accounts ahead of a better tier", async () => {
  const { els } = await loaded(ranking);
  const rows = els["#out"].findAll(n => n.has("acct"));
  const chips = rows.map(r => r.findAll(n => n.has("tier")).map(n => n.textContent).join("+"));
  assert(chips.join(" | ") === "Tier 2+Ahead of tier 1 | Tier 1 |  | ", "chips: " + chips.join(" | "));
  const ahead = rows[0].find(n => n.has("ahead"));
  assert(ahead.attrs.title === "The tiers alone would give new sessions to a tier 1 account first", "ahead title: " + ahead.attrs.title);
  assert(rows[0].find(n => n.has("tier")).attrs.title === "Priority 20 on the Routing page", "tier title");
  const choice = els["#out"].find(n => n.has("choice"));
  assert(choice.textContent.includes("one@example.com Tier 2"), "choice tier: " + choice.textContent);
});

await test("marks when every account is held back", async () => {
  const held = ranking.providers[0].places[1];
  const body = { ...ranking, providers: [{ provider: "claude", quota_supported: true, next: held.id, places: [held] }] };
  const { els } = await loaded(body);
  const t = els["#out"].textContent;
  assert(t.includes("Every account is held back. The one that frees up first is next."), "all held back");
  assert(els["#out"].find(n => n.has("acct")).has("next"), "held account is next");
});

await test("shows windows near the limit, refused and without a reset time", async () => {
  const x = { id: "x", provider: "claude", label: "x", group: "held back", reason: "5-hour window refused requests",
    week: { used_percent: 95, running: false }, five_hour: { ...win(85, "2026-12-19T22:00:00+05:30") } };
  const y = { ...x, id: "y", label: "y", five_hour: { ...win(10, "2026-12-19T22:00:00+05:30"), blocked: true } };
  const body = { ...ranking, providers: [{ provider: "claude", quota_supported: true, places: [x, y] }] };
  const { els } = await loaded(body);
  const rows = els["#out"].findAll(n => n.has("acct"));
  assert(fills(rows[0]) === "warn,warn" && rows[0].textContent.includes("Reset time unknown"), "near the limit: " + fills(rows[0]) + " " + rows[0].textContent);
  assert(fills(rows[1]) === "warn,full" && rows[1].textContent.includes("Refused by the provider"), "refused: " + fills(rows[1]) + " " + rows[1].textContent);
});

await test("shows how fast each window is used", async () => {
  // At 20:15 the week started 4 days ago, and the 5-hour window 2 hours ago.
  const x = { id: "x", provider: "claude", label: "x", group: "ready", reason: "Ordered by weekly reset",
    week: { ...win(40, "2026-12-22T20:15:00+05:30"), starts_at: "2026-12-15T20:15:00+05:30" },
    five_hour: { ...win(60, "2026-12-19T23:15:00+05:30"), starts_at: "2026-12-19T18:15:00+05:30" } };
  const body = { ...ranking, providers: [{ provider: "claude", quota_supported: true, next: "x", places: [x] }] };
  const { els } = await loaded(body);
  const row = els["#out"].find(n => n.has("acct"));
  const t = row.textContent;
  assert(t.includes("10%/day, on pace for 70%"), "weekly rate: " + t);
  assert(t.includes("30%/h, reaches 90% in 1h 0m"), "5-hour rate: " + t);
  const ticks = row.findAll(n => n.has("pace")).map(n => n.attrs.style);
  assert(ticks.join(" ") === "left:57.1% left:40.0%", "pace ticks: " + ticks);
});

await test("charts each account's use and switches windows", async () => {
  const t0 = Date.parse(now) / 1000;
  const history = [[t0 - 1800, 30, 10], [t0 - 1200, 35, 50], [t0 - 600, 38, null], [t0, 40, 5]];
  const body = { ...ranking, providers: [{ ...ranking.providers[0], places: [{ ...ranking.providers[0].places[0], history }, ...ranking.providers[0].places.slice(1)] }] };
  const { els } = await loaded(body);
  let chart = els["#out"].find(n => n.has("chart"));
  assert(chart.textContent.includes("Use since") && chart.textContent.includes("Now") && chart.textContent.includes("restart clears it"), "chart text: " + chart.textContent);
  let lines = chart.findAll(n => n.tagName === "polyline");
  assert(lines.length === 1 && lines[0].attrs.points.split(" ").length === 4 && lines[0].attrs.class === "s0", "weekly line: " + JSON.stringify(lines.map(l => l.attrs)));
  assert(els["#out"].find(n => n.has("acct")).find(n => n.has("k0")), "row color key");
  chart.findAll(n => n.tagName === "button")[1].listeners.click();
  chart = els["#out"].find(n => n.has("chart"));
  lines = chart.findAll(n => n.tagName === "polyline");
  assert(lines.length === 2 && chart.findAll(n => n.tagName === "button")[1].attrs["aria-pressed"] === "true", "5-hour lines break at the gap: " + JSON.stringify(lines.map(l => l.attrs.points)));

  const { els: empty } = await loaded(ranking);
  assert(empty["#out"].find(n => n.has("chart")).textContent.includes("The chart fills in as the plugin reads quota."), "empty chart");
});

await test("shows stale data and read errors", async () => {
  const stale = { ...ranking, stale: true, error: "the management API refused the key (HTTP 401): nope", providers: ranking.providers.map(p => ({ ...p, next: undefined })) };
  let { els } = await loaded(stale);
  let t = els["#out"].textContent;
  assert(t.includes("Last known account order") && t.includes("which is too old") && t.includes("Error: the management API refused the key (HTTP 401): nope"), "stale: " + t.slice(0, 600));
  assert(!els["#out"].find(n => n.has("next")), "no next account while stale");

  ({ els } = await loaded({ ...ranking, error: "timeout" }));
  t = els["#out"].textContent;
  assert(t.includes("The last quota read failed, so this order uses the one before it. Error: timeout"), "failed read: " + t.slice(0, 600));

  ({ els } = await loaded({ ...ranking, fetched_at: undefined, providers: [], decisions: [] }));
  t = els["#out"].textContent;
  assert(t.includes("Waiting for the first quota read") && els["#updated"].textContent === "No quota read yet", "no read: " + t.slice(0, 600));
  assert(t.includes("None yet."), "no decisions");
});

await test("keeps the last update when a refresh fails", async () => {
  const { els } = await loaded(ranking, [{ throws: "Failed to fetch" }]);
  els["#refresh"].listeners.click();
  await tick(); await tick();
  assert(els["#msg"].textContent === "Couldn't refresh the account order: Failed to fetch. This is the last update." && els["#msg"].className === "err", "msg: " + els["#msg"].textContent);
  assert(els["#out"].textContent.includes("one@example.com"), "last data kept");
});

await test("disclosures stay open across refreshes", async () => {
  const { els } = await loaded(ranking, [{ status: 200, body: ranking }]);
  const other = els["#out"].find(n => n.has("other"));
  assert(!other.open, "other providers start closed");
  other.open = true;
  other.listeners.toggle();
  els["#refresh"].listeners.click();
  await tick(); await tick();
  assert(els["#out"].find(n => n.has("other")) !== other && els["#out"].find(n => n.has("other")).open, "reopened after refresh");
});

await test("shows five recent choices and folds the rest", async () => {
  const body = { ...ranking, decisions: Array.from({ length: 7 }, () => ranking.decisions[0]) };
  const { els } = await loaded(body);
  const card = els["#out"].find(n => n.has("choices"));
  assert(card.findAll(n => n.has("choice")).length === 7 && card.textContent.includes("Show 2 more"), "choices: " + card.textContent.slice(0, 200));
});

await test("asks for the key when none is stored", async () => {
  const { els, calls } = page({ responses: [] });
  await tick();
  assert(!els["#signin"].hidden && calls.length === 0, "sign-in form should show");
});

await test("a refused key brings back the sign-in form and clears the page", async () => {
  const session = { "resetfirst-key": "bad" };
  const { els } = page({ session, responses: [{ status: 200, body: ranking }, { status: 401, body: {} }] });
  await tick(); await tick();
  els["#refresh"].listeners.click();
  await tick(); await tick();
  assert(!els["#signin"].hidden && els["#refresh"].hidden && els["#msg"].textContent === "That management key was refused." && !("resetfirst-key" in session), "refused: " + els["#msg"].textContent);
  assert(els["#out"].children.length === 0, "page cleared");
});

await test("signs in with a typed key", async () => {
  const session = {};
  const { els, calls } = page({ session, responses: [{ status: 200, body: ranking }] });
  els["#key"].value = " typed ";
  els["#signin"].listeners.submit({ preventDefault() {} });
  await tick(); await tick();
  assert(calls[0].auth === "Bearer typed" && session["resetfirst-key"] === "typed" && els["#signin"].hidden && els["#key"].value === "", "typed key: " + JSON.stringify(calls));
});

await test("uses the Management Center's remembered key", async () => {
  const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|proxy.example:8317");
  const plain = new TextEncoder().encode(JSON.stringify({ state: { managementKey: "panel-key" } }));
  const enc = "enc::v2::" + btoa(String.fromCharCode(...plain.map((b, i) => b ^ seed[i % seed.length])));
  const { calls } = page({ local: { "cli-proxy-auth": enc }, responses: [{ status: 200, body: ranking }] });
  await tick(); await tick();
  assert(calls[0] && calls[0].auth === "Bearer panel-key", "panel key: " + JSON.stringify(calls));
});

await test("follows the Management Center's theme", async () => {
  const dark = page({ local: { "cli-proxy-theme": JSON.stringify({ state: { theme: "dark" } }) }, responses: [] });
  const white = page({ local: { "cli-proxy-theme": JSON.stringify({ state: { theme: "white" } }) }, responses: [] });
  assert(dark.root.attrs["data-theme"] === "dark" && white.root.attrs["data-theme"] === "light", "themes: " + dark.root.attrs["data-theme"] + " " + white.root.attrs["data-theme"]);
});

if (failed) process.exit(1);
