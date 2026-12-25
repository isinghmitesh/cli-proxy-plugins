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
#next{display:inline-flex;align-items:center;gap:6px;font-size:13px;color:var(--muted);white-space:nowrap}#next[hidden]{display:none}
#next svg{width:14px;height:14px;transform:rotate(-90deg)}#next circle{fill:none;stroke:var(--line);stroke-width:2.5}#next #ring{stroke:var(--accent)}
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
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,130px),1fr));gap:12px}
.tile{border-radius:12px;background:var(--panel);border:1px solid var(--line);padding:14px 16px}
.tile b{display:block;font-size:24px;letter-spacing:-.5px;line-height:1.25;margin:2px 0}
.tile h3{font-size:13px;font-weight:600;color:var(--muted)}.tile.big{grid-column:span 2}.tile.big b{font-size:28px}
.head{display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap;margin-bottom:10px}
.legend{gap:6px 14px}.legend span{display:inline-flex;align-items:center;gap:6px}.legend i,.tip i{display:inline-block;width:10px;height:10px;border-radius:3px}
.plot{position:relative;margin-top:12px;padding-right:44px;outline-offset:6px}.area{position:relative}.area.drag{cursor:crosshair;touch-action:pan-y;-webkit-user-select:none;user-select:none}
.brush{position:absolute;top:0;bottom:0;background:var(--accent);opacity:.16;border-radius:4px;pointer-events:none}
.plot svg{display:block;width:100%;height:170px;overflow:visible}
.ylab{position:absolute;right:0;width:38px;text-align:right;font-size:11px;line-height:1;color:var(--muted);transform:translateY(-50%);white-space:nowrap}
.xaxis{position:relative;height:16px;font-size:11px;color:var(--muted);margin:6px 44px 0 0}.xaxis span{position:absolute;transform:translateX(-50%);white-space:nowrap}
.tip{position:absolute;top:0;z-index:2;min-width:170px;max-width:260px;background:var(--ink);color:var(--panel);padding:8px 11px;border-radius:8px;font-size:12px;line-height:1.55;pointer-events:none}
.tip div{display:flex;align-items:center;gap:6px}.tip div span{flex:1}.tip strong{display:block;margin-bottom:2px}
.list{--cols:minmax(0,2.4fr) minmax(0,1.7fr) minmax(0,.7fr) minmax(0,.8fr) minmax(0,1.4fr) minmax(0,.8fr)}.short{--cols:minmax(0,2fr) repeat(4,minmax(0,1fr))}.mini{--cols:minmax(0,2fr) repeat(2,minmax(0,.7fr))}
.grid{display:grid;grid-template-columns:var(--cols);column-gap:14px}
.cell{padding:8px 0;border-top:1px solid var(--line);text-align:right;white-space:nowrap}
.cell.name{text-align:left;white-space:normal}
.th .cell{font-size:12px;color:var(--muted);font-weight:600;border-top:0;padding-top:0;white-space:normal;align-self:end}
.list summary{list-style:none}.list summary::-webkit-details-marker{display:none}
.list summary .name::before{content:"";display:inline-block;border:4px solid transparent;border-left:6px solid var(--muted);margin-right:7px;vertical-align:1px}
.list details[open]>summary .name::before{transform:rotate(90deg);transform-origin:3px 4px}
.child .cell{font-size:13px;color:var(--muted)}.child .cell.name{padding-left:20px;color:var(--ink)}
.pill{display:inline-block;background:var(--bg);color:var(--muted);padding:1px 7px;border-radius:6px;font-size:11.5px;font-weight:650;margin-left:7px;vertical-align:1px;white-space:nowrap}
.pill.idle{background:var(--notice);color:var(--warn)}.pill.deny{background:var(--deny-bg);color:var(--deny)}
.kind{font-size:12px;color:var(--muted);margin-right:6px}
.trio{display:grid;grid-template-columns:repeat(3,1fr);gap:16px}
.note{margin-top:10px}
.people .name button{border:0;background:none;padding:0;color:var(--accent);font-weight:600;text-align:left}
.people .current{color:var(--ink)}
table{border-collapse:collapse;font-size:12px;margin-top:8px;width:100%}th,td{text-align:right;padding:4px 8px;border-top:1px solid var(--line)}th:first-child,td:first-child{text-align:left}
details.table{margin-top:10px;overflow-x:auto}details.table td,details.table th{white-space:nowrap}details.table summary{font-size:13px;color:var(--accent)}
.foot{font-size:12px;color:var(--muted)}
.when{border-radius:3px}.when:hover,.when:focus-visible,.hinted:hover{cursor:help;text-decoration:underline dotted 1px;text-underline-offset:3px}.when:focus-visible{outline-offset:1px}
#hint{position:fixed;z-index:60;left:0;top:0;width:max-content;max-width:min(300px,calc(100vw - 16px));padding:8px 11px;border-radius:8px;background:var(--ink);color:var(--panel);font-size:12px;font-weight:400;line-height:1.5;letter-spacing:0;text-align:left;white-space:normal}
#hint[hidden]{display:none}#hint b,#hint span{display:block}#hint b{font-weight:600}#hint b+span,#hint span+span{opacity:.75}
.deny-list{--cols:minmax(0,2fr) minmax(0,1.1fr) repeat(5,minmax(0,.75fr))}.quad{--cols:minmax(0,2fr) repeat(3,minmax(0,.8fr))}.deny-list .kind{margin:0 0 0 7px}
.sh{--cols:minmax(0,2fr) minmax(0,1.7fr) repeat(3,minmax(0,.8fr))}.saved{--cols:minmax(0,1.6fr) minmax(0,1.7fr) repeat(3,minmax(0,.7fr))}
.lede{margin:2px 0 12px}
.amt{display:flex;align-items:center;justify-content:flex-end;gap:9px}.bar{display:block;flex:1;max-width:130px;height:7px;border-radius:99px;background:var(--grid);overflow:hidden}
.amt span:last-child{min-width:52px}
.bar i{display:block;height:100%;border-radius:99px;background:var(--s1)}.bar.def i{background:var(--other)}.bar.idle i{background:var(--s4)}.bar.saved i{background:var(--s3)}
.titled{display:flex;align-items:center;gap:4px}.titled .about{margin:-4px 0}
.about{position:relative;display:inline-flex;vertical-align:middle;font-size:13px;font-weight:400;letter-spacing:0;line-height:1.5}
.eye{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;padding:0;border:0;border-radius:50%;background:none;color:var(--muted)}
.eye:hover,.about.open .eye{color:var(--accent);background:var(--soft)}
.ic{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}
.pop{display:none;position:absolute;z-index:30;top:100%;left:-6px;margin-top:6px;width:max-content;max-width:min(360px,82vw);padding:11px 13px;border:1px solid var(--line);border-radius:12px;background:var(--panel);color:var(--ink);box-shadow:0 18px 44px -10px rgba(8,16,28,.35);text-align:left;white-space:normal}
.pop::before{content:"";position:absolute;left:0;right:0;top:-8px;height:8px}
.eye:focus-visible+.pop,.about.open .pop{display:block}@media(hover:hover){.about:hover .pop{display:block}}
.pop p+p,.pop p+ol{margin-top:7px}.pop ol{margin:0;padding-left:18px}
@media(max-width:900px){.trio{grid-template-columns:1fr}}
@media(max-width:640px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:16px}.version,#updated,#words{display:none}h1{font-size:22px}
.list,.short,.deny-list{--cols:minmax(0,2fr) repeat(2,minmax(0,1fr))}.wide{display:none}.tile b{font-size:20px}
.amt{flex-direction:column-reverse;align-items:flex-end;gap:3px}.bar{flex:none;width:100%}}
@media(forced-colors:active){.plot rect{fill:CanvasText}.bar i{background:CanvasText}}
</style>
</head>
<body>
<div class="wrap">
<header>
<div class="brand"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7.2 11.5C5.6 7.5 7 3.8 12 3.8s6.4 3.7 4.8 7.7" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"/><path d="M6.4 21a7 7 0 1 1 11.2 0z" fill="currentColor"/></svg>Pulls Weight <span class="version">v{{version}}</span></div>
<div class="row"><span id="updated"></span><span id="next" role="timer" tabindex="0" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words">Next refresh in </span><span id="left"></span></span></span><button id="refresh" type="button" hidden>Refresh</button></div>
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
<div id="hint" role="tooltip" hidden></div>
<script>
"use strict";
const $ = s => document.querySelector(s);
const SVG = "http://www.w3.org/2000/svg";
let key = "";
try { key = sessionStorage.getItem("pullsweight-key") || ""; } catch (e) {}
// A key typed into this page, and not the Management Center's.
let typed = !!key;
const RANGES = ["24h", "7d", "30d"];
let range = "24h";
try { range = localStorage.getItem("pullsweight-range") || "24h"; } catch (e) {}
if (!RANGES.includes(range)) range = "24h";
let person = "";
let names = null;
const opened = {};
const HOUR = 36e5, DAY = 864e5;
// The main chart shows bytes ("sent") or calls. zoom is the time it's zoomed to, [start, end] in ms.
let view = "sent", zoom = null;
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
const dates = [form({ weekday: "short", ...MD }), form({ weekday: "short", ...MD, year: "numeric" })];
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
const day = t => dates[new Date(ms(t)).getFullYear() === new Date(serverNow()).getFullYear() ? 0 : 1](t);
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
const ends = (from, to) => longWhen(from) + " to " + longWhen(to) + ", " + zoneName(to);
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
function showHint() {
  const box = $("#hint"), lines = hinted._hint(serverNow()).filter(Boolean), said = lines.join("|");
  if (box._said !== said) box.replaceChildren(...lines.map((s, i) => el(i || lines.length < 2 ? "span" : "b", "", s)));
  box._said = said;
  box.hidden = false;
  // Above its text, or below it when there is no room, and always inside the window.
  const r = hinted.getBoundingClientRect(), above = r.top - box.offsetHeight - 7;
  const most = document.documentElement.clientWidth - box.offsetWidth - 8;
  box.style.left = Math.max(8, Math.min(most, (r.left + r.right - box.offsetWidth) / 2)) + "px";
  box.style.top = (above >= 4 ? above : r.bottom + 7) + "px";
}
function openHint(e, by) {
  clearTimeout(hintTimer);
  if (e === hinted) return;
  closeHint();
  hinted = e;
  hintBy = by;
  // Inside an explanation, so pointing at the tooltip doesn't close that.
  (e.closest(".about") || document.body).append($("#hint"));
  showHint();
  if (by === "key") (described = document.activeElement).setAttribute("aria-describedby", "hint");
}
function closeHint() {
  clearTimeout(hintTimer);
  if (described) described.removeAttribute("aria-describedby");
  hinted = described = null;
  $("#hint").hidden = true;
}
// It shows at once on hover, on keyboard focus and on a tap. Leaving, Escape, scrolling
// and a tap elsewhere close it. The pointer can move onto it.
let keyed = false, tapped = null, mouseAt = "";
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
  if (e.pointerType === "touch" || (hinted && hintBy === "key" && rests(e))) return;
  const t = up(e, "[data-hint]");
  if (t) openHint(t, "mouse");
  else if (up(e, "#hint")) clearTimeout(hintTimer);
  else leaveHint();
});
document.documentElement.addEventListener("pointerleave", leaveHint);
document.addEventListener("pointerup", e => {
  // A tap on a button does what the button says, without a tooltip.
  if (e.pointerType !== "touch" || !tapped || up(e, "[data-hint]") !== tapped || tapped.tagName === "BUTTON") return;
  if (hinted === tapped) closeHint(); else openHint(tapped, "tap");
});
document.addEventListener("focusin", e => {
  const t = up(e, "[data-hint]") || (up(e, "button,summary") ? e.target.querySelector("[data-hint]") : null);
  if (keyed && t) openHint(t, "key");
});
document.addEventListener("focusout", () => { if (hinted && hintBy === "key") closeHint(); });
// Tab scrolls to the time it moves to, whose tooltip has to stay.
window.addEventListener("scroll", () => { if (hinted) { if (hintBy === "key") showHint(); else closeHint(); } }, true);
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
  w.pin = on => { opened[fk] = on; w.className = "about" + (on ? " open" : ""); w.place(); };
  w.addEventListener("pointerenter", w.place);
  b.addEventListener("focus", w.place);
  b.addEventListener("click", () => w.pin(!opened[fk]));
  b.addEventListener("keydown", e => { if (e.key === "Escape") { w.pin(false); b.blur(); } });
  return w;
}
document.addEventListener("pointerdown", e => {
  keyed = false;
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
  return r ? r.name : own;
}
const color = i => i < 0 ? "var(--other)" : "var(--s" + (i + 1) + ")";
// context-mode has the same color in every chart. The others take the rest in order.
function palette(ids) {
  const free = [0, 1, 2, 4, 5, 3];
  return ids.map(id => color(id.endsWith(":context-mode") ? 3 : free.shift()));
}
// "last 24 hours" with its exact ends. The last one is when the plugin answered.
const lastWords = d => period("last " + rangeLabel[d.range], windowOf(d)[0], ms(d.now), "What this page counts");
const rangeLabel = { "24h": "24 hours", "7d": "7 days", "30d": "30 days" };

// ---------- loading ----------

// A report is for one range and person, and good for 10 minutes. After that the
// page reads the one on screen again. Until then picking it draws the copy.
const EVERY = 6e5, RETRY = 6e4, COPY = "pullsweight-last", VERSION = "{{version}}";
// The reports read so far, by range and person, as { at: when it was read, data }.
let copies = {};
// busy is the report being read, again what a click during that read asked for,
// and due when the page reads by itself.
let busy = "", again = null, due = 0;
const picked = () => range + person;
// readAt is when the report on screen was read, by the browser's clock like due.
let readAt = 0;

// The three ranges for everyone also stay in the browser, for when the viewer
// comes back to the page. They go in the storage that holds the key, without it.
const shelf = () => typed ? sessionStorage : localStorage;
function keep() {
  const views = {};
  for (const r of RANGES) if (copies[r]) views[r] = copies[r];
  try { shelf().setItem(COPY, JSON.stringify({ version: VERSION, names, rates, views })); } catch (e) {}
}
function recall() {
  try {
    const c = JSON.parse(shelf().getItem(COPY));
    if (c.version !== VERSION) return;
    for (const r of RANGES) if (c.views[r] && c.views[r].at <= Date.now()) copies[r] = c.views[r];
    names = c.names;
    rates = c.rates;
  } catch (e) {}
}
function forget() {
  copies = {};
  try { sessionStorage.removeItem(COPY); } catch (e) {}
  try { localStorage.removeItem(COPY); } catch (e) {}
}

function signedIn(on) {
  $("#signin").hidden = on;
  $("#refresh").hidden = !on;
  if (!on) { last = null; $("#out").replaceChildren(); $("#updated").textContent = ""; }
}
function signOut(why) {
  key = ""; names = rates = again = null;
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
async function get(path) {
  const opts = { headers: { Authorization: "Bearer " + key } };
  try { opts.signal = AbortSignal.timeout(30000); } catch (e) {}
  return fetch(path, opts);
}

// show draws the picked report if the page has a copy, and reads it unless
// that copy is from the last 10 minutes.
function show(all) {
  const c = copies[picked()];
  if (c) draw(c);
  if (c && Date.now() - c.at < EVERY) tick(); else load(all);
}
function draw(c) {
  last = c.data;
  readAt = c.at;
  due = c.at + EVERY;
  drift = ms(last.now) - c.at;
  $("#msg").textContent = "";
  signedIn(true);
  redraw();
  $("#updated").replaceChildren("Updated ", timeOf(moment(c.at + drift, (t, now) => (sameDay(t, now) ? "" : shortDate(t) + ", ") + clock(t), "The page read this report")));
}
// Fair Share knows people's names and the prices. The core gives this plugin
// only a hash of each name, so the page sends the names to have them matched.
async function askFairShare() {
  try {
    const r = await get("/v0/management/fairshare/usage"), f = r.ok ? await r.json() : {};
    // 404 is a proxy without Fair Share. After any other error the last answer stands.
    if (r.ok || r.status === 404) {
      rates = priced(f.rates);
      names = (f.users || []).map(u => u.name).filter(Boolean);
    }
  } catch (e) {}
  names = names || [];
}
// readReport reads one report, or signs out and returns nothing.
async function readReport(range, person) {
  for (let again = false; ; again = true) {
    const [from, to] = spanOf(range, serverNow()), q = ["from=" + from / 1000, "to=" + to / 1000];
    // A plugin older than 0.5.0 goes by these two, and a newer one by from and to.
    q.push("range=" + range, "tz=" + (-new Date().getTimezoneOffset()));
    if (person) q.push("person=" + encodeURIComponent(person));
    for (const n of names) q.push("name=" + encodeURIComponent(n));
    const r = await get("/v0/management/pullsweight/report?" + q.join("&"));
    if (r.status === 401 || r.status === 403) { signOut("The proxy refused that management key."); return null; }
    if (!r.ok) throw new Error(await reasonOf(r));
    const data = await r.json(), at = Date.now();
    data.range = data.range || range;
    drift = ms(data.now) - at;
    // With the browser's clock behind, the time asked for was over already, and the report
    // of a time that is over leaves out what is about now. The clock is known now.
    if (again || !data.window || data.window.to * 1000 > ms(data.now)) return { at, data };
  }
}
// The plugin says what is wrong in a sentence.
async function reasonOf(r) {
  try { const e = (await r.json()).error; if (typeof e === "string" && e) return e; } catch (e) {}
  return "the proxy answered HTTP " + r.status;
}
// load reads the picked report. all asks Fair Share again too, which a pick doesn't need.
async function load(all) {
  // A click during a read loads again once it ends, with the new choice.
  if (busy) { again = all ? () => load(true) : again || show; tick(); return; }
  const which = range, who = person;
  busy = which + who;
  tick();
  try {
    if (all || !names) await askFairShare();
    const c = await readReport(which, who);
    if (!c) return;
    // The viewer may have picked another report meanwhile.
    if (busy === picked()) draw(c);
    copies[busy] = c;
    keep();
  } catch (e) {
    if (busy === picked()) {
      due = Date.now() + RETRY;
      $("#msg").replaceChildren("Couldn't load the usage report: " + e.message.replace(/\.$/, "") + ". Next try at ", timeOf(moment(due + drift, brief, "The page tries again")));
    }
  } finally {
    const next = again;
    busy = ""; again = null;
    if (next) next();
    tick();
  }
}
// tick counts down in the header and reads when it's time, once the tab is visible.
function tick() {
  if (due - Date.now() > EVERY) due = 0; // the computer's clock was set back
  const left = Math.max(0, due - Date.now()), s = Math.ceil(left / 1000), reading = busy === picked() || !!again;
  if (!left && !busy && key && !document.hidden) { load(true); return; }
  $("#next").hidden = !last;
  $("#words").hidden = reading;
  $("#left").textContent = reading ? "Refreshing..." : Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
  $("#ring").setAttribute("stroke-dasharray", left / EVERY * 100 + " 100");
  tickTimes();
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

// redraw draws the last report and puts keyboard focus back where it was.
function redraw() {
  const at = document.activeElement, fk = at && at.dataset && at.dataset.fk;
  render(last);
  if (fk) for (const n of document.querySelectorAll("[data-fk]")) if (n.dataset.fk === fk) { n.focus({ preventScroll: true }); break; }
  for (const w of document.querySelectorAll(".about.open")) w.place();
}
function render(d) {
  aboutId = 0;
  const parts = [controls(d)];
  if (!d.totals.chats) {
    parts.push(div("panel", el("h2", "", "No chats yet in the ", lastWords(d)),
      el("p", "sub", "The plugin counts a tool call when the agent sends its result back to the model, so the first numbers appear one tool call into the next chat.")));
  } else {
    parts.push(tiles(d), savedChart(d), chart(d), notApproved(d), groups(d), builtins(d), shell(d), rtkPanel(d), ctxPanel(d), extras(d));
  }
  parts.push(people(d), foot(d));
  $("#out").replaceChildren(...parts.filter(Boolean));
}

function controls(d) {
  const seg = div("seg");
  for (const r of RANGES) {
    const b = button("", "range:" + r, rangeLabel[r]);
    b.setAttribute("aria-pressed", String(r === d.range));
    hint(b, now => { const [from, to] = spanOf(r, now); return [ends(from, Math.min(to, now)), "The last " + rangeLabel[r]]; });
    b.addEventListener("click", () => { range = r; zoom = null; try { localStorage.setItem("pullsweight-range", r); } catch (e) {} show(); });
    seg.append(b);
  }
  const left = div("row", seg);
  if (d.people.length > 1 || person) {
    const sel = el("select");
    sel.setAttribute("aria-label", "Person");
    const opt = (v, t) => { const o = el("option", "", t); o.value = v; o.selected = v === person; return o; };
    sel.append(opt("", "Everyone"));
    for (const p of d.people) sel.append(opt(p.id, p.name));
    sel.addEventListener("change", () => { person = sel.value; show(); });
    left.append(sel);
  }
  const agents = d.clients.map(c => c.name + " " + num(c.chats)).join(", ");
  return div("row controls", left, agents ? el("span", "sub", "Chats by agent: " + agents) : null);
}

// ---------- dollars ----------

// A price that's missing or zero turns dollars off, so the page never shows $0 for it.
function priced(r) {
  const ok = r && [r.new_per_m, r.reread_per_m, r.rereads].every(v => typeof v === "number" && isFinite(v) && v >= 0);
  return ok && r.new_per_m > 0 && r.reread_per_m > 0 ? r : null;
}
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
const reports = p => p.saved_tokens != null || !!p.rtk_report;
const setupSteps = () => el("ol", "",
  el("li", "", "Install sqlite3 if the computer doesn't have it."),
  el("li", "", "Run the setup command of Fair Share 0.12.0 or newer. Run it again if that was before both plugins were on this proxy."),
  el("li", "", "Use Claude Code. After each turn a reporter sends rtk's and context-mode's own counts."),
  el("li", "", "If nothing arrives, ~/.config/pullsweight/report.log on that computer says what each run sent."));
const whySetup = "rtk and context-mode run on each teammate's computer, where the proxy can't see what they save. To send their counts here:";

// ---------- tiles ----------

function tile(title, value, note, ab, cls) {
  return div("tile " + (cls || ""), ab ? titled("h3", title, ab) : el("h3", "", title), el("b", "", value), el("p", "sub", ...listed(note)));
}
function savedTile(d) {
  if (!d.saved) return null;
  const t = (d.saved.rtk_tokens || 0) + (d.saved.ctx_tokens || 0), one = d.people.find(p => person && p.id === person);
  const pool = one ? [one] : d.people.filter(p => p.known || reports(p)), sent = pool.filter(reports).length;
  if (!t && !sent) return tile("Saved", "No reports", "from " + (one ? one.name : "anyone") + " yet", about("saved", whySetup, setupSteps()), "big");
  const from = one ? "for " + one.name : "reports from " + sent + " of " + pool.length + (pool.length === 1 ? " person" : " people");
  if (!rates) return tile("Saved", tokens(t) + " tokens", from, about("saved", "Tokens rtk and context-mode kept out of requests, by their own count. context-mode counts everything it kept out, so this can be too high.", needPrices), "big");
  return tile("Saved, at API prices", usdRange(t), tokens(t) + " tokens, " + from,
    about("saved", "What these tokens would have cost at pay-per-token prices. The low number counts each token once. The high number adds the times agents would have sent it again. On a subscription this is use you avoided, not money back. context-mode counts everything it kept out, so this can be too high."), "big");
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
  if (!w.tools) return tile("Dead weight", "None", ["no unused tools found in ", history(d)]);
  const first = w.first_bytes || 0, resent = w.resent_bytes || 0, each = size(w.bytes_per_request);
  const why = about("dead weight", [num(w.tools) + (w.tools === 1 ? " tool was" : " tools were") + " never used in ", history(d), ", but agents send their definitions with every request."],
    rates ? "The cost is an estimate at API prices: 4 bytes per token, at the new input price the first time and the re-read price after that." : needPrices);
  if (!first && !resent) return tile("Dead weight", each, "added to each request", why);
  return tile("Dead weight", rates ? usd(deadCost(first, resent)) : tokens(Math.round((first + resent) / 4)) + " tokens", ["in ", history(d), ", adding " + each + " to each request"], why);
}
function tiles(d) {
  const t = d.totals;
  return div("tiles", savedTile(d), deadTile(d),
    tile("Tool calls", num(t.calls), "in " + num(t.tool_chats) + " of " + num(t.chats) + " chats, " + num(t.errors) + " failed"),
    tile("Results sent to the model", size(t.bytes), t.calls ? size(Math.round(t.bytes / t.calls)) + " per call on average" : ""),
    tile("Not approved", num(t.denied), pct(t.denied, t.calls) + " of calls didn't run"),
    rtkSeen(d) ? tile("rtk rewrote", pct(d.rtk.rewritten, d.rtk.rewritten + d.rtk.passed), "of shell commands, saving " + tokens(d.rtk.saved_tokens) + " tokens")
      : tile("rtk rewrote", "No reports", "from any teammate yet"));
}

// ---------- charts ----------

// The time a range covers now: 24 whole hours, or local days up to tonight. The page works
// it out, because only it knows the viewer's midnights.
const hourEnd = t => (Math.floor(t / HOUR) + 1) * HOUR;
function midnight(t, days = 0) {
  const d = new Date(t);
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + days).getTime();
}
const spanOf = (r, now) => r === "24h" ? [hourEnd(now) - DAY, hourEnd(now)] : [midnight(now, r === "7d" ? -6 : -29), midnight(now, 1)];
// The time a report is about. An answer from a plugin older than 0.5.0 doesn't say.
const windowOf = d => d.window ? [d.window.from * 1000, d.window.to * 1000] : spanOf(d.range, ms(d.now));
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
// slots are a chart's bars: hours for 24 hours or a zoom of up to two days, local days otherwise.
function slots(d, [a, b]) {
  const bars = [], hourly = d.range === "24h" || b - a <= 49 * HOUR;
  if (hourly) for (let t = Math.ceil(a / HOUR) * HOUR; t < Math.min(b, hourEnd(ms(d.now))); t += HOUR) bars.push({ start: t, end: t + HOUR });
  else for (let t = a; t < b;) {
    const e = new Date(t);
    e.setDate(e.getDate() + 1); e.setHours(0, 0, 0, 0);
    bars.push({ start: t, end: e.getTime() });
    t = e.getTime();
  }
  return { bars, hourly };
}
// fold adds rows of [unix seconds, value, ...] to the bars. An hour counts toward the
// bar it starts in, which is how the report counts. Values past width join the last one.
function fold(bars, rows, width) {
  for (const b of bars) { b.vals = new Array(width).fill(0); b.total = 0; }
  for (const row of rows) {
    const t = row[0] * 1000, b = bars.find(x => t >= x.start && t < x.end);
    if (!b) continue;
    row.slice(1).forEach((v, i) => { b.vals[Math.min(i, width - 1)] += v || 0; b.total += v || 0; });
  }
}
// The time a bar covers, in words: a whole day, or a date with both times. The one that
// isn't over says so.
function bucketName(d, b) {
  const now = ms(d.now), soFar = b.start <= now && now < b.end ? ", so far" : "";
  if (b.start === midnight(b.start) && b.end === midnight(b.start, 1)) return day(b.start) + soFar;
  // In the hour that comes twice when the clocks go back, only the zone tells which one it is.
  const zoned = new Date(b.start).getTimezoneOffset() !== new Date(b.end).getTimezoneOffset(), at = t => clock(t) + (zoned ? " " + zoneName(t) : "");
  return day(b.start) + ", " + at(b.start) + " to " + (sameDay(b.start, b.end) || b.end === midnight(b.start, 1) ? at(b.end) : longWhen(b.end)) + soFar;
}
const legend = series => series.length < 2 ? null : div("legend", ...series.map(s => { const i = el("i"); i.style.background = s.color; return el("span", "", i, s.name); }));

// Labels under every few bars. Phones hide the ones marked wide.
function axis(bars, hourly, now) {
  const n = bars.length, steps = [1, 2, 3, 6, 12, 24], [most, phone] = hourly ? [8, 4] : [10, 5];
  const step = steps.find(s => n / s <= most) || 24, big = steps.find(s => s % step === 0 && n / s <= phone) || 24;
  const row = div("xaxis");
  bars.forEach((b, i) => {
    const at = new Date(b.start), k = hourly ? at.getHours() : n - 1 - i;
    if (k % step) return;
    const s = el("span", k % big ? "wide" : "", hourly ? (k ? clock(b.start) : shortDate(b.start))
      : now >= b.start && now < b.end ? "Today" : n > 7 ? shortDate(b.start) : dayName(b.start));
    s.style.left = (i + 0.5) / n * 100 + "%";
    row.append(s);
  });
  return row;
}

// barChart draws stacked bars. o: id, label, bars, hourly, series [{name, color}], text(v) for
// a value, tick(v, step) for the axis, k to turn a value into the axis's unit, least (the
// smallest axis step), noun after a total, and zoom(start, end) with unzoom() if it zooms.
function barChart(d, o) {
  const bars = o.bars, n = bars.length;
  const max = Math.max(o.least, ...bars.map(b => b.total * o.k));
  const step = niceStep(max, o.least), ticks = Math.ceil(max / step - 1e-9), top = ticks * step;
  const W = 1000, H = 170, slot = W / n, width = Math.min(135, slot - Math.min(8, slot * 0.25));
  const plot = svg("svg", { viewBox: "0 0 " + W + " " + H, preserveAspectRatio: "none", "aria-hidden": "true" });
  const tip = div("tip"), brush = div("brush");
  tip.hidden = brush.hidden = true;
  const area = div("area" + (o.zoom ? " drag" : ""), plot, brush, tip), wrap = div("plot", area);
  for (let i = 1; i <= ticks; i++) {
    const y = H - i / ticks * H;
    plot.append(svg("line", { x1: 0, x2: W, y1: y, y2: y, stroke: "var(--grid)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
    const lab = el("span", "ylab", o.tick(i * step, step));
    lab.style.top = (y / H * 100) + "%";
    wrap.append(lab);
  }
  plot.append(svg("line", { x1: 0, x2: W, y1: H, y2: H, stroke: "var(--line)", "stroke-width": 1, "vector-effect": "non-scaling-stroke" }));
  bars.forEach((b, i) => {
    let y = H;
    b.vals.forEach((v, s) => {
      if (!v) return;
      const h = v * o.k / top * H, seg = Math.max(0, h - 2);
      y -= h;
      if (seg > 0) plot.append(svg("rect", { x: i * slot + (slot - width) / 2, y: y + 2, width, height: seg, fill: o.series[s].color }));
    });
  });
  wrap.tabIndex = 0;
  wrap.dataset.fk = "chart:" + o.id;
  wrap.setAttribute("role", "img");
  wrap.setAttribute("aria-label", o.label + ". Use the arrow keys to read each bar." + (o.zoom ? " Press + to zoom in and 0 to see the whole range." : ""));
  let active = -1;
  const show = i => {
    active = i;
    tip.hidden = i < 0;
    if (i < 0) return;
    const b = bars[i], lines = [el("strong", "", bucketName(d, b) + ": " + o.text(b.total) + (o.noun || ""))];
    b.vals.forEach((v, s) => {
      if (!v) return;
      const sw = el("i"); sw.style.background = o.series[s].color;
      lines.push(div("", sw, el("span", "", o.series[s].name), o.text(v)));
    });
    tip.replaceChildren(...lines);
    // Beside the bar, on whichever side has room.
    tip.style.left = "0";
    const w = area.clientWidth, tw = tip.offsetWidth, x = (i + 0.5) / n * w;
    tip.style.left = Math.max(0, x + 14 + tw > w ? x - 14 - tw : x + 14) + "px";
  };
  const at = e => {
    const r = area.getBoundingClientRect();
    return Math.max(0, Math.min(n - 1, Math.floor((e.clientX - r.left) / (r.width || 1) * n)));
  };
  // Dragging across the bars marks them, and letting go zooms into them.
  let from = -1, x0 = 0, dragged = false;
  area.addEventListener("pointerdown", e => {
    if (e.button) return;
    from = at(e); x0 = e.clientX; dragged = false;
    if (o.zoom) try { area.setPointerCapture(e.pointerId); } catch (err) {}
    show(from);
  });
  area.addEventListener("pointermove", e => {
    const i = at(e);
    if (o.zoom && from >= 0 && Math.abs(e.clientX - x0) > 4) {
      dragged = true;
      brush.hidden = false;
      brush.style.left = Math.min(from, i) / n * 100 + "%";
      brush.style.width = (Math.abs(i - from) + 1) / n * 100 + "%";
    }
    show(i);
  });
  const drop = (e, ok) => {
    const a = from, i = at(e), go = ok && dragged && a >= 0;
    from = -1; dragged = false; brush.hidden = true;
    if (go) o.zoom(bars[Math.min(a, i)].start, bars[Math.max(a, i)].end);
  };
  area.addEventListener("pointerup", e => drop(e, true));
  area.addEventListener("pointercancel", e => drop(e, false));
  area.addEventListener("pointerleave", e => { if (e.pointerType !== "touch" && from < 0) show(-1); });
  if (o.unzoom) area.addEventListener("dblclick", o.unzoom);
  wrap.addEventListener("blur", () => show(-1));
  wrap.addEventListener("keydown", e => {
    if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
      e.preventDefault();
      show(active < 0 ? (e.key === "ArrowRight" ? 0 : n - 1) : Math.max(0, Math.min(n - 1, active + (e.key === "ArrowRight" ? 1 : -1))));
    } else if (e.key === "Escape") show(-1);
    else if (o.zoom && (e.key === "+" || e.key === "=")) {
      e.preventDefault();
      const c = active < 0 ? n >> 1 : active, half = n > 3 ? Math.max(1, n >> 2) : 0;
      o.zoom(bars[Math.max(0, c - half)].start, bars[Math.min(n - 1, c + half)].end);
    } else if (o.unzoom && (e.key === "0" || e.key === "-")) { e.preventDefault(); o.unzoom(); }
  });
  const table = el("table", "", el("tr", "", el("th", "", o.hourly ? "Hour" : "Day"), ...o.series.map(s => el("th", "", s.name)), el("th", "", "Total")));
  for (const b of bars) if (b.total) table.append(el("tr", "", el("td", "", bucketName(d, b)), ...o.series.map((s, i) => el("td", "", o.text(b.vals[i]))), el("td", "", o.text(b.total))));
  return [wrap, axis(bars, o.hourly, Date.parse(d.now)), disclose("table-" + o.id, "Show as a table", table)];
}
function niceStep(max, least) {
  const raw = max / 3, p = Math.pow(10, Math.floor(Math.log10(raw))), m = raw / p;
  return Math.max(least, (m <= 1 ? 1 : m <= 2 ? 2 : m <= 5 ? 5 : 10) * p);
}

function savedChart(d) {
  if (!d.saved || !(d.saved.hours || d.saved.bars)) return null;
  const { bars, hourly } = slots(d, windowOf(d)), unit = hourly ? "hour" : "day";
  if (d.saved.hours) fold(bars, d.saved.hours, 2);
  else {
    // An older plugin's day bars start at midnight in one UTC offset. Placing them by their
    // noon keeps each on its own day when the clocks change within the range.
    const noon = d.range === "24h" ? 0 : 12 * 3600;
    fold(bars, d.saved.bars.map(b => [(typeof b.start === "string" ? ms(b.start) / 1000 : b.start) + noon, b.rtk_tokens, b.ctx_tokens]), 2);
  }
  if (!bars.some(b => b.total)) return null;
  const series = [{ name: "rtk", color: color(2) }, { name: "context-mode", color: color(3) }];
  const exact = v => v >= 1e6 ? +(v / 1e6).toFixed(2) + "M" : v >= 1e3 ? +(v / 1e3).toFixed(2) + "K" : num(v);
  return div("panel", div("head", titled("h2", "Saved per " + unit, about("saved per " + unit,
    rates ? "Counts each token once, at Fair Share's average price for new input, like the low number in the Saved tile. Hover over a bar for the tokens."
      : "Tokens rtk and context-mode kept out of requests, by their own count.", rates ? null : needPrices)), legend(series)),
    ...barChart(d, { id: "saved", label: "Saved per " + unit, bars, hourly, series,
      text: v => (rates ? usd(low(v)) + ", " : "") + tokens(v) + " tokens",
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
  const win = zoomOf(d), { bars, hourly } = slots(d, win || windowOf(d)), ids = src.groups.slice(0, 6), colors = palette(ids);
  fold(bars, src.hours, ids.length + 1);
  const series = ids.map((id, i) => ({ name: groupName(d, id), color: colors[i] }));
  if (bars.some(b => b.vals[ids.length])) series.push({ name: "Other", color: color(-1) });
  const title = (sent ? "Sent to the model" : "Tool calls") + " per " + (hourly ? "hour" : "day");
  const unzoom = () => { if (zoom) { zoom = null; redraw(); } };
  const side = div("row");
  if (win) {
    const reset = button("", "unzoom", "Reset zoom");
    reset.addEventListener("click", () => {
      unzoom();
      const c = document.querySelector('[data-fk="chart:main"]');
      if (c) c.focus({ preventScroll: true });
    });
    side.append(el("span", "sub", stretchName(bars[0].start, bars[bars.length - 1].end)), reset);
  }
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
  return div("panel", div("head", el("h2", "", title), side), legend(series),
    ...barChart(d, { id: "main", label: title, bars, hourly, series, text: sent ? size : num, tick: sent ? size : num, k: 1, least: 1, noun: sent ? "" : " calls", zoom: zoomTo, unzoom }));
}
function disclose(id, title, ...body) {
  const d = el("details", "table", el("summary", "", title), ...body);
  d.open = !!opened[id];
  d.addEventListener("toggle", () => { opened[id] = d.open; });
  return d;
}

// ---------- tables ----------

const usedIn = r => r.offered ? num(r.chats) + " of " + num(r.offered) : num(r.chats);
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
const bySent = (a, b) => b.bytes - a.bytes || (b.def_bytes || 0) - (a.def_bytes || 0);
const sentCell = (r, max) => barCell("", r.bytes, max, size(r.bytes), r.calls ? size(Math.round(r.bytes / r.calls)) + " per call on average" : "");
const failed = r => r.errors ? num(r.errors) + " (" + pct(r.errors, r.calls) + ")" : "";
// An older plugin sends no idle, so a tool without calls in the range counts as unused.
const isIdle = r => typeof r.idle === "boolean" ? r.idle : !r.calls;
function useNote(d, r) {
  if (typeof r.idle !== "boolean") return r.calls ? null : pill("dead weight", "idle");
  if (r.idle) return pill(["never used in ", history(d)], "idle");
  if (r.calls || !r.last_used) return null;
  return pill(moment(r.last_used * 1000, (t, now) => "last used " + daysAgo(t, now), "The last call"));
}
function defCell(d, r, max) {
  const cost = r.idle && rates && (r.idle_first_bytes || r.idle_resent_bytes);
  return barCell("wide", r.def_bytes, max, size(r.def_bytes), size(r.def_bytes) + " in each request" +
    (cost ? ", about " + usd(deadCost(r.idle_first_bytes || 0, r.idle_resent_bytes || 0)) + " in " + stretchName(deadFrom(d), ms(d.now)) : ""), isIdle(r) ? "idle" : "def");
}
// toolCells are one row of a plugin, server or built-in table.
function toolCells(d, r, name, max) {
  return [name, sentCell(r, max.bytes), cell("", num(r.calls)), cell("wide", usedIn(r)), defCell(d, r, max.defs), cell("wide", failed(r))];
}
const toolHead = (name, defs) => line("th", cell("name", name), cell("", "Sent to the model"), cell("", "Calls"), cell("wide", "Chats"), cell("wide", defs), cell("wide", "Failed"));
const denied = r => r.denied ? pill("not approved " + num(r.denied), "deny") : null;
const tokens = n => n >= 1e6 ? (n / 1e6).toFixed(1) + "M" : n >= 1e3 ? Math.round(n / 1e3) + "K" : num(n);
const rtkSeen = d => d.rtk.rewritten + d.rtk.passed > 0;

function groups(d) {
  const list = d.groups.filter(g => g.kind === "plugin" || g.kind === "mcp").sort(bySent);
  if (!list.length) return null;
  const table = div("list", toolHead("Plugin or MCP server", "Definitions")), max = { bytes: most(list, "bytes"), defs: most(list, "def_bytes") };
  for (const g of list) {
    const det = el("details", "", untab(el("summary", "grid", ...toolCells(d, g, cell("name", g.name, pill(kinds[g.kind]), useNote(d, g), denied(g)), max))));
    det.open = !!opened[g.id];
    det.addEventListener("toggle", () => { opened[g.id] = det.open; });
    for (const r of [...g.rows].sort(bySent)) det.append(line("child", ...toolCells(d, r, cell("name", childKinds[r.kind] ? el("span", "kind", childKinds[r.kind]) : null, r.name, useNote(d, r), denied(r)), max)));
    table.append(det);
  }
  const unused = d.dead_weight ? [] : list.filter(g => !g.calls && g.def_bytes);
  const waste = unused.reduce((s, g) => s + g.def_bytes, 0);
  return div("panel", div("head", titled("h2", "Plugins and MCP servers", about("plugins and MCP servers",
    "Sent to the model is the total size of its results. Hover over it for the average.",
    "Chats counts the chats that called it, out of the chats whose agent offered its tools.",
    "Definitions is the size of its tool definitions, which the agent sends with every request.",
    unused.length ? unused.length + (unused.length === 1 ? " is" : " are") + " dead weight: offered but never called, adding " + size(waste) + " to each request." : null)),
    el("span", "sub", "Open a row to see its tools")), table);
}

function builtins(d) {
  const g = d.groups.find(x => x.kind === "builtin");
  if (!g) return null;
  const table = div("list", toolHead("Tool", "Definition")), max = { bytes: most(g.rows, "bytes"), defs: most(g.rows, "def_bytes") };
  for (const r of [...g.rows].sort(bySent)) table.append(line("", ...toolCells(d, r, cell("name", r.name, useNote(d, r), denied(r)), max)));
  return div("panel", div("head", el("h2", "", "Built-in tools"), el("span", "sub", "The agents' own tools, such as Bash or Read")), table);
}

function shell(d) {
  if (!d.shell.length) return null;
  const list = [...d.shell].sort(bySent), max = most(list, "bytes");
  const row = r => line("", cell("name", r.name), sentCell(r, max), cell("", num(r.calls)), cell("wide", num(r.chats)), cell("wide", failed(r)));
  const table = div("list sh", line("th", cell("name", "Program"), cell("", "Sent to the model"), cell("", "Calls"), cell("wide", "Chats"), cell("wide", "Failed")), ...list.slice(0, 20).map(row));
  const panel = div("panel", div("head", titled("h2", "Shell commands", about("shell commands",
    "A command rtk rewrote shows here under the model's own name for it, such as git, because rtk rewrites it on the teammate's computer. The rtk panel counts those.",
    "Rows that start with rtk are commands the model wrote with rtk itself.")), el("span", "sub", "The first program each shell call ran")), table);
  if (list.length > 20) panel.append(disclose("more-shell", "Show " + (list.length - 20) + " more", div("list sh", ...list.slice(20).map(row))));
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
  return div("panel", div("head", titled("h2", "context-mode", about("context-mode", "Its calls show under Plugins and MCP servers. These numbers come from its own log on each computer, which the reporter that rtk uses sends too.")), el("span", "sub", "What it kept out of the model's context, on teammates' computers")),
    el("p", "lede", "context-mode kept " + size(c.bytes_kept_out) + " out of the model's context in " + num(c.chats) + (c.chats === 1 ? " chat" : " chats") + ", by its own count."),
    div("list short", line("th", cell("name", "What"), cell("", "Times"), cell("", "Kept out"), cell("wide", "Returned")), ...c.kinds.map(row)));
}

const reasons = [["prompt", "Said no"], ["auto", "Auto mode"], ["rule", "Rule"], ["hook", "Hook"]];
function notApproved(d) {
  if (!d.denied.length) return null;
  const row = x => line("", cell("name", x.tool, x.detail ? el("span", "kind", x.detail) : null), cell("", x.agent),
    ...reasons.map(([k]) => cell("wide", x[k] ? num(x[k]) : "")), cell("", num(x.total)));
  const table = div("list deny-list", line("th", cell("name", "Tool"), cell("", "Agent"), ...reasons.map(([, l]) => cell("wide", l)), cell("", "Total")),
    ...d.denied.slice(0, 15).map(row));
  const panel = div("panel", div("head", titled("h2", "Not approved", about("not approved",
    "Said no: the person declined when the agent asked.",
    "Auto mode: Claude Code's auto mode classifier denied it.",
    "Rule: a permission rule or Codex approval setting denied it, or it needed a permission nobody granted.",
    "Hook: a hook blocked it, for example context-mode sending curl to its own tool.")), el("span", "sub", "Calls the agent asked for and didn't run")), table);
  if (d.denied.length > 15) panel.append(disclose("more-denied", "Show " + (d.denied.length - 15) + " more", div("list deny-list", ...d.denied.slice(15).map(row))));
  return panel;
}

function rtkPanel(d) {
  const reporting = d.people.filter(p => p.rtk_report), silent = d.people.filter(p => p.known && !p.rtk_report);
  const why = about("rtk", reporting.length ? ["Last reports: ", ...reporting.flatMap((p, i) => [(i ? ", " : "") + p.name + " ", moment(p.rtk_report, ago, "The last report of " + p.name + "'s computer")]), "."] : null,
    silent.length ? "No reports from " + silent.map(p => p.name).join(", ") + "." : null, ...(silent.length || !reporting.length ? [whySetup, setupSteps()] : []));
  if (!rtkSeen(d)) {
    return div("panel", div("head", titled("h2", "rtk", why)), el("p", "sub", ...(reporting.length ? ["No rtk reports in the ", lastWords(d), "."] : ["No rtk reports yet."])));
  }
  const r = d.rtk, all = r.rewritten + r.passed;
  const row = p => line("", cell("name", p.name), cell("", num(p.rewritten)), cell("", num(p.passed)), cell("wide", pct(p.rewritten, p.rewritten + p.passed)));
  const table = div("list short", line("th", cell("name", "Program"), cell("", "Rewritten"), cell("", "Passed through"), cell("wide", "Rewritten share")),
    ...r.programs.slice(0, 15).map(row));
  const panel = div("panel", div("head", titled("h2", "rtk", why), el("span", "sub", "Shell commands rtk rewrote on teammates' computers")),
    el("p", "lede", "rtk rewrote " + num(r.rewritten) + " of " + num(all) + " shell commands (" + pct(r.rewritten, all) + ") in " + num(r.chats) + (r.chats === 1 ? " chat" : " chats") + " and saved about " + tokens(r.saved_tokens) + " tokens, by rtk's own count."), table);
  if (r.programs.length > 15) panel.append(disclose("more-rtk", "Show " + (r.programs.length - 15) + " more", div("list short", ...r.programs.slice(15).map(row))));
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

function savedCell(p, max) {
  if (!reports(p)) return cell("", "not set up ", about("setting up " + p.name, p.known ? null : "This key belongs to no Fair Share person, for example one of the core's own API keys.", whySetup, setupSteps()));
  const t = p.saved_tokens;
  return t ? barCell("", t, max, rates ? usd(low(t)) : tokens(t), tokens(t) + " tokens" + (rates ? ", " + usdRange(t) + " at API prices" : ""), "saved") : cell("", "0 tokens");
}
function people(d) {
  if (d.people.length < 2 && !person) return null;
  // Phones have room for two columns beside the name.
  const has = !!d.saved, max = most(d.people, "saved_tokens");
  const table = div("list people " + (has ? "saved" : "quad"), line("th", cell("name", "Person"), has ? cell("", "Saved") : null, cell("", "Calls"), cell(has ? "wide" : "", "Chats"), cell("wide", "rtk")));
  for (const p of d.people) {
    const b = button(p.id === person ? "current" : "", "person:" + p.id, p.name);
    b.addEventListener("click", () => { person = p.id === person ? "" : p.id; show(); });
    table.append(line("", cell("name", b), has ? savedCell(p, max) : null, cell("", num(p.calls)), cell(has ? "wide" : "", num(p.chats)), cell("wide", p.rtk_report ? moment(p.rtk_report, () => pct(Math.round(p.rtk_share * 1000), 1000), "The last report of this person's computer") : "no reports")));
  }
  const unnamed = d.people.some(p => !p.known && p.id);
  const why = has ? about("people", rates ? "Saved counts each token once, at Fair Share's average price for new input. Hover over it for the tokens and the range." : "Saved is the tokens rtk and context-mode kept out of requests. " + needPrices) : null;
  return div("panel", div("head", titled("h2", "People", why), el("span", "sub", person ? "Showing one person. Click the name again for everyone." : "Click a name to see only that person")), table,
    unnamed ? el("p", "note", "A key with no name belongs to no Fair Share person, for example one of the core's own API keys.") : null);
}

function foot(d) {
  const h = d.health, bits = ["Read " + num(h.scanned) + " requests since ", h.started_at ? moment(h.started_at, brief, "The plugin started") : "the proxy started", "."];
  if (h.dropped) bits.push(" " + num(h.dropped) + " went uncounted while the plugin was busy.");
  if (h.failed) bits.push(" " + num(h.failed) + " couldn't be read", ...(h.last_error ? [", most recently", ...(h.last_error_at ? [" at ", moment(h.last_error_at, brief, "The last request it couldn't read")] : []), ": " + h.last_error] : []), ".");
  if (h.save_error) bits.push(...(h.save_error_at ? [" Saving the usage file has failed since ", moment(h.save_error_at, brief, "The first save that failed")] : [" Saving the usage file failed"]), ": " + h.save_error + ".");
  bits.push(" Keeps everything in " + h.data_file, ...(d.data_since ? [", starting ", moment(d.data_since, day, "The plugin began to count")] : []), ". This page shows up to 30 days.");
  return el("p", "foot", ...bits);
}
if (findKey()) { recall(); show(true); }
</script>
</body>
</html>
`
