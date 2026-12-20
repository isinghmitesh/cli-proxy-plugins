// Runs the status page script against a fake DOM. Usage: node pagetest.mjs page.go
import fs from "node:fs";
import assert from "node:assert/strict";

const src = fs.readFileSync(process.argv[2], "utf8");
const js = src.slice(src.indexOf("<script>") + 8, src.indexOf("</script>"));

class Node_ {
  constructor(tag) { this.tagName = tag; this.children = []; this.attrs = {}; this.className = ""; this.hidden = false; this.ownText = ""; this.listeners = {}; this.value = ""; }
  append(...kids) { for (const k of kids) this.children.push(typeof k === "string" ? { text: k } : k); }
  replaceChildren(...kids) { this.children = []; this.append(...kids); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  addEventListener(type, fn) { this.listeners[type] = fn; }
  set textContent(v) { this.ownText = String(v); this.children = []; }
  get textContent() { return [this.ownText, ...this.children.map(c => c.text !== undefined ? c.text : c.textContent)].filter(Boolean).join(" "); }
  has(cls) { return this.className.split(" ").includes(cls); }
  findAll(pred, out = []) { for (const c of this.children) { if (c.tagName) { if (pred(c)) out.push(c); c.findAll(pred, out); } } return out; }
  find(cls) { return this.findAll(n=>n.has(cls))[0]; }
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
      if (r.throws) throw new Error(r.throws);
      return { ok: r.status === 200, status: r.status, json: async () => r.body };
    },
  };
  new Function(...Object.keys(env), js)(...Object.values(env));
  return { els, calls, out:els["#out"], root: env.document.documentElement };
}
const tick = () => new Promise(r => setTimeout(r, 0));
async function test(name, f) { await f(); console.log("PASS " + name); }
async function loaded(body, more = []) {
  const p = page({ session: { "resetfirst-key": "k1" }, responses: [{ status: 200, body }, ...more] });
  await tick();
  assert.equal(p.els["#msg"].textContent, "");
  return p;
}

const now = "2026-12-19T20:15:00+05:30";
const at = minutes => new Date(Date.parse(now)+minutes*60000).toISOString();
const win = (used,mins,unused,source="headers") => ({used_percent:used,running:true,resets_at:at(mins),starts_at:at(mins-(unused==null?300:10080)),projected_unused_percent:unused,source,observed_at:at(source==="headers"?-2/3:-3)});
const ranking = {
  version:"dev",now,fetched_at:at(-1/6),stale:false,
  rules:{gate_5h:90,gate_7d:98,tie_hours:12,refresh_seconds:30,usage_refresh_seconds:300},
  routing:{read:true,session_affinity:true,strategy:"fill-first",tiers:[30,20,0]},
  providers:[
    {provider:"claude",quota_supported:true,next:"a",projected_switch:{at:at(34),to:"b",account:"a",window:"5-hour",gate:90},places:[
      {id:"a",label:"alex@example.com",tier:2,ahead_of_tier:1,group:"ready",week:win(59,1335,32),five_hour:{...win(76,115),gate_at:at(34)}},
      {id:"b",label:"work@example.com",tier:1,group:"ready",week:win(18,6930,42,"provider"),five_hour:win(12,138,null,"provider")}
    ],not_offered:[{id:"c",label:"backup@example.com",tier:3,why:"Cooling down",usage_error:"The provider returned HTTP 429",retry_at:at(8)}]},
    {provider:"codex",quota_supported:true,next:"d",projected_switch:{at:at(91),account:"e",window:"5-hour",to:"e"},places:[
      {id:"d",label:"team@example.com",tier:1,group:"ready",week:win(31,5670,29),five_hour:win(19,180)},
      {id:"e",label:"studio@example.com",tier:1,group:"held back",reason:"5-hour window 99% used, limit 90%",week:win(74,2480,2,"provider"),five_hour:win(99,91,null,"provider")}
    ]},
    ...["antigravity","minimax","xai"].map(provider=>({provider,quota_supported:false,places:[{label:provider+"@example.com",tier:1}]}))
  ],
  decisions:[
    {at:at(-1),providers:"claude",chosen:"a",label:"alex@example.com",tier:2,reason:"Ordered by weekly reset"},
    {at:at(-5),providers:"antigravity",reason:"No offered account has quota data"},
    {at:at(-8),providers:"codex",chosen:"d",label:"team@example.com",tier:1,reason:"Ordered by weekly reset"}
  ]
};

