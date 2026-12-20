package main

// statusPage shows each provider's accounts in the order new sessions get
// them. It is static: its script reads /v0/management/resetfirst/ranking with
// the management key, which it takes from the Management Center's storage
// when it can and asks for otherwise. It loads nothing from other sites. The
// layout and colors follow Fair Share's page.
const statusPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Resets Next</title>
<style>
  :root {
    color-scheme: light;
    --bg: #fff; --text: #191b22; --muted: #636977; --line: #e3e5eb; --soft: #f6f7f9; --edge: #d5d8e0;
    --ink: #514ad6; --tint: #514ad60d; --ok: #18845e; --amber: #db911b; --warn: #aa6605; --bad: #c23939;
    --c0: #514ad6; --c1: #0e9f8e; --c2: #e0782a; --c3: #c2417a; --c4: #2f80d1; --c5: #7c8d1e;
  }
  :root[data-theme=dark] {
    color-scheme: dark;
    --bg: #121316; --text: #eeeef1; --muted: #a2a6b2; --line: #2b2d34; --soft: #1b1c21; --edge: #393c46;
    --ink: #a49aff; --tint: #a49aff12; --ok: #4ec69b; --amber: #ecb35c; --warn: #ecb35c; --bad: #ff8080;
    --c0: #a49aff; --c1: #3fd0bd; --c2: #f5a25e; --c3: #f07bb0; --c4: #6fb2ff; --c5: #b9cc55;
  }
  * { box-sizing: border-box; }
  html { -webkit-text-size-adjust: 100%; }
  body { margin: 0; background: var(--bg); color: var(--text); font: 14px/1.45 -apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif;
    font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
  .wrap { max-width: 1144px; margin: 0 auto; padding: 0 max(24px, env(safe-area-inset-right)) 96px max(24px, env(safe-area-inset-left)); }
  /* The Management Center's floating buttons reach 76px down from the top of the frame. */
  [data-embedded] .wrap { padding-top: 80px; }
  [hidden], #msg:empty { display: none !important; }
  h1, h2, p { margin: 0; }
  .top { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 16px; min-height: 64px; border-bottom: 1px solid var(--line); }
  .brand { display: flex; align-items: center; gap: 8px; font-size: 16px; font-weight: 650; letter-spacing: -.035em; white-space: nowrap; }
  .brand svg { width: 22px; height: 22px; color: var(--ink); }
  .version { font-size: 12px; font-weight: 450; letter-spacing: 0; color: var(--muted); }
  .status { display: flex; align-items: center; gap: 10px; font-size: 13px; color: var(--muted); }
  .muted, .count { color: var(--muted); }
  .sub { color: var(--muted); font-size: 12px; }
  button { font: inherit; font-size: 13px; font-weight: 500; min-height: 34px; padding: 0 11px; border-radius: 6px;
    border: 1px solid var(--edge); background: var(--bg); color: var(--text); cursor: pointer; touch-action: manipulation; }
  button:hover { background: var(--soft); }
  button.primary { color: var(--bg); background: var(--text); border-color: var(--text); }
  button.primary:hover { opacity: .88; }
  input { font: inherit; font-size: 16px; min-height: 40px; width: 100%; min-width: 0; padding: 0 10px;
    border: 1px solid var(--edge); border-radius: 6px; background: var(--bg); color: var(--text); }
  :focus-visible { outline: 2px solid var(--ink); outline-offset: 3px; }
  #msg { margin: 16px 0 0; padding: 10px 12px; border-radius: 6px; background: var(--soft); }
  #msg.err { color: var(--bad); }

  .signin { max-width: 420px; margin: 10vh auto 0; display: grid; gap: 12px; padding: 22px; border: 1px solid var(--line); border-radius: 10px; }
  .signin h1 { font-size: 20px; font-weight: 650; letter-spacing: -.03em; }
  .signin label { font-size: 13px; font-weight: 500; margin-bottom: -6px; }
  .signin .row { display: flex; gap: 8px; }
  .signin button { flex: none; white-space: nowrap; }

  summary { list-style: none; display: inline-flex; align-items: center; gap: 9px; cursor: pointer; font-size: 13px; font-weight: 500; }
  summary::-webkit-details-marker { display: none; }
  summary::after { content: ""; flex: none; width: 6px; height: 6px; border: solid currentColor; border-width: 0 1.5px 1.5px 0; transform: translateY(-2px) rotate(45deg); }
  details[open] > summary::after { transform: translateY(2px) rotate(225deg); }

  .intro { display: grid; gap: 6px; margin: 26px 0 18px; }
  .intro h1 { font-size: 25px; font-weight: 650; letter-spacing: -.04em; }
  .intro > p { max-width: 720px; }
  .how > summary { color: var(--ink); margin-top: 4px; }
  .how .body { display: grid; gap: 8px; max-width: 720px; margin-top: 10px; padding: 14px 16px; border-radius: 10px; background: var(--soft); }
  .alert { margin: 0 0 16px; padding: 10px 12px; border-radius: 6px; background: var(--soft); color: var(--warn); }

  .card { border: 1px solid var(--line); border-radius: 10px; margin-bottom: 16px; overflow: hidden; }
  .head { display: flex; align-items: baseline; flex-wrap: wrap; gap: 4px 8px; padding: 14px 18px; }
  .head h2, .other h2 { font-size: 16px; font-weight: 620; letter-spacing: -.02em; }
  .tag { margin-left: auto; font-size: 12px; color: var(--muted); border: 1px solid var(--edge); border-radius: 999px; padding: 0 8px; }
  .columns { display: grid; grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.3fr); gap: 20px; align-items: start; padding: 13px 18px; }
  .columns > * { min-width: 0; }
  .labels { padding-block: 8px; border-top: 1px solid var(--line); background: var(--soft); color: var(--muted); font-size: 12px; font-weight: 500; }
  .acct, .line, .choice { border-top: 1px solid var(--line); }
  .acct.next { background: var(--tint); box-shadow: inset 3px 0 0 var(--ink); }
  .who { display: flex; align-items: baseline; flex-wrap: wrap; gap: 4px 8px; }
  .rank { color: var(--muted); font-size: 12px; min-width: 12px; }
  .name { font-weight: 500; }
  .next .name { font-weight: 620; }
  .badge { font-size: 11px; font-weight: 600; line-height: 17px; color: var(--ink); border: 1px solid currentColor; border-radius: 999px; padding: 0 7px; white-space: nowrap; }
  .win b { font-weight: 550; }
  .nums { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; }
  .nums .sub { white-space: nowrap; }
  /* A usage bar. The tick marks how much of the window has passed. */
  .meter { position: relative; height: 8px; margin: 6px 0 5px; border-radius: 4px; background: var(--line); }
  .meter .fill { position: absolute; inset: 0 auto 0 0; border-radius: 4px; background: var(--ok); }
  .meter .fill.warn { background: var(--amber); } .meter .fill.full { background: var(--bad); }
  .meter .pace { position: absolute; top: -3px; bottom: -3px; width: 2px; margin-left: -1px; border-radius: 1px; background: var(--text); opacity: .55; }
  .key { display: inline-block; flex: none; width: 12px; height: 3px; border-radius: 2px; align-self: center; }
  .k0 { background: var(--c0); } .k1 { background: var(--c1); } .k2 { background: var(--c2); } .k3 { background: var(--c3); } .k4 { background: var(--c4); } .k5 { background: var(--c5); }
  .chart { padding: 2px 18px 14px; }
  .chart-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 10px; }
  .seg { display: flex; border-radius: 7px; background: var(--soft); padding: 2px; }
  .seg button { min-height: 26px; padding: 0 9px; font-size: 12px; color: var(--muted); background: transparent; border-color: transparent; }
  .seg button[aria-pressed=true] { background: var(--bg); border-color: var(--line); color: var(--text); box-shadow: 0 1px 2px #0000000a; }
  .plot { position: relative; height: 96px; margin-left: 38px; }
  .plot svg { position: relative; display: block; width: 100%; height: 100%; overflow: visible; }
  .plot polyline { fill: none; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; vector-effect: non-scaling-stroke; }
  .plot .limit { stroke: var(--bad); stroke-width: 1; stroke-dasharray: 4 4; opacity: .6; vector-effect: non-scaling-stroke; }
  .s0 { stroke: var(--c0); } .s1 { stroke: var(--c1); } .s2 { stroke: var(--c2); } .s3 { stroke: var(--c3); } .s4 { stroke: var(--c4); } .s5 { stroke: var(--c5); }
  .tick { position: absolute; width: 100%; border-top: 1px dashed var(--line); font-size: 11px; color: var(--muted); }
  .tick span { position: absolute; right: calc(100% + 8px); transform: translateY(-55%); white-space: nowrap; }
  .axis { position: relative; height: 16px; margin: 6px 0 0 38px; font-size: 11px; color: var(--muted); }
  .axis span { position: absolute; transform: translateX(-50%); white-space: nowrap; }
  .axis span:first-child { transform: none; } .axis span:last-child { transform: translateX(-100%); }
  .chart > p.sub { margin-top: 6px; }
  .wide { grid-column: span 2; }
  .dot { display: inline-block; width: 7px; height: 7px; border-radius: 50%; margin-right: 7px; vertical-align: 1px; background: var(--muted); }
  .dot.ready { background: var(--ok); } .dot.held { background: var(--warn); }
  .mobile { display: none; }
  .empty { padding: 0 18px 14px; }
  .note { padding: 10px 18px; border-top: 1px solid var(--line); }
  .more { border-top: 1px solid var(--line); }
  .more > summary { padding: 10px 18px; color: var(--muted); width: 100%; }
  .more > summary:hover { color: var(--text); }
  .line { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; padding: 9px 18px; }
  .line .prov { color: var(--muted); margin-right: 8px; }
  .other > summary { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; width: 100%; padding: 14px 18px; font-size: 14px; font-weight: 400; }
  .other > summary > div { display: grid; gap: 2px; }
  .other h2 { display: inline; }
  .other > summary::after { margin-top: 8px; color: var(--muted); }
  .choices .columns { grid-template-columns: 84px minmax(0, .8fr) minmax(0, 1.3fr) minmax(0, 2.2fr); }
  /* Tier chips name the tier an account sits in on the Routing page. */
  .tier { font-size: 11px; font-weight: 550; line-height: 17px; color: var(--muted); border: 1px solid var(--edge); border-radius: 999px; padding: 0 7px; white-space: nowrap; }
  .tier.ahead { color: var(--warn); border-color: currentColor; }
  .line .tier { margin-left: 8px; }
  .pill { margin-left: auto; font-size: 12px; font-weight: 550; line-height: 20px; border-radius: 999px; padding: 0 9px; background: var(--soft); white-space: nowrap; }
  .pill.on { color: var(--ok); } .pill.off { color: var(--bad); }
  .routing .body { display: grid; gap: 8px; padding: 0 18px 14px; }
  .routing .off { color: var(--bad); }
  .split { display: flex; height: 10px; border-radius: 5px; overflow: hidden; background: var(--line); }
  .split i { display: block; height: 100%; }
  .mine { background: var(--ink); } .tiers { background: var(--muted); opacity: .45; }
  .legend { display: flex; flex-wrap: wrap; gap: 4px 16px; font-size: 13px; }
  .legend .sw { display: inline-block; width: 10px; height: 10px; border-radius: 3px; margin-right: 6px; vertical-align: -1px; }
  .legend .sub { margin-left: auto; }

  @media (max-width: 880px) {
    .columns, .choices .columns { gap: 12px; padding-inline: 12px; }
    .head, .empty, .note, .line, .more > summary, .other > summary, .chart, .routing .body { padding-inline: 12px; }
  }
  @media (max-width: 740px) {
    .provider .labels { display: none; }
    .provider .columns { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 16px; }
    .who, .state, .wide { grid-column: 1 / -1; }
    .mobile { display: block; font-size: 12px; color: var(--muted); }
  }
  @media (max-width: 600px) {
    .choices .labels { display: none; }
    .choices .columns { grid-template-columns: auto minmax(0, 1fr); gap: 2px 12px; }
    .choices .columns > :nth-child(n+3) { grid-column: 1 / -1; }
  }
  @media (max-width: 365px) {
    .wrap { padding-inline: 10px; }
  }
</style>
</head>
<body>
<div class="wrap">
<header class="top">
<div class="brand"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12a8.5 8.5 0 1 0 2.5-6M3.5 3.5V8H8"/><path d="M12 7.5V12l3 2"/></svg>Resets Next <span class="version">v{{version}}</span></div>
<div class="status"><span id="updated"></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h1>See the account order</h1>
<p class="muted">Enter the management key to see which account gets the next session, and why.</p>
<label for="key">Management key</label>
<div class="row"><input id="key" type="password" autocomplete="current-password"><button class="primary" type="submit">Sign in</button></div>
</form>
<p id="msg" role="status"></p>
<main id="out"></main>
</div>
<script>
"use strict";
const $ = s => document.querySelector(s);
let key = "";
try { key = sessionStorage.getItem("resetfirst-key") || ""; } catch (e) {}
let last = null;
// Which disclosures are open, by name, so a refresh doesn't close them.
const opened = {};

// Match the Management Center's theme ("auto", "dark" or "white"/"light" in
// cli-proxy-theme), and follow it when it changes in the panel.
function applyTheme() {
  try {
    const root = document.documentElement;
    if (!root) return;
    let t = "auto";
    try { t = JSON.parse(localStorage.getItem("cli-proxy-theme") || "{}").state.theme || "auto"; } catch (e) {}
    const osDark = typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;
    root.setAttribute("data-theme", t === "dark" || (t === "auto" && osDark) ? "dark" : "light");
  } catch (e) {}
}
applyTheme();

// The web Management Center shows plugin pages in a frame and floats its own
// buttons over the frame's top corners, so a framed page leaves room for them.
try { if (window.self !== window.top) document.documentElement.setAttribute("data-embedded", ""); } catch (e) {}
try {
  window.addEventListener("storage", e => { if (e.key === "cli-proxy-theme") applyTheme(); });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", applyTheme);
} catch (e) {}

// The management key may be in this origin's localStorage under
// cli-proxy-auth: plain JSON from the EasyCLIProxyAPI app, or XORed and
// base64 encoded by the web Management Center when "Remember password" is on.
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

function el(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k === "class") e.className = v;
    else if (k === "open") e.open = true;
    else e.setAttribute(k, v);
  }
  for (const k of kids) if (k !== "" && k !== null && k !== undefined) e.append(k);
  return e;
}

