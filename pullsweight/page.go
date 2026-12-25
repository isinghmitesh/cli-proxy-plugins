package main

const usagePage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pulls Weight</title>
<style>
:root{color-scheme:light;--bg:#f4f6fa;--panel:#fff;--ink:#152439;--muted:#53657b;--line:#dbe2eb;--grid:#e7edf5;--accent:#b93d0c;--soft:#fff0e6;--warn:#8c440c;--notice:#fff3dc;--deny:#a1261d;--deny-bg:#fde4e3;
--s1:#257de0;--s2:#f47230;--s3:#00b894;--s4:#f2a600;--s5:#ee7fac;--s6:#008a17;--s7:#6a4ce2;--other:#a3adbb}
:root[data-theme=dark]{color-scheme:dark;--bg:#101620;--panel:#18202c;--ink:#f1f5fa;--muted:#aebdd0;--line:#354051;--grid:#2a3443;--accent:#fdba8c;--soft:#43281a;--warn:#ffca88;--deny:#ff9e9b;--deny-bg:#4a1d20;--notice:#402f21;
--s1:#338ced;--s2:#e76624;--s3:#00a888;--s4:#d28e05;--s5:#e24d8b;--s6:#0aac23;--s7:#9887ef;--other:#5d6878}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.wrap{max-width:1160px;margin:auto;padding:24px 32px 48px}
[data-embedded] .wrap{padding-top:80px}
header,.row,.brand,.legend{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
header{justify-content:space-between;border-bottom:1px solid var(--line);padding-bottom:16px;margin-bottom:20px}
.brand{font-weight:680;font-size:17px;gap:7px}.brand svg{color:var(--accent);width:23px;height:23px}
.version,#updated,.sub,.note,.legend{font-size:13px;font-weight:400;color:var(--muted)}
#next{display:inline-flex;align-items:center;gap:6px;font-size:13px;color:var(--muted);white-space:nowrap}#next[hidden]{display:none}
#next svg{width:14px;height:14px;transform:rotate(-90deg)}#next circle{fill:none;stroke:var(--line);stroke-width:2.5}#next #ring{stroke:var(--accent)}
h1,h2,h3,p{margin:0}h1{font-size:26px;letter-spacing:-.7px}h2{font-size:17px;letter-spacing:-.25px}h3{font-size:14px}
button,input,select{font:inherit;border:1px solid var(--line);border-radius:8px;background:var(--panel);color:var(--ink);padding:6px 12px}
button,summary{cursor:pointer;font-weight:600}button:hover,summary:hover{color:var(--accent)}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.signin{max-width:470px;margin:48px auto}.signin p{margin:6px 0 20px}.signin .row{margin-top:6px}.signin input{flex:1}.primary,.primary:hover{background:var(--ink);color:var(--panel)}
#msg.wait{padding:0;margin:48px 0;text-align:center;color:var(--muted);background:none}#msg button{margin:2px 0;padding:3px 10px}
main{transition:opacity .15s}main:not(:empty){min-height:100vh}main.old{opacity:.4;pointer-events:none;transition:opacity .2s .6s}
.time{position:sticky;top:8px;z-index:40;display:flex;align-items:center;flex-wrap:wrap;gap:6px 12px;margin:-10px -9px 8px;padding:7px 8px;border:1px solid transparent;border-radius:14px;transition:background .15s,box-shadow .15s}
.time[hidden],.shown [hidden],.time select[hidden]{display:none}.time.stuck{background:color-mix(in srgb,var(--panel) 90%,transparent);border-color:var(--line);box-shadow:0 8px 24px -12px rgba(8,16,28,.35);-webkit-backdrop-filter:blur(12px);backdrop-filter:blur(12px)}
/* The Management Center's floating buttons are 24 to 76px from the top, and on a phone 12 to
   60px, over its right 200px. The bar shares their line where the person, the longest name of a
   time and "Back to now" fit beside them, and goes under them where they don't. */
[data-embedded] .time{top:22px}@media(max-width:1120px){[data-embedded] .time{top:82px}}@media(max-width:640px){[data-embedded] .time{top:66px}}
.time .seg{flex:none}.time .seg button{display:inline-flex;align-items:center;justify-content:center;min-width:38px;height:34px;padding:0 14px}.time .seg button[aria-disabled=true]{color:var(--other);cursor:default}
.shown{display:flex;align-items:center;gap:8px;min-height:36px}.shown button{white-space:nowrap}.shown>span{position:relative;display:inline-flex}.shown .short{display:none}.shown [data-fk=tonow]{padding:4px 11px;color:var(--accent)}
.shown input{position:absolute;left:0;bottom:0;width:100%;height:100%;padding:0;border:0;opacity:0;pointer-events:none}
#name{display:inline-flex;align-items:center;gap:7px;padding:5px 8px;border-color:transparent;background:none;font-size:15px}#name .ic{color:var(--muted)}.time select{width:160px;text-overflow:ellipsis}
.turn{position:relative;display:inline-flex}.turn i{position:absolute;inset:0;border:2px solid var(--line);border-top-color:var(--accent);border-radius:50%;opacity:0}
.busy .turn .ic{opacity:0;transition:opacity 0s .3s}.busy .turn i{opacity:1;transition:opacity 0s .3s;animation:turn .8s linear infinite}@keyframes turn{to{transform:rotate(1turn)}}
@media(prefers-reduced-motion:reduce){.busy .turn i{animation:none}}
.missing{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px 16px}
#msg:not(:empty):not(.wait){padding:11px 15px;margin:12px 0;border-radius:9px;color:var(--warn);background:var(--notice)}
.panel,.signin{border-radius:14px;background:var(--panel);border:1px solid var(--line);padding:20px 22px}
main>*+*,.tables>*+*{margin-top:16px}
.seg{display:inline-flex;border:1px solid var(--line);border-radius:9px;overflow:hidden;background:var(--panel)}
.seg button{border:0;border-radius:0;padding:6px 14px;font-weight:600;color:var(--muted)}.seg button+button{border-left:1px solid var(--line)}
.seg button[aria-pressed=true]{background:var(--soft);color:var(--accent)}.seg button:focus-visible{outline-offset:-3px}
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,124px),1fr));gap:12px}
.tile{border-radius:12px;background:var(--panel);border:1px solid var(--line);padding:14px 13px 14px 14px}
.tile b{display:block;font-size:24px;letter-spacing:-.5px;line-height:1.25;margin:2px 0}
.tile h3{font-size:13px;font-weight:600;color:var(--muted)}.tile.big{grid-column:span 2}.tile.big b{font-size:28px}
.head{display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap;margin-bottom:10px}
.link{border:0;background:none;padding:0;color:var(--accent);font-weight:600;font-size:13px;text-align:left}
.tile .link{color:var(--accent);margin-top:4px;white-space:nowrap}.tile .twist::before{margin-right:3px;border-width:4px 0 4px 5px}.tile.opens{cursor:pointer}.tile.opens:hover{border-color:var(--accent)}
.legend{gap:2px 4px}.legend button{display:inline-flex;align-items:center;gap:6px;border:0;background:none;padding:3px 7px;margin-left:-3px;font-size:13px;font-weight:400;color:var(--muted);border-radius:6px}.legend button:hover{color:var(--ink)}.legend button[aria-pressed=true]{background:var(--soft);color:var(--ink);font-weight:600}.legend b{font-weight:600;color:var(--ink)}.legend i,.tip i{display:inline-block;width:10px;height:10px;border-radius:3px}
.plot{position:relative;margin-top:12px;padding-right:44px;outline-offset:6px}.area{position:relative}.area.drag{cursor:crosshair;touch-action:pan-y;-webkit-user-select:none;user-select:none}
.band{position:absolute;top:0;bottom:0;background:var(--grid);border-radius:4px;pointer-events:none}
.hatch{position:absolute;top:0;bottom:0;left:0;display:flex;align-items:center;justify-content:center;overflow:hidden;font-size:12px;color:var(--muted);pointer-events:none;background:repeating-linear-gradient(135deg,var(--line) 0 1px,transparent 1px 7px)}.hatch span{margin:0 4px;padding:1px 7px;border-radius:5px;background:var(--panel);text-align:center;overflow-wrap:normal}
.brush{position:absolute;top:0;bottom:0;background:var(--accent);opacity:.16;border-radius:4px;pointer-events:none}
.plot svg{position:relative;display:block;width:100%;height:170px;overflow:visible}
.ylab{position:absolute;right:0;width:38px;text-align:right;font-size:11px;line-height:1;color:var(--muted);transform:translateY(-50%);white-space:nowrap}
.xaxis{position:relative;height:16px;font-size:11px;color:var(--muted);margin:6px 44px 0 0}.xaxis span{position:absolute;transform:translateX(-50%);white-space:nowrap}
.tip{position:absolute;top:0;z-index:2;min-width:170px;max-width:260px;background:var(--ink);color:var(--panel);padding:8px 11px;border-radius:8px;font-size:12px;line-height:1.55;pointer-events:none}
.tip div{display:flex;align-items:center;gap:6px}.tip div span{flex:1}.tip strong{display:block;margin-bottom:2px}
.list{--cols:minmax(0,2.4fr) minmax(0,1.7fr) minmax(0,.6fr) minmax(0,1.05fr) minmax(0,1.3fr) minmax(0,.8fr)}.short{--cols:minmax(0,2fr) repeat(3,minmax(0,1fr))}.mini{--cols:minmax(0,2fr) repeat(2,minmax(0,.7fr))}
.grid{display:grid;grid-template-columns:var(--cols);column-gap:14px}
.th button{border:0;background:none;padding:0;font-size:12px;color:inherit;text-align:inherit}.th button:hover{color:var(--accent)}.th [aria-sort] button{color:var(--ink)}.th [aria-sort] button::after{content:"\2193";margin-left:3px}.th [aria-sort=ascending] button::after{content:"\2191"}
.cell{padding:8px 0;border-top:1px solid var(--line);text-align:right;white-space:nowrap}
.cell.name{text-align:left;white-space:normal}.cell.wraps{white-space:normal}
.th .cell{font-size:12px;color:var(--muted);font-weight:600;border-top:0;padding-top:0;white-space:normal;align-self:end}
.opens{cursor:pointer}.twist{display:inline-flex;align-items:flex-start;border:0;background:none;padding:0;color:inherit;font-weight:inherit;text-align:left}
.twist::before{content:"";flex:none;border:4px solid transparent;border-left:6px solid var(--muted);margin:6px 7px 0 0}
.twist[aria-expanded=true]::before{transform:rotate(90deg);transform-origin:3px 4px}
.facts{display:flex;flex-wrap:wrap;gap:2px 14px;padding:0 0 9px 13px;font-size:12px;color:var(--muted)}.facts .fact{display:inline-flex;gap:5px}.facts .bar{display:none}.facts .amt{flex-direction:row}
.link.more{margin-top:10px}.find input{width:min(100%,280px)}
.child .cell{font-size:13px;color:var(--muted)}.child .cell.name{padding-left:20px;color:var(--ink)}.child:not(.opens) .cell.name{padding-left:37px}.child.name-of .cell.name{padding-left:57px;overflow-wrap:anywhere}.name-of .kind.after{display:inline-block}
.pill{display:inline-block;background:var(--bg);color:var(--muted);padding:1px 7px;border-radius:6px;font-size:11.5px;font-weight:650;margin-left:7px;vertical-align:1px;white-space:nowrap}
.pill.idle{background:var(--notice);color:var(--warn)}.pill.deny{background:var(--deny-bg);color:var(--deny)}
.kind{font-size:12px;color:var(--muted);margin-right:6px}
.trio{display:grid;grid-template-columns:repeat(3,1fr);gap:16px}
.note{margin-top:10px}
.people [role=cell] [aria-pressed]{border:0;background:none;padding:0;color:var(--accent);font-weight:600;text-align:left}
.people .current{color:var(--ink)}.people .picked{background:var(--soft);box-shadow:-8px 0 var(--soft),8px 0 var(--soft)}.people .picked .cell{font-weight:600}
table{border-collapse:collapse;font-size:12px;margin-top:8px;width:100%}th,td{text-align:right;padding:4px 8px;border-top:1px solid var(--line)}th:first-child,td:first-child{text-align:left}.total td{font-weight:600}
details.table{margin-top:10px;overflow-x:auto}details.table td,details.table th{white-space:nowrap}details.table summary{font-size:13px;color:var(--accent);padding:4px 0}
.foot{font-size:12px;color:var(--muted)}
#words i{font-style:normal}.when{border-radius:3px}.when:hover,.when:focus-visible,.hinted:hover{cursor:help;text-decoration:underline dotted 1px;text-underline-offset:3px}.when:focus-visible{outline-offset:1px}
#hint{position:fixed;z-index:60;left:0;top:0;width:max-content;max-width:min(300px,calc(100vw - 16px));padding:8px 11px;border-radius:8px;background:var(--ink);color:var(--panel);font-size:12px;font-weight:400;line-height:1.5;letter-spacing:0;text-align:left;white-space:normal}
#hint[hidden]{display:none}#hint b,#hint span{display:block}#hint b{margin:0;font:inherit;font-weight:600;letter-spacing:0}#hint b+span,#hint span+span{opacity:.75}
.deny-list{--cols:minmax(0,2fr) minmax(0,1.1fr) repeat(5,minmax(0,.75fr))}.quad{--cols:minmax(0,2fr) repeat(3,minmax(0,.8fr))}.kind.after{margin:0 0 0 7px}
.dead{--cols:minmax(0,2.4fr) minmax(0,1.6fr) repeat(3,minmax(0,.8fr))}.sh{--cols:minmax(0,2fr) minmax(0,1.7fr) repeat(3,minmax(0,.8fr))}.saved{--cols:minmax(0,1.6fr) minmax(0,1.7fr) repeat(3,minmax(0,.7fr))}
.lede{margin:2px 0 12px}.tile .change{color:var(--ink);font-weight:600;margin-bottom:2px}
.amt{display:flex;align-items:center;justify-content:flex-end;gap:9px}.bar{display:block;flex:1;max-width:130px;height:7px;border-radius:99px;background:var(--grid);overflow:hidden}
.amt span:last-child{min-width:52px}
.bar i{display:block;height:100%;border-radius:99px;background:var(--s1)}.bar.def i{background:var(--other)}.bar.idle i{background:var(--warn)}
.titled{display:flex;align-items:center;gap:4px}.titled .about{margin:-4px 0}
.about{position:relative;display:inline-flex;vertical-align:middle;font-size:13px;font-weight:400;letter-spacing:0;line-height:1.5}
.eye{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;padding:0;border:0;border-radius:50%;background:none;color:var(--muted)}
.eye:hover,.about.open .eye{color:var(--accent);background:var(--soft)}
.ic{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}
.pop{display:none;position:absolute;z-index:30;top:100%;left:-6px;margin-top:6px;width:max-content;max-width:min(360px,82vw);padding:11px 13px;border:1px solid var(--line);border-radius:12px;background:var(--panel);color:var(--ink);box-shadow:0 18px 44px -10px rgba(8,16,28,.35);text-align:left;white-space:normal}
.pop::before{content:"";position:absolute;left:0;right:0;top:-8px;height:8px}
.eye:focus-visible+.pop,.about.held .pop,.about.open .pop{display:block}@media(hover:hover){.about:hover .pop{display:block}}
.pop p+p,.pop p+ol{margin-top:7px}.pop ol{margin:0;padding-left:18px}
@media(max-width:900px){.trio{grid-template-columns:1fr}}
@media(max-width:640px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:16px}.version,#updated,#words i{display:none}.legend button,.th button{min-height:28px}details.table summary{padding:9px 0}h1{font-size:22px}
.time{gap:4px 6px;margin:-8px -8px 4px;padding:7px}.time .seg{width:100%}.time .seg button{flex:1;min-width:0;height:40px;padding:0}.shown{flex:1 1 0;gap:4px;min-height:40px}.shown button,.time select{min-height:38px}.shown .long{display:none}.shown .short{display:inline}#name{padding:0 6px;font-size:14px;line-height:1.25;text-align:left}.shown #name{white-space:normal;overflow-wrap:normal}.time select{order:1;flex:0 1 auto;width:auto;max-width:44%}
.list,.short,.deny-list,.dead{--cols:minmax(0,2fr) repeat(2,minmax(0,1fr))}.child.name-of .cell.name{padding-left:32px}.wide{display:none}.tile b{font-size:20px}
.amt{flex-direction:column-reverse;align-items:flex-end;gap:3px}.bar{flex:none;width:100%}}
/* A contrast theme paints backgrounds over, and some of them are the charts. */
@media(forced-colors:active){.legend i,.tip i,.bar,.bar i,.hatch,.band,.brush,.turn i{forced-color-adjust:none}[aria-pressed=true]{outline:2px solid Highlight;outline-offset:-3px}.twist::before{forced-color-adjust:none;border-color:transparent transparent transparent CanvasText}.tip,#hint{border:1px solid CanvasText}.seg button[aria-disabled=true]{color:GrayText!important}}
</style>
</head>
<body>
<div class="wrap">
<header>
<div class="brand"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7.2 11.5C5.6 7.5 7 3.8 12 3.8s6.4 3.7 4.8 7.7" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"/><path d="M6.4 21a7 7 0 1 1 11.2 0z" fill="currentColor"/></svg>Pulls Weight <span class="version">v{{version}}</span></div>
<div class="row"><span id="updated"></span><span id="next" role="timer" tabindex="0" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words"><i>Next refresh </i>in </span><span id="left"></span></span></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h1>See which tools pull their weight</h1>
<p class="sub">Enter the management key to see which tools agents use across every chat on this proxy, which ones they carry without using, and which ones nobody approved.</p>
<label for="key">Management key</label>
<div class="row"><input id="key" type="password" autocomplete="current-password"><button class="primary" type="submit">Sign in</button></div>
</form>
<div id="time" class="time" role="group" aria-label="Time shown" hidden></div>
<p id="msg" role="status"></p>
<main id="out"></main>
</div>
<div id="hint" role="tooltip" hidden></div>
<script>
"use strict";
const $ = s => document.querySelector(s);
const SVG = "http://www.w3.org/2000/svg";
let key = "";
try { key = sessionStorage.getItem("pullsweight-key") || ""; } catch (e) {}
// A key typed into this page, and not the Management Center's.
let typed = !!key;
let person = "";
let names = null, former = [];
const opened = {};
// How each table is sorted, as [column, 1 or -1], and what the viewer looks for in them.
const SORTS = "pullsweight-sorts";
let sorts = {}, query = "";
try { sorts = JSON.parse(localStorage.getItem(SORTS)) || {}; } catch (e) {}
// Everyone in the reports read so far, so someone without data in a time keeps their name.
const met = new Map();
const HOUR = 36e5, DAY = 864e5;
// The main chart shows bytes ("sent") or calls. zoom is the time both charts are zoomed to, [start, end] in ms.
let view = "sent", zoom = null;
// The series shown alone in each chart, and the moment the charts point at.
const only = {};
let at = null;
let last = null;
// Fair Share's average prices, or null without them.
let rates = null;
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
  // A moment becomes a <time>, see below.
  for (const k of kids) if (k != null && k !== "") e.append(k.say ? timeOf(k) : k);
  return e;
}
const div = (cls, ...kids) => el("div", cls, ...kids);
const cell = (cls, ...kids) => div("cell " + (cls || ""), ...kids);
const line = (cls, ...cells) => div("grid " + (cls || ""), ...cells);
const pill = (s, cls = "") => el("span", "pill " + cls, ...listed(s));
function svg(tag, attrs) {
  const e = document.createElementNS(SVG, tag);
  for (const k in attrs) e.setAttribute(k, attrs[k]);
  return e;
}
// fk names an element so keyboard focus can come back to it after a refresh.
function button(cls, fk, ...kids) {
  const b = el("button", cls, ...kids);
  b.type = "button";
  b.dataset.fk = fk;
  untab(b);
  return b;
}
// A time inside a button or a row that opens isn't a stop for the Tab key. Focusing the
// button shows its tooltip.
function untab(e) { for (const t of e.querySelectorAll(".when")) t.removeAttribute("tabindex"); return e; }
// ---------- times ----------

