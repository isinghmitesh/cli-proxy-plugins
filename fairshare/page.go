package main

// markPath draws the Fair Share mark, three bars on a 22 by 22 grid.
const markPath = "M1 4a2 2 0 0 1 2-2h16v5H1zm0 5h13v5H1zm0 7h8v5H3a2 2 0 0 1-2-2z"

// usagePage is served at /v0/resource/plugins/fairshare/usage, the same bytes
// for every request. Teammates sign in with their own key and see their usage,
// which the plugin returns on GET /v1/models when asked with X-Fairshare-Usage.
// Admins sign in with the management key; the page then reads and writes
// plugins.configs.fairshare through the core's own v8 config API.
// No external scripts, fonts or images. Works from 320px wide upwards, and
// follows the Management Center's light or dark theme.
const usagePage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<title>Team usage</title>
<style>
  :root {
    color-scheme: light;
    --bg: #fff; --text: #191b22; --muted: #636977; --line: #e3e5eb; --soft: #f6f7f9; --edge: #d5d8e0;
    --ink: #514ad6; --volume: #8996bd; --ok: #18845e; --warn: #aa6605; --bad: #c23939;
    --c1: #257de0; --c2: #b10b69; --c3: #4f42c9; --c4: #219576; --c5: #a14206; --c6: #a09600; --c7: #2e6386; --c8: #8791af;
  }
  :root[data-theme=dark] {
    color-scheme: dark;
    --bg: #121316; --text: #eeeef1; --muted: #a2a6b2; --line: #2b2d34; --soft: #1b1c21; --edge: #393c46;
    --ink: #a49aff; --volume: #7e8cba; --ok: #4ec69b; --warn: #ecb35c; --bad: #ff8080;
    --c1: #338ced; --c2: #fc65b6; --c3: #a4a1ee; --c4: #33a182; --c5: #fe6a00; --c6: #b8e45c; --c7: #6edbfc; --c8: #6c7587;
  }
  * { box-sizing: border-box; }
  html { -webkit-text-size-adjust: 100%; }
  body { margin: 0; background: var(--bg); color: var(--text); font: 14px/1.45 -apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif;
    font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
  .wrap { max-width: 1144px; margin: 0 auto; padding: 0 max(24px, env(safe-area-inset-right)) 44px max(24px, env(safe-area-inset-left)); }
  /* The Management Center's floating buttons reach 76px down from the top of the frame. */
  [data-embedded] .wrap { padding-top: 80px; }
  [hidden], #msg:empty { display: none !important; }
  .top, .toolbar, .row, .btns, .check, .heading, .controls, .status, .line, .ch { display: flex; align-items: center; gap: 8px; }
  .top, .heading, .line, .ch { justify-content: space-between; }
  .top { min-height: 64px; border-bottom: 1px solid var(--line); }
  .brand { font-size: 16px; font-weight: 650; letter-spacing: -.035em; white-space: nowrap; }
  .brand svg { color: var(--ink); }
  .version { font-size: 12px; font-weight: 450; letter-spacing: 0; color: var(--muted); }
  #who { font-size: 13px; color: var(--muted); padding-left: 12px; margin-left: 4px; border-left: 1px solid var(--edge); }
  .toolbar, .btns, .heading { flex-wrap: wrap; }
  h1, h2, h3, p { margin: 0; }
  h1 { font-size: 25px; font-weight: 650; letter-spacing: -.04em; }
  h2 { font-size: 18px; font-weight: 620; letter-spacing: -.025em; }
  .heading, #out > h2 { margin: 26px 0 14px; }
  .muted, .small, .hint, .count, .check, label { font-size: 13px; color: var(--muted); }
  #updated { margin-right: 6px; }
  #next { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; color: var(--muted); white-space: nowrap; }
  #next svg { width: 14px; height: 14px; transform: rotate(-90deg); }
  #next circle { fill: none; stroke: var(--line); stroke-width: 2.5; }
  #next #ring { stroke: var(--ink); }
  button, select, summary { font: inherit; font-size: 13px; font-weight: 500; min-height: 34px; padding: 0 11px; border-radius: 6px;
    border: 1px solid var(--edge); background: var(--bg); color: var(--text); cursor: pointer; touch-action: manipulation; }
  select { max-width: min(40vw, 300px); }
  button:hover, summary:hover, select:hover { background: var(--soft); }
  button.primary { color: var(--bg); background: var(--text); border-color: var(--text); }
  button.primary:hover { opacity: .88; }
  button.danger { color: var(--bg); background: var(--bad); border-color: var(--bad); }
  button.danger:hover { background: var(--bad); opacity: .88; }
  button.slim { min-height: 30px; padding: 0 9px; }
  #signout, summary { border-color: transparent; }
  input:not([type=checkbox]):not([type=range]) { font: inherit; font-size: 16px; min-height: 40px; width: 100%; min-width: 0;
    padding: 0 10px; border: 1px solid var(--edge); border-radius: 6px; background: var(--bg); color: var(--text); }
  input::placeholder { color: var(--muted); }
  :focus-visible { outline: 2px solid var(--ink); outline-offset: 3px; }
  .card, .overview, .people { border: 1px solid var(--line); border-radius: 10px; }
  .card { padding: 18px; }
  #msg { margin: 12px 0; padding: 10px 12px; border-radius: 6px; background: var(--soft); }
  #msg.err { color: var(--bad); }
  #msg.ok { color: var(--ok); }
  .signin { max-width: 420px; margin: 10vh auto 0; display: grid; gap: 16px; }
  .row input { flex: 1; }
  .check input { width: 18px; height: 18px; margin: 0; }

  .period { display: flex; border-radius: 7px; background: var(--soft); padding: 2px; }
  .period button { min-height: 30px; color: var(--muted); background: transparent; border-color: transparent; }
  .period button[aria-pressed=true] { background: var(--bg); border-color: var(--line); color: var(--text); box-shadow: 0 1px 2px #0000000a; }
  /* The time control. It stays in sight, and gets a surface once the page runs under it. */
  .time { position: sticky; top: 8px; z-index: 40; display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; margin: 10px -9px -12px; padding: 6px 8px;
    border: 1px solid transparent; border-radius: 10px; }
  .time.stuck { background: var(--bg); border-color: var(--line); box-shadow: 0 10px 26px -14px #08101c66; }
  .time select { max-width: 200px; min-width: 64px; text-overflow: ellipsis; }
  .time .period { flex: none; }
  .time .period button { display: inline-flex; align-items: center; justify-content: center; min-width: 36px; min-height: 32px; }
  .time svg { flex: none; width: 15px; height: 15px; }
  .time [aria-disabled=true], .time [aria-disabled=true]:hover { cursor: default; background: none; }
  .time [aria-disabled=true] svg { opacity: .35; }
  .shown { display: flex; align-items: center; gap: 8px; min-height: 36px; }
  .shown button { white-space: nowrap; }
  .shown > span { position: relative; display: inline-flex; }
  .shown .short { display: none; }
  .shown input:not([type=checkbox]):not([type=range]) { position: absolute; left: 0; bottom: 0; width: 100%; height: 100%; min-height: 0; padding: 0; border: 0; opacity: 0; pointer-events: none; }
  #name { display: inline-flex; align-items: center; gap: 7px; padding: 0 9px; border-color: transparent; font-size: 14px; font-weight: 550; }
  #name svg { color: var(--muted); }
  .turn { position: relative; display: inline-flex; }
  .turn i { position: absolute; inset: 0; border: 2px solid var(--line); border-top-color: var(--ink); border-radius: 50%; opacity: 0; }
  .busy .turn svg { opacity: 0; transition: opacity 0s .3s; }
  .busy .turn i { opacity: 1; transition: opacity 0s .3s; animation: turn .8s linear infinite; }
  @keyframes turn { to { transform: rotate(1turn); } }
  @media (prefers-reduced-motion: reduce) { .busy .turn i { animation: none; } }
  /* While another time loads, the old page stays, dimmed if that takes long. */
  #out { transition: opacity .15s; }
  #out:not(:empty) { min-height: 100vh; }
  #out.waiting { opacity: .4; pointer-events: none; transition: opacity .2s .6s; }
  .missing { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 14px; padding: 10px 12px; border-radius: 6px; background: var(--soft); font-size: 13px; }
  .missing b { color: var(--bad); font-weight: 550; }
  .use .missing, .use .empty { margin: auto 0; }
  /* The Management Center's floating buttons are 24 to 76px from the top, and on a phone 12 to
     60px. The control shares their line where there is room for the longest names, and goes
     under them where there isn't. */
  [data-embedded] .time { top: 22px; margin-top: 0; }
  @media (max-width: 1380px) { [data-embedded] .time { top: 82px; } }
  @media (max-width: 600px) { [data-embedded] .time { top: 66px; } }

  .overview { display: grid; grid-template-columns: minmax(218px, 24%) 1fr; }
  .totals { display: grid; align-content: space-between; gap: 16px; padding: 22px 24px; border-right: 1px solid var(--line); }
  .total strong { display: inline-block; font-weight: 600; font-size: 25px; letter-spacing: -.035em; }
  .total .bar { margin: 4px 0 6px; }
  .totals.past { align-content: start; }
  .change { font-size: 13px; font-weight: 500; }
  .toward { font-size: 13px; color: var(--muted); }
  .toward > div:first-child { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 0 8px; }
  .toward b { font-weight: 600; color: var(--text); }
  .toward .small { font-size: 12px; }
  .running { display: flex; align-items: baseline; gap: 6px; flex-wrap: wrap; border-top: 1px solid var(--line); padding-top: 13px; }
  .running b { font-size: 16px; }
  .running .status { margin-left: auto; }
  .models { font-size: 12px; color: var(--muted); width: 100%; }
  /* The chart is as tall as the totals beside it. */
  .use { display: flex; flex-direction: column; min-width: 0; padding: 18px 22px 10px; }
  .overview.bare { grid-template-columns: minmax(0, 1fr); }
  .overview.bare .use { min-height: 340px; }
  .use .tc { flex: 1; display: grid; }
  .use .tc-box { position: relative; }
  .use .tc-box svg { position: absolute; inset: 0; }
  .use .titled { margin-bottom: 8px; }
  .use h3 { font-size: 13px; font-weight: 550; }
  .use .sum { margin-left: auto; font-size: 13px; color: var(--muted); }
  .use .sum b { margin-left: 4px; font-weight: 600; color: var(--text); }
  .day { --amount: 64px; display: flex; align-items: center; gap: 12px; min-width: 0; font-size: 12px; color: var(--muted); }
  .day .tc { flex: 1; min-width: 0; }
  .day .line { flex: 0 0 var(--amount); order: 1; justify-content: flex-end; }
  .day strong { font-size: 13px; font-weight: 550; color: var(--text); }
  .labels .line { font-size: 12px; }
  .labels .line span + span { font-weight: 400; }

  .count { margin-left: 6px; font-weight: 500; }
  .flags { display: flex; gap: 14px; margin: 0 auto 0 12px; }
  .ok { color: var(--ok); } .warn { color: var(--warn); } .bad { color: var(--bad); } .off { color: var(--muted); }
  .status { gap: 6px; font-size: 12px; font-weight: 500; }
  .status::before { content: ""; background: currentColor; width: 6px; height: 6px; border-radius: 50%; flex: none; }
  .columns { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, 2fr) 130px repeat(2, minmax(0, 1fr)) 106px 66px 54px;
    align-items: center; gap: 1.5%; padding: 14px 18px; }
  .pace { font-size: 12px; color: var(--muted); }
  .pace strong { display: block; font-size: 13px; font-weight: 550; color: var(--text); }
  .person .pace { text-align: right; }
  .totals .pace { font-size: 13px; }
  .totals .pace strong { font-size: 16px; }
  .labels { color: var(--muted); background: var(--soft); font-size: 12px; font-weight: 500; padding-block: 9px; border-radius: 10px 10px 0 0; }
  .person { position: relative; border-top: 1px solid var(--line); }
  .person.picked { background: var(--soft); }
  .person h3 { font-weight: 580; font-size: 14px; margin-bottom: 3px; }
  .meter, .metric { font-size: 13px; text-align: right; }
  .labels .metric { font-size: inherit; }
  .meter span, .metric span { color: var(--muted); }
  .meter b { font-weight: 550; }
  .meter .limit { min-height: 24px; margin-block: -3px; padding: 0; border: 0; border-radius: 3px; background: none; color: var(--muted); font-size: inherit;
    font-weight: 400; text-decoration: underline dashed var(--edge); text-underline-offset: 3px; }
  .meter .limit:hover { background: none; color: var(--text); text-decoration-color: currentColor; }
  .identity .link { display: block; min-height: 24px; margin: 2px 0 -5px; padding: 0; border: 0; border-radius: 3px; background: none; color: var(--muted);
    font-size: 12px; font-weight: 400; text-align: left; text-decoration: underline dashed var(--edge); text-underline-offset: 3px; }
  .identity .link:hover { background: none; color: var(--text); text-decoration-color: currentColor; }
  .bar { height: 4px; border-radius: 2px; background: var(--line); overflow: hidden; margin-top: 6px; }
  .bar i { display: block; height: 100%; background: var(--ok); }
  .bar i.warn { background: #db911b; } .bar i.full { background: var(--bad); }
  .bar.none { visibility: hidden; }
  /* A time shows its moment in full in the page's one tooltip, on hover, focus or tap. */
  .when:hover, .when:focus-visible { cursor: help; text-decoration: underline dotted 1px; text-underline-offset: 3px; }
  .when:focus-visible { outline-offset: 1px; border-radius: 3px; }
  #hint { position: fixed; z-index: 60; left: 0; top: 0; width: max-content; max-width: min(300px, calc(100vw - 16px)); padding: 8px 11px;
    border: 1px solid transparent; border-radius: 7px; background: var(--text); color: var(--bg); box-shadow: 0 6px 22px #08101c38;
    font-size: 12px; font-weight: 400; line-height: 1.5; letter-spacing: 0; text-align: left; white-space: normal; }
  #hint b, #hint span { display: block; }
  #hint b { font-weight: 600; }
  #hint b + span, #hint span + span { opacity: .75; }
  /* An eye button keeps an explanation off the page until the viewer hovers, focuses or taps it. */
  .titled { display: flex; align-items: center; gap: 4px; }
  .about { position: relative; display: inline-flex; vertical-align: middle; margin-block: -6px; font-size: 13px; font-weight: 400; letter-spacing: 0; line-height: 1.5; }
  .eye { display: inline-flex; align-items: center; justify-content: center; width: 26px; min-height: 26px; padding: 0; border: 0; border-radius: 50%; background: none; color: var(--muted); }
  .eye:hover, .about.open .eye { color: var(--ink); background: var(--soft); }
  .about .pop { display: none; position: absolute; z-index: 30; top: 100%; left: -6px; margin-top: 6px; width: max-content; max-width: min(360px, 82vw); padding: 11px 13px;
    border: 1px solid var(--line); border-radius: 10px; background: var(--bg); color: var(--text); box-shadow: 0 18px 44px -10px #08101c59; text-align: left; white-space: normal; }
  .about .pop::before { content: ""; position: absolute; left: 0; right: 0; top: -8px; height: 8px; }
  .eye:focus-visible + .pop, .about.open .pop { display: block; }
  @media (hover: hover) { .about:hover .pop { display: block; } }
  /* The heading of the people list has the eye for every row. Phones have no heading. */
  .person .pace .about { display: none; }

  .split { display: flex; gap: 2px; height: 12px; border-radius: 3px; overflow: hidden; }
  .sq { flex: none; width: 9px; height: 9px; border-radius: 2px; background: var(--k); }
  .split .sq { flex: 1 1 0; width: auto; height: auto; min-width: 2px; border-radius: 0; }
  .parts { display: flex; flex-wrap: wrap; gap: 4px 16px; margin-top: 8px; font-size: 12px; color: var(--muted); }
  .parts span { display: inline-flex; align-items: center; gap: 6px; }
  .parts b, .saved b { color: var(--text); font-weight: 550; }
  .saved { margin-top: 10px; font-size: 13px; color: var(--muted); }
  .saved .split { height: 8px; margin-top: 5px; }
  .saved .parts { margin-top: 5px; }
  .shares { grid-column: 1 / -1; display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr)); gap: 18px 36px; padding: 18px 24px; border-top: 1px solid var(--line); }
  .shares h3 { margin-bottom: 8px; font-size: 13px; font-weight: 550; }
  .paid { display: grid; grid-template-columns: minmax(218px, 24%) 1fr; align-items: center; margin-top: 14px; padding: 16px 0; border: 1px solid var(--line); border-radius: 10px; font-size: 13px; color: var(--muted); }
  .paid > * { padding: 0 24px; }
  .paid strong { display: block; font-size: 32px; font-weight: 650; letter-spacing: -.04em; line-height: 1.2; color: var(--text); }
  .paid .pair { display: grid; gap: 10px; }
  .paid .pair i { display: block; height: 12px; min-width: 2px; margin-top: 4px; border-radius: 3px; background: var(--k); }
  .paid.unset { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 10px; padding: 12px 24px; }
  .paid.unset > * { padding: 0; }
  .paid.unset button { padding: 0 11px; }
  .fable { margin-top: 8px; font-size: 12px; color: var(--muted); }
  .fable b { color: var(--text); font-weight: 550; }
  .fable .amount { white-space: nowrap; }
  .fable .bar { height: 3px; margin-top: 4px; }
  .fable .bar i { background: var(--ink); }
  .fable .bar i.warn { background: #db911b; } .fable .bar i.full { background: var(--bad); }
  .identity .status + .status { margin-top: 3px; }
  .blocked { margin-top: 5px; font-size: 12px; color: var(--muted); }
  .blocked b, .meter .blocked b { font-weight: 550; color: var(--text); }
  .meter .blocked span { color: inherit; }
  .tip i.stop { flex: none; width: 9px; height: 4px; border-radius: 1px; background: var(--k); }
  .mobile { display: none; }
  summary { list-style: none; display: inline-flex; align-items: center; gap: 9px; }
  summary::-webkit-details-marker { display: none; }
  summary::after { content: ""; width: 6px; height: 6px; border: solid currentColor; border-width: 0 1.5px 1.5px 0; transform: translateY(-2px) rotate(45deg); }
  details[open] > summary::after { transform: translateY(2px) rotate(225deg); }
  .person > .edit { position: absolute; top: 21px; right: 10px; border-color: transparent; }
  .newkey { margin-bottom: 14px; }
  .newkey > p { margin-bottom: 10px; font-size: 14px; font-weight: 600; }

  /* One dialog edits a person, edits the team defaults, adds a person or shows a person's API key. */
  dialog { width: min(480px, calc(100% - 24px)); max-height: calc(100% - 24px); padding: 0; overflow: auto; overscroll-behavior: contain;
    border: 1px solid var(--edge); border-radius: 12px; background: var(--bg); color: var(--text); box-shadow: 0 24px 60px #00000038; }
  [data-embedded] dialog { max-height: calc(100% - 168px); }
  dialog::backdrop { background: #10121880; }
  [data-theme=dark] dialog::backdrop { background: #000000b3; }
  .dlg { display: grid; gap: 16px; padding: 20px 22px 22px; }
  .dlg header { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
  .dlg h2 { font-size: 17px; }
  .dlg .x { flex: none; width: 32px; min-height: 32px; padding: 0; margin: -6px -10px 0 0; border-color: transparent; color: var(--muted); font-size: 20px; line-height: 1; }
  .dlg fieldset { display: grid; gap: 16px; min-width: 0; margin: 0; padding: 0; border: 0; }
  .fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px 16px; }
  .dlg label:not(.check) { display: grid; gap: 5px; align-content: start; color: var(--text); font-weight: 500; }
  .help, .error { font-size: 12px; font-weight: 400; color: var(--muted); }
  .error { color: var(--bad); }
  .error:empty, .alert:empty { display: none; }
  input[aria-invalid=true] { border-color: var(--bad); }
  .fablebox, .paidbox { display: grid; gap: 14px; padding-top: 16px; border-top: 1px solid var(--line); }
  .fablebox .check { align-items: flex-start; color: var(--text); font-weight: 500; }
  .fablebox .check input { margin-top: 1px; flex: none; }
  .fablebox .check .help { display: block; margin-top: 2px; }
  .access { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding-top: 16px; border-top: 1px solid var(--line); }
  .access .check { align-items: flex-start; color: var(--text); font-weight: 500; }
  .access .check input { margin-top: 1px; flex: none; }
  .access .help { display: block; margin-top: 2px; }
  button.remove { flex: none; margin-right: -11px; border-color: transparent; color: var(--bad); }
  .alert { padding: 9px 11px; border-radius: 6px; background: var(--soft); color: var(--bad); font-size: 13px; }
  .dlg footer { display: flex; justify-content: flex-end; gap: 8px; }
  .empty { text-align: center; color: var(--muted); padding: 28px 12px; }
  .code { border: 1px solid var(--line); border-radius: 7px; overflow: hidden; }
  .pricebox > summary { display: flex; flex-wrap: wrap; gap: 6px 10px; width: fit-content; max-width: 100%; margin: 26px 0 14px;
    padding-left: 0; cursor: pointer; }
  .pricebox > summary:hover { background: none; }
  .pricebox:not([open]) > summary { margin-bottom: 0; }
  .pricebox > summary .count { margin-left: 0; color: var(--muted); font-size: 13px; }
  .prices { padding-block: 6px; }
  .prices > .hint { margin: 10px 0; }
  .price { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, .8fr) minmax(0, 2.2fr); gap: 12px;
    align-items: baseline; padding: 11px 0; border-top: 1px solid var(--line); font-size: 13px; }
  .prices > .hint + .price { border-top: 0; }
  .price b { font-weight: 550; overflow-wrap: anywhere; }
  .price span { color: var(--muted); font-variant-numeric: tabular-nums; }
  .price .warn { color: var(--warn); }
  .ch { padding: 6px 8px 6px 12px; background: var(--soft); font-size: 13px; font-weight: 550; }
  .ch button { flex: none; }
  /* At 12px a whole key fits on one line of the dialog. A click selects all of it. */
  pre { margin: 0; padding: 12px; user-select: all; -webkit-user-select: all; font: 12px/1.55 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; white-space: pre-wrap; word-break: break-all; }

  .burn { margin-top: 26px; }
  .burn .heading { margin: 0 0 14px; }
  .burn .panel { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; padding: 16px 18px; border: 1px solid var(--line); border-radius: 10px; }
  .burn .idle { font-size: 12px; color: var(--muted); }
  .tc { position: relative; }
  .tc-box { line-height: 0; border-radius: 6px; touch-action: pan-y; }
  .tc svg { display: block; cursor: crosshair; }
  .tc text { font-size: 11px; fill: var(--muted); }
  .tc .name { font-weight: 600; fill: var(--text); paint-order: stroke; stroke: var(--bg); stroke-width: 4px; stroke-linejoin: round; }
  .tc .now { font-weight: 600; fill: var(--text); }
  .tc .grid { stroke: var(--line); }
  .tc .limit { stroke: var(--bad); stroke-width: 1.5; stroke-dasharray: 6 4; }
  .tc .own { stroke-width: 3; stroke-dasharray: none; }
  .tc .over { fill: var(--ink); opacity: .1; }
  .tc .even { stroke: var(--muted); stroke-width: 1.25; stroke-dasharray: 2 4; }
  .tc .nowline { stroke: var(--text); opacity: .35; }
  .tc .ln { fill: none; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
  .tc .dash { stroke-dasharray: 5 4; }
  .tc .stopped { stroke: var(--bad); stroke-width: 5; }
  .tc .dot { stroke: var(--bg); stroke-width: 2; }
  .tc .cross { stroke: var(--text); opacity: .55; }
  .tc .brush { fill: var(--ink); fill-opacity: .13; stroke: var(--ink); stroke-opacity: .55; }
  .tc .unzoom { position: absolute; top: 0; right: 0; z-index: 2; }
  .tip { position: absolute; top: 24px; z-index: 3; pointer-events: none; padding: 8px 10px; border-radius: 7px; background: var(--text); color: var(--bg);
    font-size: 12px; line-height: 1.5; width: max-content; max-width: min(460px, calc(100vw - 48px)); white-space: normal; box-shadow: 0 6px 22px #08101c38; }
  .tip div { display: flex; align-items: center; gap: 7px; }
  .tip span { opacity: .75; }
  .tip .me span { opacity: 1; font-weight: 600; }
  .swatch { display: inline-block; flex: none; width: 16px; border-top: 3px solid var(--k); border-radius: 2px; }
  .swatch.dash { border-top-style: dashed; }
  .picks { display: grid; grid-template-columns: repeat(auto-fit, minmax(236px, 1fr)); gap: 8px; }
  .picks button { display: grid; flex: 1 0 236px; align-content: start; gap: 4px; white-space: normal; padding: 9px 12px; text-align: left; font-weight: 400; border-color: var(--line); border-radius: 8px; }
  .picks button:hover, .picks button[aria-pressed=true] { border-color: var(--k); }
  .picks button[aria-pressed=true] { box-shadow: 0 0 0 1px var(--k) inset; }
  .picks .who { display: flex; flex-wrap: wrap; align-items: center; gap: 2px 8px; font-weight: 600; }
  .picks .small b { font-weight: 600; color: var(--text); }
  .picks .at { display: block; }
  .burn .hint .status { margin-left: 10px; }
  .picks .bar { position: relative; margin: 2px 0; }
  .picks .bar i { position: absolute; inset: 0 auto 0 0; background: var(--k); }
  .picks .bar i.next { opacity: .35; }
  .keys { display: flex; flex-wrap: wrap; gap: 4px 16px; margin-top: 8px; font-size: 12px; color: var(--muted); }
  .keys > span { display: inline-flex; align-items: center; gap: 7px; }
  .tc-table { max-height: 300px; overflow: auto; }
  .tc-table table { width: 100%; border-collapse: collapse; font-size: 12px; }
  .tc-table th, .tc-table td { padding: 4px 8px; text-align: right; border-top: 1px solid var(--line); white-space: nowrap; }
  .tc-table th { position: sticky; top: 0; border: 0; background: var(--bg); color: var(--muted); font-weight: 500; }
  .tc-table .now td { background: var(--soft); font-weight: 600; }
  .tc-table th:first-child, .tc-table td:first-child { text-align: left; }

  @media (max-width: 1080px) {
    .columns { grid-template-columns: minmax(0, 1fr) minmax(0, 1.7fr) 126px repeat(2, minmax(0, 1fr)) 56px 60px;
      gap: 1.3%; padding-inline: 12px; }
    .calls { display: none; }
    .meter .mobile:last-child { display: block; margin-top: 5px; font-size: 12px; }
    .day { gap: 6px; }
    .labels .line span + span { display: none; }
  }
  @media (max-width: 880px) {
    .burn .panel { padding: 14px; }
    .totals { padding: 18px; }
    .use { padding-inline: 14px; }
    .shares { padding-inline: 18px; }
    .paid > * { padding: 0 18px; }
    .wrap { padding-inline: 16px; }
  }
  @media (min-width: 741px) and (max-width: 880px) {
    .columns { grid-template-columns: minmax(0, 1fr) minmax(0, 1.45fr) 126px 90px 106px 50px 60px; gap: 8px; }
    .day { --amount: 50px; }
    .meter, .metric { font-size: 12px; }
  }
  @media (max-width: 740px) {
    .day { grid-column: 1/-1; display: block; }
    .day .line { justify-content: space-between; margin: 0 0 6px; }
    .person > .edit { top: 14px; }
    .price { grid-template-columns: minmax(0, 1fr) auto; gap: 2px 12px; }
    .price span:last-child { grid-column: 1/-1; }
    .top { flex-wrap: wrap; padding: 10px 0; gap: 0; }
    .toolbar { margin-left: auto; }
    #words { display: none; }
    .overview { grid-template-columns: minmax(0, 1fr); }
    .totals { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 14px; padding: 14px; border: 0; border-bottom: 1px solid var(--line); }
    .total strong { font-size: 21px; }
    .running { grid-column: 1/-1; border: 0; padding: 0; }
    .totals > .titled { grid-column: 1/-1; }
    .shares { padding: 14px; }
    .paid { grid-template-columns: minmax(0, 1fr); gap: 12px; padding: 14px 0; }
    .paid > * { padding: 0 14px; }
    .paid.unset { padding: 12px 14px; }
    /* On a phone the cards stay one row that scrolls sideways. */
    .picks { display: flex; margin: -4px; padding: 4px; overflow-x: auto; scrollbar-width: thin; }
    .person .pace .about { display: inline-flex; }
    .use { padding: 14px 10px 8px; }
    .labels, .bar.none { display: none; }
    .person:first-of-type { border: 0; }
    .columns:not(.labels) { grid-template-columns: repeat(2, minmax(0, 1fr)); padding: 14px; gap: 10px 16px; }
    .identity { grid-column: 1/-1; padding-right: 58px; }
    .identity h3 { font-size: 15px; }
    .mobile { display: block; font-size: 12px; }
    .meter, .metric { text-align: left; align-self: start; }
    .pace { grid-column: 1/-1; display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
    .totals .pace strong { font-size: 14px; }
    .metric:not(.calls) { grid-column: 1/-1; display: flex; gap: 4px; font-size: 12px; }
    .metric .models { width: auto; margin-left: auto; }
    .flags { order: 3; width: 100%; margin: 0; }
    .heading { margin: 20px 0 10px; }
    .heading h1 { font-size: 22px; }
    button, select, summary, button.slim { min-height: 38px; }
    .period button { min-height: 34px; }
    .card { padding: 12px; }
    /* Two lines: the arrows with the spans, then the name with the person picker. */
    .time { gap: 4px 6px; margin-bottom: -8px; padding: 6px; }
    .time .period { width: 100%; }
    .time .period button { flex: 1; min-width: 0; min-height: 40px; padding: 0; }
    .shown { flex: 1 1 0; gap: 4px; min-width: 0; min-height: 38px; }
    .shown > span { min-width: 0; }
    .shown .long { display: none; }
    .shown .short { display: inline; }
    .shown #name { padding: 0 6px; font-size: 13px; line-height: 1.25; text-align: left; white-space: normal; overflow-wrap: normal; }
    .time select { order: 1; flex: 0 1 auto; }
  }
  @media (max-width: 480px) {
    #next:not(.work) > span, #updated:has(+ #next.work) { display: none; }
    .dlg { padding: 16px; }
    .fields { grid-template-columns: minmax(0, 1fr); }
    .access { flex-wrap: wrap; }
    button.remove { margin: 0 0 0 -11px; }
    .dlg footer button { flex: 1; }
  }
  @media (max-width: 540px) {
    .top { row-gap: 6px; }
    .toolbar { width: 100%; gap: 4px; }
    #next { margin-right: auto; }
    .brand { margin-block: 4px; }
  }
  @media (max-width: 365px) {
    .wrap { padding-inline: 10px; }
    .btns { gap: 6px; }
    .total strong { font-size: 19px; }
    .total .small { font-size: 12px; }
    button, select { padding-inline: 8px; }
    .meter, .muted, .hint { font-size: 12px; }
  }
  /* A contrast theme paints backgrounds over, and some of them are the charts. */
  @media (forced-colors: active) {
    .bar, .bar i, .sq, .swatch, .pair i { forced-color-adjust: none; }
    [aria-pressed=true] { outline: 2px solid Highlight; outline-offset: -2px; }
  }
</style>
</head>
<body>
<main class="wrap">
<header class="top">
  <div class="row">
    <div class="brand row">
      <svg width="22" height="22" viewBox="0 0 22 22" fill="currentColor" aria-hidden="true">
        <path d="{{mark}}"/>
      </svg>Fair Share<span class="version">v{{version}}</span>
    </div>
    <span id="who" hidden></span>
  </div>
  <div id="bar" class="toolbar" hidden>
    <span id="updated" class="muted"></span>
    <span id="next" role="timer" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><circle id="ring" cx="8" cy="8" r="6" pathLength="100" stroke-dasharray="100 100"/></svg><span><span id="words">Next refresh in </span><span id="left"></span></span></span>
    <button id="refresh" class="slim row" type="button">
      <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M14 6A6 6 0 1 0 13.5 11M14 2v4h-4"/>
      </svg>Refresh
    </button>
    <button id="signout" class="slim" type="button">Sign out</button>
  </div>
</header>
<div id="time" class="time" role="group" aria-label="Time shown" hidden></div>
<form id="signin" class="card signin">
  <h1>View usage</h1>
  <input id="key" type="password" aria-label="API or management key" placeholder="Your API key" autocomplete="current-password" required>
  <label class="check"><input id="admin" type="checkbox"> Admin (management key)</label>
  <button class="primary">Sign in</button>
</form>
<p id="msg" role="status" class="muted"></p>
<div id="out"></div>
<dialog id="editor" aria-labelledby="editor-title"></dialog>
</main>
<div id="hint" role="tooltip" hidden></div>

<script>
"use strict";
const CFG = "/v8/management/config/plugins/configs/fairshare";
let key = "", admin = false, cfg = null, etag = "", busy = false;
// The page reads usage by itself 10 minutes after the last read, or a minute
// after one that failed. Signing in, Refresh and a save read at once, and each
// starts the 10 minutes again. readAt is when the usage on screen was read.
const AUTO = 600000, RETRY = 60000;
let readAt = 0, nextAt = 0, refreshing = false;
// The Management Center's key, while the page uses it. Then the last answer
// stays next to it in localStorage, so coming back to the page within the 10
// minutes reads nothing. The config never goes there, because it holds keys.
const LAST = "fairshare-last", VERSION = "{{version}}";
let fromApp = "";
// A typed key stays in this tab's sessionStorage once it has worked, so a reload doesn't ask
// for it again. known says that the key has worked, here or in the Management Center.
const TYPED = "fairshare-key";
let known = false, refusals = 0;
// The last answer for the whole team. It stays empty for a teammate, and an
// older plugin leaves some of its fields out.
let team = {};
// The last usage answer as it came, for the whole team or for one teammate.
let usage = null;
// Whether the model price list is open, kept across refreshes and visits.
const PRICES_OPEN = "fairshare-prices-open";
let pricesOpen = false;
try { pricesOpen = localStorage.getItem(PRICES_OPEN) === "1"; } catch (e) {}
// What the viewer picked, pinned or zoomed into outlives each refresh. The person, the
// span, the limit and the unit outlive the page too.
const VIEW = "fairshare-view", SPANS = ["4h", "5h", "day", "week", "month"];
const freshUi = () => ({ person: "", limit: "7d", unit: "pct", pick: "", table: false, tableTop: null, scroll: 0, zoom: {}, pin: {}, at: {} });
let ui = freshUi();
// The time the page shows. The page always opens at now, with the span it had.
let win = { span: "day", end: null };
try {
  const v = JSON.parse(localStorage.getItem(VIEW)) || {};
  if (SPANS.includes(v.span)) win.span = v.span;
  if (["5h", "7d"].includes(v.limit)) ui.limit = v.limit;
  if (["pct", "usd"].includes(v.unit)) ui.unit = v.unit;
  if (typeof v.person === "string") ui.person = ui.pick = v.person;
} catch (e) {}
function remember() {
  try { localStorage.setItem(VIEW, JSON.stringify({ person: ui.person, span: win.span, limit: ui.limit, unit: ui.unit })); } catch (e) {}
}
const $ = s => document.querySelector(s);
// A moment among the kids becomes a <time>.
const el = (tag, props = {}, ...kids) => {
  const e = Object.assign(document.createElement(tag), props);
  for (const k of kids) e.append(k.say ? timeOf(k) : k);
  // A button takes the focus itself, and shows the tooltip of the time in it.
  if (tag === "button") for (const t of e.querySelectorAll(".when")) t.removeAttribute("tabindex");
  return e;
};
// One dialog edits a person, edits the team defaults, adds a person or shows a
// person's API key. It sits outside #out, so a refresh that redraws the
// list leaves it open.
const editor = $("#editor");
// opener is the name, fk, of the button that opened the dialog. A save redraws
// the list, so focus goes back to the new copy of that button.
let saving = false, changed = () => false, alertBox = null, opener = "";
// t is a text, or a list of texts and moments.
const msg = (t, cls = "muted") => {
  // The page's message line is behind the open dialog, so errors go inside it.
  if (cls === "err" && alertBox && editor.open) { alertBox.textContent = words(t, serverNow()); return; }
  $("#msg").replaceChildren(...listed(t).filter(Boolean).map(p => p.say ? timeOf(p) : p)); $("#msg").className = cls;
  if (cls === "err") $("#msg").scrollIntoView({ block: "nearest" });
};
// A request that hangs would leave the page at "Refreshing..." for good.
function api(path, opts = {}) {
  const all = { ...opts, cache: "no-store", headers: { Authorization: "Bearer " + key, ...(opts.headers || {}) } };
  if (!all.signal) try { all.signal = AbortSignal.timeout(30000); } catch (e) {}
  return fetch(path, all);
}
const cents = new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const usd = v => "$" + cents.format(v);
const usdLimit = v => Number.isInteger(v) ? "$" + count(v) : usd(v);

// ---------- times ----------
// The same as on Best Before's page. Every clock time and date on the page is written
// here, the way the browser's language writes it.
const MIN = 60000, HOUR = 60 * MIN, DAY = 24 * HOUR;
const listed = v => [].concat(v ?? []);
const ms = t => typeof t === "number" ? t : Date.parse(t);
// "05:29 AM" stays on one line.
const form = o => { const f = new Intl.DateTimeFormat(undefined, o); return t => f.format(ms(t)).replace(/(\d)\s(?=\p{L})/gu, "$1\u00a0"); };
const HM = { hour: "2-digit", minute: "2-digit" }, MD = { month: "short", day: "numeric" };
const hhmm = form(HM), withSeconds = form({ ...HM, second: "2-digit" }), dayTime = form({ weekday: "short", ...HM });
const dayName = form({ weekday: "short" }), shortDay = form(MD);
const dates = [form({ weekday: "short", ...MD }), form({ weekday: "short", ...MD, year: "numeric" })];
const zone = new Intl.DateTimeFormat(undefined, { timeZoneName: "shortOffset" });
function zoneName(t) {
  const part = zone.formatToParts(new Date(t)).find(p => p.type === "timeZoneName");
  return part ? part.value : "local time";
}
// The plugin's clock, so a wrong clock on the viewer's computer doesn't matter:
// asOf, the time in the last answer, plus what has passed since it came.
let drift = 0, asOf = 0;
const serverNow = () => Date.now() + drift;
const sameDay = (a, b) => new Date(a).toDateString() === new Date(b).toDateString();
const fullDay = t => dates[new Date(t).getFullYear() === new Date(serverNow()).getFullYear() ? 0 : 1](t);
// A moment without doubt: weekday, date and time, and the year when it isn't this one.
const longWhen = t => fullDay(ms(t)) + ", " + hhmm(t);
// The same with the time zone. A moment less than two minutes off has seconds.
function exact(t, now = serverNow()) {
  t = ms(t);
  return (Math.abs(t - now) < 2 * MIN ? fullDay(t) + ", " + withSeconds(t) : longWhen(t)) + " " + zoneName(t);
}
// As short as it can be without doubt: the time alone for today, with the weekday for
// the days around it, and the date for anything six days off or more.
const brief = (t, now) => sameDay(t, now) ? hhmm(t) : Math.abs(t - now) < 6 * DAY ? dayTime(t) : longWhen(t);
function duration(span) {
  const m = Math.max(0, Math.round(span / MIN));
  if (m >= 1440) return Math.floor(m / 1440) + "d " + Math.floor(m % 1440 / 60) + "h";
  if (m >= 60) return Math.floor(m / 60) + "h " + m % 60 + "m";
  return m ? m + "m" : "under 1m";
}
function ago(t, now) {
  const span = Math.max(0, now - ms(t));
  return (span < MIN ? Math.floor(span / 1000) + "s" : duration(span)) + " ago";
}
// How far off a moment is: "in 1d 15h" or "3m ago".
const away = (t, now) => t > now ? "in " + duration(t - now) : ago(t, now);

// A moment in a text. say(at, now) writes it, and goes on counting between reads.
// what says what happens then, for the tooltip. est marks an estimate, and quiet keeps
// the time out of the Tab order.
const moment = (t, say, what, more) => ({ at: ms(t), say, what, ...more });
const words = (text, now) => listed(text).map(p => p.say ? p.say(p.at, now) : p).join("");
const inFull = (m, now) => (m.est ? "About " : "") + exact(m.at, now);
// A <time> shows its moment in full on hover, focus or tap, with what happens then.
function timeOf(m) {
  const e = el("time", { className: "when" });
  e.textContent = e._said = m.say(m.at, serverNow());
  e.setAttribute("datetime", new Date(m.at).toISOString());
  if (!m.quiet) e.setAttribute("tabindex", 0);
  e._moment = m;
  return hint(e, now => [inFull(m, now), m.what + ", " + away(m.at, now)]);
}
// The name of a stretch of time, up to the last answer. Its tooltip has both ends.
function period(text, span, what, from = asOf - span, to = asOf) {
  const e = el("span", { className: "when" }, text);
  e.setAttribute("tabindex", 0);
  return hint(e, () => [bothEnds(from, to), what]);
}
// Both ends with their zone, or each with its own when the clocks change in between.
function bothEnds(from, to) {
  const a = zoneName(from), b = zoneName(to);
  return longWhen(from) + (a === b ? "" : " " + a) + " to " + longWhen(to) + (a === b ? ", " : " ") + b;
}
const SPAN = { "5h": 5 * HOUR, "7d": 7 * DAY };
const counted = (text, limit) => period(text, SPAN[limit], "What the " + LIMIT_NAME[limit] + " counts");
// Rewrites each time whose text has changed, and the open tooltip.
function tickTimes(root) {
  const now = serverNow();
  for (const e of root.querySelectorAll("time")) {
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
  const box = $("#hint"), lines = hinted._hint(serverNow()).filter(Boolean);
  if (box._said !== lines.join("|")) box.replaceChildren(...lines.map((s, i) => el(i || lines.length < 2 ? "span" : "b", {}, s)));
  box._said = lines.join("|");
  box.hidden = false;
  // Above its text, or below it when there is no room, and always inside the window. One that
  // belongs to the time control stays off all of it, so it never covers the arrows. On a small
  // window it is under the name, which is the control's last line there.
  const bar = hinted.closest("#time"), r = hinted.getBoundingClientRect(), off = bar ? bar.getBoundingClientRect() : r;
  const w = box.offsetWidth, vw = document.documentElement.clientWidth || window.innerWidth, above = bar && vw <= 740 ? 0 : off.top - box.offsetHeight - 7;
  box.style.left = Math.max(8, Math.min(vw - w - 8, (r.left + r.right - w) / 2)) + "px";
  box.style.top = (above >= 4 ? above : off.bottom + 7) + "px";
}
function openHint(e, by) {
  clearTimeout(hintTimer);
  if (e === hinted) return;
  closeHint();
  hinted = e;
  hintBy = by;
  showHint();
  if (by === "key") (described = document.activeElement).setAttribute("aria-describedby", "hint");
}
function closeHint() {
  clearTimeout(hintTimer);
  if (described) described.removeAttribute("aria-describedby");
  hinted = described = null;
  $("#hint").hidden = true;
}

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

$("#signin").addEventListener("submit", e => {
  e.preventDefault();
  if (busy) return;
  key = $("#key").value.trim(); admin = $("#admin").checked; $("#key").value = "";
  known = false; refusals = 0;
  load();
});
$("#refresh").addEventListener("click", () => { if (!busy) return load(); });
function signOut() {
  opener = "";
  if (editor.open) editor.close();
  closeHint();
  round++; busy = refreshing = false; // a read under way doesn't keep the next key waiting
  key = fromApp = ""; admin = known = lost = false; cfg = null; team = {}; readAt = 0;
  try { sessionStorage.removeItem(TYPED); } catch (e) {}
  ui = { ...freshUi(), limit: ui.limit, unit: ui.unit };
  win = { span: win.span, end: null };
  remember();
  forget();
  forgetTimes();
  $("#out").replaceChildren(); $("#time").hidden = $("#bar").hidden = $("#next").hidden = $("#who").hidden = true; $("#signin").hidden = false;
  msg("");
}
$("#signout").addEventListener("click", signOut);

// The management key may already be in this origin's localStorage under
// cli-proxy-auth, so the owner does not have to paste it. One try per load.
// - The EasyCLIProxyAPI app writes it as plain JSON before the page runs.
// - The web Management Center, which shows this page in an iframe, writes it
//   when "Remember password" is on, XORed with a key made from the host
//   (enc::v2::) or the host and user agent (enc::v1::), then base64.
//   With it off, the panel keeps the key in memory and the iframe gets nothing.
let panelSeen = false;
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
    const a = JSON.parse(raw);
    panelSeen = !!(a && a.state);
    const k = a && a.state && a.state.managementKey;
    return typeof k === "string" ? k.trim() : "";
  } catch (e) { return ""; }
}

// A refresh redraws the page, so one that is due waits while the dialog is open
// or someone uses a chart or an explanation. They are done
// when they point somewhere else, or after a minute without moving or typing
// there: a mouse left on a chart must not stop the refresh for hours.
let usedAt = 0;
for (const type of ["pointermove", "pointerdown", "pointerleave", "keydown", "focusin"]) {
  $("#out").addEventListener(type, e => {
    // A finger that lifts leaves too, and that's when people read the chart.
    if (type === "pointerleave" && e.pointerType !== "mouse") return;
    usedAt = e.target.closest(".tc, .burn, .about") ? Date.now() : 0;
  });
}
const inUse = () => editor.open || Date.now() - usedAt < RETRY;

// Runs every second, and when the tab is shown again.
function tick() {
  if (!document.hidden) tickTimes($("#msg"));
  if (!key) return;
  if (nextAt - Date.now() > AUTO) nextAt = usedAt = 0; // the computer's clock was set back
  const left = nextAt - Date.now();
  if (left <= 0 && !busy && !document.hidden && !inUse()) return void load();
  $("#next").hidden = !readAt;
  fillIn("#updated", ...(readAt ? ["Updated ", whenRead()] : []));
  $("#words").textContent = refreshing || left <= 0 ? "" : "Next refresh in ";
  fillIn("#left", refreshing ? "Refreshing..." : left <= 0 ? moment(nextAt + drift, () => "Refresh due", "The page was to read usage")
    : moment(nextAt + drift, countdown, "The page reads usage again"));
  $("#next").className = refreshing || left <= 0 ? "work" : "";
  $("#ring").setAttribute("stroke-dasharray", Math.max(0, left / AUTO * 100).toFixed(1) + " 100");
  if (document.hidden) return;
  tickTimes($("#out"));
  nameTime(); // midnight turns "Yesterday" into a date
}
function countdown(t, now) {
  const s = Math.max(0, Math.ceil((t - now) / 1000));
  return Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
}
// Writes a place in the header. It's left alone while it's about the same moment,
// so a tooltip on it stays.
function fillIn(sel, ...kids) {
  const e = $(sel), id = kids.map(k => k.say ? k.what + k.at : k).join("");
  if (e._id !== id) e.replaceChildren(...kids.map(k => k.say ? timeOf(k) : k));
  e._id = id;
  tickTimes(e);
}

// On a phone the ring is all that shows of the next refresh, so it has the same tooltip.
hint($("#next"), now => { const t = $("#left").querySelector("time"); return t ? t._hint(now) : ["Reading usage now"]; });

// ---------- the time shown ----------
// win is {span, end}. end is where the time shown stops, or null while it ends now: a local
// midnight for a day, a week or a month, and one of the clock's ten minutes for 4 or 5
// hours. So a window in the past covers whole local days, its name is a date and stepping
// back skips nothing. The other two plugins have the same control.
const DAYS = { day: 1, week: 7, month: 30 }, HOURS = { "4h": 4, "5h": 5 };
const LIVE = { "4h": "Last 4 hours", "5h": "Last 5 hours", day: "Last 24 hours", week: "Last 7 days", month: "Last 30 days" };
const spanName = span => HOURS[span] ? HOURS[span] + " hours" : span;
// The ends of the time up to now. A week or a month runs up to tonight, so today has its
// own bar, a day up to the end of this hour, and hours up to the end of these ten minutes.
function liveEnds(span, now) {
  if (DAYS[span] > 1) return [midnight(now, 1 - DAYS[span]), midnight(now, 1)];
  const end = span === "day" ? hourStart(now) + HOUR : hourStart(now) + Math.ceil((now - hourStart(now)) / (10 * MIN)) * 10 * MIN;
  return [end - (HOURS[span] || 24) * HOUR, end];
}
// [from, to) in ms.
function bounds(w, now) {
  if (w.end === null) return liveEnds(w.span, now);
  return [HOURS[w.span] ? w.end - HOURS[w.span] * HOUR : midnight(w.end, -DAYS[w.span]), w.end];
}
// by is -1 or 1. One step is the whole window, or with oneDay a day.
function stepped(w, by, now, oneDay) {
  if (!HOURS[w.span]) {
    const tonight = midnight(now, 1), end = midnight(w.end ?? tonight, by * (oneDay ? 1 : DAYS[w.span]));
    return { span: w.span, end: end >= tonight ? null : end };
  }
  const last = liveEnds(w.span, now)[1], d = new Date(w.end ?? last);
  // A day before is the same time by the clock.
  if (oneDay) d.setDate(d.getDate() + by); else d.setTime(d.getTime() + by * HOURS[w.span] * HOUR);
  return { span: w.span, end: d >= last ? null : d.getTime() };
}
// The window that ends with the day t is in.
function endingOn(span, t, now) {
  const end = midnight(t, 1);
  return { span, end: end >= midnight(now, 1) ? null : end };
}
// Another span keeps the last day on screen.
const respan = (w, span, now) => w.end === null || (HOURS[w.span] && HOURS[span]) ? { span, end: w.end } : endingOn(span, w.end - 1, now);
// Nothing was recorded before since, so a window that already reaches it is the last one.
const canGoBack = (w, now, since) => bounds(w, now)[0] > since;
function dateName(t, now, weekday) {
  const d = new Date(t), o = { ...MD };
  if (weekday) o.weekday = "short";
  if (d.getFullYear() !== new Date(now).getFullYear()) o.year = "numeric";
  return d.toLocaleDateString(undefined, o);
}
// dated names yesterday by its date, for a text that stays past midnight.
function windowName(w, now, dated) {
  if (w.end === null) return LIVE[w.span];
  const [from, to] = bounds(w, now), last = midnight(to, -1);
  if (HOURS[w.span]) return dateName(from, now) + ", " + hhmm(from) + " to " + (sameDay(from, to - 1) ? "" : dateName(to, now) + ", ") + hhmm(to);
  if (w.span === "day") return from === midnight(now, -1) && !dated ? "Yesterday" : dateName(from, now, true);
  return dateName(from, now) + " to " + dateName(last, now);
}
// What an input of type date holds.
const dateValue = t => { const d = new Date(t), two = n => String(n).padStart(2, "0"); return d.getFullYear() + "-" + two(d.getMonth() + 1) + "-" + two(d.getDate()); };

const icon = d => svg("svg", { viewBox: "0 0 16 16", fill: "none", stroke: "currentColor", "stroke-width": 1.7, "stroke-linecap": "round", "stroke-linejoin": "round", "aria-hidden": "true" }, svg("path", { d }));
const picker = el("select", { ariaLabel: "Show usage for", hidden: true });
const spans = new Map(Object.entries({ "4h": "4h", "5h": "5h", day: "Day", week: "Week", month: "Month" }).map(([span, text]) => [span, el("button", { type: "button", fk: "span:" + span, textContent: text })]));
for (const [span, h] of Object.entries(HOURS)) spans.get(span).setAttribute("aria-label", h + " hours");
const back = el("button", { type: "button", fk: "back" }, icon("M10 3.5 5.5 8l4.5 4.5")), forth = el("button", { type: "button", fk: "forth" }, icon("M6 3.5 10.5 8 6 12.5"));
const nameText = el("span"), nameButton = el("button", { type: "button", id: "name" }, el("i", { className: "turn" }, icon("M2.5 4.5h11v9h-11zM2.5 7.3h11M5.3 2.5v2M10.7 2.5v2"), el("i")), nameText);
const toNow = el("button", { type: "button", fk: "tonow", ariaLabel: "Back to now", hidden: true }, el("span", { className: "long" }, "Back to now"), el("span", { className: "short" }, "Now")), dateInput = el("input", { type: "date", tabIndex: -1 });
dateInput.setAttribute("aria-hidden", "true");
nameText.setAttribute("aria-live", "polite");
$("#time").append(picker, el("div", { className: "period" }, back, ...spans.values(), forth), el("div", { className: "shown" }, el("span", {}, nameButton, dateInput), toNow));

// When the first request was, in ms, or 0 while there is none. For a teammate it's their own.
const began = () => usage?.since_ms || 0;
const canGo = by => by > 0 ? win.end !== null : began() > 0 && canGoBack(win, serverNow(), began());
function step(by, oneDay) {
  if (usage && canGo(by)) moveTo(stepped(win, by, serverNow(), oneDay));
}
function arrow(b, by, word, none) {
  b.addEventListener("click", e => step(by, e.shiftKey));
  hint(b, () => canGo(by) ? [word + " " + spanName(win.span), win.span !== "day" && "Hold Shift for one day."] : [none()]);
}
arrow(back, -1, "Previous", () => began() ? "No data before " + shortDay(began()) : "Nothing is recorded to go back to");
arrow(forth, 1, "Next", () => "The time shown ends now");
for (const [span, b] of spans) b.addEventListener("click", () => moveTo(respan(win, span, serverNow())));
toNow.addEventListener("click", () => { moveTo({ span: win.span, end: null }); nameButton.focus({ preventScroll: true }); });
hint(nameButton, now => { const [from, to] = bounds(win, asOf); return [bothEnds(from, Math.min(to, asOf)), "Click to pick a date."]; });
// The browser's own calendar. The day picked becomes the last one shown.
nameButton.addEventListener("click", () => {
  const now = serverNow();
  dateInput.min = dateValue(began() || now);
  dateInput.max = dateValue(now);
  dateInput.value = dateValue(win.end === null ? now : win.end - 1);
  if (!finger) closeHint();
  try { dateInput.showPicker(); } catch (e) { dateInput.focus(); }
});
dateInput.addEventListener("change", () => {
  const [y, m, d] = dateInput.value.split("-").map(Number);
  closeHint();
  if (usage && y && m && d) moveTo(endingOn(win.span, new Date(y, m - 1, d).getTime(), serverNow()));
});
picker.onchange = () => { ui.person = ui.pick = picker.value; remember(); draw(); };
// The people in the picker, for an admin.
function listPeople() {
  const names = admin ? usage.users.map(u => u.name) : [];
  if (!names.includes(ui.person)) ui.person = "";
  if (picker._names !== names.join("\n")) picker.replaceChildren(el("option", { value: "" }, "Whole team"), ...names.map(n => el("option", { value: n }, n)));
  picker._names = names.join("\n");
  picker.value = ui.person;
  picker.hidden = !admin;
}
// Shift with an arrow key does what the arrows do, except while someone types.
document.addEventListener("keydown", e => {
  const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
  if (!by || !e.shiftKey || e.altKey || e.ctrlKey || e.metaKey || !usage || editor.open || e.target?.closest?.("input, select, textarea, dialog")) return;
  e.preventDefault();
  step(by);
});
// The control stays where it is through every redraw, and only what changed is written.
function nameTime() {
  $("#time").hidden = !usage;
  if (!usage) return;
  for (const [span, b] of spans) b.setAttribute("aria-pressed", String(span === win.span));
  for (const [b, by, word] of [[back, -1, "Previous "], [forth, 1, "Next "]]) {
    b.setAttribute("aria-label", word + spanName(win.span));
    b.setAttribute("aria-disabled", String(!canGo(by)));
  }
  const name = windowName(win, serverNow());
  if (nameText.textContent !== name) nameText.textContent = name;
  toNow.hidden = win.end === null;
}

// ---------- reading a stretch of time ----------
// What to ask the history route for, in seconds. At now it has what the usage answer
// doesn't: local days, what each model cost, and requests by keys that aren't on the list.
function needs() {
  const [from, to] = bounds(win, asOf);
  return { from: from / 1000, to: to / 1000 };
}
// Its answers for this visit: those about the past by their ends, and the last one up to
// now for each span, with the usage answer it belongs to.
const KEPT = 24, answers = new Map(), recent = new Map(), keyOf = q => q.from + "-" + q.to;
const have = () => win.end === null ? recent.get(win.span)?.asOf === asOf : answers.has(keyOf(needs()));
const answered = () => win.end === null ? recent.get(win.span)?.h : answers.get(keyOf(needs()));
let turning = 0, asking = null, missed = null, older = false, drawnOf = 0;
function forgetTimes() {
  clearTimeout(turning);
  if (asking) asking.abort();
  asking = missed = usage = null;
  turning = drawnOf = 0;
  answers.clear(); recent.clear();
  dim(false);
}
// Reads what is missing, unless that is on its way already.
function fetchMissing() {
  if (!turning && !have() && (!asking || asking.now)) return readTime(needs());
}
function moveTo(w) {
  win = w;
  remember();
  Object.assign(ui, { zoom: {}, pin: {}, at: {}, tableTop: null });
  nameTime();
  turn(150);
  if (hinted) showHint();
}
// Draws the time picked once its numbers are there. Until then the old page stays, dimmed.
// Quick clicks make one request, and a new one ends the one before.
function turn(wait) {
  clearTimeout(turning);
  if (asking) asking.abort();
  asking = missed = null;
  turning = 0;
  dim(!have());
  if (have()) draw(); else turning = setTimeout(() => { turning = 0; readTime(needs()); }, wait);
}
function dim(on) {
  $("#out").classList.toggle("waiting", on);
  $("#time").classList.toggle("busy", on);
  $("#out").setAttribute("aria-busy", String(on));
}
async function readTime(q) {
  if (asking) asking.abort();
  const mine = asking = new AbortController(), requestKey = key, late = setTimeout(() => mine.abort(), 30000), span = win.end === null && win.span, of = asOf;
  mine.now = !!span;
  let why = null;
  try {
    const ends = "from=" + q.from + "&to=" + q.to;
    const r = await (admin ? api("/v0/management/fairshare/history?" + ends, { signal: mine.signal }) : api("/v1/models", { signal: mine.signal, headers: { "X-Fairshare-Usage": ends } }));
    if (mine !== asking) return;
    if (await refused(r, requestKey, (...said) => { why = said; })) { if (!why || mine !== asking) return; }
    else {
      const h = await r.json().catch(() => ({}));
      // A plugin from before 0.20.0 has no such route, and tells a teammate about now.
      older = usage?.since_ms === undefined && (admin ? r.status === 404 : r.ok && h.from === undefined && h.as_of_ms > 0);
      if (older) why = ["This needs Fair Share 0.20.0 or newer."];
      else if (!admin && r.ok && r.headers.get("X-Fairshare-Usage") !== "1") why = ["Fair Share did not answer."]; // the core did
      else if (h.error) why = [sentence(String(h.error))];
      else if (!r.ok) why = ["The proxy answered HTTP " + r.status + "."];
      // Numbers of another time never show under this one.
      else if (h.from !== q.from || h.to !== q.to || !Array.isArray(h.people)) why = ["The plugin answered for another time."];
      else if (requestKey === key && mine === asking) {
        refusals = 0;
        if (span) recent.set(span, { asOf: of, h }); else answers.set(keyOf(q), h);
        if (answers.size > KEPT) answers.delete(answers.keys().next().value);
      }
    }
  } catch (e) { why = [mine.signal.aborted ? "Fair Share didn't answer within 30 seconds." : "Check the connection and try again."]; }
  finally { clearTimeout(late); }
  if (mine !== asking) return; // the page shows another time by now
  asking = null;
  missed = why;
  dim(false);
  draw();
}
// A redraw would end a drag across a chart, so it waits for that.
let dragging = false, waits = false;
function dropped() {
  dragging = false;
  if (waits && usage) draw();
  waits = false;
}
// Says what is missing, and tries again.
function couldnt(what) {
  const b = el("button", { type: "button", className: "slim", fk: "again", textContent: "Try again", onclick: () => { b.textContent = "Trying..."; turn(0); } });
  return el("div", { className: "missing" }, el("span", {}, el("b", {}, "Couldn't load " + what + "."), " ", ...missed), b);
}
// The page at the time picked. The parts of it that are about now show only at now.
function draw() {
  if (dragging) { waits = true; return; }
  // After a failed read the last answer is too old to pass for now.
  const h = missed && !have() ? undefined : answered();
  if (win.end !== null && !h && !missed) return; // still loading
  drawnOf = asOf;
  render(admin ? usage.users : [usage], h, usage.prices);
}
// Where to scroll after a redraw. The part that the viewer looks at stays where it is,
// although what is above it can get longer or shorter. While the top shows, nothing moves.
let kept = null;
const placeOf = name => [...$("#out").querySelectorAll("[data-part]")].find(e => e.getAttribute("data-part") === name);
function holdPlace() {
  const edge = $("#time").getBoundingClientRect().bottom;
  if (!(window.scrollY > 0) || $("#out").getBoundingClientRect().top >= edge) return () => {};
  const looked = [...$("#out").querySelectorAll("[data-part]")].filter(e => e.getBoundingClientRect().bottom > edge + 120).map(e => [e.getAttribute("data-part"), e.getBoundingClientRect().top]);
  return () => {
    const part = looked.find(([name]) => placeOf(name)), by = part ? placeOf(part[0]).getBoundingClientRect().top - part[1] : 0;
    if (Math.abs(by) < 1) return;
    window.scrollBy(0, by);
    kept = window.scrollY;
  };
}
const part = (name, e) => { e.setAttribute("data-part", name); return e; };

// Escape closes the dialog without saving, except while a save is running.
editor.addEventListener("cancel", e => { if (saving) e.preventDefault(); });
// A click on the backdrop closes the dialog only if nothing in it was changed.
editor.addEventListener("click", e => { if (e.target === editor && !saving && !changed()) editor.close(); });
editor.addEventListener("close", () => {
  editor.replaceChildren(); alertBox = null; changed = () => false; saving = false;
  const back = named($("#out"), opener);
  opener = "";
  if (back) back.focus();
});

function signedIn(label) {
  $("#signin").hidden = true; $("#bar").hidden = false;
  $("#who").textContent = label; $("#who").hidden = false;
}

// Takes an answer in, from a read or a copy. at is when it was read.
function take(data, at) {
  readAt = at; nextAt = at + AUTO;
  asOf = (admin ? data.users[0]?.as_of_ms : data.as_of_ms) || at;
  drift = asOf - at;
  const users = admin ? data.users : [data];
  if (admin) team = data;
  const was = usage && shownBy();
  usage = data;
  everyone = [...users.map((u, i) => [u.order ?? i, u.name]).sort(([a], [b]) => a - b).map(([, name]) => name), ...(data.former || [])];
  signedIn(admin ? "Admin" : data.name || "Teammate");
  listPeople();
  nameTime();
  // A past page stays as it is, unless its person is gone or a limit has changed.
  if (win.end !== null && was && was !== shownBy()) draw();
}
// What a past page takes from the usage answer: whose it is, and the limits of today.
const listedNow = () => admin ? usage.users : [usage];
const shownBy = () => JSON.stringify([ui.person, ...listedNow().map(u => [u.name, u.limit_5h, u.limit_7d])]);
// Draws a new answer once, together with the history that belongs to it, unless that takes
// long. A second redraw would take the focus that a closed dialog has just given back. A past
// page stays as it is, because this answer is about now.
async function showBoth() {
  const w = win, read = fetchMissing();
  if (w.end !== null) return;
  if (read) await Promise.race([read, new Promise(go => setTimeout(go, 2000))]);
  if (win === w && usage && drawnOf !== asOf) draw();
}
function forget() { try { localStorage.removeItem(LAST); } catch (e) {} }
// Draws the last answer if this version of the page kept one.
function showLast() {
  try {
    const c = JSON.parse(localStorage.getItem(LAST));
    if (c.version !== VERSION || !(c.at <= Date.now())) return false;
    take(c.data, c.at);
    draw();
    fetchMissing();
    return true;
  } catch (e) { readAt = 0; return false; }
}

// While the plugin is being replaced, the core knows no Fair Share key for a moment. So a
// teammate whose key has worked is signed out by the second refusal, a minute later. Refusals
// close together count as one. refusals is when the first one came.
const secondChance = () => known && Date.now() - (refusals ||= Date.now()) < RETRY / 2;
// "29m58s", as Go writes it, in ms.
const goDuration = s => [...s.matchAll(/([\d.]+)([hms])/g)].reduce((a, [, n, u]) => a + n * { h: HOUR, m: MIN, s: 1000 }[u], 0);
// The proxy's own words as a sentence, without the plugin's name in front.
const sentence = s => { const t = s.replace(/^fairshare: /, ""); return t[0].toUpperCase() + t.slice(1).replace(/\.?$/, "."); };

// Whether the proxy refused the key an answer was asked for with. It says why, or signs out.
async function refused(r, requestKey, failed) {
  if (r.status !== 401 && r.status !== 403) return false;
  let why = "";
  try { why = String((await r.json()).error || ""); } catch (e) {}
  if (requestKey !== key) return true;
  const manager = admin, wait = /try again in ([\dhms.]+)/i.exec(why);
  if (manager && wait) failed(until(serverNow() + goDuration(wait[1]), "The management API is locked", "The management API was locked", "The management API takes keys again"), ", after 5 wrong keys.");
  else if (!manager && r.status === 401 && secondChance()) failed("The proxy did not accept your key.");
  else {
    signOut();
    msg(r.status === 403 && why ? sentence(why) : manager ? "That management key was not accepted. After 5 wrong tries the management API locks for 30 minutes."
      : "That key was not accepted. For the management key, tick Admin.", "err");
  }
  return true;
}

// Counts the reads. Signing out ends the one under way.
let round = 0;
// Reads usage and then, for an admin, the config. With a copy from the last 10
// minutes on screen, only the config is missing.
async function load(all = true) {
  const requestKey = key, mine = ++round, gone = () => mine !== round;
  let what = "load usage";
  const failed = (...why) => {
    if (gone()) return;
    if (known) { nextAt = Date.now() + RETRY; $("#bar").hidden = false; }
    else { signOut(); $("#key").value = requestKey; } // the key may be right, so it stays in the box
    if (readAt && refreshing) loseTouch();
    msg(["Could not " + what + ". ", ...why, ...(readAt && refreshing ? [" These numbers are from ", whenRead(), "."] : [])], "err");
  };
  busy = true; refreshing = all;
  tick();
  try {
    if (!readAt) msg("Loading...");
    if (all) {
      // The plugin answers a teammate's model-list request with their own
      // usage. The core checks the key first, as for any API request.
      const r = await (admin ? api("/v0/management/fairshare/usage") : api("/v1/models", { headers: { "X-Fairshare-Usage": "1" } }));
      if (gone() || await refused(r, requestKey, failed)) return;
      if (!r.ok) return failed("The proxy answered HTTP " + r.status + ".");
      if (!admin && r.headers.get("X-Fairshare-Usage") !== "1") {
        if (secondChance()) return failed("Fair Share did not answer.");
        signOut();
        return msg("The proxy accepts that key, but it is not a Fair Share key. Use the key an admin gave you.", "err");
      }
      const data = await r.json(), at = Date.now();
      if (gone()) return;
      lost = false;
      known = true; refusals = 0;
      if (!fromApp) try { sessionStorage.setItem(TYPED, JSON.stringify({ key, admin })); } catch (e) {}
      take(data, at);
      await showBoth();
      if (gone()) return;
      refreshing = false;
      tick();
      if (fromApp) try { localStorage.setItem(LAST, JSON.stringify({ version: VERSION, at, data })); } catch (e) { forget(); }
    }
    if (admin) {
      what = "read the plugin config";
      const c = await api(CFG);
      if (gone() || await refused(c, requestKey, failed)) return;
      if (!c.ok) return failed("The proxy answered HTTP " + c.status + ".");
      const config = await c.json();
      if (gone()) return;
      // Cloudflare and some other proxies turn the ETag into a weak one (W/"...")
      // when they compress the response. The core compares If-Match strongly.
      etag = (c.headers.get("ETag") || "").replace(/^W\//, "");
      cfg = config;
      if (!Array.isArray(cfg.users)) cfg.users = [];
    }
    msg("");
    return true;
  } catch (e) {
    failed("Check the connection and try again.");
  } finally { if (!gone()) { busy = refreshing = false; tick(); } }
}

const pct = (spend, limit) => limit > 0 ? spend / limit * 100 : 0;
const level = p => p >= 100 ? "full" : p >= 80 ? "warn" : "";

function progress(spend, limit) {
  const p = pct(spend, limit);
  const fill = el("i", { className: level(p) });
  fill.style.width = Math.min(100, p) + "%";
  return el("div", { className: "bar" + (limit ? "" : " none") }, fill);
}

const count = v => (v || 0).toLocaleString();
const cap = v => v ? " of " + usdLimit(v) : " · no limit";
const running = u => count(u.running) + (u.max_concurrent ? " of " + u.max_concurrent : "");
function userStatus(u) {
  const s = stateOf(u);
  return el("span", { className: "status " + s.cls }, s.text);
}
function fableStatus(u) {
  const f = fableState(u);
  return f ? [el("span", { className: "status " + f.cls }, f.text)] : [];
}

// An eye button that keeps an explanation off the page until the viewer hovers,
// focuses or taps it, as on Best Before's page.
let aboutId = 0;
function about(topic, text) {
  const pop = el("span", { className: "pop", id: "about" + ++aboutId }, text);
  pop.setAttribute("role", "tooltip");
  const eye = svg("svg", { width: 16, height: 16, viewBox: "0 0 16 16", fill: "none", stroke: "currentColor", "stroke-width": 1.7,
    "stroke-linecap": "round", "stroke-linejoin": "round", "aria-hidden": "true" });
  eye.append(svg("path", { d: "M1.3 8s2.5-4.6 6.7-4.6S14.7 8 14.7 8s-2.5 4.6-6.7 4.6S1.3 8 1.3 8z" }), svg("circle", { cx: 8, cy: 8, r: 2.1 }));
  const b = el("button", { type: "button", className: "eye", fk: "about:" + topic, ariaLabel: "About " + topic }, eye);
  b.setAttribute("aria-describedby", pop.id);
  const box = el("span", { className: "about" }, b, pop);
  // The explanation moves left when it would run past the right edge. It has a
  // size only while it is displayed, so it is displayed to be measured.
  const place = () => {
    pop.style.cssText = "display:block";
    const r = pop.getBoundingClientRect(), edge = document.documentElement.clientWidth - 8;
    pop.style.cssText = r.right > edge ? "left:" + (-6 - Math.min(r.right - edge, r.left - 8)) + "px" : "";
  };
  const open = on => { box.className = on ? "about open" : "about"; };
  box.onpointerenter = b.onfocus = place;
  b.onblur = () => open(false);
  b.onclick = () => { open(box.className === "about"); place(); };
  return box;
}
const API_PRICES = "What this use would cost at the providers' pay-per-token prices. The team pays for subscriptions instead.";
// When someone reaches a limit at their pace. Once that has passed without a new read, nobody knows.
const projected = (at, limit, say) => moment(at, (t, now) => t > now ? say(t, now) : limit + " limit expected at " + brief(t, now),
  "Reaches the " + LIMIT_NAME[limit] + " at this pace", { est: true });
// What the limits count isn't the last 7 days of the time control, which are days by the calendar.
const TOWARD = { "5h": "Toward the 5-hour limit", "7d": "Toward the 7-day limit" };
const LIMIT_NAME = { "5h": "5-hour limit", "7d": "7-day limit" };
const aboutPace = () => about("the current pace", "The rate uses the last 60 minutes of use at API prices. It drops to zero after 15 minutes without a request that costs anything.");

function pace(u) {
  const rate = u.dollars_per_hour || 0;
  let forecast;
  if (u.disabled || u.blocked_until) forecast = "No projection";
  else if (!u.limit_5h) forecast = "No 5h limit";
  else if (!rate) forecast = "Idle";
  else if (u.projected_5h_ms) forecast = projected(u.projected_5h_ms, "5h", (t, now) => "5h limit around " + brief(t, now));
  else forecast = "Stays under 5h limit";
  return el("div", { className: "pace" }, el("strong", {}, dollars(rate) + "/hr", aboutPace()), el("span", { className: forecast.say ? "warn" : "" }, forecast));
}

const sumOf = parts => parts.reduce((a, p) => a + p.cost, 0);
const shareOf = (part, all) => part / all < .01 ? "<1%" : Math.round(part / all * 100) + "%";
// One bar cut into parts, [{ name, cost, color }]. The words under it name the
// parts, so screen readers skip the bar.
function splitBar(parts) {
  const all = sumOf(parts), bar = el("div", { className: "split" });
  bar.setAttribute("aria-hidden", "true");
  for (const p of parts) {
    if (!(p.cost > 0)) continue;
    const i = swatch(p);
    i.style.flexGrow = p.cost / all * 100;
    bar.append(hint(i, () => [p.name, dollars(p.cost) + ", " + shareOf(p.cost, all)]));
  }
  return bar;
}

// What the last 7 days cost next to what caching took off. Empty without a number.
function cachingSaved(used, saved) {
  if (!Number.isFinite(saved) || saved < 0 || used + saved <= 0) return [];
  const parts = [{ name: "Used", cost: used, color: "var(--ink)" }, { name: "Saved", cost: saved, color: "var(--ok)" }];
  return [el("div", { className: "saved" }, "Caching saved ", el("b", {}, dollars(saved)), splitBar(parts),
    el("div", { className: "parts" }, ...parts.map(p => el("span", {}, swatch(p), p.name))))];
}

// One bar with a label for each part, largest first.
function shareBar(title, parts) {
  const all = sumOf(parts);
  return all > 0 ? el("div", {}, el("h3", {}, ...title), splitBar(parts),
    el("div", { className: "parts" }, ...parts.map(p => el("span", {}, swatch(p), p.name + " ", el("b", {}, dollars(p.cost)), " " + shareOf(p.cost, all))))) : null;
}
// Models have one color, lighter for each smaller one. The smallest become Others.
function modelParts(models) {
  const all = models.filter(m => m.cost > 0).sort((a, b) => b.cost - a.cost), rest = all.length > 6 ? all.splice(5) : [];
  return [...all.map((m, i) => ({ name: m.model, cost: m.cost, color: "var(--ink)", dim: 1 - i * .15 })),
    ...(rest.length ? [{ name: "Others", cost: sumOf(rest), color: "var(--muted)", dim: .4 }] : [])];
}

// Who and what the time shown was used by. One person's view has only the models.
function shares(use, personal) {
  const title = words => [timeShown(use), words], bars = personal ? [] : [shareBar(title(" by person"), partsOf(use.people))];
  if (use.models) bars.push(shareBar(title(" by model"), modelParts(use.models)));
  else if (missed && !older) bars.push(couldnt("the models"));
  const shown = bars.filter(b => b);
  return shown.length ? [part("shares", el("div", { className: "shares" }, ...shown))] : [];
}

// What the subscriptions cost next to what the team used at API prices. The
// multiple waits for 30 days of history.
function subscriptions() {
  const paid = team.subscriptions_per_month, used = team.cost_30d, from = team.cost_30d_from_ms;
  if (![paid, used, from].every(v => Number.isFinite(v)) || from <= 0) return [];
  // cost_30d_from_ms is the first request inside the 30 days, so it can't show
  // that they are complete. They are 30 days after every key was first recorded.
  const since = team.accounts?.complete_since_ms, ready = (since > 0 ? since : from) + 30 * DAY;
  const full = asOf >= ready;
  const usedText = [...(full ? ["Used in ", period("the last 30 days", 30 * DAY, "What the team used")] : ["Used since ", moment(from, shortDay, "The first request in this sum")]),
    ", " + dollars(used) + " at API prices"];
  if (!(paid > 0)) {
    const add = el("button", { type: "button", fk: "subscriptions", textContent: "Add what the subscriptions cost", ariaHasPopup: "dialog", onclick: () => editDefaults("subscriptions") });
    return [el("div", { className: "paid unset" }, el("span", {}, ...usedText), add)];
  }
  return paidPanel(paid, used, usedText, full ? null : ["From ", moment(ready, shortDay, "30 days of records are complete"), " this shows how many times the subscription cost was used."]);
}
// The same for the month shown, if every key was recorded for all of it. Up to now it has the
// sum that stands beside the chart, because 30 days by the calendar aren't the last 720 hours.
function monthSubscriptions(h) {
  const paid = team.subscriptions_per_month, use = useOf(h, "");
  if (win.span !== "month" || !(paid > 0) || !(h.since > 0) || Math.max(h.since, h.complete_since) > h.from) return [];
  return paidPanel(paid, use.cost, [win.end === null ? "Used in " : "Used ", win.end === null ? period("the last 30 days", 0, "The time shown", use.from, use.now) : timeShown(use), ", " + dollars(use.cost) + " at API prices"]);
}
function paidPanel(paid, used, usedText, waiting) {
  const row = (label, value, color) => {
    const i = el("i");
    i.setAttribute("style", "--k:" + color + ";width:" + value / Math.max(paid, used) * 100 + "%");
    return el("div", {}, ...label, i);
  };
  const n = used / paid, times = n > 0 && n < .1 ? "<0.1" : n < 10 ? String(+n.toFixed(1)) : count(Math.round(n));
  return [part("paid", el("div", { className: "paid" },
    waiting ? el("div", {}, ...waiting) : el("div", {}, el("strong", {}, times + "x"), "what the subscriptions cost"),
    el("div", { className: "pair" }, row(["Subscriptions, " + usdLimit(paid) + " a month"], paid, "var(--volume)"), row(usedText, used, "var(--ink)"))))];
}

// What the limits leave out. The usage answer has one sum for people who were removed and for
// keys that aren't on the list, and the history up to now says how much of it those keys are.
function others(field, h) {
  const all = team.unlisted?.["cost_" + field] || 0, unnamed = h?.people.find(p => !p.name), keys = !h ? NaN : unnamed ? Math.min(all, unnamed["used_" + field]?.at(-1) ?? NaN) : 0;
  if (!(all > 0)) return [];
  const parts = isNaN(keys) ? [dollars(all) + " by removed people and keys not on the list"]
    : [all - keys >= .005 && dollars(all - keys) + " by removed people", keys > 0 && dollars(keys) + " by keys not on the list"].filter(p => p);
  return [el("div", { className: "small" }, "Plus " + parts.join(" and "))];
}
// The sum of the time shown, for the whole team at now and for every past time.
const timeTotal = use => { const n = use.people.reduce((a, p) => a + p.requests, 0); return el("div", { className: "total" }, el("div", { className: "muted" }, timeShown(use)), el("strong", {}, usd(sumOf(use.people))),
  ...(win.end !== null && use.before ? change(use.cost, use.before) : []), el("div", { className: "muted" }, requests(n)), ...refusedIn(use, !admin || !!ui.person)); };
// The team as a whole has no limits, so at now its sum of the time shown is the big number, and
// what counts toward everyone's limits stands below it.
function totals(users, personal, use, h) {
  const sum = f => users.reduce((a, u) => a + (u[f] || 0), 0);
  const person = personal && users[0];
  function total(field) {
    const spend = person["spend_" + field], limit = person["limit_" + field];
    const box = el("div", { className: "total" }, el("div", { className: "muted" }, counted(TOWARD[field], field)), el("strong", {}, usd(spend)),
      el("span", { className: "small" }, cap(limit)), progress(spend, limit), el("div", { className: "muted" }, requests(person["requests_" + field])));
    const stops = why => refusedNote(refusedBy(person), [why], asOf - 7 * DAY, asOf, { what: " in 7 days" });
    box.append(...stops("limit_" + field));
    if (showFable(person, field)) box.append(fableMeter(person, field), ...stops("fable_limit_" + field));
    if (field === "7d") box.append(...cachingSaved(spend, person.caching_saved_7d));
    return box;
  }
  const toward = field => el("div", { className: "toward" }, el("div", {}, counted(TOWARD[field], field), el("b", {}, usd(sum("spend_" + field)))), ...others(field, h));
  const live = el("div", { className: "running" }, el("b", {}, person ? running(person) : count(sum("running"))), "running");
  if (person) {
    // The pace above says when they reach the 5-hour limit.
    live.append(...(firstLimit(person)?.limit === "5h" ? [] : [userStatus(person)]), ...fableStatus(person));
    if (person.rpm) live.append(el("div", { className: "models" }, "Max " + person.rpm + " per minute"));
    if (person.models?.length) live.append(el("div", { className: "models" }, "Models: " + person.models.join(", ")));
  }
  const box = el("div", { className: "totals" }, el("div", { className: "titled" }, "Use at API prices", about("API prices", API_PRICES)),
    ...(person ? [total("5h"), total("7d")] : [...(use ? [timeTotal(use), ...cachingSaved(use.cost, use.saved)] : []), toward("5h"), toward("7d")]));
  if (person) box.append(pace(person));
  box.append(live);
  if (person?.refused_since) {
    // The first number has the explanation, or a line that says there is none.
    const first = box.querySelector(".blocked"), since = person.refused_since * 1000, rest = refusedNote(refusedBy(person), OTHER_REASONS, asOf - 7 * DAY, asOf, { what: " in 7 days for other reasons" });
    if (first) first.append(aboutRefused(since));
    live.append(el("div", { className: "models" }, ...(first ? [] : [notBlocked(since)]), ...rest));
  }
  return box;
}
// Only a time that was recorded can be one without a block.
const notBlocked = since => el("div", { className: "blocked" }, "Not blocked ", ...(since > asOf - 7 * DAY ? ["since ", moment(since, brief, "Refused requests are recorded from here on")]
  : ["in ", period("the last 7 days", 7 * DAY, "No dollar limit refused a request")]), aboutRefused(since));
// A past time's total, next to the time just before it, and what caching took off.
const BEFORE = { "4h": "the 4 hours before", "5h": "the 5 hours before", day: "the day before", week: "the week before", month: "the 30 days before" };
function change(cost, was) {
  const by = Math.round((cost / was.cost - 1) * 100), than = BEFORE[win.span];
  const text = !(was.cost > 0) ? cost > 0 ? "Nothing in " + than : "" : !by ? "The same as " + than : by >= 900 ? count(Math.round(cost / was.cost)) + " times " + than : Math.abs(by) + "% " + (by > 0 ? "more" : "less") + " than " + than;
  const e = el("span", { className: "when" }, text);
  e.setAttribute("tabindex", 0);
  return text ? [el("div", { className: "change" }, hint(e, () => [dollars(was.cost) + ", " + requests(was.requests), "In " + than]))] : [];
}
const pastTotals = use => el("div", { className: "totals past" }, el("div", { className: "titled" }, "Use at API prices", about("API prices", API_PRICES)),
  timeTotal(use), ...cachingSaved(use.cost, use.saved));

function svg(tag, attrs, ...kids) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(attrs)) node.setAttribute(name, value);
  node.append(...kids);
  return node;
}
const label = (x, y, words, cls = "", anchor = "start") => svg("text", { x, y, class: cls, "text-anchor": anchor }, words);
const rule = (cls, x1, y1, x2, y2) => svg("line", { class: cls, x1, y1, x2, y2 });

const dollars = v => v > 0 && v < .01 ? "<$0.01" : usd(v);
const requests = n => count(n) + (n === 1 ? " request" : " requests");
function chartMax(peak, cost) {
  const unit = Math.pow(10, Math.floor(Math.log10(peak || 1)));
  return [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].map(n => n * unit).find(n => n >= peak && (cost || Number.isInteger(n)));
}
function tickValue(amount) {
  return amount > 0 && amount < .001 ? amount.toExponential(0)
    : amount.toLocaleString("en-US", { notation: "compact", maximumSignificantDigits: 3 });
}

// After a failed read, "Now" on the charts is the moment of the last one that worked.
let lost = false;
const nowText = () => lost ? "As of " + brief(asOf, serverNow()) : "Now";
const nowHalf = () => nowText().length * 3.2 + 4; // half as wide as the words
function loseTouch() {
  if (lost) return;
  lost = true;
  if (dragging) { waits = true; return; }
  for (const box of $("#out").querySelectorAll(".tc-box")) box.draw();
  for (const e of $("#out").querySelectorAll(".nowrow")) e.textContent = nowRow();
}
const nowRow = () => lost ? "As of " : "Now, ";

// Diagonal lines, for a time without records and for keys that aren't on the list.
let patterns = 0;
function stripes(root, gap, width) {
  const id = "stripes" + ++patterns;
  root.append(svg("pattern", { id, width: gap, height: gap, patternUnits: "userSpaceOnUse", patternTransform: "rotate(45)" },
    svg("line", { x1: 0, y1: 0, x2: 0, y2: gap, stroke: "var(--muted)", "stroke-width": width })));
  return "url(#" + id + ")";
}

// Where the mouse was last seen. When the page scrolls under a mouse that rests, the browser says
// that it is over something new, and WebKit even that it moved. Nobody pointed there, and the
// arrow keys would go on from that spot.
let mouseAt = "";
const spot = e => e.clientX + "," + e.clientY, rests = e => spot(e) === mouseAt;

// Every chart over time: a crosshair with a tooltip, a click that pins it, a zoom by dragging,
// and the same by keyboard. What the viewer did is in ui, so a refresh keeps it: the zoom, the
// pinned moment and, in ui.at, the one the arrow keys are on.
//   name    its place in ui
//   about   what a screen reader calls it
//   full    [from, to] in ms
//   height  in pixels, or more where the page gives it more
//   frame   the space around the plot at a width: { L, R, T, B }
//   least   the shortest zoom in ms. Without it the chart doesn't zoom
//   fit     moves a zoom to whole bars
//   paint   draws into root and returns { start, snap(t), step(t, by), read(t) }. read gives
//           { tip, text, marks } for a moment: the tooltip, the same in words, what to draw.
function timeChart({ name, about, full, height: low, frame, least, fit = r => r, paint }) {
  const box = el("div", { className: "tc-box", tabIndex: 0, fk: "chart:" + name }), tip = el("div", { className: "tip", hidden: true });
  const unzoom = el("button", { type: "button", className: "slim unzoom", textContent: "Reset zoom", fk: "unzoom:" + name, hidden: true,
    onclick: () => { zoomTo(null); box.focus({ preventScroll: true }); } });
  const fig = el("div", { className: "tc" }, box, tip, unzoom);
  box.style.minHeight = low + "px";
  // A slider, so a screen reader passes the arrow keys on and says the value.
  for (const [k, v] of Object.entries({ role: "slider", "aria-label": about, "aria-valuemin": full[0], "aria-valuemax": full[1] })) box.setAttribute(k, v);
  let hide = () => {}, keys = () => {};

  function zoomTo(range) {
    if (range) ui.zoom[name] = range; else delete ui.zoom[name];
    draw();
  }
  function draw() {
    const W = Math.round(box.clientWidth), height = Math.round(box.clientHeight) || low;
    if (!W) return;
    const { L, R, T, B } = frame(W), bottom = height - B;
    let [x0, x1] = ui.zoom[name] || full;
    x0 = Math.max(full[0], x0); x1 = Math.min(full[1], x1);
    // A zoom that has slid out of the chart is dropped.
    if (!(x1 - x0 >= (least || 0))) { delete ui.zoom[name]; [x0, x1] = full; }
    unzoom.hidden = !ui.zoom[name];
    const X = t => L + (t - x0) / (x1 - x0) * (W - L - R), time = x => x0 + (x - L) / (W - L - R) * (x1 - x0);
    const root = svg("svg", { width: W, height, viewBox: "0 0 " + W + " " + height, "aria-hidden": "true" });
    const { start, snap, step, read } = paint({ root, X, x0, x1, W, L, R, T, bottom });
    // The marks are under the pointer and new at each move. A press on one would seem to be outside the chart.
    const marks = svg("g", { "pointer-events": "none" }), brush = svg("rect", { class: "brush", y: T, height: bottom - T, width: 0 });
    root.append(marks, brush);
    box.replaceChildren(root);
    let at = null, drag = null, dragged = false;
    const say = t => {
      const r = read(t);
      box.setAttribute("aria-valuenow", Math.round(t));
      box.setAttribute("aria-valuetext", r.text);
      return r;
    };
    const show = t => {
      const r = say(at = t);
      marks.replaceChildren(...r.marks);
      tip.replaceChildren(...r.tip, ...(ui.pin[name] === t ? [el("div", {}, el("span", {}, "Pinned"))] : []));
      tip.hidden = false;
      // Beside the crosshair, or above or below a chart that is too small for that.
      const wide = tip.offsetWidth || 0, tall = tip.offsetHeight || 0, small = W < 520 || height < 100;
      const x = small ? Math.min(W - wide, X(t) - wide / 2) : X(t) + 14 + wide > W ? X(t) - 14 - wide : X(t) + 14;
      tip.style.left = Math.max(0, x) + "px";
      tip.style.top = !small ? T + "px" : (box.getBoundingClientRect().top - tall - 6 >= 4 ? -tall - 6 : height + 4) + "px";
    };
    hide = () => {
      const pin = ui.pin[name];
      delete ui.at[name];
      if (pin >= x0 && pin <= x1) return show(ui.pin[name] = snap(pin));
      at = null;
      say(start); // the arrow keys begin there again
      marks.replaceChildren();
      tip.hidden = true;
    };
    const go = t => { ui.at[name] = t; show(t); };
    const pin = t => { if (ui.pin[name] === t) delete ui.pin[name]; else ui.pin[name] = t; show(t); };
    keys = e => {
      const move = { ArrowLeft: -1, ArrowRight: 1, PageDown: -6, PageUp: 6 }[e.key], t = at ?? start, half = (x1 - x0) / 4;
      if (move) {
        if (e.shiftKey) return; // that moves the time shown
        let to = t;
        for (let i = 0; i < Math.abs(move); i++) to = step(to, Math.sign(move));
        go(to);
      } else if (e.key === "Home") go(snap(x0));
      else if (e.key === "End") go(snap(x1));
      else if (e.key === "Enter" || e.key === " ") { ui.at[name] = t; pin(t); }
      else if (e.key === "Escape") { delete ui.pin[name]; hide(); }
      else if (least && (e.key === "+" || e.key === "=")) { if (half * 2 >= least) { ui.at[name] = t; zoomTo(fit([t - half, t + half])); } }
      else if (least && e.key === "-") zoomTo(x0 - half * 2 <= full[0] && x1 + half * 2 >= full[1] ? null : fit([x0 - half * 2, x1 + half * 2]));
      else if (e.key === "0") zoomTo(null);
      else return;
      e.preventDefault();
    };
    const px = e => Math.max(L, Math.min(W - R, e.clientX - root.getBoundingClientRect().left));
    root.onpointerdown = e => { if (e.button) return; dragging = true; drag = px(e); dragged = false; root.setPointerCapture?.(e.pointerId); show(snap(time(drag))); };
    root.onpointermove = e => {
      // No button is down, so a menu took the end of the drag.
      if (drag !== null && e.buttons === 0) { root.onpointercancel(); dropped(); return; }
      if (rests(e)) return;
      const x = px(e);
      if (least && drag !== null && Math.abs(x - drag) > 4) {
        dragged = true;
        brush.setAttribute("x", Math.min(x, drag)); brush.setAttribute("width", Math.abs(x - drag));
      }
      show(snap(time(x)));
    };
    root.onpointerup = e => {
      const from = drag, x = px(e);
      drag = null;
      if (from === null) return;
      // A tap needs no pin, because its tooltip stays until the next tap.
      if (!dragged) { if (e.pointerType !== "touch") pin(at); return; }
      brush.setAttribute("width", 0);
      const range = fit([time(Math.min(from, x)), time(Math.max(from, x))]);
      if (Math.abs(from - x) >= 8 && range[1] - range[0] >= least) zoomTo(range);
    };
    root.onpointercancel = () => { drag = null; brush.setAttribute("width", 0); };
    root.onpointerleave = e => { if (e.pointerType === "mouse" && drag === null) hide(); };
    root.ondblclick = () => { delete ui.pin[name]; zoomTo(null); };
    const place = ui.at[name];
    hide();
    if (place !== undefined) go(snap(place));
  }
  box.draw = draw;
  box.onkeydown = e => keys(e);
  box.leave = () => hide();
  // A redraw takes the focus away for a moment, and that isn't leaving.
  box.onblur = () => { if (!rebuilding) hide(); };
  if (typeof ResizeObserver === "function") new ResizeObserver(draw).observe(box);
  return fig;
}
// The first lines of a chart's tooltip.
const tipHead = (first, second) => [el("div", {}, el("b", {}, first)), ...(second ? [el("div", {}, el("span", {}, second))] : [])];

// Draws the vertical lines and labels of a time axis. No label comes near avoid.
function timeAxis({ root, X, x0, x1, W, L, R, T, bottom }, avoid) {
  let free = -Infinity;
  for (const [t, words] of timeTicks(x0, x1, W - L - R)) {
    root.append(rule("grid", X(t), T, X(t), bottom));
    const x = X(t) + 3, end = x + words.length * 6.2;
    if (x < free || end > W || (avoid !== undefined && end > avoid - nowHalf() && x < avoid + nowHalf())) continue;
    root.append(label(x, bottom + 16, words));
    free = end + 6;
  }
}
// Hatches the time before the first record, so nobody takes it for a time without use.
// since is 0 without any request, and then all of the time up to now is hatched. An older
// plugin doesn't send it.
function noData({ root, X, x0, x1, T, bottom }, since, now = x1) {
  if (!(since === 0 || since > x0)) return;
  const x = X(x0), w = X(Math.min(since || now, x1)) - x;
  root.append(svg("rect", { x, y: T, width: w, height: bottom - T, fill: stripes(root, 7, 1), opacity: .45 }));
  const words = since ? "No data before " + (x1 - x0 <= 2 * DAY ? dayTime(since) : shortDay(since)) : "No requests yet";
  if (w > words.length * 6.4 + 12) root.append(label(x + w / 2, T + (bottom - T) / 2 + 4, words, "name", "middle"));
}

// ---------- colors ----------
// A person has one color on the whole page. It follows the config's order, so it stays while
// others come and go, and people who left come after everyone on the list. The plugin sends
// that order, because the page draws a copy before it has the config. After the eighth
// person the colors start again, lighter, and lines end in a square.
let everyone = [];
function look(name) {
  const i = everyone.indexOf(name);
  return { color: i < 0 ? "var(--muted)" : "var(--c" + (i % 8 + 1) + ")", again: Math.max(0, Math.floor(i / 8)) };
}
const fade = again => again ? Math.max(.25, .6 / again) : 1;

// ---------- refused requests ----------
// The plugin puts refused requests together into blocks, because agents try again by
// themselves: { why, from, until, n, full } with times in ms. full has the times inside a block
// when the limit was full, which is less than the block if requests went through in between.
// Only the dollar limits say something about someone's budget, so the other reasons are counted
// apart. An older plugin sends no refused_since, and then the page doesn't mention any of this.
const DOLLAR_LIMIT = { limit_5h: "5-hour limit", limit_7d: "7-day limit", fable_limit_5h: "Fable 5-hour limit", fable_limit_7d: "Fable 7-day limit" };
const WHY = { ...DOLLAR_LIMIT, rpm: "Too many per minute", max_concurrent: "Too many running", models: "Model not allowed", fable: "Fable is off", disabled: "Key is disabled" };
const OTHER_REASONS = Object.keys(WHY).filter(why => !(why in DOLLAR_LIMIT));
const refusedBy = p => (p.refused || []).map(b => ({ why: b.reason, from: b.from * 1000, until: b.until * 1000, n: b.requests, full: (b.full || [[b.from, b.until]]).map(f => f.map(t => t * 1000)) }));
const byDollars = b => b.why in DOLLAR_LIMIT;
const reaches = (b, from, to) => b.full.some(([a, z]) => a < to && (z > from || a >= from));
const times = n => count(n) + "x";
// How long limits were full inside a stretch of time. What two blocks share counts once.
function lengthOf(blocks, from, to) {
  let sum = 0, end = from;
  for (const [a, z] of blocks.flatMap(b => b.full).sort((a, b) => a[0] - b[0])) {
    const until = Math.min(z, to);
    sum += Math.max(0, until - Math.max(a, end));
    end = Math.max(end, until);
  }
  return sum;
}
const refusedCount = blocks => { const n = blocks.reduce((a, b) => a + b.n, 0); return n ? ", " + requests(n) + " refused" : ""; };
const blockEnds = b => b.until - b.from < MIN ? longWhen(b.from) : longWhen(b.from) + " to " + (sameDay(b.from, b.until) ? hhmm(b.until) : longWhen(b.until));
// Each reason with its numbers, and when the last ones were.
function refusedLines(blocks, from, to) {
  const reasons = Object.keys(WHY).map(why => blocks.filter(b => b.why === why)).filter(all => all.length), last = [...blocks].sort((a, b) => b.from - a.from);
  return [...reasons.map(all => WHY[all[0].why] + ": " + times(all.length) + (byDollars(all[0]) ? ", " + duration(lengthOf(all, from, to)) : "") + refusedCount(all)),
    ...last.slice(0, 4).map(blockEnds), last.length > 4 && "and " + count(last.length - 4) + " before that"];
}
const blockedLine = (lines, ...kids) => { const e = el("span", { className: "when" }, ...kids); e.setAttribute("tabindex", 0); return el("div", { className: "blocked" }, hint(e, () => lines)); };
// "Blocked 3x, 4h 10m" for dollar limits, and "Refused 3x" for the rest. Empty without any.
// what says over which time where nothing near it does, and by names the limit.
function refusedNote(all, whys, from, to, { what = "", by = "" } = {}) {
  const blocks = all.filter(b => whys.includes(b.why) && reaches(b, from, to));
  if (!blocks.length) return [];
  return [blockedLine(refusedLines(blocks, from, to), by ? by + "blocked " : byDollars(blocks[0]) ? "Blocked " : "Refused ", el("b", {}, times(blocks.length)), what + (byDollars(blocks[0]) ? ", " + duration(lengthOf(blocks, from, to)) : ""))];
}
// The same for someone in the last 7 days, which is what the usage answer has.
const refusedLately = (u, ...whys) => refusedNote(refusedBy(u), whys, asOf - 7 * DAY, asOf);
const ABOUT_REFUSED = "\"Blocked\" says how often a dollar limit stopped someone, and for how long. Each time runs from the first refused request until the limit has room again. Agents try again by themselves, so more refusals until 15 minutes later belong to the same time, but only the minutes when the limit was full add to how long. \"Refused\" is for the other reasons, such as too many requests per minute. Beside someone's limits both are about the last 7 days. Point at either for the times and the number of requests. ";
const aboutRefused = since => about("refused requests", ABOUT_REFUSED + "Recorded since " + longWhen(since) + ".");
// Says that nobody was blocked only for a time that was recorded.
function refusedIn(use, personal) {
  const since = use.refusedSince, to = Math.min(use.to, use.now), start = Math.max(use.from, use.since || 0);
  if (!since) return [];
  if (since >= to) return [el("div", { className: "blocked" }, "Refused requests weren't recorded yet")];
  const all = use.people.flatMap(p => p.refused).filter(b => reaches(b, use.from, to)), stops = all.filter(byDollars), rest = all.filter(b => !byDollars(b));
  const from = since > start ? [" since ", moment(since, brief, "Refused requests are recorded from here on")] : [];
  const who = use.people.map(p => ({ name: p.name, stops: p.refused.filter(b => byDollars(b) && reaches(b, use.from, to)) })).filter(p => p.stops.length).sort((a, b) => b.stops.length - a.stops.length);
  const first = !stops.length ? el("div", { className: "blocked" }, personal ? "Not blocked" : "Nobody was blocked", ...from)
    : blockedLine(personal ? refusedLines(stops, use.from, to) : who.map(p => p.name + ": " + times(p.stops.length) + ", " + duration(lengthOf(p.stops, use.from, to)) + refusedCount(p.stops)),
      "Blocked ", el("b", {}, times(stops.length)), personal ? ", " + duration(lengthOf(stops, use.from, to)) : ", " + who.length + (who.length === 1 ? " person" : " people"));
  if (stops.length && from.length) first.append(el("span", {}, ...from));
  first.append(aboutRefused(since));
  return [first, ...(rest.length ? [blockedLine(refusedLines(rest, use.from, to), "Refused ", el("b", {}, times(rest.length)), " for other reasons")] : [])];
}
// Marks on a chart: a red line for each time a dollar limit blocked someone, and a grey one for the rest.
function refusedMarks({ root, X, x0, x1 }, blocks, y, now) {
  for (const b of blocks.filter(b => reaches(b, x0, Math.min(x1, now))).sort((a, b) => byDollars(a) - byDollars(b))) {
    for (const [a, z] of b.full) {
      if (a >= Math.min(x1, now) || z < x0) continue;
      const x = X(Math.max(a, x0)), end = X(Math.min(z, x1, now));
      root.append(svg("rect", { class: "refused", x: Math.min(x, X(x1) - 3), y, width: Math.max(3, end - x), height: 4, rx: 1, fill: byDollars(b) ? "var(--bad)" : "var(--muted)" }));
    }
  }
}
// The same in a tooltip and in words, for a stretch of the chart. names is false for one person.
function refusedTips(people, from, to, names) {
  const all = people.flatMap(p => p.refused.filter(b => reaches(b, from, to)).map(b => ({ ...b, name: p.name }))).sort((a, b) => byDollars(b) - byDollars(a) || a.from - b.from);
  const ends = b => (sameDay(b.from, from) && sameDay(b.until, from) ? hhmm(b.from) + (b.until - b.from < MIN ? "" : " to " + hhmm(b.until)) : blockEnds(b));
  const say = b => (names ? b.name + ", " : "") + WHY[b.why] + ", " + ends(b) + (b.n ? ", " + count(b.n) + " refused" : "");
  const more = all.length > 6 ? all.splice(5).length : 0;
  return { text: all.map(say), tip: [...all.map(b => { const i = el("i", { className: "stop" }); i.setAttribute("style", "--k:var(--" + (byDollars(b) ? "bad" : "muted") + ")"); return el("div", {}, i, el("span", {}, say(b))); }),
    ...(more ? [el("div", {}, el("span", {}, "and " + more + " more"))] : [])] };
}

// ---------- use over time ----------
// Every number of a stretch of time in one shape: { from, to, step, now, since, people }, with
// { name, cost, requests, costs, counts } for each person. This one is made of the usage
// answer, which has the last day of everyone on the list, and shows until the history is there.
function lastDay(users, span) {
  const day = span === "day", step = day ? 15 * MIN : users[0].bucket_seconds * 1000;
  const n = day ? users[0].costs_15m.length : users[0].series.length, last = day ? Math.ceil(asOf / step) * step : users[0].series_end_ms;
  const [from, to] = liveEnds(span, asOf), steps = Math.round((to - from) / step);
  const people = users.map(u => {
    const at = i => n - Math.round((last - from) / step) + i, bucket = i => u.series[at(i)] || { cost: 0, requests: 0 };
    const costs = Array.from({ length: steps }, (_, i) => day ? u.costs_15m[at(i)] || 0 : bucket(i).cost);
    const counts = Array.from({ length: steps }, (_, i) => day ? u.requests_15m[at(i)] || 0 : bucket(i).requests);
    return { name: u.name, since: u.since_ms, cost: costs.reduce((a, b) => a + b, 0), requests: counts.reduce((a, b) => a + b, 0), costs, counts, refused: refusedBy(u) };
  });
  return { from, to, step, now: asOf, since: admin ? team.since_ms : users[0].since_ms, refusedSince: users[0].refused_since * 1000 || 0, people };
}
// The same from the history route, for one person or, without a name, for everyone. It has
// the models, what caching saved and the time before too. Someone without a request there
// has zeros.
function useOf(h, name) {
  const known = admin ? usage.users.find(u => u.name === name) : usage;
  const none = () => ({ name, since: (known?.since_ms || 0) / 1000, cost: 0, requests: 0, caching_saved: 0, by_model: [], costs_by_step: Array(Math.ceil((h.to - h.from) / h.step)).fill(0) });
  const found = name ? h.people.filter(p => p.name === name) : h.people, all = name && !found.length ? [none()] : found, sum = f => all.reduce((a, p) => a + p[f], 0), models = new Map();
  for (const m of all.flatMap(p => p.by_model)) models.set(m.model, (models.get(m.model) || 0) + m.cost);
  return { from: h.from * 1000, to: h.to * 1000, step: h.step * 1000, now: h.now * 1000, since: h.since * 1000, refusedSince: h.refused_since * 1000 || 0,
    people: all.map(p => ({ name: p.name, since: p.since * 1000, cost: p.cost, requests: p.requests, costs: p.costs_by_step, counts: p.requests_by_step || p.costs_by_step, refused: refusedBy(p) })),
    cost: sum("cost"), requests: sum("requests"), saved: sum("caching_saved"), before: name ? all[0].before : h.before, models: [...models].map(([model, cost]) => ({ model, cost })) };
}
// The name of the time a chart shows. Its tooltip has both ends.
const timeShown = use => win.end === null && win.span === "day" ? clockDay(use)
  : period(windowName(win, serverNow(), true), 0, "The time shown", use.from, Math.min(use.to, use.now));
// The 24 bars are hours by the clock, so the first one began less than 24 hours ago.
const clockDay = use => period("Last 24 hours", DAY, "24 hours by the clock, with this one", use.from);
const hourStart = t => { const d = new Date(t); return t - (d.getMinutes() * 60 + d.getSeconds()) * 1000 - d.getMilliseconds(); };

// How long a bar is: ten minutes or a quarter of an hour, an hour, four hours or a day.
const unitOf = (span, step) => Math.max(step, span <= 6 * HOUR ? 0 : span <= 2 * DAY ? HOUR : span <= 8 * DAY ? 4 * HOUR : DAY);
const UNIT_NAME = { [10 * MIN]: "10 minutes", [15 * MIN]: "15 minutes", [HOUR]: "hour", [4 * HOUR]: "4 hours", [DAY]: "day" };
// Where the time from x0 to x1 is cut into bars: at local midnights and round hours or
// minutes after them. Blocks of hours follow the clock, so when the clocks change one is
// longer or shorter, and that day has 23 or 25 single hours.
function cuts(x0, x1, unit) {
  const out = [x0];
  for (let i = 0, day; (day = midnight(x0, i)) < x1; i++) {
    const d = new Date(day), next = midnight(x0, i + 1);
    for (let k = 0; ; k++) {
      const t = unit > HOUR ? new Date(d.getFullYear(), d.getMonth(), d.getDate(), k * unit / HOUR).getTime() : day + k * unit;
      if (t >= next) break;
      if (t > x0 && t < x1) out.push(t);
    }
  }
  return [...out, x1];
}
function barsOf(use, x0, x1) {
  const edges = cuts(x0, x1, unitOf(x1 - x0, use.step)), steps = Math.round((use.to - use.from) / use.step);
  const out = edges.slice(0, -1).map((from, i) => ({ from, to: edges[i + 1], cost: 0, requests: 0, parts: use.people.map(() => 0) }));
  for (let s = 0, b = 0; s < steps; s++) {
    const t = use.from + s * use.step;
    if (t < x0) continue;
    if (t >= x1) break;
    while (t >= out[b].to) b++;
    use.people.forEach((p, i) => { out[b].parts[i] += p.costs[s]; out[b].cost += p.costs[s]; out[b].requests += p.counts[s]; });
  }
  return out;
}
// What a bar adds up to. A time before the first record isn't zero.
const beforeData = (b, since) => since === 0 || b.to <= since;
const barSum = (b, use, since) => b.from > use.now ? "Not yet" : beforeData(b, since) ? "No data" : dollars(b.cost) + ", " + requests(b.requests);
const isOpen = (b, use) => b.from <= use.now && use.now < b.to;
// The time a bar covers, in words: a whole day, or a date with both times.
function stretch(b, use) {
  if (b.from === midnight(b.from) && b.to === midnight(b.from, 1)) return fullDay(b.from) + (isOpen(b, use) ? ", so far" : "");
  // In the hour that comes twice when the clocks go back, only the zone tells which one it is.
  const zoned = new Date(b.from).getTimezoneOffset() !== new Date(b.to).getTimezoneOffset(), at = t => hhmm(t) + (zoned ? " " + zoneName(t) : "");
  return fullDay(b.from) + ", " + at(b.from) + " to " + (isOpen(b, use) ? (lost ? at(use.now) : "now") + ", so far" : sameDay(b.from, b.to) || b.to === midnight(b.from, 1) ? at(b.to) : longWhen(b.to));
}

// The people of a chart and its legend, the highest use first. The smallest become Others.
const PARTS = 8;
function partsOf(people) {
  const all = people.map((p, i) => ({ ...p, at: [i], ...(p.name ? look(p.name) : { stripes: true }) })).filter(p => p.cost > 0).sort((a, b) => b.cost - a.cost);
  const known = all.filter(p => p.name), rest = known.length > PARTS ? known.splice(PARTS - 1) : [];
  if (rest.length) known.push({ name: "Others", cost: rest.reduce((a, p) => a + p.cost, 0), at: rest.flatMap(p => p.at), color: "var(--muted)", dim: .4 });
  return [...known, ...all.filter(p => !p.name).map(p => ({ ...p, name: "Keys not on the list" }))];
}

// Dollars, stacked by person, over requests. Hovering a bar lists the people in it.
function useChart(use, who) {
  const full = [use.from, use.to], parts = partsOf(use.people), alone = who !== "", since = alone ? use.people[0]?.since : use.since;
  const T = 16, GAP = 32, title = el("h3", {}, "Use at API prices per " + UNIT_NAME[unitOf(use.to - use.from, use.step)]);
  const fig = timeChart({ name: "use", full, height: 280, least: Math.max(HOUR, 3 * use.step), frame: () => ({ L: 46, R: 2, T, B: 24 }),
    about: "Use at API prices and requests" + (who ? " of " + who : "") + ", " + longWhen(use.from) + " to " + longWhen(Math.min(use.to, use.now)) + ". Arrow keys read the values, plus and minus zoom.",
    fit: ([a, b]) => { const all = cuts(...full, unitOf(b - a, use.step)); return [all.filter(t => t <= a).at(-1) ?? full[0], all.find(t => t >= b) ?? full[1]]; },
    paint: on => {
      const { root, X, x0, x1, W, L, R, bottom } = on, SPLIT = bottom - GAP - 48, bars = barsOf(use, x0, x1), live = use.now < x1 && use.now > x0;
      const most = chartMax(Math.max(...bars.map(b => b.cost)), true), busiest = chartMax(Math.max(...bars.map(b => b.requests)), false);
      const Y = v => SPLIT - v / most * (SPLIT - T), V = v => bottom - v / busiest * (bottom - SPLIT - GAP);
      const other = stripes(root, 5, 2);
      // "Now" sits under the running bar, or at the right end.
      const now = live ? Math.min(X(use.now), W - R - nowHalf() + 4) : undefined;
      timeAxis({ ...on, T }, now);
      for (const f of [0, .5, 1]) root.append(rule("grid", L, Y(most * f), W - R, Y(most * f)), label(L - 8, Y(most * f) + 4, "$" + tickValue(most * f), "", "end"));
      for (const f of [0, 1]) root.append(rule("grid", L, V(busiest * f), W - R, V(busiest * f)), label(L - 8, V(busiest * f) + 4, tickValue(busiest * f), "", "end"));
      const unit = UNIT_NAME[unitOf(x1 - x0, use.step)];
      root.append(label(L, SPLIT + GAP - 9, "Requests per " + unit, "name"));
      title.textContent = "Use at API prices per " + unit;
      if (live) root.append(label(now, bottom + 16, nowText(), "now", "middle"));
      noData(on, since, Math.min(use.now, x1));
      for (const b of bars) {
        const x = X(b.from), space = Math.min(6, (X(b.to) - x) * .2), w = Math.max(1, X(b.to) - x - space), left = x + space / 2;
        // A bar that isn't over is lighter, because it still grows.
        const g = svg("g", { class: "bar", opacity: isOpen(b, use) ? .5 : 1 });
        let sum = 0;
        for (const p of parts) {
          const v = p.at.reduce((a, i) => a + b.parts[i], 0), y = Y(sum + v), h = Y(sum) - y;
          sum += v;
          // Stacked people have a line of the background between them.
          if (v > 0) g.append(svg("rect", { x: left, y, width: w, height: Math.max(.5, h > 3 ? h - 1 : h), rx: h > 6 && w > 6 ? 2 : 0, fill: p.stripes ? other : p.color, "fill-opacity": p.dim || fade(p.again) }));
        }
        if (b.requests) g.append(svg("rect", { x: left, y: V(b.requests), width: w, height: Math.max(1, bottom - V(b.requests)), rx: w > 6 ? 2 : 0, fill: "var(--volume)" }));
        root.append(g);
      }
      refusedMarks(on, use.people.flatMap(p => p.refused), T - 8, use.now);
      if (!bars.some(b => b.requests) && since !== 0 && !(since >= x1)) root.append(label((L + W - R) / 2, (T + SPLIT) / 2, "No requests in this time", "", "middle"));
      const over = t => bars.find(b => t < b.to) || bars.at(-1), mid = b => (b.from + b.to) / 2;
      const running = bars.find(b => isOpen(b, use)) || bars.at(-1);
      return {
        start: mid(running),
        snap: t => mid(over(t)),
        step: (t, by) => mid(bars[Math.max(0, Math.min(bars.length - 1, bars.indexOf(over(t)) + by))]),
        read: t => {
          const b = over(t), rows = parts.map(p => ({ ...p, v: p.at.reduce((a, i) => a + b.parts[i], 0) })).filter(p => p.v > 0).sort((a, c) => c.v - a.v);
          const lines = alone ? [] : rows, sum = barSum(b, use, since), stops = refusedTips(use.people, b.from, Math.min(b.to, use.now), !alone);
          return {
            text: [stretch(b, use), sum, ...lines.map(p => p.name + " " + dollars(p.v)), ...stops.text].join(", "),
            tip: [...tipHead(stretch(b, use), sum), ...lines.map(p => el("div", {}, swatch(p), el("b", {}, dollars(p.v)), el("span", {}, p.name))), ...stops.tip],
            marks: [svg("rect", { class: "over", x: X(b.from), y: T, width: X(b.to) - X(b.from), height: bottom - T })],
          };
        },
      };
    } });
  // The big number beside the chart says it already for the whole team and in the past.
  const total = win.end !== null || !alone ? [] : [el("span", { className: "sum" }, timeShown(use), " ", el("b", {}, dollars(sumOf(use.people))))];
  return el("div", { className: "use" }, el("div", { className: "titled" }, title,
    about("the chart", (parts.length > 1 ? "Each color is a person, as in the bar below. " : "") + (win.end === null ? "The lighter bar isn't over yet. " : "") + (use.people.some(p => p.refused.some(b => reaches(b, use.from, use.to))) ? "A red line on top marks when a dollar limit blocked someone, and a grey one other refused requests. " : "") + "Drag across the chart to zoom in, and double-click to zoom out. Click a bar to pin it."), ...total), fig);
}
// A small square in a person's color, for the tooltip and the legend.
function swatch(p) {
  const i = el("i", { className: "sq" });
  i.setAttribute("style", paintOf(p));
  return i;
}
const paintOf = p => p.stripes ? "--k:repeating-linear-gradient(135deg,var(--muted) 0 2px,transparent 2px 5px)" : "--k:" + p.color + ";opacity:" + (p.dim || fade(p.again));

// A person's running total over the last 24 hours, for their row. The rows share one scale,
// so where the lines end compares people.
function rowChart(name, use, most) {
  const bars = barsOf(use, use.from, use.to);
  let sum = 0;
  const points = [[use.from, 0], ...bars.map(b => [Math.min(b.to, use.now), sum += b.cost])];
  return timeChart({ name: "row:" + name, full: [use.from, use.to], height: 48, frame: () => ({ L: 0, R: 0, T: 2, B: 1 }),
    about: name + ", use at API prices over the last 24 hours, " + dollars(sum) + " in all. Arrow keys read each hour.",
    paint: ({ root, X, T, bottom }) => {
      const Y = v => bottom - v / most * (bottom - T - 1), line = points.map(([t, v]) => X(t).toFixed(1) + "," + Y(v).toFixed(1)).join(" ");
      root.append(rule("grid", X(use.from), bottom, X(use.to), bottom),
        svg("polygon", { points: line + " " + X(points.at(-1)[0]).toFixed(1) + "," + bottom + " " + X(use.from) + "," + bottom, fill: "var(--ink)", opacity: .07 }),
        svg("polyline", { points: line, class: "ln", stroke: "var(--ink)" }));
      refusedMarks({ root, X, x0: use.from, x1: use.to }, use.people[0].refused, 0, use.now);
      const over = t => bars.find(b => t < b.to) || bars.at(-1), mid = b => (b.from + b.to) / 2;
      return { start: mid(bars.at(-1)), snap: t => mid(over(t)), step: (t, by) => mid(bars[Math.max(0, Math.min(bars.length - 1, bars.indexOf(over(t)) + by))]),
        read: t => {
          const b = over(t), sum = barSum(b, use, use.people[0].since), stops = refusedTips(use.people, b.from, Math.min(b.to, use.now), false);
          return { text: [stretch(b, use), sum, ...stops.text].join(", "), tip: [...tipHead(stretch(b, use), sum), ...stops.tip], marks: [svg("rect", { class: "over", x: X(b.from), y: T, width: X(b.to) - X(b.from), height: bottom - T })] };
        } };
    } });
}

// ---------- burn-up ----------
// Best Before's weekly chart, for limits that roll. Behind now, the 7-day line
// adds up the spend the limit counts today, and the 5-hour line shows what the
// limit counted at each moment. Ahead of now, both show the rolling total at the
// current pace, with old spend dropping out as it leaves the window.

// Bucket costs as a running total from the start of the span, [[time, dollars]].
function runningTotal(costs, width, now, from) {
  const end = Math.ceil(now / width) * width, pts = [[from, 0]];
  let sum = 0;
  costs.forEach((cost, i) => {
    const t = Math.min(end - (costs.length - 1 - i) * width, now);
    if (t <= from) return;
    sum += cost;
    pts.push([t, sum]);
  });
  return pts;
}
// The value at t on a straight line between points, held level past either end.
function valueAt(pts, t) {
  if (t <= pts[0][0]) return pts[0][1];
  let lo = 0, hi = pts.length - 1;
  if (t >= pts[hi][0]) return pts[hi][1];
  while (hi - lo > 1) { const mid = (lo + hi) >> 1; if (pts[mid][0] <= t) lo = mid; else hi = mid; }
  const [ta, a] = pts[lo], [tb, b] = pts[hi];
  return a + (b - a) * (t - ta) / (tb - ta);
}

// One person's line in dollars: past points, projected points, and when the
// projection reaches the limit. Someone at a limit uses nothing for now, so
// theirs shows what comes back as old spend drops out.
function burnLine(u, span) {
  const now = u.as_of_ms, week = span === "7d", limit = u["limit_" + span] || 0;
  const spent = week ? runningTotal(u.costs_1h, HOUR, now, now - 7 * DAY) : runningTotal(u.costs_15m, 15 * MIN, now, now - DAY);
  const quarterEnd = Math.ceil(now / (15 * MIN)) * 15 * MIN, last = u.rolling_5h.length - 1;
  const counted = week ? spent : u.rolling_5h.map((v, i) => [Math.min(quarterEnd - (last - i) * 15 * MIN, now), v]);
  // The line starts with their first request, not with days of nothing before it.
  const first = u.since_ms === 0 ? now : Math.min(now, Math.max(u.since_ms || 0, counted[0][0]));
  const past = first > counted[0][0] ? [[first, 0], ...counted.filter(p => p[0] > first)] : counted;
  const used = counted.at(-1)[1], size = SPAN[span], end = now + size;
  const rate = u.blocked_until ? 0 : week ? (used - valueAt(spent, now - DAY)) / DAY : (u.dollars_per_hour || 0) / HOUR;
  const gone = valueAt(spent, now - size);
  const ahead = t => Math.max(0, used - (valueAt(spent, t - size) - gone) + rate * (t - now));
  const next = [[now, used]], step = size / 84;
  let hit = week || u.blocked_until || !u.projected_5h_ms ? 0 : u.projected_5h_ms;
  for (let i = 1; i <= 84; i++) {
    const t = now + i * step, v = ahead(t);
    if (week && !u.blocked_until && !hit && limit && v >= limit) {
      const [t0, v0] = next.at(-1);
      hit = v > v0 ? t0 + (t - t0) * Math.max(0, limit - v0) / (v - v0) : t;
    }
    // The limit stops the person there, so the line ends.
    if (hit && t >= hit) { next.push([hit, limit]); break; }
    next.push([t, v]);
  }
  const stop = next.at(-1)[0];
  return { u, name: u.name, since: u.since_ms, blocks: refusedBy(u).filter(b => b.why === "limit_" + span), ...look(u.name), limit, now, used, past, next, hit, end, stop,
    at: t => t < past[0][0] || t > stop ? null : t <= now ? valueAt(past, t) : valueAt(next, t) };
}
// The most a limit counted in a past time, and when. A plugin from before the peaks were sent
// only says what it counted at the end of each step, so then it is about that much.
function peakOf(p, h, span) {
  const sent = p["peak_" + span], used = p["used_" + span];
  if (sent) return { at: [sent[0] * 1000, sent[1]], about: false };
  const most = Math.max(...used);
  // The end isn't part of the time shown, and at midnight it has the next day's date.
  return { at: [Math.min((h.from + (used.indexOf(most) + 1) * h.step) * 1000, h.to * 1000 - 1), most], about: true };
}
// The limits someone reached in a past time, [[limit, when]].
const reachedIn = (p, h) => ["5h", "7d"].filter(span => p["limit_" + span] > 0 && p["used_" + span]).map(span => [span, peakOf(p, h, span)])
  .filter(([span, { at }]) => at[1] >= p["limit_" + span]).map(([span, { at, about }]) => [span, moment(at[0], brief, "Reached the " + LIMIT_NAME[span], { est: about })]);
// One person's line in a past time: what the limit counted at the end of each step, and at its peak.
function pastLine(p, h, span) {
  const used = p["used_" + span], from = h.from * 1000, step = h.step * 1000, since = p.since * 1000, end = h.to * 1000;
  const first = Math.max(from, since), { at: peak, about } = peakOf(p, h, span);
  const past = [[first, peak[0] <= first ? peak[1] : since > from ? 0 : used[0]], ...used.map((v, i) => [Math.min(from + (i + 1) * step, end), v]).filter(([t]) => t > first && t !== peak[0]), ...(peak[0] > first ? [peak] : [])].sort(([a], [b]) => a - b);
  // The most it counted from a up to b, for the table.
  const inside = span === "5h" && p.most_5h || used.map((v, i) => Math.max(v, i ? used[i - 1] : 0));
  const most = (a, b) => b <= first ? null : Math.max(...inside.filter((v, i) => from + i * step >= a && from + i * step < b), a <= peak[0] && peak[0] < b ? peak[1] : 0);
  return { name: p.name, since, refused: refusedBy(p), blocks: refusedBy(p).filter(b => b.why === "limit_" + span), ...look(p.name), limit: p["limit_" + span] || 0, past, next: [], hit: 0, peak, about, most, reached: reachedIn(p, h), at: t => t < first || t > end ? null : valueAt(past, t) };
}
// How high it got and when, in words.
const peakAt = l => moment(l.peak[0], brief, "The highest use in this time", { est: l.about });
const highest = l => (l.about ? "about " : "") + dollars(l.peak[1]);
const peakText = (l, pct) => ["highest " + (pct ? (l.about ? "about " : "") + Math.round(l.peak[1] / l.limit * 100) + "%" : highest(l)) + ", ", peakAt(l)];
// Says which limits someone reached. When is left out where the numbers beside it say so.
const reachedText = (l, shown) => l.reached.map(([span, when]) => el("span", { className: "status bad" }, el("span", {}, "Reached the " + span + " limit", ...(span === shown ? [] : [" ", when]))));
// The same in words, as a list of texts and moments.
function burnText(l, span) {
  if (l.u.blocked_until) return freeSoon(l.u, span);
  if (l.hit) return [projected(l.hit, span, (t, now) => "reaches the limit " + (span === "7d" ? "" : "around ") + brief(t, now))];
  const last = l.next.at(-1)[1];
  return [(l.limit ? Math.round(last / l.limit * 100) + "%" : dollars(last)) + " ",
    moment(l.end, () => span === "7d" ? "in 7 days" : "in 5 hours", "This projection ends"), " at this pace"];
}
// How much of the limit that stops someone is free a while after their first request fits
// again: an hour for the 5-hour limit, a day for the 7-day one. It names the limit when the
// numbers beside it are about the other one.
function freeSoon(u, shown) {
  const span = u.limit_5h > 0 && u.spend_5h >= u.limit_5h ? "5h" : "7d", l = burnLine(u, span);
  const at = ms(u.blocked_until) + (span === "5h" ? HOUR : DAY), free = l.limit - (l.at(at) ?? l.limit);
  return free > 0 ? [moment(at, (t, now) => dollars(Math.min(free, l.limit)) + (span === shown ? "" : " of the " + span + " limit") + " free by " + brief(t, now), "Free again without new use")]
    : [until(u.blocked_until, "at limit", "was at limit")];
}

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
// The ticks of a time axis, [[time, label]]: the start of each day, with its date, or round
// hours on a chart of a few days, as close as their labels allow. The first date and the
// first one in a month name the month, and on a month's axis all do.
function timeTicks(x0, x1, width) {
  const day = width * DAY / (x1 - x0), step = x1 - x0 < 4 * DAY && [10, 15, 30, 60, 120, 180, 240, 360, 720].find(m => day * m / 1440 >= 66);
  const every = step ? 1 : [1, 2, 3, 5, 7, 14].find(n => n * day >= 50) || 30;
  let month = null;
  const dated = t => {
    const m = new Date(t).getMonth(), named = m !== month || x1 - x0 > 16 * DAY;
    month = m;
    return [t, named ? shortDay(t) : dayName(t) + " " + new Date(t).getDate()];
  };
  if (!step) return dayTicks(x0, x1).filter((t, i) => i % every === 0).map(dated);
  return hourTicks(x0, x1, step).map(t => t === midnight(t) ? dated(t) : [t, hhmm(t)]);
}

// The first letter of each name, or as many as it takes to tell them apart.
const initials = names => names.map(n => [1, 2, 3].map(k => n.slice(0, k)).find(s => !names.some(o => o !== n && o.toLowerCase().startsWith(s.toLowerCase()))) || n.slice(0, 3));

// What the lines ahead of now assume. Someone at a limit can't use anything.
const goingOn = lines => lines.every(l => l.u?.blocked_until) ? "without new use" : "at this pace";
// The lines of a stretch of time. now is where the past ends, or null when all of it is past.
function burnChart(lines, span, pct, full, now) {
  const scale = (l, v) => pct ? v / l.limit * 100 : v, format = (l, v) => pct ? Math.round(v / l.limit * 100) + "%" : dollars(v);
  const limits = lines.map(l => l.limit).filter(v => v), same = limits.length === lines.length && limits.every(v => v === limits[0]) ? limits[0] : 0;
  const peak = Math.max(0, ...lines.flatMap(l => [...l.past, ...l.next].map(p => scale(l, p[1])))), alone = lines.length === 1;
  // Use above a limit raises the top. Percents have a little room above 100.
  const top = pct ? peak <= 108 ? 112 : chartMax(peak * 1.03, true) : chartMax(Math.max(peak, ...limits) || 1, true) * (same ? 1.04 : 1);
  const limitY = pct ? 100 : same, every = pct ? top <= 200 ? 50 : top <= 500 ? 100 : top / 5 : (same || top) / 2;
  const short = initials(lines.map(l => l.name)), picked = () => lines.some(l => l.name === ui.pick) ? ui.pick : "";
  const value = (l, t) => { const v = l.at(t); return v === null ? l.hit && t > l.hit ? "At limit" : "No data" : format(l, v); };
  let marks = [], hovered = "";
  function focusLine(name) {
    hovered = name;
    const k = name || picked();
    for (const m of marks) m.node.setAttribute("opacity", m.only ? (k ? k === m.name : alone) ? m.only : 0 : !k || k === m.name ? 1 : .16);
  }
  const fig = timeChart({ name: "burn", full, height: 300, least: 30 * MIN,
    frame: W => ({ L: pct ? 38 : 46, R: alone ? 14 : W >= 520 ? 96 : 30, T: 20, B: 24 }),
    about: (now === null ? "What the " + LIMIT_NAME[span] + " counted" : span === "7d" ? "Use at API prices over the last 7 days and the next 7" : "Rolling 5-hour use at API prices over the last 24 hours and the next 5") + ". " +
      lines.map(l => l.name + ": " + (now === null ? words(peakText(l, pct), serverNow()) : format(l, l.used) + " now, " + words(burnText(l, span), serverNow()))).join(". ") + ". Arrow keys read the values.",
    paint: on => {
      const { root, X, x0, x1, W, L, R, T, bottom } = on, Y = v => T + (1 - Math.min(top, v) / top) * (bottom - T);
      const clip = svg("clipPath", { id: "burn-plot" }, svg("rect", { x: L, y: 0, width: W - L - R, height: bottom + 24 })), plot = svg("g", { "clip-path": "url(#burn-plot)" });
      root.append(clip);
      const band = (from, to, color, opacity) => root.append(svg("rect", { x: L, y: Y(to), width: W - L - R, height: Y(from) - Y(to), fill: color, opacity }));
      if (limitY) {
        band(limitY * .8, limitY, "#fbb315", .1);
        band(limitY, top, "#dc3c3d", .14);
      }
      if (now !== null && now < x1) root.append(svg("rect", { x: Math.max(L, X(now)), y: T, width: X(x1) - Math.max(L, X(now)), height: bottom - T, fill: "var(--muted)", opacity: .07 }));
      for (let v = 0; v <= top * 1.001; v += every) {
        root.append(rule(v && v === limitY ? "limit" : "grid", L, Y(v), W - R, Y(v)), label(L - 7, Y(v) + 4, pct ? v + "%" : "$" + tickValue(v), "", "end"));
      }
      timeAxis(on);
      // Everyone's time before the first request.
      const began = lines.map(l => l.since).filter(s => s !== 0);
      noData(on, began.length ? Math.min(...began) : 0, now ?? x1);
      root.append(plot);
      // An even pace spends exactly the limit over the 7 days.
      if (now !== null && span === "7d" && limitY > 0) plot.append(rule("even", X(full[0]), Y(0), X(now), Y(limitY)));
      if (now !== null && now >= x0 && now <= x1) root.append(rule("nowline", X(now), T, X(now), bottom), label(Math.max(nowHalf(), Math.min(W - nowHalf(), X(now))), 13, nowText(), "now", "middle"));
      marks = [];
      // only is the opacity of something that shows for one person at a time.
      const mark = (l, node, only) => { marks.push({ name: l.name, node, only }); return node; };
      const path = (l, pts) => pts.map(([t, v], i) => (i ? "L" : "M") + X(t).toFixed(1) + " " + Y(scale(l, v)).toFixed(1)).join("");
      // After the eighth person the colors start again, and the dots become squares.
      const dot = (l, t, v, color = l.color, r = 4.5) => svg("rect", { class: "dot", x: X(t) - r, y: Y(scale(l, v)) - r, width: 2 * r, height: 2 * r, rx: l.again ? 1 : r, fill: color });
      const names = [];
      lines.forEach((l, i) => {
        const line = { stroke: l.color, "stroke-opacity": fade(l.again) }, end = l.next.at(-1) || l.past.at(-1);
        plot.append(mark(l, svg("path", { d: path(l, l.past) + "L" + X(l.past.at(-1)[0]).toFixed(1) + " " + Y(0) + "L" + X(l.past[0][0]).toFixed(1) + " " + Y(0) + "Z", fill: l.color }), .1),
          mark(l, svg("path", { class: "ln", d: path(l, l.past), ...line })));
        // Red where the limit refused requests.
        for (const [from, until] of l.blocks.flatMap(b => b.full)) {
          const last = l.past.at(-1)[0], a = Math.max(from, l.past[0][0]), z = Math.max(a, Math.min(until, last));
          if (a > last || until < l.past[0][0]) continue;
          plot.append(mark(l, svg("path", { class: "ln stopped", d: path(l, [[a, valueAt(l.past, a)], ...l.past.filter(([t]) => t > a && t < z), [z, valueAt(l.past, z)]]) })));
        }
        if (l.next.length) plot.append(mark(l, svg("path", { class: "ln dash", d: path(l, l.next), ...line })));
        plot.append(mark(l, dot(l, ...(l.peak || l.past.at(-1)))));
        if (l.hit) plot.append(mark(l, dot(l, l.hit, l.limit, "var(--bad)")));
        // With different limits, everyone has a short line at theirs, and one person's goes all the way.
        if (!limitY && l.limit) {
          root.append(mark(l, rule("limit own", W - R - 12, Y(l.limit), W - R, Y(l.limit))),
            mark(l, svg("g", {}, rule("limit", L, Y(l.limit), W - R, Y(l.limit)), label(L + 6, Y(l.limit) - 5, l.name + "'s limit, " + usdLimit(l.limit), "name")), 1));
        }
        if (!alone && end[0] >= x0 && end[0] <= x1) names.push({ l, x: X(end[0]) + 9, y: Y(scale(l, end[1])) + 4, words: W >= 520 ? l.name.length > 13 ? l.name.slice(0, 12) + "\u2026" : l.name : short[i] });
      });
      // Names sit where their lines end. One that would cover another moves down, and up
      // again from the bottom.
      const width = n => n.words.length * 7, placed = [];
      for (const n of names.sort((a, b) => a.y - b.y)) {
        for (const p of placed) if (n.x < p.x + width(p) + 6 && p.x < n.x + width(n) + 6 && n.y < p.y + 13) n.y = p.y + 13;
        placed.push(n);
      }
      for (let i = placed.length - 1, floor = bottom + 4; i >= 0; i--) {
        placed[i].y = Math.min(placed[i].y, floor);
        if (placed.slice(0, i).some(p => p.x < placed[i].x + width(placed[i]) + 6 && placed[i].x < p.x + width(p) + 6)) floor = placed[i].y - 13;
      }
      for (const n of placed) root.append(mark(n.l, label(n.x, n.y, n.words, "name")));
      focusLine(hovered);

      const step = [MIN, 5 * MIN, 10 * MIN, 30 * MIN, HOUR].find(s => (x1 - x0) / s <= 400) || HOUR, inside = t => Math.max(x0, Math.min(x1, t));
      const events = [now, ...lines.flatMap(l => [l.hit, l.peak?.[0]])].filter(t => t);
      return {
        start: inside(now ?? x1),
        snap: t => inside(events.find(m => Math.abs(X(m) - X(t)) < 5) ?? Math.round(t / step) * step),
        step: (t, by) => inside((Math.round(t / step) + by) * step),
        read: t => {
          const ahead = now !== null && t > now + MIN, rows = lines.map(l => ({ l, v: l.at(t) }));
          // In the order of the lines at this moment, so a row is found at a glance.
          rows.sort((a, b) => (b.v === null ? -1 : scale(b.l, b.v)) - (a.v === null ? -1 : scale(a.l, a.v)));
          const stop = (l, t) => { const b = ahead ? null : l.blocks.find(b => b.full.some(([a, z]) => a <= t && t < z)); return b ? " blocked " + blockEnds(b) : ""; };
          const off = now !== null && !lost && Math.abs(t - now) < MIN ? "now" : away(t, serverNow()) + (ahead ? ", " + goingOn(lines) : ""), k = picked();
          return {
            text: [exact(t), off, ...rows.map(({ l, v }) => l.name + " " + value(l, t) + (pct && v !== null ? ", " + dollars(v) : "") + stop(l, t))].join(", "),
            tip: [...tipHead(exact(t), off), ...rows.map(({ l, v }) => {
              const i = el("i", { className: "swatch" + (ahead ? " dash" : "") });
              i.setAttribute("style", "--k:" + l.color + ";opacity:" + fade(l.again));
              return el("div", { className: k === l.name ? "me" : "" }, i, el("b", {}, value(l, t)), el("span", {}, (pct && v !== null ? dollars(v) + " " : "") + (alone ? "" : l.name) + stop(l, t)));
            })],
            marks: [rule("cross", X(t), T, X(t), bottom), ...rows.filter(r => r.v !== null).map(({ l, v }) => dot(l, t, v))],
          };
        },
      };
    } });
  // An even pace needs one limit for everyone.
  return { fig, focusLine, even: now !== null && span === "7d" && limitY > 0 };
}

// The same as a table. now has a row of its own, and the table opens there. In a past time each
// row has the highest since the row above, because a peak is over long before the next row.
// For 7 days that is the highest at the full hours, so it says about.
function burnTable(lines, span, pct, full, now) {
  const every = now === null ? full[1] - full[0] <= 2 * DAY ? full[1] - full[0] <= 6 * HOUR ? 30 : 60 : full[1] - full[0] <= 8 * DAY ? 360 : 1440 : span === "7d" ? 720 : 60;
  const times = [...hourTicks(...full, every).filter(t => now === null || Math.abs(t - now) >= MIN), ...(now === null ? [] : [now])].sort((a, b) => a - b);
  const cell = (l, v, t) => v === null ? (l.hit && t > l.hit ? "At limit" : "No data") : pct ? Math.round(v / l.limit * 100) + "%" : dollars(v);
  if (now === null) {
    const ends = [...new Set([...times.filter(t => t > full[0]), full[1]])];
    const rows = ends.map((to, i) => ({ from: i ? ends[i - 1] : full[0], to }));
    return tableOf((span === "7d" || lines.some(l => l.about) ? "About the highest" : "Highest") + " since the row above", lines, rows.map(b => el("tr", {}, el("td", {}, stretch(b, { now: Infinity })), ...lines.map(l => el("td", {}, cell(l, l.most(b.from, b.to), b.from))))));
  }
  return tableOf("Time", lines, times.map(t => el("tr", { className: t === now ? "now" : "" },
    el("td", {}, ...(t === now ? [el("span", { className: "nowrow" }, nowRow())] : []), longWhen(t) + (t > now ? " (" + goingOn(lines) + ")" : "")), ...lines.map(l => el("td", {}, cell(l, l.at(t), t))))));
}
function tableOf(first, lines, rows) {
  return el("div", { className: "tc-table", tabIndex: 0, fk: "table", onscroll: e => { ui.tableTop = e.currentTarget.scrollTop; } }, el("table", {},
    el("thead", {}, el("tr", {}, el("th", {}, first), ...lines.map(l => el("th", {}, l.name)))), el("tbody", {}, ...rows)));
}

// Rebuilding the row of cards would send it back to the first person, and the table to its
// first row. Both need the page's layout, so this runs once everything is on the page:
// laying out half a page cuts its scroll position off.
let burnRow = null, burnRows = null;
function keepScroll() {
  if (burnRow) burnRow.scrollLeft = ui.scroll;
  if (burnRows) burnRows.scrollTop = ui.tableTop ?? (burnRows.querySelector(".now")?.offsetTop || 0) - 60;
}
const burnToggle = (field, value, words, about, draw) => {
  const b = el("button", { type: "button", textContent: words, title: about, ariaLabel: about, fk: field + ":" + value,
    onclick: () => { if (field === "limit") { delete ui.zoom.burn; delete ui.pin.burn; } ui.tableTop = null; ui[field] = value; remember(); draw(); } });
  b.setAttribute("aria-pressed", String(ui[field] === value));
  return b;
};
const ABOUT_BURN = "Each line adds up what counts toward a person's limit. The dashed part goes on at their current pace. For someone at a limit it shows what comes back while they use nothing. Drag across the chart to zoom in, and double-click to zoom out.";
const ABOUT_PAST = "Each line is what a limit counted at that moment, against the limit of today. The dot is where it was highest, and a red part is a time the limit blocked them. Drag across the chart to zoom in, and double-click to zoom out.";
// h is the answer about a past time. Without it the burn-up is about now.
function burnUp(users, h) {
  const section = part("burn", el("section", { className: "burn" }));
  const draw = () => rebuild(section, () => {
    const span = ui.limit, active = users.filter(u => h ? u["used_" + span]?.some(v => v > 0) : !u.disabled && u.costs_1h && u.rolling_5h);
    const limited = active.filter(u => u["limit_" + span] > 0), pct = ui.unit === "pct" && limited.length > 0;
    const shown = pct ? limited : active, again = () => { draw(); keepScroll(); };
    const controls = el("div", { className: "controls" });
    if (shown.length) controls.append(el("button", { type: "button", className: "slim", fk: "chart or table", textContent: ui.table ? "Chart" : "Table", onclick: () => { ui.table = !ui.table; again(); } }));
    if (limited.length) controls.append(el("div", { className: "period" }, burnToggle("unit", "pct", "%", "Percent of each limit", again), burnToggle("unit", "usd", "$", "Dollars", again)));
    controls.append(el("div", { className: "period" }, burnToggle("limit", "5h", "5h", "5-hour limit", again), burnToggle("limit", "7d", "7d", "7-day limit", again)));
    const head = el("div", { className: "heading" }, el("div", { className: "titled" }, el("h2", {}, "Burn-up"), about("the burn-up", h ? ABOUT_PAST : ABOUT_BURN)), controls);
    burnRow = burnRows = null;
    if (!shown.length) return section.replaceChildren(head, el("div", { className: "empty" }, !h ? "Nobody has an active key."
      : span === "7d" && users.length && !users[0].used_7d ? "The 7-day limit has no history without a SQLite library." : "Nothing counted toward the " + LIMIT_NAME[span] + " in this time."));
    // Whoever is at a limit or reaches one first comes first, and in a past time whoever
    // reached one. The rest keep their order.
    const due = u => u.blocked_until ? 0 : firstLimit(u)?.at || Infinity;
    const lines = h ? shown.map(p => pastLine(p, h, span)).sort((a, b) => !!b.reached.length - !!a.reached.length) : shown.map(u => [due(u), u]).sort(([a], [b]) => a === b ? 0 : a - b).map(([, u]) => burnLine(u, span));
    const now = h ? null : lines[0].now, full = h ? [h.from * 1000, h.to * 1000] : [now - (span === "7d" ? 7 * DAY : DAY), lines[0].end], one = lines.length === 1;
    const chart = ui.table ? null : burnChart(lines, span, pct, full, now);
    burnRows = chart ? null : burnTable(lines, span, pct, full, now);
    const key = (cls, style, ...words) => { const i = el("i", { className: cls }); i.setAttribute("style", style); return el("span", {}, i, el("span", {}, ...words)); };
    const keys = h ? el("div", { className: "keys" }, key("swatch", "--k:var(--text)", "Counted by the " + LIMIT_NAME[span] + ", at API prices"),
      ...(lines.some(l => l.limit) ? [key("swatch dash", "--k:var(--bad)", "Limit of today")] : [])) : el("div", { className: "keys" },
      key("swatch", "--k:var(--text)", ...(span === "7d" ? ["Used since ", counted("7 days ago", span), ", at API prices"] : ["Used in the 5 hours before, at API prices"])),
      key("swatch dash", "--k:var(--text)", ...(goingOn(lines) === "without new use" ? ["Without new use"] : ["At the pace of ", span === "7d" ? period("the last 24 hours", DAY, "Their use sets the pace") : period("the last hour", HOUR, "Their use sets the pace")])));
    if (chart && lines.some(l => l.blocks.some(b => reaches(b, full[0], now ?? full[1])))) keys.append(key("swatch", "--k:var(--bad)", "Blocked"));
    if (chart?.even) keys.append(key("swatch dash", "--k:var(--muted);border-top-style:dotted", "Even pace"));
    // Every limit that blocked someone, with its name if the numbers beside it are about another one.
    const stopped = l => Object.entries(DOLLAR_LIMIT).flatMap(([why, name]) => refusedNote(l.refused, [why], full[0], Math.min(full[1], h.now * 1000), { by: why === "limit_" + span ? "" : name + ": " }));
    const left = el("div", {}, chart ? chart.fig : burnRows);
    if (one && h) left.prepend(el("p", { className: "hint" }, el("b", {}, lines[0].name), " highest ", highest(lines[0]) + cap(lines[0].limit) + ", ", peakAt(lines[0]), ...reachedText(lines[0], span)), ...stopped(lines[0]));
    else if (one) left.prepend(el("p", { className: "hint" }, el("b", {}, lines[0].name), " " + dollars(lines[0].used) + cap(lines[0].limit) + ", ", ...burnText(lines[0], span)));
    if (chart) left.append(keys);
    const panel = el("div", { className: "panel" }, left);
    if (!one) panel.append(cardsOf(lines.map(l => {
      if (h) return { l, bar: l.limit && [l.peak[1] / l.limit, 0], status: reachedText(l, span),
        text: ["Highest ", el("b", {}, highest(l)), l.limit ? cap(l.limit) : "", el("span", { className: "at" }, peakAt(l)), ...stopped(l)] };
      const last = l.next.at(-1)[1];
      return { l, bar: l.limit && [l.used / l.limit, l.u.blocked_until ? 0 : last / l.limit], status: userStatus(l.u),
        text: [el("b", {}, dollars(l.used)), cap(l.limit), ", ", ...burnText(l, span)] };
    }), chart));
    const out = users.filter(u => !shown.includes(u));
    // Someone without this limit can still have been stopped by the other one.
    const reached = u => h ? reachedIn(u, h).map(([span]) => ", reached the " + span + " limit").join("") : "";
    if (out.length) panel.append(el("p", { className: "idle" }, "Not shown: " + out.map(u => u.name + reached(u) + (h ? !active.includes(u) ? " (no use)" : u.listed ? " (no " + LIMIT_NAME[span] + ")" : " (removed)" : u.disabled ? " (disabled)" : " (no " + LIMIT_NAME[span] + ")")).join(", ") + "."));
    section.replaceChildren(head, panel);
  });
  draw();
  return section;
}
// A card for each line. A click brings the line forward.
function cardsOf(cards, chart) {
  burnRow = el("div", { className: "picks", onscroll: e => { ui.scroll = e.currentTarget.scrollLeft; } }, ...cards.map(({ l, bar, status, text }) => {
    const fill = (cls, part) => { const i = el("i", { className: cls }); i.style.width = Math.min(100, part * 100) + "%"; return i; };
    const b = el("button", { type: "button", className: "pick", fk: "pick:" + l.name },
      el("span", { className: "who" }, el("i", { className: "swatch" }), l.name, ...listed(status)),
      ...(bar ? [el("span", { className: "bar" }, fill("next", bar[1]), fill("", bar[0]))] : []),
      el("span", { className: "small" }, ...text));
    b.setAttribute("style", "--k:" + l.color);
    b.setAttribute("aria-pressed", String(ui.pick === l.name));
    b.onclick = () => {
      ui.pick = ui.pick === l.name ? "" : l.name;
      [...burnRow.children].forEach((c, i) => c.setAttribute("aria-pressed", String(ui.pick === cards[i].l.name)));
      chart?.focusLine("");
    };
    b.onpointerenter = () => chart?.focusLine(l.name);
    b.onpointerleave = () => chart?.focusLine("");
    return b;
  }));
  return burnRow;
}

// Elements that can have the focus have a name, fk. A redraw makes new ones, and the one the
// keyboard was on hands the focus to its new copy.
const FOCUSABLE = "button, select, input, summary, [tabindex]";
let rebuilding = false;
const named = (root, fk) => (fk && [...root.querySelectorAll(FOCUSABLE)].find(e => e.fk === fk)) || null;
function rebuild(root, build) {
  const times = () => [...root.querySelectorAll(".when")], had = document.activeElement, nth = times().indexOf(had), y = window.scrollY;
  const ringed = had?.matches(":focus-visible") && [...root.querySelectorAll(FOCUSABLE)].includes(had);
  rebuilding = true;
  try { build(); } finally { rebuilding = false; }
  // Chromium lays the page out when the focused element goes, while the page is short.
  if (window.scrollY !== y) window.scrollTo(0, y);
  const next = !ringed ? null : nth >= 0 ? times()[nth] : named(root, had.fk);
  if (next && next !== had) next.focus({ preventScroll: true });
  else if (ringed && !next) nameButton.focus({ preventScroll: true });
  if (hinted && hinted.isConnected === false) closeHint();
}

// The totals, the chart and the shares of the time shown. h is the history route's answer.
function overview(users, h) {
  const past = win.end !== null, view = ui.person ? users.filter(u => u.name === ui.person) : users, personal = !admin || !!ui.person, name = personal ? view[0].name : "";
  const use = h ? useOf(h, name) : !past && !(DAYS[win.span] > 1) && view[0]?.series?.length ? lastDay(view, win.span) : null;
  const chart = use ? useChart(use, name) : el("div", { className: "use" }, missed && (past || view.length) ? couldnt(windowName(win, serverNow(), true).replace(/^L/, "the l"))
    : el("div", { className: "empty" }, view[0]?.series?.length ? "Loading..." : "No usage history yet."));
  const panel = part("overview", el("section", { className: "overview" + (past && !use ? " bare" : "") }, ...(!past ? [totals(view, personal, use, h)] : use ? [pastTotals(use)] : []), chart, ...(use ? shares(use, personal) : [])));
  const paid = h && !personal ? monthSubscriptions(h) : [];
  return el("section", {}, el("div", { className: "heading" }, el("h1", {}, !admin ? "Your usage" : ui.person ? ui.person + "'s usage" : "Team usage")), panel, ...(personal ? [] : paid.length || past ? paid : subscriptions()));
}
// Whose lines the burn-up has in a past time, in the order of the people list and with the
// limits of today. A kept answer can have older ones.
function pastPeople(h) {
  const at = p => { const i = everyone.indexOf(p.name); return i < 0 ? everyone.length : i; };
  const today = p => { const u = listedNow().find(u => u.name === p.name); return { ...p, listed: !!u, limit_5h: u?.limit_5h, limit_7d: u?.limit_7d }; };
  return h.people.filter(p => p.name && (!ui.person || p.name === ui.person)).map(today).sort((a, b) => at(a) - at(b));
}

// Until when someone is at a limit. Past that moment, without a new read, they aren't.
const until = (at, soon, past, what = "Below the limit again") => moment(at, (t, now) => (t > now ? soon : past) + " until " + brief(t, now), what);

// Fable's own state, or null when there is nothing to say: Fable is on and
// below 80% of both Fable limits. A disabled key says it all already.
function fableState(u) {
  if (u.disabled) return null;
  if (u.fable === false) return { cls: "off", text: "Fable off" };
  if (u.fable_blocked_until) return { cls: "bad", text: until(u.fable_blocked_until, "Fable at limit", "Fable was at limit", "Below the Fable limit again") };
  if (Math.max(pct(u.fable_spend_5h, u.fable_limit_5h), pct(u.fable_spend_7d, u.fable_limit_7d)) >= 80) return { cls: "warn", text: "Fable near limit" };
  return null;
}

// A Fable line under a dollar meter, when Fable is on and has a limit or spend.
const showFable = (u, field) => u.fable !== false && (u["fable_limit_" + field] > 0 || u["fable_spend_" + field] > 0);
function fableMeter(u, field, button) {
  const spend = u["fable_spend_" + field] || 0, limit = u["fable_limit_" + field];
  // The amount and its limit wrap together, never apart.
  return el("div", { className: "fable" }, "Fable ", el("span", { className: "amount" }, el("b", {}, usd(spend)),
    button ? el("span", {}, limit ? " " : " · ") : "", button || cap(limit)), progress(spend, limit));
}

// The first limit a person reaches at their current pace, or null. The plugin
// works out the 5h time. The 7d time is where their burn-up line meets the limit.
function firstLimit(u) {
  if (u.disabled || u.blocked_until) return null;
  const five = u.projected_5h_ms, week = u.limit_7d > 0 && u.costs_1h && u.rolling_5h ? burnLine(u, "7d").hit : 0;
  if (!five && !week) return null;
  const [at, limit] = five && !(week && week < five) ? [five, "5h"] : [week, "7d"];
  return { at, limit, text: projected(at, limit, (t, now) => limit + " limit around " + brief(t, now)) };
}

// off (disabled), bad (at a limit), warn (reaches a limit at this pace, or is
// at 80% or more of one) or ok.
function stateOf(u) {
  if (u.disabled) return { cls: "off", text: "Disabled" };
  if (u.blocked_until) return { cls: "bad", text: until(u.blocked_until, "At limit", "Was at limit") };
  const next = firstLimit(u);
  if (next) return { cls: "warn", text: next.text };
  if (Math.max(pct(u.spend_5h, u.limit_5h), pct(u.spend_7d, u.limit_7d)) >= 80) return { cls: "warn", text: "Near limit" };
  return { cls: "ok", text: "OK" };
}

function numInput(value, placeholder, whole) {
  const i = el("input", { type: "number", min: "0", step: whole ? "1" : "any", inputMode: whole ? "numeric" : "decimal", placeholder });
  if (value !== undefined && value !== null) i.value = value;
  return i;
}

// The limits, in the order the dialogs show them. The Fable limits count
// Fable spend only, which also counts toward the first two.
const LIMITS = [
  { field: "limit_5h", label: "5-hour limit ($)", dollars: true },
  { field: "limit_7d", label: "7-day limit ($)", dollars: true },
  { field: "max_concurrent", label: "Max running requests" },
  { field: "rpm", label: "Requests per minute" },
  { field: "fable_limit_5h", label: "Fable 5-hour limit ($)", dollars: true, fable: true },
  { field: "fable_limit_7d", label: "Fable 7-day limit ($)", dollars: true, fable: true },
];
// Not a limit, but the team defaults save it with them.
const SUBSCRIPTIONS = { field: "subscriptions_per_month", label: "Subscriptions ($ a month)", dollars: true };
const limitText = (v, dollars) => v > 0 ? (dollars ? usdLimit(v) : String(v)) : "no limit";
const valueOf = input => String(input.value ?? "").trim();

// A labelled box with an optional hint under it and room for an error.
let fieldIDs = 0;
function boxField(label, input, hint) {
  const id = "f" + ++fieldIDs, error = el("span", { className: "error", id: id + "-error" });
  const kids = [el("span", {}, label), input];
  if (hint) kids.push(el("span", { className: "help", id: id + "-help" }, hint));
  kids.push(error);
  input.setAttribute("aria-describedby", (hint ? id + "-help " : "") + id + "-error");
  return { input, error, node: el("label", {}, ...kids) };
}
const limitFields = (value, placeholder, hint) => LIMITS.map(l =>
  ({ ...l, ...boxField(l.label, numInput(value(l.field), placeholder, !l.dollars), hint(l)) }));
const values = fields => fields.map(f => valueOf(f.input)).join("|");
// Returns a function that lists the boxes edited since. Only those are saved,
// because the rest may have changed somewhere else after the page read them.
function edited(fields) {
  const was = fields.map(f => valueOf(f.input));
  return () => fields.filter((f, i) => valueOf(f.input) !== was[i]);
}
const checkbox = (label, checked, help) => {
  const input = el("input", { type: "checkbox", checked });
  return { input, node: el("label", { className: "check" }, input, el("span", {}, label, el("span", { className: "help" }, help))) };
};
// The limit boxes, then Fable's switch and its two limits.
const dialogBody = (fields, fable) => [
  el("div", { className: "fields" }, ...fields.filter(f => !f.fable).map(f => f.node)),
  el("div", { className: "fablebox" }, fable.node, el("div", { className: "fields" }, ...fields.filter(f => f.fable).map(f => f.node))),
];

// Marks each wrong box and focuses the first one. Empty is always allowed.
function checkFields(fields) {
  let first = null;
  for (const f of fields) {
    const v = valueOf(f.input), n = Number(v), whole = !f.dollars;
    const err = f.input.validity?.badInput ? "Enter a number."
      : v !== "" && (!Number.isFinite(n) || n < 0 || (whole && !Number.isInteger(n)))
        ? (whole ? "Enter a whole number, 0 or more." : "Enter an amount, 0 or more.") : "";
    f.error.textContent = err;
    f.input.setAttribute("aria-invalid", err ? "true" : "false");
    if (err && !first) first = f.input;
  }
  if (first) first.focus();
  return !first;
}

// Shows a form in the dialog. check() marks wrong fields, dirty() says whether
// anything changed, and save() returns true once saved, which closes the
// dialog. A failed save keeps the dialog open with what was typed. Cancel,
// Escape and the close button never save. A dialog with nothing to save sets
// cancel to false, and its submit button only closes it.
function openDialog({ from, title, intro, body, submit, check, dirty, save, focus, cancel: hasCancel = true }) {
  opener = from;
  changed = dirty;
  saving = false;
  alertBox = el("p", { className: "alert", role: "alert" });
  const x = el("button", { type: "button", className: "x", ariaLabel: "Close", title: "Close", textContent: "×", onclick: () => editor.close() });
  const cancel = hasCancel ? el("button", { type: "button", textContent: "Cancel", onclick: () => editor.close() }) : null;
  const ok = el("button", { className: "primary", textContent: submit });
  const fields = el("fieldset", {}, ...body);
  const form = el("form", { className: "dlg", noValidate: true },
    el("header", {}, el("h2", { id: "editor-title" }, title), x),
    ...(intro ? [el("p", { className: "hint" }, intro)] : []), fields, alertBox, el("footer", {}, ...(cancel ? [cancel] : []), ok));
  form.onsubmit = async e => {
    e.preventDefault();
    if (saving) return;
    alertBox.textContent = "";
    if (!check()) return;
    if (!dirty()) return editor.close();
    saving = true;
    const lock = on => {
      fields.disabled = x.disabled = ok.disabled = on;
      if (cancel) cancel.disabled = on;
      ok.textContent = on ? "Saving..." : submit;
    };
    lock(true);
    let saved = false;
    try { saved = await save(); } finally { saving = false; lock(false); }
    if (saved && editor.open) editor.close();
    else if (editor.open) ok.focus();
  };
  editor.replaceChildren(form);
  if (!editor.open) editor.showModal();
  focus.focus();
  focus.select?.();
  return form;
}

// The dialogs need the config, which comes after a copy is already on screen.
const haveConfig = () => !!cfg || !!msg("The plugin config isn't loaded yet. Try again in a moment.", "err");

// One person's own limits and whether their key works. An empty box follows the
// team default, so later changes to the defaults reach them. 0 means no limit.
function editPerson(name, at, from) {
  if (!haveConfig()) return;
  const conf = cfg.users.find(x => x.name === name);
  if (!conf) return msg(name + " is not in the config.", "err");
  const fields = limitFields(f => conf[f], "Team default", l => "Team default: " + limitText(cfg[l.field], l.dollars));
  const enabled = el("input", { type: "checkbox", checked: !conf.disabled });
  const teamFable = cfg.fable !== false;
  const fable = checkbox("Fable allowed", typeof conf.fable === "boolean" ? conf.fable : teamFable,
    "Team default: " + (teamFable ? "on" : "off") + ". Turn off to refuse their Fable requests. Other models still work.");
  const enabledStart = enabled.checked, fableStart = fable.input.checked;
  const start = values(fields) + enabledStart + fableStart, changes = edited(fields);
  const remove = el("button", { type: "button", className: "remove", textContent: "Remove person" });
  const access = el("div", { className: "access" }, el("label", { className: "check" }, enabled,
    el("span", {}, "Key enabled", el("span", { className: "help" }, "Turn off to block their requests and keep their settings."))), remove);
  const form = openDialog({
    from, title: "Edit " + name, submit: "Save",
    intro: "Leave a box empty to use the team default. 0 means no limit.",
    body: [...dialogBody(fields, fable), access],
    check: () => checkFields(fields),
    dirty: () => values(fields) + enabled.checked + fable.input.checked !== start,
    save: () => edit(name, c => {
      for (const f of changes()) setNum(c, f.field, valueOf(f.input));
      if (enabled.checked !== enabledStart) { if (enabled.checked) delete c.disabled; else c.disabled = true; }
      // Only a change sets Fable. Back on the team default, they follow it again.
      if (fable.input.checked !== fableStart) {
        if (fable.input.checked === teamFable) delete c.fable; else c.fable = fable.input.checked;
      }
    }),
    focus: (fields.find(f => f.field === at) || fields[0]).input,
  });
  remove.onclick = () => confirmRemove(name, form, remove);
}

// Removing asks inside the dialog. Back returns to the edits, still unsaved.
function confirmRemove(name, form, remove) {
  const draft = [...form.children], draftAlert = alertBox;
  alertBox = el("p", { className: "alert", role: "alert" });
  const back = el("button", { type: "button", textContent: "Back" });
  const yes = el("button", { type: "button", className: "danger", textContent: "Remove " + name });
  back.onclick = () => { form.replaceChildren(...draft); alertBox = draftAlert; remove.focus(); };
  yes.onclick = async () => {
    if (saving) return;
    saving = true;
    const lock = on => { back.disabled = yes.disabled = on; yes.textContent = on ? "Removing..." : "Remove " + name; };
    lock(true);
    let removed = false;
    try { removed = await removeUser(name); } finally { saving = false; lock(false); }
    if (removed && editor.open) { opener = "add"; editor.close(); }
  };
  form.replaceChildren(el("header", {}, el("h2", { id: "editor-title" }, "Remove " + name + "?")),
    el("p", {}, name + "'s key stops working. Adding them again makes a new key."), alertBox, el("footer", {}, back, yes));
  back.focus();
}

// The team defaults apply to everyone without their own limit. from is the
// button that opened them.
function editDefaults(from = "defaults") {
  if (!haveConfig()) return;
  const limits = limitFields(f => cfg[f], "No limit", () => "");
  // An older plugin doesn't know this setting, so it doesn't get the box.
  const paid = Number.isFinite(team.subscriptions_per_month)
    ? { ...SUBSCRIPTIONS, ...boxField(SUBSCRIPTIONS.label, numInput(cfg.subscriptions_per_month, "Not set"), "What the team pays for all its subscriptions together. The page compares it with use at API prices.") } : null;
  const fields = paid ? [...limits, paid] : limits;
  const fable = checkbox("Fable allowed", cfg.fable !== false, "For people without their own Fable setting.");
  const fableStart = fable.input.checked;
  const start = values(fields) + fableStart, changes = edited(fields);
  openDialog({
    from, title: "Team defaults", submit: "Save defaults",
    intro: "People without their own limit get these. Empty or 0 means no limit.",
    body: [...dialogBody(limits, fable), ...(paid ? [el("div", { className: "paidbox" }, paid.node)] : [])],
    check: () => checkFields(fields),
    dirty: () => values(fields) + fable.input.checked !== start,
    save: async () => {
      const saved = await saveDefaults(Object.fromEntries(changes().map(f => [f.field, valueOf(f.input)])),
        fable.input.checked === fableStart ? undefined : fable.input.checked);
      // Once there is a cost, the button that asked for it is gone.
      if (saved && !named($("#out"), opener)) opener = "defaults";
      return saved;
    },
    focus: (from === "subscriptions" && paid ? paid : fields[0]).input,
  });
}

function addPerson() {
  if (!haveConfig()) return;
  const name = boxField("Name", el("input", { type: "text", placeholder: "for example alice", autocapitalize: "off", autocomplete: "off", spellcheck: false }),
    "Letters, numbers, dot, dash, underscore or @.");
  openDialog({
    from: "add", title: "Add a person", submit: "Add person",
    intro: "This makes an API key for them and shows it, ready to copy.",
    body: [name.node],
    check: () => {
      const err = valueOf(name.input) ? "" : "Enter a name.";
      name.error.textContent = err;
      name.input.setAttribute("aria-invalid", err ? "true" : "false");
      if (err) name.input.focus();
      return !err;
    },
    dirty: () => valueOf(name.input) !== "",
    save: async () => {
      const added = await addUser(valueOf(name.input));
      if (added) opener = "newkey";
      return added;
    },
    focus: name.input,
  });
}

// A person's key, to send again later. The admin page already holds every key,
// because it reads and writes the whole plugin config.
function showKey(name, from) {
  if (!haveConfig()) return;
  const conf = cfg.users.find(x => x.name === name);
  if (!conf) return msg(name + " is not in the config.", "err");
  const box = keyBox(name, conf.key);
  const off = conf.disabled
    ? [el("p", { className: "hint warn" }, name + "'s key is turned off, so it won't work until you turn it on in Edit.")] : [];
  openDialog({
    from, title: "API key for " + name, submit: "Done", cancel: false,
    body: [...off, box],
    check: () => true,
    dirty: () => false,
    save: async () => true,
    focus: box.querySelector("button"),
  });
}

function personRow(u, day, most) {
  const identity = el("div", { className: "identity" }, el("h3", {}, u.name), userStatus(u), ...fableStatus(u));
  if (u.models?.length) identity.append(el("div", { className: "models" }, "Models: " + u.models.join(", ")));
  identity.append(el("button", { type: "button", className: "link", fk: u.name + "|key", textContent: "API key", ariaHasPopup: "dialog",
    ariaLabel: "API key for " + u.name, onclick: () => showKey(u.name, u.name + "|key") }));
  function meter(label, spend, field, short, n) {
    const limit = u[field];
    const box = el("div", { className: "meter" }, el("span", { className: "mobile" }, counted(label, short)),
      el("b", {}, usd(spend)), el("span", {}, limit ? " " : " · "), limitButton(u, field, short), progress(spend, limit),
      el("span", { className: "mobile" }, requests(n)));
    box.append(...refusedLately(u, field));
    if (showFable(u, short)) box.append(fableMeter(u, short, limitButton(u, "fable_" + field, "Fable " + short)), ...refusedLately(u, "fable_" + field));
    return box;
  }
  const calls = el("div", { className: "metric calls" },
    count(u.requests_5h), el("span", {}, " / "), count(u.requests_7d));
  const live = el("div", { className: "metric" }, el("span", { className: "mobile" }, "Running "), running(u));
  if (u.rpm) live.append(el("div", { className: "models" }, "Max " + u.rpm + "/min"));
  live.append(...refusedLately(u, "rpm", "max_concurrent"));
  identity.append(...refusedLately(u, "models", "fable", "disabled"));
  const edit = el("button", { type: "button", className: "edit", fk: u.name + "|edit", textContent: "Edit", ariaLabel: "Edit " + u.name, ariaHasPopup: "dialog",
    onclick: () => editPerson(u.name, "limit_5h", u.name + "|edit") });
  return el("article", { className: "person" + (ui.person === u.name ? " picked" : "") },
    el("div", { className: "columns" }, identity, el("div", { className: "day" }, el("div", { className: "line" },
      el("span", { className: "mobile" }, clockDay(day)), el("strong", {}, dollars(day.people[0].cost))), rowChart(u.name, day, most)), pace(u),
      meter(LIMIT_NAME["5h"], u.spend_5h, "limit_5h", "5h", u.requests_5h),
      meter(LIMIT_NAME["7d"], u.spend_7d, "limit_7d", "7d", u.requests_7d), calls, live), edit);
}

// The limit in a person's row opens the dialog with that limit's box focused.
function limitButton(u, field, short) {
  const now = u[field] ? usdLimit(u[field]) : "no limit";
  return el("button", { type: "button", className: "limit", fk: u.name + "|" + field, textContent: u[field] ? "of " + now : now, ariaHasPopup: "dialog",
    title: "Change " + u.name + "'s limits", ariaLabel: "Change " + u.name + "'s " + short + " limit, now " + now,
    onclick: () => editPerson(u.name, field, u.name + "|" + field) });
}

function render(users, h, prices) {
  const out = $("#out"), newKey = $("#newkey"), past = win.end !== null, back = holdPlace();
  burnRow = burnRows = null;
  rebuild(out, () => {
    out.replaceChildren(overview(users, h));
    if (past) { if (h) out.append(burnUp(pastPeople(h), h)); }
    else if (users.length) out.append(burnUp(users));
    if (admin && !past) {
      peopleList(users);
      // A new person's key stays on screen. This moves the old box over, not a
      // copy, so its copy button keeps working.
      if (newKey) $("#newkey").replaceWith(newKey);
      out.append(...priceSection(prices));
    }
    keepScroll();
  });
  back();
}

function peopleList(users) {
  const out = $("#out");
  const flags = el("div", { className: "flags" });
  // The tooltip of a count says who, and when.
  const flag = (cls, words, who, line) => {
    if (!who.length) return;
    const f = el("span", { className: "status when " + cls }, who.length + " " + words);
    f.setAttribute("tabindex", 0);
    flags.append(hint(f, now => who.map(u => u.name + line(u, now))));
  };
  const on = at => (u, now) => { const t = ms(at(u)); return ", " + exact(t, now) + ", " + away(t, now); };
  const due = users.filter(u => firstLimit(u));
  flag("bad", "at limit", users.filter(u => !u.disabled && u.blocked_until), (u, now) => " until" + on(u => u.blocked_until)(u, now).slice(1));
  flag("warn", "will reach a limit", due, (u, now) => ": " + LIMIT_NAME[firstLimit(u).limit] + " about" + on(u => firstLimit(u).at)(u, now).slice(1));
  flag("warn", "near limit", users.filter(u => stateOf(u).cls === "warn" && !due.includes(u)), () => "");
  flag("bad", "at Fable limit", users.filter(u => fableState(u)?.cls === "bad"), (u, now) => " until" + on(u => u.fable_blocked_until)(u, now).slice(1));
  const defaults = el("button", { type: "button", fk: "defaults", textContent: "Defaults", ariaHasPopup: "dialog", onclick: () => editDefaults() });
  const add = el("button", { type: "button", className: "primary", fk: "add", textContent: "+ Add person", ariaHasPopup: "dialog", onclick: addPerson });
  out.append(el("div", { className: "heading" }, el("div", { className: "titled" }, el("h2", {}, "People", el("span", { className: "count" }, count(users.length))), ...(users[0]?.refused_since ? [aboutRefused(users[0].refused_since * 1000)] : [])), flags,
    el("div", { className: "btns" }, defaults, add)), el("div", { id: "newkey" }));
  if (!users.length) return out.append(el("div", { className: "empty" }, "Add a person to create their first key."));
  const days = users.map(u => lastDay([u], "day")), most = chartMax(Math.max(...days.map(d => d.people[0].cost)), true);
  const scale = el("div", { className: "line" }, clockDay(days[0]), el("span", {}, "$0 to $" + tickValue(most)));
  const labels = el("div", { className: "columns labels" }, "Person", scale, el("span", { className: "metric" }, "Current pace", aboutPace()),
    ...["5h", "7d"].map(limit => el("span", { className: "metric" }, counted(LIMIT_NAME[limit], limit))),
    el("span", { className: "metric calls" }, "Requests 5h / 7d"), el("span", { className: "metric" }, "Running"));
  out.append(part("people", el("div", { className: "people" }, labels, ...users.map((u, i) => personRow(u, days[i], most)))));
}

const perMillion = v => "$" + (Number.isInteger(v) ? String(v)
  : Math.abs(v * 100 - Math.round(v * 100)) < 1e-9 ? v.toFixed(2) : String(+v.toPrecision(3)));
const priceSource = { config: "Your config", app: "EasyCLIProxyAPI", "models.dev": "models.dev", "built-in": "Fair Share's table", fallback: "No price found" };
const dayAt = (t, now) => (sameDay(t, now) ? "today" : shortDay(t)) + " at " + hhmm(t);
// "14:32", or "Dec 22 at 14:32" for a copy from another day.
const whenRead = () => moment(readAt + drift, (t, now) => dayAt(t, now).replace("today at ", ""), "The page read these numbers");

// Where each model's price comes from, for models used in the last 7 days.
function priceSection(p) {
  if (!p || !Array.isArray(p.models)) return [];
  const dev = p.models_dev || {}, app = p.app || {};
  const box = el("div", { className: "card prices" });
  const notes = [];
  notes.push(...(!dev.enabled ? ["Downloading prices from models.dev is off."]
    : dev.synced_at ? ["Prices from models.dev, downloaded ", moment(dev.synced_at, dayAt, "The plugin downloaded these prices"), "."]
    : ["Prices from models.dev have not been downloaded yet."]));
  if (app.enabled) notes.push(...(!app.found ? [" EasyCLIProxyAPI's price table was not found on this computer."]
    : app.models ? [" EasyCLIProxyAPI's price table sets " + count(app.models) + (app.models === 1 ? " model" : " models"),
      ...(app.read_at ? [", read ", moment(app.read_at, dayAt, "The plugin read EasyCLIProxyAPI's prices")] : []), "."]
    : [" EasyCLIProxyAPI's price table is empty."]));
  box.append(el("p", { className: "hint" }, ...notes));
  if (dev.error) box.append(el("p", { className: "hint warn" }, "The last models.dev download failed: " + dev.error));
  if (app.error) box.append(el("p", { className: "hint warn" }, app.error));
  const missing = p.models.filter(m => m.source === "fallback").map(m => m.model);
  if (missing.length) box.append(el("p", { className: "hint warn" }, (missing.length === 1 ? "1 model has" : missing.length + " models have") +
    " no price and costs $1 input and $5 output per million tokens until models.dev lists it: " + missing.join(", ")));
  if (!p.models.length) box.append(el("p", { className: "hint" }, "No requests in ", counted("the last 7 days", "7d"), "."));
  for (const m of p.models) {
    box.append(el("div", { className: "price" }, el("b", {}, m.model),
      el("span", { className: m.source === "fallback" ? "warn" : "" }, priceSource[m.source] || m.source),
      el("span", {}, perMillion(m.input) + " in, " + perMillion(m.output) + " out, " +
        perMillion(m.cache_read) + " cache read, " + perMillion(m.cache_write) + " cache write")));
  }
  // Closed by default. Problems stay visible in the summary line.
  const problems = [];
  if (missing.length) problems.push(missing.length + " without a price");
  if (dev.error) problems.push("download failed");
  if (app.error) problems.push("app table unreadable");
  const n = p.models.length;
  const summary = el("summary", { fk: "prices" }, el("h2", {}, "Model prices"),
    el("span", { className: "count" }, count(n) + (n === 1 ? " model" : " models") + ", per million tokens"));
  if (problems.length) summary.append(el("span", { className: "warn" }, problems.join(", ")));
  const section = el("details", { className: "pricebox", open: pricesOpen }, summary, box);
  section.ontoggle = () => {
    pricesOpen = section.open;
    try { localStorage.setItem(PRICES_OPEN, pricesOpen ? "1" : "0"); } catch (e) {}
  };
  return [section];
}

function setNum(obj, field, value) {
  if (value === "" || value === null) delete obj[field]; else obj[field] = Number(value);
}

// The plugin rejects the whole config if a limit is negative or a count is not
// a whole number, so check before saving. Empty means "use the default".
function invalid(vals) {
  for (const l of [...LIMITS, SUBSCRIPTIONS]) {
    const v = vals[l.field], whole = !l.dollars;
    if (v === "" || v === null || v === undefined) continue;
    const n = Number(v);
    if (!Number.isFinite(n) || n < 0 || (whole && !Number.isInteger(n))) return l.label + " must be " + (whole ? "a whole number" : "a number") + ", 0 or more.";
  }
  return "";
}

async function put(next) {
  if (busy) { msg("The page is still loading or saving. Try again in a moment.", "err"); return false; }
  busy = true;
  try {
    const r = await api(CFG, { method: "PUT", headers: { "Content-Type": "application/json", ...(etag ? { "If-Match": etag } : {}) }, body: JSON.stringify(next) });
    if (r.status === 412 || r.status === 409) { await load(); msg("The config changed somewhere else. Try again with the latest settings.", "err"); return false; }
    answers.clear(); // they have the old limits
    if (!r.ok) { msg("Save failed: HTTP " + r.status + " " + (await r.text()).slice(0, 300), "err"); return false; }
    // Give the core's config file watcher time to reload the plugin.
    await new Promise(resolve => setTimeout(resolve, 1500));
    return !!(key && await load());
  } catch (e) {
    msg("Could not confirm the save. Refresh and check your changes.", "err");
    return false;
  } finally { busy = false; }
}

async function edit(name, change, done = "Saved " + name + ".") {
  const next = structuredClone(cfg);
  const u = next.users.find(x => x.name === name);
  if (!u) { msg(name + " is not in the config.", "err"); return false; }
  change(u);
  const saved = await put(next);
  if (saved) msg(done, "ok");
  return saved;
}

async function removeUser(name) {
  const next = structuredClone(cfg);
  next.users = next.users.filter(x => x.name !== name);
  const removed = await put(next);
  if (removed) msg(name + " removed.", "ok");
  return removed;
}

// vals holds a box's text for each limit field. A field it lacks stays as it is.
// Fable is on unless the config says false.
async function saveDefaults(vals, fableOn) {
  const err = invalid(vals);
  if (err) { msg(err, "err"); return false; }
  const next = structuredClone(cfg);
  for (const l of [...LIMITS, SUBSCRIPTIONS]) if (l.field in vals) setNum(next, l.field, vals[l.field]);
  if (fableOn === true) delete next.fable; else if (fableOn === false) next.fable = false;
  const saved = await put(next);
  if (saved) msg("Defaults saved.", "ok");
  return saved;
}

async function addUser(name) {
  if (!/^[A-Za-z0-9._@-]+$/.test(name)) { msg("Use letters, numbers, dot, dash, underscore or @ in the name.", "err"); return false; }
  if (cfg.users.some(x => x.name.toLowerCase() === name.toLowerCase())) { msg(name + " already exists.", "err"); return false; }
  const bytes = crypto.getRandomValues(new Uint8Array(24));
  const newKey = "sk-team-" + Array.from(bytes, b => b.toString(16).padStart(2, "0")).join("");
  const next = structuredClone(cfg);
  next.users.push({ name, key: newKey });
  if (!(await put(next))) return false;
  // The add dialog closes onto this card, so it can take focus.
  const card = el("div", { className: "card newkey", tabIndex: -1, fk: "newkey" },
    el("p", {}, "Added " + name + ". Send them this key. \"API key\" under their name shows it again."),
    keyBox(name, newKey));
  $("#newkey").replaceChildren(card);
  msg("");
  return true;
}

function copyButton(label, value, aria) {
  const b = el("button", { type: "button", className: "slim", textContent: label, ariaLabel: aria || label, title: aria || label });
  b.onclick = async () => {
    try { await navigator.clipboard.writeText(value); b.textContent = "Copied"; }
    catch (err) { b.textContent = "Copy failed, select the text"; }
    setTimeout(() => { b.textContent = label; }, 2000);
  };
  return b;
}
const keyBox = (name, k) => el("div", { className: "code" },
  el("div", { className: "ch" }, el("span", {}, "API key"), copyButton("Copy", k, "Copy " + name + "'s API key")), el("pre", {}, k));

// The folder of setup.sh and setup.ps1 at the tag of the running version. The
// page doesn't use it. Team installers such as BacAlt's read this exact line
// from the page to run the scripts that match the proxy, so keep its form.
const SCRIPTS = "{{scripts}}";

// The small tooltip shows at once on hover, on keyboard focus and on a tap. Leaving,
// Escape, scrolling and a tap elsewhere close it. The pointer can move onto it.
let keyed = false, tapped = null, finger = false;
const hintOf = e => e.target && e.target.closest ? e.target.closest("[data-hint]") : null;
function leaveHint() {
  clearTimeout(hintTimer);
  if (hinted && hintBy === "mouse") hintTimer = setTimeout(closeHint, 150);
}
document.addEventListener("pointermove", e => { mouseAt = spot(e); });
document.addEventListener("pointerover", e => {
  if (e.pointerType === "touch" || (hinted && hintBy === "key" && rests(e))) return;
  if (hintOf(e)) openHint(hintOf(e), "mouse");
  else if (e.target.closest && e.target.closest("#hint")) clearTimeout(hintTimer);
  else leaveHint();
});
document.documentElement.addEventListener("pointerleave", leaveHint);
document.addEventListener("pointerup", e => {
  if (e.pointerType !== "touch" || !tapped || hintOf(e) !== tapped) return;
  // A tap on a button does what it says. Its tooltip shows only if the button is off, or
  // has the exact ends of the time shown.
  if (tapped.closest("button") === tapped && tapped !== nameButton && tapped.getAttribute("aria-disabled") !== "true") return;
  if (hinted === tapped) closeHint(); else openHint(tapped, "tap");
});
$("#hint").addEventListener("click", () => { if (finger) closeHint(); });
// A button shows the times in it. With several, its tooltip has them all.
function timesIn(b) {
  const times = [...b.querySelectorAll("time")];
  if (times.length < 2) return times[0];
  b._hint = now => times.flatMap(t => t._hint(now));
  return b;
}
document.addEventListener("focusin", e => {
  const t = hintOf(e) || (e.target.closest("button") ? timesIn(e.target) : null);
  if (keyed && t) openHint(t, "key");
});
// After the chart's own handlers. A drag whose end nobody saw is over at the next press.
for (const type of ["pointerup", "pointercancel"]) document.addEventListener(type, dropped);
document.addEventListener("pointerdown", dropped, true);
document.addEventListener("focusout", () => { if (hinted && hintBy === "key") closeHint(); });
// Tab scrolls to the time it moves to, whose tooltip has to stay.
window.addEventListener("scroll", () => {
  // A redraw that scrolls to keep its place moves nothing under the pointer.
  const own = kept !== null && Math.abs(window.scrollY - kept) < 1, bar = $("#time");
  kept = null;
  if (hinted && !own) { if (hintBy === "key") showHint(); else closeHint(); }
  bar.classList.toggle("stuck", window.scrollY > 0 && bar.getBoundingClientRect().top <= (parseFloat(getComputedStyle(bar).top) || 0) + 1);
}, true);
window.addEventListener("resize", closeHint);
document.addEventListener("pointerdown", e => {
  const inside = sel => e.target && e.target.closest && e.target.closest(sel);
  keyed = false;
  finger = e.pointerType === "touch";
  tapped = hintOf(e);
  if (hinted && hinted !== tapped && !inside("#hint")) closeHint();
  // A tap outside a chart closes its tooltip.
  for (const box of $("#out").querySelectorAll(".tc-box")) if (inside(".tc-box") !== box) box.leave();
});
document.addEventListener("keydown", e => {
  keyed = true;
  if (e.key === "Escape") closeHint();
});

// The page starts here, when everything above is ready to draw a copy. An old
// copy is due, so tick reads.
let typed = null;
try { typed = JSON.parse(sessionStorage.getItem(TYPED)); } catch (e) {}
fromApp = appKey();
if (typed && typed.key) {
  if (!fromApp) forget();
  fromApp = "";
  key = typed.key; admin = !!typed.admin; known = true;
  $("#signin").hidden = true;
  load();
} else if (fromApp) {
  key = fromApp; admin = known = true;
  $("#signin").hidden = true;
  if (!showLast()) load(); else if (nextAt > Date.now()) load(false); else tick();
} else {
  forget();
  if (panelSeen) {
    $("#admin").checked = true;
    $("#key").placeholder = "Management key";
    msg("The Management Center shares its sign-in with this page only if \"Remember password\" was ticked when you signed in. " +
      "Sign out there and sign in again with it ticked, and this page opens as admin by itself. Or paste the management key here.");
  }
}
setInterval(tick, 1000);
document.addEventListener("visibilitychange", tick);
</script>
</body>
</html>
`
