// Runs the usage page script against a fake DOM. Usage: node pagetest.mjs page.go
import fs from "node:fs";
import assert from "node:assert/strict";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.attrs = {}; this.className = ""; this.hidden = false; this.ownText = ""; this.listeners = {}; this.value = ""; this.style = {}; this.open = false; }
  append(...kids) { for (const k of kids) this.children.push(typeof k === "string" ? { text: k } : k); }
  replaceChildren(...kids) { this.children = []; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(type, fn) { this.listeners[type] = fn; }
  getBoundingClientRect() { return { left: 0, width: 240 }; }
  set textContent(v) { this.ownText = String(v); this.children = []; }
  get textContent() { return [this.ownText, ...this.children.map(c => c.text !== undefined ? c.text : c.textContent)].filter(Boolean).join(" "); }
  has(cls) { return this.className.split(" ").includes(cls); }
  findAll(pred, out = []) { for (const c of this.children) { if (c.tagName) { if (pred(c)) out.push(c); c.findAll(pred, out); } } return out; }
  find(cls) { return this.findAll(n => n.has(cls))[0]; }
  tag(t) { return this.findAll(n => n.tagName === t); }
}

function page({ session = {}, local = {}, responses }) {
  const els = {};
  for (const [id, tag] of [["#signin", "form"], ["#key", "input"], ["#msg", "p"], ["#out", "main"], ["#updated", "span"], ["#refresh", "button"]]) els[id] = new Node_(tag);
  els["#signin"].hidden = els["#refresh"].hidden = true;
  const calls = [];
  const store = m => ({ getItem: k => (k in m ? m[k] : null), setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  const env = {
    document: { querySelector: s => els[s], createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t), documentElement: new Node_("html"), hidden: false },
    sessionStorage: store(session), localStorage: store(local), location: { host: "proxy.example:8317" }, navigator: { userAgent: "test-agent" },
    setInterval: () => 0,
    fetch: async (url, opts) => {
      calls.push({ url, auth: opts.headers.Authorization });
      const r = responses.shift();
      if (!r) throw new Error("no response queued for " + url);
      if (r.throws) throw new Error(r.throws);
      if (r.wait) await r.wait;
      return { ok: r.status === 200, status: r.status, json: async () => r.body };
    },
  };
  new Function(...Object.keys(env), js)(...Object.values(env));
  return { els, calls, out: els["#out"], session, local };
}
const tick = () => new Promise(r => setTimeout(r, 0));
async function test(name, f) { await f(); console.log("PASS " + name); }

const now = "2026-12-20T12:30:00Z";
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
const panel = (out, title) => out.findAll(n => n.has("panel")).find(p => p.tag("h2")[0] && p.tag("h2")[0].textContent === title);

await test("signs in with the saved key, sends Fair Share names and the time zone, and shows the totals", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  assert.equal(p.calls.length, 2);
  assert.deepEqual(p.calls[0], { url: "/v0/management/fairshare/usage", auth: "Bearer k1" });
  assert.match(p.calls[1].url, /^\/v0\/management\/pullsweight\/report\?range=24h&tz=-?\d+&name=alice&name=carol$/);
  assert(p.els["#signin"].hidden && !p.els["#refresh"].hidden);
  const tiles = p.out.findAll(n => n.has("tile")).map(n => n.textContent);
  assert.deepEqual(tiles, [
    "Tool calls 9 in 2 of 3 chats, 1 failed",
    "Chats 3 active in the last 24 hours",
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
  const rows = chart.tag("tr");
  assert.equal(rows.length, 3, "a header and two hours with calls");
  assert.equal(rows[2].textContent.split(" ").pop(), "6");
  const plot = chart.find("plot");
  plot.listeners.keydown({ key: "ArrowLeft", preventDefault() {} });
  const tip = plot.find("area").find("tip");
  assert.equal(plot.findAll(n => n.has("ylab")).length > 0, true);
  assert(!tip.hidden);
  assert.match(tip.textContent, /6 calls/);
  assert.equal(tip.style.transform, "translateX(-100%)");
  plot.listeners.mousemove({ clientX: 0 });
  assert.match(tip.textContent, /: 0 calls/);
  plot.listeners.mouseleave();
  assert(tip.hidden);
});

await test("plugins and servers list their tools, mark unused ones and add up what unused definitions cost", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const g = panel(p.out, "Plugins and MCP servers");
  const groups = g.tag("details");
  assert.equal(groups.length, 2, "built-in tools and slash commands have their own panels");
  assert.match(groups[0].tag("summary")[0].textContent, /^context-mode Plugin 3 2 of 3 4.0 KB 6.0 KB/);
  assert.match(groups[0].textContent, /skill ctx-stats 1 1/);
  assert.match(groups[1].textContent, /^github MCP server dead weight 0 0 of 3/);
  assert.match(g.find("note").textContent, /1 is dead weight: offered but never called, adding 16 KB to each request/);
  groups[0].open = true;
  groups[0].listeners.toggle();
  const b = panel(p.out, "Built-in tools");
  assert.match(b.textContent, /Read dead weight 0 0 of 3/);
  assert.match(b.textContent, /Bash not approved 2 4 2 of 3/);
});

await test("shell commands explain why rtk hook rewrites are invisible, and the small lists and people render", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }] });
  await tick();
  const sh = panel(p.out, "Shell commands");
  assert.match(sh.textContent, /git 3 2 6.7 KB/);
  assert.match(sh.textContent, /rtk go 1 1 8.0 KB 1/);
  assert.match(sh.find("note").textContent, /The rtk panel counts those/);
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
  assert.match(na.find("note").textContent, /Auto mode: Claude Code's auto mode classifier denied it/);
  const rtk = panel(p.out, "rtk");
  assert.match(rtk.find("lede").textContent, /rtk rewrote 30 of 40 shell commands \(75%\) in 2 chats and saved about 125K tokens/);
  assert.match(rtk.textContent, /git 20 0 100%/);
  assert.match(rtk.find("note").textContent, /Reports from alice\. No reports from carol\./);
});

