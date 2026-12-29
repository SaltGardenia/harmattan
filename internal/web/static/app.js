"use strict";
const AREA = { patients: "Patients", vaccines: "Vaccines", medicines: "Medicines", insurance: "Insurance", codes: "Diagnoses and lab results" };
let latest = 0, list = [], now = null;

// wrong lets a person write up a rule that looks wrong. Nothing is sent: they copy it and share it themself.
const wrong = (asOf) => (c) => {
  const d = el("details", null, "wrong"), id = `w-${c.code}`;
  const expect = el("select"), because = el("textarea", null, "short"), out = el("div"), says = el("label", "What should the answer be?"), why = el("label", "Why? Leave out real names, numbers and places.");
  for (const v of ["accept", "flag", "reject"]) { const o = el("option", NAME[v]); o.value = v; expect.append(o); }
  expect.id = says.htmlFor = `${id}-e`; because.id = why.htmlFor = `${id}-b`;
  out.setAttribute("aria-live", "polite");
  const go = button("Write it up", "quiet", async () => {
    let example;
    try { example = JSON.parse($("record").value); } catch { out.replaceChildren(el("p", "This needs one record or one bundle in the record box.")); return; }
    try {
      const body = await ask("api/wrong-rule" + (asOf ? "?asOf=" + asOf : ""), { code: c.code, expect: expect.value, because: because.value, example });
      const text = el("textarea"); text.readOnly = true; text.value = body.text; text.setAttribute("aria-label", "Your write-up");
      const b = button("Copy", "main", () => { text.select(); copy(b, text.value); });
      out.replaceChildren(el("p", "Read this before you share it. Nothing was sent."), text, b);
    } catch (e) { out.replaceChildren(el("p", problem(e))); }
  });
  d.append(el("summary", "This rule looks wrong"), says, expect, why, because, go, out);
  return d;
};

async function check(asOf) {
  const mine = ++latest, b = $("check");
  b.setAttribute("aria-busy", "true");
  try {
    const r = await ask("api/check" + (asOf ? "?asOf=" + asOf : ""), $("record").value);
    if (mine !== latest) return;
    $("out").replaceChildren(...answer(r, (c) => { const both = document.createDocumentFragment(); both.append(more(c, "docs/"), wrong(asOf)(c)); return both; }), el("p", `Checked against ${r.standard}. ${r.notice}`, "soft"));
    $("out").scrollTop = 0;
    point(r);
    $("note").textContent = r.invented ? "Marked as invented." : "Not marked as invented. Use made-up patients only.";
  } catch (e) {
    if (mine !== latest) return;
    $("note").textContent = "";
    $("out").replaceChildren(el("p", problem(e)));
  } finally { if (mine === latest) b.removeAttribute("aria-busy"); }
}

// The record is coloured behind the text box, line by line. A very large record stays plain, so typing never waits.
const TOKEN = /("(?:[^"\\]|\\.)*")(\s*:)?|\b(?:true|false|null)\b|-?\d[\d.eE+-]*/g, PLAIN = 200000;
let hits = new Map();

function painted(line, kind) {
  const out = el("span", null, kind ? `row ${kind}` : "row"); let last = 0;
  for (const m of line.matchAll(TOKEN)) {
    out.append(line.slice(last, m.index), el("span", m[1] || m[0], m[1] ? (m[2] ? "k" : "s") : "n"), m[2] || "");
    last = m.index + m[0].length;
  }
  out.append(line.slice(last) || (last ? "" : "\u200b"));
  return out;
}

function lines() {
  const text = $("record").value, all = text.split("\n"), plain = text.length > PLAIN;
  $("lines").replaceChildren(...all.map((_, i) => el("span", String(i + 1), hits.get(i + 1))));
  $("record").classList.toggle("plain", plain);
  $("paint").replaceChildren(...(plain ? [] : all.map((l, i) => painted(l, hits.get(i + 1)))));
  follow();
}

function follow() { for (const id of ["lines", "paint"]) $(id).scrollTop = $("record").scrollTop; $("paint").scrollLeft = $("record").scrollLeft; }

