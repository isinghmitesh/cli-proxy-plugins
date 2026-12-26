package main

// statusPage is the status page. Its design began in design/mockups at the
// repository root, where bestbefore-status.html draws an earlier version from
// sample data.
const statusPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Best Before</title>
<style>
:root{color-scheme:light;--bg:#f3f5f9;--wash:#e2ebfa;--panel:#fff;--ink:#0f1b2d;--muted:#53657b;--line:#e2e8f0;--track:#e8edf4;--sh:0 1px 2px rgba(15,27,45,.05),0 14px 34px -18px rgba(15,27,45,.2);--bar:#257de0;--accent:#1757ac;--soft:#ebf3ff;--warn:#8c440c;--notice:#fff3dc;--good:#11644a;--ok:#e4f6ed;--g:#0aac23;--a:#fbb315;--r:#dc3c3d;--g-ink:#0b6b1d;--a-ink:#7a4800;--r-ink:#b0201c;--n-ink:#53657b;--g-bg:#e3f5e6;--a-bg:#fff1d1;--r-bg:#fde4e3;--n-bg:#eef1f5;--x:#7a1583;--x-bg:#f7e6f9;--c1:#257de0;--c2:#b10b69;--c3:#4f42c9;--c4:#219576;--c5:#a14206;--c6:#a09600;--c7:#2e6386;--c8:#8791af;--grid:#e9eef4;--axis:#c9d3df;--tip:rgba(15,27,45,.93);--tip-ink:#fff;--tip-muted:#b8c4d4;--on-accent:#fff}
:root[data-theme=dark]{color-scheme:dark;--bg:#0b1018;--wash:#15233a;--panel:#131a26;--ink:#f1f5fa;--muted:#a3b3c8;--line:#253043;--track:#293448;--sh:inset 0 1px 0 rgba(255,255,255,.045),0 18px 40px -22px rgba(0,0,0,.8);--bar:#338ced;--accent:#94c7ff;--soft:#213a57;--warn:#ffca88;--notice:#402f21;--good:#92e6bd;--ok:#173c35;--g-ink:#7fe0a0;--a-ink:#ffd27a;--r-ink:#ff9e9b;--n-ink:#aebdd0;--g-bg:#173a26;--a-bg:#3d2f10;--r-bg:#4a1d20;--n-bg:#263142;--x:#f0abfc;--x-bg:#46204e;--c1:#338ced;--c2:#fc65b6;--c3:#a4a1ee;--c4:#33a182;--c5:#fe6a00;--c6:#b8e45c;--c7:#6edbfc;--c8:#6c7587;--grid:#202a3a;--axis:#3a475c;--tip:rgba(238,243,249,.95);--tip-ink:#101620;--tip-muted:#4c5d72;--on-accent:#0b1018}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:radial-gradient(1100px 420px at 50% -140px,var(--wash),transparent) no-repeat var(--bg);-webkit-font-smoothing:antialiased;color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.wrap{max-width:1560px;margin:auto;padding:24px 32px 48px}
[data-embedded] .wrap{padding-top:80px}
header,.row,.spread,.brand,.keys{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
header,.spread{justify-content:space-between}
header{border-bottom:1px solid var(--line);padding-bottom:16px;margin-bottom:24px}
.brand{font-weight:700;font-size:17px;gap:9px;letter-spacing:-.2px}.brand svg{color:var(--on-accent);background:linear-gradient(140deg,var(--accent),var(--c3));width:29px;height:29px;padding:5px;border-radius:9px}
.version,#updated,.sub,.keys{font-size:13px;font-weight:400;color:var(--muted)}
.time{position:sticky;top:8px;z-index:40;display:flex;align-items:center;flex-wrap:wrap;gap:6px 14px;margin:-12px -10px 6px;padding:7px 9px;border:1px solid transparent;border-radius:18px;transition:background .15s,box-shadow .15s}
.time[hidden]{display:none}.time.stuck{background:color-mix(in srgb,var(--panel) 88%,transparent);border-color:var(--line);box-shadow:var(--sh);-webkit-backdrop-filter:blur(12px);backdrop-filter:blur(12px)}
/* The Management Center's floating buttons are 24 to 76px from the top, and on a phone 12 to
   60px. The bar shares their line where it's wide enough, and goes under them where it isn't. */
[data-embedded] .time{top:22px}@media(max-width:900px){[data-embedded] .time{top:82px}}@media(max-width:600px){[data-embedded] .time{top:66px}}
.seg{display:flex;flex:none;gap:2px;padding:3px;border:1px solid var(--line);border-radius:13px;background:var(--panel)}
.seg button{display:inline-flex;align-items:center;justify-content:center;min-width:36px;height:32px;padding:0 13px;border:0;border-radius:9px;background:none}
.seg button:hover{background:var(--bg)}.seg [aria-pressed=true],.seg [aria-pressed=true]:hover{color:var(--accent);background:var(--soft)}
.shown{position:relative;display:flex;align-items:center;gap:10px;min-height:38px}
.shown button{white-space:nowrap}#name{display:inline-flex;align-items:center;gap:7px;padding:5px 9px;border-color:transparent;background:none;font-size:15px;letter-spacing:-.1px}#name .ic{width:15px;height:15px;color:var(--muted)}
.seg .ic{width:15px;height:15px}.seg button[aria-disabled=true],.seg button[aria-disabled=true]:hover{background:none;color:var(--axis)}
.turn{position:relative;display:inline-flex}.turn i{position:absolute;inset:0;border:2px solid var(--line);border-top-color:var(--accent);border-radius:50%;opacity:0}
.busy .turn .ic{opacity:0;transition:opacity 0s .3s}.busy .turn i{opacity:1;transition:opacity 0s .3s;animation:turn .8s linear infinite}@keyframes turn{to{transform:rotate(1turn)}}
.shown>span{position:relative;display:inline-flex}.shown input{position:absolute;left:0;bottom:0;width:100%;height:100%;padding:0;border:0;opacity:0;pointer-events:none}
.shown [data-fk=tonow]{padding:5px 12px;color:var(--accent)}.shown [hidden]{display:none}
main{transition:opacity .15s}main:not(:empty){min-height:100vh}main.waiting{opacity:.4;pointer-events:none;transition:opacity .2s .6s}
h1,h2,h3,p{margin:0}h2{font-size:18px;font-weight:700;letter-spacing:-.35px}h3{font-size:15px}
h2.lead{font-size:27px;letter-spacing:-.85px}.after-top{margin-top:30px}
button,input{font:inherit;border:1px solid var(--line);border-radius:10px;background:var(--panel);color:var(--ink);padding:7px 14px;transition:border-color .15s,background .15s,color .15s}
button,summary{cursor:pointer;font-weight:600}button:hover{border-color:var(--accent)}button:hover,summary:hover{color:var(--accent)}
button[aria-disabled=true],button[aria-disabled=true]:hover{cursor:default;color:var(--muted);border-color:var(--line)}#refresh{min-width:6.5em}
#next{display:inline-flex;align-items:center;gap:6px;font-size:13px;color:var(--muted);white-space:nowrap}#next[hidden]{display:none}
#next svg{flex:none;width:14px;height:14px;transform:rotate(-90deg)}
#next circle{fill:none;stroke:var(--line);stroke-width:2.5}
#next #ring{stroke:var(--accent)}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.signin{max-width:470px;margin:48px auto}.signin p{margin:6px 0 20px}.signin .row{margin-top:6px}.signin input{flex:1}.primary,.primary:hover{background:var(--ink);color:var(--panel)}
#msg:not(:empty),.alert{padding:11px 15px;margin:12px 0;border-radius:12px}.alert,.err{color:var(--warn);background:var(--notice)}
.panel,.signin{border-radius:18px;background:var(--panel);border:1px solid var(--line);box-shadow:var(--sh);padding:22px 24px}
main>section,main>details{margin-top:18px}
.now{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,370px),1fr));gap:14px;margin-top:14px}
.summary{display:flex;flex-direction:column;gap:6px}
.summary h2{color:var(--accent);font-size:15px}
.name{font-weight:680;font-size:clamp(18px,2vw,22px);line-height:1.3;letter-spacing:-.4px}
.summary>p{margin-bottom:4px}.event{margin-top:auto;padding:12px 14px;background:var(--soft);border-radius:12px}.event strong{display:block;margin-bottom:2px}
.pill{display:inline-flex;align-items:center;gap:5px;background:var(--soft);color:var(--accent);padding:3px 10px;border-radius:99px;font-size:12px;font-weight:650;white-space:nowrap}
.pill.on{color:var(--good);background:var(--ok)}.pill.off{color:var(--warn);background:var(--notice)}.tier{background:var(--bg);color:var(--muted)}
.keys{gap:8px 16px;margin-top:6px}.keys span{display:inline-flex;gap:7px;align-items:center}
.keys i{display:inline-block;background:var(--bar);height:8px;width:20px;border-radius:0 3px 3px 0}
.routing{display:grid;grid-template-columns:1fr 1fr;gap:12px 28px}.routing p{margin-top:5px}.routing .statuskey{margin-bottom:8px}
.split{display:flex;gap:2px;height:12px;margin:9px 0 10px;border-radius:99px;overflow:hidden}
.split>i{min-width:4px;background:var(--k)}.went h2{font-size:21px}.went .split{height:14px;margin-top:14px}.went .statuskey{margin-bottom:8px}
.accounts{margin-top:26px}.accounts>h2{font-size:21px}.accounts .panel{margin-top:14px}.accounts h3{font-size:17px}
.choice,.otherrow{display:grid;grid-template-columns:100px 100px 1fr 1.35fr;align-items:baseline;gap:14px;padding:12px 0;border-top:1px solid var(--line)}
.otherrow{grid-template-columns:1fr 2fr 1fr}.choice:last-child,.otherrow:last-child{padding-bottom:0}.choices h2,details[open]>summary{margin-bottom:12px}
summary{font-size:15px}details details{margin-top:12px}.choices summary{font-size:14px;color:var(--accent)}
.ic{width:13px;height:13px;flex:none;fill:none;stroke:currentColor;stroke-width:1.9;stroke-linecap:round;stroke-linejoin:round}
.pill.st-g{color:var(--g-ink);background:var(--g-bg)}.pill.st-a{color:var(--a-ink);background:var(--a-bg)}.pill.st-r{color:var(--r-ink);background:var(--r-bg)}.pill.st-n{color:var(--n-ink);background:var(--n-bg)}.pill.st-x{color:var(--x);background:var(--x-bg)}
.pill.nextp{color:var(--accent);background:var(--soft)}
.statuskey{display:flex;flex-wrap:wrap;gap:6px 18px;margin-top:10px;font-size:13px;color:var(--muted)}
.statuskey span{display:inline-flex;align-items:center;gap:6px}
.statuskey .sw{width:10px;height:10px;border-radius:3px;flex:none;background:var(--k)}.statuskey b{color:var(--ink);font-weight:650}
.statuskey .sw.g{background:var(--g)}.statuskey .sw.a{background:var(--a)}.statuskey .sw.r{background:var(--r)}.statuskey .sw.x{background:var(--x)}
.name-row{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.minis{display:flex;flex-wrap:wrap;gap:6px 18px;margin:2px 0 8px;font-size:13px;color:var(--muted)}
.mini{display:inline-flex;align-items:center;gap:7px}.mini b{color:var(--ink);font-weight:650}
.mini .mt{width:64px;height:6px;border-radius:99px;background:var(--track);overflow:hidden;display:inline-block}
.mini .mt i{display:block;height:100%;border-radius:99px}
.event.ev-a{background:var(--a-bg)}
.event .evh{display:flex;align-items:center;gap:6px;margin-bottom:2px}.event .evh strong{margin:0}
.ev-a .evh .ic{color:var(--a-ink)}
.tc{position:relative}
.tc-box{position:relative;display:block;line-height:0;border-radius:6px;outline-offset:2px;touch-action:pan-y}
.tc-box svg{display:block;overflow:visible}
.tc text{font:500 10.5px -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;letter-spacing:.1px;fill:var(--muted)}
.tc .tc-lab{font-size:11.5px;font-weight:650;fill:var(--ink);paint-order:stroke;stroke:var(--panel);stroke-width:3px;stroke-linejoin:round}
.tc .blank{paint-order:stroke;stroke:var(--panel);stroke-width:5px;stroke-linejoin:round}
.tc .gl{stroke:var(--grid);stroke-width:1}.tc .gl.v{stroke-dasharray:1 4;stroke:var(--axis);opacity:.7}
.tc .ax{stroke:var(--axis);stroke-width:1}
.tc .ref{stroke:var(--muted);stroke-width:1;stroke-dasharray:5 4;opacity:.7}
.tc .pace{stroke:var(--muted);stroke-width:1.25;stroke-dasharray:2 4;opacity:.8}
.tc .nowl{stroke:var(--ink);stroke-width:1;opacity:.32}
.tc .rstl{stroke:var(--accent);stroke-width:1.5;stroke-dasharray:3 3}.tc .endl{stroke:var(--muted);stroke-width:1;stroke-dasharray:2 3;opacity:.8}
.tc .plate{fill:var(--ink)}.tc .plate.rs{fill:var(--accent)}
.tc .pl{font-size:10px;font-weight:700;fill:var(--panel)}.tc .pl.rs{fill:var(--on-accent)}
.tc .ln{fill:none;stroke-width:2;stroke-linejoin:round;stroke-linecap:round}
.tc .proj{fill:none;stroke-width:2;stroke-dasharray:5 4;stroke-linecap:round;opacity:.9}
.tc .glow{fill:none;stroke-width:7;stroke-linejoin:round;stroke-linecap:round;opacity:.13}
.tc .dot{stroke:var(--panel);stroke-width:2}.tc .halo{opacity:.18}
.tc .gem{stroke:var(--panel);stroke-width:1.5}
.tc-cross{stroke:var(--ink);stroke-width:1;stroke-dasharray:2 2;opacity:.6}
.tc-hdot{stroke:var(--panel);stroke-width:2}
.tc .tc-vlab{font-size:11.5px;font-weight:700;fill:var(--ink);paint-order:stroke;stroke:var(--panel);stroke-width:3px;stroke-linejoin:round}
.tc .old{fill:none;stroke-width:2;stroke-dasharray:.1 5;stroke-linecap:round}.tc .ln.alt{stroke-dasharray:11 5}.sw-line.alt{border-top-style:dashed}
.tc .spare{display:none}.tc.focus .spare:not(.off){display:inline}
.tc .strip-track{fill:var(--track);opacity:.75}.tc .strip-gap{fill:var(--panel)}
.tc .strip-key{stroke-width:3;stroke-linecap:round}
.tc .nowlab,.tc .rstlab{font-weight:650;fill:var(--ink)}
.tip{position:absolute;z-index:20;pointer-events:none;min-width:150px;max-width:260px;background:var(--tip);color:var(--tip-ink);border-radius:12px;padding:10px 12px 11px;font-size:12px;line-height:1.5;box-shadow:0 14px 34px -8px rgba(8,16,28,.45);-webkit-backdrop-filter:blur(10px);backdrop-filter:blur(10px)}
.tip[hidden]{display:none}
.tip .tt{font-weight:650;white-space:nowrap}.tip .ta{color:var(--tip-muted);margin-bottom:4px}
.tip .tr{display:grid;grid-template-columns:14px auto 1fr;align-items:center;gap:7px;white-space:nowrap}
.tip .tr b{font-size:13px}.tip .tr span{color:var(--tip-muted);white-space:normal;overflow-wrap:anywhere}
.tip .k{height:2.5px;border-radius:2px;background:var(--tip-muted)}.tip .k.dash{background:repeating-linear-gradient(90deg,var(--tip-muted) 0 4px,transparent 4px 7px)}
.tip .k.g{background:var(--g)}.tip .k.a{background:var(--a)}.tip .k.r{background:var(--r)}
.tip .k.dash.g{background:repeating-linear-gradient(90deg,var(--g) 0 4px,transparent 4px 7px)}.tip .k.dash.a{background:repeating-linear-gradient(90deg,var(--a) 0 4px,transparent 4px 7px)}.tip .k.dash.r{background:repeating-linear-gradient(90deg,var(--r) 0 4px,transparent 4px 7px)}
.tip .tn{margin-top:5px;color:var(--tip-muted);white-space:normal}
.when:hover,.when:focus-visible{cursor:help;text-decoration:underline dotted 1px;text-underline-offset:3px}.when:focus-visible{outline-offset:1px;border-radius:3px}
.hint{position:fixed;z-index:60;left:0;top:0;width:max-content;max-width:min(300px,calc(100vw - 16px));padding:8px 11px;border-radius:10px;background:var(--tip);color:var(--tip-ink);font-size:12.5px;font-weight:400;line-height:1.45;letter-spacing:0;text-align:left;white-space:normal;box-shadow:0 12px 30px -8px rgba(8,16,28,.45)}
.vh{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%);white-space:nowrap}
.hint[hidden]{display:none}.hint b,.hint span{display:block}#hint b{font-size:inherit;font-weight:650}.hint b+span,.hint span+span{color:var(--tip-muted)}
.tbtn{flex:none;font-size:12px;padding:3px 10px;border-radius:8px;font-weight:600;color:var(--muted);white-space:nowrap}
.tc.as-table .tc-box{display:none}
.tc-tablewrap{display:none;max-height:260px;overflow:auto}
.tc.as-table .tc-tablewrap{display:block}
.tc-table{width:100%;border-collapse:collapse;font-size:12.5px}
.tc-table th,.tc-table td{text-align:right;padding:4px 8px;border-top:1px solid var(--line);white-space:nowrap}
.tc-table th:first-child,.tc-table td:first-child{text-align:left}
.tc-table th:not(:first-child),.tc-table td:last-child{white-space:normal}.tc-table th{vertical-align:bottom}
.tc-table th:last-child,.tc-table td:last-child{min-width:130px;padding-left:20px;text-align:left}
.tc-table thead th{color:var(--muted);font-weight:600;border-top:0;position:sticky;top:0;background:var(--panel)}
.prov-h{display:flex;align-items:baseline;gap:10px;margin-top:22px}
.prov-h h3{font-size:17px}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,500px),1fr));gap:14px;margin-top:10px}
.card{display:flex;flex-direction:column}
.card.next{border-color:var(--accent);box-shadow:0 0 0 1px var(--accent) inset,0 22px 44px -28px var(--accent),var(--sh)}
.card-h{display:flex;justify-content:space-between;align-items:flex-start;gap:8px 12px;flex-wrap:wrap}
.card-h .who b{font-size:16px}
.card-h .row{gap:6px}
.chart-h{display:flex;justify-content:space-between;align-items:center;gap:6px 10px;margin:18px 0 6px;flex-wrap:wrap}
.chart-h b{font-size:13.5px}
.chart-h .rt{display:flex;align-items:center;gap:10px;font-size:12.5px;color:var(--muted)}
.chart-h .rt strong{color:var(--ink);font-weight:650}
.cempty{padding:22px 16px;border:1px dashed var(--line);border-radius:10px;color:var(--muted);font-size:13px;text-align:center}
.card .alert{margin:12px 0 0;padding:8px 12px;display:flex;gap:7px;align-items:flex-start}
.card .alert.held{color:var(--r-ink);background:var(--r-bg)}
.card .alert .ic{margin-top:3px}
.card .foot{margin-top:10px;font-size:12px;color:var(--muted)}
.card.flash{animation:flash 1.8s ease-out}
@keyframes flash{0%,35%{outline:3px solid var(--accent);outline-offset:3px}100%{outline:3px solid transparent;outline-offset:3px}}
.lk{display:inline-block;width:22px;height:0;border-top:2px solid var(--g)}
.lk.dash{border-top-style:dashed}.lk.dot{border-top:2px dotted var(--muted)}.lk.dot.g{border-top-color:var(--g)}.lk.gatek{border-top:2px dashed var(--muted);opacity:.8}
.lk.ink{border-top-color:var(--ink)}
.sw-line{display:inline-block;flex:none;width:18px;height:0;border-top:3px solid var(--k);border-radius:2px;vertical-align:middle}
.who .nm{display:inline-flex;align-items:center;gap:8px}
.sum{margin-top:0}
.sum-head{display:flex;justify-content:space-between;align-items:flex-start;gap:8px 16px;flex-wrap:wrap}
.sum-head h2{font-size:21px}
.sum-head .row{gap:8px}
.sum>.sub{max-width:860px;margin-top:2px}
.sum>.tc{margin-top:12px}
.sum-order{margin-top:16px}
.sum-bar{display:flex;align-items:center;justify-content:space-between;gap:8px;min-height:27px;margin-bottom:6px}
.sum-bar h3{font-size:14px;white-space:nowrap}
.sum-legend{display:flex;gap:22px;overflow-x:auto;overscroll-behavior-x:contain;scroll-snap-type:x proximity}
.sum-legend.more{padding-bottom:10px}.sum-legend.more::-webkit-scrollbar{height:6px}.sum-legend.more::-webkit-scrollbar-thumb{background:var(--axis);border-radius:3px}
@supports not selector(::-webkit-scrollbar){.sum-legend.more{scrollbar-width:thin}}
.sum-legend :focus-visible{outline-offset:-2px}
.sum-prov{display:flex;flex-direction:column;align-items:flex-start;flex:var(--n) 0 calc(var(--n)*266px - 10px)}
.sum-prov>.sub{position:sticky;left:0;display:inline-block;font-size:12.5px;margin-bottom:5px}
.sum-row{display:flex;flex:1;align-self:stretch;gap:10px}
.sum-more{display:inline-flex;align-items:center;gap:4px;white-space:nowrap;padding:3px 10px;font-size:12.5px;color:var(--muted)}
.sum-more[hidden]{display:none}.sum-more.lose{color:var(--x);border-color:var(--x)}
.sum-more .ic{width:12px;height:12px}.sum-more.end .ic{transform:rotate(180deg)}
.sum-item{position:relative;flex:1 1 0;min-width:0;max-width:400px;scroll-snap-align:start;border:1px solid var(--line);border-radius:13px;transition:border-color .15s,opacity .15s}
.sum-item.lose-r{border-color:var(--x);background:color-mix(in srgb,var(--x) 7%,var(--panel))}
.sum-item.lose-r .pill.expiring{color:var(--panel);background:var(--x)}
.sum-pick{display:flex;flex-direction:column;align-items:stretch;gap:4px;width:100%;border:0;background:none;padding:9px 12px;text-align:left;font-weight:400;border-radius:10px;color:var(--ink)}
.sum-pick:hover{color:var(--ink)}
.sum-pick .t{display:flex;align-items:center;gap:8px;min-width:0;padding-right:32px}
.sum-pick .t b{font-size:14px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.sum-n{display:inline-flex;align-items:center;justify-content:center;flex:none;min-width:22px;height:22px;padding:0 6px;border-radius:99px;background:var(--soft);color:var(--ink);font-size:12.5px;font-weight:700;font-variant-numeric:tabular-nums}
.sum-n.first{background:var(--accent);color:var(--on-accent)}
.sum-pick .p{display:flex;gap:6px;flex-wrap:wrap}.sum-pick .pill{padding:3px 8px}
.sum-pick .five{margin-top:3px}.sum-pick .five .lmeter{height:4px}
.used{font-size:12.5px;color:var(--muted)}.used .when::before{content:"";display:inline-block;width:7px;height:7px;margin-right:6px;border-radius:50%;background:var(--axis);vertical-align:1px}
.used .when.lit{color:var(--good);font-weight:650}.used .when.lit::before{background:var(--g)}
.sum-pick .n{font-size:12.5px;color:var(--muted)}.sum-pick .n strong{color:var(--ink);font-weight:650}
.sum-go{position:absolute;top:8px;right:8px;padding:5px;color:var(--muted);display:inline-flex}
.sum-go .ic{width:12px;height:12px}
.sum-item:hover,.sum-item.on{border-color:var(--k)}
.sum-item.on{box-shadow:0 0 0 1px var(--k) inset}
.sum-legend.picking .sum-item:not(.on){opacity:.55}
.sum-idle{font-size:12.5px;color:var(--muted);margin-top:10px}
.pinchip{display:inline-flex;align-items:center;gap:7px;padding:3px 4px 3px 9px;border-radius:8px;background:var(--soft);color:var(--accent);font-size:12.5px;font-weight:650}
.pinchip[hidden]{display:none}
.pinchip .tbtn{padding:1px 8px}
.tc .dlab line{stroke-width:3;stroke-linecap:round}.tc .dlab line.alt,.tc .strip-key.alt{stroke-dasharray:4 3;stroke-linecap:butt}.sum .tc .dlab text{font-weight:650;fill:var(--ink);paint-order:stroke;stroke:var(--panel);stroke-width:4px;stroke-linejoin:round}
.sum .tc .areas path.ar{opacity:0;transition:opacity .15s}
.sum .tc.focus .areas path.ar.on{opacity:1}
.sum .tc .lines path,.sum .tc .marks circle,.sum .tc .labels g,.sum .tc .strip{transition:opacity .15s}
.sum .tc.focus .off{opacity:.16}.sum .tc.focus .glow.off,.sum .tc.focus .halo.off{opacity:.03}
.sum .tc.focus .lines path:not(.off):not(.glow){stroke-width:2.75}
.sum .tc .xbands text{paint-order:stroke;stroke:var(--panel);stroke-width:4px;stroke-linejoin:round}
.keys .fank{width:20px;height:9px;border-radius:0;background:linear-gradient(90deg,var(--ink),transparent);opacity:.4;clip-path:polygon(0 50%,100% 0,100% 100%)}.keys .fank.g{background:linear-gradient(90deg,var(--g),transparent);opacity:.7}
.tip .k.fan{height:9px;border-radius:0;opacity:.6;clip-path:polygon(0 50%,100% 0,100% 100%)}
.pill.expiring{white-space:normal;border-radius:13px}
.keys .rdot{width:8px;height:8px;border-radius:50%;background:var(--ink)}
.keys .lanek{display:inline-flex;align-items:flex-end;gap:1px;width:20px;height:9px;border-radius:0;background:none}.keys .lanek b{flex:1;height:2.5px;background:var(--g)}.keys .lanek b:nth-child(2){height:5px;background:var(--a)}.keys .lanek b:nth-child(3){height:9px;background:var(--r)}
.titled{display:flex;align-items:center;gap:4px}
.about{position:relative;display:inline-flex;vertical-align:middle;font-size:13px;font-weight:400;letter-spacing:0;line-height:1.5}
.eye{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;padding:0;border:0;border-radius:50%;background:none;color:var(--muted)}
.eye:hover,.about.open .eye{color:var(--accent);background:var(--soft)}
.eye .ic{width:16px;height:16px;stroke-width:1.7}
.about .pop{position:absolute;z-index:30;top:100%;left:-6px;margin-top:6px;width:max-content;max-width:min(360px,82vw);padding:11px 13px;border:1px solid var(--line);border-radius:14px;background:var(--panel);color:var(--ink);box-shadow:0 18px 44px -10px rgba(8,16,28,.35);display:none;text-align:left}
.about .pop::before{content:"";position:absolute;left:0;right:0;top:-8px;height:8px}
.about:hover .pop,.about.linger .pop,.eye:focus-visible+.pop,.pop:focus-within,.about.open .pop{display:block;animation:pop .12s ease-out}@keyframes pop{from{opacity:0}}
.pop p+p,.pop p+div,.pop div+p{margin-top:7px}
.pop .keys,.pop .statuskey{flex-direction:column;align-items:flex-start;gap:5px;margin-top:9px;font-size:12.5px}
.name-row .about{margin-left:-4px}
.evto{display:flex;align-items:center;gap:6px;font-size:15px}.evto .ic{color:var(--accent)}
.lmeter{position:relative;display:block;height:8px;margin:3px 0 1px;border-radius:99px;background:var(--track)}
.lmeter i{position:absolute;left:0;top:0;bottom:0;border-radius:99px}
.lmeter i.pj{opacity:.35}
.lmeter i.lose{border-radius:0;background:repeating-linear-gradient(135deg,var(--x) 0 3px,transparent 3px 6px)}
.lmeter b{position:absolute;top:-3px;bottom:-3px;width:2px;background:var(--r);border-radius:1px}
.sum-pick .n.m{display:flex;justify-content:space-between;gap:5px}.sum-pick .n.m>:first-child{flex:none}.sum-pick .n.m>:last-child{text-align:right}
.lose-r .n.m .left,.sum-pick .n.gone{color:var(--x);font-weight:650}
.keys .losek{height:8px;width:20px;border-radius:0;background:repeating-linear-gradient(135deg,var(--x) 0 3px,transparent 3px 6px)}
.tc .loss{fill:none;stroke-width:5;opacity:.85}
/* A month has about 30 of these bars, so there each is faint until its account is picked. */
.tc .loss.thin{stroke-width:3;opacity:.2}.sum .tc.focus .loss.thin:not(.off){opacity:.85}
.sum .tc-tablewrap{max-height:var(--list,260px)}
.tc-brush{fill:var(--accent);fill-opacity:.13;stroke:var(--accent);stroke-opacity:.55;stroke-width:1;pointer-events:none}
.tc-zoom{position:absolute;top:0;right:14px;z-index:5;background:var(--panel)}
.tc-zoom[hidden]{display:none}
.keys .gemk,.rs-gem{display:inline-block;width:9px;height:9px;border-radius:2px;transform:rotate(45deg);background:var(--k,var(--ink))}
.rs-axis,.rs-row{display:grid;grid-template-columns:minmax(0,200px) minmax(0,1fr) minmax(0,276px);gap:8px 22px;align-items:center}
.rs-axis{margin-top:14px;font-size:11px;font-weight:500;color:var(--muted)}
.rs-days{position:relative;grid-column:2;height:18px}.rs-days span{position:absolute;top:0;white-space:nowrap;padding-left:4px}.rs-days .n{padding:0;color:var(--ink);font-weight:700}
.rs-row{padding:13px 0;border-top:1px solid var(--line)}.rs-row:last-child{padding-bottom:2px}
.rs-who b{display:block;font-size:14px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.rs-who .nm{display:grid;grid-template-columns:18px minmax(0,1fr);align-items:center;gap:8px}
.rs-who .sub{font-size:12.5px;padding-left:26px;line-height:1.4}
.rs-track{position:relative;height:30px}
.rs-track::before{content:"";position:absolute;left:0;right:0;top:12px;height:6px;border-radius:99px;background:var(--track)}
.rs-day{position:absolute;top:-6px;bottom:-6px;width:0;border-left:1px dotted var(--axis);opacity:.7}
.rs-seg{position:absolute;top:12px;height:6px;border-radius:99px;background:var(--k)}
.rs-seg.late{opacity:.3;border-radius:0 99px 99px 0}.rs-seg.far{-webkit-mask-image:linear-gradient(90deg,#000,transparent);mask-image:linear-gradient(90deg,#000,transparent)}
.rs-gem{position:absolute;top:8px;width:14px;height:14px;margin-left:-7px;border:2px solid var(--panel);border-radius:4px}
.rs-end{position:absolute;top:6px;width:2px;height:18px;margin-left:-2px;border-radius:2px;background:var(--ink)}
.keys .rs-endk{width:2px;height:14px;border-radius:2px;background:var(--ink);margin:0 9px}
.rs-say .row{gap:4px 8px}.rs-say .row b{font-size:14px}.rs-say .sub{font-size:12.5px;margin-top:2px}
.rs-worth{display:flex;align-items:center;gap:9px;margin-top:6px;font-size:12px;color:var(--muted)}
.rs-worth .bar{position:relative;flex:none;width:72px;height:6px;border-radius:99px;background:var(--track)}
.rs-worth .bar i{position:absolute;left:0;top:0;bottom:0;border-radius:99px;background:var(--k)}.rs-worth .bar i.pj{opacity:.32}
.expired .lmeter{height:12px;margin:0;overflow:hidden}.expired .lmeter i{border-radius:0}
.expired .sum-head+.rs-row{margin-top:12px}.expired details{margin-top:10px}.expired summary{font-size:14px;color:var(--accent)}
.ex-say b{font-size:14px;color:var(--x)}.ex-say b.none{color:var(--muted)}.ex-say .sub{font-size:12.5px}
.rs-row.total{border-top:0;padding-top:6px}.total .rs-who .sub{padding-left:0}.total .ex-say b,.total .rs-who b{font-size:17px;letter-spacing:-.2px}
.pill.act{color:var(--on-accent);background:var(--accent)}
.card .alert.usenow{color:var(--accent);background:var(--soft)}
.alert.missing{display:flex;align-items:center;justify-content:space-between;gap:8px 14px;flex-wrap:wrap;margin-top:14px}
a{color:var(--accent);font-weight:600;text-underline-offset:2px}
@media(max-width:900px){.rs-row{grid-template-columns:1fr;gap:6px}.rs-axis{grid-template-columns:1fr}.rs-days{grid-column:1}.rs-who .sub{padding-left:0}}
@media(max-width:800px){.wrap{padding:18px 16px 36px}.panel,.signin{padding:17px 16px}.routing{grid-template-columns:1fr}.choice{grid-template-columns:80px 1fr 2fr;gap:5px}.choice>:last-child{grid-column:2/-1}}
@media(max-width:600px){.time{gap:2px;margin:-8px -8px 0;padding:7px}.seg{width:100%}.seg button{flex:1;height:40px;padding:0}.shown{width:100%;justify-content:space-between;min-height:34px}h2.lead{font-size:22px}.after-top{margin-top:24px}header{margin-bottom:16px;gap:8px}header,header .row{flex-wrap:nowrap}header .row{gap:6px}.version,#next:not(.work)>span,#updated:has(+#next.work){display:none}#updated,#next{font-size:12px;white-space:nowrap}#next>span{overflow:hidden;text-overflow:ellipsis}#refresh{flex:none;min-width:6em}.brand{flex:none;font-size:15px}.brand svg{flex:none;width:25px;height:25px;padding:4px}button{padding:6px 10px}.choice{grid-template-columns:1fr 1fr}.choice>:nth-child(n+3){grid-column:1/-1}.otherrow{grid-template-columns:1fr auto;gap:4px}.otherrow>:nth-child(2){grid-row:2;grid-column:1/-1}.keys{font-size:12px}.summary .event{padding:10px}.card-h .row{width:100%}}
@media(prefers-reduced-motion:no-preference){.pulse{animation:pulse 2.4s ease-out infinite}@keyframes pulse{0%{r:4.5;opacity:.55}70%{r:11;opacity:0}100%{r:11;opacity:0}}}
@media(prefers-reduced-motion:reduce){.busy .turn i{animation:none}.card.flash{animation:none;outline:3px solid var(--accent);outline-offset:3px}}
@media(forced-colors:active){.split>i{background:Highlight!important}.tc .ln,.tc .proj{stroke:CanvasText!important}}
</style>
</head>
<body>
<div class="wrap">
<header>
<h1 class="brand"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12a8.5 8.5 0 1 0 2.5-6M3.5 3.5V8H8"/><path d="M12 7.5V12l3 2"/></svg>Best Before <span class="version">v{{version}}</span></h1>
<div class="row"><span id="updated"></span><span id="next" role="timer" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words">Next refresh in </span><span id="left"></span></span></span><button id="refresh" type="button" hidden>Refresh</button></div>
</header>
<form id="signin" class="signin" hidden>
<h2 class="lead">See the next session</h2>
<p class="sub">Enter the management key to see which account gets the next session and why.</p>
<label for="key">Management key</label>
<div class="row"><input id="key" type="password" autocomplete="current-password"><button class="primary" type="submit">Sign in</button></div>
</form>
<div id="time" class="time" role="group" aria-label="Time shown" hidden></div>
<p id="msg" role="status"></p>
<main id="out"></main>
</div>
<div id="hint" class="hint" role="tooltip" hidden></div>
<div id="say" class="vh" role="status"></div>
<script>
"use strict";
const $ = s => document.querySelector(s);
const M = 6e4, H = 36e5, D = 864e5;
// Amber starts this many points below a gate.
const WARN = 10;
// typed means the key was entered on this page, which keeps it until the tab
// closes. Any other key is the Management Center's.
let key = "", typed = false;
try { key = sessionStorage.getItem("bestbefore-key") || ""; typed = !!key; } catch (e) {}
let last = null;
const opened = {};
// What the viewer picked, pinned, zoomed into or switched to a table outlives each refresh.
const ui = { picks: [], pin: null, tables: {}, zoom: {}, scroll: 0 };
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
  let redraw = 0;
  window.addEventListener("resize", () => { closeHint(); clearTimeout(redraw); redraw = setTimeout(() => drawIn($("#out")), 120); });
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

// ---------- elements and words ----------
function el(tag, cls, ...kids) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  return fill(e, ...kids);
}
// A moment among the kids becomes a <time>, and empty ones are left out.
function fill(e, ...kids) {
  for (const k of kids) if (k != null && k !== "") e.append(k.say ? timeOf(k) : k);
  return e;
}
const div = (cls, ...kids) => el("div", cls, ...kids);
const sub = (...kids) => div("sub", ...kids);
const bold = text => el("b", "", text);
const pill = (s, cls = "") => el("span", "pill " + cls, s);
const tier = x => x.tier ? pill("Tier " + x.tier, "tier") : null;
// fk names an element so keyboard focus can come back to it after a refresh.
function button(cls, fk, ...kids) {
  const b = el("button", cls, ...kids);
  b.type = "button";
  b.dataset.fk = fk;
  // The button takes the focus, and shows the tooltip of the time in it.
  for (const t of b.querySelectorAll("time")) t.removeAttribute("tabindex");
  return b;
}
function disclose(cls, title, ...body) {
  const s = el("summary", "", title);
  s.dataset.fk = "details:" + cls;
  const d = el("details", cls, s, ...body);
  d.open = !!opened[cls];
  d.addEventListener("toggle", () => { opened[cls] = d.open; });
  return d;
}
// An eye button that keeps an explanation off the page until the viewer
// hovers, focuses or taps it. Strings become paragraphs, and so do lists of
// strings and moments. Nodes go in as they are.
let aboutId = 0;
function about(topic, ...body) {
  const pop = div("pop", ...body.map(b => typeof b === "string" || Array.isArray(b) ? el("p", "", ...listed(b)) : b));
  pop.setAttribute("id", "about" + ++aboutId);
  pop.setAttribute("role", "tooltip");
  const b = button("eye", "about:" + topic, icon("eye"));
  b.setAttribute("aria-label", "About " + topic);
  b.setAttribute("aria-describedby", "about" + aboutId);
  const w = el("span", "about", b, pop);
  // A popover that would run past the right edge moves left, but never past the left one.
  const place = () => {
    pop.style.left = "";
    try {
      const r = pop.getBoundingClientRect(), vw = document.documentElement.clientWidth || window.innerWidth;
      const by = Math.min(r.right - vw + 8, r.left - 8);
      if (vw && by > 0) pop.style.left = -6 - by + "px";
    } catch (e) {}
  };
  b.addEventListener("pointerenter", place);
  b.addEventListener("focus", place);
  // It stays for a moment, because the way to it can cross what's beside it.
  let stay;
  w.addEventListener("pointerleave", e => {
    if (e.pointerType !== "mouse") return;
    w.classList.add("linger");
    clearTimeout(stay);
    stay = setTimeout(() => w.classList.remove("linger"), 400);
  });
  b.addEventListener("click", () => { w.classList.toggle("open"); place(); });
  return w;
}
const titled = (tag, cls, text, ab) => div("titled", el(tag, cls, text), ab);
const brands = {claude:"Claude",codex:"Codex",antigravity:"Antigravity",gemini:"Gemini",qwen:"Qwen",iflow:"iFlow",kimi:"Kimi",minimax:"MiniMax",xai:"xAI",vertex:"Vertex"};
const brand = p => brands[p] || p;
const all = p => [...p.places, ...(p.not_offered || [])];
const listed = v => [].concat(v ?? []);

// ---------- times ----------
const ms = t => typeof t === "number" ? t : Date.parse(t);
const form = o => { const f = new Intl.DateTimeFormat(undefined, o); return t => f.format(ms(t)); };
const HM = { hour: "2-digit", minute: "2-digit" };
const clock = form({ weekday: "short", ...HM }), shortDay = form({ month: "short", day: "numeric" });
const fmt = {
  day: form({ weekday: "short" }), time: form(HM), second: form({ ...HM, second: "2-digit" }),
  pct: v => v == null ? "?" : (v < 10 && v % 1 ? v.toFixed(1) : Math.round(v)) + "%",
};
const dates = [form({ weekday: "short", month: "short", day: "numeric" }), form({ weekday: "short", month: "short", day: "numeric", year: "numeric" })];
const zone = new Intl.DateTimeFormat(undefined, { timeZoneName: "shortOffset" });
function zoneName(t) {
  const part = zone.formatToParts(new Date(t)).find(p => p.type === "timeZoneName");
  return part ? part.value : "local time";
}
// The plugin's clock, so a wrong clock on the viewer's computer doesn't matter:
// the time in the last answer plus what has passed since it came.
let drift = 0;
const serverNow = () => Date.now() + drift;
// A moment without doubt: weekday, date and time, and the year when it isn't this one.
const longWhen = t => dates[new Date(ms(t)).getFullYear() === new Date(serverNow()).getFullYear() ? 0 : 1](t) + ", " + fmt.time(t);
// The same with the time zone. A moment less than two minutes off has seconds.
function exact(t, now = serverNow()) {
  t = ms(t);
  return (Math.abs(t - now) < 2 * M ? longWhen(t).replace(fmt.time(t), fmt.second(t)) : longWhen(t)) + " " + zoneName(t);
}
function duration(span) {
  const m = Math.max(0, Math.round(span / 60000));
  if (m >= 1440) return Math.floor(m / 1440) + "d " + Math.floor(m % 1440 / 60) + "h";
  if (m >= 60) return Math.floor(m / 60) + "h " + m % 60 + "m";
  return m ? m + "m" : "under 1m";
}
function ago(t, now) {
  const span = Math.max(0, now - ms(t));
  return (span < 60000 ? Math.floor(span / 1000) + "s" : duration(span)) + " ago";
}
// How far off a moment is: "in 1d 15h" or "3m ago".
const away = (t, now) => t > now ? "in " + duration(t - now) : ago(t, now);
// The same with a verb, which changes once the moment has passed.
const verb = (soon, past) => (t, now) => (t > now ? soon : past) + " " + away(t, now);

// A moment in a text. say(at, now) writes it, and goes on counting between reads.
// what says what happens then, for the tooltip. est marks an estimate, note adds
// a sentence, and quiet keeps the time out of the Tab order. lit(at, now) says when the
// text stands out, which can end between reads too.
const moment = (t, say, what, more) => ({ at: ms(t), say, what, ...more });
// The text itself when there is no time to show for it.
const dated = (t, text, what) => t ? moment(t, () => text, what) : text;
const moments = text => listed(text).filter(p => p.say);
const words = (text, now) => listed(text).map(p => p.say ? p.say(p.at, now) : p).join("");
const inFull = (m, now) => (m.est ? "About " : "") + exact(m.at, now);
// A <time> shows its moment in full on hover, focus or tap, with what happens then.
function timeOf(m) {
  const e = el("time", "when");
  e.textContent = e._said = m.say(m.at, serverNow());
  e.setAttribute("datetime", new Date(m.at).toISOString());
  if (!m.quiet) e.tabIndex = 0;
  if (m.lit) e.classList.toggle("lit", m.lit(m.at, serverNow()));
  e._moment = m;
  return hint(e, now => [inFull(m, now), m.what + ", " + away(m.at, now) + (m.note ? ". " + m.note : "")]);
}
// A name that shows in full when it's cut off.
function cutName(name) {
  const b = bold(name);
  return hint(b, () => b.scrollWidth > b.clientWidth ? [name] : []);
}
// The tooltip of a text with moments in it: each one in full, then the text.
const explain = text => now => [...moments(text).map(m => inFull(m, now)), words(text, now)];
// Rewrites each time whose text has changed, and the open tooltip.
function tickTimes(root) {
  const now = serverNow();
  for (const e of root.querySelectorAll("time")) {
    const s = e._moment && e._moment.say(e._moment.at, now);
    if (s && s !== e._said) e.textContent = e._said = s;
    if (s && e._moment.lit) e.classList.toggle("lit", e._moment.lit(e._moment.at, now));
  }
  if (hinted) showHint();
}

// The page's one small tooltip. lines(now) are its texts, and the first stands out.
function hint(e, lines) {
  e.dataset.hint = "";
  e._hint = lines;
  return e;
}
// Kept here, because a redraw can take it off the page with the explanation it is in.
const hintBox = $("#hint");
let hinted = null, hintBy = "", hintTimer = 0, described = null;
function showHint() {
  const box = hintBox, lines = hinted._hint(serverNow()).filter(Boolean);
  if (box._said !== lines.join("|")) box.replaceChildren(...lines.map((s, i) => el(i || lines.length < 2 ? "span" : "b", "", s)));
  box._said = lines.join("|");
  box.hidden = false;
  // Above its text, or below it when there is no room, and always inside the window. One
  // that belongs to the time control stays off all of it, so it never covers the arrows.
  const r = hinted.getBoundingClientRect(), off = (hinted.closest("#time") || hinted).getBoundingClientRect(), w = box.offsetWidth, above = off.top - box.offsetHeight - 7;
  const vw = document.documentElement.clientWidth || window.innerWidth;
  box.style.left = Math.max(8, Math.min(vw - w - 8, (r.left + r.right - w) / 2)) + "px";
  box.style.top = (above >= 4 ? above : off.bottom + 7) + "px";
}
function openHint(e, by) {
  clearTimeout(hintTimer);
  if (e === hinted) return;
  closeHint();
  if (!e._hint(serverNow()).some(Boolean)) return;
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
function selected(p, d) {
  if (d.stale || (d.routing.read && !d.routing.session_affinity)) return null;
  return p.next && p.places.find(x => x.id === p.next);
}

// ---------- charts ----------
const NS = "http://www.w3.org/2000/svg";
let uid = 0;
function S(tag, attrs, ...kids) {
  const e = document.createElementNS(NS, tag);
  if (attrs) for (const k in attrs) if (attrs[k] != null) e.setAttribute(k, attrs[k]);
  for (const k of kids) if (k != null) e.append(k);
  return e;
}
// Amber and red mean close to a limit. x is quota that will expire or has
// expired, which has a color of its own.
const RANK = { n: 0, g: 1, x: 1.5, a: 2, r: 3 };
const VAR = { g: "var(--g)", x: "var(--x)", a: "var(--a)", r: "var(--r)" };
const levelOf = (v, gate) => v == null ? null : v >= gate ? "r" : v >= gate - WARN ? "a" : "g";
const worst = (...lv) => lv.filter(Boolean).reduce((a, b) => !a || RANK[b] > RANK[a] ? b : a, null);
// Local midnight some days after the day t is in. Built from the date, because
// adding 24 hours is wrong when the clocks change and some zones skip midnight.
function midnight(t, days = 0) {
  const d = new Date(t);
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + days).getTime();
}
function dayTicks(x0, x1) {
  const out = [];
  for (let i = 0, t; (t = midnight(x0, i)) <= x1; i++) if (t >= x0) out.push(t);
  return out;
}
// Round local times every so many minutes. An hour the clocks skip has none.
function hourTicks(x0, x1, every) {
  const out = [];
  for (let i = 0, day; (day = midnight(x0, i)) <= x1; i++) {
    const d = new Date(day);
    for (let m = 0; m < 1440; m += every) {
      const t = new Date(d.getFullYear(), d.getMonth(), d.getDate(), 0, m);
      if (t >= x0 && t <= x1 && t.getHours() * 60 + t.getMinutes() === m) out.push(t.getTime());
    }
  }
  return out;
}
// The ticks of a time axis: the start of each day, with its date, or round hours on a
// chart of a few days, as close as their labels allow. The first date and the first
// one in a month name the month, and on a month's axis all do.
function timeTicks(x0, x1, pw) {
  const day = pw * D / (x1 - x0), step = x1 - x0 < 4 * D && [10, 15, 30, 60, 120, 180, 360, 720].find(m => day * m / 1440 >= 66);
  const every = step ? 1 : [1, 2, 3, 5, 7, 14].find(n => n * day >= 50) || 30;
  let month = null;
  const dated = t => {
    const m = new Date(t).getMonth(), named = m !== month || x1 - x0 > 16 * D;
    month = m;
    return { at: t, label: named ? shortDay(t) : fmt.day(t) + " " + new Date(t).getDate(), day: true };
  };
  if (!step) return dayTicks(x0, x1).filter((t, i) => i % every === 0).map(dated);
  return hourTicks(x0, x1, step).map(t => t === midnight(t) ? { ...dated(t), cls: "rstlab" } : { at: t, label: fmt.time(t) });
}
// Readings further apart than this leave a break in a line: a half-hourly
// sample, or one poll when polls are slower.
const gapOf = d => Math.max(45 * M, 1500 * (d.rules.refresh_seconds || 30));
// Rows of [unix seconds, weekly %, 5-hour %] as the charts use them.
const rowsAsPoints = rows => rows.map(h => ({ t: h[0] * 1000, w: h[1], s: h[2] }));
// An account's readings as [{t, w, s}] in ms, oldest first, up to its use now. A
// stretch without readings has one with nothing in it, where lines, tooltips and
// tables break. older are rows from the database, which has them marked already.
function readings(x, d, older) {
  const now = ms(d.now), w = x.week, s = x.five_hour, live = rowsAsPoints(x.history || []).filter(q => q.t <= now);
  const out = rowsAsPoints(older || []).filter(q => !live.length || q.t < live[0].t), joined = out.length;
  const add = q => {
    const last = out[out.length - 1];
    // The database's rows are up to an hour apart, so the first live one can be too.
    if (last && last.w !== null && q.t - last.t > (out.length === joined ? Math.max(gapOf(d), 90 * M) : gapOf(d))) out.push({ t: (last.t + q.t) / 2, w: null, s: null });
    out.push(q);
  };
  live.forEach(add);
  const last = out[out.length - 1];
  if ((w || s) && !(last && last.t >= now)) add({ t: now, w: w && !w.missing_use ? w.used_percent : null, s: s && !s.missing_use ? s.used_percent : null });
  return out;
}
// A line falls at its reset, and not on the way to the next reading, which can be an
// hour later.
function fallAt(pts, resets) {
  return pts.flatMap((q, i) => {
    const next = pts[i + 1], fell = next && q[1] != null && next[1] != null && next[1] < q[1] - 1;
    const reset = fell && resets.find(r => r > q[0] && r < next[0]);
    return reset ? [q, [reset, q[1]], [reset + 1, next[1]]] : [q];
  });
}
// The use at a moment, between the readings around it. It's unknown beside a
// missing one, and where it falls at an unknown moment it's the nearer one's.
function interp(pts, t) {
  if (!pts.length || t < pts[0][0] || t > pts[pts.length - 1][0]) return null;
  let lo = 0, hi = pts.length - 1;
  while (hi - lo > 1) { const m = (lo + hi) >> 1; if (pts[m][0] <= t) lo = m; else hi = m; }
  const [ta, va] = pts[lo], [tb, vb] = pts[hi];
  if (t === tb) return vb;
  if (t === ta) return va;
  if (va == null || vb == null) return null;
  if (vb < va - 1) return t - ta < tb - t ? va : vb;
  return va + (vb - va) * (t - ta) / (tb - ta);
}
// What stands out in a line: the highest use before each reset, and where it reaches
// the gate. name is whose line it is, in a chart with several.
function peaks(pts, gate, name) {
  const out = [];
  pts.forEach(([t, v], i) => {
    const next = pts[i + 1], prev = pts[i - 1];
    if (v == null) return;
    if (v >= gate && prev && prev[1] != null && prev[1] < gate) out.push({ t, text: (name ? name + " " : "") + "reaches " + gate + "%" });
    if (next && next[1] != null && next[1] < v - 1) out.push({ t, text: name ? name + "'s highest before its reset" : "highest before the reset" });
  });
  return out;
}
function nearest(arr, t) {
  let lo = 0, hi = arr.length - 1;
  if (hi < 0) return -1;
  while (hi - lo > 1) { const m = (lo + hi) >> 1; if (arr[m] <= t) lo = m; else hi = m; }
  return Math.abs(arr[lo] - t) <= Math.abs(arr[hi] - t) ? lo : hi;
}
// A window's straight-line projection from now, at the pace the plugin
// measured. Early in a window there is no pace yet, so no estimate (est), and
// a refused window stays refused.
function pace(w, now) {
  if (!w || !w.running || w.missing_use || !w.starts_at) return null;
  const start = Date.parse(w.starts_at), end = Date.parse(w.resets_at);
  const est = !w.blocked && w.pace_per_hour != null;
  const rate = est ? w.pace_per_hour / H : 0;
  return { start, end, used: w.used_percent, rate, est, at: t => w.used_percent + rate * (t - now), blocked: !!w.blocked };
}
// The range around a weekly forecast, or null without one: what may be unused at the reset,
// and the use in between, which widens in straight lines until then. A forecast that is
// at 100% long before the reset climbs faster than that, and the band goes along with it.
function rangeOf(w, now) {
  const low = w && w.projected_unused_low_percent, high = w && w.projected_unused_high_percent;
  if (!(high - low > 1)) return null; // no wider than the rounding
  const end = Date.parse(w.resets_at), used = w.used_percent, rate = (w.pace_per_hour || 0) / H, to = (v, t) => used + Math.max(0, 100 - v - used) * (t - now) / (end - now);
  const line = t => Math.min(100, used + rate * (t - now)), full = rate > 0 ? now + (100 - used) / rate : end;
  return { low, high, end, used, bend: full < end ? [full] : [], text: low + " to " + high + "%", at: t => [Math.min(to(high, t), line(t)), Math.max(to(low, t), line(t))] };
}
const RANGE = "The shaded band is where 8 in 10 weeks end. It comes from how far off this forecast was over the last 8 weeks, on all accounts together.";
// What a forecast says is unused, with its range.
const unusedText = (w, range) => range && !w.projected_unused_percent ? range.text : (range ? "about " : "") + w.projected_unused_percent + "%" + (range ? " (" + range.text + ")" : "");
const capital = s => s[0].toUpperCase() + s.slice(1);
function thresholdGrad(id, Y, gate) {
  const g = S("linearGradient", { id, gradientUnits: "userSpaceOnUse", x1: 0, x2: 0, y1: Y(0), y2: Y(100) });
  const a = Math.max(0, (gate - WARN) / 100), r = gate / 100;
  for (const [o, c] of [[0, "g"], [a, "g"], [a, "a"], [r, "a"], [r, "r"], [1, "r"]]) g.append(S("stop", { offset: o, style: "stop-color:" + VAR[c] }));
  return g;
}
// A line's parts between the missing readings.
function runs(pts) {
  const out = [];
  let run = [];
  for (const q of pts) {
    if (q[1] != null) run.push(q);
    else if (run.length) { out.push(run); run = []; }
  }
  if (run.length) out.push(run);
  return out;
}
const pathOf = (pts, X, Y) => runs(pts).map(r => r.map(([t, v], i) => (i ? "L" : "M") + X(t).toFixed(1) + " " + Y(v).toFixed(1)).join("")).join("");
const areaOf = (pts, X, Y, base) => runs(pts).map(r =>
  "M" + X(r[0][0]).toFixed(1) + " " + base + r.map(([t, v]) => "L" + X(t).toFixed(1) + " " + Y(v).toFixed(1)).join("") + "L" + X(r[r.length - 1][0]).toFixed(1) + " " + base + "Z").join("");
// Tooltip content: {rows: [{v, l, k: "g"|"a"|"r"|"m", color, dash}], note (one or a list), ahead}, under
// the moment in full and how far off it is. ahead means the numbers are projected. color
// is a series color for the key. Text goes in with textContent.
function tipFill(tip, c, t) {
  const now = serverNow();
  tip.replaceChildren(div("tt", exact(t, now)), div("ta", (Math.abs(t - now) < M ? "now" : away(t, now)) + (c.ahead ? ", at this pace" : "")));
  for (const r of c.rows || []) {
    const k = el("i", "k " + (r.k || "m") + (r.dash ? " dash" : ""));
    if (r.color) k.style.background = r.dash ? "repeating-linear-gradient(90deg," + r.color + " 0 4px,transparent 4px 7px)" : r.color;
    tip.append(div("tr", k, bold(r.v), el("span", "", r.l || "")));
  }
  for (const s of listed(c.note)) if (s) tip.append(div("tn", s));
}
// tall is the chart's height. A narrow chart would be hidden behind its tooltip, so
// there it goes below the chart, or above it at the bottom of the window.
function tipPlace(host, tip, px, py, tall) {
  tip.hidden = false;
  const hw = host.clientWidth, tw = tip.offsetWidth, th = tip.offsetHeight;
  if (hw < 520) {
    const { top } = host.getBoundingClientRect(), high = window.innerHeight || 0;
    if (top + tall + th + 8 <= high || top - th - 8 < 0) py = tall + 4;
    else py = -th - 4;
    tip.style.left = Math.max(0, Math.min(hw - tw, px - tw / 2)) + "px";
    tip.style.top = py + "px";
    return;
  }
  let left = px + 14;
  if (left + tw > hw) left = px - 14 - tw;
  tip.style.left = Math.max(0, left) + "px";
  tip.style.top = py + "px";
}

// Charts on the same time axis. Hovering one draws the same moment in the
// others, with each one's value beside its dot. A click pins the moment until
// it's clicked again, cleared, or Escape is pressed.
function syncGroup() {
  const g = { list: new Map(), pin: null, owner: null, onPin: null };
  g.add = (host, ctl) => g.list.set(host, ctl);
  g.others = (host, fn) => { for (const [h, c] of g.list) if (h !== host && h.isConnected) fn(c); };
  g.setPin = (t, host) => {
    g.pin = t;
    g.owner = t == null ? null : host;
    for (const [h, c] of g.list) if (h.isConnected) c.rest();
    if (g.onPin) g.onPin(t);
  };
  return g;
}

// Crosshair hover over a time axis.
function hover(o) {
  const grp = o.group;
  const ln = S("line", { class: "tc-cross", y1: o.top, y2: o.bottom });
  const dotsG = S("g");
  const g = S("g", { class: "tc-hover", style: "display:none" }, ln, dotsG);
  o.svg.append(g);
  // Dragging across the plot draws a brush; letting go zooms into it.
  const brush = S("rect", { class: "tc-brush", x: 0, y: o.top, width: 0, height: Math.max(0, o.bottom - o.top), style: "display:none" });
  const hit = S("rect", { x: o.x0px, y: 0, width: Math.max(0, o.x1px - o.x0px), height: o.svg.getAttribute("height"), fill: "transparent", style: "cursor:crosshair" });
  o.svg.append(brush, hit);
  const px = e => Math.max(o.x0px, Math.min(o.x1px, e.clientX - o.svg.getBoundingClientRect().left));
  // An event, such as a reset, draws the pointer from a few pixels away.
  const at = e => {
    const t = o.xInv(px(e)), near = o.events[nearest(o.events, t)];
    return nearest(o.snaps, near != null && Math.abs(o.X(near) - px(e)) <= 6 ? near : t);
  };
  let drag = null, dragged = false, before = null, finger = false;
  hit.addEventListener("pointerdown", e => {
    if (e.button) return;
    finger = e.pointerType === "touch";
    drag = px(e);
    dragged = false;
    try { hit.setPointerCapture(e.pointerId); } catch (err) {}
    show(at(e), e);
  });
  hit.addEventListener("pointermove", e => {
    if (drag != null && Math.abs(px(e) - drag) > 4) {
      dragged = true;
      const a = Math.min(drag, px(e));
      brush.setAttribute("x", a);
      brush.setAttribute("width", Math.abs(px(e) - drag));
      brush.style.display = "";
    }
    show(at(e), e);
  });
  const endDrag = (e, zoom) => {
    const a = drag;
    drag = null;
    brush.style.display = "none";
    if (zoom && dragged && a != null && Math.abs(px(e) - a) >= 8 && o.zoom) o.zoom(o.xInv(Math.min(a, px(e))), o.xInv(Math.max(a, px(e))));
  };
  hit.addEventListener("pointerup", e => endDrag(e, true));
  hit.addEventListener("pointercancel", e => { dragged = false; endDrag(e, false); });
  hit.addEventListener("pointerleave", e => { if (e.pointerType === "mouse" && drag == null) hide(); });
  // A drag ends in a click too; only a plain click pins. Both clicks of a
  // double-click pin, so that puts the pin back as it was. A tap needs no pin,
  // because its tooltip stays until the next tap.
  hit.addEventListener("click", e => {
    if (dragged) { dragged = false; return; }
    if (!o.pins || finger) return;
    if (!(e.detail > 1)) before = [grp.pin, grp.owner];
    togglePin();
  });
  hit.addEventListener("dblclick", () => {
    if (o.pins && before) grp.setPin(...before);
    o.zoom(null);
  });
  const tip = o.tip;
  let idx = -1;
  // A ghost draws the crosshair and labelled dots without the tooltip.
  function draw(i, ghost, e) {
    i = Math.max(0, Math.min(o.snaps.length - 1, i));
    idx = i;
    const t = o.snaps[i], px = o.X(t);
    const dots = o.dots ? o.dots(t) : [];
    const flip = px > o.x1px - 44;
    ln.setAttribute("x1", px);
    ln.setAttribute("x2", px);
    dotsG.replaceChildren(...dots.flatMap(d => [
      S("circle", { cx: px, cy: d.y, r: 4.5, class: "tc-hdot", "data-k": d.key, style: "fill:" + (d.color || VAR[d.lv] || "var(--ink)") }),
      ghost && d.label ? S("text", { x: px + (flip ? -8 : 8), y: d.y < o.top + 14 ? d.y + 15 : d.y - 7, "text-anchor": flip ? "end" : "start", class: "tc-vlab" }, d.label) : null,
    ].filter(Boolean)));
    g.style.display = "";
    if (ghost) { tip.hidden = true; return; }
    tipFill(tip, o.content(t), t);
    tipPlace(o.host, tip, px, o.tipY || 0, +o.svg.getAttribute("height"));
  }
  function clear() {
    g.style.display = "none";
    tip.hidden = true;
    idx = -1;
  }
  const pinned = () => grp ? grp.pin : null;
  // Back to the pinned moment, or to nothing.
  function rest() {
    const p = pinned();
    if (p == null || p < o.snaps[0] || p > o.snaps[o.snaps.length - 1]) clear();
    else draw(nearest(o.snaps, p), grp.owner !== o.host);
  }
  function show(i, e) {
    if (i < 0) return;
    draw(i, false, e);
    if (grp) { const t = o.snaps[idx]; grp.others(o.host, c => c.ghost(t)); }
  }
  function ghost(t) {
    if (t < o.snaps[0] || t > o.snaps[o.snaps.length - 1]) clear();
    else draw(nearest(o.snaps, t), true);
  }
  function hide() {
    rest();
    if (grp) grp.others(o.host, c => c.rest());
  }
  function togglePin() {
    if (idx < 0) return;
    const i = idx, t = o.snaps[i];
    grp.setPin(grp.pin === t && grp.owner === o.host ? null : t, o.host);
    show(i);
  }
  const start = () => nearest(o.snaps, o.focusAt ?? o.snaps[o.snaps.length - 1]);
  // Reads the moment out while the keyboard moves the crosshair.
  function go(i) {
    show(i);
    const t = o.snaps[idx], c = o.content(t);
    $("#say").textContent = [exact(t), ...(c.rows || []).map(r => r.v + " " + (r.l || "")), ...listed(c.note)].filter(Boolean).join(". ");
  }
  // A zoom by keyboard keeps the crosshair on its moment.
  function zoomKey(a, b) {
    const t = o.snaps[idx < 0 ? start() : idx];
    o.zoom(a, b, t);
  }
  const ctl = {
    show, hide, ghost, rest,
    at: t => go(nearest(o.snaps, t)),
    key(e) {
      const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key], day = { PageUp: -1, PageDown: 1 }[e.key], [a, b] = o.domain, w = b - a;
      const i = idx < 0 ? start() : idx, did = () => { e.preventDefault(); e.stopPropagation(); };
      if (e.shiftKey && step) return; // moves the time shown, not the crosshair
      if (step) { did(); go(i + step); }
      else if (day) { did(); go(nearest(o.snaps, sameTime(o.snaps[i], day))); }
      else if (e.key === "Home") { did(); go(0); }
      else if (e.key === "End") { did(); go(o.snaps.length - 1); }
      else if (o.pins && (e.key === "Enter" || e.key === " ")) { did(); if (idx < 0) go(i); togglePin(); }
      else if (e.key === "Escape") { if (o.pins && grp.pin != null) grp.setPin(null); hide(); }
      // + zooms in around the crosshair, - zooms back out, 0 shows the whole chart.
      else if (e.key === "+" || e.key === "=") { did(); zoomKey(o.snaps[i] - w / 4, o.snaps[i] + w / 4); }
      else if (e.key === "-") { did(); zoomKey(a - w / 2, b + w / 2); }
      else if (e.key === "0") { did(); zoomKey(null); }
    },
    focus() { if (idx < 0) show(start()); },
  };
  if (grp) grp.add(o.host, ctl);
  if (pinned() != null) rest();
  return ctl;
}

// The table twin of a chart: {cols: [...], rows: [[...], ...]}.
function tableOf(t) {
  const table = el("table", "tc-table");
  const head = table.createTHead().insertRow();
  for (const c of t.cols) head.append(el("th", "", c));
  const body = table.createTBody();
  for (const r of t.rows) { const tr = body.insertRow(); for (const c of r) tr.insertCell().textContent = c; }
  return div("tc-tablewrap", table);
}
// title names the chart, so a page with many of these buttons tells them apart.
function tableButton(fig, name, title) {
  const b = button("tbtn", "table:" + name);
  b.setAttribute("aria-label", title + " as a table");
  const set = on => {
    fig.classList.toggle("as-table", on);
    b.textContent = on ? "Chart" : "Table";
    b.setAttribute("aria-pressed", on);
  };
  set(!!ui.tables[name]);
  b.addEventListener("click", () => {
    const on = !fig.classList.contains("as-table");
    ui.tables[name] = on;
    set(on);
    if (!on) { fig._w = 0; fig._draw(); }
  });
  return b;
}

// A time chart. spec: name, title, x [t0, t1], y [0, 100], height, pad, series [{pts, gate, area,
// dash, alt, cls, color, key}], fans [{range, from, gate, color, cls, key}], bands [{from, to, lv}], xbands, refs, vrefs, dots, names(t0, t1), strips,
// marks (labels on the axis that must show), yTicks, tip(t), hoverDots(t), snaps, events (moments
// the pointer is drawn to), group (syncGroup), pins, zoomKey (charts with the same one zoom
// together), onDraw(svg), label, table.
// A series, dot or name with a key carries it as data-k, so the page can pick one out.
function timeChart(spec) {
  const fig = div("tc" + (spec.cls ? " " + spec.cls : ""));
  fig.dataset.chart = spec.name;
  fig._spec = spec;
  const box = div("tc-box");
  box.tabIndex = 0;
  box.dataset.fk = "chart:" + spec.name;
  // An application gets the arrow keys from a screen reader, which an image doesn't.
  box.setAttribute("role", "application");
  box.setAttribute("aria-roledescription", "chart");
  box.setAttribute("aria-label", spec.label || "Chart");
  box.style.height = (spec.height || 160) + "px";
  const tip = div("tip");
  tip.hidden = true;
  const unzoom = button("tbtn tc-zoom", "zoom:" + spec.name, "Reset zoom");
  unzoom.hidden = true;
  unzoom.addEventListener("click", () => { zoomTo(fig, null); box.focus({ preventScroll: true }); });
  fig._unzoom = unzoom;
  fig.append(box, tip, unzoom);
  if (spec.table) fig.append(tableOf(spec.table));
  box.addEventListener("keydown", e => fig._hover && fig._hover.key(e));
  box.addEventListener("focus", () => fig._hover && fig._hover.focus());
  box.addEventListener("blur", () => fig._hover && fig._hover.hide());
  fig._draw = () => drawTime(fig, box, tip, spec);
  return fig;
}
const zoomKey = spec => spec.zoomKey || spec.name;
// The narrowest a chart zooms: 1/200 of its full span, and never under 15 minutes.
const minSpan = spec => Math.max(15 * M, (spec.x[1] - spec.x[0]) / 200);
// The zoomed range, or null for the whole chart. A zoom that is no longer inside
// what the chart shows is dropped.
function zoomOf(spec) {
  const key = zoomKey(spec), z = ui.zoom[key], [f0, f1] = spec.x;
  if (!z) return null;
  const a = Math.max(f0, z[0]), b = Math.min(f1, z[1]);
  if (b - a >= minSpan(spec) - 1 && b - a < f1 - f0 - 1) return [a, b];
  delete ui.zoom[key];
  return null;
}
// Zooms a chart from a to b, or back out without them, together with the charts
// that share its zoom. The crosshair stays at t.
function zoomTo(fig, a, b, t) {
  const spec = fig._spec, key = zoomKey(spec), [f0, f1] = spec.x;
  if (a == null) delete ui.zoom[key];
  else {
    const half = Math.max(minSpan(spec), b - a) / 2, mid = Math.max(f0 + half, Math.min(f1 - half, (a + b) / 2));
    ui.zoom[key] = Object.assign([mid - half, mid + half], { by: spec.name });
  }
  if (fig._hover) fig._hover.hide();
  for (const f of document.querySelectorAll("#out [data-chart]")) if (zoomKey(f._spec) === key) { f._w = 0; f._draw(); }
  if (t != null && fig._hover) fig._hover.at(t);
}
// The same time of day some days on, which isn't 24 hours when the clocks change.
function sameTime(t, days) {
  const d = new Date(t);
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + days, d.getHours(), d.getMinutes()).getTime();
}
// About how wide a text is, which is enough to keep labels apart.
const wide = (s, px = 10.5) => s.length * px * .58;
// A long name beside a line loses its middle, because names often differ only at the end.
const clipped = s => s.length > 30 ? s.slice(0, 18) + "\u2026" + s.slice(-11) : s;
// Where a value beside its dot can go, and a name at the end of its line: [dx, dy, anchor].
const BESIDE = [[9, -8, "start"], [-9, -8, "end"], [9, 18, "start"], [-9, 18, "end"], [0, -13, "middle"], [0, 23, "middle"], [11, 4, "start"], [-11, 4, "end"], [9, -22, "start"], [-9, -22, "end"], [9, 32, "start"], [-9, 32, "end"]];
const ATEND = [[9, 4, "start"], [9, -9, "start"], [9, 17, "start"], [-8, -9, "end"], [9, -23, "start"], [32, -9, "start"], [32, -23, "start"], [-8, -23, "end"], [58, -9, "start"], [58, -23, "start"], ...[20, 33, 46, 59, 72, 85].flatMap(dy => [[-8, dy, "end"], [9, dy, "start"]])];
// How high each level stands in a status strip, so they differ without color.
const RISE = { g: 2.5, x: 4.5, a: 4.5, r: 7 };
function drawTime(fig, box, tip, spec) {
  const W = Math.round(box.clientWidth);
  if (!W || W === fig._w) return;
  fig._w = W;
  const HH = spec.height || 160;
  const pad = Object.assign({ l: 36, r: 14, t: 12, b: 24 }, spec.pad || {});
  const zoom = zoomOf(spec);
  fig.classList.toggle("zoomed", !!zoom);
  // Charts that zoom together have one button, on the chart that was dragged. When its
  // account has left the page, each of them has one.
  const by = zoom && ui.zoom[zoomKey(spec)].by;
  fig._unzoom.hidden = !zoom || by !== spec.name && [...document.querySelectorAll("#out [data-chart]")].some(e => e.dataset.chart === by);
  const [x0, x1] = zoom || spec.x, [y0, y1] = spec.y || [0, 100];
  // Lines that run to the right edge have their names in a margin beside it, where the
  // chart is wide enough.
  const names = spec.names ? spec.names(x0, x1).map(m => ({ ...m, text: clipped(m.text) })) : [], beside = W >= 620 ? names.filter(m => m.edge) : [];
  if (beside.length) pad.r = Math.max(...beside.map(m => wide(m.text))) + 30;
  const inX = t => t >= x0 && t <= x1;
  const pw = W - pad.l - pad.r, ph = HH - pad.t - pad.b;
  const X = t => pad.l + (t - x0) / (x1 - x0) * pw;
  const Xi = px => x0 + (px - pad.l) / pw * (x1 - x0);
  const Y = v => pad.t + (1 - (Math.max(y0, Math.min(y1, v)) - y0) / (y1 - y0)) * ph;
  const id = "tc" + ++uid;
  const svg = S("svg", { width: W, height: HH, viewBox: "0 0 " + W + " " + HH, "aria-hidden": "true" });
  const defs = S("defs");
  svg.append(defs);
  const grads = new Map();
  const grad = gate => {
    if (!grads.has(gate)) { const gid = id + "g" + grads.size; defs.append(thresholdGrad(gid, Y, gate)); grads.set(gate, gid); }
    return "url(#" + grads.get(gate) + ")";
  };
  const fade = id + "f";
  defs.append(S("linearGradient", { id: fade + "l", x1: 0, x2: 0, y1: 0, y2: 1 },
    S("stop", { offset: 0, "stop-color": "#fff", "stop-opacity": 0.42 }),
    S("stop", { offset: 1, "stop-color": "#fff", "stop-opacity": 0.02 })));
  defs.append(S("mask", { id: fade, maskUnits: "userSpaceOnUse", x: 0, y: 0, width: W, height: HH },
    S("rect", { x: 0, y: pad.t, width: W, height: ph, fill: "url(#" + fade + "l)" })));
  const hatch = id + "h";
  defs.append(S("pattern", { id: hatch, width: 6, height: 6, patternUnits: "userSpaceOnUse", patternTransform: "rotate(45)" },
    S("line", { x1: 0, y1: 0, x2: 0, y2: 6, style: "stroke:var(--line);stroke-width:2" })));
  // Time ahead is shaded, fading out to the right.
  const ahead = id + "a";
  defs.append(S("linearGradient", { id: ahead, x1: 0, x2: 1, y1: 0, y2: 0 },
    S("stop", { offset: 0, style: "stop-color:var(--grid);stop-opacity:1" }),
    S("stop", { offset: 1, style: "stop-color:var(--grid);stop-opacity:.3" })));
  // Data layers stay inside the plot, so a zoomed chart cuts its lines at the edges.
  const clip = id + "c";
  defs.append(S("clipPath", { id: clip }, S("rect", { x: pad.l, y: 0, width: pw, height: HH })));
  const layer = (cls, clipped) => { const g = S("g", { class: cls, "clip-path": clipped ? "url(#" + clip + ")" : null }); svg.append(g); return g; };
  const L = { xb: layer("xbands", 1), bands: layer("bands"), grid: layer("grid"), blank: layer("blanks", 1), area: layer("areas", 1), ref: layer("refs", 1), line: layer("lines", 1), mark: layer("marks", 1), lab: layer("labels") };

  for (const b of spec.xbands || []) {
    const a = X(Math.max(x0, b.from)), c = X(Math.min(x1, b.to));
    if (c > a) L.xb.append(S("rect", { x: a, y: pad.t, width: c - a, height: ph, style: "fill:url(#" + (b.hatch ? hatch + ")" : ahead + ");opacity:" + (b.op ?? 0.55)) }));
    // Halfway between the axis and the 50% line, which would strike it through.
    if (b.label && c - a > Math.max(60, wide(b.label))) L.blank.append(S("text", { x: (a + c) / 2, y: pad.t + ph * .75 + 4, "text-anchor": "middle", class: "blank" }, b.label));
  }
  for (const b of spec.bands || []) {
    const top = Y(Math.min(y1, b.to)), bot = Y(b.from);
    L.bands.append(S("rect", { x: pad.l, y: top, width: pw, height: Math.max(0, bot - top), style: "fill:" + VAR[b.lv] + ";opacity:" + (b.op ?? 0.09) }));
  }
  for (const v of spec.yTicks || []) {
    L.grid.append(S("line", { class: v === y0 ? "ax" : "gl", x1: pad.l, x2: W - pad.r, y1: Y(v), y2: Y(v) }));
    L.grid.append(S("text", { x: pad.l - 6, y: Y(v) + 3.5, "text-anchor": "end" }, v + "%"));
  }
  // The labels under the axis. Marks come first, and the others go where there is
  // room left. A mark too close to another moves right, or takes its place.
  let axis = [];
  const clash = (a, b) => axis.find(s => a < s.b + 7 && b + 7 > s.a);
  for (const tk of [...(spec.marks || []).filter(m => inX(m.at)), ...timeTicks(x0, x1, pw)]) {
    const px = X(tk.at), w = wide(tk.label) + (tk.cls ? 3 : 0);
    if (!tk.must) L.grid.append(S("line", { class: "gl v", x1: px, x2: px, y1: pad.t, y2: pad.t + ph }));
    let a = Math.max(pad.l - 2, Math.min(W - w - 1, tk.day ? px + 3 : px - w / 2));
    if (tk.day && (px + 3 + w > W || px > W - pad.r - 4)) continue; // the day that begins at the edge isn't shown
    const met = clash(a, a + w);
    if (met && !tk.must) continue;
    if (met && met.b + 8 + w <= W) a = met.b + 8;
    else if (met) axis = axis.filter(s => s !== met);
    axis.push({ a, b: a + w, tk });
  }
  for (const { a, tk } of axis) L.grid.append(S("text", { x: a, y: HH - 7, class: tk.cls || null }, tk.label));
  // What the other labels keep clear of: the lines in px, and the boxes of dots,
  // plates and the labels before them.
  const tracks = [], taken = [];
  function covered(b) {
    let n = b.x < pad.l || b.x + b.w > W || b.y < 1 || b.y + b.h > pad.t + ph ? 1e4 : 0;
    for (const o of taken) if (b.x < o.x + o.w && o.x < b.x + b.w && b.y < o.y + o.h && o.y < b.y + b.h) n += 1e3;
    for (const line of tracks) for (let i = 1; i < line.length; i++) {
      const [px, py] = line[i - 1], [qx, qy] = line[i];
      if (Math.max(px, qx) > b.x && Math.min(px, qx) < b.x + b.w && Math.max(py, qy) > b.y && Math.min(py, qy) < b.y + b.h) n += Math.min(b.w, Math.max(1, Math.abs(qx - px), Math.abs(qy - py)));
    }
    return n;
  }
  // The first of a label's places that covers nothing, or the one that covers least.
  function place(w, h, cx, cy, places) {
    let best = null;
    places.forEach(([dx, dy, side], i) => {
      const b = { x: cx + dx - (side === "end" ? w : side === "middle" ? w / 2 : 0), y: cy + dy - h * .8, w, h };
      b.n = covered(b) + i / 5;
      if (!best || b.n < best.n) best = b;
    });
    return best;
  }
  for (const r of spec.refs || []) {
    L.ref.append(S("line", { class: r.cls || "ref", x1: X(r.from ?? x0), x2: X(r.to ?? x1), y1: Y(r.y0 ?? r.y), y2: Y(r.y1 ?? r.y) }));
    if (r.label) L.lab.append(S("text", { x: r.lx ?? W - pad.r, y: Y(r.y ?? r.y1) + (r.ly ?? -5), "text-anchor": r.anchor || "end" }, r.label));
  }
  // Vertical marks with their labels on plates above the plot. A plate that
  // would cover an earlier one drops inside the plot.
  const plates = [];
  for (const v of (spec.vrefs || []).filter(v => inX(v.t))) {
    const px = X(v.t);
    L.ref.append(S("line", { class: v.cls || "nowl", x1: px, x2: px, y1: pad.t, y2: pad.t + ph }));
    if (!v.label) continue;
    const w = v.label.length * 5.8 + 13, x = Math.max(pad.l, Math.min(W - pad.r - w, px - w / 2));
    const y = plates.some(p => x < p.x + p.w + 4 && p.x < x + w + 4) ? pad.t + 3 : pad.t - 18;
    plates.push({ x, w });
    taken.push({ x, y, w, h: 15 });
    L.lab.append(S("rect", { x, y, width: w, height: 15, rx: 7.5, class: "plate " + (v.kind || "") }),
      S("text", { x: x + w / 2, y: y + 11, "text-anchor": "middle", class: "pl " + (v.kind || "") }, v.label));
  }
  // The range around a projection, fading out toward the reset.
  (spec.fans || []).forEach((f, i) => {
    const a = X(f.from), b = X(f.range.end), low = f.range.at(f.range.end)[0], fid = id + "r" + i;
    const top = [...f.range.bend, f.range.end].map(t => [t, f.range.at(t)[1]]);
    defs.append(S("linearGradient", { id: fid + "l", gradientUnits: "userSpaceOnUse", x1: a, x2: b, y1: 0, y2: 0 },
      S("stop", { offset: 0, "stop-color": "#fff", "stop-opacity": .34 }), S("stop", { offset: 1, "stop-color": "#fff", "stop-opacity": .1 })));
    defs.append(S("mask", { id: fid, maskUnits: "userSpaceOnUse", x: 0, y: 0, width: W, height: HH }, S("rect", { x: 0, y: 0, width: W, height: HH, fill: "url(#" + fid + "l)" })));
    L.area.append(S("path", { d: pathOf([[f.from, f.range.used], ...top, [f.range.end, low]], X, Y) + "Z", class: "fan" + (f.cls ? " " + f.cls : ""), "data-k": f.key, style: "fill:" + (f.gate != null ? grad(f.gate) : f.color), mask: "url(#" + fid + ")" }));
  });
  for (const s of spec.series || []) {
    if (!s.pts || !s.pts.length) continue;
    const paint = s.gate != null ? grad(s.gate) : s.color || "var(--bar)";
    if (s.area) { const d = areaOf(s.pts, X, Y, Y(y0)); if (d) L.area.append(S("path", { d, class: s.area === true ? null : s.area, "data-k": s.key, style: "fill:" + paint, mask: "url(#" + fade + ")" })); }
    const d = pathOf(s.pts, X, Y);
    if (d && !s.dash && !s.cls) L.line.append(S("path", { d, class: "glow", "data-k": s.key, style: "stroke:" + paint }));
    if (d) L.line.append(S("path", { d, class: s.cls || (s.dash ? "proj" : s.alt ? "ln alt" : "ln"), "data-k": s.key, style: "stroke:" + paint }));
    for (const r of runs(s.pts)) tracks.push(r.map(([t, v]) => [X(t), Y(v)]));
  }
  for (const m of (spec.dots || []).filter(m => inX(m.t))) {
    const cx = X(m.t), cy = Y(m.v), fill = m.color || VAR[m.lv] || "var(--ink)";
    if (m.pulse) L.mark.append(S("circle", { cx, cy, r: 4.5, class: "pulse", "data-k": m.key, style: "fill:" + fill }));
    if (!m.r) L.mark.append(S("circle", { cx, cy, r: 9, class: "halo", "data-k": m.key, style: "fill:" + fill }));
    L.mark.append(S("circle", { cx, cy, r: m.r || 4.5, class: "dot", "data-k": m.key, style: "fill:" + fill }));
    taken.push({ x: cx - 6, y: cy - 6, w: 12, h: 12 });
  }
  for (const m of (spec.dots || []).filter(m => m.label && inX(m.t))) {
    const b = place(wide(m.label, 11.5), 13, X(m.t), Y(m.v), BESIDE);
    taken.push(b);
    L.lab.append(S("text", { x: b.x, y: b.y + b.h * .8, class: "tc-lab" }, m.label));
  }
  // Each line's name, after a piece of the line. One that has no room near the line's
  // end shows once the line is picked out.
  const small = pw < 600, name = (m, x, y, spare) => L.lab.append(S("g", { class: "dlab" + (spare ? " spare" : ""), "data-k": m.key },
    S("line", { x1: x + 1.5, x2: x + 10.5, y1: y, y2: y, class: m.alt ? "alt" : null, style: "stroke:" + m.color }), S("text", { x: x + 16, y: y + 3.6 }, m.text)));
  for (const m of names.filter(m => !beside.includes(m))) {
    const put = places => place(wide(m.text) + 16, 12, X(m.t), Y(m.v), places), close = put(small ? ATEND.slice(0, 4) : ATEND);
    const spare = close.n >= (small ? 9 : 1e3), b = spare ? put(ATEND) : close;
    if (!spare) taken.push(b);
    name(m, b.x, b.y + 6, spare);
  }
  // In the margin each name is level with its line, or as near as the others let it be.
  const column = beside.map(m => ({ m, y: Y(m.v) })).sort((a, b) => a.y - b.y);
  column.forEach((c, i) => { if (i) c.y = Math.max(c.y, column[i - 1].y + 14); });
  for (let i = column.length - 1, low = pad.t + ph; i >= 0; i--) { column[i].y = Math.min(column[i].y, low); low = column[i].y - 14; }
  for (const c of column) name(c.m, W - pad.r + 8, c.y);
  // Status strips under the plot, one lane each: strips [{segs: [{from, to, lv}], color, key,
  // gems: [t]}]. A gem marks when a banked reset expires.
  // A lane's color marks it in the left gutter. A short spell is at least 2px wide and drawn
  // over calmer levels, so ten minutes at a gate still shows. Wider spells get a 2px gap where
  // the level changes. The closer to a gate, the taller.
  let bottom = pad.t + ph;
  (spec.strips || []).forEach((lane, li) => {
    const sh = 7, sy = pad.t + ph + 5 + li * (sh + 3);
    const round = id + "s" + li;
    defs.append(S("clipPath", { id: round }, S("rect", { x: pad.l, y: sy, width: pw, height: sh, rx: 3 })));
    const lit = S("g", { "clip-path": "url(#" + round + ")" }, S("rect", { x: pad.l, y: sy, width: pw, height: sh, class: "strip-track" }));
    const g = S("g", { class: "strip", "data-k": lane.key }, lit);
    if (lane.color) g.append(S("line", { x1: pad.l - 26, x2: pad.l - 10, y1: sy + sh / 2, y2: sy + sh / 2, class: "strip-key" + (lane.alt ? " alt" : ""), style: "stroke:" + lane.color }));
    const segs = lane.segs.filter(sg => sg.to > x0 && sg.from < x1).map(sg => ({ lv: sg.lv, a: X(Math.max(x0, sg.from)), c: X(Math.min(x1, sg.to)) }));
    const calm = segs.map((sg, i) => i).sort((i, j) => (RANK[segs[i].lv] || 0) - (RANK[segs[j].lv] || 0));
    for (const i of calm) {
      const sg = segs[i], h = RISE[sg.lv] || 0;
      let a = sg.a, c = sg.c;
      if (c - a < 2) { const m = (a + c) / 2; a = m - 1; c = m + 1; }
      lit.append(S("rect", { x: a, y: sy + sh - h, width: c - a, height: h, style: "fill:" + (VAR[sg.lv] || "var(--track)") }));
    }
    segs.forEach((sg, i) => {
      const next = segs[i + 1];
      if (next && next.lv !== sg.lv && next.a - sg.c < 1 && sg.c - sg.a >= 4 && next.c - next.a >= 4) lit.append(S("rect", { x: sg.c - 1, y: sy, width: 2, height: sh, class: "strip-gap" }));
    });
    for (const t of (lane.gems || []).filter(inX)) {
      const cx = X(t), cy = sy + sh / 2;
      g.append(S("path", { d: "M" + cx + " " + (cy - 5) + "l5 5-5 5-5-5z", class: "gem", style: "fill:" + lane.color }));
    }
    L.mark.before(g);
    bottom = sy + sh;
  });
  box.replaceChildren(svg);
  if (spec.onDraw) spec.onDraw(svg, fig);
  // The crosshair moves between the chart's own points and its events. A zoomed
  // chart adds 150 steps across it.
  const inOrder = list => [...new Set(list)].sort((a, b) => a - b), events = inOrder((spec.events || []).filter(inX)), points = (spec.snaps || []).filter(inX).concat(events);
  if (zoom) for (let i = 0; i <= 150; i++) points.push(Math.round(x0 + (x1 - x0) * i / 150));
  const snaps = inOrder(points);
  fig._hover = null;
  if (snaps.length && spec.tip) fig._hover = hover({
    host: fig, tip, svg, snaps, events, X, xInv: Xi, x0px: pad.l, x1px: W - pad.r, top: pad.t, bottom,
    content: spec.tip, tipY: spec.tipY, focusAt: spec.focusAt != null && inX(spec.focusAt) ? spec.focusAt : null, group: spec.group, pins: spec.pins,
    domain: [x0, x1], zoom: (a, b, t) => zoomTo(fig, a, b, t),
    dots: t => (spec.hoverDots ? spec.hoverDots(t) : []).filter(d => d.v != null).map(d => ({ y: Y(d.v), lv: d.lv, label: d.label, color: d.color, key: d.key })),
  });
}
function drawIn(root) {
  for (const g of root.querySelectorAll(".sum-order")) if (g._fit) g._fit();
  for (const f of root.querySelectorAll("[data-chart]")) if (f._draw) f._draw();
}

// ---------- status: green, amber and red ----------
const ICON = {
  g: '<circle cx="8" cy="8" r="6.3"/><path d="M5.3 8.2l1.8 1.8 3.6-3.9"/>',
  a: '<path d="M8 2.3l6.1 10.9H1.9z"/><path d="M8 6.7v2.8M8 11.4v.1"/>',
  r: '<circle cx="8" cy="8" r="6.3"/><path d="M5.2 8h5.6"/>',
  n: '<circle cx="8" cy="8" r="6.3"/><path d="M8 5.2v3.3M8 10.9v.1"/>',
  lose: '<path d="M4 2h8M4 14h8M4.8 2v2.2L8 8l3.2-3.8V2M4.8 14v-2.2L8 8l3.2 3.8V14"/>',
  next: '<path d="M2.8 8h9.6M8.9 4.5L12.4 8l-3.5 3.5"/>',
  reset: '<path d="M2.9 8.3a5.1 5.1 0 1 0 1.5-3.9"/><path d="M2.7 2.6v3h3"/>',
  down: '<path d="M8 2.8v10M4.2 9.2L8 13l3.8-3.8"/>',
  pin: '<path d="M8 1.8v12.4"/><circle cx="8" cy="8" r="2.4"/>',
  left: '<path d="M9.8 3.4L5.2 8l4.6 4.6"/>',
  right: '<path d="M6.2 3.4L10.8 8l-4.6 4.6"/>',
  cal: '<rect x="2.2" y="3.3" width="11.6" height="10.5" rx="2.2"/><path d="M2.4 6.9h11.2M5.4 1.8v2.8M10.6 1.8v2.8"/>',
  eye: '<path d="M1.3 8s2.5-4.6 6.7-4.6S14.7 8 14.7 8s-2.5 4.6-6.7 4.6S1.3 8 1.3 8z"/><circle cx="8" cy="8" r="2.1"/>',
};
function icon(name) {
  const s = S("svg", { viewBox: "0 0 16 16", class: "ic", "aria-hidden": "true" });
  s.innerHTML = ICON[name];
  return s;
}
// The two moments ahead of a window, for the texts that name them.
const gateTime = (w, gate, say = clock) => moment(w.gate_at, say, "It reaches the " + gate + "% gate at this pace", { est: true });
const weekEnds = (w, say, more) => moment(w.resets_at, say, "The weekly limit resets", more);
// One window's status. Red at the gate or refused; amber when on pace to
// reach the gate before the reset, or within WARN points of it.
function winStatus(w, gate) {
  if (!w) return null;
  const u = w.missing_use ? null : w.used_percent;
  if (w.blocked) return { lv: "r", label: "Refused", text: "The provider refused requests in this window." };
  if (u == null) return { lv: "n", label: "Use unknown", text: "The reading has a reset time but no use." };
  if (u >= gate) return { lv: "r", label: "At the gate", text: u + "% used. New sessions skip this account from " + gate + "%." };
  if (w.gate_at) return { lv: "a", label: "Fast pace", text: ["At this pace it reaches " + gate + "% ", gateTime(w, gate), ", before it resets."] };
  if (u >= gate - WARN) return { lv: "a", label: "Near limit", text: u + "% used, within " + WARN + " points of the " + gate + "% gate." };
  if (!w.running && !u) return { lv: "g", label: "Unused", text: "No window running. One starts on the next request." };
  return { lv: "g", label: "On track", text: "At this pace it stays under " + gate + "% until it resets." };
}
// What each account's use costs at API prices, hour by hour, from the Fair
// Share plugin. It's undefined until Fair Share answers, and null when it isn't
// on this proxy.
let spend;
// With less use than this to go by, the price of one percent is too rough to show.
const MIN_GAIN = 5;
const MONEY = "Dollars are at API prices, going by what Fair Share counted for the account this week. Use outside this proxy makes them read low.";
const dollars = (v, how = "about") => v < 1 ? "under $1" : how + " $" + Math.round(v).toLocaleString("en-US");
// A range of dollars, to two digits, because the price of a percent is rough too.
function dollarRange(low, high) {
  const n = v => "$" + (v < 10 ? Math.round(v) : +v.toPrecision(2)).toLocaleString("en-US");
  return high < 1 ? "under $1" : low < 1 ? "up to " + n(high) : n(low) === n(high) ? "about " + n(high) : n(low) + " to " + n(high);
}
// The cost of one percent of an account's week, or null when it isn't known.
// Cost and use both count from the start of the week, its last refill or the
// start of Fair Share's complete records, whichever is latest. The costs are
// hourly, so the count starts at the next full hour with readings around it.
function percentWorth(x, d) {
  if (!spend || !x || !x.week || ![spend.complete_since_ms, spend.hours_from_ms].every(t => Number.isFinite(t) && t > 0)) return null;
  const w = x.week, mine = spend.list.find(a => a && a.id === x.id), costs = mine && mine.costs_1h;
  if (!Array.isArray(costs) || !w.running || w.missing_use || !w.starts_at) return null;
  const now = ms(d.now), zero = spend.hours_from_ms, gap = gapOf(d);
  const began = Math.max(ms(w.starts_at), w.refilled_at ? ms(w.refilled_at) : 0);
  // The history has whole seconds, so the reading that showed a refill can be just before it.
  const pts = readings(x, d).filter(q => q.w != null && q.t > began - 1000).map(q => [q.t, q.w]);
  if (!pts.length || pts[pts.length - 1][0] < now) pts.push([now, w.used_percent]);
  for (let i = Math.max(0, Math.ceil((Math.max(began, spend.complete_since_ms) - zero) / H)); i < costs.length && zero + i * H < now; i++) {
    const t = zero + i * H, k = pts.findIndex(q => q[0] >= t);
    if (pts[k][0] !== t && (!k || pts[k][0] - pts[k - 1][0] > gap)) continue;
    const gain = w.used_percent - interp(pts, t), cost = costs.slice(i).reduce((a, b) => a + b, 0);
    return gain >= MIN_GAIN && cost > 0 ? cost / gain : null;
  }
  return null;
}
// Quota the week is about to lose. need is the pace that uses the week up to
// its gate by the reset, and rate the pace now, both in percent per hour. lv
// ranks the loss beside the window levels: a when more than LOSS points stay
// unused at the reset, or r in the week's last day. The first day of a week,
// or after a used reset refills it, is too early to call slow. worth is the
// price of the unused part in words, when it's known.
const LOSS = 10;
function lossOf(x, d) {
  const w = x.week, now = ms(d.now), gate = d.rules.gate_7d;
  if (!w || !w.running || w.missing_use || w.blocked || w.used_percent >= gate) return null;
  const left = ms(w.resets_at) - now, unused = w.projected_unused_percent;
  // A gate set below 100 - LOSS leaves more than LOSS unused at any pace, which isn't slow.
  const slow = unused != null && !w.gate_at && unused > Math.max(LOSS, 100 - gate);
  if (left <= 0) return null;
  const refilled = w.refilled_at && (!w.starts_at || ms(w.refilled_at) > ms(w.starts_at)), began = refilled ? w.refilled_at : w.starts_at;
  const out = { w, left, began, unused, range: rangeOf(w, now), need: (gate - w.used_percent) / (left / H), rate: w.pace_per_hour, lv: null, refilled };
  if (left <= D && slow) out.lv = "r";
  else if (began && now - ms(began) < D) out.lv = "n";
  else if (slow) out.lv = "a";
  if (out.lv === "a" || out.lv === "r") {
    const price = percentWorth(x, d);
    if (price && unused) out.worth = out.range ? dollarRange(out.range.low * price, out.range.high * price) : dollars(unused * price);
  }
  return out;
}
// Paces read per hour in a week's last day and per day before that.
function paceText(loss, v) {
  const perDay = loss.left > D, n = perDay ? v * 24 : v;
  return (n > 0 && n < 0.1 ? "<0.1" : n < 10 ? String(Math.round(n * 10) / 10) : Math.round(n)) + (perDay ? "%/day" : "%/h");
}
const needText = loss => "Use " + paceText(loss, loss.need) + " to finish it" + (loss.rate == null ? "" : ", now " + paceText(loss, loss.rate));
const lossLabel = loss => unusedText(loss.w, loss.range) + " will expire" + (loss.worth ? ", " + loss.worth : "");
function lossStatus(loss) {
  if (loss.lv === "n") return { lv: "n", label: loss.refilled ? "Just refilled" : "New week", text: ["This week " + (loss.refilled ? "was refilled " : "began "), moment(loss.began, () => "less than a day ago", loss.refilled ? "A reset refilled the week" : "The week began"), ", so it's too early to call its pace slow. " + needText(loss) + "."] };
  return { lv: "x", icon: "lose", lose: true, label: capital(lossLabel(loss)), text: ["At this pace " + (loss.range ? "about " : "") + loss.unused + "% of the week is still unused when it resets ", weekEnds(loss.w, away), "." + (loss.range ? " 8 in 10 weeks end between " + loss.range.low + " and " + loss.range.high + "%." : "") + " " + needText(loss) + "." + (loss.worth ? " The unused part is worth " + loss.worth + " at API prices." : "")] };
}
function statusOf(x, d) {
  if (x.why) return { lv: "n", label: x.why, text: x.why === "Disabled" ? "Turned off in the Management Center." : "The core paused this account for now." };
  if (x.group === "held back") return { lv: "r", label: "Held back", text: (x.reason || "At a gate") + "." };
  if (x.group === "no data") return { lv: "n", label: "No reading", text: "No quota reading from headers or the provider yet." };
  const ws = [winStatus(x.week, d.rules.gate_7d), winStatus(x.five_hour, d.rules.gate_5h)].filter(Boolean);
  if (!ws.length) return { lv: "n", label: "No reading", text: "" };
  let w = ws[0];
  for (const v of ws) if (RANK[v.lv] > RANK[w.lv]) w = v;
  // Quota about to expire outranks everything but a gate already reached.
  const loss = lossOf(x, d);
  if (loss && loss.lv && w.lv !== "r" && (loss.lv === "n" ? w.lv === "g" : RANK[loss.lv] >= RANK[w.lv])) return lossStatus(loss);
  // Both windows on track says so. One unknown window leaves the other's own words.
  if (w.lv === "g" && ws.length === 2 && ws.every(v => v.lv === "g") && !ws.every(v => v.label === "Unused")) return { lv: "g", label: "On track", text: "Both windows stay under their gates at this pace." };
  return w;
}
function statusPill(st) {
  const p = el("span", "pill st-" + st.lv + (st.lose ? " expiring" : ""), icon(st.icon || st.lv), st.label);
  return st.text ? hint(p, explain(st.text)) : p;
}
// Quota keeps expiring while an account is held back, refused or cooling down,
// so those show both labels. A disabled account was turned off on purpose.
const warnsOf = (x, loss) => !!loss && (loss.lv === "a" || loss.lv === "r") && x.why !== "Disabled";
function statusPills(x, d) {
  const st = statusOf(x, d), loss = lossOf(x, d);
  return !st.lose && warnsOf(x, loss) ? [statusPill(lossStatus(loss)), statusPill(st)] : [statusPill(st)];
}
const nextPill = () => el("span", "pill nextp", icon("next"), "Next");
function statusKey() {
  return div("statuskey",
    el("span", "", el("i", "sw g"), "On track"),
    el("span", "", el("i", "sw a"), "Near a gate, or on pace to reach one before it resets"),
    el("span", "", el("i", "sw r"), "Held back at a gate"),
    el("span", "", el("i", "sw x"), "On pace to let more than " + LOSS + "% of the week expire"));
}
// Projected status from now until end: where the weekly and 5-hour
// projections cross the amber band and the gate. A window without an
// estimate yet adds nothing, and the 5-hour window is known only until its
// reset.
function segments(x, d, now, end) {
  const known = p => p && (p.est || p.blocked) ? p : null;
  const pw = known(pace(x.week, now)), ps = known(pace(x.five_hour, now));
  const g7 = d.rules.gate_7d, g5 = d.rules.gate_5h;
  end = end ?? (pw ? pw.end : now + 7 * D);
  const cuts = new Set([now, end]);
  const add = t => { if (t > now && t < end) cuts.add(t); };
  const cross = (p, gate) => { if (p && p.rate > 0) for (const th of [gate - WARN, gate]) if (p.used < th) add(now + (th - p.used) / p.rate); };
  if (pw) { cross(pw, g7); add(pw.end); }
  if (ps) { cross(ps, g5); add(ps.end); }
  const lvAt = (p, t, gate) => !p || t >= p.end ? null : p.blocked ? "r" : levelOf(p.at(t), gate);
  const ts = [...cuts].sort((a, b) => a - b), out = [];
  for (let i = 0; i + 1 < ts.length; i++) {
    const mid = (ts[i] + ts[i + 1]) / 2, lw = lvAt(pw, mid, g7), ls = lvAt(ps, mid, g5), lv = worst(lw, ls);
    if (!lv) continue;
    const by = (RANK[ls] || 0) > (RANK[lw] || 0) ? "5-hour" : "weekly";
    const prev = out[out.length - 1];
    if (prev && prev.lv === lv && prev.by === by && prev.to === ts[i]) prev.to = ts[i + 1];
    else out.push({ from: ts[i], to: ts[i + 1], lv, by });
  }
  return out;
}

// ---------- next new session ----------
function reason(x, p, d) {
  if (p.places.length === 1) return "The core has only one available account.";
  if (x.group === "held back") return "Every account is held back. This one frees up first.";
  if (x.group === "no data") return "The other accounts are held back. This account has no quota reading.";
  if (x.tie_group && p.places.some(a => a.tie_group === x.tie_group && a.use_up_by)) return "The deadlines fall within " + d.rules.tie_hours + " hours of each other, counting banked resets. The 5-hour reset breaks the tie.";
  if (x.use_up_by) return ["It has a banked reset, which adds the most once this week is used up. The deadline for that comes first among ready accounts, ", moment(x.use_up_by, away, "The best time to have this week used up"), "."];
  if (x.tie_group) return "The weekly resets fall within " + d.rules.tie_hours + " hours of each other. The 5-hour reset breaks the tie.";
  if (!x.week?.running) return "No weekly window is running. The 5-hour reset and account order decide.";
  return ["Its week resets first among ready accounts, ", weekEnds(x.week, away), "."];
}
function mini(title, w, gate) {
  if (!w) return null;
  const st = winStatus(w, gate), used = w.missing_use ? null : w.used_percent;
  const bar = el("i");
  bar.style.width = Math.max(0, Math.min(100, used || 0)) + "%";
  bar.style.background = VAR[st.lv] || "var(--muted)";
  const m = el("span", "mini", title, el("span", "mt", bar), bold(used == null ? "?" : used + "%"));
  m.tabIndex = 0;
  return hint(m, explain([st.label + ". ", ...listed(st.text)]));
}
const switchWhen = (t, now) => (t > now ? "In about " + duration(t - now) : "Due " + ago(t, now)) + " · " + clock(t);
function summary(p, d) {
  const x = selected(p, d), card = el("article", "summary panel", el("h2", "", brand(p.provider)));
  if (!x) {
    const why = !p.places.length ? "No available accounts" : d.stale ? oldList(d) : d.routing.read && !d.routing.session_affinity ? "Session affinity is off" : "No account has a quota reading yet";
    card.append(div("name", p.places.length === 1 ? p.places[0].label : "The core decides"), sub(why, "."));
    return card;
  }
  const st = statusOf(x, d);
  card.append(div("name-row", div("name", x.label), ...statusPills(x, d), about("why " + brand(p.provider) + " picks " + x.label, reason(x, p, d), st.text)),
    div("minis", mini("Weekly", x.week, d.rules.gate_7d), mini("5-hour", x.five_hour, d.rules.gate_5h)));
  const e = p.projected_switch;
  if (e) {
    const label = id => p.places.find(a => a.id === id)?.label || id;
    const subject = e.account === x.id ? "This account" : label(e.account);
    const cause = e.window === "banked reset" ? "A banked reset of " + (e.account === x.id ? "this account" : subject) + " expires." : e.gate ? subject + " reaches the " + e.gate + "% " + e.window + " gate." : "The " + e.window + " window resets for " + (e.account === x.id ? "this account" : subject) + ".";
    card.append(div("event" + (e.gate ? " ev-a" : ""),
      div("evh", icon(e.gate ? "a" : "reset"), el("strong", "", moment(e.at, switchWhen, "New sessions go to " + label(e.to), { est: true, note: cause })), about("the " + brand(p.provider) + " switch", cause + " New sessions would go to " + label(e.to) + ".")),
      div("evto", icon("next"), bold(label(e.to)))));
  } else {
    const measured = [x.week, x.five_hour].some(w => w?.projected_unused_percent != null);
    let why = measured ? "No switch expected before the known windows reset." : "Not enough usage or reset data to predict a switch.";
    if (p.places.length < 2) why = "No other account is available to switch to.";
    card.append(div("event", why));
  }
  return card;
}

// ---------- weekly use of every subscription ----------
const COLORS = [1, 2, 3, 4, 5, 6, 7, 8].map(i => "var(--c" + i + ")");
// Colors follow the account, not its rank: providers in the API's order, then
// priority, then ID. An account without a weekly reading never draws a line, so it
// doesn't take one. From the ninth account on they come again, with a dashed line.
// Accounts that have left the pool take the next ones, in the order the page met them. One
// that the page met before the plugin knew its accounts counts once.
const left = [];
function identities(d) {
  const ids = new Map();
  ids.alt = new Set();
  d.providers.filter(p => p.quota_supported)
    .flatMap(p => all(p).filter(x => x.week).sort((a, b) => (b.priority || 0) - (a.priority || 0) || String(a.id).localeCompare(String(b.id))))
    .map(x => x.id).concat(left).filter((id, i, all) => all.indexOf(id) === i)
    .forEach((id, i) => { ids.set(id, COLORS[i % COLORS.length]); if (i >= COLORS.length) ids.alt.add(id); });
  return ids;
}
// The short line that stands for an account beside its name.
function swatch(ids, id) {
  const i = el("i", "sw-line" + (ids.alt.has(id) ? " alt" : ""));
  i.style.setProperty("--k", ids.get(id) || "var(--muted)");
  return i;
}
const shortName = (p, x) => brand(p.provider) + " " + String(x.label).split("@")[0];
// Short names by account ID. Two that would read the same are written out.
function namesOf(d, past = []) {
  const list = d.providers.flatMap(p => all(p).map(x => ({ id: x.id, short: shortName(p, x), full: brand(p.provider) + " " + x.label })));
  for (const a of past) if (!list.some(b => b.id === a.id)) list.push({ id: a.id, short: a.provider ? shortName(a, a) : String(a.label).split("@")[0], full: (a.provider ? brand(a.provider) + " " : "") + a.label });
  return new Map(list.map(a => [a.id, list.some(b => b !== a && b.short === a.short) ? a.full : a.short]));
}
const glide = () => typeof matchMedia === "function" && matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth";
function jump(id) {
  const target = [...document.querySelectorAll(".accounts [data-acct]")].find(e => e.dataset.acct === id);
  if (!target) return;
  // Clear of the time control, which is two lines high on a phone.
  target.style.scrollMarginTop = (parseFloat(getComputedStyle($("#time")).top) || 0) + $("#time").offsetHeight + 12 + "px";
  target.scrollIntoView({ behavior: glide(), block: "start" });
  target.focus({ preventScroll: true });
  target.classList.remove("flash");
  void target.offsetWidth;
  target.classList.add("flash");
  clearTimeout(target._flash);
  target._flash = setTimeout(() => target.classList.remove("flash"), 1900);
}
// Status from each reading: the worse of the weekly and 5-hour levels. A
// reading stands until the next one, and the last one until end.
function pastSegs(hist, g7, g5, end) {
  const segs = [];
  hist.forEach((q, i) => {
    const lw = levelOf(q.w, g7), ls = levelOf(q.s, g5), lv = worst(lw, ls), next = hist[i + 1], prev = segs[segs.length - 1];
    if (!lv) return;
    const by = lv === "g" ? "" : (RANK[ls] || 0) > (RANK[lw] || 0) ? "5-hour" : "weekly";
    const to = !next ? end : next.w == null && next.s == null ? q.t : next.t;
    if (prev && prev.lv === lv && prev.by === by && prev.to >= q.t) prev.to = Math.max(prev.to, to);
    else segs.push({ from: q.t, to, lv, by });
  });
  return segs;
}
// A reading more than two checks old. The plugin goes on recording the last known
// use, so nothing else shows that it isn't fresh.
const isOld = (w, d) => !!(w && w.observed_at) && ms(d.now) - ms(w.observed_at) > 2000 * (d.rules.usage_refresh_seconds || 600);
const readAge = (w, d) => isOld(w, d) ? [", read ", moment(w.observed_at, ago, "The last reading")] : [];
// A measured line in two parts: solid up to the last reading, and dotted from an old one to now.
function measured(pts, w, d, style) {
  if (!isOld(w, d)) return [{ pts, ...style }];
  const seen = ms(w.observed_at), i = pts.findIndex(q => q[0] > seen);
  return i < 0 ? [{ pts, ...style }] : [{ pts: pts.slice(0, Math.max(i, 1)), ...style }, { pts: pts.slice(Math.max(i, 1) - 1), ...style, area: null, cls: "old" }];
}
// What held an account back at a moment, or nearly did. The line is its week, so the
// 5-hour window is named, with its use as measured until some time.
const saysOf = (segs, shorts, until, loss) => t => {
  const sg = segs.find(sg => t >= sg.from && t < sg.to) || segs.find(sg => sg.to === t);
  if (!sg || sg.lv === "g") return "";
  if (sg.by === "loss") return ", " + lossLabel(loss);
  // The state is the last reading's, so its number is too.
  const read = sg.by === "5-hour" && t <= until ? shorts.findLast(q => q[0] <= t && q[1] != null) : null, v = read ? read[1] : null, short = "5-hour window" + (v == null ? "" : ", " + fmt.pct(v));
  if (sg.lv === "r") return ", held back" + (sg.by === "5-hour" ? " by its " + short : "");
  return sg.by === "5-hour" ? ", near the gate of its " + short : ", near its gate";
};
// One account's line: measured use, the projection to its reset, and its status. Its
// history stays after the week has ended. Null for an account with nothing to draw.
function lineOf(ctx, p, x) {
  const { d, now } = ctx, w = x.week || {}, run = pace(x.week, now), name = ctx.names.get(x.id), g7 = d.rules.gate_7d;
  const old = ctx.older && ctx.older.get(x.id), ended = (d.expired?.weeks || []).filter(e => e.account === x.id).map(e => ms(e.reset_at));
  const resets = ended.concat(old ? old.week_resets.map(t => t * 1000) : [], w.starts_at ? ms(w.starts_at) : []);
  const hist = readings(x, d, old && old.samples).filter(q => q.t >= ctx.from), pts = hist.map(q => [q.t, q.w]), shorts = hist.map(q => [q.t, q.s]), known = pts.filter(q => q[1] != null), line = fallAt(pts, resets);
  if (!run && !known.some(q => q[1] > 0)) return null;
  const proj = [], endV = run && run.est ? Math.min(100, run.at(run.end)) : null;
  if (endV != null) {
    for (let t = now; t < run.end; t += H) proj.push([t, Math.min(100, run.at(t))]);
    proj.push([run.end, endV]);
  }
  // Ahead of now, a strip also shows quota on its way to expiring.
  const loss = lossOf(x, d), losing = loss && (loss.lv === "a" || loss.lv === "r") ? loss : null;
  const ahead = !run ? [] : segments(x, d, now, run.end).map(sg => losing && RANK[losing.lv] > RANK[sg.lv] ? { ...sg, lv: "x", by: "loss" } : sg);
  const segs = pastSegs(hist, g7, d.rules.gate_5h, now).concat(ahead);
  const valueAt = t => t <= now ? interp(line, t) : endV != null && t <= run.end ? Math.min(100, run.at(t)) : null;
  const says = saysOf(segs, shorts, now, loss);
  const gems = (x.resets || []).filter(q => q.expires_at && q.action !== "scoped").map(q => ms(q.expires_at));
  const coming = [...(w.gate_at ? [{ t: ms(w.gate_at), text: name + " reaches " + g7 + "%" }] : []), ...(run ? [{ t: run.end, text: name + " resets" }] : []), ...gems.map(t => ({ t, text: name + "'s banked reset expires" }))];
  const missing = t => t < (known[0] || [now])[0] ? "No data" : t <= now ? "No reading" : !run ? "No week running" : t > run.end ? "New week" : "No estimate";
  // Its name goes to the end of the line: the reset or the chart's edge, or the last reading.
  const at = endV == null ? (known[known.length - 1] || [now])[0] : Math.min(run.end, ctx.to);
  return { p, x, w, run, id: x.id, group: brand(p.provider), label: x.label, color: ctx.ids.get(x.id) || "var(--muted)", alt: ctx.ids.alt.has(x.id), name, pts: line, proj, first: (known[0] || [now])[0], endV, range: endV == null ? null : rangeOf(w, now), loss, losing, segs, gems, coming, ended: [],
    past: peaks(pts, g7, name), used: w.missing_use || w.used_percent == null ? null : w.used_percent, tag: { t: at, v: valueAt(at) ?? 0 }, valueAt, says, missing };
}
// A chart's table from x0 to x1: a row for each of some round moments, and for each event
// with its text. valuesAt gives a moment's cells, or null to leave the row out. The time
// zone is in the head, or in each row when the clocks change in between.
function tableFrom(x0, x1, [time, ...cols], times, events, valuesAt, now) {
  const at = new Map(times.map(t => [t, []])), one = zoneName(x0) === zoneName(x1);
  for (const e of events) at.set(e.t, [...(at.get(e.t) || []), e.text]);
  const rows = [...at].sort((a, b) => a[0] - b[0]).flatMap(([t, texts]) => {
    const cells = valuesAt(t, texts.length > 0);
    return cells ? [[longWhen(t) + (one ? "" : " " + zoneName(t)), ...cells, [...(t > now ? ["projected"] : []), ...texts].join(", ")]] : [];
  });
  return { cols: [time + (one ? ", " + zoneName(x0) : ""), ...cols, "Note"], rows };
}
// What a week lost, in percent. A zero is left out of the JSON.
const lostOf = w => w.unused_percent ?? 100 - (w.used_percent ?? 0);
// Every account of the live answer by its ID.
const poolOf = d => new Map(d.providers.flatMap(p => all(p).map(x => [x.id, { p, x }])));
// The price of one percent of each account's week, where it's known.
const worthOf = d => new Map(d.providers.flatMap(p => all(p).map(x => [x.id, percentWorth(x, d)])));
// The time an account has no reading for, inside x0 to x1: before its first one, in the
// gaps the answer marks, and after its last.
function silences(pts, x0, x1, since) {
  const known = pts.filter(q => q[1] != null), wait = 90 * M, out = [];
  if (!known.length) return [{ from: x0, to: x1, label: "No readings" }];
  const [first] = known[0], [end] = known[known.length - 1];
  if (first - x0 > wait) out.push({ from: x0, to: first, label: since > x0 ? "No data before " + shortDay(since) : "No readings" });
  pts.forEach(([t, v], i) => { if (v == null && i && pts[i + 1] && pts[i - 1][1] != null && pts[i + 1][1] != null) out.push({ from: pts[i - 1][0], to: pts[i + 1][0], label: "No readings" }); });
  if (x1 - end > wait) out.push({ from: end, to: x1, label: "No readings" });
  return out;
}
// Where two lists of such times overlap.
const overlap = (a, b) => a.flatMap(p => b.map(q => ({ from: Math.max(p.from, q.from), to: Math.min(p.to, q.to), label: q.label })).filter(q => q.to > q.from));
const hatched = list => list.map(q => ({ ...q, hatch: true }));
// The same at now, where a chart has its own words for the time before its first reading.
const gapsIn = (pts, x0, now) => silences(pts, x0, now, 0).filter(q => q.from > x0);
// One account's line in a past time: what was measured, and the weeks that ended.
function pastLine(ctx, a) {
  const g7 = ctx.d.rules.gate_7d, name = ctx.names.get(a.id), hist = rowsAsPoints(a.samples), pts = hist.map(q => [q.t, q.w]), shorts = hist.map(q => [q.t, q.s]), known = pts.filter(q => q[1] != null);
  if (!known.length) return null;
  const segs = pastSegs(hist, g7, ctx.d.rules.gate_5h, known[known.length - 1][0]), since = a.since * 1000, resets = a.week_resets.map(t => t * 1000), line = fallAt(pts, resets);
  const [t, v] = known[known.length - 1], weeks = weeksOf(ctx.h, a);
  return { id: a.id, group: groupOf(a), label: a.label, w: {}, color: ctx.ids.get(a.id) || "var(--muted)", alt: ctx.ids.alt.has(a.id), name, pts: line, proj: [], first: known[0][0], endV: null, segs, gems: [], weeks,
    coming: resets.map(t => ({ t, text: name + (atEnd(weeks, t) ? " resets" : " starts a new week") })), past: peaks(pts, g7, name), used: null, tag: { t, v }, top: Math.max(...known.map(q => q[1])), quiet: silences(pts, ctx.from, ctx.to, since),
    ended: weeks.map(w => ({ t: ms(w.reset_at), v: w.used_percent ?? 0, lost: lostOf(w) })), valueAt: t => interp(line, t), says: saysOf(segs, shorts, Infinity), missing: t => t < since ? "No data yet" : "No reading" };
}
// Before its first account list the plugin knows nobody, so then no account is called gone.
const groupOf = a => a.listed ? brand(a.provider) : a.early ? "Waiting for the account list" : "No longer in the pool";
const weeksOf = (h, a) => h.weeks.filter(w => w.account === a.id);
// Whether a week ran its course until t. A banked reset can start a new one early instead.
const atEnd = (weeks, t) => weeks.some(w => Math.abs(ms(w.reset_at) - t) < H);
// The height of the plot itself. Each account adds a status strip under it.
const PLOT = 250;
// The main chart, with a card for each line under it. In a past time it has only what was
// measured, and the cards say how that went instead of who comes next.
function weekUse(ctx) {
  const { d, past, ranked, from: x0, to: x1 } = ctx, g7 = d.rules.gate_7d, now = past ? x1 : ctx.now;
  // Routing order: by provider, the next account first.
  const entries = past ? [] : ranked.flatMap(p => all(p).map(x => ({ p, x })));
  const lines = (past ? ctx.h.accounts.map(a => pastLine(ctx, a)) : entries.map(e => lineOf(ctx, e.p, e.x))).filter(Boolean);
  // Accounts that lose quota within a day, held back or not.
  const urgent = l => warnsOf(l.x, l.loss) && l.loss.lv === "r";
  const idle = entries.filter(e => !lines.some(l => l.id === e.x.id));
  const sec = el("section", "panel sum");
  ctx.drawn = new Set(lines.map(l => l.id));
  if (!lines.length) {
    sec.append(el("h2", "", "Weekly use"), sub(past ? "No readings in this time." : "No subscription has a weekly window running."));
    return sec;
  }
  const first = Math.min(...lines.map(l => l.first)), coming = lines.flatMap(l => l.coming);
  const events = [...(past ? [] : [{ t: now, text: "now" }]), ...coming, ...lines.flatMap(l => l.past)].filter(e => e.t >= x0 && e.t <= x1);
  // The crosshair moves by 10 minutes behind now and by half hours ahead of it. The first
  // reading is a few minutes inside the chart and so is the last past one, and it stops
  // there. An account that was silent by then doesn't hold it back from the others.
  const near = 90 * M, around = (list, t) => list.filter(q => Math.abs(q - t) < 15 * M), starts = lines.map(l => l.first).filter(t => t - x0 < near), stops = past ? lines.map(l => l.tag.t).filter(t => x1 - t < near) : [];
  const begin = starts.length ? Math.max(...around(starts, Math.min(...starts))) : x0, stop = stops.length ? Math.min(...around(stops, Math.max(...stops))) : now, snaps = [begin, stop, ...events.map(e => e.t)];
  for (let t = Math.ceil(begin / (10 * M)) * 10 * M; t < stop; t += 10 * M) snaps.push(t);
  for (let t = Math.ceil(now / (30 * M)) * 30 * M; t <= x1 && !past; t += 30 * M) snaps.push(t);
  const series_ = [], dots = [];
  for (const l of lines) {
    series_.push(...measured(l.pts, l.w, d, { color: l.color, key: l.id, area: "ar", alt: l.alt }), { pts: l.proj, color: l.color, key: l.id, dash: true });
    if (l.used != null) dots.push({ t: now, v: l.used, color: l.color, key: l.id });
    if (l.endV != null) dots.push({ t: l.run.end, v: l.endV, color: l.color, key: l.id, r: 3.5 });
    if (l.w.gate_at) dots.push({ t: ms(l.w.gate_at), v: g7, lv: "r", key: l.id, r: 3.5 });
    // At the reset, a bar from the line's end up to the gate is the quota that expires.
    if (l.losing) series_.push({ pts: [[l.run.end, l.endV], [l.run.end, g7]], color: VAR.x, key: l.id, cls: "loss" });
    // A week that ended has the same bar, for what did expire.
    for (const e of l.ended) {
      if (e.lost > LOSS && e.v < g7) series_.push({ pts: [[e.t, e.v], [e.t, g7]], color: VAR.x, key: l.id, cls: x1 - x0 > 15 * D ? "loss thin" : "loss" });
      dots.push({ t: e.t, v: e.v, color: l.color, key: l.id, r: 3.5 });
    }
  }
  const cells = (t, event) => event || lines.some(l => l.valueAt(t) != null) ? lines.map(l => { const v = l.valueAt(t); return v == null ? l.missing(t) : fmt.pct(v); }) : null;
  const ends = l => past ? "highest " + fmt.pct(l.top) + (l.ended.length ? ", " + l.ended.map(e => fmt.pct(e.lost) + " expired at the reset " + exact(e.t)).join(", ") : "") : l.used == null ? "use unknown" : l.used + "% now, " + (!l.run ? "no week running" : l.w.gate_at ? "reaches the " + g7 + "% gate about " + exact(l.w.gate_at) : (l.endV == null ? "no estimate yet, resets " : (l.range ? unusedText(l.w, l.range) : Math.round(100 - l.endV) + "%") + " unused at the reset ") + exact(l.w.resets_at));
  const grp = ctx.group || syncGroup();
  let hovered = null;
  const picks = () => ui.picks.filter(id => lines.some(l => l.id === id));
  // Lines that end at the top have their names above the plot, in two rows when there are many.
  const legend = div("sum-legend"), over = past ? 12 : lines.length > 4 ? 34 : 20, under = 32 + lines.length * 10, tall = over + PLOT + under;
  const fig = timeChart({
    name: "sum", zoomKey: past ? "past" : null, cls: "sumc", height: tall, pad: { l: 34, r: 14, t: over, b: under }, x: [x0, x1], y: [0, 100], yTicks: [0, 50],
    bands: [{ from: g7 - WARN, to: g7, lv: "a", op: .1 }, { from: g7, to: 100, lv: "r", op: .16 }],
    // In the past, the times no account has a reading for are hatched.
    xbands: past ? hatched(lines.map(l => l.quiet).reduce(overlap)) : [{ from: now, to: x1, op: .5 }].concat(first > x0 + 90 * M ? [{ from: x0, to: first, hatch: true, label: ctx.missing || "No data before " + shortDay(first) }] : [], hatched(lines.map(l => silences(l.pts, x0, now, 0)).reduce(overlap)).filter(q => q.from >= first)),
    refs: [{ y: g7, label: g7 + "%", lx: 28, anchor: "end", ly: 3.5 }],
    vrefs: past ? [] : [{ t: now, label: ctx.nowText }],
    // With several accounts, a range shows once its line is picked out.
    series: series_, dots, fans: lines.filter(l => l.range).map(l => ({ range: l.range, from: now, color: l.color, key: l.id, cls: lines.length > 1 ? "ar" : null })),
    // A name stands where its line ends, or where a zoomed chart cuts it.
    names: (a, b) => lines.flatMap(l => {
      const t = Math.min(l.tag.t, b), v = t === l.tag.t ? l.tag.v : l.valueAt(t);
      // Past readings stop up to an hour before the edge.
      return t >= a && v != null ? [{ t, v, edge: t >= b - (past ? 90 * M : 0), text: l.name, color: l.color, alt: l.alt, key: l.id }] : [];
    }),
    strips: lines.map(l => ({ segs: l.segs, color: l.color, alt: l.alt, key: l.id, gems: l.gems })),
    snaps, events: coming.map(e => e.t), group: grp, pins: true, focusAt: past ? Math.max(...lines.map(l => l.tag.t)) : now, tipY: over + 6,
    tip: t => {
      // Accounts without a value at this moment share a line for each reason.
      const known = lines.filter(l => l.valueAt(t) != null), why = new Map();
      for (const l of lines) if (!known.includes(l)) why.set(l.missing(t), [...(why.get(l.missing(t)) || []), l.name]);
      return {
        ahead: t > now,
        rows: known.map(l => ({ color: l.color, dash: l.alt || t > now, v: fmt.pct(l.valueAt(t)), l: l.name + l.says(t) })),
        note: events.filter(e => e.t === t && e.text !== "now").map(e => e.text + ".").concat([...why].map(([k, names]) => k + ": " + names.join(", ") + ".")),
      };
    },
    hoverDots: t => lines.map(l => { const v = l.valueAt(t); return v == null ? null : { v, color: l.color, key: l.id }; }).filter(Boolean),
    onDraw: () => paint(),
    label: "Weekly use of every subscription" + (past ? ". " : " in use. ") + ctx.spanText + ". " + lines.map(l => l.name + ": " + ends(l)).join(". ") + ".",
    table: tableFrom(x0, x1, ["Time", ...lines.map(l => l.name)], hourTicks(x0, x1, x1 - x0 > 15 * D ? 1440 : x1 - x0 > 3 * D ? 720 : 120).concat(stops.length ? stop : []), events, cells, now),
  });
  fig.style.setProperty("--list", tall + "px");
  // Picking accounts brings their lines forward and fades the others.
  function paint() {
    const on = picks(), keys = hovered ? [...(on.length > 1 ? on : []), hovered] : on;
    fig.classList.toggle("focus", !!keys.length);
    for (const e of fig.querySelectorAll("svg [data-k]")) {
      e.classList.toggle("off", !!keys.length && !keys.includes(e.dataset.k));
      if (e.classList.contains("ar")) e.classList.toggle("on", keys.includes(e.dataset.k));
    }
    for (const it of legend.querySelectorAll(".sum-item")) {
      it.classList.toggle("on", on.includes(it.dataset.k));
      it.querySelector(".sum-pick").setAttribute("aria-pressed", on.includes(it.dataset.k));
    }
    legend.classList.toggle("picking", !!on.length);
  }
  // The cards run left to right in the order accounts get new sessions, counted
  // from 1 for each provider. A disabled account gets none, so it has no number.
  const provs = new Map();
  for (const l of lines) {
    if (!provs.has(l.group)) {
      const row = div("sum-row"), prov = div("sum-prov", el("span", "sub", l.group), row);
      provs.set(l.group, { row, prov, n: 0 });
      legend.append(prov);
    }
    const group = provs.get(l.group), n = !past && l.p.places.includes(l.x) ? ++group.n : 0;
    const pick = button("sum-pick", "pick:" + l.id, ...(past ? pastItem(ctx, l) : orderItem(ctx, l, n)));
    // A click picks one account, or lets it go. With Shift, Command or Control it adds
    // one to the others or takes it away, to compare them.
    pick.addEventListener("click", e => {
      const on = ui.picks.includes(l.id), more = e && (e.shiftKey || e.metaKey || e.ctrlKey);
      ui.picks = more ? on ? ui.picks.filter(k => k !== l.id) : [...ui.picks, l.id] : on && picks().length === 1 ? [] : [l.id];
      paint();
    });
    pick.addEventListener("pointerenter", () => { hovered = l.id; paint(); });
    pick.addEventListener("pointerleave", () => { hovered = null; paint(); });
    const go = button("sum-go", "card:" + l.id, icon("down"));
    hint(go, () => ["Jump to this account's card"]).setAttribute("aria-label", l.label + ", " + l.group + ". Jump to its card.");
    go.addEventListener("click", () => jump(l.id));
    const item = div("sum-item" + (!past && urgent(l) ? " lose-r" : ""), pick, go);
    item.dataset.k = l.id;
    item.style.setProperty("--k", l.color);
    group.row.append(item);
    group.prov.style.setProperty("--n", group.row.children.length);
  }
  // The strip scrolls sideways when the cards don't fit. The button counts the
  // cards past its right edge, and turns purple when one of them loses quota within a day.
  const moreText = el("span"), more = button("sum-more", "more-accounts", moreText, icon("next"));
  const order = div("sum-order", div("sum-bar", el("h3", "", past ? "Highest use, and what expired" : "Order for new sessions"), more), legend);
  const fits = () => legend.scrollWidth <= legend.clientWidth + 2;
  const atEnd = () => legend.scrollLeft + legend.clientWidth >= legend.scrollWidth - 2;
  const label = () => {
    const edge = legend.getBoundingClientRect().right + 2;
    const past = [...legend.querySelectorAll(".sum-item")].filter(i => i.getBoundingClientRect().right > edge);
    const losing = past.filter(i => i.classList.contains("lose-r")).length;
    more.hidden = fits();
    legend.classList.toggle("more", !fits());
    more.classList.toggle("end", atEnd());
    more.classList.toggle("lose", !atEnd() && losing > 0);
    moreText.textContent = atEnd() ? "Back to the first" : past.length + " more" + (losing ? ", " + losing + " expiring" : "");
  };
  more.hidden = true;
  legend.addEventListener("scroll", () => { ui.scroll = legend.scrollLeft; label(); });
  more.addEventListener("click", () => legend.scrollTo({ left: atEnd() ? 0 : legend.scrollLeft + legend.clientWidth * .8, behavior: glide() }));
  order._fit = () => {
    if (!legend.clientWidth) return; // the page is hidden, and showing it resizes it
    legend.scrollLeft = ui.scroll;
    label();
  };

  const chipText = el("span", "", "");
  const clearPin = button("tbtn", "clear-pin", "Clear");
  clearPin.addEventListener("click", () => grp.setPin(null));
  const chip = div("pinchip", icon("pin"), chipText, clearPin);
  chip.setAttribute("role", "status");
  const showPin = t => {
    chip.hidden = t == null;
    chipText.replaceChildren();
    if (t != null) fill(chipText, "Pinned at ", moment(t, longWhen, "The pinned moment"), t > now ? ", projected" : "");
  };
  grp.onPin = t => { ui.pin = t; showPin(t); };
  if (ui.pin != null && ui.pin >= x0 && ui.pin <= x1) {
    grp.pin = ui.pin;
    grp.owner = fig;
  } else ui.pin = null;
  showPin(grp.pin);
  const keys = div("keys",
    el("span", "", el("span", "lk ink"), "Measured"),
    past ? null : el("span", "", el("span", "lk ink dash"), "At this pace"),
    lines.some(l => l.range) ? el("span", "", el("i", "fank"), "Likely range" + (lines.length > 1 ? " of the account you point at" : "")) : null,
    lines.some(l => isOld(l.w, d)) ? el("span", "", el("span", "lk dot"), "No newer reading") : null,
    el("span", "", el("i", "rdot"), "Weekly reset"),
    el("span", "", el("span", "lk gatek"), "Gate, " + g7 + "%"),
    el("span", "", el("i", "losek"), past ? "Expired unused" : "Expires unused at this pace"),
    el("span", "", el("i", "lanek", el("b"), el("b"), el("b")), "Status strips, one per account: on track, near a gate, held back"),
    lines.some(l => l.gems.length) ? el("span", "", el("i", "gemk"), "A banked reset expires") : null);
  // The key comes first, because it's what most viewers open this for.
  const says = past ? [
    "The gates are today's settings. The plugin doesn't record what they were before.",
    lines.some(l => l.ended.some(e => e.lost > 0) && ctx.worth.get(l.id)) ? MONEY : null,
    "Drag across a chart to zoom in on all of them, and click to pin a moment. Shift-click compares accounts.",
  ] : [
    "Pace is use over the last 24 hours, or over the time that's left on a week's last day.",
    lines.some(l => l.range) ? RANGE : null,
    lines.some(l => l.loss && l.loss.worth) ? MONEY : null,
    "Drag across the chart to zoom in, and click to pin a moment. Shift-click compares accounts.",
  ];
  sec.append(div("sum-head", titled("h2", "", "Weekly use", about("weekly use", keys, ...says)), div("row", chip, tableButton(fig, "sum", "Weekly use"))), fig);
  if (ctx.failed) sec.append(couldnt(ctx.failed));
  sec.append(order);
  if (idle.length) sec.append(div("sum-idle", "Not in use: " + idle.map(e => brand(e.p.provider) + " " + e.x.label + (e.x.week?.running ? "" : ", no week running")).join("; ") + "."));
  return sec;
}

// Whether the proxy uses an account right now. What the page knows can be a minute and a
// half old: the plugin rereads the core every 30 seconds, and the page the plugin every minute.
const inUse = (t, now) => now - t < 3 * M;
const lastUsed = x => x.last_used_at ? div("used", moment(x.last_used_at, (t, now) => inUse(t, now) ? "Active now" : "Used " + ago(t, now), "The proxy's last response from this account", { lit: inUse })) : null;
// The 5-hour window under the week: a thinner bar with its own gate.
function fiveHours(s, d, color) {
  if (!s) return null;
  if (s.missing_use) return div("n five", "5-hour use unknown");
  if (!s.running && !s.used_percent && !s.blocked) return div("n five", "No 5-hour window running");
  const bar = el("span", "lmeter"), used = el("i"), gate = el("b");
  used.style.width = Math.min(100, s.used_percent) + "%";
  used.style.background = color;
  gate.style.left = "calc(" + d.rules.gate_5h + "% - 1px)";
  bar.append(used, gate);
  return div("five", bar, div("n m", el("span", "", el("strong", "", s.used_percent + "%"), " of 5h", ...readAge(s, d)), el("span", "left", s.running ? moment(s.resets_at, (t, now) => t > now ? duration(t - now) + " left" : "reset " + ago(t, now), "The 5-hour window resets") : "reset time unknown")));
}
// An order card: a bar of this week's use, solid now, faint to the reset at this pace,
// hatched for what expires, and a red tick at the gate.
function orderItem(ctx, l, n) {
  const { d } = ctx, { x, w } = l, g7 = d.rules.gate_7d, next = selected(l.p, d) === x;
  const bar = el("span", "lmeter"), nowI = el("i"), endI = el("i", "pj"), gateB = el("b"), loseI = l.losing ? el("i", "lose") : null;
  nowI.style.width = Math.min(100, l.used ?? 0) + "%";
  nowI.style.background = endI.style.background = l.color;
  endI.style.width = (l.endV == null ? 0 : Math.min(100, l.endV)) + "%";
  gateB.style.left = "calc(" + g7 + "% - 1px)";
  if (loseI) {
    loseI.style.left = l.endV + "%";
    loseI.style.width = Math.max(0, g7 - l.endV) + "%";
    bar.append(loseI);
  }
  bar.append(endI, nowI, gateB);
  return [
    div("t", n ? el("span", "sum-n" + (next ? " first" : ""), String(n)) : null, swatch(ctx.ids, l.id), hint(bold(x.label), () => [x.label, l.group + (n ? ", number " + n + " in line for new sessions" : ", gets no new sessions")])),
    lastUsed(x),
    div("p", ...statusPills(x, d), next ? nextPill() : null),
    bar,
    div("n m", el("span", "", el("strong", "", l.used == null ? "?" : l.used + "%"), " used", ...readAge(w, d)), el("span", "left", l.run ? weekEnds(w, (t, now) => t > now ? duration(t - now) + " left" : "reset " + ago(t, now)) : "no week running")),
    l.loss ? div("n need", needText(l.loss)) : null,
    fiveHours(x.five_hour, d, l.color)];
}
// A card for a past time: how high the account went, and what its weeks lost.
function pastItem(ctx, l) {
  const bar = el("span", "lmeter"), top = el("i"), gate = el("b"), n = l.weeks.length, lost = l.weeks.reduce((sum, w) => sum + lostOf(w), 0), price = ctx.worth.get(l.id);
  top.style.width = Math.min(100, l.top) + "%";
  top.style.background = l.color;
  gate.style.left = "calc(" + ctx.d.rules.gate_7d + "% - 1px)";
  bar.append(top, gate);
  // One whose last reading was long before its reset may have lost less.
  const most = l.weeks.some(w => w.stale);
  const gone = lost > 0 ? (most ? "at most " : "") + fmt.pct(lost / n) + " expired" + (price ? ", " + dollars(lost * price, most ? "up to about" : undefined) : "") : n ? "nothing expired" : "no week ended";
  const says = div("n" + (lost > 0 ? " gone" : ""), gone);
  return [
    div("t", swatch(ctx.ids, l.id), hint(bold(l.label), () => [l.label, l.group])),
    bar,
    div("n", el("strong", "", fmt.pct(l.top)), " highest"), n > 1 ? hint(says, () => ["Of the " + n + " weeks that ended in this time"]) : says];
}

// ---------- quota that expired ----------
// One bar per account and ended week. Until the first week ends, one line says
// when to expect it.
const EXPIRED_ROWS = 8;
function expiredPanel(ctx) {
  const { d, now, ids, past } = ctx, weeks = past ? ctx.h.weeks : d.expired.weeks || [], began = !past && d.expired.since && ms(d.expired.since) > 0;
  if (past && !weeks.length) return el("section", "panel expired", el("h2", "", "Expired unused"), sub("No weekly limit reset in this time."));
  if (!weeks.length && !began) return null;
  const since = began ? ["Counting since ", moment(d.expired.since, shortDay, "The first reading with a reset time"), "."] : [];
  const sec = el("section", "panel expired"), accounts = d.providers.flatMap(p => all(p));
  if (!weeks.length) {
    const [next] = accounts.map(x => x.week).filter(w => w && w.running && ms(w.resets_at) > now).sort((a, b) => ms(a.resets_at) - ms(b.resets_at));
    sec.append(el("h2", "", "Expired unused"), sub(...since, " The first result comes when a weekly limit resets", ...(next ? [" on ", weekEnds(next, shortDay)] : []), "."));
    return sec;
  }
  const worth = worthOf(d);
  const rows = weeks.map(w => {
    const name = w.label || w.account, use = w.used_percent ?? 0, lost = lostOf(w), money = lost > 0 && worth.get(w.account) ? ", " + dollars(lost * worth.get(w.account), w.stale ? "up to about" : undefined) : "";
    const ended = moment(w.reset_at, shortDay, "The week ended", { note: w.read_at ? "Last reading " + longWhen(w.read_at) + ", " + duration(ms(w.reset_at) - ms(w.read_at)) + " before the reset." : "" });
    return expiredRow([div("nm", swatch(ids, w.account), cutName(name)), sub(w.provider ? brand(w.provider) + " · ended " : "Ended ", ended)],
      name + ", week ended " + exact(w.reset_at), use, lost, (w.stale ? "At most " : "") + fmt.pct(lost) + " expired" + money, ids.get(w.account));
  });
  fill(sec, div("sum-head", titled("h2", "", "Expired unused", about("expired quota",
    ["Each bar is one account's week that has ended, newest first. The solid part was used, and the hatched part expired at the reset. ", ...since],
    weeks.some(w => w.stale) ? "\"At most\" means the last reading came more than 6 hours before the reset, so some of that part may have been used after it." : null,
    weeks.some(w => w.unused_percent > 0 && worth.get(w.account)) ? MONEY : null))), expiredTotal(weeks, worth), ...rows.slice(0, EXPIRED_ROWS));
  if (rows.length > EXPIRED_ROWS) sec.append(disclose("expired-more", "Show " + (rows.length - EXPIRED_ROWS) + " more", ...rows.slice(EXPIRED_ROWS)));
  return sec;
}

// A row of the panel: who, a bar of the used and the expired part, and both in words.
function expiredRow(who, label, use, lost, gone, color = "var(--muted)") {
  const bar = el("span", "lmeter"), used = el("i"), rest = el("i", "lose"), from = Math.max(0, Math.min(100, use)), says = lost > 0 ? gone : "Nothing expired";
  used.style.width = rest.style.left = from + "%";
  used.style.background = color;
  rest.style.width = Math.max(0, Math.min(100 - from, lost)) + "%";
  bar.append(rest, used);
  bar.setAttribute("role", "img");
  bar.setAttribute("aria-label", label + ": " + fmt.pct(use) + " used. " + says + ".");
  const row = div("rs-row", div("rs-who", ...who), bar, div("ex-say", el("b", lost > 0 ? "" : "none", says), sub(fmt.pct(use) + " used")));
  row.style.setProperty("--k", color);
  return row;
}
// All of the weeks together, above the single ones. This is the number to bring down.
function expiredTotal(weeks, worth) {
  const n = weeks.length, gone = weeks.filter(w => lostOf(w) > 0), paid = gone.filter(w => worth.get(w.account));
  if (n < 2) return null;
  const lost = weeks.reduce((sum, w) => sum + lostOf(w), 0) / n, money = paid.reduce((sum, w) => sum + lostOf(w) * worth.get(w.account), 0);
  const says = fmt.pct(lost) + " expired" + (money ? ", " + dollars(money, paid.length < gone.length ? "at least" : "about") : "");
  const row = expiredRow([bold("All " + n + " weeks"), sub("Since ", moment(Math.min(...weeks.map(w => ms(w.reset_at))), shortDay, "The first of these weeks ended"))], "All " + n + " weeks", 100 - lost, lost, says);
  row.classList.add("total");
  return row;
}
// ---------- banked resets ----------
// The reset to use now, or else the one that sets an account's pace, if any.
const dueReset = x => (x.resets || []).find(q => q.action === "use") || (x.resets || []).find(q => q.use_by && q.action === "burn");
// Whether someone has to use a due reset, because the plugin doesn't or couldn't.
const byHand = q => !q.auto_at || !!q.auto_note;
const ACTIONS = { use: ["Use now", "act"], burn: ["Use up first", "nextp"], save: ["Save", "st-n"], low: ["Little to gain", "st-n"], scoped: ["Not in the order", "st-n"] };
const HOW = { claude: "On claude.ai, open Settings, Usage and press Reset for free.", codex: "In the Codex CLI, enter /usage and pick Redeem reset." };
const farWhen = (t, now) => (ms(t) - now > 6 * D ? shortDay(t) : clock(t)) + ", " + away(t, now);
// What the plugin does with a reset by itself, with auto_use_resets on.
const EARLY = { burn: "when the week is used up, or ", low: "when the week is used up, or ", save: "when it adds the most, or ", scoped: "when that model's weekly limit is used up, or " };
function autoSay(q, now) {
  if (!q.auto_at) return null;
  if (q.auto_note) return sub("Not used automatically yet. " + q.auto_note + ".");
  if (q.action === "use" || ms(q.auto_at) <= now) return sub("Best Before is about to use it");
  const only = { gain: ", if it adds quota then", limit: ", if the account is at a limit then" }[q.auto_if] || "";
  return sub("Will be used automatically " + (q.auto_early ? EARLY[q.action] : ""), moment(q.auto_at, () => "just before it expires", "Best Before starts trying to use this reset"), only);
}
const RESULTS = { used: ["Used automatically", "nextp"], unsure: ["Not confirmed", "act"], lost: ["Expired unused", "st-n"] };
function autoResult(r, ids) {
  const [what, cls] = RESULTS[r.outcome] || RESULTS.unsure;
  const row = div("rs-row", div("rs-who", div("nm", swatch(ids, r.account), cutName(r.label)), sub(brand(r.provider) + (r.reset ? " · " + r.reset.replace(/\s*\([^)]*\)$/, "") : ""))),
    sub(r.note ? r.note + "." : ""), div("rs-say", div("row", pill(what, cls)), sub(moment(r.at, farWhen, what))));
  row.dataset.outcome = r.outcome;
  return row;
}
function resetsPanel(ctx) {
  const { ranked, now, ids } = ctx;
  const order = ["use", "burn", "low", "save", "scoped"], at = q => ms(q.use_by || q.best_week_from || q.expires_at || 8e15);
  const rows = ranked.flatMap(p => all(p).flatMap(x => (x.resets || []).map(q => ({ p, x, q }))))
    .sort((a, b) => order.indexOf(a.q.action) - order.indexOf(b.q.action) || at(a.q) - at(b.q));
  const auto = ctx.d.rules.auto_use_resets, results = ctx.d.auto_results || [];
  if (!rows.length && !results.length) return null;
  // One time axis for every row: a week, or up to two when something falls in the second.
  const near = rows.flatMap(({ q }) => [q.expires_at, q.use_by]).filter(Boolean).map(ms).filter(t => t < now + 14 * D);
  const x0 = now, x1 = Math.max(now + 7 * D, ...near.map(t => t + 6 * H)), pos = t => 100 * (t - x0) / (x1 - x0);
  const put = (cls, from, to) => {
    const e = el("i", cls);
    e.style.left = pos(from) + "%";
    if (to != null) e.style.width = Math.max(0, pos(Math.min(to, x1)) - pos(from)) + "%";
    return e;
  };
  const days = dayTicks(x0, x1), axis = div("rs-days"), quiet = { quiet: true };
  const label = (t, cls, m) => { const e = el("span", cls, m); e.style.left = pos(t) + "%"; axis.append(e); };
  label(now, "n", moment(now, () => ctx.nowText, "The time of these numbers", quiet));
  // Days have their date, as often as the axis has room on a narrow screen too.
  const every = Math.ceil(days.length / 7);
  days.forEach((t, i) => { if (i % every === 0 && pos(t) > 7 && pos(t) < 95) label(t, "", moment(t, t => fmt.day(t) + " " + new Date(t).getDate(), "This day begins", quiet)); });
  // A mark on a row's track, which says its moment too.
  const mark = (cls, t, what, est) => hint(put(cls, t), now => [inFull({ at: t, est }, now), what + ", " + away(t, now)]);
  const sec = el("section", "panel resets"), due = rows.filter(({ q }) => q.action === "use" && byHand(q)).length;
  sec.append(div("sum-head", titled("h2", "", "Banked resets", about("banked resets",
    "A banked reset refills an account's limits once and is lost when it expires. It adds the most when the week is already used up, so an account with a reset to use gets new sessions sooner.",
    "Claude keeps its weekly reset day, so a refill needs the last 48 hours of the week to be used up. Codex starts a new week, so its reset adds more the earlier the week is used up. Any other reset is saved for the last week with room for it.",
    (auto ? "Best Before uses a reset by itself when the week is used up, or keeps it for the next week if it adds more there. One that is good for longer waits until the provider's other accounts are used up too. In a reset's last 10 minutes it uses it anyway, unless that would lose quota. To use one sooner, do it by hand. " : "Best Before doesn't use resets for you. Set auto_use_resets to have it use them at the best time. ") + HOW.claude + " " + HOW.codex,
    div("keys", el("span", "", el("i"), "Use up the week"), el("span", "", el("i", "gemk"), "Best time to use the reset, unless the week is used up sooner"), el("span", "", el("i", "rs-endk"), "Expires")))),
    due ? pill(due + " to use now", "act") : null), ...(rows.length ? [div("rs-axis", axis)] : []));
  for (const { p, x, q } of rows) {
    const [todo, cls] = q.action === "use" && !byHand(q) ? ["Due now", "nextp"] : ACTIONS[q.action] || ACTIONS.save, exp = q.expires_at ? ms(q.expires_at) : null, by = q.use_by ? ms(q.use_by) : null;
    const track = div("rs-track", ...days.map(t => put("rs-day", t)));
    if (q.action === "burn" || q.action === "use") {
      const mid = Math.max(now, by);
      if (q.action === "burn") track.append(put("rs-seg", now, mid));
      if (exp > mid || q.action === "use") track.append(put("rs-seg late", q.action === "use" ? now : mid, exp));
      track.append(q.action === "use" ? mark("rs-gem", now, byHand(q) ? "Use this reset now" : "Best Before is about to use this reset") : mark("rs-gem", mid, "Best time to use this reset", true));
    } else if (exp) {
      const from = q.best_week_from ? ms(q.best_week_from) : now;
      if (from < x1) track.append(put("rs-seg late" + (exp > x1 ? " far" : ""), from, exp));
    }
    if (exp && exp <= x1) track.append(mark("rs-end", exp, "This reset expires"));
    const best = q.action === "burn" ? ["by ", moment(by, clock, "Best time to use this reset", { est: true, note: "Sooner if the week is used up before." })]
      : q.action === "save" && q.best_week_from ? [moment(q.best_week_from, shortDay, "The week to use it in begins"), " to ", moment(q.best_week_to, shortDay, "The week to use it in ends")] : [];
    const say = div("rs-say", div("row", pill(todo, cls), best.length ? el("b", "", ...best) : null), exp ? sub("Expires ", moment(exp, farWhen, "This reset expires")) : sub("No expiry given"), autoSay(q, now));
    if (q.worth_percent != null && q.best_worth_percent != null) {
      const bar = el("span", "bar"), pj = el("i", "pj"), nowI = el("i");
      pj.style.width = Math.min(100, q.best_worth_percent) + "%";
      nowI.style.width = Math.min(100, q.worth_percent) + "%";
      bar.append(pj, nowI);
      const more = q.best_worth_percent > q.worth_percent;
      say.append(div("rs-worth", bar, "Adds " + q.worth_percent + "% of a week" + (more ? ", up to " + q.best_worth_percent + "%" : "")));
    }
    const kind = sub(brand(p.provider) + (q.label ? " · " + q.label.replace(/\s*\([^)]*\)$/, "") : ""));
    const row = div("rs-row", div("rs-who", div("nm", swatch(ids, x.id), cutName(x.label)), q.label ? hint(kind, () => [q.label]) : kind), track, say);
    row.dataset.action = q.action;
    row.style.setProperty("--k", ids.get(x.id) || "var(--muted)");
    track.setAttribute("role", "img");
    track.setAttribute("aria-label", [todo + (best.length ? " " + best.map(b => b.say ? exact(b.at) : b).join("") : ""), exp ? "Expires " + exact(exp) : "No expiry given"].join(". ") + ".");
    sec.append(row);
  }
  sec.append(...results.map(r => autoResult(r, ids)));
  return sec;
}