// disclose builds a details element that remembers whether it is open.
function disclose(name, cls, summary, openByDefault, ...body) {
  const d = el("details", { class: cls, open: name in opened ? opened[name] : openByDefault }, el("summary", {}, ...[].concat(summary)), ...body);
  d.addEventListener("toggle", () => { opened[name] = d.open; });
  return d;
}

function ago(iso, now) {
  const s = Math.max(0, Math.round((now - new Date(iso)) / 1000));
  if (s < 90) return s + " s ago";
  if (s < 5400) return Math.round(s / 60) + " min ago";
  return Math.round(s / 3600) + " h ago";
}

function until(iso, now) {
  let m = Math.max(0, Math.round((new Date(iso) - now) / 60000));
  const d = Math.floor(m / 1440); m -= d * 1440;
  const h = Math.floor(m / 60); m -= h * 60;
  if (d) return d + "d " + h + "h";
  if (h) return h + "h " + m + "m";
  return m + "m";
}

function clock(iso) {
  return new Date(iso).toLocaleString(undefined, { weekday: "short", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
}

const brands = { claude: "Claude", codex: "Codex", antigravity: "Antigravity", gemini: "Gemini", qwen: "Qwen", iflow: "iFlow", kimi: "Kimi", minimax: "MiniMax", xai: "xAI", vertex: "Vertex" };
const providerName = p => brands[p] || p;
const count = (n, one, many) => n + " " + (n === 1 ? one : many);
const hours = h => count(h, "hour", "hours");
const listed = a => a.length < 2 ? a.join("") : a.slice(0, -1).join(", ") + " and " + a[a.length - 1];

// Bar colors: amber from 90% of an account's limit, red at the limit, where
// the account takes no new sessions.
function level(w, gate) {
  if (w.blocked || w.used_percent >= gate) return "full";
  return w.used_percent >= gate * 0.9 ? "warn" : "";
}

// pace says how much of a running window has passed, the average rate of use
// since it started, and where that rate leads before the window resets.
function pace(w, gate, now, week) {
  if (!w.running || !w.starts_at) return null;
  const start = new Date(w.starts_at), end = new Date(w.resets_at);
  const gone = now - start;
  if (end <= start || gone <= 0) return null;
  const frac = Math.min(1, gone / (end - start));
  const unit = week ? 864e5 : 36e5;
  // Under an hour into a week, or 5 minutes into 5 hours, is too soon for a rate.
  if (w.blocked || gone < unit / (week ? 24 : 12)) return { frac };
  const rate = w.used_percent / (gone / unit);
  let text = (rate >= 10 ? Math.round(rate) : Math.round(rate * 10) / 10) + (week ? "%/day" : "%/h");
  if (rate > 0 && w.used_percent < gate) {
    const hits = now.getTime() + (gate - w.used_percent) / rate * unit;
    text += hits < end.getTime() ? ", reaches " + gate + "% in " + until(hits, now) : ", on pace for " + Math.round(w.used_percent / frac) + "%";
  }
  return { frac, text };
}

function usage(w, gate, label, now, week) {
  const head = el("div", { class: "mobile" }, label);
  if (!w) return el("div", { class: "win" }, head, el("div", { class: "sub" }, "Unknown"));
  if (!w.running && !w.used_percent && !w.blocked) {
    return el("div", { class: "win" }, head, el("div", {}, "Not started"), el("div", { class: "sub" }, "Starts on the next request"));
  }
  const p = pace(w, gate, now, week);
  const width = Math.min(100, Math.max(0, w.used_percent));
  return el("div", { class: "win" }, head,
    el("div", { class: "nums" },
      el("b", {}, w.blocked && w.used_percent < gate ? "Refused by the provider" : w.used_percent + "% used"),
      el("span", { class: "sub", title: w.running ? "Resets " + clock(w.resets_at) : undefined }, w.running ? until(w.resets_at, now) + " left" : "Reset time unknown")),
    el("div", { class: "meter", title: p ? Math.round(p.frac * 100) + "% of this window has passed" : undefined },
      el("i", { class: ("fill " + level(w, gate)).trim(), style: "width:" + width + "%" }),
      p ? el("i", { class: "pace", style: "left:" + (p.frac * 100).toFixed(1) + "%" }) : ""),
    p && p.text ? el("div", { class: "sub" }, p.text) : "");
}

// tierChip names the Routing page tier an account sits in. The tiers pick
// the account whenever Resets Next doesn't.
function tierChip(tier, priority) {
  if (!tier) return "";
  return el("span", { class: "tier", title: priority === undefined ? "Tier " + tier + " on the Routing page" : "Priority " + priority + " on the Routing page" }, "Tier " + tier);
}

// aheadChip marks an account that new sessions get before an account in a
// better tier, which the tiers alone would try first.
function aheadChip(x) {
  if (!x.ahead_of_tier) return "";
  return el("span", { class: "tier ahead", title: "The tiers alone would give new sessions to a tier " + x.ahead_of_tier + " account first" }, "Ahead of tier " + x.ahead_of_tier);
}

// chart draws each account's use over the last day, one line per account,
// so the account taking new sessions is the one whose line climbs.
let chartWindow = "week";
const SVG = "http://www.w3.org/2000/svg";
function svg(tag, attrs) {
  const e = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs || {})) e.setAttribute(k, v);
  return e;
}
const hhmm = t => new Date(t).toTimeString().slice(0, 5);

