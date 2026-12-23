package main

const usagePage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pulls Weight</title>
<style>
:root{color-scheme:light;--bg:#f4f6fa;--panel:#fff;--ink:#152439;--muted:#53657b;--line:#dbe2eb;--grid:#e7edf5;--accent:#b93d0c;--soft:#fff0e6;--warn:#8c440c;--notice:#fff3dc;--deny:#a1261d;--deny-bg:#fde4e3;
--s1:#257de0;--s2:#f47230;--s3:#00b894;--s4:#f2a600;--s5:#ee7fac;--s6:#008a17;--other:#a3adbb}
:root[data-theme=dark]{color-scheme:dark;--bg:#101620;--panel:#18202c;--ink:#f1f5fa;--muted:#aebdd0;--line:#354051;--grid:#2a3443;--accent:#fdba8c;--soft:#43281a;--warn:#ffca88;--deny:#ff9e9b;--deny-bg:#4a1d20;--notice:#402f21;
--s1:#338ced;--s2:#e76624;--s3:#00a888;--s4:#d28e05;--s5:#e24d8b;--s6:#0aac23;--other:#5d6878}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.wrap{max-width:1160px;margin:auto;padding:24px 32px 48px}
[data-embedded] .wrap{padding-top:80px}
header,.row,.brand,.legend{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
header{justify-content:space-between;border-bottom:1px solid var(--line);padding-bottom:16px;margin-bottom:20px}
.brand{font-weight:680;font-size:17px;gap:7px}.brand svg{color:var(--accent);width:23px;height:23px}
.version,#updated,.sub,.note,.legend{font-size:13px;font-weight:400;color:var(--muted)}
h1,h2,h3,p{margin:0}h1{font-size:26px;letter-spacing:-.7px}h2{font-size:17px;letter-spacing:-.25px}h3{font-size:14px}
button,input,select{font:inherit;border:1px solid var(--line);border-radius:8px;background:var(--panel);color:var(--ink);padding:6px 12px}
button,summary{cursor:pointer;font-weight:600}button:hover,summary:hover{color:var(--accent)}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.signin{max-width:470px;margin:48px auto}.signin p{margin:6px 0 20px}.signin .row{margin-top:6px}.signin input{flex:1}.primary,.primary:hover{background:var(--ink);color:var(--panel)}
#msg:not(:empty),.alert{padding:11px 15px;margin:12px 0;border-radius:9px;color:var(--warn);background:var(--notice)}
.panel,.signin{border-radius:14px;background:var(--panel);border:1px solid var(--line);padding:20px 22px}
main>*+*{margin-top:16px}
.controls{justify-content:space-between}
.seg{display:inline-flex;border:1px solid var(--line);border-radius:9px;overflow:hidden;background:var(--panel)}
.seg button{border:0;border-radius:0;padding:6px 14px;font-weight:600;color:var(--muted)}.seg button+button{border-left:1px solid var(--line)}
.seg button[aria-pressed=true]{background:var(--soft);color:var(--accent)}
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,160px),1fr));gap:12px}
.tile{border-radius:12px;background:var(--panel);border:1px solid var(--line);padding:14px 16px}
.tile b{display:block;font-size:24px;letter-spacing:-.5px;line-height:1.25;margin:2px 0}
.tile h3{font-size:13px;font-weight:600;color:var(--muted)}
.head{display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap;margin-bottom:10px}
.legend{gap:6px 14px}.legend span{display:inline-flex;align-items:center;gap:6px}.legend i,.tip i{display:inline-block;width:10px;height:10px;border-radius:3px}
.plot{position:relative;margin-top:12px;padding-right:44px;outline-offset:6px}.area{position:relative}
.plot svg{display:block;width:100%;height:170px;overflow:visible}
.ylab{position:absolute;right:0;width:38px;text-align:right;font-size:11px;line-height:1;color:var(--muted);transform:translateY(-50%)}
.xaxis{display:flex;justify-content:space-between;font-size:11px;color:var(--muted);margin:6px 44px 0 0}
.tip{position:absolute;top:0;z-index:2;min-width:170px;max-width:260px;background:var(--ink);color:var(--panel);padding:8px 11px;border-radius:8px;font-size:12px;line-height:1.55;pointer-events:none}
.tip div{display:flex;align-items:center;gap:6px}.tip div span{flex:1}.tip strong{display:block;margin-bottom:2px}
.list{--cols:minmax(0,2.4fr) repeat(5,minmax(0,1fr))}.short{--cols:minmax(0,2fr) repeat(4,minmax(0,1fr))}.mini{--cols:minmax(0,2fr) repeat(2,minmax(0,.7fr))}
.grid{display:grid;grid-template-columns:var(--cols);column-gap:14px}
.cell{padding:8px 0;border-top:1px solid var(--line);text-align:right;white-space:nowrap}
.cell.name{text-align:left;white-space:normal}
.th .cell{font-size:12px;color:var(--muted);font-weight:600;border-top:0;padding-top:0}
.list summary{list-style:none}.list summary::-webkit-details-marker{display:none}
.list summary .name::before{content:"";display:inline-block;border:4px solid transparent;border-left:6px solid var(--muted);margin-right:7px;vertical-align:1px}
.list details[open]>summary .name::before{transform:rotate(90deg);transform-origin:3px 4px}
.child .cell{font-size:13px;color:var(--muted)}.child .cell.name{padding-left:20px;color:var(--ink)}
.pill{display:inline-block;background:var(--bg);color:var(--muted);padding:1px 7px;border-radius:6px;font-size:11.5px;font-weight:650;margin-left:7px;vertical-align:1px;white-space:nowrap}
.pill.idle{background:var(--notice);color:var(--warn)}.pill.deny{background:var(--deny-bg);color:var(--deny)}
.kind{font-size:12px;color:var(--muted);margin-right:6px}
.trio{display:grid;grid-template-columns:repeat(3,1fr);gap:16px}
.note{margin-top:10px}
.people button{border:0;background:none;padding:0;color:var(--accent);font-weight:600;text-align:left}
.people .current{color:var(--ink)}
table{border-collapse:collapse;font-size:12px;margin-top:8px;width:100%}th,td{text-align:right;padding:4px 8px;border-top:1px solid var(--line)}th:first-child,td:first-child{text-align:left}
details.table{margin-top:10px}details.table summary{font-size:13px;color:var(--accent)}
.foot{font-size:12px;color:var(--muted)}
.deny-list{--cols:minmax(0,2fr) minmax(0,1.1fr) repeat(5,minmax(0,.75fr))}.quad{--cols:minmax(0,2fr) repeat(3,minmax(0,.8fr))}.deny-list .kind{margin:0 0 0 7px}
.lede{margin:2px 0 12px}
@media(max-width:900px){.trio{grid-template-columns:1fr}}
@media(max-width:640px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:16px}.version{display:none}h1{font-size:22px}
.list,.short,.deny-list{--cols:minmax(0,2fr) repeat(2,minmax(0,1fr))}.wide{display:none}.tile b{font-size:20px}}
@media(forced-colors:active){.plot rect{fill:CanvasText}}
</style>
</head>
<body>
<div class="wrap">
<header>
<div class="brand"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7.2 11.5C5.6 7.5 7 3.8 12 3.8s6.4 3.7 4.8 7.7" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"/><path d="M6.4 21a7 7 0 1 1 11.2 0z" fill="currentColor"/></svg>Pulls Weight <span class="version">v{{version}}</span></div>
<div class="row"><span id="updated"></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h1>See which tools pull their weight</h1>
<p class="sub">Enter the management key to see which tools agents use across every chat on this proxy, which ones they carry without using, and which ones nobody approved.</p>
<label for="key">Management key</label>
<div class="row"><input id="key" type="password" autocomplete="current-password"><button class="primary" type="submit">Sign in</button></div>
</form>
<p id="msg" role="status"></p>
<main id="out"></main>
</div>
<script>
"use strict";
const $ = s => document.querySelector(s);
const SVG = "http://www.w3.org/2000/svg";
let key = "";
try { key = sessionStorage.getItem("pullsweight-key") || ""; } catch (e) {}
let range = "24h";
try { range = localStorage.getItem("pullsweight-range") || "24h"; } catch (e) {}
if (!["24h","7d","30d"].includes(range)) range = "24h";
let person = "";
let names = null;
let busy = false, again = false;
const opened = {};
function applyTheme() {
  let t = "auto";
  try { t = JSON.parse(localStorage.getItem("cli-proxy-theme") || "{}").state.theme || "auto"; } catch (e) {}
  const osDark = typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.setAttribute("data-theme", t === "dark" || (t === "auto" && osDark) ? "dark" : "light");
}
applyTheme();
// The Management Center floats buttons over the frame's top corners.
try { if (window.self !== window.top) document.documentElement.setAttribute("data-embedded", ""); } catch (e) {}
try {
  window.addEventListener("storage", e => { if (e.key === "cli-proxy-theme") applyTheme(); });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", applyTheme);
} catch (e) {}