// ---------- account cards ----------
// The week that ended last, while its readings are still in the history. Its reset is
// stored, or else it's about where the use fell to nothing.
function endedWeek(x, d) {
  const now = ms(d.now), hist = readings(x, d).filter(q => q.w != null), fall = hist.findLastIndex((q, i) => i && q.w < hist[i - 1].w - 1);
  const stored = Math.max(0, ...((d.expired && d.expired.weeks) || []).filter(w => w.account === x.id).map(w => ms(w.reset_at)).filter(t => t <= now));
  const about = fall > 0 ? hist[fall].t : 0, est = about > stored + H, end = est ? about : stored;
  const last = hist.filter(q => q.t < end && q.t > end - 7 * D).pop();
  return last && last.w > 0 ? { start: end - 7 * D, end, est, used: last.w, at: last.t } : null;
}
const gateBands = gate => [{ from: gate - WARN, to: gate, lv: "a", op: .1 }, { from: gate, to: 100, lv: "r", op: .16 }];
function weekChart(ctx, x) {
  const { d, now } = ctx, w = x.week, gate = d.rules.gate_7d, name = "week:" + x.id;
  const none = (...text) => ({ el: div("cempty", ...text), btn: null });
  if (!w) return none("No reading for the weekly window yet.");
  // Until the next week starts, the card keeps the one that ended.
  const over = w.running ? null : endedWeek(x, d);
  if (!w.running && !over) return none(w.used_percent || w.blocked || w.missing_use ? "The weekly reset time is unknown." : "No weekly window is running. One starts on the next request.");
  if (!over && w.missing_use) return none("The weekly window resets ", weekEnds(w, clock), ". Its use is unknown.");
  if (!over && !w.starts_at) return none(w.used_percent + "% used. The weekly window resets ", weekEnds(w, clock), ".");
  // A week can begin a moment ahead of the plugin's clock.
  const p = over ? null : pace(w, now), { start, end } = over || { start: Math.min(p.start, now), end: p.end }, until = Math.min(now, end);
  const hist = readings(x, d).filter(q => q.t >= start && q.t < end).map(q => [q.t, q.w]);
  const full = hist[0][0] - start <= gapOf(d);
  if (full) hist.unshift([start, 0]);
  const proj = [], fut = [], endV = p && p.est ? Math.min(100, p.at(end)) : null;
  if (endV != null) {
    for (let t = now; t < end; t += H) proj.push([t, Math.min(100, p.at(t))]);
    proj.push([end, endV]);
    for (let t = now + 30 * M; t < end; t += 30 * M) fut.push(t);
  }
  const valueAt = t => t <= until ? interp(hist, t) : endV != null ? Math.min(100, p.at(t)) : null;
  const range = endV == null ? null : rangeOf(w, now), between = t => range.at(t).map(v => Math.round(v)).join(" to ") + "%";
  const even = t => (t - start) / (end - start) * 100;
  const used = over ? over.used : w.used_percent, at = over ? over.at : now;
  const dots = [{ t: at, v: used, lv: levelOf(used, gate), pulse: !over, label: fmt.pct(used) }];
  const gateAt = w.gate_at ? ms(w.gate_at) : null;
  // The reset label only fits when the reset is well clear of now; the header gives the same number.
  const roomy = (end - now) / (end - start) > 0.22;
  if (endV != null) dots.push({ t: end, v: endV, lv: levelOf(endV, gate), r: 3.5, label: roomy ? (range ? "about " : "") + Math.round(endV) + "% at reset" : null });
  if (gateAt) dots.push({ t: gateAt, v: gate, lv: "r", r: 3.5 });
  // The moment a banked reset adds the most, and when one last refilled this week.
  const due = dueReset(x), marks = over ? [] : [{ t: now, label: ctx.nowText }], events = [...(over ? [] : [{ t: now, text: "now" }]), ...peaks(hist, gate), { t: end, text: over ? "the week ended" : "the week resets" }];
  if (due && due.action === "burn" && ms(due.use_by) > now) {
    marks.push({ t: ms(due.use_by), label: "Reset by", cls: "rstl", kind: "rs" });
    events.push({ t: ms(due.use_by), text: "best time to use the banked reset" });
  }
  if (w.refilled_at) {
    marks.push({ t: ms(w.refilled_at), label: "Refilled", cls: "rstl", kind: "rs" });
    events.push({ t: ms(w.refilled_at), text: "a reset refilled the week" });
  }
  if (gateAt) events.push({ t: gateAt, text: "reaches " + gate + "%" });
  const cells = (t, event) => { const v = valueAt(t); return v == null && !event ? null : [v == null ? "No reading" : fmt.pct(v) + (range && t > now ? " (" + between(t) + ")" : ""), fmt.pct(even(t))]; };
  const fig = timeChart({
    name, height: 196, pad: { l: 34, r: 14, t: 20, b: 22 }, x: [start, end], y: [0, 100], yTicks: [0, 50],
    bands: gateBands(gate),
    xbands: (over ? [] : [{ from: now, to: end, op: .5 }]).concat(full ? [] : [{ from: start, to: hist[0][0], hatch: true, label: "No data before " + shortDay(hist[0][0]) }], hatched(gapsIn(hist, start, until))),
    refs: [{ y: gate, label: gate + "%", lx: 28, anchor: "end", ly: 3.5 }, { cls: "pace", from: start, to: end, y0: 0, y1: 100 }],
    vrefs: marks,
    series: [...(over ? [{ pts: hist, gate, area: true }] : measured(hist, w, d, { gate, area: true })), { pts: proj, gate, dash: true }],
    fans: range ? [{ range, from: now, gate }] : [],
    dots, snaps: hist.map(q => q[0]).concat(fut), events: events.map(e => e.t).filter(t => t !== now), focusAt: at, tipY: 24,
    tip: t => {
      const past = t <= until, v = valueAt(t), says = events.filter(e => e.t === t && e.text !== "now").map(e => e.text[0].toUpperCase() + e.text.slice(1) + ".");
      if (v == null) return { rows: [{ k: "m", v: past ? "No reading" : "No estimate" }], note: says.join(" ") };
      const lv = levelOf(v, gate), diff = Math.round(v - even(t));
      if (past && !over && isOld(w, d) && t > ms(w.observed_at)) says.push("No newer reading since " + clock(w.observed_at) + ".");
      says.push(lv === "r" ? "At the " + gate + "% gate, so held back until the reset " + clock(end) + "." : diff > 0 ? diff + " points ahead of even pace." : diff < 0 ? -diff + " points behind even pace." : "On even pace.");
      return {
        ahead: !past,
        rows: [{ k: lv, dash: !past, v: fmt.pct(v), l: past ? "of the week used" : "at this pace" }, ...(range && !past ? [{ k: "fan", v: between(t), l: "likely range" }] : []), { k: "m", dash: true, v: fmt.pct(even(t)), l: "even pace" }],
        note: says.join(" "),
      };
    },
    hoverDots: t => [{ v: valueAt(t), lv: levelOf(valueAt(t), gate) }],
    label: x.label + (over ? ", last week: " + fmt.pct(used) + " used when it ended " + exact(end) : ", this week: " + used + "% used, " + (endV != null ? (range ? "about " : "") + Math.round(endV) + "% projected at the reset" + (range ? ", likely " + between(end) + ", " : " ") : "resets ") + exact(end)) + (gateAt ? ", reaching the " + gate + "% gate about " + exact(gateAt) : "") + (due ? ", with a banked reset to use " + (due.action === "use" ? "now" : "by " + exact(due.use_by)) : "") + ".",
    table: tableFrom(start, end, ["Time", "Used", "Even pace"], hourTicks(start, end, 360), events, cells, now),
  });
  return { el: fig, over, btn: tableButton(fig, name, x.label + ", " + (over ? "last week" : "this week") + ",") };
}
// Every account's 5-hour chart has the same axis, crosshair and zoom, so they compare.
function shortChart(ctx, x) {
  const { d, now } = ctx, s = x.five_hour, gate = d.rules.gate_5h, name = "short:" + x.id;
  const x0 = now - D, x1 = now + 5 * H, p = pace(s, now);
  const hist = readings(x, d).filter(q => q.t >= x0).map(q => [q.t, q.s]), known = hist.filter(q => q[1] != null);
  if (known.length < 2 && !p) return { el: div("cempty", "No 5-hour window in the last 24 hours."), btn: null };
  const proj = [], fut = [], est = p && p.est;
  if (est) {
    for (let t = now; t < p.end; t += 10 * M) proj.push([t, Math.min(100, p.at(t))]);
    proj.push([p.end, Math.min(100, p.at(p.end))]);
  }
  for (let t = now + 10 * M; t <= x1; t += 10 * M) fut.push(t);
  const valueAt = t => t <= now ? interp(hist, t) : est && t <= p.end ? Math.min(100, p.at(t)) : null;
  const first = known.length ? known[0][0] : now, gateAt = s && s.gate_at ? ms(s.gate_at) : null;
  const events = [{ t: now, text: "now" }, ...peaks(hist, gate), ...(gateAt ? [{ t: gateAt, text: "reaches " + gate + "%" }] : []), ...(p ? [{ t: p.end, text: "the window resets" }] : [])];
  const cells = (t, event) => { const v = valueAt(t); return v == null && !event ? null : [v == null ? "No reading" : fmt.pct(v)]; };
  const fig = timeChart({
    name, zoomKey: "short", height: 118, pad: { l: 34, r: 14, t: 10, b: 22 }, x: [x0, x1], y: [0, 100], yTicks: [0, 50],
    bands: gateBands(gate),
    xbands: [{ from: now, to: x1, op: .5 }].concat(first > x0 + 30 * M ? [{ from: x0, to: first, hatch: true, label: "No data before " + shortDay(first) }] : [], hatched(gapsIn(hist, x0, now))),
    marks: [{ at: now, label: ctx.nowText, cls: "nowlab", must: true }].concat(p ? [{ at: p.end, label: fmt.time(p.end), cls: "rstlab", must: true }] : []),
    refs: [{ y: gate, label: gate + "%", lx: 28, anchor: "end", ly: 3.5 }],
    vrefs: [{ t: now }].concat(p ? [{ t: p.end, cls: "endl" }] : []),
    series: [...measured(hist, s, d, { gate, area: true }), { pts: proj, gate, dash: true }],
    dots: (p ? [{ t: now, v: s.used_percent, lv: levelOf(s.used_percent, gate) }] : []).concat(gateAt ? [{ t: gateAt, v: gate, lv: "r", r: 3.5 }] : []),
    snaps: hist.map(q => q[0]).concat(fut), events: events.map(e => e.t).filter(t => t > now), group: ctx.shorts, focusAt: now, tipY: 14,
    tip: t => {
      const past = t <= now, v = valueAt(t), lv = levelOf(v, gate), says = events.filter(e => e.t === t && e.text !== "now").map(e => e.text[0].toUpperCase() + e.text.slice(1) + ".");
      if (v == null) return { rows: [{ k: "m", v: past ? "No reading" : p && t > p.end ? "New window" : p ? "No estimate" : "No window running" }], note: says.join(" ") };
      if (past && isOld(s, d) && t > ms(s.observed_at)) says.push("No newer reading since " + clock(s.observed_at) + ".");
      if (lv === "r") says.push("At the " + gate + "% gate, so held back until this window resets" + (p && t >= p.start ? " " + clock(p.end) : "") + ".");
      else if (v === 0 && past) says.push("No 5-hour window running.");
      return { ahead: !past, rows: [{ k: lv, dash: !past, v: fmt.pct(v), l: past ? "of the 5-hour window used" : "at this pace" }], note: says.join(" ") };
    },
    hoverDots: t => { const v = valueAt(t); return [{ v, lv: levelOf(v, gate), label: fmt.pct(v) }]; },
    label: x.label + ", 5-hour windows over the last 24 hours" + (s && s.running ? ". Now " + s.used_percent + "%, " + (gateAt ? "reaches the " + gate + "% gate about " + exact(gateAt) + ", " : "") + "resets " + exact(s.resets_at) : "") + ".",
    table: tableFrom(x0, x1, ["Time", "Used"], hourTicks(x0, x1, 60), events, cells, now),
  });
  return { el: fig, btn: tableButton(fig, name, x.label + ", 5-hour windows") };
}
function card(ctx, p, x) {
  const { d, now } = ctx, w = x.week, s = x.five_hour;
  const next = selected(p, d) === x, st = statusOf(x, d), due = dueReset(x);
  const c = el("article", "card panel" + (next ? " next" : ""));
  c.dataset.acct = x.id;
  c.dataset.fk = "acct:" + x.id;
  c.tabIndex = -1;
  const sw = ctx.drawn.has(x.id) ? swatch(ctx.ids, x.id) : null;
  const week = w && w.running ? weekEnds(w, (t, now) => (t > now ? "week resets " : "week reset ") + clock(t) + ", " + away(t, now)) : w ? "no week running" : "";
  // Where each window's reading came from, once when both agree.
  const from = v => (v.source === "provider" ? "Provider" : "Last proxied response") + (v.observed_at ? ", " : ", time unknown");
  const read = v => [from(v), v.observed_at ? moment(v.observed_at, ago, "The last reading") : ""];
  const same = w && s && from(w) === from(s) && w.observed_at === s.observed_at;
  const readings = !w && !s ? null : ["Readings: ", ...(same ? read(w) : [...(w ? ["Weekly: ", ...read(w)] : []), w && s ? " · " : "", ...(s ? ["5-hour: ", ...read(s)] : [])]), "."];
  const ab = st.text || readings ? about(x.label, st.text, readings) : null;
  const useIt = due && due.action === "use", mine = useIt && byHand(due);
  const resetPill = due && el("span", "pill " + (mine ? "act" : "nextp"), icon("reset"), ...(useIt ? [mine ? "Use reset now" : "Reset due now"] : ["Reset by ", moment(due.use_by, clock, "Best time to use its banked reset", { est: true })]));
  c.append(div("card-h",
    div("who", el("span", "nm", sw, bold(x.label), ab), sub(brand(p.provider) + (week ? " · " : ""), week)),
    div("row", ...statusPills(x, d), next ? nextPill() : null, resetPill, tier(x), x.ahead_of_tier ? pill("Ahead of tier " + x.ahead_of_tier) : null)));
  if (st.lv === "r") {
    const red = segments(x, d, now).find(sg => sg.lv === "r" && sg.from <= now);
    c.append(div("alert held", icon("r"), el("span", "", (x.reason || st.label) + ". New sessions go elsewhere", ...(red ? [" until ", moment(red.to, clock, "It gets new sessions again")] : []), ".")));
  }
  if (useIt) {
    const adds = due.worth_percent != null ? "adds " + due.worth_percent + "% of a week" : "";
    const ends = mine && due.expires_at ? [adds ? " and expires " : "expires ", moment(due.expires_at, farWhen, "This reset expires")] : [];
    c.append(div("alert usenow", icon("reset"), el("span", "", mine ? "Use its banked reset now." : "Best Before is about to use its banked reset.",
      ...(adds || ends.length ? [" It " + adds, ...ends, "."] : []), mine ? " " + (HOW[p.provider] || "") : "")));
  }
  if (x.reset_error) c.append(div("alert", icon("n"), el("span", "", "Couldn't read when its banked resets expire. " + x.reset_error + ".")));
  if (x.usage_error) {
    const retry = x.retry_at && ms(x.retry_at) > now ? [" Next check ", moment(x.retry_at, (t, now) => t > now ? away(t, now) : "due", "The plugin checks the provider again"), "."] : [];
    c.append(div("alert", icon("n"), el("span", "", "Provider check failed. " + x.usage_error + ".", ...retry)));
  }
  if (w || s) {
    const wk = weekChart(ctx, x), sh = shortChart(ctx, x), g7 = d.rules.gate_7d;
    // An old reading says its age, so it doesn't pass for a fresh one.
    const used = v => el("span", "", el("strong", "", v.used_percent + "% used"), ...readAge(v, d)), { over } = wk;
    let wtxt = "No reading";
    if (over) wtxt = el("span", "", el("strong", "", fmt.pct(over.used) + " used"), " · ", moment(over.end, t => "ended " + clock(t), "The week ended", { est: over.est }));
    else if (w && w.missing_use) wtxt = "Use unknown";
    else if (w && w.running) wtxt = el("span", "", used(w), ...(w.gate_at ? [" · reaches " + g7 + "% ", gateTime(w, g7)] : w.projected_unused_percent != null ? [" · ", weekEnds(w, () => unusedText(w, rangeOf(w, now)) + " unused at reset")] : []));
    else if (w) wtxt = w.used_percent || w.blocked ? el("span", "", used(w), " · reset time unknown") : "Starts on the next request";
    let stxt = "No reading";
    if (s && s.missing_use) stxt = "Use unknown";
    else if (s && s.running) stxt = el("span", "", used(s), ...(s.gate_at ? [" · reaches " + d.rules.gate_5h + "% at ", gateTime(s, d.rules.gate_5h, fmt.time)] : [" · ", moment(s.resets_at, verb("resets", "reset"), "The 5-hour window resets")]));
    else if (s) stxt = "No window running";
    c.append(div("chart-h", bold(over ? "Last week" : "This week"), div("rt", wtxt, wk.btn)), wk.el);
    c.append(div("chart-h", bold("5-hour windows, last 24 hours"), div("rt", stxt, sh.btn)), sh.el);
  } else if (!x.why && !x.usage_error) {
    c.append(div("cempty", x.api_key ? "API keys report quota only on proxied responses. The proxy has no quota headers yet." : d.rules.usage_refresh_seconds === 0 ? "Provider checks are off. The proxy has no quota headers yet." : "The proxy has no quota headers yet. The plugin checks the provider in the background."));
  }
  return c;
}
function cards(ctx) {
  const { d, ranked } = ctx, ranged = ranked.some(p => all(p).some(x => rangeOf(x.week, ctx.now)));
  const legend = div("keys",
    el("span", "", el("span", "lk"), "Used"),
    el("span", "", el("span", "lk dash"), "At this pace"),
    ranged ? el("span", "", el("i", "fank g"), "Likely range") : null,
    el("span", "", el("span", "lk dot"), "Even pace"),
    ranked.some(p => all(p).some(x => isOld(x.week, d) || isOld(x.five_hour, d))) ? el("span", "", el("span", "lk dot g"), "No newer reading") : null,
    el("span", "", el("span", "lk gatek"), "Gate, " + d.rules.gate_7d + "% weekly and " + d.rules.gate_5h + "% over 5 hours"));
  const sec = el("section", "accounts", titled("h2", "", "Accounts", about("account cards",
    "One card per subscription. Lines turn amber " + WARN + " points below a gate and red at the gate. Hover or tap a chart for the numbers, and drag across it to zoom in. The 5-hour charts move together, so you can compare accounts at one moment.", ranged ? RANGE : null, legend)));
  ctx.shorts = syncGroup();
  for (const p of ranked) {
    const list = all(p);
    sec.append(div("prov-h", el("h3", "", brand(p.provider)), sub(list.length + (list.length === 1 ? " account" : " accounts"))));
    sec.append(div("cards", ...list.map(x => card(ctx, p, x))));
  }
  return sec;
}

