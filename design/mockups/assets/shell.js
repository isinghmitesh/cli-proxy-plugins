/* Mockup frame for the plugin pages. Each <section class="screen" data-state>
   in the page becomes one state. The bar above them switches states and the
   theme, the way the hub expects: .rbar-states .st buttons with aria-pressed,
   one .state-view per state, and the state's name in the URL hash. */
(() => {
  "use strict";
  const root = document.documentElement;
  const KEY = "cli-proxy-mock-theme";
  let theme = "";
  try { theme = localStorage.getItem(KEY) || ""; } catch (e) {}
  const q = new URLSearchParams(location.search).get("theme");
  if (q === "light" || q === "dark") theme = q;
  if (!theme) theme = typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  root.dataset.theme = theme;

  const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);

  document.addEventListener("DOMContentLoaded", () => {
    const b = document.body;
    const screens = [...document.querySelectorAll("body > section.screen")];
    const names = screens.map(s => s.dataset.state || "Default");
    const bar = document.createElement("header");
    bar.className = "rbar";
    bar.innerHTML =
      '<div class="rbar-row"><div class="rb-title"><span class="mono">' + esc(b.dataset.num || "") + "</span>" + esc(b.dataset.title || document.title) + "</div>" +
      '<div class="rb-sp"></div><span class="rb-lbl">Appearance</span><div class="seg js-theme"><button type="button" data-v="light">Light</button><button type="button" data-v="dark">Dark</button></div></div>' +
      (names.length > 1 ? '<div class="rbar-states"><span class="lbl">State</span>' + names.map((n, k) => '<button type="button" class="st" data-k="' + k + '">' + esc(n) + "</button>").join("") + '<span class="kbd-hint">← → to switch states</span></div>' : "");
    b.prepend(bar);

    const stage = document.createElement("div");
    stage.className = "stage";
    const views = screens.map(sc => {
      const view = document.createElement("div");
      view.className = "state-view";
      const free = document.createElement("div");
      free.className = "free";
      for (const [k, v] of Object.entries(sc.dataset)) free.dataset[k] = v;
      while (sc.firstChild) free.append(sc.firstChild);
      view.append(free);
      sc.remove();
      stage.append(view);
      return view;
    });
    bar.after(stage);
    const notes = document.querySelector("body > .mock-notes");
    if (notes) stage.after(notes);

    let cur = 0;
    const show = k => {
      k = Math.max(0, Math.min(views.length - 1, k));
      views.forEach((v, j) => v.classList.toggle("on", j === k));
      bar.querySelectorAll(".st").forEach((s, j) => s.setAttribute("aria-pressed", j === k));
      history.replaceState(null, "", location.pathname + location.search + (k ? "#" + encodeURIComponent(names[k]) : ""));
      cur = k;
      document.dispatchEvent(new CustomEvent("mock:show", { detail: { view: views[k] } }));
    };
    const syncTheme = () => bar.querySelectorAll(".js-theme button").forEach(x => x.setAttribute("aria-pressed", x.dataset.v === root.dataset.theme));
    bar.addEventListener("click", e => {
      const st = e.target.closest(".st");
      if (st) show(+st.dataset.k);
      const th = e.target.closest(".js-theme button");
      if (th) {
        root.dataset.theme = th.dataset.v;
        try { localStorage.setItem(KEY, th.dataset.v); } catch (err) {}
        syncTheme();
      }
    });
    syncTheme();
    document.addEventListener("keydown", e => {
      if (e.target.closest("input, textarea, select, [role=img], .hm-grid")) return;
      if (e.key === "ArrowRight") show(cur + 1);
      if (e.key === "ArrowLeft") show(cur - 1);
    });
    window.addEventListener("hashchange", () => {
      const k = names.indexOf(decodeURIComponent(location.hash.slice(1)));
      if (k >= 0 && k !== cur) show(k);
    });
    document.dispatchEvent(new CustomEvent("mock:ready", { detail: { views, names } }));
    show(Math.max(0, names.indexOf(decodeURIComponent(location.hash.slice(1)))));
  });
})();