// The same as on Best Before's and Fair Share's pages. Every clock time and date is
// written here, the way the browser's language writes it.
const listed = v => [].concat(v ?? []);
const ms = t => typeof t === "number" ? t : Date.parse(t);
// "05:29 AM" stays on one line.
const form = o => { const f = new Intl.DateTimeFormat(undefined, o); return t => f.format(ms(t)).replace(/(\d)\s(?=\p{L})/gu, "$1\u00a0"); };
const HM = { hour: "2-digit", minute: "2-digit" }, MD = { month: "short", day: "numeric" };
const clock = form(HM), withSeconds = form({ ...HM, second: "2-digit" }), dayTime = form({ weekday: "short", ...HM });
const dayName = form({ weekday: "short" }), shortDate = form(MD);
const datesOnly = [shortDate, form({ ...MD, year: "numeric" })], dates = [form({ weekday: "short", ...MD }), form({ weekday: "short", ...MD, year: "numeric" })];
const zone = new Intl.DateTimeFormat(undefined, { timeZoneName: "shortOffset" });
function zoneName(t) {
  const part = zone.formatToParts(new Date(t)).find(p => p.type === "timeZoneName");
  return part ? part.value : "local time";
}
// The plugin's clock, so a wrong clock on the viewer's computer doesn't matter.
let drift = 0;
const serverNow = () => Date.now() + drift;
const sameDay = (a, b) => new Date(a).toDateString() === new Date(b).toDateString();
// The weekday and the date, with the year when it isn't this one.
const otherYear = t => new Date(ms(t)).getFullYear() === new Date(serverNow()).getFullYear() ? 0 : 1;
const day = t => dates[otherYear(t)](t), dateOf = t => datesOnly[otherYear(t)](t);
const longWhen = t => day(t) + ", " + clock(t);
// The full moment with its zone. One less than two minutes off has seconds.
function exact(t, now = serverNow()) {
  t = ms(t);
  return (Math.abs(t - now) < 12e4 ? day(t) + ", " + withSeconds(t) : longWhen(t)) + " " + zoneName(t);
}
// As short as it can be without doubt: the time alone for today, with the weekday for the
// days around it, and the date for anything six days off or more.
const brief = (t, now) => sameDay(t, now) ? clock(t) : Math.abs(t - now) < 6 * DAY ? dayTime(t) : longWhen(t);
function duration(span) {
  const m = Math.max(0, Math.round(span / 6e4));
  if (m >= 1440) return Math.floor(m / 1440) + "d " + Math.floor(m % 1440 / 60) + "h";
  if (m >= 60) return Math.floor(m / 60) + "h " + m % 60 + "m";
  return m ? m + "m" : "under 1m";
}
const ago = (t, now) => now - t < 6e4 ? "just now" : duration(now - t) + " ago";
const away = (t, now) => t > now ? "in " + duration(t - now) : ago(t, now);
const inDays = n => n + (n === 1 ? " day" : " days");
const daysAgo = (t, now) => now - t < DAY ? "less than a day ago" : inDays(Math.floor((now - t) / DAY)) + " ago";
// A moment in a text. say(at, now) writes it, and goes on counting between reads.
// what says what happened then, for the tooltip.
const moment = (t, say, what) => ({ at: ms(t), say, what });
// A <time> shows its moment in full on hover, focus or tap, with what happened then.
function timeOf(m) {
  const e = el("time", "when");
  e.textContent = e._said = m.say(m.at, serverNow());
  e.setAttribute("datetime", new Date(m.at).toISOString());
  e.setAttribute("tabindex", "0");
  e._moment = m;
  return hint(e, now => [exact(m.at, now), m.what + ", " + away(m.at, now)]);
}
// The name of a stretch of time. Its tooltip has both ends.
// It has the zone, or each end's own when the clocks change in between.
function ends(from, to) {
  const a = zoneName(from), b = zoneName(to);
  return longWhen(from) + (a === b ? "" : " " + a) + " to " + longWhen(to) + (a === b ? ", " : " ") + b;
}
function period(text, from, to, what) {
  const e = el("span", "when", text);
  e.setAttribute("tabindex", "0");
  return hint(e, () => [ends(from, to), what]);
}
// Rewrites each time whose text has changed, and the open tooltip.
function tickTimes() {
  const now = serverNow();
  for (const e of document.querySelectorAll("time")) {
    const s = e._moment && e._moment.say(e._moment.at, now);
    if (s && s !== e._said) e.textContent = e._said = s;
  }
  if (hinted) showHint();
}

// The page's one small tooltip. lines(now) are its texts, and the first stands out.
function hint(e, lines) {
  e.setAttribute("data-hint", "");
  e._hint = lines;
  return e;
}
let hinted = null, hintBy = "", hintTimer = 0, described = null;
// Kept here, because a redraw can take it off the page with the explanation it is in.
const hintBox = $("#hint");
function showHint() {
  const box = hintBox, lines = hinted._hint(serverNow()).filter(Boolean), said = lines.join("|");
  if (box._said !== said) box.replaceChildren(...lines.map((s, i) => el(i || lines.length < 2 ? "span" : "b", "", s)));
  box._said = said;
  box.hidden = false;
  // Above its text, or below it when there is no room, and always inside the window.
  // One that belongs to the time control stays off all of it, so it never covers the arrows.
  const r = hinted.getBoundingClientRect(), off = (hinted.closest("#time") || hinted).getBoundingClientRect(), above = off.top - box.offsetHeight - 7;
  const most = document.documentElement.clientWidth - box.offsetWidth - 8;
  box.style.left = Math.max(8, Math.min(most, (r.left + r.right - box.offsetWidth) / 2)) + "px";
  box.style.top = (above >= 4 ? above : off.bottom + 7) + "px";
}
function openHint(e, by) {
  clearTimeout(hintTimer);
  if (e === hinted) return;
  closeHint();
  hinted = e;
  hintBy = by;
  // Inside an explanation, so pointing at the tooltip doesn't close that.
  (e.closest(".about") || document.body).append(hintBox);
  showHint();
  if (by === "key") (described = document.activeElement).setAttribute("aria-describedby", "hint");
}
function closeHint() {
  clearTimeout(hintTimer);
  if (described) described.removeAttribute("aria-describedby");
  hinted = described = null;
  hintBox.hidden = true;
}
// It shows at once on hover, on keyboard focus and on a tap. Leaving, Escape, scrolling
// and a tap elsewhere close it. The pointer can move onto it.
let keyed = false, tapped = null, finger = false, mouseAt = "";
const up = (e, sel) => e.target && e.target.closest ? e.target.closest(sel) : null;
// When the page scrolls under a mouse that rests, the browser says that it is over
// something new, and WebKit even that it moved. Nobody pointed there.
const spot = e => e.clientX + "," + e.clientY, rests = e => spot(e) === mouseAt;
function leaveHint() {
  clearTimeout(hintTimer);
  if (hinted && hintBy === "mouse") hintTimer = setTimeout(closeHint, 150);
}
document.addEventListener("pointermove", e => { mouseAt = spot(e); });
document.addEventListener("pointerover", e => {
  // WebKit doesn't say that the mouse left a chart that a redraw put under it.
  if (at && at.by === "pointer" && e.pointerType !== "touch" && !up(e, ".area")) point(null);
  if (e.pointerType === "touch" || (hinted && hintBy === "key" && rests(e))) return;
  const t = up(e, "[data-hint]");
  if (t) openHint(t, "mouse");
  else if (up(e, "#hint")) clearTimeout(hintTimer);
  else leaveHint();
});
document.documentElement.addEventListener("pointerleave", leaveHint);
document.addEventListener("pointerup", e => {
  if (e.pointerType !== "touch" || !tapped || up(e, "[data-hint]") !== tapped) return;
  // A tap on a button does what the button says. Its tooltip shows only if the button is
  // off, or gives the exact ends of the time shown.
  if (tapped.tagName === "BUTTON" && tapped !== nameButton && tapped.getAttribute("aria-disabled") !== "true") return;
  if (hinted === tapped) closeHint(); else openHint(tapped, "tap");
});
document.addEventListener("focusin", e => {
  const t = up(e, "[data-hint]") || (up(e, "button,summary") ? e.target.querySelector("[data-hint]") : null);
  if (keyed && t) openHint(t, "key");
});
document.addEventListener("focusout", () => { if (hinted && hintBy === "key") closeHint(); });
// Tab scrolls to the time it moves to, whose tooltip has to stay.
window.addEventListener("scroll", () => {
  // A redraw that scrolls to keep its place moves nothing under the pointer.
  const own = kept !== null && Math.abs(window.scrollY - kept) < 1;
  kept = null;
  if (hinted && !own) { if (hintBy === "key") showHint(); else closeHint(); }
  // The control gets a background of its own once the page runs under it.
  const bar = $("#time"), top = parseFloat(getComputedStyle(bar).top) || 0;
  bar.classList.toggle("stuck", window.scrollY > 0 && bar.getBoundingClientRect().top <= top + 1);
}, true);
window.addEventListener("resize", closeHint);
document.addEventListener("keydown", e => {
  keyed = true;
  if (e.key === "Escape") closeHint();
});