// ---------- account cards in the past ----------
// The highest use in each 6 hours, as steps. A month has too many 5-hour windows to
// draw each of them.
function sixHours(pts, x0, x1) {
  const edges = [x0, ...hourTicks(x0 + 1, x1 - 1, 360), x1], out = [];
  for (let i = 0; i + 1 < edges.length; i++) {
    const v = pts.filter(q => q[1] != null && q[0] >= edges[i] && q[0] < edges[i + 1]).map(q => q[1]);
    if (v.length) out.push([edges[i], Math.max(...v)], [edges[i + 1] - 1, Math.max(...v)]);
    else out.push([edges[i], null]);
  }
  return out;
}
// How long a line was at its gate.
const heldFor = (pts, gate) => pts.reduce((sum, [t, v], i) => sum + (i && v != null && v >= gate && pts[i - 1][1] != null && pts[i - 1][1] >= gate ? t - pts[i - 1][0] : 0), 0);
// One chart of an account's card in a past time: its week, or its 5-hour windows. All
// cards and the main chart share their axis, crosshair and zoom.
function pastChart(ctx, a, week) {
  const { from: x0, to: x1 } = ctx, gate = week ? ctx.d.rules.gate_7d : ctx.d.rules.gate_5h, name = (week ? "week:" : "short:") + a.id;
  const all = rowsAsPoints(a.samples).map(q => [q.t, week ? q.w : q.s]), known = all.filter(q => q[1] != null);
  if (!known.length) return { el: div("cempty", "No " + (week ? "weekly" : "5-hour") + " reading in this time."), says: "" };
  const steps = !week && x1 - x0 > 15 * D, pts = steps ? sixHours(all, x0, x1) : all, top = Math.max(...known.map(q => q[1])), held = heldFor(all, gate);
  // An even pace starts over at each reset, and is known for the weeks that ended here.
  const weeks = week ? weeksOf(ctx.h, a) : [], ended = weeks.map(w => ({ t: ms(w.reset_at), v: w.used_percent ?? 0 }));
  const falls = (week ? a.week_resets : a.short_resets).map(t => t * 1000), resets = week ? falls : [], line = fallAt(pts, falls), paces = resets.map((t, i) => ({ from: Math.max(x0, t - 7 * D, resets[i - 1] || 0), to: t, at: s => 100 - (t - s) / (7 * D) * 100 })).filter(p => atEnd(weeks, p.to));
  const events = [...resets.map(t => ({ t, text: atEnd(weeks, t) ? "the week resets" : "a new week starts" })), ...(steps ? [] : peaks(pts, gate))].filter(e => e.t >= x0 && e.t <= x1);
  const valueAt = t => interp(line, t), missing = t => t < a.since * 1000 ? "No data yet" : "No reading";
  const cells = (t, event) => { const v = valueAt(t); return v == null && !event ? null : [v == null ? missing(t) : fmt.pct(v)]; };
  const fig = timeChart({
    name, zoomKey: "past", group: ctx.group, height: week ? 176 : 118, pad: { l: 34, r: 14, t: week ? 18 : 10, b: 22 }, x: [x0, x1], y: [0, 100], yTicks: [0, 50],
    bands: gateBands(gate), xbands: hatched(silences(all, x0, x1, a.since * 1000)),
    refs: [{ y: gate, label: gate + "%", lx: 28, anchor: "end", ly: 3.5 }, ...paces.map(p => ({ cls: "pace", from: p.from, to: p.to, y0: p.at(p.from), y1: 100 }))],
    series: [{ pts: line, gate, area: true }],
    dots: ended.map(e => ({ t: e.t, v: e.v, lv: levelOf(e.v, gate), r: 3.5, label: fmt.pct(e.v) })),
    snaps: pts.map(q => q[0]), events: resets, focusAt: known[known.length - 1][0], tipY: week ? 22 : 14,
    tip: t => {
      const v = valueAt(t), pace = paces.find(p => t >= p.from && t <= p.to), says = events.filter(e => e.t === t).map(e => e.text[0].toUpperCase() + e.text.slice(1) + ".");
      if (v == null) return { rows: [{ k: "m", v: missing(t) }], note: says.join(" ") };
      if (steps) { const i = pts.findIndex(q => q[0] > t), [from] = pts[Math.max(0, i - 1)]; says.push("The highest from " + fmt.time(from) + " to " + fmt.time(i < 0 ? x1 : pts[i][0] + 1) + "."); }
      return { rows: [{ k: levelOf(v, gate), v: fmt.pct(v), l: week ? "of the week used" : "of the 5-hour window used" }, ...(pace ? [{ k: "m", dash: true, v: fmt.pct(pace.at(t)), l: "even pace" }] : [])], note: says.join(" ") };
    },
    hoverDots: t => { const v = valueAt(t); return [{ v, lv: levelOf(v, gate), label: fmt.pct(v) }]; },
    label: a.label + (week ? ", weekly use. " : ", 5-hour windows. ") + ctx.spanText + ". Highest " + fmt.pct(top) + (held ? ", " + duration(held) + " at the gate" : "") + ended.map(e => ", " + fmt.pct(e.v) + " used at the reset " + exact(e.t)).join("") + ".",
    // A row for each step of a month's 5-hour chart, and one for the last reading of the
    // others, so the highest is in the table too.
    table: tableFrom(x0, x1, steps ? ["6 hours from", "Highest"] : ["Time", "Used"], hourTicks(x0, x1 - (steps ? 1 : 0), x1 - x0 > 15 * D && week ? 1440 : x1 - x0 > 3 * D ? 360 : 60).concat(steps ? [] : known[known.length - 1][0]), events, cells, Infinity),
  });
  return { el: fig, btn: tableButton(fig, name, a.label + ", " + (week ? "weekly use" : "5-hour windows")), says: el("span", "", el("strong", "", fmt.pct(top) + " highest"), held ? " · " + duration(held) + " at the gate" : "") };
}
function pastCard(ctx, a) {
  const c = el("article", "card panel"), week = pastChart(ctx, a, true), short = pastChart(ctx, a, false);
  c.dataset.acct = a.id;
  c.dataset.fk = "acct:" + a.id;
  c.tabIndex = -1;
  return fill(c,
    div("card-h", div("who", el("span", "nm", ctx.drawn.has(a.id) ? swatch(ctx.ids, a.id) : null, bold(a.label)), sub(groupOf(a)))),
    div("chart-h", bold("Weekly use"), div("rt", week.says, week.btn)), week.el,
    div("chart-h", bold("5-hour windows" + (ctx.to - ctx.from > 15 * D ? ", highest in each 6 hours" : "")), div("rt", short.says, short.btn)), short.el);
}
function pastCards(ctx) {
  const legend = div("keys", el("span", "", el("span", "lk"), "Used"), el("span", "", el("span", "lk dot"), "Even pace"), el("span", "", el("span", "lk gatek"), "Gate, " + ctx.d.rules.gate_7d + "% weekly and " + ctx.d.rules.gate_5h + "% over 5 hours"));
  const sec = el("section", "accounts", titled("h2", "", "Accounts", about("account cards", "One card for each account with a reading in this time. All charts on the page share one crosshair and one zoom, so you can compare accounts at one moment. Hatching means that nothing was read.", legend))), groups = new Map();
  for (const a of ctx.h.accounts) groups.set(groupOf(a), [...(groups.get(groupOf(a)) || []), a]);
  for (const [name, list] of groups) sec.append(div("prov-h", el("h3", "", name), sub(list.length + (list.length === 1 ? " account" : " accounts"))), div("cards", ...list.map(a => pastCard(ctx, a))));
  return sec;
}

