package main

const statusPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Head Start</title>
<style>
:root{color-scheme:light;--bg:#f3f5f9;--wash:#dff1e9;--panel:#fff;--ink:#0f1b2d;--muted:#53657b;--line:#e2e8f0;--track:#e8edf4;--axis:#c9d3df;--sh:0 1px 2px rgba(15,27,45,.05),0 14px 34px -18px rgba(15,27,45,.2);--accent:#0d6b4b;--accent2:#219576;--soft:#e4f6ed;--warn:#8c440c;--notice:#fff3dc;--g:#0aac23;--g-ink:#0b6b1d;--a-ink:#7a4800;--n-ink:#53657b;--g-bg:#e3f5e6;--a-bg:#fff1d1;--n-bg:#eef1f5;--c1:#257de0;--c2:#b10b69;--c3:#4f42c9;--c4:#219576;--c5:#a14206;--c6:#a09600;--c7:#2e6386;--c8:#8791af;--tip:rgba(15,27,45,.93);--tip-ink:#fff;--tip-muted:#b8c4d4;--on-accent:#fff}
:root[data-theme=dark]{color-scheme:dark;--bg:#0b1018;--wash:#122e26;--panel:#131a26;--ink:#f1f5fa;--muted:#a3b3c8;--line:#253043;--track:#293448;--axis:#3a475c;--sh:inset 0 1px 0 rgba(255,255,255,.045),0 18px 40px -22px rgba(0,0,0,.8);--accent:#7fe0b8;--accent2:#33a182;--soft:#173c35;--warn:#ffca88;--notice:#402f21;--g-ink:#7fe0a0;--a-ink:#ffd27a;--n-ink:#aebdd0;--g-bg:#173a26;--a-bg:#3d2f10;--n-bg:#263142;--c1:#338ced;--c2:#fc65b6;--c3:#a4a1ee;--c4:#33a182;--c5:#fe6a00;--c6:#b8e45c;--c7:#6edbfc;--c8:#6c7587;--tip:rgba(238,243,249,.95);--tip-ink:#101620;--tip-muted:#4c5d72;--on-accent:#0b1018}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:radial-gradient(1100px 420px at 50% -140px,var(--wash),transparent) no-repeat var(--bg);-webkit-font-smoothing:antialiased;color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.wrap{max-width:1560px;margin:auto;padding:24px 32px 48px}
[data-embedded] .wrap{padding-top:80px}
[hidden]{display:none!important}
header,.row,.brand,.keys,.head,.time{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
header,.head{justify-content:space-between}header{border-bottom:1px solid var(--line);padding-bottom:16px;margin-bottom:20px}
h1,h2,p{margin:0}h2{font-size:21px;font-weight:700;letter-spacing:-.35px}.signin h2{font-size:27px;letter-spacing:-.85px}
.brand{font-weight:700;font-size:17px;gap:9px;letter-spacing:-.2px}.brand svg{color:var(--on-accent);background:linear-gradient(140deg,var(--accent),var(--accent2));width:29px;height:29px;padding:5px;border-radius:9px}
.version,#updated,#next,.sub,.keys{font-size:13px;font-weight:400;letter-spacing:0;color:var(--muted)}
#next{display:inline-flex;align-items:center;gap:6px;white-space:nowrap}#next svg{width:14px;height:14px;transform:rotate(-90deg)}#next circle{fill:none;stroke:var(--line);stroke-width:2.5}#next #ring{stroke:var(--accent)}
button,input{font:inherit;border:1px solid var(--line);border-radius:10px;background:var(--panel);color:var(--ink);padding:7px 14px;transition:border-color .15s,background .15s,color .15s}
button{cursor:pointer;font-weight:600}button:hover{color:var(--accent);border-color:var(--accent)}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.panel,.signin{border-radius:18px;background:var(--panel);border:1px solid var(--line);box-shadow:var(--sh);padding:22px 24px}.panel+.panel{margin-top:18px}
.signin{max-width:470px;margin:48px auto}.signin p{margin:6px 0 20px}.signin .row{margin-top:6px}.signin input{flex:1}.primary,.primary:hover{background:var(--ink);color:var(--panel)}
#msg:not(:empty){padding:11px 15px;margin:12px 0;border-radius:12px;color:var(--warn);background:var(--notice)}
.time{gap:6px 16px;margin-bottom:14px}.time b{font-size:15px;font-weight:600;letter-spacing:-.1px}
.seg{display:flex;flex:none;gap:2px;padding:3px;border:1px solid var(--line);border-radius:13px;background:var(--panel)}
.seg button{height:32px;padding:0 15px;border:0;border-radius:9px;background:none}.seg button:hover{background:var(--bg)}.seg [aria-pressed=true],.seg [aria-pressed=true]:hover{color:var(--accent);background:var(--soft)}
.titled{display:flex;align-items:center;gap:4px}.next b{color:var(--ink);font-weight:650}
.ic{width:13px;height:13px;flex:none;fill:none;stroke:currentColor;stroke-width:1.9;stroke-linecap:round;stroke-linejoin:round}
.eye{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;padding:0;border:0;border-radius:50%;background:none;color:var(--muted)}.eye:hover{background:var(--soft)}.eye .ic{width:16px;height:16px;stroke-width:1.7}
.r,.axis{display:grid;grid-template-columns:minmax(0,210px) minmax(0,1fr) minmax(0,250px);gap:8px 24px;align-items:center}
.r{padding:13px 0;border-top:1px solid var(--line)}.r:last-child{padding-bottom:2px}.axis+.r{border-top:0}
.axis{margin-top:16px;font-size:11px;font-weight:500;color:var(--muted)}.axis>div{position:relative;grid-column:2;height:20px}.axis span{position:absolute;top:0;transform:translateX(-50%);white-space:nowrap}
.axis .plate{z-index:1;padding:0 6px;border-radius:99px;background:var(--ink);color:var(--panel);font-size:10px;font-weight:700;line-height:17px}
.who b{display:grid;grid-template-columns:18px minmax(0,1fr);align-items:center;gap:8px;font-size:14px;font-weight:700}.who b span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.who b::before{content:"";height:3px;border-radius:2px;background:var(--k)}
.who .sub{padding-left:26px;font-size:12.5px;line-height:1.4}
.total .who b{display:block;font-size:17px;letter-spacing:-.2px}.total .who b::before{display:none}.total .who .sub{padding-left:0}
.track{position:relative;height:34px}.track::before{content:"";position:absolute;left:0;right:0;top:14px;height:6px;border-radius:99px;background:var(--track)}
.day{position:absolute;top:-6px;bottom:-6px;border-left:1px dotted var(--axis);opacity:.7}
.later{position:absolute;top:-14px;bottom:-14px;right:0;border-left:1px solid color-mix(in srgb,var(--ink) 32%,transparent);background:color-mix(in srgb,var(--track) 38%,transparent);pointer-events:none}
.win{position:absolute;top:9px;height:16px;padding:0;border:0;border-radius:5px;overflow:hidden;min-width:3px;background:var(--panel)}.win:hover{box-shadow:0 0 0 2px var(--panel),0 0 0 3px var(--k)}
.win i{position:absolute;top:0;bottom:0}.on{background:var(--k)}.early{background:repeating-linear-gradient(135deg,var(--k) 0 3px,transparent 3px 6px)}.win .rest{background:var(--panel);opacity:.66}
.pill{display:inline-flex;align-items:center;gap:5px;padding:3px 10px;border-radius:99px;font-size:12px;font-weight:650;color:var(--n-ink);background:var(--n-bg)}
.pill.g{color:var(--g-ink);background:var(--g-bg)}.pill.a{color:var(--a-ink);background:var(--a-bg)}.pill.s{color:var(--accent);background:var(--soft)}
.say .sub{margin-top:3px;font-size:12.5px;line-height:1.4}
.gain{font-size:14px;font-weight:700;color:var(--accent)}.gain.none{color:var(--muted)}.total .gain{font-size:17px;letter-spacing:-.2px}.total{--k:var(--n-ink);border-top:0}
.meter{display:flex;gap:2px;height:12px;border-radius:99px;overflow:hidden;background:var(--track)}
.keys{gap:6px 18px;margin-top:14px}.keys span{display:inline-flex;align-items:center;gap:7px}.keys i{width:20px;height:9px;border-radius:3px;--k:var(--n-ink)}
.idle{margin-top:12px;font-size:12.5px;color:var(--muted)}
#hint{position:fixed;z-index:60;left:0;top:0;width:max-content;max-width:min(320px,calc(100vw - 16px));padding:9px 12px;border-radius:12px;background:var(--tip);color:var(--tip-ink);font-size:12.5px;line-height:1.5;box-shadow:0 14px 34px -8px rgba(8,16,28,.45);pointer-events:none}#hint b,#hint span{display:block}#hint b{font-weight:650}#hint b+span,#hint span+span{color:var(--tip-muted)}
@media(max-width:900px){.r{grid-template-columns:1fr;gap:6px}.axis{grid-template-columns:1fr}.axis>div{grid-column:1}.later{top:-2px;bottom:-2px}.day{top:2px;bottom:2px}.who .sub{padding-left:0}}
@media(max-width:800px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:17px 16px}}
@media(max-width:600px){header,header .row{flex-wrap:nowrap}.version,#words,#updated{display:none}.brand{font-size:15px;flex:none}.seg{width:100%}.seg button{flex:1;height:40px}}
@media(forced-colors:active){.meter i,.keys i,.win i,.who b::before,.track::before,.axis .plate{forced-color-adjust:none}}
</style>
</head>
<body>
<div class="wrap">
<header>
<h1 class="brand"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 4v16M9.5 6.5 15 12l-5.5 5.5M15.5 6.5 21 12l-5.5 5.5"/></svg>Head Start <span class="version">v{{version}}</span></h1>
<div class="row"><span id="updated"></span><span id="next" role="timer" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words">Next refresh in </span><span id="left"></span></span></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h2>See which accounts got a head start</h2>
<p class="sub">Enter the management key to see when each account was last used and which 5-hour windows the plugin started.</p>
<label for="key">Management key</label>
<div class="row"><input id="key" type="password" autocomplete="current-password"><button class="primary" type="submit">Sign in</button></div>
</form>
<p id="msg" role="status"></p>
<main id="out"></main>
</div>
<div id="hint" role="tooltip" hidden></div>
<script>
"use strict";
const $ = s => document.querySelector(s);
const HOUR = 3600, DAY = 86400, KEY = "headstart-key", SPAN = "headstart-span";
// Every view goes up to 5 hours from now, when a window that starts now ends.
const SPANS = { day: ["Day", "Last 24 hours, next 5", 1], week: ["Week", "Last 7 days", 7], month: ["Month", "Last 30 days", 30] };
const EVERY = 30;
let key = "", span = "day", last = null, drift = 0, busy = false, readAt = 0;
try { key = sessionStorage.getItem(KEY) || ""; } catch (e) {}
try { const kept = localStorage.getItem(SPAN); if (Object.hasOwn(SPANS, kept)) span = kept; } catch (e) {}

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

// ---------- texts ----------

function el(tag, cls, ...kids) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  e.append(...kids.filter(k => k || k === 0));
  return e;
}
const div = (cls, ...kids) => el("div", cls, ...kids);
// The plugin's clock, so a wrong clock on the viewer's computer doesn't matter.
const serverNow = () => Date.now() / 1000 + drift;
const form = o => { const f = new Intl.DateTimeFormat(undefined, o); return t => f.format(t * 1000); };
const clock = form({ hour: "2-digit", minute: "2-digit" }), dayTime = form({ weekday: "short", hour: "2-digit", minute: "2-digit" });
const dateTime = form({ month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" }), dayName = form({ weekday: "short", day: "numeric" }), monthDay = form({ month: "short", day: "numeric" });
const sameDay = (a, b) => new Date(a * 1000).toDateString() === new Date(b * 1000).toDateString();
const when = (t, now) => sameDay(t, now) ? clock(t) : Math.abs(t - now) < 6 * DAY ? dayTime(t) : dateTime(t);
function duration(s) {
  const m = Math.max(0, Math.round(s / 60));
  if (m >= 1440) return Math.floor(m / 1440) + "d " + Math.floor(m % 1440 / 60) + "h";
  if (m >= 60) return Math.floor(m / 60) + "h " + m % 60 + "m";
  return m ? m + "m" : "under 1m";
}
const ago = (t, now) => now - t < 60 ? "just now" : duration(now - t) + " ago";
const count = (n, word) => n + " " + word + (n === 1 ? "" : "s");
const NAMES = { claude: "Claude", codex: "Codex" };
const STARTED = { use: "Started by use", message: "Started by a message", unknown: "Already running when Head Start first looked" };

const ICONS = {
  play: "M5 3.2v9.6L12.6 8z", bolt: "M8.8 1.8 3.6 9h3.6l-.8 5.2L11.9 7H8.2z", wait: "M8 4.6V8l2.2 1.4M8 1.9a6.1 6.1 0 1 0 0 12.2A6.1 6.1 0 0 0 8 1.9z",
  alert: "M8 5v3.6M8 11v.1M8 1.9a6.1 6.1 0 1 0 0 12.2A6.1 6.1 0 0 0 8 1.9z", eye: "M1.3 8s2.5-4.6 6.7-4.6S14.7 8 14.7 8s-2.5 4.6-6.7 4.6S1.3 8 1.3 8zM8 5.9a2.1 2.1 0 1 0 0 4.2 2.1 2.1 0 0 0 0-4.2z",
};
function icon(name) {
  const NS = "http://www.w3.org/2000/svg", e = document.createElementNS(NS, "svg"), p = document.createElementNS(NS, "path");
  e.setAttribute("viewBox", "0 0 16 16");
  e.setAttribute("class", "ic");
  e.setAttribute("aria-hidden", "true");
  p.setAttribute("d", ICONS[name]);
  e.append(p);
  return e;
}
// What happens on an account now: a color, an icon, the point in a few words, and the rest.
function status(a, now) {
  const at = a.at ? when(a.at, now) : "soon", w = a.windows[a.windows.length - 1];
  switch (a.state) {
    case "running": return ["g", "play", w ? "Resets " + when(w.end, now) : "Window running",
      [w && duration(w.end - now) + " left", a.used != null && Math.round(a.used) + "% used", a.week_used >= 100 && "week used up"].filter(Boolean).join(", ")];
    case "busy": return a.running ? ["g", "bolt", "In use now", count(a.running, "request") + " running, so no message"] : ["s", "wait", "Holding back", "A request is waiting for an account"];
    case "waiting": return ["s", "wait", "Message at " + at, "Unless someone uses it first"];
    case "sent": return ["s", "wait", "Message sent", "Checking whether " + NAMES[a.provider] + " started a window"];
    case "due": return ["s", "wait", "About to message", "Checking with " + NAMES[a.provider] + " first"];
    case "week": return ["", "alert", "Week used up", "No message before " + at];
    case "retry": return ["a", "alert", "Next try " + at, (a.error || "The last try failed").replace(/\.$/, "") + "."];
    case "off": return ["", "alert", "Switched off", ""];
    case "no_limit": return ["", "alert", "No 5-hour limit", ""];
  }
  return ["", "wait", "Reading its quota", ""];
}

// ---------- tooltip ----------

// It shows on hover, on keyboard focus and on a tap. lines are its texts, and the first stands out.
let hinted = null;
function hint(e, ...lines) { e._hint = lines; e.setAttribute("data-hint", ""); return e; }
function openHint(e) {
  hinted = e;
  const box = $("#hint");
  box.replaceChildren(...e._hint.filter(Boolean).map((s, i) => el(i || e._hint.length < 2 ? "span" : "b", "", s)));
  box.hidden = false;
  const r = e.getBoundingClientRect(), above = r.top - box.offsetHeight - 7;
  box.style.left = Math.max(8, Math.min(document.documentElement.clientWidth - box.offsetWidth - 8, (r.left + r.right - box.offsetWidth) / 2)) + "px";
  box.style.top = (above >= 4 ? above : r.bottom + 7) + "px";
}
function closeHint() { hinted = null; $("#hint").hidden = true; }
const target = e => e.target && e.target.closest ? e.target.closest("[data-hint]") : null;
for (const type of ["pointerover", "focusin", "click"]) document.addEventListener(type, e => { const t = target(e); if (t) openHint(t); else if (hinted) closeHint(); });
document.addEventListener("focusout", closeHint);
document.addEventListener("keydown", e => { if (e.key === "Escape") closeHint(); });
window.addEventListener("scroll", closeHint, true);
function eye(topic, ...lines) {
  const b = el("button", "eye", icon("eye"));
  b.type = "button";
  b.dataset.fk = "eye:" + topic;
  b.setAttribute("aria-label", "About " + topic + ". " + lines.join(" "));
  return hint(b, ...lines);
}

// ---------- drawing ----------

const share = (n, of) => (of ? 100 * n / of : 0) + "%";
// How much sooner a window resets because of its message: without it, the first request would have started the window.
const gained = w => w.by === "message" && w.first_use ? w.first_use - w.sent_at : 0;

function block(w, from, to, now) {
  const a = Math.max(w.start, from), b = Math.min(w.end, to), size = b - a;
  const e = el("button", "win");
  e.type = "button";
  e.style.left = share(a - from, to - from);
  e.style.width = share(size, to - from);
  const part = (cls, s, t) => {
    s = Math.max(s, a); t = Math.min(t, b);
    if (t <= s) return;
    const i = el("i", cls);
    i.style.left = share(s - a, size);
    i.style.width = share(t - s, size);
    e.append(i);
  };
  // Striped is the head start: the time from the message to the first use.
  const used = w.by === "message" ? w.first_use || w.end : w.start;
  part("early", w.start, used);
  part("on", used, w.end);
  part("rest", now, w.end);
  const lines = [when(w.start, now) + " to " + when(w.end, now), STARTED[w.by] + (w.sent_at ? " at " + clock(w.sent_at) : "")];
  if (w.by === "message") lines.push(w.first_use ? "First used at " + when(w.first_use, now) + ", so it resets " + duration(gained(w)) + " sooner" : now < w.end ? "Not used yet" : "Never used");
  e.setAttribute("aria-label", lines.join(". "));
  return hint(e, ...lines);
}

// The times that get a label: every 6 hours, every day, or every fifth day.
function marks(from, to) {
  const out = [], d = new Date(from * 1000), hours = span === "day";
  d.setMinutes(0, 0, 0);
  if (hours) d.setHours(Math.floor(d.getHours() / 6) * 6 + 6); else d.setHours(24);
  for (; d.getTime() / 1000 < to; hours ? d.setHours(d.getHours() + 6) : d.setDate(d.getDate() + (span === "week" ? 1 : 5))) out.push(d.getTime() / 1000);
  return out;
}
function axis(from, to, now) {
  const box = div("");
  const put = (t, cls, text) => { const e = el("span", cls, text); e.style.left = share(t - from, to - from); box.append(e); };
  for (const t of marks(from, to)) {
    const x = (t - from) / (to - from);
    if (x > .03 && x < .97 && Math.abs(t - now) / (to - from) > .06) put(t, "", span === "day" && new Date(t * 1000).getHours() ? clock(t) : span === "month" ? monthDay(t) : dayName(t));
  }
  put(now, "plate", "Now");
  return div("axis", box);
}
function colored(e, a) { e.style.setProperty("--k", a.color ? "var(--c" + ((a.color - 1) % 8 + 1) + ")" : "var(--axis)"); return e; }
const who = (a, text) => div("who", el("b", "", el("span", "", a.label)), el("span", "sub", NAMES[a.provider] + ", " + text));
const messages = a => a.windows.filter(w => w.sent_at);

function row(a, from, to, now) {
  const track = div("track"), [cls, sign, point, rest] = status(a, now), sent = messages(a).pop();
  for (const t of marks(from, to)) { const e = el("i", "day"); e.style.left = share(t - from, to - from); track.append(e); }
  const later = el("i", "later");
  later.style.left = share(now - from, to - from);
  track.append(later);
  for (const w of a.windows) if (w.end > from && w.start < to) track.append(block(w, from, to, now));
  return colored(div("r", who(a, a.last_use ? "used " + ago(a.last_use, now) : "no use seen yet"), track,
    div("say", el("span", "pill " + cls, icon(sign), point), div("sub", rest, el("br"), sent ? "Last message " + when(sent.sent_at, now) : "No message sent yet"))), a);
}

// How many of some windows a message started, and how much sooner they reset.
function gains(name, wins) {
  const sent = wins.filter(w => w.by === "message"), used = sent.filter(w => w.first_use), sum = used.reduce((s, w) => s + gained(w), 0);
  const meter = div("meter");
  for (const [cls, n] of [["on", wins.length - sent.length], ["early", sent.length]]) if (n) { const i = el("i", cls); i.style.width = share(n, wins.length); meter.append(i); }
  return div("r", name, meter, div("say", el("span", "gain" + (sum ? "" : " none"), sum ? duration(sum) + " sooner" : "Nothing gained yet"),
    div("sub", sent.length + " of " + wins.length + " needed a message" + (sent.length ? ", " + used.length + " got used" : ""))));
}

function draw() {
  if (!last) return;
  const d = last, now = serverNow(), to = now + 5 * HOUR, from = now - SPANS[span][2] * DAY;
  const focus = document.activeElement && document.activeElement.dataset ? document.activeElement.dataset.fk : "";
  $("#msg").textContent = [d.error && "Head Start can't read the accounts. " + d.error + ".", !d.error && d.stale && "The account list is old.", d.history_error && "History can't be saved. " + d.history_error].filter(Boolean).join(" ");
  const seg = div("seg");
  for (const id in SPANS) {
    const b = el("button", "", SPANS[id][0]);
    b.type = "button";
    b.dataset.fk = "span:" + id;
    b.setAttribute("aria-pressed", String(span === id));
    b.addEventListener("click", () => { span = id; try { localStorage.setItem(SPAN, id); } catch (e) {} draw(); });
    seg.append(b);
  }
  const aside = a => a.state === "off" || a.state === "no_limit";
  const shown = d.accounts.filter(a => !aside(a)), resting = d.accounts.filter(aside);
  const next = shown.filter(a => ["running", "waiting", "week", "due"].includes(a.state) && a.at).sort((a, b) => a.at - b.at)[0];
  const inView = a => a.windows.filter(w => w.start > from && w.by !== "unknown"), started = d.accounts.filter(a => inView(a).length);
  const key = (cls, text) => el("span", "", el("i", cls), text);
  if (hinted) closeHint();
  $("#out").replaceChildren(div("time", seg, el("b", "", SPANS[span][1])),
    div("panel",
      div("head", div("titled", el("h2", "", "5-hour windows"), eye("the windows",
        "When a window ends, Head Start waits " + duration(d.wait_seconds) + ".",
        "Each real request starts that wait over. A request that is running or waiting holds the message back.",
        "Then it asks the provider whether a window is running, which uses no quota. It sends one small message only if none is, and checks that a window started.")),
        next && el("span", "sub next", "Next message ", el("b", "", next.at <= now ? "now" : when(next.at, now)), " at the earliest, to " + NAMES[next.provider] + " " + next.label.split("@")[0])),
      ...(shown.length ? [axis(from, to, now), ...shown.map(a => row(a, from, to, now)), div("keys", key("on", "In use"), key("early", "Head start, before the first use"))]
        : [el("p", "sub", d.accounts.length ? "No account here needs a message." : "The proxy has no Claude or Codex subscription account.")]),
      resting.length && div("idle", "Left alone: " + resting.map(a => NAMES[a.provider] + " " + a.label + ", " + (a.state === "off" ? "switched off" : "no 5-hour limit")).join("; ") + ".")),
    started.length ? div("panel",
      div("titled", el("h2", "", "Head starts"), eye("the head starts",
        "Without the message, the first real request would have started the window.",
        "So the window resets sooner by the time between the two. These are added up here.",
        "The bar compares windows that started by use with those that needed a message.")),
      (e => { e.className += " total"; return e; })(gains(div("who", el("b", "", "All accounts"), el("span", "sub", SPANS[span][1].split(",")[0])), started.flatMap(inView))),
      ...started.map(a => colored(gains(who(a, count(inView(a).length, "window")), inView(a)), a)),
      div("keys", key("on", "Started by use"), key("early", "Needed a message"))) : "");
  if (focus) for (const b of $("#out").querySelectorAll("button")) if (b.dataset.fk === focus) b.focus();
}

// ---------- loading ----------

function signOut(why) {
  key = ""; last = null;
  try { sessionStorage.removeItem(KEY); } catch (e) {}
  $("#signin").hidden = false;
  $("#refresh").hidden = $("#next").hidden = true;
  $("#out").replaceChildren();
  $("#updated").textContent = "";
  $("#msg").textContent = why || "";
}
// This reads what the plugin has in memory. It never makes it ask a provider.
async function load() {
  key = key || appKey();
  if (!key) return signOut();
  if (busy) return;
  busy = true;
  try {
    const opts = { headers: { Authorization: "Bearer " + key } };
    try { opts.signal = AbortSignal.timeout(20000); } catch (e) {}
    const r = await fetch("/v0/management/headstart/status", opts).catch(() => { throw new Error("The proxy didn't answer"); });
    if (r.status === 401 || r.status === 403) return signOut("The proxy refused the management key.");
    if (!r.ok) throw new Error("The proxy answered HTTP " + r.status);
    last = await r.json();
    drift = last.now - Date.now() / 1000;
    $("#signin").hidden = true;
    $("#refresh").hidden = $("#next").hidden = false;
    draw();
  } catch (e) {
    $("#msg").textContent = e.message + ". The page tries again by itself.";
  } finally { busy = false; readAt = Date.now(); countdown(); }
}
$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  $("#key").value = "";
  try { sessionStorage.setItem(KEY, key); } catch (e2) {}
  load();
});
$("#refresh").addEventListener("click", load);
function countdown() {
  if (document.hidden || !$("#signin").hidden) return;
  const passed = (Date.now() - readAt) / 1000, left = Math.max(0, Math.ceil(EVERY - passed));
  if (!left) load();
  $("#updated").textContent = last ? "Updated " + Math.max(0, Math.round(serverNow() - last.now)) + "s ago" : "No update yet";
  $("#left").textContent = "0:" + String(left).padStart(2, "0");
  $("#ring").setAttribute("stroke-dasharray", 100 * left / EVERY + " 100");
}
document.addEventListener("visibilitychange", countdown);
setInterval(countdown, 1000);
load();
</script>
</body>
</html>
`