// An eye button that keeps an explanation off the page until the viewer
// hovers, focuses or taps it. Strings and lists become paragraphs; nodes go in as they are.
let aboutId = 0;
function about(topic, ...body) {
  const id = "about" + ++aboutId, fk = "about:" + topic;
  const pop = div("pop", ...body.filter(Boolean).map(b => typeof b === "string" || Array.isArray(b) ? el("p", "", ...listed(b)) : b));
  pop.setAttribute("id", id);
  pop.setAttribute("role", "tooltip");
  const icon = svg("svg", { viewBox: "0 0 16 16", class: "ic", "aria-hidden": "true" });
  icon.append(svg("path", { d: "M1.3 8s2.5-4.6 6.7-4.6S14.7 8 14.7 8s-2.5 4.6-6.7 4.6S1.3 8 1.3 8z" }), svg("circle", { cx: 8, cy: 8, r: 2.1 }));
  const b = button("eye", fk, icon);
  b.setAttribute("aria-label", "About " + topic);
  b.setAttribute("aria-describedby", id);
  const w = el("span", "about" + (opened[fk] ? " open" : ""), b, pop);
  // The popover moves left when it would run past the right edge.
  w.place = () => {
    pop.style.left = "-6px";
    try {
      const over = pop.getBoundingClientRect().right - document.documentElement.clientWidth + 8;
      if (over > 0) pop.style.left = -6 - Math.ceil(over) + "px";
    } catch (e) {}
  };
  let held = false;
  const mark = () => { w.className = "about" + (opened[fk] ? " open" : "") + (held ? " held" : ""); };
  w.pin = on => { opened[fk] = on; mark(); w.place(); };
  // The Tab key goes on to the times in it. Chromium looks for the next one after the eye has
  // lost the focus, so the popover stays until the focus is somewhere else.
  w.addEventListener("focusin", () => { if (keyed) { held = true; mark(); } });
  w.addEventListener("focusout", () => setTimeout(() => { if (!w.contains(document.activeElement)) { held = false; mark(); } }));
  w.addEventListener("pointerenter", w.place);
  b.addEventListener("focus", w.place);
  b.addEventListener("click", () => w.pin(!opened[fk]));
  for (const x of [b, pop]) x.addEventListener("keydown", e => {
    if (e.key !== "Escape") return;
    held = false;
    w.pin(false);
    if (x.contains(document.activeElement)) document.activeElement.blur();
  });
  return w;
}
document.addEventListener("pointerdown", e => {
  if (at && !up(e, ".area")) point(null);
  keyed = false;
  finger = e.pointerType === "touch";
  tapped = up(e, "[data-hint]");
  if (hinted && hinted !== tapped && !up(e, "#hint")) closeHint();
  for (const w of document.querySelectorAll(".about.open")) if (!w.contains(e.target)) w.pin(false);
});
const titled = (tag, text, ab) => div("titled", el(tag, "", text), ab);
const num = n => Number(n || 0).toLocaleString();
function size(b) {
  b = Number(b || 0);
  if (b < 1000) return b + " B";
  if (b < 1e6) return (b / 1e3).toFixed(b < 1e4 ? 1 : 0) + " KB";
  return (b / 1e6).toFixed(b < 1e7 ? 1 : 0) + " MB";
}
const pct = (a, b) => !b || !a ? "0%" : a * 100 / b < 0.5 ? "<1%" : Math.round(a * 100 / b) + "%";
const kinds = { plugin: "Plugin", mcp: "MCP server", builtin: "Built-in", commands: "Commands" };
// Built-in tools have no group of their own, so their names come from the rows.
function groupName(d, id) {
  const g = d.groups.find(x => x.id === id);
  if (g) return g.name;
  const own = id.replace(/^builtin:/, ""), r = d.groups.flatMap(x => x.rows || []).find(x => x.key === id || x.key === own);
  return r ? r.name + (r.agent ? ", " + r.agent : "") : own;
}
// A tool keeps its color for the visit, whatever the time and person. Teal is only rtk's
// and yellow only context-mode's. These five, in this order with yellow on top, can be told
// apart in both themes without color vision. After five tools they start again, lighter.
const HUES = ["--s2", "--s1", "--s6", "--s5", "--s7"], tints = new Map();
const isCtx = id => /:context-mode$/.test(id);
function tint(id, others) {
  if (!tints.has(id)) {
    const taken = [...tints.values()], near = others.filter(o => tints.has(o)).map(o => tints.get(o) % HUES.length);
    let n = 0;
    while (taken.includes(n) || near.includes(n % HUES.length)) n++;
    tints.set(id, n);
  }
  return tints.get(id);
}
// "in the last 7 days", "on Tue, Dec 22" or "from Dec 11 to Dec 17", with the ends on hover.
function during(d) {
  const [from, to] = windowOf(d), live = !isPast(d), name = windowName(d.win, ms(d.now), true);
  return [live ? "in the " : d.win.span === "day" ? "on " : "from ", period(live ? name.toLowerCase() : name, from, live ? ms(d.now) : to, "What this page counts")];
}
const isPast = d => d.win.end !== null;
// What a tile compares a time in the past with.
const BEFORE = { day: "the day before", week: "the week before", month: "the 30 days before" };
// "12% more than the week before", with what it was on hover. Up to now there is none, because
// that time isn't over and the one before is.
function change(d, is, was, text) {
  if (!isPast(d) || was == null) return null;
  const by = Math.round((is / was - 1) * 100), than = BEFORE[d.win.span];
  const said = !was ? is ? "None " + than : "" : !by ? "The same as " + than : by >= 900 ? num(Math.round(is / was)) + " times " + than : Math.abs(by) + "% " + (by > 0 ? "more" : "less") + " than " + than;
  if (!said) return null;
  // The plugin compares with as many hours, also when the clocks changed in between.
  const e = el("span", "when", said), [from, to] = windowOf(d);
  e.setAttribute("tabindex", "0");
  return el("p", "sub change", hint(e, () => [text(was) + " " + than, ends(2 * from - to, from)]));
}
// "No data before Dec 19" for a time that was over before since, in ms.
const lacking = (d, since) => since && windowOf(d)[1] <= since ? "No data before " + dateOf(since) : "";

// How many chats a row is about. The records of older chats have only their first and last
// hour and each tool's last use, so for a time in the past the number can be a range: n is
// the least it can be, and max the most.
const wide = (n, max) => max > n;
const countOf = (n, max) => !wide(n, max) ? num(n) : n ? "about " + num(n) : "up to " + num(max);
const between = (n, max) => wide(n, max) ? num(n) + " to " + num(max) : num(n);
const whyWide = d => "The exact number isn't known. " + (d.chats_exact_since ? "Until " + dateOf(d.chats_exact_since * 1000) + " the" : "The") + " plugin kept only when a chat began, when it ended and when it last used each tool.";
// all and allMax are the chats that n is out of.
function chatsText(d, n, max, all, allMax) {
  const text = countOf(n, max) + (all == null ? "" : " of " + num(Math.max(all, n)));
  if (!wide(n, max) && !wide(all, allMax)) return text;
  const e = el("span", "when", text);
  e.setAttribute("tabindex", "0");
  return hint(e, () => [between(n, max) + (all == null ? "" : " of " + between(all, allMax)) + " chats", whyWide(d)]);
}
// The same in a table, where a cell with a tooltip is one stop for the Tab key.
function chatsCell(d, cls, r) {
  // A chat that called a tool was offered it, also where the records don't say so for certain.
  const had = r.offered || r.offered_max, all = had ? Math.max(r.offered || 0, r.chats) : 0, most = had ? Math.max(all, r.offered_max || 0, r.chats_max || 0) : 0;
  const c = cell(cls, countOf(r.chats, r.chats_max) + (had ? " of " + (all ? "" : "up to ") + num(all || most) : ""));
  if (!wide(r.chats, r.chats_max) && !wide(all, most)) return c;
  c.className += " hinted";
  c.setAttribute("tabindex", "0");
  return hint(c, () => [between(r.chats, r.chats_max) + (had ? " of " + between(all, most) : "") + " chats", whyWide(d)]);
}

// ---------- the time shown ----------

// win is {span, end}. end is the local midnight the time shown stops at, or null while it
// ends now. A window in the past covers whole local days, so its name is a date and stepping
// back skips nothing. The other two plugins have the same control.
const DAYS = { day: 1, week: 7, month: 30 };
const LIVE = { day: "Last 24 hours", week: "Last 7 days", month: "Last 30 days" };
// What a plugin older than 0.5.0 calls them.
const RANGE = { day: "24h", week: "7d", month: "30d" };
// The time up to now: 24 whole hours, or local days up to tonight. The page works it out,
// because only it knows the viewer's midnights.
const hourEnd = t => (Math.floor(t / HOUR) + 1) * HOUR;
function midnight(t, days = 0) {
  const d = new Date(t);
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + days).getTime();
}
const liveEnds = (span, now) => span === "day" ? [hourEnd(now) - DAY, hourEnd(now)] : [midnight(now, 1 - DAYS[span]), midnight(now, 1)];
// [from, to) in ms.
const bounds = (w, now) => w.end === null ? liveEnds(w.span, now) : [midnight(w.end, -DAYS[w.span]), w.end];
// by is -1 or 1. days is how far one step goes: the whole window, or 1 with Shift.
function stepped(w, by, now, days = DAYS[w.span]) {
  const tonight = midnight(now, 1), end = midnight(w.end ?? tonight, by * days);
  return { span: w.span, end: end >= tonight ? null : end };
}
// The window whose last day is the one t is in.
function endingOn(span, t, now) {
  const end = midnight(t, 1);
  return { span, end: end >= midnight(now, 1) ? null : end };
}
// dated names yesterday by its date, for a text that stays past midnight.
function windowName(w, now, dated) {
  if (w.end === null) return LIVE[w.span];
  const [from, to] = bounds(w, now);
  if (w.span === "day") return from === midnight(now, -1) && !dated ? "Yesterday" : day(from);
  return dateOf(from) + " to " + dateOf(midnight(to, -1));
}
// What an input of type date holds.
const dateValue = t => { const d = new Date(t), two = n => String(n).padStart(2, "0"); return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()); };

// The page always opens at now, with the span it had. Before 0.5.0 that had another name.
const SPAN = "pullsweight-span";
let win = { span: "day", end: null };
try {
  const old = localStorage.getItem("pullsweight-range"), span = localStorage.getItem(SPAN) || Object.keys(RANGE).find(s => RANGE[s] === old);
  if (DAYS[span]) { win.span = span; localStorage.setItem(SPAN, span); }
  localStorage.removeItem("pullsweight-range");
} catch (e) {}
function icon(d) {
  const i = svg("svg", { viewBox: "0 0 16 16", class: "ic", "aria-hidden": "true" });
  i.append(svg("path", { d }));
  return i;
}
const spans = new Map(Object.entries({ day: "Day", week: "Week", month: "Month" }).map(([k, text]) => [k, button("", "span:" + k, text)]));
const back = button("", "back", icon("M10 3.5 5.5 8l4.5 4.5")), forth = button("", "forth", icon("M6 3.5 10.5 8 6 12.5"));
const toNow = button("", "tonow", el("span", "long", "Back to now"), el("span", "short", "Now"));
const nameText = el("span"), nameButton = button("", "name", el("i", "turn", icon("M2.5 4.5h11v9h-11zM2.5 7.3h11M5.3 2.5v2M10.7 2.5v2"), el("i")), nameText), dateInput = el("input"), picker = el("select");
nameButton.id = "name";
nameText.setAttribute("aria-live", "polite");
dateInput.type = "date";
dateInput.tabIndex = -1;
dateInput.setAttribute("aria-hidden", "true");
toNow.setAttribute("aria-label", "Back to now");
toNow.hidden = picker.hidden = true;
picker.dataset.fk = "person";
picker.setAttribute("aria-label", "Person");
// The person comes first, because the Management Center's buttons float over the bar's other end.
// So it has a fixed width and stays once it is there, or the arrows would move with the names.
$("#time").append(picker, div("seg", back, ...spans.values(), forth), div("shown", el("span", "", nameButton, dateInput), toNow));

// live is the last report up to now. It says since when there are records: calls, or what
// a teammate's computer saved before that. 0 while there are none.
let live = null;
function began() {
  // A person picked in the past is only in the report on screen.
  const own = last && isPast(last) ? last : live, all = live ? [live.data_since && ms(live.data_since), own.saved_since * 1000].filter(Boolean) : [];
  return all.length ? Math.min(...all) : 0;
}
// A window that already reaches the first records is the last one.
const canGo = by => by > 0 ? win.end !== null : began() > 0 && bounds(win, serverNow())[0] > began();
function step(by, oneDay) {
  if (last && canGo(by)) moveTo(stepped(win, by, serverNow(), oneDay ? 1 : undefined));
}
function arrow(b, by, word, none) {
  b.addEventListener("click", e => step(by, e.shiftKey));
  hint(b, () => canGo(by) ? [word + " " + win.span, win.span !== "day" && "Hold Shift for one day."] : [none()]);
}
arrow(back, -1, "Previous", () => began() ? "No data before " + dateOf(began()) : "Nothing is recorded to go back to");
arrow(forth, 1, "Next", () => "The time shown ends now");
// Another span keeps the last day on screen.
for (const [span, b] of spans) b.addEventListener("click", () => moveTo({ span, end: win.end }));
toNow.addEventListener("click", () => { moveTo({ span: win.span, end: null }); nameButton.focus({ preventScroll: true }); });
hint(nameButton, now => { const [from, to] = bounds(win, now); return [ends(from, Math.min(to, now)), "Click to pick a date."]; });
// The browser's own calendar. The day picked becomes the last one shown.
nameButton.addEventListener("click", () => {
  const now = serverNow();
  dateInput.min = dateValue(began() || now);
  dateInput.max = dateValue(now);
  dateInput.value = dateValue(win.end === null ? now : midnight(win.end, -1));
  if (!finger) closeHint();
  try { dateInput.showPicker(); } catch (e) { dateInput.focus(); }
});
dateInput.addEventListener("change", () => {
  const [y, m, d] = dateInput.value.split("-").map(Number);
  if (last && y && m && d) moveTo(endingOn(win.span, new Date(y, m - 1, d).getTime(), serverNow()));
});
picker.addEventListener("change", () => pickPerson(picker.value));
// Shift with an arrow key does what the arrows do, except while someone types.
document.addEventListener("keydown", e => {
  const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
  if (!by || !e.shiftKey || e.altKey || e.ctrlKey || e.metaKey || !last || up(e, "input,select,textarea")) return;
  e.preventDefault();
  step(by);
});
function moveTo(w) {
  win = w;
  try { localStorage.setItem(SPAN, w.span); } catch (e) {}
  zoom = at = null;
  turn(150);
  if (hinted) showHint();
}
function pickPerson(id) { person = id; turn(0); }
// The control stays where it is through every redraw, and only what changed is written.
function nameTime() {
  $("#time").hidden = !last;
  if (!last) return;
  for (const [span, b] of spans) b.setAttribute("aria-pressed", String(span === win.span));
  for (const [b, by, word] of [[back, -1, "Previous "], [forth, 1, "Next "]]) {
    b.setAttribute("aria-label", word + win.span);
    b.setAttribute("aria-disabled", String(!canGo(by)));
  }
  const name = windowName(win, serverNow());
  if (nameText.textContent !== name) nameText.textContent = name;
  toNow.hidden = win.end === null;
  const list = everyone(last), all = JSON.stringify(list.map(p => [p.id, p.name]));
  if (picker._all !== all) picker.replaceChildren(...[{ id: "", name: "Everyone" }, ...list].map(p => { const o = el("option", "", p.name); o.value = p.id; return o; }));
  picker._all = all;
  if (picker.value !== person) picker.value = person; // it may be open
  picker.hidden = met.size < 2 && !person;
}

// ---------- loading ----------