// ---------- routing and history ----------
// A bar with a part for each of {n, color, name, full}, and its key.
function splitBar(list) {
  const m = div("split"), key = div("statuskey");
  for (const q of list) {
    const f = el("i"), k = el("span", "", el("i", "sw"), q.name, bold(String(q.n)));
    f.style.flex = q.n + " 1 0";
    f.style.setProperty("--k", q.color);
    k.style.setProperty("--k", q.color);
    for (const e of [f, k]) hint(e, () => [q.full, q.n + (q.n === 1 ? " session" : " sessions")]);
    m.append(f);
    key.append(k);
  }
  m.setAttribute("role", "img");
  m.setAttribute("aria-label", list.map(q => q.name + " " + q.n).join(", "));
  return [m, key];
}
const toCore = n => ({ n, color: "var(--axis)", name: "Left to the core", full: "The core picked by its tiers and doesn't say which account." });
const pickedBy = (picked, core) => sub("Best Before picked " + picked + ", the core's tiers " + core + ".");
// Where the new sessions of a past time went.
function pastSessions(ctx) {
  const { total, core, since, accounts } = ctx.h.sessions, sec = el("section", "panel went", el("h2", "", "Where new sessions went"));
  if (!total) return fill(sec, !since || since * 1000 >= ctx.to ? sub("No choice was recorded yet.") : sub("No new sessions in this time."));
  const list = accounts.map(a => ({ n: a.count, color: ctx.ids.get(a.id) || "var(--muted)", name: ctx.names.get(a.id) || (a.provider ? shortName(a, a) : a.label), full: a.label }));
  return fill(sec, ...splitBar(core ? [...list, toCore(core)] : list), pickedBy(total - core, core), since * 1000 > ctx.from ? sub("Choices are recorded since " + shortDay(since * 1000) + ".") : null);
}
// Where the last new sessions went: one part per account in its line's color,
// the largest first, then the ones the core placed without telling the plugin.
function routing(ctx) {
  const { d, ids } = ctx, r = d.routing, picked = d.decisions.filter(x => x.chosen).length, n = d.decisions.length;
  const strategy = r.strategy ? " with " + r.strategy : "";
  const left = div("", titled("h2", "", "Routing", about("routing", "The core uses its tiers" + strategy + " if the account list is stale or none of the offered accounts has quota data. With only one account, the core skips the plugin.")));
  const right = div("");
  if (n) {
    const known = poolOf(d), parts = new Map();
    for (const x of d.decisions.filter(x => x.chosen)) {
      const at = known.get(x.chosen), part = parts.get(x.chosen) || { n: 0, color: ids.get(x.chosen) || "var(--muted)", full: x.label || x.chosen,
        name: at ? ctx.names.get(x.chosen) : x.providers.split(", ").map(brand).join(", ") + " " + String(x.label || x.chosen).split("@")[0] };
      part.n++;
      parts.set(x.chosen, part);
    }
    const list = [...parts.values()].sort((a, b) => b.n - a.n);
    if (picked < n) list.push(toCore(n - picked));
    const oldest = Math.min(...d.decisions.map(x => ms(x.at)));
    right.append(el("b", "", "Where the last " + (n === 1 ? "new session" : n + " new sessions") + " went, since ", moment(oldest, clock, "The first of these sessions")), ...splitBar(list), pickedBy(picked, n - picked));
  } else right.append(sub("The core hasn't asked Best Before to pick an account yet."));
  return el("section", "routing panel", left, right);
}
function choices(d) {
  const rows = d.decisions.map(x => div("choice", sub(moment(x.at, ago, "The core asked for this choice")), bold(x.providers.split(", ").map(brand).join(", ")), div("row", x.chosen ? x.label || x.chosen : "Left to the core", tier(x)), sub(x.reason)));
  const card = el("section", "choices panel", el("h2", "", "Recent choices"), ...rows.slice(0, 5));
  if (!rows.length) card.append(sub("None yet."));
  if (rows.length > 5) card.append(disclose("more", "Show " + (rows.length - 5) + " more", ...rows.slice(5)));
  return card;
}
function others(other) {
  const rows = other.flatMap(p => all(p).map(x => div("otherrow", bold(brand(p.provider)), div("row", x.label, tier(x)), sub(x.why || "Available"))));
  return disclose("other panel", "Other providers · " + rows.length + (rows.length === 1 ? " account" : " accounts"), el("p", "sub", "Best Before doesn't read quota for these providers. The core uses its tiers."), ...rows);
}

