"use strict";
const WORD = { pass: "Pass", fail: "Fail", not_tested: "Not tested" };
let shown = "", drawn = "", seen = 0, busy = false;

async function act(path, body) {
  if (busy) return;
  busy = true;
  try { drawn = ""; draw(await ask(path, body)); } catch (e) { lost(e); } finally { busy = false; }
}

const begin = (code) => { shown = code; seen = 0; act("api/test/start", { code }); };

function lost(e) {
  drawn = "";
  $("now").replaceChildren(el("p", problem(e), "said"));
}

function came(s) {
  const n = s.arrived.Patient || 0, d = s.arrived.Immunization || 0, total = n + d;
  const text = total ? "Arrived: " + [n && `${n} patient${n > 1 ? "s" : ""}`, d && `${d} dose${d > 1 ? "s" : ""}`].filter(Boolean).join(", ") : "Nothing has arrived yet";
  const line = el("p", null, "came" + (total ? "" : " waiting") + (total > seen ? " new" : ""));
  line.append(el("i"), text);
  seen = total;
  return line;
}

function draw(s) {
  const next = JSON.stringify([s.current, s.arrived, s.tests, s.notes, shown]);
  if (next === drawn) return;
  drawn = next;
  if (s.current) shown = s.current;
  const at = document.activeElement && document.activeElement.dataset.code;
  $("cases").replaceChildren(...s.tasks.map((t, i) => {
    const r = s.tests[i], b = button("", "item", () => begin(t.code));
    b.dataset.code = t.code;
    b.setAttribute("aria-pressed", String(t.code === shown));
    b.append(el("span", t.title));
    if (r.what !== "Not tried.") b.append(el("span", WORD[r.result], "mark " + r.result));
    return b;
  }));
  if (at) document.querySelector(`[data-code="${at}"]`).focus();
  const i = s.tasks.findIndex((t) => t.code === shown), t = s.tasks[i], parts = [];
  if (!t) {
    parts.push(el("p", "Start with an ordinary child. If that arrives, your software is connected.", "ask"), button("Start", "main", () => begin(s.tasks[0].code)));
  } else if (s.current) {
    const cards = el("div", null, "cards");
    for (const g of t.groups) {
      const c = el("div", null, "card"), dl = el("dl");
      for (const [k, v] of g.lines) { const row = el("div"); row.append(el("dt", k), el("dd", v)); dl.append(row); }
      c.append(el("h3", g.title), dl); cards.append(c);
    }
    const bar = el("div", null, "bar"), stopped = () => act("api/test/done", { stopped: true }), sent = () => act("api/test/done", { stopped: false });
    const stop = t.expect === "stop";
    bar.append(button("My software stopped me", stop ? "main" : "quiet", stopped), button(stop ? "It let me send it" : "I have sent it", stop ? "quiet" : "main", sent));
    if (!stop) bar.prepend(bar.lastChild);
    parts.push(el("h2", t.title), el("p", t.do, "ask"), cards, came(s), bar);
  } else {
    const r = s.tests[i], kind = { pass: "accept", fail: "reject" }[r.result] || "";
    const head = el("h2"); head.append(el("span", WORD[r.result], "word"), " " + t.title);
    const box = el("article", null, "cause " + kind);
    box.append(head, el("p", r.what, "said"));
    if (r.why) box.append(el("p", r.why));
    if (r.fix) { const p = el("p"); p.append(el("strong", "Fix: "), r.fix); box.append(p); }
    const bar = el("div", null, "bar"), left = s.tasks.find((x, j) => j > i && s.tests[j].what === "Not tried.") || s.tasks.find((x, j) => s.tests[j].what === "Not tried.");
    if (left) bar.append(button("Next: " + left.title, "main", () => begin(left.code)));
    bar.append(button("Try again", "quiet", () => begin(t.code)));
    parts.push(box, bar);
  }
  $("now").replaceChildren(...parts);
  $("headline").textContent = s.headline;
  $("done").textContent = `${s.tests.filter((x) => x.what !== "Not tried.").length} of ${s.tests.length} tried`;
  $("notes").replaceChildren(...s.notes.map((n) => el("li", n)));
  $("notice").textContent = s.notice;
}

$("address").textContent = location.origin + "/fhir";
$("copy").onclick = () => copy($("copy"), $("address").textContent, $("address"));
const watch = async () => { if (busy || document.hidden) return; try { const s = await ask("api/test"); if (!busy) draw(s); } catch (e) { if (!busy) lost(e); } };
watch(); setInterval(watch, 1000);