// A report is for one time and person. One up to now is good for 10 minutes. After that the
// page reads it again, and until then picking it draws the copy.
const EVERY = 6e5, RETRY = 6e4, COPY = "pullsweight-last", VERSION = "{{version}}";
// The reports up to now read so far, by span and person, as { at: when it was read, data }.
let copies = {};
// Those about the past, for this visit. They don't go in the browser's storage.
const KEPT = 24, pasts = new Map();
// busy is the report being read, again what a click during that read asked for,
// and due when the page reads by itself.
let busy = "", again = null, due = 0;
// shown is the report on screen, by time and person.
let shown = "";
const idOf = (w, who) => [w.span, w.end ?? "now", who].join(" "), picked = () => idOf(win, person);
const upToNow = () => ({ span: win.span, end: null }), pickedNow = () => idOf(upToNow(), person);
// turning is the wait before a past time is read, asking that read, and missed why there is
// no answer for it.
let turning = 0, asking = null, missed = "";
// A window's last hour can go on after it: in India a day ends at half past an hour. Until
// that is over, a copy is good for a minute.
function pastCopy() {
  const c = pasts.get(picked());
  return c && (ms(c.data.now) >= Math.ceil(win.end / HOUR) * HOUR || Date.now() - c.at < 6e4) ? c : null;
}
// readAt is when the report on screen was read, by the browser's clock like due.
let readAt = 0;

// The three times up to now for everyone also stay in the browser, for when the viewer
// comes back to the page. They go in the storage that holds the key, without it.
const shelf = () => typed ? sessionStorage : localStorage;
function keep() {
  const views = {};
  for (const span in DAYS) { const c = copies[idOf({ span, end: null }, "")]; if (c) views[span] = c; }
  try { shelf().setItem(COPY, JSON.stringify({ version: VERSION, names, former, rates, views })); } catch (e) {}
}
function recall() {
  try {
    const c = JSON.parse(shelf().getItem(COPY));
    if (c.version !== VERSION) return;
    for (const span in DAYS) if (c.views[span] && c.views[span].at <= Date.now()) copies[idOf({ span, end: null }, "")] = c.views[span];
    names = c.names;
    former = c.former || [];
    rates = c.rates;
  } catch (e) {}
}
function forget() {
  copies = {};
  pasts.clear();
  try { sessionStorage.removeItem(COPY); } catch (e) {}
  try { localStorage.removeItem(COPY); } catch (e) {}
}

function signedIn(on) {
  $("#signin").hidden = on;
  $("#refresh").hidden = !on;
  if (!on) { last = live = null; shown = ""; nameTime(); $("#msg").className = ""; $("#out").replaceChildren(); $("#updated").textContent = ""; }
}
function signOut(why) {
  key = ""; names = rates = again = null;
  win = upToNow();
  stopTurning();
  forget();
  try { sessionStorage.removeItem("pullsweight-key"); } catch (e) {}
  signedIn(false);
  $("#msg").textContent = why || "";
}
function findKey() {
  if (!key) { key = appKey(); typed = false; }
  if (!key) { forget(); signedIn(false); }
  return key;
}
// The browser's own words for a failed read differ from browser to browser.
const inWords = said => e => { throw new Error(e.name === "TimeoutError" ? "the proxy didn't answer within 30 seconds" : said); };
async function get(path, signal) {
  const opts = { headers: { Authorization: "Bearer " + key } };
  try { opts.signal = signal || AbortSignal.timeout(30000); } catch (e) {}
  return fetch(path, opts).catch(inWords("the proxy didn't answer"));
}

// show draws the picked report up to now if the page has a copy, and reads it unless
// that copy is from the last 10 minutes.
function show(all) {
  if (win.end !== null) return;
  const c = copies[picked()];
  if (c) draw(c);
  if (c && Date.now() - c.at < EVERY) tick(); else load(all);
  waiting();
}
// Until the picked report is there, the old one stays, dimmed, under the new choice.
function waiting() {
  nameTime();
  const old = !!last && shown !== picked(), reads = old && (busy === picked() || !!turning || !!asking);
  $("#out").className = old ? "old" : "";
  $("#out").setAttribute("aria-busy", String(reads));
  $("#time").classList.toggle("busy", reads);
}
function stopTurning() {
  clearTimeout(turning);
  if (asking) asking.abort();
  turning = 0;
  asking = null;
  missed = "";
}
// Draws the time and person picked once their numbers are there. Quick clicks make one
// request, and a new one ends the one before.
function turn(wait) {
  stopTurning();
  dragging = pending = false;
  if (win.end === null) return show();
  const c = pastCopy();
  if (c) draw(c); else turning = setTimeout(() => { turning = 0; readPast(); }, wait);
  waiting();
}
async function readPast() {
  const mine = asking = new AbortController(), id = picked(), w = win, who = person, late = setTimeout(() => mine.abort(), 30000);
  let c = null, why = "";
  try {
    if (!names) await askFairShare();
    c = await readReport(w, who, mine.signal);
  } catch (e) { why = mine.signal.aborted ? "the plugin didn't answer within 30 seconds" : e.message; }
  clearTimeout(late);
  if (mine !== asking) return; // the page shows another time by now, or it's signed out
  asking = null;
  missed = why;
  if (c) {
    pasts.set(id, c);
    if (pasts.size > KEPT) pasts.delete(pasts.keys().next().value);
    draw(c);
  } else { shown = id; redraw(); }
  waiting();
}
// Says which time is missing, and tries again.
function couldnt() {
  const b = button("", "again", "Try again");
  b.addEventListener("click", () => { b.textContent = "Trying..."; stopTurning(); readPast(); });
  return div("panel missing", el("span", "", el("b", "", "Couldn't load " + whichWords(win) + "."), " " + missed[0].toUpperCase() + missed.slice(1).replace(/\.$/, "") + "."), b);
}
// "the last 7 days for Ana"
const whichWords = w => (w.end === null ? "the " + LIVE[w.span].toLowerCase() : windowName(w, serverNow(), true)) + (person ? " for " + (met.get(person) || "one person") : "");
function say(cls, ...kids) {
  const msg = $("#msg");
  msg.className = cls;
  msg.replaceChildren(...kids);
}
function draw(c) {
  last = c.data;
  shown = picked();
  for (const p of last.people) met.set(p.id, p.name);
  if (win.end === null) arrived(c);
  signedIn(true);
  redraw();
  waiting();
}
// The header is about the last report up to now, also while the page shows the past.
function arrived(c) {
  live = c.data;
  readAt = c.at;
  due = c.at + EVERY;
  drift = ms(live.now) - c.at;
  say("");
  const kept = $("#updated").contains(document.activeElement);
  $("#updated").replaceChildren("Updated ", timeOf(moment(c.at + drift, (t, now) => (sameDay(t, now) ? "" : shortDate(t) + ", ") + clock(t), "The page read this report")));
  if (kept) $("#updated").querySelector("time").focus();
}
// Fair Share knows people's names and the prices. The core gives this plugin
// only a hash of each name, so the page sends the names to have them matched.
async function askFairShare() {
  const knew = names && JSON.stringify([names, former]);
  try {
    const r = await get("/v0/management/fairshare/usage"), f = r.ok ? await r.json() : {};
    // 404 is a proxy without Fair Share. After any other error the last answer stands.
    if (r.ok || r.status === 404) {
      rates = priced(f.rates);
      names = (f.users || []).map(u => u.name).filter(Boolean);
      former = (f.former || []).filter(n => !names.includes(n));
    }
  } catch (e) {}
  names = names || [];
  // Reports read with other names show keys in place of them.
  if (knew && JSON.stringify([names, former]) !== knew) pasts.clear();
}
// readReport reads one report, or signs out and returns nothing.
async function readReport(w, person, signal) {
  for (let again = false; ; again = true) {
    const [from, to] = bounds(w, serverNow()).map(t => t / 1000), q = ["from=" + from, "to=" + to];
    // A plugin older than 0.5.0 goes by these two, and a newer one by from and to. For the
    // past they would get numbers about now.
    if (w.end === null) q.push("range=" + RANGE[w.span], "tz=" + (-new Date().getTimezoneOffset()));
    if (person) q.push("person=" + encodeURIComponent(person));
    for (const n of names) q.push("name=" + encodeURIComponent(n));
    for (const n of former) q.push("former=" + encodeURIComponent(n));
    const r = await get("/v0/management/pullsweight/report?" + q.join("&"), signal);
    // The browser's clock can be so wrong that this was another time by the plugin's clock,
    // for example one that is still to come. Its clock is known now, so ask once more.
    const another = () => !again && w.end === null && bounds(w, serverNow())[1] / 1000 !== to;
    if (r.status === 400) {
      const told = Date.parse(r.headers.get("Date"));
      if (told) drift = told - Date.now();
      if (another()) continue;
    }
    if (r.status === 401 || r.status === 403) { signOut("The proxy refused that management key."); return null; }
    if (!r.ok) throw new Error(await reasonOf(r));
    const data = await r.json().catch(inWords("the proxy's answer isn't a usage report")), at = Date.now();
    data.win = w;
    if (w.end !== null) {
      // Numbers of another time never show under this one.
      if (!data.window) throw new Error("the plugin on this proxy is older than this page and can't go back in time");
      if (data.window.from !== from || data.window.to !== to) throw new Error("the plugin answered for another time");
      return { at, data };
    }
    drift = ms(data.now) - at;
    if (!data.window || !another()) return { at, data };
  }
}
// The plugin says what is wrong in a sentence.
async function reasonOf(r) {
  try { const e = (await r.json()).error; if (typeof e === "string" && e) return e; } catch (e) {}
  return "the proxy answered HTTP " + r.status;
}
// load reads the picked report up to now. all asks Fair Share again too, which a pick doesn't need.
async function load(all) {
  // A click during a read loads again once it ends, with the new choice.
  if (busy) { again = all ? () => load(true) : again || show; tick(); return; }
  const w = upToNow(), who = person;
  busy = idOf(w, who);
  tick();
  if (!last) { signedIn(true); say("wait", "Loading the usage report..."); }
  try {
    if (all || !names) await askFairShare();
    const c = await readReport(w, who);
    if (!c) return;
    copies[busy] = c;
    // The viewer may have picked another report meanwhile. One about the past stays as it
    // is, and one that is missing gets another try.
    if (busy === picked()) draw(c);
    else if (busy === pickedNow()) {
      arrived(c);
      if (!turning && !asking && !pastCopy()) readPast();
    }
    keep();
  } catch (e) {
    if (busy === pickedNow()) {
      due = Date.now() + RETRY;
      const retry = button("", "retry", "Try again");
      retry.addEventListener("click", () => { $("#refresh").focus(); load(true); });
      say("", "Couldn't load " + whichWords(w) + ": " + e.message.replace(/\.$/, "") + ". Next try at ", timeOf(moment(due + drift, brief, "The page tries again")), ". ", retry);
    }
  } finally {
    const next = again;
    busy = ""; again = null;
    if (next) next();
    waiting();
    tick();
  }
}
// tick counts down in the header and reads when it's time, once the tab is visible.
function tick() {
  if (due - Date.now() > EVERY) due = 0; // the computer's clock was set back
  const left = Math.max(0, due - Date.now()), s = Math.ceil(left / 1000), reading = busy === pickedNow() || !!again;
  if (!left && !busy && key && !document.hidden) { load(true); return; }
  $("#next").hidden = !last;
  $("#words").hidden = reading;
  $("#left").textContent = reading ? "Refreshing..." : Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
  $("#ring").setAttribute("stroke-dasharray", left / EVERY * 100 + " 100");
  tickTimes();
  nameTime(); // midnight turns "Yesterday" into a date
}
// A phone has no room for "Updated", so this says it too.
hint($("#next"), now => (busy ? ["Reading the report now"] : [exact(due + drift, now), "The page reads the report again, " + away(due + drift, now)])
  .concat(last ? "Last read " + brief(readAt + drift, now) + ", " + ago(readAt + drift, now) : ""));
$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  typed = !!key;
  try { sessionStorage.setItem("pullsweight-key", key); } catch (e2) {}
  if (findKey()) load(true);
});
$("#refresh").addEventListener("click", () => load(true));
document.addEventListener("visibilitychange", tick);
setInterval(tick, 1000);

// ---------- page ----------

// redraw draws the last report again. Keyboard focus, the moment the charts point at and the
// place on the page stay. Every element that can have focus has a name for this, data-fk.
// While someone drags across a chart, the redraw waits until they let go.
let rebuilding = false, dragging = false, pending = false;
function redraw() {
  pending = dragging;
  if (pending) return;
  // A redraw closes an explanation, so the focus goes from a time in it to its eye button.
  const out = $("#out"), focused = document.activeElement, pop = focused && focused.closest && focused.closest(".about .pop");
  const had = pop ? pop.closest(".about").querySelector(".eye") : focused;
  const inside = !!had && out.contains(had), fk = inside && had.dataset.fk;
  const times = () => [...out.querySelectorAll(".when")], nth = times().indexOf(had), back = holdPlace();
  rebuilding = true;
  try { render(last); } finally { rebuilding = false; }
  back();
  const next = !inside ? null : nth >= 0 ? times()[nth] : [...out.querySelectorAll("[data-fk]")].find(n => n.dataset.fk === fk);
  if (inside) (next || nameButton).focus({ preventScroll: true });
  if (hinted && !hinted.isConnected) closeHint();
  for (const w of document.querySelectorAll(".about.open")) w.place();
  if (at) point(at.t, at.by);
}
// The part that the viewer looks at stays where it is, although what is above it can get
// longer or shorter. While the top of the page shows, nothing moves.
let kept = null;
function holdPlace() {
  const y = window.scrollY, edge = $("#time").getBoundingClientRect().bottom, parts = () => [...$("#out").querySelectorAll("[data-part]")];
  if (!(y > 0)) return () => {};
  const steady = $("#out").getBoundingClientRect().top >= edge;
  const looked = parts().map(e => [e.dataset.part, e.getBoundingClientRect()]).filter(([name, r]) => name !== "tables" && r.bottom > edge + 120);
  return () => {
    // Chromium scrolls while the page is short, when the focused element goes.
    if (window.scrollY !== y) window.scrollTo(0, y);
    const now = new Map(parts().map(e => [e.dataset.part, e.getBoundingClientRect().top])), part = looked.find(([name]) => now.has(name));
    if (steady || !part || Math.abs(now.get(part[0]) - part[1].top) < 1) return;
    window.scrollBy(0, now.get(part[0]) - part[1].top);
    kept = window.scrollY;
  };
}
const narrowed = typeof matchMedia === "function" ? matchMedia("(max-width:640px)") : { matches: false };
if (narrowed.addEventListener) narrowed.addEventListener("change", () => { if (last) redraw(); });
// The field stays the same element, so typing and redraws don't disturb each other.
const finder = el("input"), found = el("span", "sub");
finder.type = "search";
finder.placeholder = "Find a tool";
finder.dataset.fk = "find";
finder.setAttribute("aria-label", "Find a tool in all tables");
found.setAttribute("role", "status");
finder.addEventListener("input", () => { query = finder.value.trim().toLowerCase(); fillTables(last); });
const hit = (...texts) => texts.some(t => String(t || "").toLowerCase().includes(query));
let tableBox = null;
// A panel that had something on this visit stays in its place for a past time without
// anything, so the page doesn't jump from step to step.
const seen = new Set();
// none is why that isn't zero, if it isn't.
function orNothing(d, title, made, nothing, none) {
  if (made) seen.add(title);
  if (made || !isPast(d) || query || !seen.has(title)) return made;
  return div("panel", div("head", el("h2", "", title)), el("p", "sub", ...(none ? [none] : [nothing + " ", ...during(d)]), "."));
}
const noCalls = d => lacking(d, d.data_since && ms(d.data_since));
function fillTables(d) {
  const none = noCalls(d);
  const parts = [["denied", orNothing(d, "Not approved", notApproved(d), "Every call was approved", none)], ["groups", orNothing(d, "Plugins and MCP servers", groups(d), "Nobody used one", none)],
    ["builtins", orNothing(d, "Built-in tools", builtins(d), "Nobody used one", none)], ["shell", orNothing(d, "Shell commands", shell(d), "No commands", none)],
    ["rtk", rtkPanel(d)], ["context-mode", orNothing(d, "context-mode", ctxPanel(d), "It kept nothing out", silence(d))], ["extras", extras(d)]].filter(p => p[1]);
  tableBox.replaceChildren(...parts.map(([name, e]) => { e.dataset.part = name; return e; }));
  found.textContent = query && !parts.length ? "No tool has \"" + finder.value.trim() + "\" in its name" : "";
}
function render(d) {
  aboutId = 0;
  charts = [];
  if (missed) { $("#out").replaceChildren(couldnt()); return; }
  const t = d.totals, parts = [["agents", agents(d)]];
  if (!isPast(d) && !t.chats && !t.calls && !savedOf(d)) {
    const all = button("", "everyone", "Show everyone");
    all.addEventListener("click", () => pickPerson(""));
    parts.push(["empty", person ? div("panel", el("h2", "", "No chats from " + (met.get(person) || "this person") + " ", ...during(d)), el("p", "sub", all))
      : div("panel", el("h2", "", "No chats yet ", ...during(d)),
        el("p", "sub", "The plugin counts a tool call when the agent sends its result back to the model, so the first numbers appear one tool call into the next chat."))]);
  } else {
    tableBox = div("tables");
    fillTables(d);
    parts.push(["tiles", tiles(d)], ["dead", deadList(d)], ["saved", savedChart(d)], ["main", chart(d)], ["find", div("row find", finder, found)], ["tables", tableBox]);
  }
  parts.push(["people", people(d)], ["foot", foot(d)]);
  $("#out").replaceChildren(...parts.filter(p => p[1]).map(([name, e]) => { e.dataset.part = name; return e; }));
}
// The people of a report, with the picked one also when they did nothing in its time.
const everyone = d => !person || d.people.some(p => p.id === person) ? d.people : [...d.people, { id: person, name: met.get(person) || "One person", known: true, calls: 0, chats: 0 }];