await test("next accounts, gate forecast, reset forecast and local times",async()=>{
  const {els,calls,out}=await loaded(ranking);
  assert.deepEqual(calls,[{url:"/v0/management/resetfirst/ranking",auth:"Bearer k1"}]);
  assert(els["#signin"].hidden && !els["#refresh"].hidden);
  assert.match(els["#updated"].textContent,/10s ago/);
  const [c,x]=out.findAll(n=>n.has("summary")).map(n=>n.textContent);
  assert.match(c,/Claude alex@example.com.*22h 15m.*34m.*90% 5-hour gate.*work@example.com/);
  assert(c.includes(new Date(at(34)).toLocaleString(undefined,{weekday:"short",hour:"2-digit",minute:"2-digit"})));
  assert.match(x,/Codex team@example.com.*1h 31m.*5-hour window resets for studio@example.com/);
});
await test("timeline sorts by reset, not by routing order",async()=>{
  const {out}=await loaded(ranking), chart=out.find("timeline");
  assert.match(chart.textContent,/alex@.*32% unused.*studio@.*team@.*work@/);
  assert.equal(chart.findAll(n=>n.tagName==="path").length,4);
  assert.match(chart.find("plot").attrs["aria-label"],/5-hour reset/);
});
await test("provider-only quota, response age, gates, tiers and failed check",async()=>{
  const {out}=await loaded(ranking);
  const [a,b,c,,e]=out.findAll(n=>n.has("acct"));
  assert.match(a.textContent,/Next Tier 2 Ahead of tier 1.*59% used.*Last proxied response, 40s ago.*76% used/);
  assert.match(a.find("plot").attrs["aria-label"],/gate at 98%.*87% of the window elapsed/);
  assert.equal(a.find("plot").findAll(n=>n.tagName==="line").length,4);
  assert.match(b.textContent,/18% used.*Provider, 3m ago.*12% used.*Provider, 3m ago/);
  assert.match(c.textContent,/Cooling down.*HTTP 429.*8m/);
  assert.match(e.textContent,/Held back.*5-hour window 99% used, limit 90%/);
});
await test("missing quota, disabled accounts and headers-only mode",async()=>{
  const p={provider:"claude",quota_supported:true,places:[{id:"1",label:"First",group:"no data"},{id:"2",label:"Second",group:"no data",usage_error:"The core's api-call route returned HTTP 404"}],not_offered:[{label:"Third",why:"Disabled"}]};
  const {out}=await loaded({...ranking,providers:[p]});
  assert.match(out.textContent,/The core decides.*No account has a quota reading.*First.*background.*Second.*HTTP 404.*Third Disabled/);
  assert(!out.find("timeline") && !out.find("next"));
  const off=await loaded({...ranking,providers:[p],rules:{...ranking.rules,usage_refresh_seconds:0}});
  assert.match(off.out.textContent,/Provider checks are off/);
});
await test("no account list, stale data and disabled or unknown routing",async()=>{
  const empty=await loaded({...ranking,fetched_at:null,providers:[],decisions:[]});
  assert.match(empty.out.textContent,/Waiting for the first account list.*None yet/);
  for(const body of [{stale:true,error:"timeout"},{routing:{read:true,session_affinity:false}}]) {
    const {out}=await loaded({...ranking,...body});
    assert.match(out.textContent,body.stale?/timeout.*too old/:/Session affinity is off/);
    assert(!out.find("next") && !out.find("event"));
  }
  const unknown=await loaded({...ranking,routing:{read:false,error:"HTTP 404"}});
  assert.match(unknown.out.textContent,/routing settings.*HTTP 404/);
});
await test("no forecast, all held, one account, no reset and refusal",async()=>{
  const held=ranking.providers[1].places[1];
  const p={provider:"codex",quota_supported:true,next:held.id,places:[held,{...held,id:"f",week:{used_percent:99,running:false}}]};
  const {out}=await loaded({...ranking,providers:[p]});
  assert.match(out.textContent,/Every account is held back.*No switch.*Reset time unknown/);
  const fresh=await loaded({...ranking,providers:[{...p,places:[{...held,group:"ready",week:null,five_hour:{used_percent:0,running:false}},{...held,id:"f"}]}]});
  assert.match(fresh.out.textContent,/Not enough usage or reset data.*Starts on the next request/);
  const one=await loaded({...ranking,providers:[{...p,places:[held]}]});
  assert.match(one.out.textContent,/only one available account/);
});
await test("routing totals and recent decisions",async()=>{
  const {out}=await loaded(ranking);
  assert.match(out.textContent,/Session affinity on/);
  assert.match(out.find("routing").textContent,/fill-first.*Resets Next picked 2.*Core tiers picked 1/);
  assert.match(out.find("choices").textContent,/Antigravity Left to the core No offered account has quota data/);
  const full=await loaded({...ranking,decisions:Array(40).fill(ranking.decisions[0])});
  assert.match(full.out.textContent,/Last 40 routing requests.*Show 35 more/);
});
await test("preserves other providers across refreshes and keeps last result on error",async()=>{
  const {out,els}=await loaded(ranking,[{status:200,body:ranking},{throws:"Failed to fetch"}]);
  const other=out.find("other");
  assert.match(other.textContent,/3 accounts.*Antigravity.*MiniMax.*xAI/);
  other.open=true; other.listeners.toggle();
  await els["#refresh"].listeners.click();
  assert(out.find("other")!==other && out.find("other").open);
  await els["#refresh"].listeners.click();
  assert.match(els["#msg"].textContent,/Failed to fetch/);
  assert.match(out.textContent,/alex@example.com/);
});
await test("sign-in, typed key and 401 cleanup",async()=>{
  const session={};
  const {els,calls,out}=page({session,responses:[{status:200,body:ranking},{status:401}]});
  assert(!els["#signin"].hidden && !calls.length);
  els["#key"].value=" typed ";
  els["#signin"].listeners.submit({preventDefault(){}}); await tick();
  assert(calls[0].auth==="Bearer typed" && session["resetfirst-key"]==="typed" && els["#signin"].hidden && !els["#key"].value);
  await els["#refresh"].listeners.click();
  assert(!els["#signin"].hidden && els["#refresh"].hidden && !("resetfirst-key" in session) && !out.children.length);
});
await test("Management Center remembered key and theme",async()=>{
  const seed = new TextEncoder().encode("cli-proxy-api-webui::secure-storage|proxy.example:8317");
  const plain = new TextEncoder().encode(JSON.stringify({ state: { managementKey: "panel-key" } }));
  const enc = "enc::v2::" + btoa(String.fromCharCode(...plain.map((b, i) => b ^ seed[i % seed.length])));
  for(const theme of ["dark","white"]) {
    const {calls,root}=page({local:{"cli-proxy-auth":enc,"cli-proxy-theme":JSON.stringify({state:{theme}})},responses:[{status:200,body:ranking}]});
    await tick();
    assert.equal(calls[0].auth,"Bearer panel-key");
    assert.equal(root.attrs["data-theme"],theme==="dark"?"dark":"light");
  }
});