// EasyCLIProxyAPI stores plain JSON. The web Management Center uses its own encoding.
function appKey() {
  try {
    let raw = localStorage.getItem("cli-proxy-auth");
    if (!raw) return "";
    const v1 = raw.startsWith("enc::v1::");
    if (v1 || raw.startsWith("enc::v2::")) {
      const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|" + location.host + (v1 ? "|" + navigator.userAgent : ""));
      const bytes = Uint8Array.from(atob(raw.slice(9)), c => c.charCodeAt(0));
      raw = new TextDecoder().decode(bytes.map((b, i) => b ^ seed[i % seed.length]));
    }
    const k = JSON.parse(raw).state.managementKey;
    return typeof k === "string" ? k.trim() : "";
  } catch (e) { return ""; }
}
function el(tag, cls, ...kids) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  for (const k of kids) if (k != null && k !== "") e.append(k);
  return e;
}
const div = (cls, ...kids) => el("div", cls, ...kids);
const cell = (cls, ...kids) => div("cell " + (cls || ""), ...kids);
const line = (cls, ...cells) => div("grid " + (cls || ""), ...cells);
const pill = (s, cls = "") => el("span", "pill " + cls, s);
function svg(tag, attrs) {
  const e = document.createElementNS(SVG, tag);
  for (const k in attrs) e.setAttribute(k, attrs[k]);
  return e;
}
const num = n => Number(n || 0).toLocaleString();
function size(b) {
  b = Number(b || 0);
  if (b < 1000) return b + " B";
  if (b < 1e6) return (b / 1e3).toFixed(b < 1e4 ? 1 : 0) + " KB";
  return (b / 1e6).toFixed(b < 1e7 ? 1 : 0) + " MB";
}
const avg = r => r.calls ? size(Math.round(r.bytes / r.calls)) : "";
const pct = (a, b) => !b || !a ? "0%" : a * 100 / b < 0.5 ? "<1%" : Math.round(a * 100 / b) + "%";
const clock = ms => new Date(ms).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
const day = ms => new Date(ms).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });
const kinds = { plugin: "Plugin", mcp: "MCP server", builtin: "Built-in", commands: "Commands" };
function groupName(d, id) {
  const g = d.groups.find(x => x.id === id);
  return g ? g.name : id;
}
const color = i => i < 0 ? "var(--other)" : "var(--s" + (i + 1) + ")";
const rangeLabel = { "24h": "24 hours", "7d": "7 days", "30d": "30 days" };