function agents(d) {
  if (d.clients.length) return el("p", "sub", "Chats by agent: ", ...d.clients.flatMap((c, i) => [(i ? ", " : "") + c.name + " ", chatsText(d, c.chats, c.chats_max)]));
  return isPast(d) ? el("p", "sub", ...(noCalls(d) ? [noCalls(d)] : ["No chats ", ...during(d)])) : null;
}

// ---------- dollars ----------

// A price that's missing or zero turns dollars off, so the page never shows $0 for it.
function priced(r) {
  const ok = r && [r.new_per_m, r.reread_per_m, r.rereads].every(v => typeof v === "number" && isFinite(v) && v >= 0);
  return ok && r.new_per_m > 0 && r.reread_per_m > 0 ? r : null;
}
// Nobody keeps the prices of the past.
const thisWeek = d => isPast(d) ? "Dollars use this week's average price." : null;
const needPrices = "Dollars need prices from Fair Share 0.18.0 or newer.";
// Saved tokens at the price of new input, and with the times agents would have sent them again.
const low = t => t * rates.new_per_m / 1e6;
const high = t => low(t) + t * rates.rereads * rates.reread_per_m / 1e6;
// Definitions cost the new price once and the re-read price after that, at 4 bytes a token.
const deadCost = (first, resent) => (first / 4 * rates.new_per_m + resent / 4 * rates.reread_per_m) / 1e6;
function usd(v) {
  if (!v) return "$0";
  if (v < 0.01) return "<$0.01";
  return "$" + (v < 10 ? v.toFixed(2) : num(Math.round(v)));
}
function usdRange(t) {
  const a = usd(low(t)), b = usd(high(t));
  return a === b ? a : a + " to " + b;
}
// Saved tokens in dollars, as in the first tile, with the tokens on hover.
function worth(t, more) {
  if (!rates) return tokens(t) + " tokens";
  const e = el("span", "when", usdRange(t));
  e.setAttribute("tabindex", "0");
  return hint(e, () => [tokens(t) + " tokens", more]);
}
const savedOf = d => d.saved ? (d.saved.rtk_tokens || 0) + (d.saved.ctx_tokens || 0) : 0;
const reports = p => p.saved_tokens != null || !!p.rtk_report;
// A computer has stopped reporting when its person went on for more than a day after its last
// report. Someone on holiday hasn't stopped.
const stopped = p => !!p.rtk_report && !!p.last_call && p.last_call * 1000 - ms(p.rtk_report) > DAY;
const lastReport = p => moment(p.rtk_report, (t, now) => "last report " + daysAgo(t, now), "The last report of this person's computer");
// "1 stopped", with who and when on hover.
function quitters(people) {
  const e = el("span", "when", people.length + " stopped");
  e.setAttribute("tabindex", "0");
  return hint(e, now => people.map(p => p.name + ", " + lastReport(p).say(ms(p.rtk_report), now) + ", " + exact(p.rtk_report, now)));
}
// "No reports from Ben yet" when nothing saved means that nobody reported, or "".
function silence(d) {
  const one = person && everyone(d).find(p => p.id === person);
  return lacking(d, d.saved_since * 1000) || ((one ? [one] : d.people).some(reports) ? "" : "No reports from " + (one ? one.name : "anyone") + (isPast(d) ? " by then" : " yet"));
}
const setupSteps = () => el("ol", "",
  el("li", "", "Install sqlite3 if the computer doesn't have it."),
  el("li", "", "Run the setup command of Fair Share 0.12.0 or newer. Run it again if that was before both plugins were on this proxy."),
  el("li", "", "Use Claude Code. After each turn a reporter sends rtk's and context-mode's own counts."),
  el("li", "", "If nothing arrives, ~/.config/pullsweight/report.log on that computer says what each run sent."));
const whySetup = "rtk and context-mode run on each teammate's computer, where the proxy can't see what they save. To send their counts here:";

// ---------- tiles ----------

function tile(title, value, note, ab, cls, changed) {
  return div("tile " + (cls || ""), ab ? titled("h3", title, ab) : el("h3", "", title), el("b", "", value), changed, el("p", "sub", ...listed(note)));
}
function savedTile(d) {
  if (!d.saved) return null;
  const t = savedOf(d), one = person && everyone(d).find(p => p.id === person);
  const pool = one ? [one] : d.people.filter(p => (p.known && !p.former) || reports(p)), sent = pool.filter(reports).length, quit = pool.filter(stopped);
  if (!t && !sent) return isPast(d) ? tile("Saved", "No reports", "from " + (one ? one.name : "anyone") + " by then", null, "big") : tile("Saved", "No reports", "from " + (one ? one.name : "anyone") + " yet", about("saved", whySetup, setupSteps()), "big");
  const from = one ? ["for " + one.name, ...(quit.length ? [", ", lastReport(one)] : [])]
    : ["reports from " + sent + " of " + pool.length + (pool.length === 1 ? " person" : " people"), ...(quit.length ? [", ", quitters(quit)] : [])];
  const b = d.before, was = b && b.rtk_tokens != null ? b.rtk_tokens + (b.ctx_tokens || 0) : null, changed = change(d, t, was, v => (rates ? usdRange(v) + ", " : "") + tokens(v) + " tokens");
  if (!rates) return tile("Saved", tokens(t) + " tokens", from, about("saved", "Tokens rtk and context-mode kept out of requests, by their own count. context-mode counts everything it kept out, so this can be too high.", needPrices), "big", changed);
  return tile("Saved, at API prices", usdRange(t), [tokens(t) + " tokens, ", ...from],
    about("saved", "What these tokens would have cost at pay-per-token prices. The low number counts each token once. The high number adds the times agents would have sent it again. On a subscription this is use you avoided, not money back. context-mode counts everything it kept out, so this can be too high.", thisWeek(d)), "big", changed);
}
// When the 30 days that dead weight is about began, or when the plugin did if that is
// later. An older plugin doesn't say, so it's the start of the day 29 days ago.
const deadFrom = d => d.dead_weight && d.dead_weight.from ? d.dead_weight.from * 1000 : Math.max(midnight(ms(d.now), -29), d.data_since ? ms(d.data_since) : 0);
// "30 days", with both ends on hover.
const daysKept = d => { const n = (ms(d.now) - deadFrom(d)) / DAY; return n > 29 ? 30 : Math.max(1, Math.floor(n)); };
const history = d => period(inDays(daysKept(d)), deadFrom(d), ms(d.now), "What dead weight counts, whatever the time shown");
function deadTile(d) {
  const w = d.dead_weight;
  if (!w) return null;
  const price = (first, resent) => rates ? usd(deadCost(first, resent)) : tokens(Math.round((first + resent) / 4)) + " tokens";
  // Tools without a call that aren't sure to be unused. A plugin older than 0.5.0 doesn't say.
  const u = w.unseen && (w.unseen.tools || w.unseen.part) ? w.unseen : null;
  const part = w.part || [], tools = n => num(n) + (n === 1 ? " tool" : " tools"), some = w.tools || part.length;
  const maybe = u ? [u.tools ? (some ? num(u.tools) + " more" : tools(u.tools)) + " had no call the plugin saw" : "", u.part ? tools(u.part) + " had none in some agents" : ""].filter(Boolean).join(", ") + ", and cost " + price(u.first_bytes, u.resent_bytes) + ". Codex and the model's provider can call a tool without the plugin seeing it, so " + ((u.tools || 0) + (u.part || 0) === 1 ? "it isn't" : "they aren't") + " in the sum." : null;
  if (!some) return tile("Dead weight", "None", ["no unused tools found in ", history(d)], maybe && about("dead weight", maybe));
  const fresh = d.groups.flatMap(g => g.rows).filter(r => r.new && r.idle).length;
  const first = w.first_bytes || 0, resent = w.resent_bytes || 0, each = size(w.bytes_per_request);
  const why = about("dead weight", w.tools ? [num(w.tools) + (w.tools === 1 ? " tool was" : " tools were") + " never used in ", history(d), ", but agents send their definitions with every request. No request carries all of them, so the size is an average."] : null,
    part.length ? tools(part.length) + (part.length === 1 ? " is" : " are") + " used in one agent, while others send a definition of their own for nothing. Only those definitions are in the sum." : null,
    fresh ? num(fresh) + (fresh === 1 ? " unused tool is" : " unused tools are") + " less than 7 days old and not counted." : null, maybe,
    rates ? "The cost is an estimate at API prices: 4 bytes per token, at the new input price the first time and the re-read price after that." : needPrices);
  const cost = first || resent, box = cost ? tile("Dead weight", price(first, resent), ["in ", history(d), ", about " + each + " in an average request"], why)
    : tile("Dead weight", each, "in an average request", why);
  if (!(w.list || []).length && !part.length) return box;
  const b = button("link twist", "dead", [w.tools ? num(w.tools) + (w.tools === 1 ? " unused tool" : " unused tools") : "", part.length ? (w.tools ? num(part.length) : tools(part.length) + " unused") + " in some agents" : ""].filter(Boolean).join(", "));
  b.setAttribute("aria-expanded", String(!!opened.dead));
  box.append(b);
  box.className += " opens";
  box.addEventListener("click", e => { if (!up(e, ".about,.when")) { opened.dead = !opened.dead; redraw(); } });
  return box;
}
// The unused tools, the most expensive first, among them those that only some agents don't use.
function deadList(d) {
  const w = opened.dead && d.dead_weight || {}, part = w.part || [], list = [...(w.list || []), ...part];
  if (!list.length) return null;
  const cost = r => rates ? deadCost(r.first_bytes, r.resent_bytes) : r.first_bytes + r.resent_bytes, max = Math.max(1e-9, ...list.map(cost));
  const t = table({ id: "dead", cls: "dead", label: "Dead weight", rows: list, by: "cost", limit: 15,
    name: { head: "Tool", of: r => r.name, notes: r => [el("span", "kind after", list.some(x => x !== r && x.name === r.name && x.server === r.server) ? r.key : r.server), part.includes(r) ? pill("unused " + (r.unused_in ? "in " + r.unused_in : "as " + r.key), "idle") : null] },
    cols: [
      { id: "cost", head: rates ? "Cost in 30 days" : "Tokens in 30 days", v: cost, show: r => barCell("", cost(r), max, rates ? usd(cost(r)) : tokens(Math.round(cost(r) / 4)), num(Math.round((r.first_bytes + r.resent_bytes) / 4)) + " tokens in " + num(r.chats) + (r.chats === 1 ? " chat" : " chats"), "idle") },
      { id: "size", head: "Per request", v: r => r.def_bytes, show: r => cell("", size(r.def_bytes)) },
      { id: "chats", head: "Chats", wide: true, v: r => r.chats, show: r => cell("wide", num(r.chats)) },
      { id: "used", head: "Last used", wide: true, v: r => r.last_used, show: r => cell("wide", r.last_used ? moment(r.last_used * 1000, shortDate, "The last call")
        : r.first_offered ? moment(r.first_offered * 1000, () => "never", "First offered then, and never called") : "never") },
    ] });
  return div("panel", div("head", el("h2", "", "Dead weight"), el("span", "sub", part.length ? "Definitions nobody used in " : "Tools nobody called in ", history(d))), t);
}
function tiles(d) {
  const t = d.totals, one = person && everyone(d).find(p => p.id === person), b = d.before || {}, none = noCalls(d);
  if (none) return div("tiles", savedTile(d), ...["Tool calls", "Results sent to the model", "Not approved"].map(name => tile(name, "No data", none.slice(8))));
  return div("tiles", savedTile(d), deadTile(d),
    tile("Tool calls", num(t.calls), ["in ", chatsText(d, t.tool_chats, t.tool_chats_max, t.chats, t.chats_max), " chats, " + num(t.errors) + " failed"], null, "", change(d, t.calls, b.calls, v => num(v) + " calls")),
    tile("Results sent to the model", size(t.bytes), t.calls ? size(Math.round(t.bytes / t.calls)) + " per call on average" : "", null, "", change(d, t.bytes, b.bytes, size)),
    tile("Not approved", num(t.denied), pct(t.denied, t.calls) + " of calls didn't run", null, "", change(d, t.denied, b.denied, v => num(v) + " calls")),
    rtkSeen(d) ? tile("rtk rewrote", pct(d.rtk.rewritten, d.rtk.rewritten + d.rtk.passed), ["of shell commands, saving ", worth(d.rtk.saved_tokens)])
      : (one ? [one] : d.people).some(reports) ? tile("rtk rewrote", "None", ["shell commands ", ...during(d)])
      : tile("rtk rewrote", "No reports", "from " + (one ? one.name : "any teammate") + (isPast(d) ? " by then" : " yet")));
}

// ---------- charts ----------

