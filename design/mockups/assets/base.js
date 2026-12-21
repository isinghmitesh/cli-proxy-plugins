/* The status page's script from resetfirst/page.go, reshaped to draw one page
   per mockup state from sample JSON. Shared by every draft: the status rules
   (green, amber, red), the summary cards, the reset timeline, routing, recent
   choices and other providers. A draft sets RN.draft.sections to choose what
   goes between the summary cards and the footer sections. */
(function () {
  "use strict";
  const RN = (window.RN = window.RN || {});
  const M = 6e4, H = 36e5, D = 864e5;

  function el(tag, cls, ...kids) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    for (const k of kids) if (k != null && k !== "") e.append(k);
    return e;
  }
  const div = (cls, ...kids) => el("div", cls, ...kids);
  const sub = (...kids) => div("sub", ...kids);
  const bold = text => el("b", "", text);
  const pill = (s, cls = "") => el("span", "pill " + cls, s);
  const tier = x => (x.tier ? pill("Tier " + x.tier, "tier") : null);
  const opened = {};
  function disclose(cls, title, ...body) {
    const d = el("details", cls, el("summary", "", title), ...body);
    d.open = !!opened[cls];
    d.addEventListener("toggle", () => { opened[cls] = d.open; });
    return d;
  }
  const brands = { claude: "Claude", codex: "Codex", antigravity: "Antigravity", gemini: "Gemini", qwen: "Qwen", iflow: "iFlow", kimi: "Kimi", minimax: "MiniMax", xai: "xAI", vertex: "Vertex" };
  const brand = p => brands[p] || p;
  const all = p => [...p.places, ...(p.not_offered || [])];
  const clock = iso => new Date(iso).toLocaleString(undefined, { weekday: "short", hour: "2-digit", minute: "2-digit" });
  function duration(ms) {
    const m = Math.max(0, Math.round(ms / 60000));
    if (m >= 1440) return Math.floor(m / 1440) + "d " + Math.floor(m % 1440 / 60) + "h";
    if (m >= 60) return Math.floor(m / 60) + "h " + m % 60 + "m";
    return m ? m + "m" : "under 1m";
  }
  const until = (iso, now) => duration(Date.parse(iso) - now);
  function ago(iso, now) {
    const ms = Math.max(0, now - Date.parse(iso));
    return (ms < 60000 ? Math.floor(ms / 1000) + "s" : duration(ms)) + " ago";
  }
  const keys = (...items) => div("keys", ...items.map(([cls, label]) => el("span", "", el("i", cls), label)));
  function selected(p, d) {
    if (d.stale || (d.routing.read && !d.routing.session_affinity)) return null;
    return p.next && p.places.find(x => x.id === p.next);
  }

  // ---------- status ----------
  const ICON = {
    g: '<circle cx="8" cy="8" r="6.3"/><path d="M5.3 8.2l1.8 1.8 3.6-3.9"/>',
    a: '<path d="M8 2.3l6.1 10.9H1.9z"/><path d="M8 6.7v2.8M8 11.4v.1"/>',
    r: '<circle cx="8" cy="8" r="6.3"/><path d="M5.2 8h5.6"/>',
    n: '<circle cx="8" cy="8" r="6.3"/><path d="M8 5.2v3.3M8 10.9v.1"/>',
    next: '<path d="M2.8 8h9.6M8.9 4.5L12.4 8l-3.5 3.5"/>',
    reset: '<path d="M2.9 8.3a5.1 5.1 0 1 0 1.5-3.9"/><path d="M2.7 2.6v3h3"/>',
  };
  function icon(name) {
    const s = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    s.setAttribute("viewBox", "0 0 16 16");
    s.setAttribute("class", "ic");
    s.setAttribute("aria-hidden", "true");
    s.innerHTML = ICON[name];
    return s;
  }
  const RANK = { n: 0, g: 1, a: 2, r: 3 };
  // One window's status. Red at the gate or refused; amber when on pace to
  // reach the gate before the reset, or within WARN points of it.
  function winStatus(w, gate) {
    if (!w) return null;
    const u = w.missing_use ? null : w.used_percent;
    if (w.blocked) return { lv: "r", label: "Refused", text: "The provider refused requests in this window." };
    if (u == null) return { lv: "n", label: "Use unknown", text: "The reading has a reset time but no use." };
    if (u != null && u >= gate) return { lv: "r", label: "At the gate", text: u + "% used. New sessions skip this account from " + gate + "%." };
    if (w.gate_at) return { lv: "a", label: "Fast pace", text: "At this pace it reaches " + gate + "% " + clock(w.gate_at) + ", before it resets." };
    if (u != null && u >= gate - RN.WARN) return { lv: "a", label: "Near limit", text: u + "% used, within " + RN.WARN + " points of the " + gate + "% gate." };
    if (!w.running && !u) return { lv: "g", label: "Unused", text: "No window running. One starts on the next request." };
    return { lv: "g", label: "On track", text: "At this pace it stays under " + gate + "% until it resets." };
  }
  function status(x, d) {
    if (x.why) return { lv: "n", label: x.why, text: x.why === "Disabled" ? "Turned off in the Management Center." : "The core paused this account for now." };
    if (x.group === "held back") return { lv: "r", label: "Held back", text: (x.reason || "At a gate") + "." };
    if (x.group === "no data") return { lv: "n", label: "No reading", text: "No quota reading from headers or the provider yet." };
    const ws = [winStatus(x.week, d.rules.gate_7d), winStatus(x.five_hour, d.rules.gate_5h)].filter(Boolean);
    if (!ws.length) return { lv: "n", label: "No reading", text: "" };
    let w = ws[0];
    for (const v of ws) if (RANK[v.lv] > RANK[w.lv]) w = v;
    // Both windows on track says so. One unknown window leaves the other's own words.
    if (w.lv === "g" && ws.length === 2 && ws.every(v => v.lv === "g") && !ws.every(v => v.label === "Unused")) return { lv: "g", label: "On track", text: "Both windows stay under their gates at this pace." };
    return w;
  }
  function statusPill(st) {
    const p = el("span", "pill st-" + st.lv, icon(st.lv), st.label);
    if (st.text) p.title = st.text;
    return p;
  }
  const nextPill = () => el("span", "pill nextp", icon("next"), "Next");
  function statusKey() {
    return div("statuskey",
      el("span", "", el("i", "sw g"), "On track"),
      el("span", "", el("i", "sw a"), "Near a gate, or on pace to reach one before it resets"),
      el("span", "", el("i", "sw r"), "Held back at a gate, so new sessions go elsewhere"));
  }

  // Projected status from now until `end`: where the weekly and 5-hour
  // projections cross the amber band and the gate. A window without an
  // estimate yet adds nothing, and the 5-hour window is known only until its
  // reset.
  function segments(x, d, now, end) {
    const known = p => (p && (p.est || p.blocked) ? p : null);
    const pw = known(RN.pace(x.week, now, H)), ps = known(RN.pace(x.five_hour, now, 5 * M));
    const g7 = d.rules.gate_7d, g5 = d.rules.gate_5h;
    end = end ?? (pw ? pw.end : now + 7 * D);
    const cuts = new Set([now, end]);
    const add = t => { if (t > now && t < end) cuts.add(t); };
    const cross = (p, gate) => { if (!p || p.rate <= 0) return; for (const th of [gate - RN.WARN, gate]) if (p.used < th) add(now + (th - p.used) / p.rate); };
    if (pw) { cross(pw, g7); add(pw.end); }
    if (ps) { cross(ps, g5); add(ps.end); }
    const lvAt = (p, t, gate) => (!p || t >= p.end ? null : p.blocked ? "r" : RN.levelOf(p.at(t), gate));
    const ts = [...cuts].sort((a, b) => a - b), out = [];
    for (let i = 0; i + 1 < ts.length; i++) {
      const mid = (ts[i] + ts[i + 1]) / 2, lw = lvAt(pw, mid, g7), ls = lvAt(ps, mid, g5);
      const lv = RN.worst(lw, ls);
      if (!lv) continue;
      const by = (RANK[ls] || 0) > (RANK[lw] || 0) ? "5-hour" : "weekly";
      const last = out[out.length - 1];
      if (last && last.lv === lv && last.by === by && last.to === ts[i]) last.to = ts[i + 1];
      else out.push({ from: ts[i], to: ts[i + 1], lv, by });
    }
    return out;
  }
  function segTip(sg, d, now) {
    const gate = sg.by === "weekly" ? d.rules.gate_7d : d.rules.gate_5h;
    const range = (sg.from <= now ? "Now" : RN.fmt.when(sg.from)) + " to " + RN.fmt.when(sg.to);
    const what = sg.lv === "r" ? "Held back" : sg.lv === "a" ? "Near the gate" : "On track";
    const why = sg.lv === "r" ? sg.by + " window at the " + gate + "% gate" : sg.lv === "a" ? sg.by + " window within " + RN.WARN + " points of " + gate + "%" : "under both gates";
    return { title: range, rows: [{ k: sg.lv, v: what, l: why }], note: sg.from <= now && sg.lv !== "g" && sg.to - now < 6 * H ? "" : "Projected at the current pace." };
  }

  // ---------- page sections ----------
  function reason(x, p, d, now) {
    if (p.places.length === 1) return "The core has only one available account.";
    if (x.group === "held back") return "Every account is held back. This one frees up first.";
    if (x.group === "no data") return "The other accounts are held back. This account has no quota reading.";
    if (x.tie_group) return "The weekly resets fall within " + d.rules.tie_hours + " hours of each other. The 5-hour reset breaks the tie.";
    if (!x.week?.running) return "No weekly window is running. The 5-hour reset and account order decide.";
    return "Its week resets first among ready accounts, in " + until(x.week.resets_at, now) + ".";
  }
  function mini(title, w, gate) {
    if (!w) return null;
    const st = winStatus(w, gate), used = w.missing_use ? null : w.used_percent;
    const fill = el("i");
    fill.style.width = Math.max(0, Math.min(100, used || 0)) + "%";
    fill.style.background = RN.VAR[st.lv] || "var(--muted)";
    const m = el("span", "mini", title, el("span", "mt", fill), bold(used == null ? "?" : used + "%"));
    m.title = st.label + ". " + st.text;
    return m;
  }
  function summary(p, d, now) {
    const x = selected(p, d), card = el("article", "summary panel", el("h2", "", brand(p.provider)));
    if (!x) {
      const why = !p.places.length ? "No available accounts." : d.stale ? "The last account list is too old." : d.routing.read && !d.routing.session_affinity ? "Session affinity is off." : "No account has a quota reading yet.";
      card.append(div("name", p.places.length === 1 ? p.places[0].label : "The core decides"), sub(why));
      return card;
    }
    card.append(div("name-row", div("name", x.label), statusPill(status(x, d))), el("p", "", reason(x, p, d, now)),
      div("minis", mini("Weekly", x.week, d.rules.gate_7d), mini("5-hour", x.five_hour, d.rules.gate_5h)));
    const e = p.projected_switch;
    if (e) {
      const label = id => p.places.find(a => a.id === id)?.label || id;
      const subject = e.account === x.id ? "This account" : label(e.account);
      const cause = e.gate ? subject + " reaches the " + e.gate + "% " + e.window + " gate." : "The " + e.window + " window resets for " + (e.account === x.id ? "this account" : subject) + ".";
      card.append(div("event" + (e.gate ? " ev-a" : ""), div("evh", icon(e.gate ? "a" : "reset"), el("strong", "", "In about " + until(e.at, now) + " · " + clock(e.at))), cause + " New sessions would go to ", bold(label(e.to)), "."));
    } else {
      const measured = [x.week, x.five_hour].some(w => w?.projected_unused_percent != null);
      let why = measured ? "No switch expected before the known windows reset." : "Not enough usage or reset data to predict a switch.";
      if (p.places.length < 2) why = "No other account is available to switch to.";
      card.append(div("event", why));
    }
    return card;
  }

  // The reset timeline: one bar per account from now to its weekly reset,
  // colored by the projected status along the way.
  function timeline(ctx, opts = {}) {
    const { d, now, ranked } = ctx;
    const rows = ranked.flatMap(p => all(p).map(a => ({ ...a, provider: p.provider }))).filter(a => a.week?.running || a.five_hour?.running);
    if (!rows.length) return null;
    const deadline = x => (x.week?.running ? Date.parse(x.week.resets_at) : Infinity);
    rows.sort((a, b) => deadline(a) - deadline(b));
    const grid = div("timeline", div("axis", "Account"), div("axis", ...["Now", "1d", "2d", "3d", "4d", "5d", "6d", "7d"].map(t => el("span", "", t))), div("axis risk", "At weekly reset"));
    const pos = t => Math.max(0, Math.min(100, (t - now) / (7 * D) * 100));
    for (const x of rows) {
      const w = x.week, s = x.five_hour, st = status(x, d);
      const end = w?.running ? "Week ends " + clock(w.resets_at) : "No weekly reset time";
      const short = s?.running ? "5-hour reset " + clock(s.resets_at) : "";
      const tl = div("tl");
      tl.setAttribute("role", "img");
      for (let i = 0; i <= 7; i++) { const g = el("span", "gl" + (i ? "" : " n0")); g.style.left = (i * 100 / 7) + "%"; tl.append(g); }
      const segs = segments(x, d, now, w?.running ? undefined : Date.parse(s.resets_at));
      segs.forEach((sg, i) => {
        const e = el("span", "seg " + sg.lv + (segs.length === 1 ? " only" : i === segs.length - 1 ? " last" : ""));
        e.style.left = pos(sg.from) + "%";
        e.style.width = "calc(" + (pos(sg.to) - pos(sg.from)) + "% - " + (i < segs.length - 1 ? 2 : 0) + "px)";
        e.tabIndex = 0;
        e._tip = segTip(sg, d, now);
        tl.append(e);
      });
      if (s?.running) {
        const dm = el("span", "dia");
        dm.style.left = pos(Date.parse(s.resets_at)) + "%";
        dm.tabIndex = 0;
        dm._tip = { title: "5-hour reset · " + clock(s.resets_at), rows: [{ k: winStatus(s, d.rules.gate_5h).lv, v: s.used_percent + "%", l: "of the 5-hour window used now" }] };
        tl.append(dm);
      }
      const unused = w?.projected_unused_percent;
      const label = [x.label, brand(x.provider), end, short, unused == null ? "" : unused + "% unused at the weekly reset"].concat(segs.map(sg => RN.LABEL[sg.lv] + " " + segTip(sg, d, now).title)).filter(Boolean).join(". ");
      tl.setAttribute("aria-label", label);
      const risk = div("risk", bold(unused == null ? "No estimate" : unused + "% unused"), sub(w?.running ? "in " + until(w.resets_at, now) : ""));
      const red = segs.find(sg => sg.lv === "r"), amber = segs.find(sg => sg.lv === "a");
      if (red) risk.append(div("note lv-r", icon("r"), red.from <= now ? "Held back now" : "Held back from " + clock(new Date(red.from).toISOString())));
      else if (amber) risk.append(div("note lv-a", icon("a"), amber.from <= now ? "Near the gate now" : "Near the gate from " + clock(new Date(amber.from).toISOString())));
      grid.append(div("who", bold(x.label), div("row", sub(brand(x.provider)), statusPill(st))), risk,
        div("track", tl, div("when", el("strong", "", end), el("span", "sub", short))));
    }
    const panel = el("section", "panel tlpanel", el("h2", "", opts.title || "Resets over the next 7 days"),
      sub(opts.text || "Each bar runs from now to the account's weekly reset, colored by where its use is heading at the current pace. Unused quota expires at the weekly reset."),
      div("keys", el("span", "", el("span", "bar3", el("i", "g"), el("i", "a"), el("i", "r")), "Projected status"), el("span", "", el("i", "diamond"), "5-hour reset")), grid);
    hoverTips(panel, ".tl .seg, .tl .dia");
    return panel;
  }
  // One tooltip for every element in `root` that carries _tip.
  function hoverTips(root, sel) {
    root.style.position = "relative";
    const tip = el("div", "tip");
    tip.hidden = true;
    root.append(tip);
    const show = e => {
      RN.tipFill(tip, e._tip);
      const fr = root.getBoundingClientRect(), r = e.getBoundingClientRect();
      RN.tipPlace(root, tip, r.left - fr.left + Math.min(r.width / 2, 60), r.bottom - fr.top + 8, "center");
    };
    root.addEventListener("pointerover", e => { const t = e.target.closest(sel); if (t) show(t); });
    root.addEventListener("pointerout", e => { if (e.target.closest(sel) && !e.relatedTarget?.closest?.(sel)) tip.hidden = true; });
    root.addEventListener("focusin", e => { const t = e.target.closest(sel); if (t) show(t); });
    root.addEventListener("focusout", () => { tip.hidden = true; });
    return tip;
  }

  // A window's meter: quota used in its status color, the elapsed tick and the gate.
  function meter(w, gate, now) {
    const st = winStatus(w, gate), m = div("meter");
    if (!w.missing_use) { const f = el("i", st.lv); f.style.width = Math.max(0, Math.min(100, w.used_percent)) + "%"; m.append(f); }
    let label = (w.missing_use ? "Use unknown" : w.used_percent + "% used") + ", gate at " + gate + "%";
    if (w.running && w.starts_at) {
      const start = Date.parse(w.starts_at), el_ = (now - start) / (Date.parse(w.resets_at) - start) * 100;
      if (el_ >= 0 && el_ <= 100) { const t = el("span", "tick"); t.style.left = el_ + "%"; m.append(t); label += ", " + Math.round(el_) + "% of the window elapsed"; }
    }
    const g = el("span", "gate");
    g.style.left = gate + "%";
    m.append(g);
    m.setAttribute("role", "img");
    m.setAttribute("aria-label", label);
    return m;
  }
  function usage(w, title, gate, now, extra) {
    if (!w) return div("win", bold(title), sub("No reading for this window"));
    const st = winStatus(w, gate);
    const text = w.missing_use ? "Use unknown" : w.used_percent + "% used";
    const head = div("spread", div("row", bold(title), st.lv !== "g" ? statusPill(st) : null), el("strong", "", text));
    const out = div("win", head, meter(w, gate, now));
    if (extra) out.append(extra);
    const source = w.source === "provider" ? "Provider" : "Last proxied response";
    const reset = w.running ? "Resets in " + until(w.resets_at, now) + " · " + clock(w.resets_at) : w.used_percent || w.blocked || w.missing_use ? "Reset time unknown" : "Starts on the next request";
    out.append(sub(reset), sub(source + (w.observed_at ? ", " + ago(w.observed_at, now) : ", time unknown")));
    if (w.gate_at) out.append(sub("At this pace, reaches " + gate + "% in " + until(w.gate_at, now) + "."));
    return out;
  }
  function identity(x, p, d) {
    const next = selected(p, d) === x, st = status(x, d);
    const id = div("identity", bold(x.label), div("row", statusPill(st), next ? nextPill() : null, tier(x), x.ahead_of_tier ? pill("Ahead of tier " + x.ahead_of_tier) : null));
    if (st.lv === "r" && x.reason) id.append(sub(x.reason + "."));
    return id;
  }
  function accountRow(x, p, d, now, chart) {
    const next = selected(p, d) === x;
    const row = div("acct" + (next ? " next" : ""), identity(x, p, d));
    if (x.week || x.five_hour) row.append(usage(x.week, "Weekly", d.rules.gate_7d, now, chart && chart(x, "week")), usage(x.five_hour, "5-hour", d.rules.gate_5h, now, chart && chart(x, "short")));
    else if (!x.why && !x.usage_error) row.append(div("empty sub", "The proxy has no quota headers yet. The plugin checks the provider in the background."));
    if (x.usage_error) row.append(div("alert", "Provider check failed. " + x.usage_error + "."));
    return row;
  }
  function details(ctx, opts = {}) {
    const { d, now, ranked } = ctx;
    const a = el("section", "accounts", el("h2", "", opts.title || "Account details"),
      sub(opts.text || "Resets Next puts accounts at or above a gate last. Weekly resets within " + d.rules.tie_hours + " hours count as a tie. The earlier 5-hour reset wins."),
      opts.keys || keys(["g", "Quota used, in its status color"], ["tick", "Time elapsed"], ["gate", "Gates at " + d.rules.gate_7d + "% weekly and " + d.rules.gate_5h + "% over 5 hours"]));
    for (const p of ranked) a.append(div("panel", el("h3", "", brand(p.provider)), ...all(p).map(x => (opts.row || accountRow)(x, p, d, now, opts.chart))));
    return a;
  }
  function routing(d) {
    const r = d.routing, picked = d.decisions.filter(x => x.chosen).length, n = d.decisions.length;
    const strategy = r.strategy ? " with " + r.strategy : "";
    const left = div("", el("h2", "", "Routing"), el("p", "sub", "The core uses its tiers" + strategy + " if the account list is stale or none of the offered accounts has quota data. With only one account, the core skips the plugin."));
    const right = div("");
    if (n) {
      const m = div("meter");
      const f = el("i");
      f.style.width = (100 * picked / n) + "%";
      f.style.background = "var(--bar)";
      m.append(f);
      m.setAttribute("role", "img");
      m.setAttribute("aria-label", picked + " picked by Resets Next, " + (n - picked) + " left to the core");
      right.append(bold("Last " + n + (n === 1 ? " routing request" : " routing requests")), m, div("spread", el("span", "", "Resets Next picked " + picked), el("span", "sub", "Core tiers picked " + (n - picked))));
    } else right.append(sub("The core hasn't asked Resets Next to pick an account yet."));
    return el("section", "routing panel", left, right);
  }
  function choices(d, now) {
    const rows = d.decisions.map(x => div("choice", sub(ago(x.at, now)), bold(x.providers.split(", ").map(brand).join(", ")), div("row", x.chosen ? x.label || x.chosen : "Left to the core", tier(x)), sub(x.reason)));
    const card = el("section", "choices panel", el("h2", "", "Recent choices"), ...rows.slice(0, 5));
    if (!rows.length) card.append(sub("None yet."));
    if (rows.length > 5) card.append(disclose("more", "Show " + (rows.length - 5) + " more", ...rows.slice(5)));
    return card;
  }
  function others(other) {
    const rows = other.flatMap(p => all(p).map(x => div("otherrow", bold(brand(p.provider)), div("row", x.label, tier(x)), sub(x.why || "Available"))));
    return disclose("other panel", "Other providers · " + rows.length + (rows.length === 1 ? " account" : " accounts"), el("p", "sub", "Resets Next doesn't read quota for these providers. The core uses its tiers."), ...rows);
  }
  // With a section above the next-session cards, the product name is the
  // page's h1 and "Next new session" becomes an h2 of the same size.
  function header(d, now, named) {
    const b = el(named ? "h1" : "div", "brand");
    b.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12a8.5 8.5 0 1 0 2.5-6M3.5 3.5V8H8"/><path d="M12 7.5V12l3 2"/></svg>Resets Next <span class="version"></span>';
    b.querySelector(".version").textContent = "v" + d.version;
    return el("header", "top", b, div("row", el("span", "updated", "Updated " + ago(d.fetched_at, now)), el("button", "", "Refresh")));
  }

  RN.renderPage = (root, d, opts = {}) => {
    const now = Date.parse(d.now), r = d.routing;
    const ranked = d.providers.filter(p => p.quota_supported), other = d.providers.filter(p => !p.quota_supported);
    const ctx = { d, now, ranked, hover: !!opts.hover, pick: opts.pick || null };
    const out = el("main", "out");
    const top = RN.draft && RN.draft.top ? RN.draft.top(ctx).filter(Boolean) : [];
    root.replaceChildren(div("wrap", header(d, now, top.length > 0), out));
    if (d.error) out.append(div("alert", "Could not update the account list. " + d.error));
    for (const part of top) out.append(part);
    const title = top.length ? el("h2", "lead", "Next new session") : el("h1", "", "Next new session");
    out.append(div("spread" + (top.length ? " after-top" : ""), title, pill(r.read ? "Session affinity " + (r.session_affinity ? "on" : "off") : "Routing unknown", r.read && r.session_affinity ? "on" : "off")));
    out.append(sub("Running sessions keep their account. Picks assume the model can use all available accounts."), statusKey());
    out.append(el("section", "now", ...ranked.map(p => summary(p, d, now))));
    const parts = RN.draft && RN.draft.sections ? RN.draft.sections(ctx) : [timeline(ctx), routing(d), details(ctx)];
    for (const part of parts) if (part) out.append(part);
    if (other.length) out.append(others(other));
    out.append(choices(d, now));
  };
  RN.renderAll = () => {
    for (const free of document.querySelectorAll(".state-view > .free")) {
      RN.renderPage(free, RN.samples[free.dataset.sample || "now"], { hover: free.dataset.hover === "1", pick: free.dataset.pick });
    }
  };
  document.addEventListener("mock:ready", () => RN.renderAll());

  RN.h = { el, div, sub, bold, pill, tier, brand, all, clock, duration, until, ago, keys, selected, icon, winStatus, status, statusPill, nextPill, meter, usage, identity, accountRow, details, timeline, routing, segments, segTip, hoverTips, disclose };
})();