function chart(p, d, now, colors) {
  const week = chartWindow === "week";
  const gate = week ? d.rules.gate_7d : d.rules.gate_5h;
  const day = now.getTime() - 864e5;
  const series = p.places.map(x => ({ id: x.id, points: (x.history || []).filter(h => h[0] * 1000 >= day && h[week ? 1 : 2] != null).map(h => [h[0], h[week ? 1 : 2]]), all: x.history || [] }));
  const values = series.flatMap(s => s.points.map(q => q[1]));
  // Until a day of history builds up, the chart spans what there is, at least an hour.
  const first = Math.min(...series.flatMap(s => s.points.map(q => q[0] * 1000)));
  const from = Math.max(day, Math.min(first, now.getTime() - 36e5));
  const span = now.getTime() - from;
  // Zoom the axis to the data in steps of 10%, so a slow weekly climb shows.
  let lo = Math.max(0, Math.floor((Math.min(...values) - 5) / 10) * 10);
  let hi = Math.min(100, Math.ceil((Math.max(...values) + 5) / 10) * 10);
  if (hi - lo < 20) { hi = Math.min(100, lo + 20); lo = Math.max(0, hi - 20); }
  if ((hi - lo) % 20) { if (hi < 100) hi += 10; else lo -= 10; }
  const X = t => Math.max(0, (t * 1000 - from) / span * 1000).toFixed(1);
  const Y = v => (100 - (Math.min(hi, Math.max(lo, v)) - lo) / (hi - lo) * 100).toFixed(1);
  const plot = svg("svg", { viewBox: "0 0 1000 100", preserveAspectRatio: "none", "aria-hidden": "true" });
  if (gate >= lo && gate <= hi) plot.append(svg("line", { class: "limit", x1: "0", x2: "1000", y1: Y(gate), y2: Y(gate) }));
  for (const s of series) {
    let seg = [], prev = 0;
    const flush = () => {
      if (seg.length === 1) seg.push([(+seg[0][0] + 6).toFixed(1), seg[0][1]]);
      if (seg.length) plot.append(svg("polyline", { class: "s" + colors[s.id], points: seg.map(q => q.join(",")).join(" ") }));
      seg = [];
    };
    for (const h of s.all) {
      if (h[0] * 1000 < from) continue;
      const v = h[week ? 1 : 2];
      // A gap of over 30 minutes means the plugin wasn't reading quota.
      if (v == null || (prev && h[0] - prev > 1800)) flush();
      if (v != null) seg.push([X(h[0]), Y(v)]);
      prev = h[0];
    }
    flush();
  }
  const pick = (value, text) => {
    const b = el("button", { type: "button", "aria-pressed": String(chartWindow === value) }, text);
    b.addEventListener("click", () => { chartWindow = value; if (last) render(last); });
    return b;
  };
const box = el("div", { class: "chart" },
    el("div", { class: "chart-head" }, el("span", { class: "sub" }, from > day ? "Use since " + hhmm(first) : "Use over the last 24 hours"), el("div", { class: "seg" }, pick("week", "Weekly"), pick("short", "5-hour"))));
  if (values.length < 2) {
    box.append(el("p", { class: "sub" }, "The chart fills in as the plugin reads quota."));
    return box;
  }
  box.append(
    el("div", { class: "plot" }, ...[hi, (hi + lo) / 2, lo].map(v => el("div", { class: "tick", style: "top:" + Y(v) + "%" }, el("span", {}, v + "%"))), plot),
    el("div", { class: "axis" }, ...[0, 1, 2, 3, 4].map(i => el("span", { style: "left:" + i * 25 + "%" }, i === 4 ? "Now" : hhmm(from + i * span / 4)))));
  if (from > day) box.append(el("p", { class: "sub" }, "The plugin keeps this history in memory, so a restart clears it."));
  return box;
}

