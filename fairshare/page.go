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
    --c1: #257de0; --c2: #ee7fac; --c3: #6a4ce2; --c4: #00b894;
  }
  :root[data-theme=dark] {
    color-scheme: dark;
    --bg: #121316; --text: #eeeef1; --muted: #a2a6b2; --line: #2b2d34; --soft: #1b1c21; --edge: #393c46;
    --ink: #a49aff; --volume: #7e8cba; --ok: #4ec69b; --warn: #ecb35c; --bad: #ff8080;
    --c1: #338ced; --c2: #e24d8b; --c3: #9887ef; --c4: #00a888;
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
  :focus-visible, .charts:focus-within { outline: 2px solid var(--ink); outline-offset: 3px; }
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
  .overview { display: grid; grid-template-columns: minmax(218px, 24%) 1fr; }
  .totals { display: grid; align-content: space-between; gap: 16px; padding: 22px 24px; border-right: 1px solid var(--line); }
  .total strong { display: inline-block; font-weight: 600; font-size: 25px; letter-spacing: -.035em; }
  .total .bar { margin: 4px 0 6px; }
  .running { display: flex; align-items: baseline; gap: 6px; flex-wrap: wrap; border-top: 1px solid var(--line); padding-top: 13px; }
  .running b { font-size: 16px; }
  .running .status { margin-left: auto; }
  .models { font-size: 12px; color: var(--muted); width: 100%; }
  .charts { display: flex; flex-direction: column; justify-content: center; position: relative; min-width: 0; padding: 17px 22px 14px; font-size: 12px; color: var(--muted); }
  .charts b { color: var(--text); font-weight: 550; font-size: 13px; }
  .charts b::before, .overview .day b::before { content: ""; display: inline-block; width: 9px; height: 9px; border-radius: 2px; margin-right: 7px; background: var(--ink); }
  .charts .volume b::before, .overview .day .volume b::before { background: var(--volume); }
  .charts output { color: var(--text); }
  .plot { flex-grow: 2; height: 78px; position: relative; margin: 12px 0 16px 46px; }
  .plot.volume { flex-grow: 1; height: 54px; margin-bottom: 6px; }
  .tick { position: absolute; width: 100%; border-top: 1px dashed var(--line); }
  .tick span { white-space: nowrap; position: absolute; right: calc(100% + 9px); transform: translateY(-55%); }
  .plot svg { width: 100%; height: 100%; position: relative; display: block; color: var(--ink); }
  .volume svg { color: var(--volume); }
  .axis { display: flex; justify-content: space-between; margin-left: 46px; position: relative; height: 18px; }
  .axis span { position: absolute; transform: translateX(-50%); }
  .axis span:last-child { position: static; transform: none; margin-left: auto; }
  .cursor { position: absolute; inset-block: 0; border-left: 1px solid currentColor; }
  .inspect { position: absolute; inset: 0; width: 100%; height: 100%; margin: 0; opacity: 0; cursor: crosshair; touch-action: pan-y; }
  .quiet { position: absolute; inset: 0; display: grid; place-items: center; }

  .day { position: relative; min-width: 0; font-size: 12px; color: var(--muted); }
  .day .line { margin-bottom: 8px; }
  .day strong { font-weight: 600; font-size: 14px; color: var(--text); }
  .trace, .plots { cursor: crosshair; touch-action: pan-y; position: relative; }
  .trace { height: 48px; border-bottom: 1px solid var(--line); }
  .day .inspect { pointer-events: none; }
  .trace::after { content: ""; position: absolute; inset: 0 -5px; }
  .trace svg { position: relative; display: block; width: 100%; height: 100%; color: var(--ink); overflow: visible; }
  .trace.volume svg { color: var(--volume); }
  .trace:has(:focus-visible), .plots:has(:focus-visible) { outline: 2px solid var(--ink); outline-offset: 4px; }
  .hour { position: absolute; inset-block: 0; background: var(--ink); opacity: .16; border-inline: 1px solid var(--ink); min-width: 1px; }
  .day output { font-size: 12px; font-weight: 550; color: var(--ink); }
  .day .volume output { font-weight: 400; color: var(--text); }
  .day output:not([hidden]) + b { display: none; }
  @media (min-width: 741px) {
    .person .day output { position: absolute; z-index: 1; bottom: calc(100% + 3px); transform: translateX(-50%); padding: 4px 9px;
      white-space: nowrap; background: var(--text); color: var(--bg); border-radius: 5px; pointer-events: none; }
  }
  /* The same sizes as the 5h charts, so switching views keeps the layout. */
  .overview .day { display: flex; flex-direction: column; justify-content: center; padding: 20px 24px; }
  .overview .day .line { margin: 0; }
  .plots { display: flex; flex-direction: column; flex-grow: 1; }
  .overview .trace { flex-grow: 2; height: 78px; margin: 12px 0 16px 46px; }
  .overview .trace.volume { flex-grow: 1; height: 54px; margin-bottom: 0; }
  .overview .day .axis { margin-top: 6px; }
  .overview .day b { color: var(--text); font-weight: 550; font-size: 13px; }
  .overview .day strong { text-align: right; }
  .person .day { --gap: 12px; --amount: 64px; display: flex; gap: var(--gap); align-items: center; }
  .person .trace { flex: 1; }
  .person .day strong { font-size: 13px; font-weight: 550; display: block; text-align: right; }
  .person .day .line { flex: 0 0 var(--amount); justify-content: flex-end; order: 1; margin: 0; }
  .person .day .axis, .person .day b { display: none; }
  .labels .line { font-size: 12px; }
  .labels .line span { font-weight: 400; }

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
  .person h3 { font-weight: 580; font-size: 14px; margin-bottom: 3px; }
  .meter, .metric { font-size: 13px; text-align: right; }
  .labels .metric { font-size: inherit; }
  .meter span, .metric span { color: var(--muted); }
  .meter b { font-weight: 550; }
  .meter .limit { min-height: 0; padding: 0; border: 0; border-radius: 3px; background: none; color: var(--muted); font-size: inherit;
    font-weight: 400; text-decoration: underline dashed var(--edge); text-underline-offset: 3px; }
  .meter .limit:hover { background: none; color: var(--text); text-decoration-color: currentColor; }
  .identity .link { display: block; min-height: 0; margin-top: 5px; padding: 0; border: 0; border-radius: 3px; background: none; color: var(--muted);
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
  .split i { flex: 1 1 0; min-width: 2px; background: var(--k); }
  .parts { display: flex; flex-wrap: wrap; gap: 4px 16px; margin-top: 8px; font-size: 12px; color: var(--muted); }
  .parts span { display: inline-flex; align-items: center; gap: 6px; }
  .parts i { flex: none; width: 9px; height: 9px; border-radius: 2px; background: var(--k); }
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
  .tc-box { height: 300px; line-height: 0; border-radius: 6px; touch-action: pan-y; }
  .tc svg { display: block; cursor: crosshair; }
  .tc text { font-size: 11px; fill: var(--muted); }
  .tc .name { font-weight: 600; fill: var(--text); paint-order: stroke; stroke: var(--bg); stroke-width: 4px; stroke-linejoin: round; }
  .tc .now { font-weight: 600; fill: var(--text); }
  .tc .grid { stroke: var(--line); }
  .tc .limit { stroke: var(--bad); stroke-width: 1.5; stroke-dasharray: 6 4; }
  .tc .even { stroke: var(--muted); stroke-width: 1.25; stroke-dasharray: 2 4; }
  .tc .nowline { stroke: var(--text); opacity: .35; }
  .tc .ln { fill: none; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
  .tc .dash { stroke-dasharray: 5 4; }
  .tc .dot { stroke: var(--bg); stroke-width: 2; }
  .tc .cross { stroke: var(--text); opacity: .55; }
  .tc .brush { fill: var(--ink); fill-opacity: .13; stroke: var(--ink); stroke-opacity: .55; }
  .tc .unzoom { position: absolute; top: 0; right: 0; z-index: 2; }
  .tip { position: absolute; top: 24px; z-index: 3; pointer-events: none; padding: 8px 10px; border-radius: 7px; background: var(--text); color: var(--bg);
    font-size: 12px; line-height: 1.5; white-space: nowrap; box-shadow: 0 6px 22px #08101c38; }
  .tip div { display: flex; align-items: center; gap: 7px; }
  .tip span { opacity: .75; }
  .swatch { display: inline-block; flex: none; width: 16px; border-top: 3px solid var(--k); border-radius: 2px; }
  .swatch.dash { border-top-style: dashed; }
  .picks { display: grid; grid-template-columns: repeat(auto-fit, minmax(236px, 1fr)); gap: 8px; }
  .picks button { display: grid; flex: 1 0 236px; align-content: start; gap: 4px; white-space: normal; padding: 9px 12px; text-align: left; font-weight: 400; border-color: var(--line); border-radius: 8px; }
  .picks button:hover, .picks button[aria-pressed=true] { border-color: var(--k); }
  .picks button[aria-pressed=true] { box-shadow: 0 0 0 1px var(--k) inset; }
  .picks .who { display: flex; flex-wrap: wrap; align-items: center; gap: 2px 8px; font-weight: 600; }
  .picks .bar { position: relative; margin: 2px 0; }
  .picks .bar i { position: absolute; inset: 0 auto 0 0; background: var(--k); }
  .picks .bar i.next { opacity: .35; }
  .keys { display: flex; flex-wrap: wrap; gap: 4px 16px; margin-top: 8px; font-size: 12px; color: var(--muted); }
  .keys > span { display: inline-flex; align-items: center; gap: 7px; }
  .tc-table { max-height: 300px; overflow: auto; }
  .tc-table table { width: 100%; border-collapse: collapse; font-size: 12px; }
  .tc-table th, .tc-table td { padding: 4px 8px; text-align: right; border-top: 1px solid var(--line); white-space: nowrap; }
  .tc-table th { position: sticky; top: 0; border: 0; background: var(--bg); color: var(--muted); font-weight: 500; }
  .tc-table th:first-child, .tc-table td:first-child { text-align: left; }

  @media (max-width: 1080px) {
    .columns { grid-template-columns: minmax(0, 1fr) minmax(0, 1.7fr) 126px repeat(2, minmax(0, 1fr)) 56px 60px;
      gap: 1.3%; padding-inline: 12px; }
    .calls { display: none; }
    .meter .mobile:last-child { display: block; margin-top: 5px; font-size: 12px; }
    .person .day { --gap: 6px; }
    .labels .line span { display: none; }
  }
  @media (max-width: 880px) {
    .burn .panel { padding: 14px; }
    .totals { padding: 18px; }
    .charts { padding-inline: 14px; }
    .shares { padding-inline: 18px; }
    .paid > * { padding: 0 18px; }
    .wrap { padding-inline: 16px; }
    .axis span:nth-child(even):not(:last-child) { display: none; }
  }
  @media (min-width: 741px) and (max-width: 880px) {
    .columns { grid-template-columns: minmax(0, 1fr) minmax(0, 1.45fr) 126px 90px 106px 50px 60px; gap: 8px; }
    .person .day { --amount: 50px; }
    .meter, .metric { font-size: 12px; }
  }
  @media (max-width: 740px) {
    .overview .day { padding: 14px; }
    .overview .tick { font-size: 11px; }
    .person .day { grid-column: 1/-1; display: block; }
    .person .day .line { justify-content: space-between; margin: 0 0 6px; }
    .person .day .axis { display: flex; margin: 5px 0 0; }
    .person .day b { display: block; font-weight: 400; }
    .person .trace { height: 55px; }
    .day .axis { font-size: 11px; }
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
    .charts { padding-block: 12px; }
    .plot { margin-left: 46px; height: 65px; }
    .plot.volume { height: 43px; }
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
    .filters:has(select) { width: 100%; justify-content: space-between; }
    select { max-width: calc(100% - 155px); }
    .axis, .charts { font-size: 11px; }
    .brand { margin-block: 4px; }
  }
  @media (max-width: 365px) {
    .wrap { padding-inline: 10px; }
    .btns { gap: 6px; }
    .period button { padding-inline: 8px; }
    .overview .day { padding: 12px; }
    .total strong { font-size: 19px; }
    .total .small { font-size: 12px; }
    button, select { padding-inline: 8px; }
    .meter, .muted, .hint { font-size: 12px; }
    .charts { padding-inline: 10px; }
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
<form id="signin" class="card signin">
  <h1>View usage</h1>
  <input id="key" type="password" aria-label="API or management key" placeholder="Your API key" autocomplete="off" required>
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
let selected = "", hours = 24;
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
// The last answer for the whole team. It stays empty for a teammate, and an
// older plugin leaves some of its fields out.
let team = {};
// Whether the model price list is open, kept across refreshes and visits.
const PRICES_OPEN = "fairshare-prices-open";
let pricesOpen = false;
try { pricesOpen = localStorage.getItem(PRICES_OPEN) === "1"; } catch (e) {}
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
let saving = false, changed = () => false, alertBox = null, opener = "";
// The buttons that open the dialog, by name. A save redraws the list, so focus
// goes back to the new copy of the button that opened the dialog.
let openers = new Map();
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
  try { all.signal = AbortSignal.timeout(30000); } catch (e) {}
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
const form = o => { const f = new Intl.DateTimeFormat(undefined, o); return t => f.format(ms(t)); };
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
// The name of a stretch of time up to the last answer. Its tooltip has both ends.
function period(text, span, what) {
  const e = el("span", { className: "when" }, text);
  e.setAttribute("tabindex", 0);
  return hint(e, () => [longWhen(asOf - span) + " to " + longWhen(asOf) + ", " + zoneName(asOf), what]);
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
  // Above its text, or below it when there is no room, and always inside the window.
  const r = hinted.getBoundingClientRect(), w = box.offsetWidth, above = r.top - box.offsetHeight - 7;
  const vw = document.documentElement.clientWidth || window.innerWidth;
  box.style.left = Math.max(8, Math.min(vw - w - 8, (r.left + r.right - w) / 2)) + "px";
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
  load();
});
$("#refresh").addEventListener("click", () => { if (!busy) return load(); });
function signOut() {
  opener = "";
  if (editor.open) editor.close();
  key = fromApp = ""; admin = false; cfg = null; team = {}; selected = ""; hours = 24; burn = freshBurn(); readAt = 0;
  forget();
  $("#out").replaceChildren(); $("#bar").hidden = $("#next").hidden = $("#who").hidden = true; $("#signin").hidden = false;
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
// or someone uses a chart, an explanation or the person picker. They are done
// when they point somewhere else, or after a minute without moving or typing
// there: a mouse left on a chart must not stop the refresh for hours.
let usedAt = 0;
for (const type of ["pointermove", "pointerdown", "pointerleave", "keydown", "focusin"]) {
  $("#out").addEventListener(type, e => {
    // A finger that lifts leaves too, and that's when people read the chart.
    if (type === "pointerleave" && e.pointerType !== "mouse") return;
    usedAt = e.target.closest(".charts, .day, .burn, .about, select") ? Date.now() : 0;
  });
}
const inUse = () => editor.open || Date.now() - usedAt < RETRY;

// Runs every second, and when the tab is shown again.
function tick() {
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
  if (!document.hidden) tickTimes($("#out"));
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

// Escape closes the dialog without saving, except while a save is running.
editor.addEventListener("cancel", e => { if (saving) e.preventDefault(); });
// A click on the backdrop closes the dialog only if nothing in it was changed.
editor.addEventListener("click", e => { if (e.target === editor && !saving && !changed()) editor.close(); });
editor.addEventListener("close", () => {
  editor.replaceChildren(); alertBox = null; changed = () => false; saving = false;
  const back = openers.get(opener);
  opener = "";
  if (back && back.isConnected !== false) back.focus();
});

function signedIn(label) {
  $("#signin").hidden = true; $("#bar").hidden = false;
  $("#who").textContent = label; $("#who").hidden = false;
}

// Puts an answer on the page, from a read or a copy. at is when it was read.
function show(data, at) {
  readAt = at; nextAt = at + AUTO;
  asOf = (admin ? data.users[0]?.as_of_ms : data.as_of_ms) || at;
  drift = asOf - at;
  if (admin) { team = data; render(data.users, data.prices); } else render([data]);
  signedIn(admin ? "Admin" : data.name || "Teammate");
}
function forget() { try { localStorage.removeItem(LAST); } catch (e) {} }
// Draws the last answer if this version of the page kept one.
function showLast() {
  try {
    const c = JSON.parse(localStorage.getItem(LAST));
    if (c.version !== VERSION || !(c.at <= Date.now())) return false;
    show(c.data, c.at);
    return true;
  } catch (e) { readAt = 0; return false; }
}

// Reads usage and then, for an admin, the config. With a copy from the last 10
// minutes on screen, only the config is missing.
async function load(usage = true) {
  const requestKey = key;
  let what = "load usage";
  const failed = why => {
    if (readAt || fromApp) { nextAt = Date.now() + RETRY; $("#bar").hidden = false; } else signOut();
    msg(["Could not " + what + ". " + why, ...(readAt && refreshing ? [" These numbers are from ", whenRead(), "."] : [])], "err");
  };
  const refused = r => {
    if (r.status !== 401 && r.status !== 403) return false;
    const manager = admin;
    signOut();
    msg(manager ? "That management key was not accepted. After 5 wrong tries the management API locks for 30 minutes." : "That key was not accepted.", "err");
    return true;
  };
  busy = true; refreshing = usage;
  tick();
  try {
    if (!readAt) msg("Loading...");
    if (usage) {
      // The plugin answers a teammate's model-list request with their own
      // usage. The core checks the key first, as for any API request.
      const r = await (admin ? api("/v0/management/fairshare/usage") : api("/v1/models", { headers: { "X-Fairshare-Usage": "1" } }));
      if (requestKey !== key || refused(r)) return;
      if (!r.ok) return failed("The proxy answered HTTP " + r.status + ".");
      if (!admin && r.headers.get("X-Fairshare-Usage") !== "1") {
        signOut();
        return msg("The proxy accepts that key, but it is not a Fair Share key. Use the key an admin gave you.", "err");
      }
      const data = await r.json(), at = Date.now();
      if (requestKey !== key) return;
      refreshing = false;
      show(data, at);
      tick();
      if (fromApp) try { localStorage.setItem(LAST, JSON.stringify({ version: VERSION, at, data })); } catch (e) { forget(); }
    }
    if (admin) {
      what = "read the plugin config";
      const c = await api(CFG);
      if (requestKey !== key || refused(c)) return;
      if (!c.ok) return failed("The proxy answered HTTP " + c.status + ".");
      const config = await c.json();
      if (requestKey !== key) return;
      // Cloudflare and some other proxies turn the ETag into a weak one (W/"...")
      // when they compress the response. The core compares If-Match strongly.
      etag = (c.headers.get("ETag") || "").replace(/^W\//, "");
      cfg = config;
      if (!Array.isArray(cfg.users)) cfg.users = [];
    }
    msg("");
    return true;
  } catch (e) {
    if (requestKey === key) failed("Check the connection and try again.");
  } finally { busy = refreshing = false; tick(); }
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
  const b = el("button", { type: "button", className: "eye", ariaLabel: "About " + topic }, eye);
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
  return el("div", { className: "pace" }, el("strong", {}, dollars(rate) + "/hr", aboutPace()), el("span", {}, forecast));
}

const sumOf = parts => parts.reduce((a, p) => a + p.value, 0);
const swatch = p => { const i = el("i"); i.setAttribute("style", p.style); return i; };
// One bar cut into parts, [{ name, value, style }]. The words under it name the
// parts, so screen readers skip the bar.
function splitBar(parts) {
  const all = sumOf(parts), bar = el("div", { className: "split" });
  bar.setAttribute("aria-hidden", "true");
  for (const p of parts) {
    if (!(p.value > 0)) continue;
    const i = swatch({ style: p.style + ";flex-grow:" + p.value / all * 100 });
    i.title = p.name + " " + dollars(p.value);
    bar.append(i);
  }
  return bar;
}

// What the last 7 days cost next to what caching took off. Empty without a number.
function cachingSaved(used, saved) {
  if (!Number.isFinite(saved) || saved < 0 || used + saved <= 0) return [];
  const parts = [{ name: "Used", value: used, style: "--k:var(--ink)" }, { name: "Saved", value: saved, style: "--k:var(--ok)" }];
  return [el("div", { className: "saved" }, "Caching saved ", el("b", {}, dollars(saved)), splitBar(parts),
    el("div", { className: "parts" }, ...parts.map(p => el("span", {}, swatch(p), p.name))))];
}

// One bar for the last 7 days with a label for each part, largest first. The
// smallest parts become Others. Parts that share a color get lighter in turn.
const PARTS = 6;
function shareBar(title, items, unlisted) {
  const parts = items.filter(p => p.value > 0).sort((a, b) => b.value - a.value);
  const rest = parts.length > PARTS ? parts.splice(PARTS - 1) : [], seen = {};
  for (const p of parts) {
    seen[p.color] = (seen[p.color] || 0) + 1;
    p.style = "--k:" + p.color + ";opacity:" + (1.15 - seen[p.color] * .15).toFixed(2);
  }
  if (rest.length) parts.push({ name: "Others", value: sumOf(rest), style: "--k:var(--muted);opacity:.3" });
  if (unlisted > 0) parts.push({ name: "Keys not on the list", value: unlisted, style: "--k:repeating-linear-gradient(135deg,var(--muted) 0 2px,transparent 2px 5px)" });
  const all = sumOf(parts);
  if (!all) return null;
  const share = v => v / all < .01 ? "<1%" : Math.round(v / all * 100) + "%";
  return el("div", {}, el("h3", {}, counted(title.slice(0, 11), "7d"), title.slice(11)), splitBar(parts),
    el("div", { className: "parts" }, ...parts.map(p => el("span", {}, swatch(p), p.name + " ", el("b", {}, dollars(p.value)), " " + share(p.value)))));
}

// Who and what used the last 7 days. One person's view has only the models.
function shares(users, personal) {
  const models = personal ? users[0]?.by_model : team.by_model, bars = [];
  if (!personal) bars.push(shareBar("Last 7 days by person", users.map(u => ({ name: u.name, value: u.spend_7d, color: personColor(u, users) })), team.unlisted?.cost_7d));
  if (Array.isArray(models)) bars.push(shareBar("Last 7 days by model", models.map(m => ({ name: m.model, value: m.cost_7d, color: "var(--ink)" }))));
  const shown = bars.filter(b => b);
  return shown.length ? [el("div", { className: "shares" }, ...shown)] : [];
}

// What the subscriptions cost next to what the team used at API prices. The
// multiple waits for 30 days of history.
function subscriptions(users) {
  const paid = team.subscriptions_per_month, used = team.cost_30d, from = team.cost_30d_from_ms;
  if (![paid, used, from].every(v => Number.isFinite(v)) || from <= 0) return [];
  // cost_30d_from_ms is the first request inside the 30 days, so it can't show
  // that they are complete. They are 30 days after every key was first recorded.
  const since = team.accounts?.complete_since_ms, ready = (since > 0 ? since : from) + 30 * DAY;
  const full = asOf >= ready;
  const usedText = [...(full ? ["Used in ", period("the last 30 days", 30 * DAY, "What the team used")] : ["Used since ", moment(from, shortDay, "The first request in this sum")]),
    ", " + dollars(used) + " at API prices"];
  if (!(paid > 0)) {
    const add = el("button", { type: "button", textContent: "Add what the subscriptions cost", ariaHasPopup: "dialog", onclick: () => editDefaults("subscriptions") });
    openers.set("subscriptions", add);
    return [el("div", { className: "paid unset" }, el("span", {}, ...usedText), add)];
  }
  const row = (label, value, color) => {
    const i = el("i");
    i.setAttribute("style", "--k:" + color + ";width:" + value / Math.max(paid, used) * 100 + "%");
    return el("div", {}, ...label, i);
  };
  const n = used / paid, times = n > 0 && n < .1 ? "<0.1" : n < 10 ? String(+n.toFixed(1)) : count(Math.round(n));
  return [el("div", { className: "paid" },
    full ? el("div", {}, el("strong", {}, times + "x"), "what the subscriptions cost")
      : el("div", {}, "From ", moment(ready, shortDay, "30 days of records are complete"), " this shows how many times the subscription cost was used."),
    el("div", { className: "pair" }, row(["Subscriptions, " + usdLimit(paid) + " a month"], paid, "var(--volume)"), row(usedText, used, "var(--ink)")))];
}

function totals(users, personal) {
  const sum = f => users.reduce((a, u) => a + (u[f] || 0), 0);
  const person = personal && users[0];
  function total(label, field) {
    const spend = sum("spend_" + field), limit = person && person["limit_" + field];
    const box = el("div", { className: "total" }, el("div", { className: "muted" }, counted(label, field)), el("strong", {}, usd(spend)));
    if (person) box.append(el("span", { className: "small" }, cap(limit)), progress(spend, limit));
    const n = sum("requests_" + field);
    box.append(el("div", { className: "muted" }, count(n) + (n === 1 ? " request" : " requests")));
    const other = person ? 0 : team.unlisted?.["cost_" + field] || 0;
    if (other > 0) box.append(el("div", { className: "small" }, "Plus " + dollars(other) + " by keys not on the list"));
    if (person && showFable(person, field)) box.append(fableMeter(person, field));
    if (field === "7d") box.append(...cachingSaved(spend + other, person ? person.caching_saved_7d : team.caching_saved_7d));
    return box;
  }
  const live = el("div", { className: "running" }, el("b", {}, person ? running(person) : count(sum("running"))), "running");
  if (person) {
    live.append(userStatus(person), ...fableStatus(person));
    if (person.rpm) live.append(el("div", { className: "models" }, "Max " + person.rpm + " per minute"));
    if (person.models?.length) live.append(el("div", { className: "models" }, "Models: " + person.models.join(", ")));
  }
  const box = el("div", { className: "totals" }, el("div", { className: "titled" }, "Use at API prices", about("API prices", API_PRICES)),
    total("Last 5 hours", "5h"), total("Last 7 days", "7d"));
  if (person) box.append(pace(person));
  box.append(live);
  return box;
}

// Every report in a response uses the same ten-minute intervals, oldest first,
// on the clock. The newest one is still filling, so a view of N hours shows
// one interval more than N hours.
function combine(users, hours) {
  const size = Math.min(users[0].series.length, hours * 3600 / users[0].bucket_seconds + 1);
  const bins = users[0].series.slice(-size).map(() => ({ cost: 0, requests: 0 }));
  for (const u of users) {
    u.series.slice(-size).forEach((b, i) => {
      bins[i].cost += b.cost;
      bins[i].requests += b.requests;
    });
  }
  return bins;
}

function svg(tag, attrs) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(attrs)) node.setAttribute(name, value);
  return node;
}

const dollars = v => v > 0 && v < .01 ? "<$0.01" : usd(v);
function chartMax(peak, cost) {
  const unit = Math.pow(10, Math.floor(Math.log10(peak || 1)));
  return [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].map(n => n * unit).find(n => n >= peak && (cost || Number.isInteger(n)));
}
function tickValue(amount) {
  return amount > 0 && amount < .001 ? amount.toExponential(0)
    : amount.toLocaleString("en-US", { notation: "compact", maximumSignificantDigits: 3 });
}
function plot(values, cost) {
  const cls = cost ? "" : " volume";
  const box = el("div", { className: "plot" + cls });
  const peak = Math.max(...values);
  const max = chartMax(peak, cost);
  for (const fraction of cost ? [0, .5, 1] : [0, 1]) {
    const value = tickValue(max * fraction);
    const tick = el("div", { className: "tick" }, el("span", {}, (cost ? "$" : "") + value));
    tick.style.bottom = fraction * 100 + "%";
    box.append(tick);
  }
  const width = values.length * 10;
  const chart = svg("svg", { viewBox: "0 0 " + width + " 100", preserveAspectRatio: "none", role: "img",
    "aria-label": (cost ? "Use at API prices" : "Requests") + " per 10 minutes. Peak " + (cost ? dollars(peak) : count(peak)) + "." });
  const heights = values.map(v => v / max * 100);
  if (cost) {
    const points = heights.map((h, i) => (i * 10 + 5) + "," + (100 - h)).join(" ");
    chart.append(svg("polygon", { points: "5,100 " + points + " " + (width - 5) + ",100", fill: "currentColor", opacity: .09 }),
      svg("polyline", { points, fill: "none", stroke: "currentColor", "stroke-width": 2, "stroke-linejoin": "round", "vector-effect": "non-scaling-stroke" }));
  } else {
    heights.forEach((h, i) => chart.append(svg("rect", { x: i * 10 + 1.5, y: 100 - h, width: 7, height: h, rx: .7, fill: "currentColor" })));
  }
  const cursor = el("div", { className: "cursor", hidden: true });
  box.append(chart, cursor);
  return { box, cursor };
}

function charts(users, hours) {
  if (!users[0]?.series?.length) return el("div", { className: "empty" }, "No usage history yet.");
  const bins = combine(users, hours);
  const step = users[0].bucket_seconds * 1000;
  const start = users[0].series_end_ms - bins.length * step;
  const time = i => hhmm(start + i * step);
  const spend = plot(bins.map(b => b.cost), true);
  const requests = plot(bins.map(b => b.requests), false);
  const costLabel = el("output"), requestLabel = el("output");
  // Label whole hours. In time zones off the ten-minute grid, label every hour back from now instead.
  const axis = el("div", { className: "axis" }), n = bins.length, perHour = 3600000 / step;
  let marks = [];
  for (let j = 0; j <= n; j++) if (new Date(start + j * step).getMinutes() === 0) marks.push(j);
  if (!marks.length) for (let j = n - perHour; j > 0; j -= perHour) marks.unshift(j);
  for (const j of marks.filter(j => j / n <= .9)) {
    const label = el("span", {}, time(j));
    label.style.left = j / n * 100 + "%";
    axis.append(label);
  }
  axis.append(el("span", {}, "Now"));
  const inspect = el("input", { type: "range", className: "inspect", min: 0, max: bins.length - 1, value: bins.length - 1,
    ariaLabel: "Usage per 10 minutes over the last " + hours + " hours" });
  function read(i) {
    const b = bins[i], when = dayName(start + i * step) + " " + time(i) + " to " + (i === bins.length - 1 ? "now" : time(i + 1));
    const n = count(b.requests) + (b.requests === 1 ? " request" : " requests");
    for (const { cursor } of [spend, requests]) {
      cursor.hidden = false;
      cursor.style.left = (i + .5) / bins.length * 100 + "%";
    }
    inspect.value = i;
    inspect.setAttribute("aria-valuetext", when + ", " + dollars(b.cost) + ", " + n);
    costLabel.textContent = when + " · " + dollars(b.cost);
    requestLabel.textContent = n;
  }
  function reset() {
    spend.cursor.hidden = requests.cursor.hidden = true;
    costLabel.textContent = requestLabel.textContent = "Per 10 min";
  }
  function point(e) {
    const rect = spend.box.getBoundingClientRect();
    const index = Math.floor((e.clientX - rect.left) / rect.width * bins.length);
    read(Math.max(0, Math.min(bins.length - 1, index)));
  }
  inspect.onfocus = inspect.oninput = () => read(Number(inspect.value));
  inspect.onblur = reset;
  inspect.onpointerdown = e => { e.preventDefault(); point(e); };
  inspect.onpointermove = point;
  inspect.onpointerleave = e => { if (e.pointerType === "mouse" && document.activeElement !== inspect) reset(); };
  read(bins.length - 1);
  reset();
  if (!bins.some(b => b.requests)) spend.box.append(el("span", { className: "quiet" }, "No requests in the last " + hours + " hours"));
  return el("div", { className: "charts" },
    el("div", { className: "line" }, el("b", {}, "Use at API prices"), costLabel), spend.box,
    el("div", { className: "line volume" }, el("b", {}, "Requests"), requestLabel), requests.box, axis, inspect);
}

// Quarter hours end on the UTC grid. Split at local clock hours, using
// elapsed time for widths so both partial hours and DST changes fit.
function hourly(users) {
  const now = users[0].as_of_ms, start = now - 86400000, quarter = 900000;
  const bins = [];
  let from = start, cost = 0, requests = 0, total = 0;
  const end = Math.ceil(now / quarter) * quarter;
  const n = users[0].costs_15m.length;
  for (let i = 0; i < n; i++) {
    const to = Math.min(end - (n - 1 - i) * quarter, now);
    if (to <= start) continue;
    for (const u of users) {
      cost += u.costs_15m[i];
      requests += u.requests_15m[i];
    }
    if (to !== now && new Date(to).getMinutes() !== 0) continue;
    total += cost;
    bins.push({ from, to, cost, requests, total });
    from = to;
    cost = requests = 0;
  }
  return bins;
}

// Dollars or requests per local hour as bars. The hours come from costs_15m:
// costs_1h is cut on UTC hours, which start at half past in India.
function hourBars(bins, x, field) {
  const cost = field === "cost", max = chartMax(Math.max(...bins.map(b => b[field])), cost);
  const trace = el("div", { className: "trace" + (cost ? "" : " volume") });
  for (const f of cost ? [0, .5, 1] : [0, 1]) {
    const tick = el("div", { className: "tick" }, el("span", {}, (cost ? "$" : "") + tickValue(max * f)));
    tick.style.bottom = f * 100 + "%";
    trace.append(tick);
  }
  const chart = svg("svg", { viewBox: "0 0 100 100", preserveAspectRatio: "none", "aria-hidden": "true" });
  for (const b of bins) {
    const left = x(b.from), width = x(b.to) - left, h = b[field] / max * 100;
    chart.append(svg("rect", { x: left + width * .15, y: 100 - h, width: width * .7, height: h, rx: width * .07, fill: "currentColor" }));
  }
  const band = el("div", { className: "hour", hidden: true });
  trace.append(chart, band);
  return { trace, band };
}

// A person's running total for a row in the people list. The rows share one
// scale, so where the lines end compares people.
function totalLine(bins, x, max) {
  const chart = svg("svg", { viewBox: "0 0 100 100", preserveAspectRatio: "none", "aria-hidden": "true" });
  const points = "0,100 " + bins.map(b => x(b.to) + "," + (100 - b.total / max * 100)).join(" ");
  chart.append(svg("polygon", { points: points + " 100,100", fill: "currentColor", opacity: .07 }),
    svg("polyline", { points, fill: "none", stroke: "currentColor", "stroke-width": 2,
      "stroke-linejoin": "round", "vector-effect": "non-scaling-stroke" }));
  const band = el("div", { className: "hour", hidden: true });
  return { trace: el("div", { className: "trace" }, chart, band), band };
}

function dayChart(bins, name, sharedMax) {
  const total = bins.at(-1).total;
  const x = t => (t - bins[0].from) / 86400000 * 100;
  const { trace, band } = sharedMax ? totalLine(bins, x, sharedMax) : hourBars(bins, x, "cost");
  const times = el("div", { className: "axis" });
  for (const b of bins) {
    const t = new Date(b.from);
    if (t.getHours() % 4 || t.getMinutes() || x(b.from) < 5 || x(b.from) > 85) continue;
    const label = el("span", {}, hhmm(b.from));
    label.style.left = x(b.from) + "%";
    times.append(label);
  }
  times.append(el("span", {}, "Now"));
  const tip = el("output", { hidden: true });
  const last = bins.length - 1;
  // The rows in the people list are too short for a second chart.
  const volume = sharedMax ? null : hourBars(bins, x, "requests");
  const requestLabel = el("output");
  const inspect = el("input", { type: "range", className: "inspect", min: 0, max: last, value: last,
    ariaLabel: name + ", hourly use at API prices " + (volume ? "and requests " : "") + "over the last 24 hours, total " + dollars(total) });
  function read(i) {
    const b = bins[i], left = x(b.from), right = x(b.to);
    const from = new Date(b.from), to = new Date(b.to);
    // At the autumn clock change an hour can start and end at 01:00.
    const repeated = from.getTimezoneOffset() < to.getTimezoneOffset();
    const time = d => hhmm(d.getTime()) + (repeated ? " " + zoneName(d) : "");
    const when = dayName(b.from) + " " + time(from) + " to " + (i === last ? "now" : time(to));
    const n = count(b.requests) + (b.requests === 1 ? " request" : " requests");
    for (const hour of volume ? [band, volume.band] : [band]) {
      hour.hidden = false;
      hour.style.left = left + "%";
      hour.style.width = right - left + "%";
    }
    tip.hidden = false;
    if (sharedMax) tip.style.left = "calc((100% - var(--amount) - var(--gap)) * " + (left + right) / 200 + ")";
    tip.textContent = when + " · " + dollars(b.cost);
    requestLabel.textContent = n;
    inspect.value = i;
    inspect.setAttribute("aria-valuetext", when + ", " + dollars(b.cost) + (volume ? ", " + n : ""));
  }
  function reset() {
    band.hidden = tip.hidden = true;
    if (volume) volume.band.hidden = true;
    requestLabel.textContent = "Per hour";
  }
  function point(e) {
    const rect = trace.getBoundingClientRect();
    const position = (e.clientX - rect.left) / rect.width * 100;
    const i = bins.findIndex(b => position <= x(b.to));
    const index = i < 0 ? last : i;
    if (tip.hidden || index !== Number(inspect.value)) read(index);
  }
  // Native range thumbs reserve space on both ends and use equal widths.
  // Handle pointers on the plot so taps match even a partial hour. Both
  // plots and the label between them share one area, so moving from one
  // plot to the other keeps the hour selected.
  const area = volume
    ? el("div", { className: "plots" }, trace, el("div", { className: "line volume" }, el("b", {}, "Requests"), requestLabel), volume.trace)
    : trace;
  inspect.oninput = inspect.onfocus = () => read(Number(inspect.value));
  inspect.onblur = reset;
  area.onpointerdown = e => { e.preventDefault(); inspect.focus({ preventScroll: true }); point(e); };
  area.onpointermove = point;
  area.onpointerleave = e => { if (e.pointerType === "mouse" && document.activeElement !== inspect) reset(); };
  read(last);
  reset();
  area.append(inspect);
  return el("div", { className: "day" },
    el("div", { className: "line" }, tip, el("b", {}, sharedMax ? period("Last 24 hours", DAY, "Use in this time") : "Use at API prices per hour"),
      el("strong", {}, ...(sharedMax ? [] : [el("span", { className: "small" }, period("Last 24 hours", DAY, "Use in this time"), " ")]), dollars(total))),
    area, times);
}

// ---------- burn-up charts ----------
// Best Before's weekly chart, for limits that roll. Behind now, the 7-day line
// adds up the spend the limit counts today, and the 5-hour line shows what the
// limit counted at each moment. Ahead of now, both show the rolling total at the
// current pace, with old spend dropping out as it leaves the window.
// What the viewer picked, pinned or zoomed into stays through each refresh.
const freshBurn = () => ({ span: "7d", unit: "pct", pick: "", pin: null, zoom: null, table: false, scroll: 0 });
let burn = freshBurn(), burnRow = null;
const LINE_COLORS = ["var(--c1)", "var(--c2)", "var(--c3)", "var(--c4)"];
// A person keeps their color while others come and go: it follows the config's
// order. The plugin sends that order, because the page draws a copy before it
// has the config. An older plugin doesn't.
const personColor = (u, users) => LINE_COLORS[u.order ?? users.indexOf(u)] || "var(--muted)";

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
// projection reaches the limit. There is no projection for a blocked person.
function burnLine(u, span, color) {
  const now = u.as_of_ms, week = span === "7d", limit = u["limit_" + span] || 0;
  const spent = week ? runningTotal(u.costs_1h, HOUR, now, now - 7 * DAY) : runningTotal(u.costs_15m, 15 * MIN, now, now - DAY);
  const quarterEnd = Math.ceil(now / (15 * MIN)) * 15 * MIN, last = u.rolling_5h.length - 1;
  const past = week ? spent : u.rolling_5h.map((v, i) => [Math.min(quarterEnd - (last - i) * 15 * MIN, now), v]);
  const used = past.at(-1)[1], size = week ? 7 * DAY : 5 * HOUR, end = now + size;
  const rate = week ? (used - valueAt(spent, now - DAY)) / DAY : (u.dollars_per_hour || 0) / HOUR;
  const gone = valueAt(spent, now - size);
  const ahead = t => Math.max(0, used - (valueAt(spent, t - size) - gone) + rate * (t - now));
  const next = [];
  let hit = week || !u.projected_5h_ms ? 0 : u.projected_5h_ms;
  if (!u.blocked_until) {
    next.push([now, used]);
    const step = size / 84;
    for (let i = 1; i <= 84; i++) {
      const t = now + i * step, v = ahead(t);
      if (week && !hit && limit && v >= limit) {
        const [t0, v0] = next.at(-1);
        hit = v > v0 ? t0 + (t - t0) * Math.max(0, limit - v0) / (v - v0) : t;
      }
      // The limit stops the person there, so the line ends.
      if (hit && t >= hit) { next.push([hit, limit]); break; }
      next.push([t, v]);
    }
  }
  const stop = next.length ? next.at(-1)[0] : now;
  return { u, name: u.name, color, limit, now, used, past, next, hit, end, stop,
    at: t => t <= now ? valueAt(past, t) : t <= stop ? valueAt(next, t) : null };
}
// The same in words, as a list of texts and moments.
function burnText(l, span) {
  if (l.u.blocked_until) return [until(l.u.blocked_until, "at limit", "was at limit")];
  if (l.hit) return [projected(l.hit, span, (t, now) => "reaches the limit " + (span === "7d" ? "" : "around ") + brief(t, now))];
  const last = l.next.at(-1)[1];
  return [(l.limit ? Math.round(last / l.limit * 100) + "%" : dollars(last)) + " ",
    moment(l.end, () => span === "7d" ? "in 7 days" : "in 5 hours", "This projection ends"), " at this pace"];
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

// Draws the lines into a box and redraws when the box changes size.
function burnChart(lines, span, pct) {
  const now = lines[0].now, full = [now - (span === "7d" ? 7 * DAY : DAY), lines[0].end];
  const scale = (l, v) => pct ? v / l.limit * 100 : v;
  const same = lines.every(l => l.limit && l.limit === lines[0].limit) ? lines[0].limit : 0;
  const peak = Math.max(...lines.flatMap(l => [...l.past, ...l.next].map(p => p[1])));
  const top = pct ? 112 : chartMax(Math.max(peak, same) || 1, true) * (same ? 1.04 : 1);
  const limitY = pct ? 100 : same;
  const format = (l, v) => pct ? Math.round(v / l.limit * 100) + "%" : dollars(v);
  const box = el("div", { className: "tc-box", tabIndex: 0 }), tip = el("div", { className: "tip", hidden: true });
  const unzoom = el("button", { type: "button", className: "slim unzoom", textContent: "Reset zoom", hidden: true, onclick: () => { zoomTo(null); box.focus({ preventScroll: true }); } });
  const fig = el("div", { className: "tc" }, box, tip, unzoom);
  box.setAttribute("role", "img");
  box.setAttribute("aria-label", (span === "7d" ? "Use at API prices over the last 7 days and the next 7" : "Rolling 5-hour use at API prices over the last 24 hours and the next 5") + ". " +
    lines.map(l => l.name + ": " + format(l, l.used) + " now, " + words(burnText(l, span), serverNow())).join(". ") + ". Arrow keys read the values.");
  let marks = [], show = () => {}, hide = () => {}, keys = () => {}, hovered = "";

  function zoomTo(range) {
    burn.zoom = range;
    draw();
  }
  function focusLine(name) {
    hovered = name;
    const k = name || burn.pick;
    for (const m of marks) m.node.setAttribute("opacity", m.area ? (k ? k === m.name : lines.length === 1) ? .1 : 0 : !k || k === m.name ? 1 : .16);
  }
  function draw() {
    const W = Math.round(box.clientWidth), HT = 300;
    if (!W) return;
    const wide = W >= 520, L = pct ? 38 : 46, R = lines.length > 1 && wide ? 96 : 14, T = 20, B = 24;
    let [x0, x1] = burn.zoom || full;
    x0 = Math.max(full[0], x0); x1 = Math.min(full[1], x1);
    if (x1 - x0 < 30 * MIN) { burn.zoom = null; [x0, x1] = full; }
    unzoom.hidden = !burn.zoom;
    const X = t => L + (t - x0) / (x1 - x0) * (W - L - R), Y = v => T + (1 - Math.min(top, v) / top) * (HT - T - B);
    const line = (cls, a, b, c, d) => svg("line", { class: cls, x1: a, y1: b, x2: c, y2: d });
    const text = (x, y, words, cls, anchor) => { const t = svg("text", { x, y, class: cls || "", "text-anchor": anchor || "start" }); t.textContent = words; return t; };
    const root = svg("svg", { width: W, height: HT, viewBox: "0 0 " + W + " " + HT, "aria-hidden": "true" });
    const clip = svg("clipPath", { id: "burn-plot" });
    clip.append(svg("rect", { x: L, y: 0, width: W - L - R, height: HT }));
    const plot = svg("g", { "clip-path": "url(#burn-plot)" });
    root.append(clip);
    const band = (from, to, color, opacity) => root.append(svg("rect", { x: L, y: Y(to), width: W - L - R, height: Y(from) - Y(to), fill: color, opacity }));
    if (limitY) {
      band(limitY * .8, limitY, "#fbb315", .1);
      band(limitY, top, "#dc3c3d", .14);
    }
    if (now < x1) root.append(svg("rect", { x: Math.max(L, X(now)), y: T, width: X(x1) - Math.max(L, X(now)), height: HT - T - B, fill: "var(--muted)", opacity: .07 }));
    for (const v of pct ? [0, 50, 100] : same ? [0, same / 2, same] : [0, top / 2, top]) {
      root.append(line(v && v === limitY ? "limit" : "grid", L, Y(v), W - R, Y(v)), text(L - 7, Y(v) + 4, pct ? v + "%" : "$" + tickValue(v), "", "end"));
    }
    let free = -Infinity;
    for (const [t, label] of timeTicks(x0, x1, W - L - R)) {
      root.append(line("grid", X(t), T, X(t), HT - B));
      if (X(t) < free || X(t) > W - R - 20) continue;
      root.append(text(X(t) + 3, HT - 8, label));
      free = X(t) + 38;
    }
    root.append(plot);
    // An even pace spends exactly the limit over the 7 days.
    if (span === "7d" && limitY) plot.append(line("even", X(full[0]), Y(0), X(now), Y(limitY)));
    if (now >= x0 && now <= x1) root.append(line("nowline", X(now), T, X(now), HT - B), text(X(now), 13, "Now", "now", "middle"));
    marks = [];
    const mark = (l, node, area) => { marks.push({ name: l.name, node, area }); return node; };
    const path = (l, pts) => pts.map(([t, v], i) => (i ? "L" : "M") + X(t).toFixed(1) + " " + Y(scale(l, v)).toFixed(1)).join("");
    const names = [];
    for (const l of lines) {
      const at = X(l.now), end = l.next.at(-1) || [l.now, l.used];
      plot.append(mark(l, svg("path", { d: path(l, l.past) + "L" + at + " " + Y(0) + "L" + X(l.past[0][0]) + " " + Y(0) + "Z", fill: l.color }), true),
        mark(l, svg("path", { class: "ln", d: path(l, l.past), stroke: l.color })));
      if (l.next.length) plot.append(mark(l, svg("path", { class: "ln dash", d: path(l, l.next), stroke: l.color })));
      plot.append(mark(l, svg("circle", { class: "dot", cx: at, cy: Y(scale(l, l.used)), r: 4.5, fill: l.color })));
      if (l.hit) plot.append(mark(l, svg("circle", { class: "dot", cx: X(l.hit), cy: Y(scale(l, l.limit)), r: 4.5, fill: "var(--bad)" })));
      if (R > 14 && end[0] >= x0 && end[0] <= x1) names.push({ l, x: X(end[0]) + 9, y: Y(scale(l, end[1])) + 4, w: l.name.length * 7 });
    }
    // Names sit where their lines end. One that would cover another moves down.
    const placed = [];
    for (const n of names.sort((a, b) => a.y - b.y)) {
      for (const p of placed) if (n.x < p.x + p.w + 6 && p.x < n.x + n.w + 6 && n.y < p.y + 13) n.y = p.y + 13;
      placed.push(n);
      const words = n.l.name.length > 13 ? n.l.name.slice(0, 12) + "\u2026" : n.l.name;
      root.append(mark(n.l, text(n.x, n.y, words, "name")));
    }

    const cross = line("cross", 0, T, 0, HT - B), dots = svg("g", {}), brush = svg("rect", { class: "brush", y: T, height: HT - T - B, width: 0 });
    cross.setAttribute("visibility", "hidden");
    root.append(cross, dots, brush);
    box.replaceChildren(root);
    focusLine(hovered);

    const step = [MIN, 5 * MIN, 10 * MIN, 30 * MIN, HOUR].find(s => (x1 - x0) / s <= 400) || HOUR;
    const snap = t => {
      const near = [now, ...lines.map(l => l.hit)].find(m => m && Math.abs(X(m) - X(t)) < 5);
      return Math.max(x0, Math.min(x1, near || Math.round(t / step) * step));
    };
    let at = null, drag = null, dragged = false;
    show = t => {
      at = t;
      const x = X(t), ahead = t > now;
      cross.setAttribute("visibility", "visible");
      cross.setAttribute("x1", x); cross.setAttribute("x2", x);
      const read = lines.map(l => [l, l.at(t)]);
      dots.replaceChildren(...read.filter(r => r[1] !== null).map(([l, v]) => svg("circle", { class: "dot", cx: x, cy: Y(scale(l, v)), r: 4.5, fill: l.color })));
      tip.replaceChildren(el("div", {}, el("b", {}, exact(t))),
        el("div", {}, el("span", {}, (Math.abs(t - now) < MIN ? "now" : away(t, now)) + (ahead ? ", at this pace" : "") + (burn.pin === t ? ", pinned" : ""))),
        ...read.map(([l, v]) => {
          const swatch = el("i", { className: "swatch" + (ahead ? " dash" : "") });
          swatch.setAttribute("style", "--k:" + l.color);
          return el("div", {}, swatch, el("b", {}, v === null ? (l.hit ? "At limit" : "No projection") : format(l, v)),
            el("span", {}, (pct && v !== null ? dollars(v) + " " : "") + (lines.length > 1 ? l.name : "")));
        }));
      tip.hidden = false;
      const room = tip.offsetWidth || 0;
      tip.style.left = Math.max(0, x + 14 + room > W ? x - 14 - room : x + 14) + "px";
    };
    hide = () => {
      if (burn.pin !== null && burn.pin >= x0 && burn.pin <= x1) return show(burn.pin);
      at = null;
      cross.setAttribute("visibility", "hidden");
      dots.replaceChildren();
      tip.hidden = true;
    };
    const pin = t => { burn.pin = burn.pin === t ? null : t; show(t); };
    keys = e => {
      const move = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
      if (move) show(snap(Math.max(x0, Math.min(x1, (at ?? now) + move * step * (e.shiftKey ? 6 : 1)))));
      else if (e.key === "Home") show(x0);
      else if (e.key === "End") show(x1);
      else if (e.key === "Enter" || e.key === " ") pin(at ?? now);
      else if (e.key === "Escape") { burn.pin = null; hide(); }
      else if (e.key === "+" || e.key === "=") { const mid = at ?? now, half = (x1 - x0) / 4; if (half > 15 * MIN) zoomTo([mid - half, mid + half]); }
      else if (e.key === "-") { const more = (x1 - x0) / 2; zoomTo(x0 - more <= full[0] && x1 + more >= full[1] ? null : [x0 - more, x1 + more]); }
      else if (e.key === "0") zoomTo(null);
      else return;
      e.preventDefault();
    };
    const px = e => Math.max(L, Math.min(W - R, e.clientX - root.getBoundingClientRect().left));
    const time = x => x0 + (x - L) / (W - L - R) * (x1 - x0);
    // A click pins the moment. A drag across the plot zooms into it.
    root.onpointerdown = e => { drag = px(e); dragged = false; root.setPointerCapture?.(e.pointerId); show(snap(time(drag))); };
    root.onpointermove = e => {
      const x = px(e);
      if (drag !== null && Math.abs(x - drag) > 4) {
        dragged = true;
        brush.setAttribute("x", Math.min(x, drag)); brush.setAttribute("width", Math.abs(x - drag));
      }
      show(snap(time(x)));
    };
    root.onpointerup = e => {
      const from = drag, x = px(e);
      drag = null;
      if (from === null) return;
      if (!dragged) return pin(at);
      brush.setAttribute("width", 0);
      const range = [time(Math.min(from, x)), time(Math.max(from, x))];
      if (range[1] - range[0] >= 30 * MIN) zoomTo(range);
    };
    root.onpointercancel = () => { drag = null; brush.setAttribute("width", 0); };
    root.onpointerleave = e => { if (e.pointerType === "mouse" && drag === null) hide(); };
    root.ondblclick = () => { burn.pin = null; zoomTo(null); };
    hide();
  }
  box.onkeydown = e => keys(e);
  box.onblur = () => hide();
  if (typeof ResizeObserver === "function") new ResizeObserver(draw).observe(box);
  return { fig, focusLine };
}

function burnTable(lines, span, pct) {
  const { now, end } = lines[0];
  const times = [...hourTicks(now - (span === "7d" ? 7 * DAY : DAY), end, span === "7d" ? 720 : 60).filter(t => Math.abs(t - now) >= MIN), now].sort((a, b) => a - b);
  const cell = (l, v) => v === null ? (l.hit ? "At limit" : "No projection") : pct ? Math.round(v / l.limit * 100) + "%" : dollars(v);
  return el("div", { className: "tc-table", tabIndex: 0 }, el("table", {},
    el("thead", {}, el("tr", {}, el("th", {}, "Time"), ...lines.map(l => el("th", {}, l.name)))),
    el("tbody", {}, ...times.map(t => el("tr", { className: t === now ? "now" : "" },
      el("td", {}, (t === now ? "Now, " : "") + longWhen(t) + (t > now ? " (at this pace)" : "")), ...lines.map(l => el("td", {}, cell(l, l.at(t)))))))));
}

// Rebuilding the row of cards would send it back to the first person.
const keepScroll = () => { if (burnRow) burnRow.scrollLeft = burn.scroll; };
function burnUp(users) {
  const section = el("section", { className: "burn" });
  function draw() {
    const { span } = burn, active = users.filter(u => !u.disabled && u.costs_1h && u.rolling_5h);
    const limited = active.filter(u => u["limit_" + span] > 0), pct = burn.unit === "pct" && limited.length > 0;
    const shown = pct ? limited : active, window = span === "7d" ? "7-day" : "5-hour";
    const toggle = (field, value, label, title) => {
      const b = el("button", { type: "button", textContent: label, title, ariaLabel: title,
        onclick: () => { if (field === "span") burn.zoom = burn.pin = null; burn[field] = value; draw(); } });
      b.setAttribute("aria-pressed", String(burn[field] === value));
      return b;
    };
    const controls = el("div", { className: "controls" });
    if (shown.length) controls.append(el("button", { type: "button", className: "slim", textContent: burn.table ? "Chart" : "Table", onclick: () => { burn.table = !burn.table; draw(); } }));
    if (limited.length) controls.append(el("div", { className: "period" }, toggle("unit", "pct", "%", "Percent of each limit"), toggle("unit", "usd", "$", "Dollars")));
    controls.append(el("div", { className: "period" }, toggle("span", "5h", "5h", "5-hour limit"), toggle("span", "7d", "7d", "7-day limit")));
    const head = el("div", { className: "heading" }, el("h2", {}, "Burn-up"), controls);
    if (!shown.length) return section.replaceChildren(head, el("div", { className: "empty" }, "Nobody has an active key."));
    // Whoever is at a limit or reaches one first comes first. The rest keep their order.
    const due = u => u.blocked_until ? 0 : firstLimit(u)?.at || Infinity;
    const lines = shown.map(u => [due(u), u]).sort(([a], [b]) => a === b ? 0 : a - b).map(([, u]) => burnLine(u, span, personColor(u, users)));
    if (!lines.some(l => l.name === burn.pick)) burn.pick = "";
    const one = lines.length === 1, chart = burn.table ? null : burnChart(lines, span, pct);
    const key = (cls, style, ...words) => { const i = el("i", { className: cls }); i.setAttribute("style", style); return el("span", {}, i, el("span", {}, ...words)); };
    const keys = el("div", { className: "keys" },
      key("swatch", "--k:var(--text)", ...(span === "7d" ? ["Used since ", counted("7 days ago", span)] : ["Used in the 5 hours before"]), ", at API prices"),
      key("swatch dash", "--k:var(--text)", "At the pace of ", span === "7d" ? period("the last 24 hours", DAY, "Their use sets the pace") : period("the last hour", HOUR, "Their use sets the pace")));
    if (span === "7d" && (pct || limited.length)) keys.append(key("swatch dash", "--k:var(--muted);border-top-style:dotted", "Even pace"));
    const left = el("div", {}, chart ? chart.fig : burnTable(lines, span, pct));
    if (one) left.prepend(el("p", { className: "hint" }, el("b", {}, lines[0].name), " " + dollars(lines[0].used) + cap(lines[0].limit) + ", ", ...burnText(lines[0], span)));
    if (chart) left.append(keys);
    const panel = el("div", { className: "panel" }, left);
    burnRow = one ? null : el("div", { className: "picks", onscroll: e => { burn.scroll = e.currentTarget.scrollLeft; } }, ...lines.map(l => {
      const now = el("i"), next = el("i", { className: "next" }), last = l.next.length ? l.next.at(-1)[1] : l.used;
      now.style.width = Math.min(100, l.limit ? l.used / l.limit * 100 : 0) + "%";
      next.style.width = Math.min(100, l.limit ? last / l.limit * 100 : 0) + "%";
      const b = el("button", { type: "button", className: "pick" },
        el("span", { className: "who" }, el("i", { className: "swatch" }), l.name, userStatus(l.u)),
        ...(l.limit ? [el("span", { className: "bar" }, next, now)] : []),
        el("span", { className: "small" }, el("b", {}, dollars(l.used)), cap(l.limit), ...(l.u.blocked_until ? [] : [", ", ...burnText(l, span)])));
      b.setAttribute("style", "--k:" + l.color);
      b.setAttribute("aria-pressed", String(burn.pick === l.name));
      b.onclick = () => {
        burn.pick = burn.pick === l.name ? "" : l.name;
        [...burnRow.children].forEach((c, i) => c.setAttribute("aria-pressed", String(burn.pick === lines[i].name)));
        chart?.focusLine("");
      };
      b.onpointerenter = () => chart?.focusLine(l.name);
      b.onpointerleave = () => chart?.focusLine("");
      return b;
    }));
    if (burnRow) panel.append(burnRow);
    const out = users.filter(u => !shown.includes(u));
    if (out.length) panel.append(el("p", { className: "idle" }, "Not shown: " + out.map(u => u.name + (u.disabled ? " (disabled)" : " (no " + window + " limit)")).join(", ") + "."));
    section.replaceChildren(head, panel);
    keepScroll();
  }
  draw();
  return section;
}

function overview(users) {
  const panel = el("section", { className: "overview" });
  const filters = el("div", { className: "controls filters" });
  if (admin) {
    if (!users.some(u => u.name === selected)) selected = "";
    const picker = el("select", { ariaLabel: "Show usage for" }, el("option", { value: "" }, "Whole team"),
      ...users.map(u => el("option", { value: u.name }, u.name)));
    picker.value = selected;
    picker.onchange = () => { selected = picker.value; draw(); };
    filters.append(picker);
  }
  const periods = [4, 5, 24];
  const buttons = periods.map(h => el("button", { type: "button", ariaLabel: "Last " + h + " hours",
    onclick: () => { hours = h; draw(); } }, h + "h"));
  filters.append(el("div", { className: "period" }, ...buttons));
  const paid = el("div");
  function draw() {
    buttons.forEach((b, i) => b.setAttribute("aria-pressed", String(hours === periods[i])));
    const view = selected ? users.filter(u => u.name === selected) : users, personal = !admin || !!selected;
    const graph = hours === 24 && view.length
      ? dayChart(hourly(view), selected || (admin ? "Whole team" : view[0].name))
      : charts(view, hours);
    panel.replaceChildren(totals(view, personal), graph, ...shares(view, personal));
    paid.replaceChildren(...(personal ? [] : subscriptions(view)));
  }
  draw();
  return el("section", {}, el("div", { className: "heading" }, el("h1", {}, admin ? "Team usage" : "Your usage"), filters), panel, paid);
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
  return { at, limit, text: projected(at, limit, (t, now) => limit + " limit " + (sameDay(t, now) ? "at " : "") + brief(t, now)) };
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
      if (saved && !openers.has(opener)) opener = "defaults";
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

function personRow(u, bins, max) {
  const identity = el("div", { className: "identity" }, el("h3", {}, u.name), userStatus(u), ...fableStatus(u));
  if (u.models?.length) identity.append(el("div", { className: "models" }, "Models: " + u.models.join(", ")));
  const apiKey = el("button", { type: "button", className: "link", textContent: "API key", ariaHasPopup: "dialog",
    ariaLabel: "API key for " + u.name, onclick: () => showKey(u.name, u.name + "|key") });
  openers.set(u.name + "|key", apiKey);
  identity.append(apiKey);
  function meter(label, spend, field, short, requests) {
    const limit = u[field];
    const box = el("div", { className: "meter" }, el("span", { className: "mobile" }, counted(label, short)),
      el("b", {}, usd(spend)), el("span", {}, limit ? " " : " · "), limitButton(u, field, short), progress(spend, limit),
      el("span", { className: "mobile" }, count(requests) + (requests === 1 ? " request" : " requests")));
    if (showFable(u, short)) box.append(fableMeter(u, short, limitButton(u, "fable_" + field, "Fable " + short)));
    return box;
  }
  const calls = el("div", { className: "metric calls" },
    count(u.requests_5h), el("span", {}, " / "), count(u.requests_7d));
  const live = el("div", { className: "metric" }, el("span", { className: "mobile" }, "Running "), running(u));
  if (u.rpm) live.append(el("div", { className: "models" }, "Max " + u.rpm + "/min"));
  const edit = el("button", { type: "button", className: "edit", textContent: "Edit", ariaLabel: "Edit " + u.name, ariaHasPopup: "dialog",
    onclick: () => editPerson(u.name, "limit_5h", u.name + "|edit") });
  openers.set(u.name + "|edit", edit);
  return el("article", { className: "person" },
    el("div", { className: "columns" }, identity, dayChart(bins, u.name, max), pace(u),
      meter("Last 5 hours", u.spend_5h, "limit_5h", "5h", u.requests_5h),
      meter("Last 7 days", u.spend_7d, "limit_7d", "7d", u.requests_7d), calls, live), edit);
}

// The limit in a person's row opens the dialog with that limit's box focused.
function limitButton(u, field, short) {
  const now = u[field] ? usdLimit(u[field]) : "no limit";
  const b = el("button", { type: "button", className: "limit", textContent: u[field] ? "of " + now : now, ariaHasPopup: "dialog",
    title: "Change " + u.name + "'s limits", ariaLabel: "Change " + u.name + "'s " + short + " limit, now " + now,
    onclick: () => editPerson(u.name, field, u.name + "|" + field) });
  openers.set(u.name + "|" + field, b);
  return b;
}

function render(users, prices) {
  const out = $("#out"), newKey = $("#newkey");
  openers = new Map();
  // A redraw replaces the picker and the charts. The one with the focus ring
  // hands it to its new copy, and a chart stays at the hour someone was reading.
  const controls = () => [...out.querySelectorAll("select, input, .tc-box")], had = document.activeElement;
  const at = had?.matches(":focus-visible") ? controls().indexOf(had) : -1;
  out.replaceChildren(overview(users));
  if (users.length) { out.append(burnUp(users)); keepScroll(); }
  if (admin) {
    peopleList(users);
    // A new person's key stays on screen. This moves the old box over, not a
    // copy, so its copy button keeps working.
    if (newKey) $("#newkey").replaceWith(newKey);
    out.append(...priceSection(prices));
  }
  const next = controls()[at];
  if (!next) return;
  if (next.type === "range") next.value = had.value;
  next.focus({ preventScroll: true });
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
  const defaults = el("button", { type: "button", textContent: "Defaults", ariaHasPopup: "dialog", onclick: () => editDefaults() });
  const add = el("button", { type: "button", className: "primary", textContent: "+ Add person", ariaHasPopup: "dialog", onclick: addPerson });
  openers.set("defaults", defaults);
  openers.set("add", add);
  out.append(el("div", { className: "heading" }, el("h2", {}, "People", el("span", { className: "count" }, count(users.length))), flags,
    el("div", { className: "btns" }, defaults, add)), el("div", { id: "newkey" }));
  if (!users.length) return out.append(el("div", { className: "empty" }, "Add a person to create their first key."));
  const days = users.map(u => hourly([u]));
  const max = Math.max(...days.map(bins => bins.at(-1).total)) || 1;
  const scale = el("div", { className: "line" }, period("Last 24 hours", DAY, "Each line adds up the use in this time"), el("span", {}, "$0 to " + dollars(max)));
  const labels = el("div", { className: "columns labels" }, "Person", scale, el("span", { className: "metric" }, "Current pace", aboutPace()),
    ...[["Last 5 hours", "5h"], ["Last 7 days", "7d"]].map(([label, limit]) => el("span", { className: "metric" }, counted(label, limit))),
    el("span", { className: "metric calls" }, "Requests 5h / 7d"), el("span", { className: "metric" }, "Running"));
  out.append(el("div", { className: "people" }, labels, ...users.map((u, i) => personRow(u, days[i], max))));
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
  if (!p.models.length) box.append(el("p", { className: "hint" }, "No requests in the last 7 days."));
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
  const summary = el("summary", {}, el("h2", {}, "Model prices"),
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
  const card = el("div", { className: "card newkey", tabIndex: -1 },
    el("p", {}, "Added " + name + ". Send them this key. \"API key\" under their name shows it again."),
    keyBox(name, newKey));
  $("#newkey").replaceChildren(card);
  openers.set("newkey", card);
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
let keyed = false, tapped = null;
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
  // A tap on a button does what it says. Its tooltip shows only if the button is off.
  if (tapped.closest("button") === tapped && tapped.getAttribute("aria-disabled") !== "true") return;
  if (hinted === tapped) closeHint(); else openHint(tapped, "tap");
});
document.addEventListener("focusin", e => {
  const t = hintOf(e) || (e.target.closest("button") ? e.target.querySelector("time") : null);
  if (keyed && t) openHint(t, "key");
});
document.addEventListener("focusout", () => { if (hinted && hintBy === "key") closeHint(); });
// Tab scrolls to the time it moves to, whose tooltip has to stay.
window.addEventListener("scroll", () => { if (hinted) { if (hintBy === "key") showHint(); else closeHint(); } }, true);
document.addEventListener("pointerdown", e => {
  keyed = false;
  tapped = hintOf(e);
  if (hinted && hinted !== tapped && !(e.target && e.target.closest && e.target.closest("#hint"))) closeHint();
});
document.addEventListener("keydown", e => {
  keyed = true;
  if (e.key === "Escape") closeHint();
});

// The page starts here, when everything above is ready to draw a copy. An old
// copy is due, so tick reads.
fromApp = appKey();
if (fromApp) {
  key = fromApp; admin = true;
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