// ---------- the time shown ----------
// The time the page shows is {span, end}. end is the local midnight it stops at, or
// null while it ends now. A window in the past covers whole local days, so its name is
// a date and stepping back skips nothing. The other two plugins have the same control.
const DAYS = { day: 1, week: 7, month: 30 };
// At now the page looks ahead too, and its name says both.
const AHEAD = { day: 1, week: 7, month: 7 };
const LIVE = { day: "Last 24 hours, next 24", week: "Last 7 days, next 7", month: "Last 30 days, next 7" };
const nowBounds = (span, now) => [now - DAYS[span] * D, now + AHEAD[span] * D];
// [from, to) in ms, in whole days. The live ones end tonight.
function bounds(w, now) {
  if (w.end != null) return [midnight(w.end, -DAYS[w.span]), w.end];
  return [midnight(now, 1 - DAYS[w.span]), midnight(now, 1)];
}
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
// Nothing was recorded before since, so a window that already reaches it is the last one.
const canGoBack = (w, now, since) => bounds(w, now)[0] > since;
function dateName(t, now, weekday) {
  const d = new Date(t), o = { month: "short", day: "numeric" };
  if (weekday) o.weekday = "short";
  if (d.getFullYear() !== new Date(now).getFullYear()) o.year = "numeric";
  return d.toLocaleDateString(undefined, o);
}
// dated names yesterday by its date, for a text that stays past midnight.
function windowName(w, now, dated) {
  if (w.end == null) return LIVE[w.span];
  const [from] = bounds(w, now), last = midnight(w.end, -1);
  if (w.span === "day") return from === midnight(now, -1) && !dated ? "Yesterday" : dateName(from, now, true);
  return dateName(from, now) + " to " + dateName(last, now);
}
// The exact ends and the zone they are in, or each one's when the clocks change in between.
const windowEnds = (w, now) => w.end == null ? nowBounds(w.span, now) : bounds(w, now);
function windowExact(w, now) {
  const [from, to] = windowEnds(w, now), a = zoneName(from), b = zoneName(to);
  return longWhen(from) + (a === b ? "" : " " + a) + " to " + longWhen(to) + (a === b ? ", " : " ") + b;
}
// What an input of type date holds.
const dateValue = t => { const d = new Date(t), two = n => String(n).padStart(2, "0"); return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()); };

