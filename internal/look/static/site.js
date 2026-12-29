"use strict";
// The website's own bar and notice.
const burger = $("burger"), links = $("links");
if (burger) {
  burger.hidden = false;
  const open = (on) => { burger.setAttribute("aria-expanded", String(on)); links.classList.toggle("open", on); };
  burger.onclick = () => open(burger.getAttribute("aria-expanded") !== "true");
  links.addEventListener("click", (e) => { if (e.target.closest("a")) open(false); });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && links.classList.contains("open")) { open(false); burger.focus(); } });
}
document.querySelectorAll(".drop").forEach((d) => {
  const b = d.querySelector("button"), set = (on) => { b.setAttribute("aria-expanded", String(on)); d.classList.toggle("on", on); }, mouse = matchMedia("(hover:hover) and (min-width:1001px)");
  b.onclick = (e) => set(mouse.matches && e.detail ? true : b.getAttribute("aria-expanded") !== "true");
  d.onmouseenter = () => { if (mouse.matches) set(true); };
  d.onmouseleave = () => { if (mouse.matches) set(false); };
  d.addEventListener("focusout", (e) => { if (e.relatedTarget && !d.contains(e.relatedTarget)) set(false); });
  d.addEventListener("keydown", (e) => { if (e.key === "Escape") { set(false); b.focus(); } });
  document.addEventListener("click", (e) => { if (!d.contains(e.target)) set(false); });
});

// The notice. Its words are true today: nothing here tracks anyone. Accept or decline changes one thing, where the colours are kept.
const KEEP = "harmattan-keep", THEME = "harmattan-theme", box = $("notice");
if (box) {
  let chosen = null, back = null;
  try { chosen = localStorage.getItem(KEEP) || sessionStorage.getItem(KEEP); } catch { chosen = "no"; } // no storage, so nothing to ask about
  const choose = (yes) => {
    try {
      const theme = document.documentElement.dataset.theme;
      for (const s of [localStorage, sessionStorage]) { s.removeItem(KEEP); s.removeItem(THEME); }
      const s = yes ? localStorage : sessionStorage;
      s.setItem(KEEP, yes ? "yes" : "no"); if (theme) s.setItem(THEME, theme);
    } catch { /* private window */ }
    chosen = yes ? "yes" : "no"; box.hidden = true; if (back) back.focus();
  };
  const more = (on) => { $("more").hidden = !on; $("set").setAttribute("aria-expanded", String(on)); $("yes").textContent = on ? "Save" : "Accept"; $("keep").checked = chosen !== "no"; };
  $("set").onclick = () => more($("more").hidden);
  $("yes").onclick = () => choose($("more").hidden || $("keep").checked);
  $("no").onclick = () => choose(false);
  const again = $("choices"); again.hidden = false;
  again.onclick = () => { back = again; box.hidden = false; more(true); $("keep").focus(); };
  box.hidden = !!chosen;
}