function stateCell(x, first) {
  let dot = "none", text = "Waiting for quota", note = "";
  if (x.group === "ready") {
    dot = "ready"; text = "Ready";
    // "Ordered by weekly reset" would repeat on every row, so only the first says it.
    if (x.week && !x.week.running) note = x.reason;
    else if (x.tie_group) note = "Weekly resets tie, so the 5-hour reset decides";
    else if (first) note = "Soonest weekly reset";
  } else if (x.group === "held back") {
    dot = "held"; text = "Held back"; note = x.reason;
  }
  return el("div", { class: "state" }, el("div", {}, el("span", { class: "dot " + dot }), text), note ? el("div", { class: "sub" }, note) : "");
}

function accountRow(x, i, p, firstReady, r, now, colors) {
  const next = x.id === p.next;
  const who = el("div", { class: "who" },
    p.places.length > 1 ? el("span", { class: "rank" }, String(i + 1)) : "",
    x.history ? el("i", { class: "key k" + colors[x.id], title: "Line color in the chart" }) : "",
    el("span", { class: "name", title: x.id }, x.label),
    next ? el("span", { class: "badge" }, "Next") : "",
    tierChip(x.tier, x.priority), aheadChip(x));
  const windows = x.group === "no data"
    ? [el("div", { class: "wide sub" }, "No quota data yet")]
    : [usage(x.week, r.gate_7d, "Weekly", now, true), usage(x.five_hour, r.gate_5h, "5-hour", now, false)];
  return el("div", { class: "columns acct" + (next ? " next" : "") }, who, ...windows, stateCell(x, i === firstReady));
}

