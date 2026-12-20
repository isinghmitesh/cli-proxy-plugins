package main

const statusPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Resets Next</title>
<style>
:root{color-scheme:light;--bg:#f4f6fa;--panel:#fff;--ink:#152439;--muted:#53657b;--line:#dbe2eb;--track:#e7edf5;--bar:#257de0;--accent:#1757ac;--soft:#ebf3ff;--warn:#8c440c;--notice:#fff3dc;--good:#11644a;--ok:#e4f6ed}
:root[data-theme=dark]{color-scheme:dark;--bg:#101620;--panel:#18202c;--ink:#f1f5fa;--muted:#aebdd0;--line:#354051;--track:#344257;--bar:#338ced;--accent:#94c7ff;--soft:#213a57;--warn:#ffca88;--notice:#402f21;--good:#92e6bd;--ok:#173c35}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.wrap{max-width:1160px;margin:auto;padding:24px 32px 48px}
[data-embedded] .wrap{padding-top:56px}
.empty{grid-column:2/-1}@media(max-width:800px){.empty{grid-column:1/-1}}
header,.row,.spread,.brand,.axis,.keys{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
header,.spread,.axis{justify-content:space-between}
header{border-bottom:1px solid var(--line);padding-bottom:16px;margin-bottom:24px}
.brand{font-weight:680;font-size:17px;gap:7px}.brand svg{color:var(--accent);width:23px;height:23px}
.version,#updated,.sub,.axis,.keys{font-size:13px;font-weight:400;color:var(--muted)}
h1,h2,h3,p{margin:0}h1{font-size:26px;letter-spacing:-.7px}h2{font-size:18px;letter-spacing:-.25px}h3{font-size:15px}
button,input{font:inherit;border:1px solid var(--line);border-radius:8px;background:var(--panel);color:var(--ink);padding:7px 14px}
button,summary{cursor:pointer;font-weight:600}button:hover,summary:hover{color:var(--accent)}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.signin{max-width:470px;margin:48px auto}.signin p{margin:6px 0 20px}.signin .row{margin-top:6px}.signin input{flex:1}.primary,.primary:hover{background:var(--ink);color:var(--panel)}
#msg:not(:empty),.alert{padding:11px 15px;margin:12px 0;border-radius:9px}.alert,.err{color:var(--warn);background:var(--notice)}
.panel,.signin{border-radius:14px;background:var(--panel);border:1px solid var(--line);padding:20px 22px}
main>section,main>details{margin-top:18px}
.now{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,370px),1fr));gap:14px;margin-top:14px}
.summary{display:flex;flex-direction:column;gap:6px}
.summary h2{color:var(--accent);font-size:15px}
.name{font-weight:680;font-size:clamp(18px,2vw,22px);line-height:1.3;letter-spacing:-.4px}
.summary>p{margin-bottom:10px}.event{margin-top:auto;padding:12px 14px;background:var(--soft);border-radius:9px}.event strong{display:block;margin-bottom:2px}
.pill{display:inline-flex;align-items:center;gap:6px;background:var(--soft);color:var(--accent);padding:3px 9px;border-radius:6px;font-size:12px;font-weight:650}
.on{color:var(--good);background:var(--ok)}.off{color:var(--warn);background:var(--notice)}.tier{background:var(--bg);color:var(--muted)}
.timeline{display:grid;grid-template-columns:minmax(160px,1.4fr) minmax(0,3fr) minmax(130px,1fr);column-gap:22px;align-items:center;margin-top:16px}
@media(min-width:601px){.timeline{grid-auto-flow:dense}.risk{grid-column:3}.track{grid-column:2}.axis.risk{justify-content:flex-end}}
.timeline>div:not(.axis){padding:10px 0}.timeline .axis{gap:0;font-size:12px}.axis span{flex:1;text-align:center}.axis span:first-child{text-align:left;flex:.5}.axis span:last-child{text-align:right;flex:.5}
.when{display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap}.when strong{font-size:13px}.risk{text-align:right}.risk b{font-size:16px}
.keys{gap:8px 16px;margin-top:6px}.keys span{display:inline-flex;gap:7px;align-items:center}
.keys i{display:inline-block;background:var(--bar);height:8px;width:20px;border-radius:0 3px 3px 0}
.keys .diamond{width:9px;height:9px;background:var(--ink);border-radius:1px;transform:rotate(45deg)}
.keys .tick,.keys .gate{background:none;border-left:2px solid var(--ink);height:14px;width:0;border-radius:0}.keys .gate{border-left:2px dashed var(--warn)}
.plot{position:relative;display:block;line-height:0;padding:3px 0}.plot svg{display:block;width:100%;height:24px;overflow:visible}
.plot:hover:after,.plot:focus:after{content:attr(aria-label);position:absolute;z-index:1;bottom:100%;left:0;max-width:100%;background:var(--ink);color:var(--panel);padding:7px 10px;border-radius:6px;font-size:12px;line-height:1.5;pointer-events:none}
.routing{display:grid;grid-template-columns:1fr 1fr;gap:12px 28px}.routing p{margin-top:5px}.routing .plot svg{height:10px}.routing .plot{margin:6px 0}
.accounts{margin-top:26px}.accounts h2{font-size:21px}.accounts .panel{margin-top:14px}.accounts h3{font-size:17px}
.acct{display:grid;grid-template-columns:1.12fr 1fr 1fr;gap:24px;padding:18px 0;border-top:1px solid var(--line);margin-top:12px}.acct+.acct{margin-top:0}.acct:last-child{padding-bottom:0}
.acct .row{gap:6px;margin:6px 0}.acct .sub+.sub{margin-top:3px}.acct .alert{grid-column:1/-1;margin:0;padding:8px 12px}
.win .spread{gap:4px}.win b{font-size:15px}.identity>b{font-size:15px}.held{color:var(--warn)}
.choice,.otherrow{display:grid;grid-template-columns:100px 100px 1fr 1.35fr;align-items:baseline;gap:14px;padding:12px 0;border-top:1px solid var(--line)}
.otherrow{grid-template-columns:1fr 2fr 1fr}.choice:last-child,.otherrow:last-child{padding-bottom:0}.choices h2,details[open]>summary{margin-bottom:12px}
summary{font-size:15px}details details{margin-top:12px}.choices summary{font-size:14px;color:var(--accent)}
@media(max-width:800px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:16px}.acct{grid-template-columns:1fr 1fr;gap:14px}.identity{grid-column:1/-1}.timeline{column-gap:12px;grid-template-columns:1fr 2fr 100px}.routing{grid-template-columns:1fr}.choice{grid-template-columns:80px 1fr 2fr;gap:5px}.choice>:last-child{grid-column:2/-1}}
@media(max-width:600px){header{margin-bottom:16px;gap:8px}header .row{gap:6px}.version{display:none}#updated{font-size:11px}h1{font-size:22px}.brand{font-size:15px}.brand svg{width:19px}button{padding:6px 10px}.timeline{grid-template-columns:1fr auto;gap:0 6px;margin-top:8px}.axis{display:none}.timeline>div:not(.axis){padding:0}.timeline .who{grid-column:1;grid-row:auto;padding-top:13px!important}.risk{grid-column:2;align-self:end}.risk b{font-size:14px}.risk .sub{display:none}.track{grid-column:1/-1;grid-row:auto;border-bottom:1px solid var(--line);padding:0 0 10px!important}.track:last-child{border-bottom:none;padding-bottom:0!important}.when .sub{font-size:12px}.acct{grid-template-columns:1fr}.choice{grid-template-columns:1fr 1fr}.choice>:nth-child(n+3){grid-column:1/-1}.otherrow{grid-template-columns:1fr auto;gap:4px}.otherrow>:nth-child(2){grid-row:2;grid-column:1/-1}.keys{font-size:12px}.summary .event{padding:10px}.routing .spread{gap:6px}}
@media(forced-colors:active){svg rect{fill:Highlight}svg line{stroke:CanvasText}svg path{fill:CanvasText}}
</style>
</head>
<body>
<div class="wrap">
<header>
<div class="brand"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12a8.5 8.5 0 1 0 2.5-6M3.5 3.5V8H8"/><path d="M12 7.5V12l3 2"/></svg>Resets Next <span class="version">v{{version}}</span></div>
<div class="row"><span id="updated"></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h1>See the next session</h1>
<p class="sub">Enter the management key to see which account gets the next session and why.</p>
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
const div = (cls,...kids) => el("div",cls,...kids);
const sub = (...kids) => div("sub",...kids);
const bold = text => el("b","",text);
const pill = (s,cls="") => el("span","pill "+cls,s);
const tier = x => x.tier ? pill("Tier "+x.tier,"tier") : null;
function disclose(cls, title, ...body) {
  const d = el("details",cls,el("summary","",title),...body);
  d.open = !!opened[cls];
  d.addEventListener("toggle", () => { opened[cls] = d.open; });
  return d;
}
const brands = {claude:"Claude",codex:"Codex",antigravity:"Antigravity",gemini:"Gemini",qwen:"Qwen",iflow:"iFlow",kimi:"Kimi",minimax:"MiniMax",xai:"xAI",vertex:"Vertex"};
const brand = p => brands[p] || p;
const all = p => [...p.places,...(p.not_offered || [])];
const clock = iso => new Date(iso).toLocaleString(undefined,{weekday:"short",hour:"2-digit",minute:"2-digit"});
function duration(ms) {
  const m = Math.max(0,Math.round(ms/60000));
  if (m >= 1440) return Math.floor(m/1440)+"d "+Math.floor(m%1440/60)+"h";
  if (m >= 60) return Math.floor(m/60)+"h "+m%60+"m";
  return m ? m+"m" : "under 1m";
}
const until = (iso,now) => duration(Date.parse(iso)-now);
function ago(iso,now) {
  const ms = Math.max(0,now-Date.parse(iso));
  return (ms<60000 ? Math.floor(ms/1000)+"s" : duration(ms))+" ago";
}
const pct = n => Math.max(0,Math.min(100,n))+"%";
function svg(tag,attrs) {
  const s = document.createElementNS("http://www.w3.org/2000/svg",tag);
  for (const [key,val] of Object.entries(attrs)) s.setAttribute(key,val);
  return s;
}
function plot(label,...marks) {
  const chart = div("plot");
  chart.setAttribute("tabindex","0");
  chart.setAttribute("role","img");
  chart.setAttribute("aria-label",label);
  const s = svg("svg",{"aria-hidden":"true",width:"100%"});
  s.append(...marks);
  chart.append(s);
  return chart;
}
const bar = (width,fill="var(--bar)",y=7,height=10) => svg("rect",{x:0,y,width:pct(width),height,rx:3,fill});
const line = (x,stroke,width=1,dash="none") => svg("line",{x1:pct(x),x2:pct(x),y1:2,y2:22,stroke,"stroke-width":width,"stroke-dasharray":dash});
const keys = (...items) => div("keys",...items.map(([cls,label])=>el("span","",el("i",cls),label)));
function selected(p,d) {
  if (d.stale || (d.routing.read && !d.routing.session_affinity)) return null;
  return p.next && p.places.find(x=>x.id===p.next);
}
function reason(x,p,d,now) {
  if (p.places.length===1) return "The core has only one available account.";
  if (x.group==="held back") return "Every account is held back. This one frees up first.";
  if (x.group==="no data") return "The other accounts are held back. This account has no quota reading.";
  if (x.tie_group) return "The weekly resets fall within "+d.rules.tie_hours+" hours of each other. The 5-hour reset breaks the tie.";
  if (!x.week?.running) return "No weekly window is running. The 5-hour reset and account order decide.";
  return "Its week resets first among ready accounts, in "+until(x.week.resets_at,now)+".";
}
function summary(p,d,now) {
  const x = selected(p,d), card = el("article","summary panel",el("h2","",brand(p.provider)));
  if (!x) {
    const why = !p.places.length ? "No available accounts." : d.stale ? "The last account list is too old." : d.routing.read && !d.routing.session_affinity ? "Session affinity is off." : "No account has a quota reading yet.";
    card.append(div("name",p.places.length===1 ? p.places[0].label : "The core decides"),sub(why));
    return card;
  }
  card.append(div("name",x.label),el("p","",reason(x,p,d,now)));
  const e = p.projected_switch;
  if (e) {
    const label = id => p.places.find(a=>a.id===id)?.label || id;
    const subject = e.account===x.id ? "This account" : label(e.account);
    const cause = e.gate ? subject+" reaches the "+e.gate+"% "+e.window+" gate." : "The "+e.window+" window resets for "+(e.account===x.id ? "this account" : subject)+".";
    card.append(div("event",el("strong","","In about "+until(e.at,now)+" · "+clock(e.at)),cause+" New sessions would go to ",bold(label(e.to)),"."));
  } else {
    const measured = [x.week,x.five_hour].some(w=>w?.projected_unused_percent!=null);
    let why = measured ? "No switch expected before the known windows reset." : "Not enough usage or reset data to predict a switch.";
    if (p.places.length<2) why = "No other account is available to switch to.";
    card.append(div("event",why));
  }
  return card;
}
function timeline(providers,now) {
  const rows = providers.flatMap(p=>all(p).map(a=>({...a,provider:p.provider}))).filter(a=>a.week?.running||a.five_hour?.running);
  if (!rows.length) return null;
  const deadline = x => x.week?.running ? Date.parse(x.week.resets_at) : Infinity;
  rows.sort((a,b)=>deadline(a)-deadline(b));
  const grid = div("timeline",div("axis","Account"),div("axis",...["Now","1d","2d","3d","4d","5d","6d","7d"].map(t=>el("span","",t))),div("axis risk","At weekly reset"));
  const pos = t => (Date.parse(t)-now)/6048e5*100;
  for (const x of rows) {
    const w = x.week, s = x.five_hour;
    const end = w?.running ? "Week ends "+clock(w.resets_at) : "No weekly reset time";
    const short = s?.running ? "5-hour reset "+clock(s.resets_at) : "";
    const marks = Array.from({length:8},(_,i)=>line(i*100/7,i?"var(--line)":"var(--ink)"));
    if (w?.running) marks.push(bar(pos(w.resets_at)));
    if (s?.running) {
      const m = svg("svg",{x:pct(pos(s.resets_at)),y:12,width:1,height:1,overflow:"visible"});
      m.append(svg("path",{d:"M0 -7 L7 0 0 7 -7 0Z",fill:"var(--ink)",stroke:"var(--panel)","stroke-width":2}));
      marks.push(m);
    }
    const unused = w?.projected_unused_percent;
    const risk = unused==null ? "No estimate" : unused+"% unused";
    grid.append(div("who",bold(x.label),sub(brand(x.provider)+(x.why?" · "+x.why:x.group==="held back"?" · Held back":""))),
      div("risk",bold(risk),sub(w?.running ? "in "+until(w.resets_at,now) : "")),
      div("track",plot([x.label,end,short,risk].filter(Boolean).join(". "),...marks),div("when",el("strong","",end),el("span","sub",short))));
  }
  return el("section","panel",el("h2","","Resets over the next 7 days"),sub("Shorter bars reset sooner. Unused quota expires at the weekly reset. Estimates assume the same average pace."),keys(["","Time until weekly reset"],["diamond","5-hour reset"]),grid);
}
function usage(w,title,gate,now) {
  if (!w) return div("win",bold(title),sub("No reading for this window"));
  const source = w.source==="provider" ? "Provider" : "Last proxied response";
  const origin = sub(source+(w.observed_at?", "+ago(w.observed_at,now):", time unknown"));
  const text = w.missing_use ? "Use unknown" : w.used_percent+"% used";
  const out = div("win",div("spread",bold(title),el("strong",w.blocked || w.used_percent>=gate ? "held":"",text)));
  const marks = [bar(100,"var(--track)")];
  if (!w.missing_use) marks.push(bar(w.used_percent));
  let label = title+", "+text+", gate at "+gate+"%";
  if (w.running && w.starts_at) {
    const start = Date.parse(w.starts_at), elapsed = (now-start)/(Date.parse(w.resets_at)-start)*100;
    if (elapsed>=0 && elapsed<=100) {
      marks.push(line(elapsed,"var(--panel)",5),line(elapsed,"var(--ink)",2));
      label += ", "+Math.round(elapsed)+"% of the window elapsed";
    }
  }
  marks.push(line(gate,"var(--panel)",4),line(gate,"var(--warn)",2,"4 2"));
  out.append(plot(label,...marks));
  const reset = w.running ? "Resets in "+until(w.resets_at,now)+" · "+clock(w.resets_at) : w.used_percent || w.blocked || w.missing_use ? "Reset time unknown" : "Starts on the next request";
  out.append(sub(reset),origin);
  if (w.gate_at) out.append(sub("At this pace, reaches "+gate+"% in "+until(w.gate_at,now)+"."));
  return out;
}
function account(x,p,d,now) {
  const next = selected(p,d)===x, held = x.group==="held back";
  const state = x.why || (held ? "Held back" : x.group==="no data" ? "No reading" : next ? "Next" : "Ready");
  const identity = div("identity",bold(x.label),div("row",pill(state,held||x.why?"off":next?"on":""),tier(x),x.ahead_of_tier?pill("Ahead of tier "+x.ahead_of_tier):null));
  if (held) identity.append(sub(x.reason));
  const row = div("acct"+(next?" next":""),identity);
  if (x.week || x.five_hour) row.append(usage(x.week,"Weekly",d.rules.gate_7d,now),usage(x.five_hour,"5-hour",d.rules.gate_5h,now));
  else if (!x.why && !x.usage_error) row.append(div("empty sub",x.api_key ? "API keys report quota only on proxied responses. The proxy has no quota headers yet." : d.rules.usage_refresh_seconds===0 ? "Provider checks are off. The proxy has no quota headers yet." : "The proxy has no quota headers yet. The plugin checks the provider in the background."));
  if (x.usage_error) {
    const retry = x.retry_at && Date.parse(x.retry_at)>now ? " Next check in "+until(x.retry_at,now)+"." : "";
    row.append(div("alert","Provider check failed. "+x.usage_error+"."+retry));
  }
  return row;
}
function routing(d) {
  const r = d.routing, picked = d.decisions.filter(x=>x.chosen).length, n = d.decisions.length;
  const strategy = r.strategy ? " with "+r.strategy : "";
  const left = div("",el("h2","","Routing"),el("p","sub","The core uses its tiers"+strategy+" if the account list is stale or none of the offered accounts has quota data. With only one account, the core skips the plugin."));
  const right = div("");
  if (n) {
    right.append(bold("Last "+n+(n===1?" routing request":" routing requests")),plot(picked+" picked by Resets Next, "+(n-picked)+" left to the core",bar(100,"var(--track)",0),bar(100*picked/n,"var(--bar)",0)),div("spread",el("span","","Resets Next picked "+picked),el("span","sub","Core tiers picked "+(n-picked))));
  } else right.append(sub("The core hasn't asked Resets Next to pick an account yet."));
  return el("section","routing panel",left,right);
}
function choices(d,now) {
  const rows = d.decisions.map(x=>div("choice",sub(ago(x.at,now)),bold(x.providers.split(", ").map(brand).join(", ")),div("row",x.chosen ? x.label||x.chosen : "Left to the core",tier(x)),sub(x.reason)));
  const card = el("section","choices panel",el("h2","","Recent choices"),...rows.slice(0,5));
  if (!rows.length) card.append(sub("None yet."));
  if (rows.length>5) card.append(disclose("more","Show "+(rows.length-5)+" more",...rows.slice(5)));
  return card;
}
function render(d) {
  const now = new Date(d.now), out = $("#out"), r = d.routing;
  $("#updated").textContent = d.fetched_at ? "Updated "+ago(d.fetched_at,now) : "No update yet";
  const ranked = d.providers.filter(p=>p.quota_supported), other = d.providers.filter(p=>!p.quota_supported);
  out.replaceChildren();
  if (d.error) out.append(div("alert","Could not update the account list. "+d.error));
  if (!d.fetched_at) out.append(div("alert","Waiting for the first account list. The core decides for now."));
  else if (d.stale) out.append(div("alert","The last account list is too old. The core decides until the next successful read."));
  if (d.fetched_at && !r.read) out.append(div("alert","Could not read the core's routing settings. These picks assume session affinity is on. "+(r.error||"")));
  if (r.read && !r.session_affinity) out.append(div("alert","Session affinity is off. The core never asks Resets Next. Turn on routing.session-affinity in config.yaml."));
  if (d.fetched_at) {
    const heading = !ranked.length ? "Account routing" : d.stale ? "Last known accounts" : "Next new session";
    out.append(div("spread",el("h1","",heading),pill(r.read ? "Session affinity "+(r.session_affinity?"on":"off") : "Routing unknown",r.read&&r.session_affinity?"on":"off")));
  }
  if (ranked.length) {
    out.append(sub("Running sessions keep their account. Picks assume the model can use all available accounts."),
      el("section","now",...ranked.map(p=>summary(p,d,now))));
    const chart = timeline(ranked,now);
    if (chart) out.append(chart);
  } else if (d.fetched_at && !other.length) out.append(div("alert","No accounts found. Add a Claude or Codex account under Auth Files."));
  out.append(routing(d));
  if (ranked.length) {
    const a = el("section","accounts",el("h2","","Account details"),sub("Resets Next puts accounts at or above a gate last. Weekly resets within "+d.rules.tie_hours+" hours count as a tie. The earlier 5-hour reset wins."),keys(["","Quota used"],["tick","Time elapsed"],["gate","Gates at "+d.rules.gate_7d+"% weekly and "+d.rules.gate_5h+"% over 5 hours"]));
    for (const p of ranked) a.append(div("panel",el("h3","",brand(p.provider)),...all(p).map(x=>account(x,p,d,now))));
    out.append(a);
  }
  if (other.length) {
    const rows = other.flatMap(p=>all(p).map(x=>div("otherrow",bold(brand(p.provider)),div("row",x.label,tier(x)),sub(x.why||"Available"))));
    out.append(disclose("other panel","Other providers · "+rows.length+(rows.length===1?" account":" accounts"),el("p","sub","Resets Next doesn't read quota for these providers. The core uses its tiers."),...rows));
  }
  out.append(choices(d,now));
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