// The page always opens at now, with the span it had.
const SPAN = "bestbefore-span";
let win = { span: "week", end: null };
try { if (DAYS[localStorage.getItem(SPAN)]) win.span = localStorage.getItem(SPAN); } catch (e) {}
const spans = new Map(Object.entries({ day: "Day", week: "Week", month: "Month" }).map(([k, text]) => [k, button("", "span:" + k, text)]));
const back = button("", "back", icon("left")), forth = button("", "forth", icon("right")), toNow = button("", "tonow", "Back to now");
const nameText = el("span"), nameButton = button("", "name", el("i", "turn", icon("cal"), el("i")), nameText), dateInput = el("input");
nameButton.id = "name";
dateInput.type = "date";
dateInput.tabIndex = -1;
dateInput.setAttribute("aria-hidden", "true");
toNow.hidden = true;
fill($("#time"), div("seg", back, ...spans.values(), forth), div("shown", el("span", "", nameButton, dateInput), toNow));
nameText.setAttribute("aria-live", "polite");
// When the first reading was, in ms, or 0 while nothing is stored.
const began = () => last && last.history_since ? last.history_since * 1000 : 0;
const canGo = by => by > 0 ? win.end != null : !!began() && canGoBack(win, serverNow(), began());
function step(by, oneDay) {
  if (last && canGo(by)) moveTo(stepped(win, by, serverNow(), oneDay ? 1 : undefined));
}
const arrow = (b, by, word, none) => {
  b.addEventListener("click", e => step(by, e && e.shiftKey));
  hint(b, () => canGo(by) ? [word + " " + win.span, win.span !== "day" && "Hold Shift for one day."] : [none()]);
};
arrow(back, -1, "Previous", () => began() ? "No data before " + shortDay(began()) : "Nothing is stored to go back to");
arrow(forth, 1, "Next", () => "The time shown ends now");
for (const [k, b] of spans) b.addEventListener("click", () => moveTo({ span: k, end: win.end }));
toNow.addEventListener("click", () => { moveTo({ span: win.span, end: null }); nameButton.focus({ preventScroll: true }); });
hint(nameButton, now => [windowExact(win, now), "Click to pick a date."]);
// The browser's own calendar. The day picked becomes the last one shown.
nameButton.addEventListener("click", () => {
  const now = serverNow();
  dateInput.min = dateValue(began() || now);
  dateInput.max = dateValue(now);
  dateInput.value = dateValue(win.end == null ? now : midnight(win.end, -1));
  if (!finger) closeHint();
  try { dateInput.showPicker(); } catch (e) { dateInput.focus(); }
});
dateInput.addEventListener("change", () => {
  const [y, m, d] = dateInput.value.split("-").map(Number);
  if (last && y && m && d) moveTo(endingOn(win.span, new Date(y, m - 1, d).getTime(), serverNow()));
});
// Shift with an arrow key does what the arrows do, except while someone types.
document.addEventListener("keydown", e => {
  const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
  if (!by || !e.shiftKey || e.altKey || e.ctrlKey || e.metaKey || !last || (e.target && e.target.closest && e.target.closest("input, select, textarea, dialog"))) return;
  e.preventDefault();
  step(by);
});
// The control stays where it is through every redraw, and only what changed is written.
function nameTime() {
  $("#time").hidden = !last;
  if (!last) return;
  for (const [k, b] of spans) b.setAttribute("aria-pressed", k === win.span);
  for (const [b, by, word] of [[back, -1, "Previous "], [forth, 1, "Next "]]) {
    b.setAttribute("aria-label", word + win.span);
    b.setAttribute("aria-disabled", !canGo(by));
  }
  const name = windowName(win, serverNow());
  if (nameText.textContent !== name) nameText.textContent = name;
  toNow.hidden = win.end == null;
}
// What the page needs from the history route: a past time, or the days of a month that
// the live answer doesn't have. That one has the last 7, and these end 5 days ago, so
// they only change at midnight. Null when nothing is missing.
function needs() {
  if (!last) return null;
  const now = serverNow(), [from, to] = win.end != null ? bounds(win, now) : [midnight(now, -30), midnight(now, -5)];
  return win.end != null || (win.span === "month" && began()) ? { from: from / 1000, to: to / 1000 } : null;
}
// The route's answers by their ends, for this visit. Just after a start the plugin
// doesn't know the core's accounts yet and calls every one gone. Such an answer is drawn
// with the names the page has, and asked for again.
const KEPT = 24, answers = new Map(), keyOf = q => q.from + "-" + q.to;
const unsure = h => !last.fetched_at || h.accounts.some(a => !a.listed && poolOf(last).has(a.id));
const have = q => !q || (answers.has(keyOf(q)) && !unsure(answers.get(keyOf(q))));
// Reads what is missing, unless that is on its way already.
function fetchMissing() {
  if (!asking && !turning && !have(needs())) load(needs());
}
function moveTo(w) {
  win = w;
  try { localStorage.setItem(SPAN, w.span); } catch (e) {}
  ui.zoom = {};
  ui.pin = null;
  nameTime();
  turn(150);
  if (hinted) showHint();
}
// Draws the time picked once its numbers are there. Until then the old page stays,
// dimmed. Quick clicks make one request, and a new one ends the one before.
let turning = 0, asking = null, failed = null;
function turn(wait) {
  clearTimeout(turning);
  if (asking) asking.abort();
  asking = failed = null;
  const q = needs();
  turning = 0;
  dim(!have(q));
  if (have(q)) draw(); else turning = setTimeout(() => { turning = 0; load(q); }, wait);
}
function dim(on) {
  $("#out").classList.toggle("waiting", on);
  $("#time").classList.toggle("busy", on);
  $("#out").setAttribute("aria-busy", on);
}
async function load(q) {
  const mine = asking = new AbortController(), k = key, late = setTimeout(() => mine.abort(), 30000);
  let why = "";
  try {
    const r = await ask("bestbefore/history?from=" + q.from + "&to=" + q.to, "GET", mine.signal);
    if (r.status === 401 || r.status === 403) { if (mine === asking) refused(); return; }
    const d = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(d.error || "HTTP " + r.status + ".");
    // Numbers of another time never show under this one.
    if (d.from !== q.from || d.to !== q.to || !Array.isArray(d.accounts)) throw new Error("The plugin answered for another time.");
    if (k === key) answers.set(keyOf(q), d);
    if (answers.size > KEPT) answers.delete(answers.keys().next().value);
  } catch (e) { why = mine.signal.aborted ? "The plugin didn't answer within 30 seconds." : e.message; }
  clearTimeout(late);
  if (mine !== asking) return; // the page shows another time by now
  asking = null;
  failed = why ? { ...q, why } : null;
  dim(false);
  draw();
}
// Says which days are missing, and tries again.
function couldnt(q) {
  const b = button("tbtn", "again", "Try again"), first = shortDay(q.from * 1000), end = shortDay(q.to * 1000 - 1);
  b.addEventListener("click", () => { b.textContent = "Trying..."; turn(0); });
  return div("alert missing", el("span", "", el("b", "", "Couldn't load " + (first === end ? first : first + " to " + end) + "."), " " + q.why), b);
}
function draw() {
  const q = needs(), got = q && answers.get(keyOf(q));
  pending = false;
  holding = 0;
  if (win.end == null) render(last, got);
  else if (got) renderPast(got);
  else if (failed) replace(out => out.append(el("section", "panel", el("h2", "", "Weekly use"), couldnt(failed))));
}
// The page's parts by name, in order. The charts and cards have the same names at now and
// in the past.
function parts() {
  return [...document.querySelectorAll("#out [data-chart], #out [data-acct], #out section")].filter(e => !e.classList.contains("accounts"))
    .map(e => { const { top, bottom } = e.getBoundingClientRect(); return { name: e.dataset.chart || e.dataset.acct || e.className, chart: !!e.dataset.chart, top, bottom }; });
}
// Where to scroll after a redraw: what the viewer looks at stays where it is, although
// what's above it can get longer or shorter. That is a chart that the control cuts off, if
// a good part of it shows, or else the first part that starts below the control, or else
// the one that fills the window. While the page's top shows, nothing has to move, and a
// new warning there has to be seen.
let kept = null;
function holdPlace() {
  const edge = $("#time").getBoundingClientRect().bottom - 8;
  if (!(window.scrollY > 0) || $("#out").getBoundingClientRect().top >= edge) return () => {};
  const all = parts(), cut = all.findLastIndex(p => p.chart && p.top < edge && p.bottom > edge + 120), at = cut < 0 ? all.findIndex(p => p.top >= edge) : cut;
  const best = at < 0 ? all.reverse() : [...all.slice(at), ...all.slice(0, at).reverse()];
  return () => {
    const now = new Map(parts().map(p => [p.name, p.top])), part = best.find(p => now.has(p.name));
    if (!part || Math.abs(now.get(part.name) - part.top) < 1) return;
    window.scrollBy(0, now.get(part.name) - part.top);
    kept = window.scrollY;
  };
}
// Puts new content on the page, and the keyboard focus and scrolled tables back where they
// were. The focus goes to the time control when its place is gone, as after "Try again".
function replace(build) {
  const out = $("#out"), active = document.activeElement, fk = active && active.dataset ? active.dataset.fk : null;
  const times = () => [...out.querySelectorAll("time")], nth = times().indexOf(active);
  const tables = () => [...out.querySelectorAll(".as-table .tc-tablewrap")], nameOf = t => t.closest("[data-chart]").dataset.chart;
  const tops = new Map(tables().map(t => [nameOf(t), t.scrollTop])), inside = !!(active && active.closest && active.closest("#out")), back = holdPlace();
  out.replaceChildren();
  build(out);
  drawIn(out);
  back();
  for (const t of tables()) t.scrollTop = tops.get(nameOf(t)) || 0;
  const to = !inside ? null : nth >= 0 ? times()[nth] : fk && [...out.querySelectorAll("[data-fk]")].find(e => e.dataset.fk === fk);
  if (inside) (to || nameButton).focus({ preventScroll: true });
  if (hinted && !hinted.isConnected) closeHint();
}
// The page about a past time. Everything on it is from h, the route's answer, except the
// accounts' colors and names and what a percent is worth. Nothing on it is about now.
function renderPast(h) {
  const pool = poolOf(last), mine = id => pool.has(id) ? { listed: true, label: pool.get(id).x.label, provider: pool.get(id).p.provider } : { early: !last.fetched_at };
  // In the order they have at now, so no card changes places on the way to the past.
  const order = [...pool.keys()], place = a => pool.has(a.id) ? order.indexOf(a.id) : order.length;
  h = { ...h, accounts: h.accounts.map(a => ({ ...a, ...mine(a.id) })).sort((a, b) => place(a) - place(b)), weeks: (h.weeks || []).map(w => ({ ...w, ...mine(w.account) })) };
  // A week or a session can be an account's that has no reading in this time.
  const colored = identities(last);
  for (const id of [...h.accounts.map(a => a.id), ...h.weeks.map(w => w.account), ...h.sessions.accounts.map(a => a.id)]) if (!colored.has(id) && !left.includes(id)) left.push(id);
  const d = { ...last, rules: { ...last.rules, ...h.rules } }, ids = identities(last), group = syncGroup();
  const ctx = { past: true, h, d, now: serverNow(), from: h.from * 1000, to: h.to * 1000, ids, names: namesOf(last, h.accounts), worth: worthOf(last), drawn: new Set(), group, spanText: windowName(win, serverNow(), true) };
  replace(out => fill(out, weekUse(ctx), expiredPanel(ctx), pastSessions(ctx), h.accounts.length ? pastCards(ctx) : null));
}