function line(x, right, provider) {
  return el("div", { class: "line" }, el("span", { title: x.id }, provider ? el("span", { class: "prov" }, provider) : "", x.label, tierChip(x.tier, x.priority)), el("span", { class: "sub" }, right));
}

function providerCard(p, d, now) {
  const off = p.not_offered || [];
  const head = el("div", { class: "head" }, el("h2", {}, providerName(p.provider)), el("span", { class: "count" }, count(p.places.length + off.length, "account", "accounts")));
  const card = el("section", { class: "card provider" }, head);
  const measured = p.places.some(x => x.group !== "no data");
  if (!p.places.length) {
    card.append(el("p", { class: "empty muted" }, "No account can take new sessions."));
  } else if (!measured) {
    if (!d.stale) head.append(el("span", { class: "tag" }, "Tiers pick"));
    card.append(el("p", { class: "empty muted" }, "No quota data yet. It shows up after an account answers a request through the proxy. Until then the tiers on the Routing page pick the account."),
      disclose("accounts " + p.provider, "more", "Show " + count(p.places.length, "account", "accounts"), false, ...p.places.map(x => line(x, "Available"))));
  } else {
    // Colors follow account IDs, so an account keeps its color when the order changes.
    const colors = {};
    p.places.map(x => x.id).sort().forEach((id, i) => { colors[id] = i % 6; });
    card.append(chart(p, d, now, colors));
    card.append(el("div", { class: "columns labels" }, ...["Account", "Weekly", "5-hour", "Status"].map(h => el("div", {}, h))));
    const firstReady = p.places.findIndex(x => x.group === "ready");
    p.places.forEach((x, i) => card.append(accountRow(x, i, p, firstReady, d.rules, now, colors)));
    const next = p.places.find(x => x.id === p.next);
    if (next && next.group === "held back") card.append(el("p", { class: "note muted" }, "Every account is held back. The one that frees up first is next."));
  }
  if (off.length) {
    card.append(disclose("unavailable " + p.provider, "more", count(off.length, "unavailable account", "unavailable accounts"), !p.places.length, ...off.map(x => line(x, x.why))));
  }
  return card;
}

