package main

// statusPage shows each provider's accounts in the order new sessions get
// them. It is static: its script reads /v0/management/resetfirst/ranking with
// the management key, which it takes from the Management Center's storage
// when it can and asks for otherwise. It loads nothing from other sites.
const statusPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Reset First</title>
<style>
:root { color-scheme: light dark; --bg: #fff; --fg: #1c1e21; --muted: #6b7280; --line: #e5e7eb; --accent: #2563eb; --ready: #15803d; --held: #b45309; --none: #6b7280; }
@media (prefers-color-scheme: dark) { :root { --bg: #111318; --fg: #e5e7eb; --muted: #9ca3af; --line: #2a2f3a; --accent: #60a5fa; --ready: #4ade80; --held: #fbbf24; --none: #9ca3af; } }
:root.light { color-scheme: light; --bg: #fff; --fg: #1c1e21; --muted: #6b7280; --line: #e5e7eb; --accent: #2563eb; --ready: #15803d; --held: #b45309; --none: #6b7280; }
:root.dark { color-scheme: dark; --bg: #111318; --fg: #e5e7eb; --muted: #9ca3af; --line: #2a2f3a; --accent: #60a5fa; --ready: #4ade80; --held: #fbbf24; --none: #9ca3af; }
body { margin: 0; padding: 24px 24px 96px; background: var(--bg); color: var(--fg); font: 14px/1.5 system-ui, -apple-system, "Segoe UI", sans-serif; }
header { display: flex; align-items: center; gap: 10px; margin-bottom: 4px; }
header h1 { font-size: 20px; margin: 0; }
header .version { color: var(--muted); font-size: 12px; }
header svg { width: 26px; height: 26px; color: var(--accent); }
p.meta { color: var(--muted); margin: 4px 0; }
p.error { color: var(--held); }
h2 { font-size: 15px; margin: 28px 0 8px; text-transform: capitalize; }
table { border-collapse: collapse; width: 100%; max-width: 1100px; }
th, td { text-align: left; padding: 7px 10px; border-bottom: 1px solid var(--line); vertical-align: top; }
th { color: var(--muted); font-weight: 500; font-size: 12px; }
td.num { color: var(--muted); width: 24px; }
td.account { word-break: break-all; }
td.reason { color: var(--muted); }
.group { font-weight: 600; white-space: nowrap; }
.group.ready { color: var(--ready); }
.group.held { color: var(--held); }
.group.none { color: var(--none); }
.sub { color: var(--muted); font-size: 12px; }
ul.out { color: var(--muted); margin: 6px 0 0; padding-left: 18px; }
form { display: flex; gap: 8px; margin: 16px 0; max-width: 520px; }
input { flex: 1; padding: 7px 9px; border: 1px solid var(--line); border-radius: 6px; background: transparent; color: inherit; font: inherit; }
button { padding: 7px 12px; border: 1px solid var(--accent); border-radius: 6px; background: var(--accent); color: #fff; font: inherit; cursor: pointer; }
</style>
</head>
<body>
<header>
<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12a8.5 8.5 0 1 0 2.5-6M3.5 3.5V8H8"/><path d="M12 7.5V12l3 2"/></svg>
<h1>Reset First</h1><span class="version">{{version}}</span>
</header>
<p class="meta">New sessions go to the account at the top of each list. Sessions already running stay on their account.</p>
<form id="signin" hidden>
<input id="key" type="password" placeholder="Management key" autocomplete="current-password">
<button type="submit">Show ranking</button>
</form>
<p id="msg" class="meta"></p>
<div id="out"></div>
<script>
"use strict";
const $ = s => document.querySelector(s);
let key = "";
try { key = sessionStorage.getItem("resetfirst-key") || ""; } catch (e) {}

try {
  const t = JSON.parse(localStorage.getItem("cli-proxy-theme") || "{}").state.theme;
  if (t === "light" || t === "dark") document.documentElement.classList.add(t);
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
    if (k === "class") e.className = v; else e.setAttribute(k, v);
  }
  for (const k of kids) e.append(k);
  return e;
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

function windowCell(w, now) {
  if (!w) return el("td", { class: "sub" }, "no data");
  if (!w.running) return el("td", {}, el("div", {}, "not running"), el("div", { class: "sub" }, "opens on the next request"));
  return el("td", { title: clock(w.resets_at) }, el("div", {}, w.used_percent + "% used"), el("div", { class: "sub" }, "resets in " + until(w.resets_at, now)));
}

const groupClass = { "ready": "ready", "held back": "held", "no data": "none" };

function render(d) {
  const now = new Date(d.now);
  const out = $("#out");
  out.replaceChildren();
  const r = d.rules;
  let line = d.fetched_at ? "Quota read " + ago(d.fetched_at, now) + " from " + d.management_url + "." : "No quota read yet.";
  line += " Gates: 5-hour " + r.gate_5h + "%, weekly " + r.gate_7d + "%. Weekly resets within " + r.tie_hours + " hours tie.";
  out.append(el("p", { class: "meta" }, line));
  if (d.stale) out.append(el("p", { class: "meta error" }, "The last quota read is too old, so new sessions are left to the core until the next read works."));
  if (d.error) out.append(el("p", { class: "meta error" }, "Last read failed: " + d.error));
  for (const p of d.providers) {
    out.append(el("h2", {}, p.provider));
    const tb = el("tbody");
    p.places.forEach((x, i) => {
      tb.append(el("tr", {},
        el("td", { class: "num" }, String(i + 1)),
        el("td", { class: "account", title: x.id }, x.label),
        el("td", {}, el("span", { class: "group " + (groupClass[x.group] || "") }, x.group), x.tie_group ? el("div", { class: "sub" }, "tie group " + x.tie_group) : ""),
        windowCell(x.week, now),
        windowCell(x.five_hour, now),
        el("td", { class: "reason" }, x.reason)));
    });
    if (!p.places.length) tb.append(el("tr", {}, el("td", { colspan: "6", class: "sub" }, "No account takes new sessions.")));
    out.append(el("table", {}, el("thead", {}, el("tr", {}, ...["", "Account", "State", "Weekly", "5-hour", "Why"].map(h => el("th", {}, h)))), tb));
    if (p.not_offered && p.not_offered.length) {
      out.append(el("ul", { class: "out" }, ...p.not_offered.map(x => el("li", { title: x.id }, x.label + ": " + x.why.toLowerCase()))));
    }
  }
  out.append(el("h2", {}, "Recent choices"));
  if (!d.decisions.length) {
    out.append(el("p", { class: "meta" }, "None yet. The core asks only when a session needs an account and more than one could serve it."));
    return;
  }
  const tb = el("tbody");
  for (const x of d.decisions) {
    tb.append(el("tr", {},
      el("td", { class: "sub", title: clock(x.at) }, ago(x.at, now)),
      el("td", {}, x.providers),
      el("td", { class: "account", title: x.chosen || "" }, x.label || "left to the core"),
      el("td", { class: "reason" }, x.reason)));
  }
  out.append(el("table", {}, el("thead", {}, el("tr", {}, ...["When", "Provider", "Account", "Why"].map(h => el("th", {}, h)))), tb));
}

let busy = false;
async function refresh() {
  if (!key || busy) return;
  busy = true;
  try {
    const r = await fetch("/v0/management/resetfirst/ranking", { cache: "no-store", headers: { Authorization: "Bearer " + key } });
    if (r.status === 401 || r.status === 403) {
      key = "";
      try { sessionStorage.removeItem("resetfirst-key"); } catch (e) {}
      $("#signin").hidden = false;
      $("#msg").textContent = "The management key was refused.";
      return;
    }
    if (!r.ok) { $("#msg").textContent = "The ranking request failed with HTTP " + r.status + "."; return; }
    $("#signin").hidden = true;
    $("#msg").textContent = "";
    render(await r.json());
  } catch (e) {
    $("#msg").textContent = "The ranking request failed: " + e.message;
  } finally {
    busy = false;
  }
}

$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  try { sessionStorage.setItem("resetfirst-key", key); } catch (e) {}
  refresh();
});

if (!key) key = appKey();
if (key) refresh(); else $("#signin").hidden = false;
setInterval(() => { if (!document.hidden) refresh(); }, 15000);
</script>
</body>
</html>
`