await test("a share under one percent says so instead of 0%", async () => {
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: { ...report, totals: { ...report.totals, calls: 4455, denied: 19 } } }] });
  await tick();
  assert.match(p.out.findAll(n => n.has("tile"))[3].textContent, /<1% of calls didn't run/);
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
  assert.match(p.out.findAll(n => n.has("tile"))[4].textContent, /rtk rewrote No reports from any teammate yet/);
  assert.match(panel(p.out, "rtk").textContent, /No rtk reports yet\. rtk rewrites shell commands on each teammate's computer/);
  assert.equal(panel(p.out, "context-mode"), undefined);
});

await test("a range button and a person reload the report with them", async () => {
  const local = {};
  const p = page({ session: { "pullsweight-key": "k1" }, local, responses: [fairshare, { status: 200, body: report }, { status: 200, body: { ...report, range: "7d" } }, { status: 200, body: { ...report, range: "7d" } }] });
  await tick();
  const buttons = p.out.find("seg").tag("button");
  assert.deepEqual(buttons.map(b => b.attrs["aria-pressed"]), ["true", "false", "false"]);
  buttons[1].listeners.click();
  await tick();
  assert.equal(local["pullsweight-range"], "7d");
  assert.match(p.calls[2].url, /range=7d/);
  assert(panel(p.out, "Tool calls per day"));
  assert.equal(panel(p.out, "Tool calls per day").tag("rect").length, 3, "both hours fall on one day");
  const sel = p.out.tag("select")[0];
  sel.value = scope.bob;
  sel.listeners.change();
  await tick();
  assert.match(p.calls[3].url, new RegExp("range=7d&tz=-?\\d+&person=" + scope.bob + "&name=alice"));
  assert.equal(p.calls.length, 4, "Fair Share names are fetched once");
});

await test("a click during a refresh loads again afterwards with the new range", async () => {
  let release;
  const slow = new Promise(r => { release = r; });
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [fairshare, { status: 200, body: report }, { wait: slow, status: 200, body: report }, { status: 200, body: { ...report, range: "30d" } }] });
  await tick();
  p.els["#refresh"].listeners.click();
  await tick();
  p.out.find("seg").tag("button")[2].listeners.click();
  await tick();
  assert.equal(p.calls.length, 3, "the click waits for the refresh");
  release();
  await tick(); await tick();
  assert.equal(p.calls.length, 4);
  assert.match(p.calls[3].url, /range=30d/);
});

await test("without Fair Share the report still loads, and an empty range says so", async () => {
  const empty = { ...report, totals: { calls: 0, errors: 0, bytes: 0, chats: 0, tool_chats: 0 }, groups: [], shell: [], skills: [], commands: [], people: [], clients: [], series: { groups: [], hours: [] } };
  const p = page({ session: { "pullsweight-key": "k1" }, responses: [{ status: 404, body: {} }, { status: 200, body: empty }] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  assert.match(p.calls[1].url, /report\?range=24h&tz=-?\d+$/);
  assert.match(p.out.textContent, /No chats yet in the last 24 hours/);
  assert.equal(p.out.tag("select").length, 0);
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
  assert.equal(p.els["#msg"].textContent, "Couldn't load the usage report: offline");
});

await test("with no key the sign-in form shows", async () => {
  const p = page({ responses: [] });
  await tick();
  assert(!p.els["#signin"].hidden);
  assert.equal(p.calls.length, 0);
});