// point marks the lines an answer is about, and brings the first into view.
function point(r) {
  hits = new Map();
  for (const c of [...r.causes].reverse()) for (const n of r.lines[c.code] || []) hits.set(n, c.answer);
  lines();
  const first = Math.min(...hits.keys()), box = $("record"), one = parseFloat(getComputedStyle(box).lineHeight);
  if (hits.size && (first * one < box.scrollTop || (first + 1) * one > box.scrollTop + box.clientHeight)) { box.scrollTop = Math.max(0, (first - 4) * one); follow(); }
}

function mark(s) {
  now = s;
  document.querySelectorAll("#cases .item").forEach((b) => b.setAttribute("aria-pressed", String(!!s && b.dataset.code === s.code)));
  $("case").value = s ? s.code : "";
}

function pick(s, keep) {
  mark(s);
  $("record").value = JSON.stringify(s.record, null, 2); $("record").scrollTop = $("record").scrollLeft = 0; hits = new Map(); lines();
  if (!keep) history.replaceState(null, "", "?case=" + s.code); // the address names the case, never a record
  check(s.asOf);
}

$("check").onclick = async () => { await check(now ? now.asOf : ""); if (innerWidth <= 760) $("out").scrollIntoView({ block: "center" }); };
$("record").oninput = () => { hits = new Map(); lines(); };
$("record").onscroll = follow;
$("record").onkeydown = (e) => { if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); $("check").click(); } };
$("tidy").onclick = () => { try { $("record").value = JSON.stringify(JSON.parse($("record").value), null, 2); hits = new Map(); lines(); $("note").textContent = "Tidied. The content is the same."; } catch { $("note").textContent = "This is not complete JSON yet, so it was left alone."; } };
$("open").onclick = () => $("file").click();
$("file").onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = "";
  if (!f) return;
  if (f.size > 20 * 1024 * 1024) { $("note").textContent = "That file is over 20 MB. Split it into smaller files."; return; }
  mark(null); history.replaceState(null, "", location.pathname);
  $("record").value = await f.text(); hits = new Map(); lines(); check("");
};
$("case").onchange = (e) => { const s = list.find((x) => x.code === e.target.value); if (s) pick(s); };
$("find").oninput = (e) => {
  const want = e.target.value.trim().toLowerCase(); let any = false;
  document.querySelectorAll("#cases section").forEach((g) => { let some = false; g.querySelectorAll(".item").forEach((b) => { b.hidden = !b.dataset.words.includes(want); some = some || !b.hidden; }); g.hidden = !some; any = any || some; });
  $("none").hidden = any;
};
(async () => {
  try {
    const res = await fetch("api/situations"); list = await res.json();
    $("history").hidden = res.headers.get("X-Harmattan-Role") !== "manager";
    const own = el("option", "Your own record"); own.value = ""; $("case").append(own);
    for (const [area, name] of Object.entries(AREA)) {
      const box = el("section"), group = el("optgroup"); group.label = name; box.append(el("h3", name));
      for (const s of list.filter((x) => x.area === area)) {
        const b = button("", "item", () => pick(s)), o = el("option", s.title); o.value = s.code; group.append(o);
        b.dataset.code = s.code; b.dataset.words = `${s.title} ${s.code}`.toLowerCase();
        b.append(shape(s.expect), el("span", s.title), el("span", `. Answer: ${NAME[s.expect]}`, "sr")); box.append(b);
      }
      $("cases").append(box); $("case").append(group);
    }
    const none = el("p", "No case has those words.", "hint"); none.id = "none"; none.hidden = true; $("cases").append(none);
    const want = new URLSearchParams(location.search).get("case");
    pick(list.find((s) => s.code === want) || list.find((s) => s.code === "unnamed-baby"), true);
    const on = document.querySelector("#cases [aria-pressed=true]"); if (on) on.scrollIntoView({ block: "nearest" });
  } catch (e) { $("out").replaceChildren(el("p", problem(e))); }
})();