// The time a report is about. An answer from a plugin older than 0.5.0 doesn't say.
const windowOf = d => d.window ? [d.window.from * 1000, d.window.to * 1000] : liveEnds(d.win.span, ms(d.now));
// The zoomed time inside the range, or null for the whole range.
function zoomOf(d) {
  if (!zoom) return null;
  const [f0, f1] = windowOf(d), a = Math.max(f0, zoom[0]), b = Math.min(f1, zoom[1]);
  return b - a < HOUR || b - a >= f1 - f0 ? null : [a, b];
}
// A chart zooms to at least 3 hours.
function zoomTo(a, b) {
  const short = 3 - Math.round((b - a) / HOUR);
  if (short > 0) { a -= Math.floor(short / 2) * HOUR; b = a + 3 * HOUR; }
  zoom = [a, b];
  redraw();
}
function unzoom() { if (zoom) { zoom = null; redraw(); } }
// slots are a chart's bars: hours for up to two days, local days otherwise.
function slots(d) {
  const [a, b] = zoomOf(d) || windowOf(d), bars = [], hourly = b - a <= 49 * HOUR;
  // Hours that are still to come have no bar, but there is always one. Where a day starts at
  // half past an hour, today has none before that.
  const first = Math.ceil(a / HOUR) * HOUR, stop = Math.min(b, Math.max(hourEnd(ms(d.now)), first + HOUR));
  if (hourly) for (let t = first; t < stop; t += HOUR) bars.push({ start: t, end: t + HOUR });
  else for (let i = 0, t = a; t < b; t = midnight(a, ++i)) bars.push({ start: t, end: midnight(a, i + 1) });
  return { bars, hourly };
}
// fold adds rows of [unix seconds, value for each series] to the bars. An hour counts toward
// the bar it starts in, which is how the report counts.
function fold(bars, rows, width) {
  for (const b of bars) { b.vals = new Array(width).fill(0); b.total = 0; }
  for (const [t, ...vals] of rows) {
    const b = bars.find(x => t * 1000 >= x.start && t * 1000 < x.end);
    if (b) vals.forEach((v, i) => { b.vals[i] += v || 0; b.total += v || 0; });
  }
}
// The time a bar covers, in words: a whole day, or a date with both times. The one that
// isn't over says so.
function bucketName(d, b) {
  const now = ms(d.now), mins = Math.floor((now - b.start) / 6e4), open = b.start <= now && now < b.end;
  const soFar = !open ? "" : b.end - b.start > HOUR || mins < 1 ? ", so far" : ", so far, " + mins + (mins === 1 ? " minute in" : " minutes in");
  if (b.start === midnight(b.start) && b.end === midnight(b.start, 1)) return day(b.start) + soFar;
  // In the hour that comes twice when the clocks go back, only the zone tells which one it is.
  const zoned = new Date(b.start).getTimezoneOffset() !== new Date(b.end).getTimezoneOffset(), at = t => clock(t) + (zoned ? " " + zoneName(t) : "");
  return day(b.start) + ", " + at(b.start) + " to " + (sameDay(b.start, b.end) || b.end === midnight(b.start, 1) ? at(b.end) : longWhen(b.end)) + soFar;
}
// Round local times every so many minutes. An hour the clocks skip has none.
function hourTicks(a, b, every) {
  const out = [];
  for (let i = 0, day; (day = midnight(a, i)) < b; i++) {
    const d = new Date(day);
    for (let m = 0; m < 1440; m += every) {
      const t = new Date(d.getFullYear(), d.getMonth(), d.getDate(), 0, m);
      if (t >= a && t < b && t.getHours() * 60 + t.getMinutes() === m) out.push(t.getTime());
    }
  }
  return out;
}
// The labels of a time axis: round local hours, where they are in time and not under a bar,
// or a day under its bar. Phones hide the ones marked wide.
function axis(bars, hourly, now) {
  const n = bars.length, a = bars[0].start, b = bars[n - 1].end, steps = [1, 2, 3, 6, 12, 24], [most, phone] = hourly ? [8, 4] : [10, 5];
  const step = steps.find(k => n / k <= most) || 24, big = steps.find(k => k % step === 0 && n / k <= phone) || 24, row = div("xaxis");
  const add = (t, wide, text) => {
    const e = el("span", wide ? "wide" : "", text);
    e.style.left = (t - a) / (b - a) * 100 + "%";
    row.append(e);
  };
  if (hourly) for (const t of hourTicks(a, b, step * 60)) add(t, new Date(t).getHours() % big, t === midnight(t) ? shortDate(t) : clock(t));
  else bars.forEach((x, i) => {
    const k = n - 1 - i;
    if (k % step === 0) add((x.start + x.end) / 2, k % big, now >= x.start && now < x.end ? "Today" : n > 7 ? shortDate(x.start) : dayName(x.start));
  });
  return row;
}