const oldList = d => dated(d.fetched_at, "The last account list is too old", "The plugin read this list");
// d is the live answer, and h has the older days of a month.
const render = (d, h) => replace(out => renderNow(out, d, h));
function renderNow(out, d, h) {
  const now = Date.parse(d.now), r = d.routing, [from, to] = nowBounds(win.span, now);
  const ranked = d.providers.filter(p => p.quota_supported), other = d.providers.filter(p => !p.quota_supported);
  // The numbers are from the last answer. Once a read has failed, that isn't now.
  const today = new Date(now).toDateString() === new Date(serverNow()).toDateString();
  const ctx = { d, now, ranked, ids: identities(d), names: namesOf(d), drawn: new Set(), from, to, spanText: LIVE[win.span], failed,
    older: h && new Map(h.accounts.map(a => [a.id, a])), missing: h || !needs() ? "" : failed ? "Couldn't load these days" : "Loading", nowText: lost ? "As of " + (today ? fmt.time : clock)(now) : "Now" };
  if (d.error) out.append(div("alert", dated(d.error_at, "Could not update the account list", "The last try"), ". " + d.error));
  if (d.history_error) out.append(div("alert", "Could not keep the full usage history on disk. " + d.history_error));
  if (!d.fetched_at) out.append(div("alert", "Waiting for the first account list. The core decides for now."));
  else if (d.stale) out.append(div("alert", oldList(d), ". The core decides until the next successful read."));
  if (d.fetched_at && !r.read) out.append(div("alert", "Could not read the core's routing settings. These picks assume session affinity is on. " + (r.error || "")));
  if (r.read && !r.session_affinity) out.append(div("alert", "Session affinity is off. The core never asks Best Before. Turn on routing.session-affinity in config.yaml."));
  const top = d.fetched_at && ranked.length ? weekUse(ctx) : null;
  if (top) out.append(top);
  const gone = d.expired ? expiredPanel(ctx) : null;
  if (gone) out.append(gone);
  const resets = d.fetched_at ? resetsPanel(ctx) : null;
  if (resets) out.append(resets);
  if (d.fetched_at) {
    const heading = !ranked.length ? "Account routing" : d.stale ? "Last known accounts" : "Next new session";
    out.append(div("spread" + (top || gone ? " after-top" : ""), titled("h2", "lead", heading, ranked.length ? about("the next session", "Running sessions keep their account. Picks assume the model can use all available accounts.", statusKey()) : null), pill(r.read ? "Session affinity " + (r.session_affinity ? "on" : "off") : "Routing unknown", r.read && r.session_affinity ? "on" : "off")));
  }
  if (ranked.length) {
    out.append(el("section", "now", ...ranked.map(p => summary(p, d))));
  } else if (d.fetched_at && !other.length) out.append(div("alert", "No accounts found. Add a Claude or Codex account under Auth Files."));
  out.append(routing(ctx));
  if (ranked.length) out.append(cards(ctx));
  if (other.length) out.append(others(other));
  out.append(choices(d));
}
function message(text, err) {
  const m = $("#msg");
  m.replaceChildren();
  fill(m, ...listed(text));
  m.className = err ? "err" : "";
  m.setAttribute("role", err ? "alert" : "status");
}
// A redraw under the pointer or the keyboard would drop the crosshair or close
// an explanation, so a new result waits until the viewer leaves the chart or
// closes the explanation, for two minutes at most.
let pending = false, holding = 0;
function interacting() {
  try {
    const a = document.activeElement;
    if (hinted && hinted.closest("#out")) return true;
    return !!(document.querySelector("#out .tc:hover, #out .sum-legend:hover, #out .about:hover, #out .about.open, #out .eye:focus-visible") || (a && a.closest && a.closest("#out .tc")));
  } catch (e) { return false; }
}
function show() {
  if (interacting() && (!holding || Date.now() - holding < 12e4)) {
    pending = true;
    holding = holding || Date.now();
    return;
  }
  draw();
  // A month's older days can be missing still: the page has just opened, or a day has passed.
  fetchMissing();
}
const flush = () => setTimeout(() => { if (pending && !interacting()) show(); }, 60);
// The page reads the plugin 10 minutes after the last good read, sooner when
// something is due before that (goodFor), or a minute after a failed one, and
// only while it's visible. The Refresh button also has
// the plugin check quota with the providers, which takes it a few seconds for
// each account. It checks every account once when it starts, too. During these
// checks the page reads every 2 seconds, 30 times at most, to draw each result.
const AUTO = 10 * M, LOCK = M, FOLLOW = 30;
// A plugin that couldn't read the account list has no new numbers yet.
const good = d => !!d.fetched_at && !d.error;
let busy = false, triedAt = 0, gotAt = 0, dueAt = 0, follow = 0;
// Whether the last read failed, or there was none since the page opened with an old copy.
let lost = false;
// How long an answer is good for: 10 minutes, or until just after the next moment
// it knows about (a reset, a gate, a switch or a check), but a minute at least.
function goodFor(d) {
  const now = ms(d.now), next = d.providers.flatMap(p => [p.projected_switch && p.projected_switch.at,
    ...all(p).flatMap(x => [x.retry_at, ...[x.week, x.five_hour].flatMap(w => w ? [w.resets_at, w.gate_at] : [])])]);
  return Math.min(AUTO, Math.max(M, Math.min(...next.filter(Boolean).map(t => ms(t) - now).filter(n => n > 0)) + 2000));
}
// Between those reads the page looks at the plugin's numbers once a minute, while it's
// visible and shows now. Only a change that shows is drawn: another account is next, one
// is used or stops, use moves, or a new session came. The pace and the forecasts move too
// slowly for that, so they wait for the next change or read.
let lookedAt = 0, looking = false;
const shown = d => JSON.stringify([d.fetched_at ? 1 : 0, d.stale, d.error, d.history_error, d.routing, d.auto_results, d.decisions.length && d.decisions[0].at,
  d.providers.map(p => [p.provider, p.next, all(p).map(x => [x.id, x.group, x.why, x.last_used_at, x.usage_error, x.reset_error, (x.resets || []).map(q => [q.expires_at, q.action]),
    ...[x.week, x.five_hour].map(w => w && [w.used_percent, w.running, w.blocked, w.missing_use, Math.round(ms(w.resets_at) / M)])])])]);