// ---------- loading ----------

function signedIn(on) {
  $("#signin").hidden = on;
  $("#refresh").hidden = !on;
  if (!on) { $("#out").replaceChildren(); $("#updated").textContent = ""; }
}
function signOut(why) {
  key = ""; names = null;
  try { sessionStorage.removeItem("pullsweight-key"); } catch (e) {}
  signedIn(false);
  $("#msg").textContent = why || "";
}
async function get(path) {
  const opts = { headers: { Authorization: "Bearer " + key } };
  try { opts.signal = AbortSignal.timeout(30000); } catch (e) {}
  return fetch(path, opts);
}
async function load() {
  if (!key) key = appKey();
  if (!key) { signedIn(false); return; }
  // A click during a refresh loads again once it ends, with the new choice.
  if (busy) { again = true; return; }
  busy = true;
  try {
    // Fair Share knows people's names. The core gives this plugin only a
    // hash of each name, so the page sends the names to have them matched.
    if (names === null) {
      names = [];
      try {
        const r = await get("/v0/management/fairshare/usage");
        if (r.ok) names = ((await r.json()).users || []).map(u => u.name).filter(Boolean);
      } catch (e) {}
    }
    const q = ["range=" + range, "tz=" + (-new Date().getTimezoneOffset())];
    if (person) q.push("person=" + encodeURIComponent(person));
    for (const n of names) q.push("name=" + encodeURIComponent(n));
    const r = await get("/v0/management/pullsweight/report?" + q.join("&"));
    if (r.status === 401 || r.status === 403) { signOut("The proxy refused that management key."); return; }
    if (!r.ok) throw new Error("the proxy answered HTTP " + r.status);
    const d = await r.json();
    $("#msg").textContent = "";
    signedIn(true);
    render(d);
    $("#updated").textContent = "Updated " + clock(Date.parse(d.now));
  } catch (e) {
    $("#msg").textContent = "Couldn't load the usage report: " + e.message;
  } finally {
    busy = false;
    if (again) { again = false; load(); }
  }
}
$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  names = null;
  try { sessionStorage.setItem("pullsweight-key", key); } catch (e2) {}
  load();
});
$("#refresh").addEventListener("click", () => load());
setInterval(() => { if (!document.hidden && key) load(); }, 60000);