function otherCard(ps, openByDefault) {
  const names = ps.map(p => providerName(p.provider));
  const lines = [];
  for (const p of ps) {
    for (const x of p.places) lines.push(line(x, "Available", providerName(p.provider)));
    for (const x of p.not_offered || []) lines.push(line(x, x.why, providerName(p.provider)));
  }
  return disclose("other", "card other", el("div", {},
    el("div", {}, el("h2", {}, "Other providers"), " ", el("span", { class: "count" }, count(lines.length, "account", "accounts"))),
    el("p", { class: "muted" }, listed(names) + (names.length === 1 ? " doesn't" : " don't") + " send quota data, so the tiers on the Routing page pick their accounts.")),
  openByDefault, ...lines);
}

function intro(d) {
  const r = d.rules;
  const rules = [
    "Quota left on an account is lost when its week resets. So each new session goes to the account whose weekly quota resets soonest.",
    r.tie_hours > 0 ? "Weekly resets less than " + hours(r.tie_hours) + " apart count as a tie. The account whose 5-hour window resets first wins the tie." : "",
    "An account takes no new sessions once it has used " + r.gate_5h + "% of its 5-hour window or " + r.gate_7d + "% of its weekly window, or after the provider refuses its requests. It is back in line when that window resets.",
    "Accounts with no quota data yet come after the ready ones. If no account has quota data, the tiers on the Routing page pick.",
    "Resets Next can pick an account from any tier. Each account shows its tier from Access & Routing > Routing. \"Ahead of tier 1\" marks an account that new sessions get before a tier 1 account, which the tiers alone would try first.",
    "The tiers still pick for requests without a session, and while a session's account cools down for a moment. Sessions already running keep their account.",
    "The core offers only accounts that serve the requested model, so a session can skip accounts on this list.",
    "The tick on each bar marks how much of that window has passed. A bar filled past its tick is being used faster than an even pace. The rate under it is the average since the window started.",
  ].filter(Boolean).map(t => el("p", {}, t));
  rules.push(el("p", { class: "sub" }, "Quota is read from " + d.management_url + " every " + count(r.refresh_seconds, "second", "seconds") + "."));
  return el("section", { class: "intro" },
    el("h1", {}, d.stale ? "Last known account order" : "Account order"),
    el("p", { class: "muted" }, "New sessions go to the account whose weekly quota resets soonest, so quota gets used before it expires. Running sessions keep their account."),
    disclose("how", "how", "How it works", false, el("div", { class: "body" }, ...rules)));
}