// The charts on the page share their time axis, so what one points at shows in all.
let charts = [];
function point(t, by) {
  at = t == null ? null : { t, by };
  for (const c of charts) c.point(t);
}
// barChart draws stacked bars. o: id, label, bars, hourly, series [{id, name, color, dim}] from
// the bottom up, text(v) for a value, tick(v, step) for the axis, k to turn a value into the
// axis's unit, least (the smallest axis step), noun after a total, since, when the records
// began in ms, and sum(v), the text and the tooltip of a series' total for the legend.
function barChart(d, o) {
  const bars = o.bars, n = bars.length, a = bars[0].start, z = bars[n - 1].end, now = ms(d.now);
  // One series alone stands on the base line, with an axis of its own.
  const alone = o.series.findIndex(s => s.id === only[o.id]), val = (b, s) => alone < 0 || alone === s ? b.vals[s] : 0;
  const sum = b => alone < 0 ? b.total : b.vals[alone];
  const max = Math.max(o.least, ...bars.map(b => sum(b) * o.k));
  const step = niceStep(max, o.least), ticks = Math.ceil(max / step - 1e-9), top = ticks * step;
  const W = 1000, H = 170, X = t => (t - a) / (z - a) * W, pc = t => X(t) / 10 + "%";
  const plot = svg("svg", { viewBox: "0 0 " + W + " " + H, preserveAspectRatio: "none", "aria-hidden": "true" });
  const tip = div("tip"), brush = div("brush"), band = div("band");
  tip.hidden = brush.hidden = band.hidden = true;
  const area = div("area drag", band, plot), wrap = div("plot", area);
  for (let i = 1; i <= ticks; i++) {
    const y = H - i / ticks * H;
    plot.append(svg("line", { x1: 0, x2: W, y1: y, y2: y, stroke: "var(--grid)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
    const lab = el("span", "ylab", o.tick(i * step, step));
    lab.style.top = (y / H * 100) + "%";
    wrap.append(lab);
  }
  plot.append(svg("line", { x1: 0, x2: W, y1: H, y2: H, stroke: "var(--line)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
  // Hatched, so nobody takes a time before the records for one without use.
  const empty = b => o.since && b.end <= o.since, before = o.since ? "No data before " + (z - a <= 2 * DAY ? dayTime(o.since) : shortDate(o.since)) : "";
  // The bar in which they began has data, so the hatch ends before it.
  const begins = bars.find(b => !empty(b)), to = begins ? begins.start : z;
  if (o.since > a && to > a) {
    const part = (to - a) / (z - a), h = div("hatch", part > .2 ? el("span", "", before) : null);
    h.style.width = part * 100 + "%";
    area.append(h);
  }
  const drawn = [];
  for (const b of bars) {
    const slot = X(b.end) - X(b.start), width = Math.min(135, slot - Math.min(8, slot * .25)), x = X(b.start) + (slot - width) / 2;
    // The one that isn't over is lighter, because it still grows.
    const g = svg("g", { opacity: b.start <= now && now < b.end ? .5 : 1 }), all = sum(b) * o.k / top * H;
    let y = H;
    const rect = (s, h, height) => { const r = svg("rect", { x, y: y - height, width, height, fill: o.series[s].color, "fill-opacity": o.series[s].dim || 1 }); y -= h; g.append(r); drawn.push([r, o.series[s].id]); };
    // Any use at all is at least 2 px high. Then it's one color, the one with the most of it.
    if (all > 0 && all < 2) rect(b.vals.map((v, s) => val(b, s)).reduce((m, v, s, l) => v > l[m] ? s : m, 0), 2, 2);
    else b.vals.forEach((v, s) => { const h = val(b, s) * o.k / top * H; if (h > 0) rect(s, h, h > 4 && y - h > H - all + 1 ? h - 2 : h); });
    plot.append(g);
  }
  area.append(brush, tip);

  const total = b => empty(b) ? before : o.text(sum(b)) + (o.noun || ""), rows = b => o.series.map((s, i) => [s, val(b, i)]).filter(r => r[1]).reverse();
  wrap.tabIndex = 0;
  wrap.dataset.fk = "chart:" + o.id;
  // A slider, so a screen reader passes the arrow keys on and says the value.
  const start = bars.findIndex(b => b.start <= now && now < b.end), first = start < 0 ? n - 1 : start;
  for (const [k, v] of Object.entries({ role: "slider", "aria-label": o.label + ". The arrow keys read each bar, plus zooms in and 0 shows all of the time.", "aria-valuemin": 1, "aria-valuemax": n })) wrap.setAttribute(k, v);
  const say = i => {
    wrap.setAttribute("aria-valuenow", i + 1);
    wrap.setAttribute("aria-valuetext", [bucketName(d, bars[i]), total(bars[i]), ...rows(bars[i]).map(([s, v]) => s.name + " " + o.text(v))].join(", "));
  };
  say(first);
  let active = -1;
  const show = t => {
    const i = t == null ? -1 : bars.findIndex(b => t >= b.start && t < b.end);
    active = i;
    tip.hidden = band.hidden = i < 0;
    if (i < 0) return;
    const b = bars[i];
    say(i);
    band.style.left = pc(b.start);
    band.style.width = (X(b.end) - X(b.start)) / 10 + "%";
    tip.replaceChildren(el("strong", "", bucketName(d, b) + ": " + total(b)), ...rows(b).map(([s, v]) => div("", swatch(s), el("span", "", s.name), o.text(v))));
    // Beside the bar, on whichever side has room. A small chart has it above, off the bars.
    tip.style.left = "0";
    const w = area.clientWidth, small = w < 480, tw = tip.offsetWidth, x = (X(b.start) + X(b.end)) / 2 / W * w;
    tip.style.top = small ? -tip.offsetHeight - 6 + "px" : "0";
    tip.style.left = Math.max(0, small ? Math.min(w - tw, x - tw / 2) : x + 14 + tw > w ? x - 14 - tw : x + 14) + "px";
  };
  charts.push({ point: show });
  const over = e => {
    const r = area.getBoundingClientRect(), t = a + Math.max(0, Math.min(.99999, (e.clientX - r.left) / (r.width || 1))) * (z - a);
    return bars.findIndex(b => t < b.end);
  };
  const go = (i, by) => point(bars[i].start, by);
  // Dragging across the bars marks them, and letting go zooms into them.
  let from = -1, x0 = 0, dragged = false;
  area.addEventListener("pointerdown", e => {
    if (e.button) return;
    from = over(e); x0 = e.clientX; dragged = false; dragging = true;
    try { area.setPointerCapture(e.pointerId); } catch (err) {}
    go(from, "pointer");
  });
  area.addEventListener("pointermove", e => {
    // No button is down, so a menu took the end of the drag.
    if (from >= 0 && e.buttons === 0) return drop(e, false);
    if (rests(e)) return;
    const i = over(e);
    if (from >= 0 && Math.abs(e.clientX - x0) > 4) {
      dragged = true;
      brush.hidden = false;
      const [l, r] = [Math.min(from, i), Math.max(from, i)];
      brush.style.left = pc(bars[l].start);
      brush.style.width = (X(bars[r].end) - X(bars[l].start)) / 10 + "%";
    }
    go(i, "pointer");
  });
  const drop = (e, ok) => {
    const f = from, i = over(e), zooms = ok && dragged && f >= 0;
    from = -1; dragged = dragging = false; brush.hidden = true;
    if (zooms) zoomTo(bars[Math.min(f, i)].start, bars[Math.max(f, i)].end);
    else if (pending) redraw();
  };
  area.addEventListener("pointerup", e => drop(e, true));
  area.addEventListener("pointercancel", e => drop(e, false));
  area.addEventListener("pointerleave", e => { if (e.pointerType !== "touch" && from < 0) point(null); });
  area.addEventListener("dblclick", unzoom);
  // A redraw takes the focus away for a moment, and that isn't leaving.
  wrap.addEventListener("blur", () => { if (!rebuilding && wrap.isConnected) point(null); });
  wrap.addEventListener("keydown", e => {
    const by = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
    if (e.shiftKey && by) return; // that moves the time shown
    if (by) go(active < 0 ? (by > 0 ? 0 : n - 1) : Math.max(0, Math.min(n - 1, active + by)));
    else if (e.key === "Home") go(0);
    else if (e.key === "End") go(n - 1);
    else if (e.key === "Escape") point(null);
    else if (e.key === "+" || e.key === "=") {
      const c = active < 0 ? n >> 1 : active, half = n > 3 ? Math.max(1, n >> 2) : 0;
      zoomTo(bars[Math.max(0, c - half)].start, bars[Math.min(n - 1, c + half)].end);
    } else if (e.key === "0" || e.key === "-") unzoom();
    else return;
    e.preventDefault();
  });
  const totals = o.series.map((s, i) => bars.reduce((t, b) => t + b.vals[i], 0));
  // Pointing at a name in the legend dims the others. A click shows that one alone.
  const fade = id => { for (const [r, s] of drawn) r.setAttribute("opacity", id == null || id === s ? 1 : .2); };
  const legend = o.series.length < 2 ? null : div("legend", ...o.series.map((s, i) => {
    const [text, more] = o.sum ? o.sum(totals[i]) : [], b = button("", "series:" + o.id + ":" + s.id, swatch(s), s.name, text && el("b", "", text));
    if (more) hint(b, () => [more]);
    b.setAttribute("aria-pressed", String(i === alone));
    b.addEventListener("pointerenter", () => fade(s.id));
    b.addEventListener("pointerleave", () => fade());
    b.addEventListener("click", () => { only[o.id] = i === alone ? null : s.id; redraw(); });
    return b;
  }));
  const table = el("table", "", el("tr", "", el("th", "", o.hourly ? "Hour" : "Day"), ...o.series.map(s => el("th", "", s.name)), el("th", "", "Total")));
  for (const b of bars) if (b.total) table.append(el("tr", "", el("td", "", bucketName(d, b)), ...o.series.map((s, i) => el("td", "", o.text(b.vals[i]))), el("td", "", o.text(b.total))));
  if (bars.filter(b => b.total).length > 1) table.append(el("tr", "total", el("td", "", "Total"), ...totals.map(v => el("td", "", o.text(v))), el("td", "", o.text(totals.reduce((a, b) => a + b, 0)))));
  return [legend, wrap, axis(bars, o.hourly, now), disclose("table-" + o.id, "Show as a table", table)];
}
function swatch(s) {
  const i = el("i");
  i.style.background = s.color;
  i.style.opacity = s.dim || 1;
  return i;
}
// What a chart is zoomed to, with the way back, or that it can be zoomed.
function zoomNote(d, id) {
  if (!zoomOf(d)) return charts.length ? [] : [el("span", "sub", "Drag to zoom")];
  const { bars } = slots(d), reset = button("", "unzoom:" + id, "Reset zoom");
  reset.addEventListener("click", () => {
    unzoom();
    const c = document.querySelector('[data-fk="chart:' + id + '"]');
    if (c) c.focus({ preventScroll: true });
  });
  return [el("span", "sub", stretchName(bars[0].start, bars[bars.length - 1].end)), reset];
}
function niceStep(max, least) {
  const raw = max / 3, p = Math.pow(10, Math.floor(Math.log10(raw))), m = raw / p;
  return Math.max(least, (m <= 1 ? 1 : m <= 2 ? 2 : m <= 5 ? 5 : 10) * p);
}

function savedChart(d) {
  if (!d.saved || !(d.saved.hours || d.saved.bars)) return null;
  const { bars, hourly } = slots(d), unit = hourly ? "hour" : "day";
  if (d.saved.hours) fold(bars, d.saved.hours, 2);
  else {
    // An older plugin's day bars start at midnight in one UTC offset. Placing them by their
    // noon keeps each on its own day when the clocks change within the range.
    const noon = d.win.span === "day" ? 0 : 12 * 3600;
    fold(bars, d.saved.bars.map(b => [(typeof b.start === "string" ? ms(b.start) / 1000 : b.start) + noon, b.rtk_tokens, b.ctx_tokens]), 2);
  }
  if (!savedOf(d) && !d.people.some(reports) && !(isPast(d) && seen.has("saved"))) return null;
  seen.add("saved");
  const title = about("saved per " + unit,
    rates ? "Counts each token once, at Fair Share's average price for new input, like the low number in the Saved tile. Point at a bar for the tokens." + (isPast(d) ? " " + thisWeek(d) : "")
      : "Tokens rtk and context-mode kept out of requests, by their own count.", rates ? null : needPrices);
  if (!savedOf(d)) return div("panel", div("head", titled("h2", "Saved per " + unit, title)), el("p", "sub", ...(silence(d) ? [silence(d)] : ["Nothing saved ", ...during(d)]), "."));
  const series = [{ id: "rtk", name: "rtk", color: "var(--s3)" }, { id: "context-mode", name: "context-mode", color: "var(--s4)" }];
  const exact = v => v >= 1e6 ? +(v / 1e6).toFixed(2) + "M" : v >= 1e3 ? +(v / 1e3).toFixed(2) + "K" : num(v);
  return div("panel", div("head", titled("h2", "Saved per " + unit, title), div("row", ...zoomNote(d, "saved"))),
    ...barChart(d, { id: "saved", label: "Saved per " + unit, bars, hourly, series, since: d.saved_since ? d.saved_since * 1000 : 0,
      text: v => (rates ? usd(low(v)) + ", " : "") + tokens(v) + " tokens",
      sum: v => rates ? [usd(low(v)), tokens(v) + " tokens"] : [tokens(v) + " tokens"],
      tick: rates ? (v, step) => "$" + (step < 1 ? v.toFixed(2) : num(v)) : exact,
      k: rates ? rates.new_per_m / 1e6 : 1, least: rates ? 0.01 : 1 }));
}
// A zoomed stretch in words: its days, or its day and hours.
function stretchName(a, b) {
  const lastDay = midnight(b - 1);
  if (a === midnight(a) && b === midnight(b)) return a === lastDay ? day(a) : day(a) + " to " + day(lastDay);
  return longWhen(a) + " to " + (sameDay(a, b - 1) ? clock(b) : longWhen(b));
}
function chart(d) {
  const sent = !!d.sent_series && view === "sent", src = sent ? d.sent_series : d.series;
  const { bars, hourly } = slots(d), ids = src.groups, tools = ids.filter(id => !isCtx(id)).slice(0, HUES.length);
  for (const id of tools) tint(id, tools);
  // From the bottom up in the order of the colors, then context-mode, then the rest.
  const order = tools.sort((a, b) => tint(a) % HUES.length - tint(b) % HUES.length || tint(a) - tint(b)).concat(ids.filter(isCtx));
  const at = order.map(id => ids.indexOf(id));
  fold(bars, src.hours.map(([t, ...v]) => [t, ...at.map(i => v[i]), v.reduce((s, x, i) => at.includes(i) ? s : s + (x || 0), 0)]), order.length + 1);
  const series = order.map(id => isCtx(id) ? { id, name: groupName(d, id), color: "var(--s4)" }
    : { id, name: groupName(d, id), color: "var(" + HUES[tint(id) % HUES.length] + ")", dim: tint(id) < HUES.length ? 1 : .5 });
  if (bars.some(b => b.vals[order.length])) series.push({ id: "other", name: "Other", color: "var(--other)" });
  else for (const b of bars) b.vals.pop();
  const title = (sent ? "Sent to the model" : "Tool calls") + " per " + (hourly ? "hour" : "day"), since = d.data_since ? ms(d.data_since) : 0;
  if (isPast(d) && !d.totals.calls) return div("panel", div("head", el("h2", "", title)), el("p", "sub", ...(lacking(d, since) ? [lacking(d, since)] : ["No tool calls ", ...during(d)]), "."));
  const side = div("row", ...zoomNote(d, "main"));
  if (d.sent_series) {
    const seg = div("seg");
    for (const [v, name] of [["sent", "Sent to the model"], ["calls", "Calls"]]) {
      const b = button("", "view:" + v, name);
      b.setAttribute("aria-pressed", String((v === "sent") === sent));
      b.addEventListener("click", () => { view = v; redraw(); });
      seg.append(b);
    }
    side.append(seg);
  }
  return div("panel", div("head", el("h2", "", title), side),
    ...barChart(d, { id: "main", label: title, bars, hourly, series, text: sent ? size : num, tick: sent ? size : num, k: 1, least: 1, noun: sent ? "" : " calls", since }));
}
function disclose(id, title, ...body) {
  const s = el("summary", "", title), d = el("details", "table", s, ...body);
  s.dataset.fk = id;
  d.open = !!opened[id];
  d.addEventListener("toggle", () => { opened[id] = d.open; });
  return d;
}

// ---------- tables ----------

// A table that sorts by any column. o: id, cls, label, rows, by (the column it starts with),
// limit (how many rows show before "Show more"), and
//   name   { head, of(row) the name, notes(row) what stands behind it, link(row) a button in its place }
//   cols   { id, head, v(row) to sort by, show(row) a cell, wide if phones have no room for it }
//   kids   (row) the rows under one that opens. They can have some too
//   picked (row) whether it stands out
// On a phone every row opens, to show the columns that have no room.
function table(o) {
  const cols = [{ id: "name", head: o.name.head, v: o.name.of }, ...o.cols], narrow = narrowed.matches && o.cols.some(c => c.wide);
  const [by, dir] = Array.isArray(sorts[o.id]) && cols.some(c => c.id === sorts[o.id][0]) ? sorts[o.id] : [o.by, -1], key = cols.find(c => c.id === by).v;
  const order = (a, b) => { const x = key(a), y = key(b); return dir * (typeof x === "string" ? x.localeCompare(y) : (x || 0) - (y || 0)) || (b.bytes || 0) - (a.bytes || 0) || (b.def_bytes || 0) - (a.def_bytes || 0); };
  const t = div("list " + (o.cls || ""));
  t.setAttribute("role", "table");
  t.setAttribute("aria-label", o.label);
  const role = (e, r) => { e.setAttribute("role", r); return e; };
  t.append(role(line("th", ...cols.map(c => {
    const b = button("", "sort:" + o.id + ":" + c.id, c.head), h = role(cell((c.id === "name" ? "name" : "") + (c.wide ? " wide" : ""), b), "columnheader");
    if (c.id === by) h.setAttribute("aria-sort", dir > 0 ? "ascending" : "descending");
    b.addEventListener("click", () => {
      sorts[o.id] = [c.id, c.id === by ? -dir : c.id === "name" ? 1 : -1];
      try { localStorage.setItem(SORTS, JSON.stringify(sorts)); } catch (e) {}
      redraw();
    });
    return h;
  })), "row"));
  const add = (r, cls, path) => {
    const id = path + ":" + (r.key || r.id || o.name.of(r)), kids = o.kids ? o.kids(r) : null, opens = !!kids || narrow, name = o.name.of(r);
    // A search opens what it found something in: a server, or a tool by one of its full names.
    const open = opens && (!!opened[id] || !!(kids && query && (!cls || query.includes("__") && !hit(name)))), turn = () => { opened[id] = !opened[id]; redraw(); };
    let twist = null;
    if (opens) {
      twist = o.name.link ? button("twist", id) : button("twist", id, name);
      if (o.name.link) twist.setAttribute("aria-label", "More about " + name);
      twist.setAttribute("aria-expanded", String(open));
      twist.addEventListener("click", turn);
    }
    const cells = [cell("name", ...(o.name.kind ? listed(o.name.kind(r)) : []), twist, o.name.link ? o.name.link(r) : opens ? null : name, ...(o.name.notes ? o.name.notes(r, open) : [])), ...o.cols.map(c => {
      const e = c.show(r);
      if (e._hint) e.dataset.fk = "cell:" + id + ":" + c.id;
      return e;
    })];
    const row = role(line(cls + (opens ? " opens" : "") + (o.picked && o.picked(r) ? " picked" : ""), ...cells.map(c => role(c, "cell"))), "row");
    if (opens) row.addEventListener("click", e => { if (!up(e, narrowed.matches ? "button,.about,.when,.hinted" : "button,.about,.when")) turn(); });
    t.append(row);
    if (open && narrow) t.append(div("facts", ...o.cols.filter(c => c.wide).map(c => { const e = c.show(r); e.className = "fact"; return e.textContent ? div("fact", c.head, e) : null; })));
    if (open && kids) for (const k of [...kids].sort(order)) add(k, cls ? "child name-of" : "child", id);
  };
  const rows = [...o.rows].sort(order), cut = o.limit && !query && rows.length > o.limit ? o.limit : rows.length, all = !!opened["more:" + o.id];
  for (const r of all ? rows : rows.slice(0, cut)) add(r, "", o.id);
  // One stop for the Tab key in all cells with a tooltip. The arrow keys go on from there.
  const tips = [...t.querySelectorAll(".hinted")];
  tips.forEach((c, i) => c.setAttribute("tabindex", i ? "-1" : "0"));
  t.addEventListener("keydown", e => {
    const [y, x] = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] }[e.key] || [0, 0], c = up(e, ".hinted");
    if (!c || e.shiftKey || (!x && !y)) return;
    e.preventDefault();
    const lines = [...t.querySelectorAll(".grid")].map(l => [...l.children]);
    let i = lines.findIndex(l => l.includes(c)), j = lines[i].indexOf(c);
    for (i += y, j += x; lines[i] && lines[i][j]; i += y, j += x) if (tips.includes(lines[i][j])) return lines[i][j].focus();
  });
  if (cut === rows.length) return t;
  const more = button("link more", "more:" + o.id, all ? "Show fewer" : "Show " + (rows.length - cut) + " more");
  more.setAttribute("aria-expanded", String(all));
  more.addEventListener("click", () => { opened["more:" + o.id] = !all; redraw(); });
  return div("", t, more);
}
const childKinds = { skill: "skill", agent: "subagent", command: "command" };

// barCell draws an amount as a bar beside its text. more are the lines of its tooltip.
function barCell(cls, v, max, text, more, kind) {
  if (!v) return cell(cls);
  const fill = el("i"), c = cell(cls, div("amt", el("span", "bar " + (kind || ""), fill), el("span", "", text)));
  fill.style.width = Math.max(2, Math.min(100, v / max * 100)) + "%";
  const lines = listed(more).filter(Boolean);
  if (lines.length) { c.className += " hinted"; c.setAttribute("tabindex", "0"); hint(c, () => lines); }
  return c;
}
const most = (rows, k) => Math.max(1, ...rows.map(r => r[k] || 0));
const sentCell = (r, max) => barCell("", r.bytes, max, size(r.bytes), r.calls ? size(Math.round(r.bytes / r.calls)) + " per call on average" : "");
const failed = r => r.errors ? num(r.errors) + " (" + pct(r.errors, r.calls) + ")" : "";
// An older plugin sends no idle, so a tool without calls in the range counts as unused.
const isIdle = r => typeof r.idle === "boolean" ? r.idle : !r.calls;
function useNote(d, r) {
  if (typeof r.idle !== "boolean") return r.calls || d.window ? null : pill("dead weight", "idle");
  const fresh = r.unseen ? "new, no call seen" : "new, not used yet";
  if (r.new) return pill(r.first_offered ? moment(r.first_offered * 1000, () => fresh, "An agent first offered it") : fresh);
  if (r.unseen) return pill(r.last_used ? moment(r.last_used * 1000, t => "no call seen since " + shortDate(t), "The last call") : "no call seen");
  if (r.idle && d.window && r.last_used) return pill(moment(r.last_used * 1000, t => "not used since " + shortDate(t), "The last call"), "idle");
  if (r.idle && r.first_offered * 1000 > deadFrom(d) + DAY) return pill(moment(r.first_offered * 1000, t => "never used since " + shortDate(t), "An agent first offered it"), "idle");
  if (r.idle) return pill(["never used in ", history(d)], "idle");
  if (r.calls || !r.last_used) return null;
  return pill(moment(r.last_used * 1000, (t, now) => "last used " + daysAgo(t, now), "The last call"));
}
// The agents that send a used tool's definition for nothing, because they call it by another name.
function partNote(r) {
  if (r.idle || r.unseen) return null; // the row of one of the names, which says it itself
  return r.unused_in ? pill("unused in " + r.unused_in, "idle") : r.unseen_in ? pill("no call seen in " + r.unseen_in) : null;
}
// What agents paid in 30 days to send a definition, or null without prices or the numbers.
function carry(r) {
  const first = r.def_first_bytes ?? r.idle_first_bytes ?? 0, resent = r.def_resent_bytes ?? r.idle_resent_bytes ?? 0;
  return rates && (first || resent) ? deadCost(first, resent) : null;
}
function defCell(d, r, max) {
  // Before the plugin kept every hour of a chat, only the largest set of its tools is known.
  // A tool with two names has two definitions, and an agent sends one of them.
  const cost = carry(r), most = r.names || isPast(d) && d.window.from < (d.chats_exact_since || 0), each = (most ? "Up to " : "") + size(r.def_bytes) + " in each request", kind = isIdle(r) && !r.new && d.dead_weight ? "idle" : "def";
  if (cost == null) return barCell("wide", r.def_bytes, max.defs, size(r.def_bytes), each, kind);
  return barCell("wide", cost, max.cost, usd(cost), [each, "About " + usd(cost) + " in " + inDays(daysKept(d)) + ", at API prices"], kind);
}
// The columns of a plugin, server or built-in table.
function toolCols(d, rows, defs) {
  const max = { bytes: most(rows, "bytes"), defs: most(rows, "def_bytes"), cost: Math.max(1e-9, ...rows.map(r => carry(r) || 0)) }, priced = rows.some(r => carry(r) != null);
  return [
    { id: "sent", head: "Sent to the model", v: r => r.bytes, show: r => sentCell(r, max.bytes) },
    { id: "calls", head: "Calls", v: r => r.calls, show: r => cell("", num(r.calls)) },
    { id: "chats", head: "Chats", wide: true, v: r => r.chats, show: r => chatsCell(d, "wide", r) },
    { id: "defs", head: defs + (priced ? ", " + inDays(daysKept(d)) : ""), wide: true, v: r => priced ? carry(r) || 0 : r.def_bytes, show: r => defCell(d, r, max) },
    { id: "failed", head: "Failed", wide: true, v: r => r.errors, show: r => cell("wide", failed(r)) },
  ];
}
const denied = r => r.denied ? pill("not approved " + num(r.denied), "deny") : null;
const tokens = n => n >= 1e6 ? (n / 1e6).toFixed(1) + "M" : n >= 1e3 ? Math.round(n / 1e3) + "K" : num(n);
const rtkSeen = d => d.rtk.rewritten + d.rtk.passed > 0;

function groups(d) {
  const all = d.groups.filter(g => g.kind === "plugin" || g.kind === "mcp"), full = r => query.includes("__") ? [r.key, ...(r.names || []).map(n => n.key)] : [];
  const under = g => !query || hit(g.name) ? g.rows : g.rows.filter(r => hit(r.name, ...full(r)));
  // A server opens to its tools, and a tool with two names to those.
  const kids = r => r.rows ? under(r) : r.names ? r.names.map(n => ({ ...n, name: n.key })) : null;
  const list = all.filter(g => !query || hit(g.name) || under(g).length);
  if (!list.length) return null;
  // One agent can have two such tools, and an older plugin has a row for each name of a tool.
  const twice = new Set(all.flatMap(g => g.rows.filter(r => g.rows.some(x => x !== r && x.name === r.name && x.kind === r.kind))));
  // A closed row of a server that is used says what is unused in it.
  const spare = (g, open) => {
    const n = open || g.idle ? 0 : g.rows.filter(r => r.idle === true && !r.new).length;
    return n ? pill(num(n) + (n === 1 ? " unused tool" : " unused tools"), "idle") : null;
  };
  const t = table({ id: "groups", label: "Plugins and MCP servers", rows: list, by: "sent", kids, cols: toolCols(d, all, "Definitions"),
    name: { head: "Plugin or MCP server", of: g => g.name, kind: r => childKinds[r.kind] ? el("span", "kind", childKinds[r.kind]) : null,
      notes: (g, open) => [kinds[g.kind] ? pill(kinds[g.kind]) : null, g.agent ? el("span", "kind after", g.agent) : null, useNote(d, g), partNote(g), g.rows ? spare(g, open) : null, twice.has(g) ? el("span", "kind after", g.key) : null, denied(g)] } });
  const unused = d.dead_weight || d.window ? [] : list.filter(g => !g.calls && g.def_bytes);
  const waste = unused.reduce((s, g) => s + g.def_bytes, 0);
  return div("panel", div("head", titled("h2", "Plugins and MCP servers", about("plugins and MCP servers",
    "Sent to the model is the total size of its results. Point at it for the average.",
    "Chats counts the chats that called it, out of the chats whose agent offered its tools.",
    all.some(g => g.rows.some(r => r.names)) ? "Some agents put mcp__ before a tool's name and others don't. Such a tool has one row. Open it to see each name." : null,
    isPast(d) ? "Definitions is the size of its tool definitions, which go with every request. What they cost is known only for the last 30 days."
      : "Definitions is about what agents paid to send its tool definitions, which go with every request, whatever the time shown. Point at it for the size. Compare it with the calls.",
    unused.length ? unused.length + (unused.length === 1 ? " is" : " are") + " dead weight: offered but never called, adding " + size(waste) + " to each request." : null)),
    el("span", "sub", "Open a row to see its tools")), t);
}

function builtins(d) {
  const g = d.groups.find(x => x.kind === "builtin"), rows = g ? g.rows.filter(r => hit(r.name, r.agent)) : [];
  if (!rows.length) return null;
  return div("panel", div("head", el("h2", "", "Built-in tools"), el("span", "sub", "The agents' own tools, such as Bash or Read")),
    table({ id: "builtins", label: "Built-in tools", rows, by: "sent", cols: toolCols(d, g.rows, "Definition"),
      name: { head: "Tool", of: r => r.name, notes: r => [r.agent ? el("span", "kind after", r.agent) : null, useNote(d, r), denied(r)] } }));
}

function shell(d) {
  const rows = d.shell.filter(r => hit(r.name)), max = most(d.shell, "bytes");
  if (!rows.length) return null;
  return div("panel", div("head", titled("h2", "Shell commands", about("shell commands",
    "A command rtk rewrote shows here under the model's own name for it, such as git, because rtk rewrites it on the teammate's computer. The rtk panel counts those.",
    "Rows that start with rtk are commands the model wrote with rtk itself.")), el("span", "sub", "The first program each shell call ran")),
  table({ id: "shell", cls: "sh", label: "Shell commands", rows, by: "sent", limit: 20, name: { head: "Program", of: r => r.name }, cols: [
    { id: "sent", head: "Sent to the model", v: r => r.bytes, show: r => sentCell(r, max) },
    { id: "calls", head: "Calls", v: r => r.calls, show: r => cell("", num(r.calls)) },
    { id: "chats", head: "Chats", wide: true, v: r => r.chats, show: r => chatsCell(d, "wide", r) },
    { id: "failed", head: "Failed", wide: true, v: r => r.errors, show: r => cell("wide", failed(r)) }] }));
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
  const rows = c ? c.kinds.filter(k => hit(k.name, ctxNames[k.name])) : [];
  if (!rows.length) return null;
  return div("panel", div("head", titled("h2", "context-mode", about("context-mode", "Its calls show under Plugins and MCP servers. These numbers come from its own log on each computer, which the reporter that rtk uses sends too.")), el("span", "sub", "What it kept out of the model's context, on teammates' computers")),
    el("p", "lede", ...(rates && d.saved ? ["context-mode saved about ", worth(d.saved.ctx_tokens || 0, size(c.bytes_kept_out) + " kept out of the model's context")] : ["context-mode kept " + size(c.bytes_kept_out) + " out of the model's context"]),
      " in " + num(c.chats) + (c.chats === 1 ? " chat" : " chats") + ", by its own count."),
    table({ id: "ctx", cls: "short", label: "context-mode", rows, by: "kept", name: { head: "What", of: k => ctxNames[k.name] || k.name }, cols: [
      { id: "times", head: "Times", v: k => k.events, show: k => cell("", num(k.events)) },
      { id: "kept", head: "Kept out", v: k => k.bytes_kept_out, show: k => cell("", k.bytes_kept_out ? size(k.bytes_kept_out) : "") },
      { id: "returned", head: "Returned", wide: true, v: k => k.bytes_returned, show: k => cell("wide", k.bytes_returned ? size(k.bytes_returned) : "") }] }));
}

const reasons = [["prompt", "Said no"], ["auto", "Auto mode"], ["rule", "Rule"], ["hook", "Hook"]];
function notApproved(d) {
  const rows = d.denied.filter(x => hit(x.tool, x.detail)).map(x => ({ ...x, key: [x.group, x.tool, x.detail, x.agent].join(" ") }));
  if (!rows.length) return null;
  const t = table({ id: "denied", cls: "deny-list", label: "Not approved", rows, by: "total", limit: 15,
    name: { head: "Tool", of: x => x.tool, notes: x => [x.detail ? el("span", "kind after", x.detail) : null] }, cols: [
      { id: "agent", head: "Agent", v: x => x.agent, show: x => cell("", x.agent) },
      ...reasons.map(([k, l]) => ({ id: k, head: l, wide: true, v: x => x[k], show: x => cell("wide", x[k] ? num(x[k]) : "") })),
      { id: "total", head: "Total", v: x => x.total, show: x => cell("", num(x.total)) }] });
  return div("panel", div("head", titled("h2", "Not approved", about("not approved",
    "Said no: the person declined when the agent asked.",
    "Auto mode: Claude Code's auto mode classifier denied it.",
    "Rule: a permission rule or Codex approval setting denied it, or it needed a permission nobody granted.",
    "Hook: a hook blocked it, for example context-mode sending curl to its own tool.")), el("span", "sub", "Calls the agent asked for and didn't run")), t);
}

function rtkPanel(d) {
  // Who reports, and how to, is about now.
  const past = isPast(d), reporting = d.people.filter(past ? reports : p => p.rtk_report), silent = d.people.filter(p => p.known && !p.former && !p.rtk_report);
  const why = past ? null : about("rtk", reporting.length ? ["Last reports: ", ...reporting.flatMap((p, i) => [(i ? ", " : "") + p.name + " ", moment(p.rtk_report, ago, "The last report of " + p.name + "'s computer")]), "."] : null,
    silent.length ? "No reports from " + silent.map(p => p.name).join(", ") + "." : null, ...(silent.length || !reporting.length ? [whySetup, setupSteps()] : []));
  if (query && !d.rtk.programs.some(p => hit(p.name))) return null;
  if (!rtkSeen(d)) {
    return div("panel", div("head", titled("h2", "rtk", why)), el("p", "sub", ...((past || person) && silence(d) ? [silence(d), "."] : past || reporting.length ? ["rtk saw no shell commands ", ...during(d), "."] : ["No rtk reports yet."])));
  }
  const r = d.rtk, all = r.rewritten + r.passed;
  return div("panel", div("head", titled("h2", "rtk", why), el("span", "sub", "Shell commands rtk rewrote on teammates' computers")),
    el("p", "lede", "rtk rewrote " + num(r.rewritten) + " of " + num(all) + " shell commands (" + pct(r.rewritten, all) + ") in ", chatsText(d, r.chats, r.chats_max), (r.chats === 1 && !wide(1, r.chats_max) ? " chat" : " chats") + " and saved about ", worth(r.saved_tokens), ", by rtk's own count."),
    table({ id: "rtk", cls: "short", label: "rtk", rows: r.programs.filter(p => hit(p.name)), by: "rewritten", limit: 15, name: { head: "Program", of: p => p.name }, cols: [
      { id: "rewritten", head: "Rewritten", v: p => p.rewritten, show: p => cell("", num(p.rewritten)) },
      { id: "passed", head: "Passed through", v: p => p.passed, show: p => cell("", num(p.passed)) },
      { id: "share", head: "Rewritten share", wide: true, v: p => p.rewritten / (p.rewritten + p.passed), show: p => cell("wide", pct(p.rewritten, p.rewritten + p.passed)) }] }));
}
function mini(d, id, title, list, label) {
  const rows = (list || []).filter(r => hit(r.name));
  return rows.length ? div("panel", div("head", el("h2", "", title)), table({ id, cls: "mini", label: title, rows, by: "calls", limit: 15, name: { head: label, of: r => r.name }, cols: [
    { id: "calls", head: "Calls", v: r => r.calls, show: r => cell("", num(r.calls)) },
    { id: "chats", head: "Chats", v: r => r.chats, show: r => chatsCell(d, "", r) }] })) : null;
}
function extras(d) {
  const parts = [["skills", "Skills", d.skills, "Skill"], ["subagents", "Subagents", d.agents, "Type"], ["commands", "Slash commands", d.commands, "Command"]]
    .map(([id, title, list, label]) => orNothing(d, title, mini(d, id, title, list, label), "None used", noCalls(d))).filter(Boolean);
  return parts.length ? div("trio", ...parts) : null;
}

function savedCell(d, p, max) {
  if (!reports(p) && p.former) return cell("");
  if (!reports(p) && isPast(d)) return cell("", "no reports");
  if (!reports(p)) return cell("", "not set up ", about("setting up " + p.name, p.known ? null : "This key belongs to no Fair Share person. It can be one of the core's own API keys, or of someone who was removed.", whySetup, setupSteps()));
  const t = p.saved_tokens;
  return t ? barCell("", t, max, rates ? usd(low(t)) : tokens(t), tokens(t) + " tokens" + (rates ? ", " + usdRange(t) + " at API prices" : ""), "") : stopped(p) ? cell("wraps", lastReport(p)) : cell("", "0 tokens");
}
function people(d) {
  if (d.people.length < 2 && !person) return null;
  // Phones have room for two columns beside the name.
  const share = p => pct(Math.round(p.rtk_share * 1000), 1000), past = isPast(d);
  const has = !!d.saved, rows = everyone(d), max = most(rows, "saved_tokens"), ran = p => p.rtk_commands ?? (p.rtk_share ? 1 : d.window ? 0 : 1);
  const t = table({ id: "people", cls: "people " + (has ? "saved" : "quad"), label: "People", rows, by: has ? "saved" : "calls", picked: p => !!person && p.id === person,
    name: { head: "Person", of: p => p.name, notes: p => [p.former ? pill("removed") : null], link: p => {
      const b = button(p.id === person ? "current" : "", "person:" + p.id, p.name);
      b.setAttribute("aria-pressed", String(p.id === person));
      b.addEventListener("click", () => pickPerson(p.id === person ? "" : p.id));
      return b;
    } }, cols: [
      ...(has ? [{ id: "saved", head: "Saved", v: p => p.saved_tokens, show: p => savedCell(d, p, max) }] : []),
      { id: "calls", head: "Calls", v: p => p.calls, show: p => cell("", num(p.calls)) },
      { id: "chats", head: "Chats", wide: has, v: p => p.chats, show: p => chatsCell(d, has ? "wide" : "", p) },
      { id: "rtk", head: "rtk", wide: true, v: p => reports(p) && ran(p) ? p.rtk_share : -1,
        show: p => cell("wide", !reports(p) ? (p.former ? "" : "no reports") : !ran(p) ? "" : !p.rtk_report ? share(p) : moment(p.rtk_report, () => share(p), "The last report of this person's computer")) }] });
  const unnamed = d.people.some(p => !p.known && p.id);
  const why = has ? about("people", rates ? "Saved counts each token once, at Fair Share's average price for new input. Point at it for the tokens and the range." + (past ? " " + thisWeek(d) : "") : "Saved is the tokens rtk and context-mode kept out of requests. " + needPrices) : null;
  return div("panel", div("head", titled("h2", "People", why), el("span", "sub", person ? "Showing one person. Click the name again for everyone." : "Click a name to see only that person")), t,
    unnamed ? el("p", "note", "A key with no name belongs to no Fair Share person, for example one of the core's own API keys, or to someone who was removed.") : null);
}

function foot(d) {
  // About the plugin as it is now, also while the page shows the past.
  if (live) d = live;
  const h = d.health, bits = ["Read " + num(h.scanned) + " requests since ", h.started_at ? moment(h.started_at, brief, "The plugin started") : "the proxy started", "."];
  if (h.dropped) bits.push(" " + num(h.dropped) + " went uncounted while the plugin was busy.");
  if (h.failed) bits.push(" " + num(h.failed) + " couldn't be read", ...(h.last_error ? [", most recently", ...(h.last_error_at ? [" at ", moment(h.last_error_at, brief, "The last request it couldn't read")] : []), ": " + h.last_error] : []), ".");
  if (h.save_error) bits.push(...(h.save_error_at ? [" Saving the usage file has failed since ", moment(h.save_error_at, brief, "The first save that failed")] : [" Saving the usage file failed"]), ": " + h.save_error + ".");
  bits.push(" Keeps everything in " + h.data_file, ...(d.data_since ? [", starting ", moment(d.data_since, day, "The plugin began to count")] : []), ".");
  return el("p", "foot", ...bits);
}
if (findKey()) { recall(); show(true); }
</script>
</body>
</html>
`