// ---------- page ----------

function render(d) {
  const parts = [controls(d)];
  if (!d.totals.chats) {
    parts.push(div("panel", el("h2", "", "No chats yet in the last " + rangeLabel[d.range]),
      el("p", "sub", "The plugin counts a tool call when the agent sends its result back to the model, so the first numbers appear one tool call into the next chat.")));
  } else {
    parts.push(tiles(d), chart(d), notApproved(d), groups(d), builtins(d), shell(d), rtkPanel(d), ctxPanel(d), extras(d));
  }
  parts.push(people(d), foot(d));
  $("#out").replaceChildren(...parts.filter(Boolean));
}

function controls(d) {
  const seg = div("seg");
  for (const r of ["24h", "7d", "30d"]) {
    const b = el("button", "", r === "24h" ? "24 hours" : r === "7d" ? "7 days" : "30 days");
    b.type = "button";
    b.setAttribute("aria-pressed", String(r === d.range));
    b.addEventListener("click", () => { range = r; try { localStorage.setItem("pullsweight-range", r); } catch (e) {} load(); });
    seg.append(b);
  }
  const left = div("row", seg);
  if (d.people.length > 1 || person) {
    const sel = el("select");
    sel.setAttribute("aria-label", "Person");
    const opt = (v, t) => { const o = el("option", "", t); o.value = v; o.selected = v === person; return o; };
    sel.append(opt("", "Everyone"));
    for (const p of d.people) sel.append(opt(p.id, p.name));
    sel.addEventListener("change", () => { person = sel.value; load(); });
    left.append(sel);
  }
  const agents = d.clients.map(c => c.name + " " + num(c.chats)).join(", ");
  return div("row controls", left, agents ? el("span", "sub", "Chats by agent: " + agents) : null);
}

function tile(title, value, note) {
  return div("tile", el("h3", "", title), el("b", "", value), el("p", "sub", note));
}
function tiles(d) {
  const t = d.totals;
  return div("tiles",
    tile("Tool calls", num(t.calls), "in " + num(t.tool_chats) + " of " + num(t.chats) + " chats, " + num(t.errors) + " failed"),
    tile("Chats", num(t.chats), "active in the last " + rangeLabel[d.range]),
    tile("Results sent to the model", size(t.bytes), t.calls ? size(Math.round(t.bytes / t.calls)) + " per call on average" : ""),
    tile("Not approved", num(t.denied), pct(t.denied, t.calls) + " of calls didn't run"),
    rtkSeen(d) ? tile("rtk rewrote", pct(d.rtk.rewritten, d.rtk.rewritten + d.rtk.passed), "of shell commands, saving " + tokens(d.rtk.saved_tokens) + " tokens")
      : tile("rtk rewrote", "No reports", "from any teammate yet"));
}