function notices(d, now) {
  const err = d.error ? " Error: " + d.error : "";
  if (!d.fetched_at) return el("p", { class: "alert", role: "alert" }, "Waiting for the first quota read. Until it works, the tiers on the Routing page pick accounts for new sessions." + err);
  if (d.stale) return el("p", { class: "alert", role: "alert" }, "The last good quota read was " + ago(d.fetched_at, now) + ", which is too old. The tiers on the Routing page pick accounts for new sessions until a read works again." + err);
  if (d.error) return el("p", { class: "alert", role: "alert" }, "The last quota read failed, so this order uses the one before it." + err);
  return "";
}

// The Routing page's names for the core's strategies.
const strategies = { "round-robin": "Round robin", "weighted-round-robin": "Weighted round robin", "fill-first": "Fill first" };

// routingStrip says whether the core asks Resets Next at all, and splits
// recent new sessions by who picked their account: Resets Next or the tiers.
function routingStrip(d) {
  const r = d.routing || {};
  const head = el("div", { class: "head" }, el("h2", {}, "Routing"));
  const body = el("div", { class: "body" });
  const card = el("section", { class: "card routing" }, head, body);
  if (r.read) head.append(el("span", { class: "pill " + (r.session_affinity ? "on" : "off") }, r.session_affinity ? "Session affinity on" : "Session affinity off"));
  if (r.read && !r.session_affinity) {
    body.append(el("p", { class: "off" }, "Session affinity is off, so the core never asks Resets Next. Every request follows the tiers on Access & Routing > Routing. Turn on session affinity there to use this order."));
    return card;
  }
  const n = d.decisions.length, mine = d.decisions.filter(x => x.chosen).length;
  if (n) {
    const pct = k => (k / n * 100).toFixed(1) + "%";
    body.append(
      el("div", { class: "split", title: mine + " of " + n + " new sessions went where Resets Next said" },
        mine ? el("i", { class: "mine", style: "width:" + pct(mine) }) : "",
        n - mine ? el("i", { class: "tiers", style: "width:" + pct(n - mine) }) : ""),
      el("div", { class: "legend" },
        el("span", {}, el("i", { class: "sw mine" }), "Resets Next picked " + mine),
        el("span", {}, el("i", { class: "sw tiers" }), "Tiers picked " + (n - mine)),
        el("span", { class: "sub" }, n >= 40 ? "Last 40 new sessions" : count(n, "new session", "new sessions") + " since the plugin started")));
  } else {
    body.append(el("p", { class: "muted" }, "No new sessions since the plugin started."));
  }
  const how = strategies[r.strategy] ? " with the " + strategies[r.strategy] + " strategy" : "";
  body.append(el("p", { class: "sub" }, "Resets Next picks the account for each new session, from any tier. When it steps aside, and for requests without a session, the tiers on Access & Routing > Routing pick" + how + "."));
  if (r.error) body.append(el("p", { class: "sub" }, "Couldn't read the core's routing settings, so tier numbers may not match the Routing page. Error: " + r.error));
  return card;
}

