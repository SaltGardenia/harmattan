"use strict";
let drawn = "", busy = false, hasKey = false;

function lost(e) {
  drawn = "";
  $("now").replaceChildren(el("p", problem(e), "said"));
}

async function set(body, path = "api/practice", tell = lost) {
  if (busy) return;
  busy = true;
  try { drawn = ""; draw(await ask(path, body)); } catch (e) { tell(e); } finally { busy = false; }
}

const answers = (e) => e.status ? String(e.status) : "None";
function notes(e, titles) {
  const out = [];
  if (e.fault) out.push(titles[e.fault]);
  if (e.guarded) out.push("Guarded against repeats");
  if (e.rules.length) out.push("Rules: " + e.rules.join(", "));
  return out.join(". ");
}

function draw(s) {
  const next = JSON.stringify(s);
  if (next === drawn) return;
  drawn = next;
  const at = document.activeElement && document.activeElement.dataset.fault;
  const all = [{ code: "", title: "Nothing. All is well", good: "" }, ...s.faults], titles = {};
  $("faults").replaceChildren(...all.map((f) => {
    titles[f.code] = f.title;
    const b = button("", "item");
    b.append(el("span", f.title)); b.dataset.fault = f.code || "none";
    b.setAttribute("aria-pressed", String(f.code === s.fault));
    b.onclick = () => set({ fault: f.code, times: Number($("times").value) });
    return b;
  }));
  if (at) document.querySelector(`[data-fault="${at}"]`).focus();
  const on = s.faults.find((f) => f.code === s.fault), box = el("article", null, "cause " + (on ? "flag" : "accept"));
  const head = el("h2"); head.append(el("span", on ? on.title : "The exchange is working", "word"));
  box.append(head);
  if (on) box.append(el("p", "Good software: " + on.good[0].toLowerCase() + on.good.slice(1)), el("p", s.left ? `For the next ${s.left} request${s.left > 1 ? "s" : ""}.` : "Until you switch it off.", "soft"));
  else box.append(el("p", "Choose what goes wrong, then use your software as usual."));
  $("now").replaceChildren(box);
  $("own").hidden = !!s.inFrontOf;
  if (s.inFrontOf) { $("about").textContent = "Requests pass through here to " + s.inFrontOf + ". Break something and see what your software does."; }
  $("strict").checked = s.strict; $("signin").checked = s.signIn; $("auth").hidden = !s.signIn;
  if (s.hasKey !== hasKey) { hasKey = s.hasKey; $("haskey").textContent = hasKey ? "A key is in use." : ""; }
  $("log").tBodies[0].replaceChildren(...s.log.map((e) => {
    const r = el("tr");
    const time = new Date(e.at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23" });
    for (const [k, v] of [["Time", time], ["Request", e.method + " " + e.path], ["Sent", e.sent], ["Answer", answers(e)], ["Notes", notes(e, titles)]]) { const c = el("td", v); c.dataset.label = k; if (!v) c.className = "none"; r.append(c); }
    return r;
  }));
  $("log").hidden = !s.log.length; $("empty").hidden = !!s.log.length;
  $("notes").replaceChildren(...s.notes.map((n) => el("li", n)));
  $("count").textContent = s.inFrontOf ? "" : `${s.records} record${s.records === 1 ? "" : "s"} held`;
}

$("address").textContent = location.origin + "/fhir";
$("token").textContent = location.origin + "/auth/token";
$("copy").onclick = () => copy($("copy"), $("address").textContent, $("address"));
$("strict").onchange = (e) => set({ strict: e.target.checked });
$("signin").onchange = (e) => set({ signIn: e.target.checked });
$("addkey").onclick = () => { // the message stays by the box, and the box never keeps a key
  const say = (e) => { $("haskey").textContent = e.message; };
  let key;
  try { key = JSON.parse($("key").value); } catch { say(new Error("Paste one public key as a JWK.")); return; }
  $("key").value = ""; hasKey = false;
  set({ key }, "api/practice", say);
};
$("reset").onclick = () => set({}, "api/practice/reset");
const watch = async () => { if (busy || document.hidden) return; try { const s = await ask("api/practice"); if (!busy) draw(s); } catch (e) { if (!busy) lost(e); } };
watch(); setInterval(watch, 1000);