async function look() {
  const k = key, base = last;
  looking = true;
  lookedAt = Date.now();
  try {
    const r = await ask("bestbefore/ranking");
    // A key that stopped working isn't sent again: the core locks out an address that keeps trying.
    if (r.status === 401 || r.status === 403) { if (k === key) refused(); return; }
    const d = r.ok ? await r.json() : null;
    // A read that came in the meantime is newer.
    if (!d || k !== key || base !== last) return;
    const changed = shown(d) !== shown(last);
    last = d;
    gotAt = Date.now();
    drift = ms(d.now) - gotAt;
    // A full read follows the checks after the plugin started again, and an account list it can't read.
    if (d.checking > 0 || !good(d)) dueAt = 0;
    if (changed && win.end == null) show();
  } catch (e) {
    // The numbers stay with their age. The next look is a minute away, and the
    // next full read says what's wrong.
  } finally { looking = false; }
}
const seconds = (t, now) => Math.max(0, Math.ceil((t - now) / 1000));
function countdown(t, now) {
  const s = seconds(t, now);
  return s ? Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0") : "Refresh due";
}
// Writes a place in the header. It's left alone while it's about the same moment,
// so a tooltip on it stays.
function put(sel, ...kids) {
  const e = $(sel), id = kids.map(k => k.say ? k.what + k.at : k).join("");
  if (e._id !== id) { e.replaceChildren(); fill(e, ...kids); }
  e._id = id;
  tickTimes(e);
}
// The header: the age of the answer, the time to the next read, and the
// Refresh button, locked during checks and for a minute after each read.
function head() {
  const now = Date.now(), b = $("#refresh"), idle = !busy && !follow;
  const locked = triedAt + LOCK > now, left = idle ? seconds(dueAt, now) : 0;
  b.hidden = $("#next").hidden = !last;
  b.setAttribute("aria-disabled", locked);
  if (idle && locked) put("#refresh", "Wait ", moment(triedAt + LOCK + drift, (t, now) => seconds(t, now) + "s", "Refresh works again", { quiet: true }));
  else put("#refresh", "Refresh");
  put("#updated", ...(!last ? [] : last.fetched_at ? ["Updated ", moment(gotAt + drift, ago, "The plugin's last answer")] : ["No update yet"]));
  $("#ring").setAttribute("stroke-dasharray", 100 * left * 1000 / AUTO + " 100");
  $("#words").textContent = left ? "Next refresh in " : "";
  $("#next").classList.toggle("work", !left);
  put("#left", follow ? "Checking " + last.checking + (last.checking === 1 ? " account..." : " accounts...")
    : busy ? "Refreshing..." : moment(dueAt + drift, countdown, "The page reads the plugin again"));
}
// The Management Center loads the page anew each time it's opened. A copy of
// the last answers lets it draw at once and go on with the countdown. The copy
// is kept where its key is, so the copy for a typed key ends with the tab.
const COPY = "bestbefore-last", VERSION = "{{version}}";
const shelf = () => typed ? sessionStorage : localStorage;
function keep() {
  try { shelf().setItem(COPY, JSON.stringify({ version: VERSION, at: gotAt, data: last, spend })); }
  catch (e) { forget(); } // no room, and an older copy would be wrong
}
function forget() {
  for (const store of [() => sessionStorage, () => localStorage]) try { store().removeItem(COPY); } catch (e) {}
}
function recall() {
  try {
    const c = JSON.parse(shelf().getItem(COPY));
    if (!c || c.version !== VERSION || !(c.at > 0 && c.at <= Date.now())) return;
    spend = c.spend;
    drift = ms(c.data.now) - c.at;
    last = c.data;
    lost = Date.now() - c.at > AUTO;
    render(last);
    gotAt = triedAt = c.at;
    nameTime();
    fetchMissing();
    // A copy from the middle of the checks is out of date already.
    dueAt = last.checking > 0 || !good(last) ? 0 : gotAt + goodFor(last);
    if (spend === undefined && dueAt > Date.now()) readSpend(); // the viewer left before Fair Share answered
  } catch (e) {
    spend = undefined;
    last = null;
    lost = false;
    drift = 0;
    $("#out").replaceChildren();
  }
}
function ask(path, method = "GET", signal) {
  const opts = { method, cache: "no-store", headers: { Authorization: "Bearer " + key }, signal };
  try { opts.signal = signal || AbortSignal.timeout(30000); } catch (e) {}
  // Each browser has its own words for a proxy that isn't there, and none are for people.
  return fetch("/v0/management/" + path, opts).catch(e => { throw e.name === "TypeError" ? new Error("The proxy didn't answer.") : e; });
}
// Fair Share may not be on this proxy, so the page draws without it and adds
// the dollars when they come. Any failure leaves the percents alone.
async function readSpend() {
  const k = key, had = !!spend;
  let got = null;
  try {
    const r = await ask("fairshare/usage"), a = r.ok ? (await r.json()).accounts : null;
    if (a && Array.isArray(a.list)) got = a;
  } catch (e) {}
  if (k !== key || !last) return;
  spend = got;
  keep();
  // A past page needs a redraw only for its first dollars.
  if (win.end == null ? got || had : got && !had) show();
}
// The key doesn't work any more: back to the sign-in form, with nothing left behind.
function refused() {
  key = "";
  last = null;
  pending = false;
  spend = undefined;
  follow = drift = 0;
  lost = false;
  win = { span: win.span, end: null };
  closeHint();
  clearTimeout(turning);
  if (asking) asking.abort();
  asking = failed = null;
  answers.clear();
  dim(false);
  try { sessionStorage.removeItem("bestbefore-key"); } catch (e) {}
  forget();
  $("#out").replaceChildren();
  $("#signin").hidden = false;
  nameTime();
  head();
  message("That management key was refused.", true);
}
async function refresh(check) {
  if (!key || busy) return;
  const step = follow > 0;
  busy = true;
  triedAt = Date.now();
  head();
  if (!last) message("Loading the account order...");
  try {
    const r = await (check ? ask("bestbefore/refresh", "POST") : ask("bestbefore/ranking"));
    if (r.status === 401 || r.status === 403) return refused();
    if (!r.ok) throw new Error("HTTP " + r.status);
    const d = await r.json();
    follow = !(d.checking > 0) ? 0 : step ? follow - 1 : FOLLOW;
    last = d;
    gotAt = Date.now();
    drift = ms(d.now) - gotAt;
    lost = false;
    // While it follows the checks, a read is due at the second tick, which can come a little early.
    dueAt = follow ? triedAt + 1500 : gotAt + (good(d) ? goodFor(d) : M);
    $("#signin").hidden = true;
    message("");
    nameTime();
    // A past page stays as it is, because this answer is about now. One that failed, or
    // that the plugin gave before it knew its accounts, gets another try.
    if (win.end == null) show(); else fetchMissing();
    keep();
    if (!step) readSpend(); // only once the proxy has accepted the key
  } catch (e) {
    follow = 0;
    dueAt = Date.now() + M;
    const why = " the account order: " + e.message.replace(/\.$/, "") + ". ";
    message(last ? ["Couldn't refresh" + why + "This is ", moment(gotAt + drift, () => "the last update", "The plugin's last answer"), "."]
      : ["Couldn't load" + why + "The page tries again ", moment(dueAt + drift, () => "in a minute", "The next try"), "."], true);
    // The numbers stay, and "Now" becomes the time they are from.
    if (last && !lost) { lost = true; if (win.end == null) show(); }
  } finally {
    busy = false;
    head();
  }
}
$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  key = $("#key").value.trim();
  typed = true;
  $("#key").value = "";
  try { sessionStorage.setItem("bestbefore-key", key); } catch (e) {}
  refresh();
});
$("#refresh").addEventListener("click", () => Date.now() < triedAt + LOCK ? undefined : refresh(true));
$("#out").addEventListener("pointerout", flush);
$("#out").addEventListener("focusout", flush);
// The small tooltip shows at once on hover, on keyboard focus and on a tap. Leaving,
// Escape, scrolling and a tap elsewhere close it. The pointer can move onto it.
let keyed = false, tapped = null, finger = false;
const hintOf = e => e.target && e.target.closest ? e.target.closest("[data-hint]") : null;
function leaveHint() {
  clearTimeout(hintTimer);
  if (hinted && hintBy === "mouse") hintTimer = setTimeout(closeHint, 150);
}
document.addEventListener("pointerover", e => {
  if (e.pointerType === "touch") return;
  if (hintOf(e)) openHint(hintOf(e), "mouse");
  else if (e.target.closest && e.target.closest("#hint")) clearTimeout(hintTimer);
  else leaveHint();
});
document.documentElement.addEventListener("pointerleave", leaveHint);
document.addEventListener("pointerup", e => {
  if (e.pointerType !== "touch" || !tapped || hintOf(e) !== tapped) return;
  // A tap on a button does what it says. Its tooltip shows only if the button is off,
  // or gives the exact ends of the time shown.
  if (tapped.closest("button") === tapped && tapped !== nameButton && tapped.getAttribute("aria-disabled") !== "true") return;
  if (hinted === tapped) closeHint(); else openHint(tapped, "tap");
});
document.addEventListener("focusin", e => {
  const t = hintOf(e) || (e.target.closest("button") ? e.target.querySelector("time") : null);
  if (keyed && t) openHint(t, "key");
});
document.addEventListener("focusout", () => { if (hinted && hintBy === "key") closeHint(); });
// The tooltip of one row can lie over the next one. Pointing there means that row.
hintBox.addEventListener("pointermove", e => {
  if (hintBy !== "mouse") return;
  const under = document.elementsFromPoint(e.clientX, e.clientY).map(n => n.closest("[data-hint]")).find(Boolean);
  if (under && under !== hinted) openHint(under, "mouse");
});
window.addEventListener("scroll", () => {
  // Tab scrolls to the time it moves to, whose tooltip has to stay. A redraw that scrolls
  // to keep its place moves nothing under the pointer.
  const own = kept != null && Math.abs(window.scrollY - kept) < 1;
  kept = null;
  if (hinted && !own) { if (hintBy === "key") showHint(); else closeHint(); }
  // The control gets a surface of its own once the page runs under it.
  const bar = $("#time"), at = parseFloat(getComputedStyle(bar).top) || 0;
  bar.classList.toggle("stuck", window.scrollY > 0 && bar.getBoundingClientRect().top <= at + 1);
}, true);
// A tap outside a chart closes its tooltip on touch screens.
document.addEventListener("pointerdown", e => {
  const inside = sel => e.target && e.target.closest && e.target.closest(sel);
  keyed = false;
  finger = e.pointerType === "touch";
  tapped = hintOf(e);
  if (hinted && hinted !== tapped && !inside("#hint")) closeHint();
  const ab = inside(".about");
  for (const a of document.querySelectorAll("#out .about.open")) if (a !== ab) a.classList.remove("open");
  if (inside(".tc-box")) return;
  for (const f of document.querySelectorAll("#out [data-chart]")) if (f._hover) f._hover.hide();
});
document.addEventListener("keydown", e => {
  keyed = true;
  if (e.key !== "Escape") return;
  closeHint();
  for (const a of document.querySelectorAll("#out .about.open")) a.classList.remove("open");
});
if (!key) key = appKey();
if (key) recall();
else {
  forget();
  $("#signin").hidden = false;
}
// Each second counts down the lock and the next read, and ages "Updated". A read
// that comes due in a hidden tab waits until the tab is shown.
function beat() {
  if (dueAt - Date.now() > AUTO) dueAt = 0; // the computer's clock was set back
  if (lookedAt > Date.now()) lookedAt = 0;
  head();
  if (document.hidden) return;
  tickTimes($("#out"));
  nameTime(); // midnight turns "Yesterday" into a date
  if (pending) show();
  if (Date.now() >= dueAt) refresh();
  else if (last && win.end == null && !busy && !follow && !lost && !looking && Date.now() >= Math.max(gotAt, lookedAt) + M) look();
}
beat();
setInterval(beat, 1000);
document.addEventListener("visibilitychange", beat);
</script>
</body>
</html>
`