function choices(d, now) {
  const head = el("div", { class: "head" }, el("h2", {}, "Recent choices"));
  const card = el("section", { class: "card choices" }, head);
  if (!d.decisions.length) {
    card.append(el("p", { class: "empty muted" }, "None yet. The core asks Resets Next only when a new session needs an account and more than one account could serve it."));
    return card;
  }
  head.append(el("span", { class: "count" }, String(d.decisions.length)));
  card.append(el("div", { class: "columns labels" }, ...["When", "Provider", "Account", "Why"].map(h => el("div", {}, h))));
  const rows = d.decisions.map(x => el("div", { class: "columns choice" },
    el("div", { class: "sub", title: clock(x.at) }, ago(x.at, now)),
    el("div", {}, x.providers.split(", ").filter(Boolean).map(providerName).join(", ")),
    x.chosen ? el("div", { class: "who" }, el("span", { class: "name", title: x.chosen }, x.label || x.chosen), tierChip(x.tier)) : el("div", { class: "muted" }, "Left to the tiers"),
    el("div", { class: "muted" }, x.reason)));
  card.append(...rows.slice(0, 5));
  if (rows.length > 5) card.append(disclose("choices", "more", "Show " + (rows.length - 5) + " more", false, ...rows.slice(5)));
  return card;
}

function render(d) {
  const now = new Date(d.now);
  $("#updated").textContent = d.fetched_at ? "Quota read " + ago(d.fetched_at, now) : "No quota read yet";
  const out = $("#out");
  out.replaceChildren(intro(d), notices(d, now), routingStrip(d));
  const ranked = d.providers.filter(p => p.quota_supported);
  const other = d.providers.filter(p => !p.quota_supported);
  for (const p of ranked) out.append(providerCard(p, d, now));
  if (other.length) out.append(otherCard(other, !ranked.length));
  if (d.fetched_at && !d.providers.length) out.append(el("p", { class: "alert" }, "No accounts found. Add a Claude or Codex account under Auth Files."));
  out.append(choices(d, now));
}

function message(text, err) {
  const m = $("#msg");
  m.textContent = text;
  m.className = err ? "err" : "";
  m.setAttribute("role", err ? "alert" : "status");
}

let busy = false;
async function refresh() {
  if (!key || busy) return;
  busy = true;
  if (!last) message("Loading the account order...");
  try {
    const r = await fetch("/v0/management/resetfirst/ranking", { cache: "no-store", headers: { Authorization: "Bearer " + key } });
    if (r.status === 401 || r.status === 403) {
      key = "";
      last = null;
      try { sessionStorage.removeItem("resetfirst-key"); } catch (e) {}
      $("#out").replaceChildren();
      $("#updated").textContent = "";
      $("#refresh").hidden = true;
      $("#signin").hidden = false;
      message("That management key was refused.", true);
      return;
    }
    if (!r.ok) throw new Error("HTTP " + r.status);
    const d = await r.json();
    last = d;
    $("#signin").hidden = true;
    $("#refresh").hidden = false;
    message("");
    render(d);
  } catch (e) {
    message(last ? "Couldn't refresh the account order: " + e.message + ". This is the last update." : "Couldn't load the account order: " + e.message + ".", true);
  } finally {
    busy = false;
  }
}

$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  $("#key").value = "";
  try { sessionStorage.setItem("resetfirst-key", key); } catch (e) {}
  refresh();
});
$("#refresh").addEventListener("click", refresh);

if (!key) key = appKey();
if (key) refresh(); else $("#signin").hidden = false;
setInterval(() => { if (!document.hidden) refresh(); }, 15000);
</script>
</body>
</html>
`
