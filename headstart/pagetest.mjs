// Runs the status page's script against a small fake DOM. Usage: node pagetest.mjs page.go
import fs from "node:fs";
import assert from "node:assert/strict";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

class Node_ {
  constructor(tag) { Object.assign(this, { tag, kids: [], className: "", attrs: {}, dataset: {}, style: { setProperty(k, v) { this[k] = v; } }, on: {}, hidden: false, value: "", offsetHeight: 40, offsetWidth: 100 }); }
  append(...kids) { this.kids.push(...kids.map(k => k instanceof Node_ ? k : String(k))); }
  replaceChildren(...kids) { this.kids = []; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(type, fn) { this.on[type] = fn; }
  getBoundingClientRect() { return { left: 0, right: 100, top: 100, bottom: 120 }; }
  focus() { this.focused = true; }
  closest() { return "data-hint" in this.attrs ? this : null; }
  all(test) { return this.kids.flatMap(k => k instanceof Node_ ? [...(test(k) ? [k] : []), ...k.all(test)] : []); }
  querySelectorAll(tag) { return this.all(n => n.tag === tag); }
  cls(name) { return this.all(n => n.className.split(" ").includes(name)); }
  set textContent(v) { this.kids = [String(v)]; }
  get textContent() { return this.kids.map(k => k instanceof Node_ ? k.textContent : k).filter(Boolean).join(" "); }
}
const now = Date.parse("2026-12-28T12:00:00Z") / 1000, HOUR = 3600;
const tick = () => new Promise(r => setTimeout(r, 0));

async function page({ responses, session = {}, local = {} }) {
  let at = now * 1000;
  const els = {}, on = {}, calls = [];
  for (const id of ["signin", "key", "msg", "out", "updated", "refresh", "next", "left", "ring", "hint"]) els["#" + id] = new Node_("div");
  els["#signin"].hidden = els["#refresh"].hidden = els["#next"].hidden = els["#hint"].hidden = true;
  const store = m => ({ getItem: k => m[k] ?? null, setItem: (k, v) => { m[k] = String(v); }, removeItem: k => { delete m[k]; } });
  class Clock extends Date { constructor(...a) { if (a.length) super(...a); else super(at); } static now() { return at; } }
  let every;
  const root = Object.assign(new Node_("html"), { clientWidth: 1000 });
  const env = {
    document: { querySelector: s => els[s], createElement: t => new Node_(t), createElementNS: (ns, t) => new Node_(t), addEventListener: (t, f) => { on[t] = f; }, documentElement: root, activeElement: null, hidden: false },
    window: { addEventListener() {} }, matchMedia: () => ({ matches: false, addEventListener() {} }),
    sessionStorage: store(session), localStorage: store(local), location: { host: "proxy.example" }, navigator: { userAgent: "test" }, Date: Clock,
    setInterval: f => { every = f; },
    fetch: async (url, opts) => {
      calls.push(url + " " + opts.headers.Authorization);
      const r = responses.shift();
      if (!r) throw new Error("offline");
      return { ok: r.status === 200, status: r.status, json: async () => r.body };
    },
  };
  new Function(...Object.keys(env), js)(...Object.values(env));
  await tick();
  return { els, on, calls, session, local, out: els["#out"], pass: async s => { at += s * 1000; every(); await tick(); } };
}
async function test(name, f) {
  for (const zone of ["UTC", "America/New_York", "Asia/Kolkata"]) {
    process.env.TZ = zone;
    try { await f(); } catch (e) { console.error("FAIL " + name + " (" + zone + ")\n" + e.stack); process.exitCode = 1; return; }
  }
  console.log("PASS " + name);
}

const account = (id, state, more = {}) => ({ id, label: id + "@example.com", provider: "claude", state, windows: [], ...more });
const win = (start, by, more = {}) => ({ start: now + start * HOUR, end: now + (start + 5) * HOUR, by, ...more });
const data = (...accounts) => ({ version: "dev", now, stale: false, wait_seconds: 180, queued: 0, running: {}, accounts });
const ok = (...accounts) => ({ status: 200, body: data(...accounts) });
const signedIn = { "headstart-key": "k" };

await test("asks for the key, then reads the status with it", async () => {
  const p = await page({ responses: [ok(account("a", "off"))] });
  assert.equal(p.els["#signin"].hidden, false);
  assert.equal(p.calls.length, 0);
  p.els["#key"].value = " secret ";
  p.els["#signin"].on.submit({ preventDefault() {} });
  await tick();
  assert.deepEqual(p.calls, ["/v0/management/headstart/status Bearer secret"]);
  assert.equal(p.els["#signin"].hidden, true);
});

await test("uses the Management Center's key", async () => {
  const p = await page({ responses: [ok()], local: { "cli-proxy-auth": JSON.stringify({ state: { managementKey: "app" } }) } });
  assert.deepEqual(p.calls, ["/v0/management/headstart/status Bearer app"]);
  assert.match(p.out.textContent, /no Claude or Codex subscription/);
});

await test("a refused key signs out", async () => {
  const p = await page({ responses: [{ status: 401 }], session: { ...signedIn } });
  assert.equal(p.els["#signin"].hidden, false);
  assert.match(p.els["#msg"].textContent, /refused/);
  assert.equal(p.session["headstart-key"], undefined);
});

await test("says what happens on each account, with and without a next step", async () => {
  const states = {
    running: /Resets|Window running/, week: /Week used up/, waiting: /Message at .* Unless someone uses it first/,
    due: /Checking with Claude/, retry: /Next try .* It broke\./, unknown: /Reading its quota/,
    sent: /Message sent Checking whether Claude started a window/,
  };
  const p = await page({ responses: [ok(...Object.keys(states).map(s => account(s, s, s === "retry" ? { error: "It broke.", at: now + 60 } : {})),
    account("busy", "busy", { running: 2 }), account("queued", "busy"), account("gone", "off"), account("free", "no_limit", { provider: "codex" }))], session: signedIn });
  const rows = p.out.cls("say");
  assert.equal(p.els["#msg"].textContent, "");
  assert.equal(rows.length, 9);
  Object.values(states).forEach((want, i) => assert.match(rows[i].textContent, want));
  assert.match(rows[7].textContent, /In use now 2 requests running/);
  assert.match(rows[8].textContent, /waiting for an account/);
  assert.match(p.out.cls("idle")[0].textContent, /Claude gone@example\.com, switched off; Codex free@example\.com, no 5-hour limit\./);
  assert.doesNotMatch(p.out.textContent, /NaN|undefined|Invalid|false/);
});

await test("counts windows and the time gained", async () => {
  const p = await page({ responses: [ok(
    account("a", "running", { color: 2, at: now + 2 * HOUR, last_use: now - 600, windows: [
      win(-200, "message", { sent_at: now - 200 * HOUR, first_use: now - 198 * HOUR }),
      win(-30, "unknown"), win(-20, "use"),
      win(-12, "message", { sent_at: now - 12 * HOUR, first_use: now - 10.5 * HOUR }),
      win(-3, "message", { sent_at: now - 3 * HOUR })] }),
    account("b", "waiting", { color: 9, at: now + 60 }))], session: signedIn });
  const show = id => p.out.querySelectorAll("button").find(b => b.dataset.fk === "span:" + id).on.click();
  assert.match(p.out.cls("next")[0].textContent, /to Claude b/);
  assert.match(p.out.cls("total")[0].textContent, /1h 30m sooner 2 of 3 needed a message, 1 got used/);
  const [a, b] = p.out.cls("r");
  assert.match(a.textContent, /used 10m ago .*Last message/);
  assert.match(b.textContent, /no use seen yet .*No message sent yet/);
  // Colors come again from the ninth account on.
  assert.deepEqual([a.style["--k"], b.style["--k"]], ["var(--c2)", "var(--c1)"]);
  assert.equal(p.out.cls("win").length, 3);
  const labels = p.out.cls("win").map(w => w.attrs["aria-label"]);
  assert.match(labels[1], /resets 1h 30m sooner/);
  assert.match(labels[2], /Not used yet/);
  // Only the time from the message to the first use is striped.
  assert.deepEqual(p.out.cls("win").map(w => w.cls("early").map(i => Math.round(parseFloat(i.style.width)))), [[], [30], [100]]);
  p.on.pointerover({ target: p.out.cls("win")[2] });
  assert.equal(p.els["#hint"].hidden, false);
  assert.match(p.els["#hint"].textContent, /Started by a message at/);
  show("week");
  assert.equal(p.out.cls("win").length, 4);
  show("month");
  assert.equal(p.out.cls("win").length, 5);
  assert.match(p.out.cls("total")[0].textContent, /3h 30m sooner 3 of 4/);
  assert.equal(p.local["headstart-span"], "month");
});

await test("counts down and reads again after 30 seconds", async () => {
  const p = await page({ responses: [ok(account("a", "off")), ok(account("a", "off"))], session: signedIn });
  await p.pass(12);
  assert.equal(p.els["#left"].textContent, "0:18");
  assert.match(p.els["#updated"].textContent, /Updated 12s ago/);
  assert.equal(p.calls.length, 1);
  await p.pass(18);
  assert.equal(p.calls.length, 2);
});

await test("keeps the last answer when the proxy is gone, and says so", async () => {
  const p = await page({ responses: [ok(account("a", "off"))], session: signedIn });
  await p.pass(30);
  assert.match(p.els["#msg"].textContent, /didn't answer/);
  assert.equal(p.out.cls("idle").length, 1);
});

await test("shows the plugin's own errors", async () => {
  const body = { ...data(), error: "The management API refused the key (HTTP 401)", history_error: "disk full" };
  const p = await page({ responses: [{ status: 200, body }], session: signedIn });
  assert.match(p.els["#msg"].textContent, /can't read the accounts.*HTTP 401.*can't be saved.*disk full/);
});