// buckets are the chart's bars: hours for 24 hours, local days otherwise.
// An hour counts toward the bar it starts in, which is how the report counts.
function buckets(d) {
  const now = Date.parse(d.now), width = d.series.groups.length + 1, out = [];
  const bar = (start, end) => ({ start, end, vals: new Array(width).fill(0), total: 0 });
  if (d.range === "24h") {
    const h0 = (Math.floor(now / 3600000) - 23) * 3600000;
    for (let i = 0; i < 24; i++) out.push(bar(h0 + i * 3600000, h0 + (i + 1) * 3600000));
  } else {
    const days = d.range === "7d" ? 7 : 30, today = new Date(now);
    today.setHours(0, 0, 0, 0);
    for (let i = days - 1; i >= 0; i--) {
      const s = new Date(today), e = new Date(today);
      s.setDate(s.getDate() - i); e.setDate(e.getDate() - i + 1);
      out.push(bar(s.getTime(), e.getTime()));
    }
  }
  for (const row of d.series.hours) {
    const t = row[0] * 1000, b = out.find(x => t >= x.start && t < x.end);
    if (!b) continue;
    for (let i = 0; i < width; i++) { b.vals[i] += row[i + 1]; b.total += row[i + 1]; }
  }
  return out;
}
const bucketName = (d, b) => d.range === "24h" ? clock(b.start) + " to " + clock(b.end) : day(b.start);

