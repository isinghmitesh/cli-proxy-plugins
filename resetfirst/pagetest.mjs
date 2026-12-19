// Runs the status page's script against a small fake DOM and checks what it
// renders. Usage: node pagetest.mjs page.go
import fs from "node:fs";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.attrs = {}; this.className = ""; this.hidden = false; this.ownText = ""; this.listeners = {}; this.value = ""; this.placeholder = ""; }
  append(...kids) { for (const k of kids) this.children.push(typeof k === "string" ? { text: k } : k); }
  replaceChildren() { this.children = []; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(type, fn) { this.listeners[type] = fn; }
  set textContent(v) { this.ownText = String(v); this.children = []; }
  get textContent() { return this.ownText + this.children.map(c => c.text !== undefined ? c.text : c.textContent).join(" "); }
  findAll(pred, out = []) { for (const c of this.children) { if (c.tagName) { if (pred(c)) out.push(c); c.findAll(pred, out); } } return out; }
}

function page({ session = {}, local = {}, responses }) {
  const els = { "#signin": new Node_("form"), "#key": new Node_("input"), "#msg": new Node_("p"), "#out": new Node_("div") };
  els["#signin"].hidden = true;
  const calls = [];
  const store = m => ({ getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  const env = {
    document: { querySelector: s => els[s], createElement: t => new Node_(t), documentElement: { classList: { add() {} } }, hidden: false },
    sessionStorage: store(session),
    localStorage: store(local),
    location: { host: "proxy.example:8317" },
    navigator: { userAgent: "test-agent" },
    setInterval: () => 0,
    fetch: async (url, opts) => {
      calls.push({ url, auth: opts.headers.Authorization });
      const r = responses.shift();
      return { ok: r.status === 200, status: r.status, json: async () => r.body };
    },
  };
  const fn = new Function(...Object.keys(env), js);
  fn(...Object.values(env));
  return { els, calls };
}

const tick = () => new Promise(r => setTimeout(r, 0));
let failed = 0;
async function test(name, f) {
  try { await f(); console.log("PASS " + name); } catch (e) { failed++; console.log("FAIL " + name + ": " + e.message); }
}
function assert(c, m) { if (!c) throw new Error(m); }

const now = "2026-12-19T20:15:00+05:30";
const ranking = {
  version: "0.1.0", now, fetched_at: "2026-12-19T20:14:50+05:30", stale: false,
  management_url: "http://127.0.0.1:8317", key_source: "management_key_file",
  rules: { gate_5h: 90, gate_7d: 98, tie_hours: 12, refresh_seconds: 30 },
  providers: [
    { provider: "claude", places: [
      { id: "claude-1.json", provider: "claude", label: "one@example.com", group: "ready", reason: "Ordered by weekly reset",
        week: { used_percent: 4, running: true, resets_at: "2026-12-26T08:30:00+05:30" }, five_hour: { used_percent: 4, running: true, resets_at: "2026-12-19T23:50:00+05:30" } },
      { id: "claude-2.json", provider: "claude", label: "two@example.com", group: "held back", reason: "Held back: 5-hour window 99% used, gate 90%", tie_group: 0,
        week: { used_percent: 40, running: true, resets_at: "2026-12-21T16:30:00+05:30" }, five_hour: { used_percent: 99, running: true, resets_at: "2026-12-20T00:10:00+05:30" } },
      { id: "claude-3.json", provider: "claude", label: "three@example.com", group: "no data", reason: "No quota headers seen yet" },
    ], not_offered: [{ id: "claude-4.json", label: "four@example.com", why: "Cooling down in the core" }] },
    { provider: "codex", places: [
      { id: "codex-1.json", provider: "codex", label: "Codex Plus", group: "ready", reason: "No weekly window running", tie_group: 0,
        week: { used_percent: 0, running: false }, five_hour: { used_percent: 0, running: false } },
    ] },
  ],
  decisions: [
    { at: "2026-12-19T20:14:00+05:30", providers: "claude", candidates: ["claude-1.json", "claude-2.json"], chosen: "claude-1.json", label: "one@example.com", reason: "ready: Ordered by weekly reset" },
    { at: "2026-12-19T20:10:00+05:30", providers: "antigravity", candidates: ["a", "b"], reason: "Left to the core: no candidate has quota data" },
  ],
};

await test("renders each provider's ranking", async () => {
  const { els, calls } = page({ session: { "resetfirst-key": "k1" }, responses: [{ status: 200, body: ranking }] });
  await tick(); await tick();
  assert(calls.length === 1 && calls[0].url === "/v0/management/resetfirst/ranking" && calls[0].auth === "Bearer k1", "fetch: " + JSON.stringify(calls));
  assert(els["#signin"].hidden, "sign-in should stay hidden");
  const out = els["#out"];
  const t = out.textContent;
  assert(t.includes("Quota read 10 s ago from http://127.0.0.1:8317."), "read line: " + t.slice(0, 200));
  assert(t.includes("Gates: 5-hour 90%, weekly 98%. Weekly resets within 12 hours tie."), "rules line");
  const heads = out.findAll(n => n.tagName === "h2").map(n => n.textContent);
  assert(heads.join("|") === "claude|codex|Recent choices", "headings: " + heads);
  const rows = out.findAll(n => n.tagName === "tbody")[0].findAll(n => n.tagName === "tr");
  assert(rows.length === 3, "claude rows: " + rows.length);
  assert(rows[0].textContent.includes("one@example.com") && rows[0].textContent.includes("ready") && rows[0].textContent.includes("4% used") && rows[0].textContent.includes("resets in 6d 12h"), "row 1: " + rows[0].textContent);
  assert(rows[1].textContent.includes("held back") && rows[1].textContent.includes("resets in 3h 55m") && rows[1].textContent.includes("gate 90%"), "row 2: " + rows[1].textContent);
  assert(rows[2].textContent.includes("no data") && rows[2].textContent.includes("No quota headers seen yet"), "row 3: " + rows[2].textContent);
  assert(out.findAll(n => n.className === "group held").length === 1, "held-back class");
  assert(t.includes("four@example.com: cooling down in the core"), "not offered list");
  assert(t.includes("not running") && t.includes("opens on the next request"), "codex windows not running");
  assert(t.includes("left to the core") && t.includes("Left to the core: no candidate has quota data"), "declined decision");
  assert(t.includes("60 s ago") && t.includes("5 min ago"), "decision times");
});

await test("shows stale data and read errors", async () => {
  const body = { ...ranking, stale: true, error: "the management API refused the key (HTTP 401): nope" };
  const { els } = page({ session: { "resetfirst-key": "k1" }, responses: [{ status: 200, body }] });
  await tick(); await tick();
  const t = els["#out"].textContent;
  assert(t.includes("The last quota read is too old"), "stale line");
  assert(t.includes("Last read failed: the management API refused the key (HTTP 401): nope"), "error line");
});

await test("asks for the key when none is stored", async () => {
  const { els, calls } = page({ responses: [] });
  await tick();
  assert(!els["#signin"].hidden && calls.length === 0, "sign-in form should show");
});

await test("a refused key brings back the sign-in form", async () => {
  const session = { "resetfirst-key": "bad" };
  const { els } = page({ session, responses: [{ status: 401, body: {} }] });
  await tick(); await tick();
  assert(!els["#signin"].hidden && els["#msg"].textContent === "The management key was refused." && !("resetfirst-key" in session), "refused: " + els["#msg"].textContent);
});

await test("signs in with a typed key", async () => {
  const session = {};
  const { els, calls } = page({ session, responses: [{ status: 200, body: ranking }] });
  els["#key"].value = " typed ";
  els["#signin"].listeners.submit({ preventDefault() {} });
  await tick(); await tick();
  assert(calls[0].auth === "Bearer typed" && session["resetfirst-key"] === "typed" && els["#signin"].hidden, "typed key: " + JSON.stringify(calls));
});

await test("uses the Management Center's remembered key", async () => {
  const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|proxy.example:8317");
  const plain = new TextEncoder().encode(JSON.stringify({ state: { managementKey: "panel-key" } }));
  const enc = "enc::v2::" + btoa(String.fromCharCode(...plain.map((b, i) => b ^ seed[i % seed.length])));
  const { calls } = page({ local: { "cli-proxy-auth": enc }, responses: [{ status: 200, body: ranking }] });
  await tick(); await tick();
  assert(calls[0] && calls[0].auth === "Bearer panel-key", "panel key: " + JSON.stringify(calls));
});

if (failed) process.exit(1);