function chart(d) {
  const bars = buckets(d), ids = d.series.groups, n = bars.length;
  const series = ids.map((id, i) => ({ name: groupName(d, id), color: color(i) }));
  if (bars.some(b => b.vals[ids.length])) series.push({ name: "Other", color: color(-1) });
  const legend = series.length < 2 ? null : div("legend", ...series.map(s => { const i = el("i"); i.style.background = s.color; return el("span", "", i, s.name); }));
  const max = Math.max(1, ...bars.map(b => b.total));
  const step = niceStep(max), top = Math.ceil(max / step) * step;
  const W = 1000, H = 170, slot = W / n, gap = Math.min(8, slot * 0.25);
  const plot = svg("svg", { viewBox: "0 0 " + W + " " + H, preserveAspectRatio: "none", "aria-hidden": "true" });
  const area = div("area", plot), wrap = div("plot", area);
  for (let v = step; v <= top; v += step) {
    const y = H - v / top * H;
    plot.append(svg("line", { x1: 0, x2: W, y1: y, y2: y, stroke: "var(--grid)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
    const lab = el("span", "ylab", num(v));
    lab.style.top = (y / H * 100) + "%";
    wrap.append(lab);
  }
  plot.append(svg("line", { x1: 0, x2: W, y1: H, y2: H, stroke: "var(--line)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
  bars.forEach((b, i) => {
    let y = H;
    b.vals.forEach((v, s) => {
      if (!v) return;
      const h = v / top * H, seg = Math.max(0, h - 2);
      y -= h;
      if (seg > 0) plot.append(svg("rect", { x: i * slot + gap / 2, y: y + 2, width: slot - gap, height: seg, fill: s < ids.length ? color(s) : color(-1) }));
    });
  });
  wrap.tabIndex = 0;
  wrap.setAttribute("role", "img");
  wrap.setAttribute("aria-label", "Tool calls per " + (d.range === "24h" ? "hour" : "day") + ". Use the arrow keys to read each bar.");
  const tip = div("tip");
  tip.hidden = true;
  area.append(tip);
  let active = -1;
  const show = i => {
    active = i;
    if (i < 0) { tip.hidden = true; return; }
    const b = bars[i];
    const lines = [el("strong", "", bucketName(d, b) + ": " + num(b.total) + " calls")];
    b.vals.forEach((v, s) => {
      if (!v) return;
      const sw = el("i"); sw.style.background = s < ids.length ? color(s) : color(-1);
      lines.push(div("", sw, el("span", "", s < ids.length ? series[s].name : "Other"), num(v)));
    });
    tip.replaceChildren(...lines);
    tip.hidden = false;
    const x = (i + 0.5) / n * 100;
    tip.style.left = x + "%";
    tip.style.transform = x < 20 ? "none" : x > 80 ? "translateX(-100%)" : "translateX(-50%)";
  };
  wrap.addEventListener("mousemove", e => {
    const r = area.getBoundingClientRect();
    show(Math.max(0, Math.min(n - 1, Math.floor((e.clientX - r.left) / (r.width || 1) * n))));
  });
  wrap.addEventListener("mouseleave", () => show(-1));
  wrap.addEventListener("blur", () => show(-1));
  wrap.addEventListener("keydown", e => {
    if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
      e.preventDefault();
      show(active < 0 ? (e.key === "ArrowRight" ? 0 : n - 1) : Math.max(0, Math.min(n - 1, active + (e.key === "ArrowRight" ? 1 : -1))));
    } else if (e.key === "Escape") show(-1);
  });
  const axis = div("xaxis", el("span", "", d.range === "24h" ? clock(bars[0].start) : day(bars[0].start)), el("span", "", d.range === "24h" ? "now" : "today"));
  const table = el("table");
  const head = el("tr", "", el("th", "", d.range === "24h" ? "Hour" : "Day"), ...series.map(s => el("th", "", s.name)), el("th", "", "Total"));
  table.append(head);
  for (const b of bars) if (b.total) table.append(el("tr", "", el("td", "", bucketName(d, b)), ...series.map((s, i) => el("td", "", num(b.vals[i < ids.length ? i : ids.length]))), el("td", "", num(b.total))));
  return div("panel",
    div("head", el("h2", "", "Tool calls per " + (d.range === "24h" ? "hour" : "day")), legend),
    wrap, axis, disclose("table", "Show as a table", table));
}
function niceStep(max) {
  const raw = max / 3, p = Math.pow(10, Math.floor(Math.log10(raw))), m = raw / p;
  return Math.max(1, (m <= 1 ? 1 : m <= 2 ? 2 : m <= 5 ? 5 : 10) * p);
}
function disclose(cls, title, ...body) {
  const d = el("details", cls, el("summary", "", title), ...body);
  d.open = !!opened[cls];
  d.addEventListener("toggle", () => { opened[cls] = d.open; });
  return d;
}

const usedIn = r => r.offered ? num(r.chats) + " of " + num(r.offered) : num(r.chats);
const childKinds = { skill: "skill", agent: "subagent", command: "command" };

// toolCells are one row of a plugin, server or built-in table.
function toolCells(r, name) {
  return [name, cell("", num(r.calls)), cell("", usedIn(r)), cell("wide", avg(r)), cell("wide", r.def_bytes ? size(r.def_bytes) : ""), cell("wide", r.errors ? num(r.errors) : "")];
}
const idle = r => r.calls ? null : pill("dead weight", "idle");
const denied = r => r.denied ? pill("not approved " + num(r.denied), "deny") : null;
const tokens = n => n >= 1e6 ? (n / 1e6).toFixed(1) + "M" : n >= 1e3 ? Math.round(n / 1e3) + "K" : num(n);
const rtkSeen = d => d.rtk.rewritten + d.rtk.passed > 0;

function groups(d) {
  const list = d.groups.filter(g => g.kind === "plugin" || g.kind === "mcp");
  if (!list.length) return null;
  const table = div("list", line("th", cell("name", "Plugin or MCP server"), cell("", "Calls"), cell("", "Chats"), cell("wide", "Avg result"), cell("wide", "Definitions"), cell("wide", "Failed")));
  for (const g of list) {
    const det = el("details", "", el("summary", "grid", ...toolCells(g, cell("name", g.name, pill(kinds[g.kind]), idle(g), denied(g)))));
    det.open = !!opened[g.id];
    det.addEventListener("toggle", () => { opened[g.id] = det.open; });
    for (const r of g.rows) det.append(line("child", ...toolCells(r, cell("name", childKinds[r.kind] ? el("span", "kind", childKinds[r.kind]) : null, r.name, idle(r), denied(r)))));
    table.append(det);
  }
  const unused = list.filter(g => !g.calls && g.def_bytes);
  const waste = unused.reduce((s, g) => s + g.def_bytes, 0);
  return div("panel", div("head", el("h2", "", "Plugins and MCP servers"), el("span", "sub", "Open a row to see its tools")), table,
    el("p", "note", "Chats counts the chats that called it, out of the chats whose agent offered its tools. Definitions is the size of its tool definitions, which the agent sends with every request." +
      (unused.length ? " " + unused.length + (unused.length === 1 ? " is" : " are") + " dead weight: offered but never called, adding " + size(waste) + " to each request." : "")));
}

function builtins(d) {
  const g = d.groups.find(x => x.kind === "builtin");
  if (!g) return null;
  const table = div("list", line("th", cell("name", "Tool"), cell("", "Calls"), cell("", "Chats"), cell("wide", "Avg result"), cell("wide", "Definition"), cell("wide", "Failed")));
  for (const r of g.rows) table.append(line("", ...toolCells(r, cell("name", r.name, idle(r), denied(r)))));
  return div("panel", div("head", el("h2", "", "Built-in tools"), el("span", "sub", "The agents' own tools, such as Bash or Read")), table);
}

function shell(d) {
  if (!d.shell.length) return null;
  const row = r => line("", cell("name", r.name), cell("", num(r.calls)), cell("", num(r.chats)), cell("wide", avg(r)), cell("wide", r.errors ? num(r.errors) : ""));
  const table = div("list short", line("th", cell("name", "Program"), cell("", "Calls"), cell("", "Chats"), cell("wide", "Avg result"), cell("wide", "Failed")), ...d.shell.slice(0, 20).map(row));
  const panel = div("panel", div("head", el("h2", "", "Shell commands"), el("span", "sub", "The first program each shell call ran")), table);
  if (d.shell.length > 20) panel.append(disclose("table", "Show " + (d.shell.length - 20) + " more", div("list short", ...d.shell.slice(20).map(row))));
  panel.append(el("p", "note", "A command rtk rewrote shows here under the model's own name for it, such as git, because rtk rewrites it on the teammate's computer. The rtk panel counts those. Rows that start with rtk are commands the model wrote with rtk itself."));
  return panel;
}

// context-mode's event types, as the page names them.
const ctxNames = {
  "read-redirected": "Reads it sent to its sandbox", "bash-redirected": "Shell output it sent to its sandbox",
  "webfetch-redirected": "Web pages it sent to its sandbox", "index-write": "Content it indexed instead",
  "snapshot-built": "Session snapshots it built", "snapshot-consumed": "Session snapshots read back",
  "cache-hit": "Answers from its cache", "sandbox-execute": "Sandbox runs",
};
function ctxPanel(d) {
  const c = d.context_mode;
  if (!c || !c.kinds.length) return null;
  const row = k => line("", cell("name", ctxNames[k.name] || k.name), cell("", num(k.events)), cell("", k.bytes_kept_out ? size(k.bytes_kept_out) : ""), cell("wide", k.bytes_returned ? size(k.bytes_returned) : ""));
  return div("panel", div("head", el("h2", "", "context-mode"), el("span", "sub", "What it kept out of the model's context, on teammates' computers")),
    el("p", "lede", "context-mode kept " + size(c.bytes_kept_out) + " out of the model's context in " + num(c.chats) + (c.chats === 1 ? " chat" : " chats") + ", by its own count."),
    div("list short", line("th", cell("name", "What"), cell("", "Times"), cell("", "Kept out"), cell("wide", "Returned")), ...c.kinds.map(row)),
    el("p", "note", "Its calls show under Plugins and MCP servers. These numbers come from its own log on each computer, which the reporter that rtk uses sends too."));
}

const reasons = [["prompt", "Said no"], ["auto", "Auto mode"], ["rule", "Rule"], ["hook", "Hook"]];
function notApproved(d) {
  if (!d.denied.length) return null;
  const row = x => line("", cell("name", x.tool, x.detail ? el("span", "kind", x.detail) : null), cell("", x.agent),
    ...reasons.map(([k]) => cell("wide", x[k] ? num(x[k]) : "")), cell("", num(x.total)));
  const table = div("list deny-list", line("th", cell("name", "Tool"), cell("", "Agent"), ...reasons.map(([, l]) => cell("wide", l)), cell("", "Total")),
    ...d.denied.slice(0, 15).map(row));
  const panel = div("panel", div("head", el("h2", "", "Not approved"), el("span", "sub", "Calls the agent asked for and didn't run")), table);
  if (d.denied.length > 15) panel.append(disclose("table", "Show " + (d.denied.length - 15) + " more", div("list deny-list", ...d.denied.slice(15).map(row))));
  panel.append(el("p", "note", "Said no: the person declined when the agent asked. Auto mode: Claude Code's auto mode classifier denied it. Rule: a permission rule or Codex approval setting denied it, or it needed a permission nobody granted. Hook: a hook blocked it, for example context-mode sending curl to its own tool."));
  return panel;
}

function rtkPanel(d) {
  const reporting = d.people.filter(p => p.rtk_report), silent = d.people.filter(p => p.known && !p.rtk_report);
  const how = "rtk rewrites shell commands on each teammate's computer, where the proxy can't see them. The setup command of Fair Share 0.12.0 or newer installs a reporter that sends rtk's and context-mode's own counts after each Claude Code turn, if sqlite3 is installed. Teammates who ran setup before both plugins were on this proxy run it again. ~/.config/pullsweight/report.log on their computer says what each run sent.";
  if (!rtkSeen(d)) {
    return div("panel", div("head", el("h2", "", "rtk")), el("p", "sub", (reporting.length ? "No rtk reports in the last " + rangeLabel[d.range] + ". " : "No rtk reports yet. ") + how));
  }
  const r = d.rtk, all = r.rewritten + r.passed;
  const row = p => line("", cell("name", p.name), cell("", num(p.rewritten)), cell("", num(p.passed)), cell("wide", pct(p.rewritten, p.rewritten + p.passed)));
  const table = div("list short", line("th", cell("name", "Program"), cell("", "Rewritten"), cell("", "Passed through"), cell("wide", "Rewritten share")),
    ...r.programs.slice(0, 15).map(row));
  const panel = div("panel", div("head", el("h2", "", "rtk"), el("span", "sub", "Shell commands rtk rewrote on teammates' computers")),
    el("p", "lede", "rtk rewrote " + num(r.rewritten) + " of " + num(all) + " shell commands (" + pct(r.rewritten, all) + ") in " + num(r.chats) + (r.chats === 1 ? " chat" : " chats") + " and saved about " + tokens(r.saved_tokens) + " tokens, by rtk's own count."), table);
  if (r.programs.length > 15) panel.append(disclose("table", "Show " + (r.programs.length - 15) + " more", div("list short", ...r.programs.slice(15).map(row))));
  panel.append(el("p", "note", "Reports from " + (reporting.map(p => p.name).join(", ") || "nobody") + "." + (silent.length ? " No reports from " + silent.map(p => p.name).join(", ") + ". " + how : "")));
  return panel;
}

function mini(title, rows, label) {
  if (!rows.length) return null;
  const table = div("list mini", line("th", cell("name", label), cell("", "Calls"), cell("", "Chats")),
    ...rows.slice(0, 15).map(r => line("", cell("name", r.name), cell("", num(r.calls)), cell("", num(r.chats)))));
  return div("panel", div("head", el("h2", "", title)), table);
}
function extras(d) {
  const parts = [mini("Skills", d.skills, "Skill"), mini("Subagents", d.agents, "Type"), mini("Slash commands", d.commands, "Command")].filter(Boolean);
  return parts.length ? div("trio", ...parts) : null;
}

function people(d) {
  if (d.people.length < 2 && !person) return null;
  const table = div("list quad people", line("th", cell("name", "Person"), cell("", "Calls"), cell("", "Chats"), cell("", "rtk")));
  for (const p of d.people) {
    const b = el("button", p.id === person ? "current" : "", p.name);
    b.type = "button";
    b.addEventListener("click", () => { person = p.id === person ? "" : p.id; load(); });
    table.append(line("", cell("name", b), cell("", num(p.calls)), cell("", num(p.chats)), cell("", p.rtk_report ? pct(Math.round(p.rtk_share * 1000), 1000) : "no reports")));
  }
  const unnamed = d.people.some(p => !p.known && p.id);
  return div("panel", div("head", el("h2", "", "People"), el("span", "sub", person ? "Showing one person. Click the name again for everyone." : "Click a name to see only that person")), table,
    unnamed ? el("p", "note", "A key with no name belongs to no Fair Share person, for example one of the core's own API keys.") : null);
}

function foot(d) {
  const h = d.health, bits = ["Read " + num(h.scanned) + " requests since the proxy started."];
  if (h.dropped) bits.push(num(h.dropped) + " went uncounted while the plugin was busy.");
  if (h.failed) bits.push(num(h.failed) + " couldn't be read" + (h.last_error ? ", most recently: " + h.last_error : "") + ".");
  if (h.save_error) bits.push("Saving the usage file failed: " + h.save_error + ".");
  bits.push("Keeps everything in " + h.data_file + (d.data_since ? ", starting " + day(Date.parse(d.data_since)) : "") + ". This page shows up to 30 days.");
  return el("p", "foot", bits.join(" "));
}

load();
</script>
</body>
</html>
`
