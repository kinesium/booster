const svg = (d, cls = "") => `<svg class="lucide ${cls}" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
const icon = {
  hand: svg('<path d="M18 11V6a2 2 0 0 0-4 0"/><path d="M14 10V4a2 2 0 0 0-4 0v2"/><path d="M10 10.5V6a2 2 0 0 0-4 0v8"/><path d="M18 8a2 2 0 1 1 4 0v6a8 8 0 0 1-8 8h-2c-2.8 0-4.5-.86-5.99-2.34l-3.6-3.6a2 2 0 0 1 2.83-2.82L7 15"/>'),
  self: svg('<polygon points="3 11 22 2 13 21 11 13 3 11"/>'),
  inbox: svg('<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>'),
  check: svg('<path d="M20 6 9 17l-5-5"/>'),
  reply: svg('<path d="M20 18v-2a4 4 0 0 0-4-4H4"/><path d="m9 17-5-5 5-5"/>'),
  undo: svg('<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>'),
  down: svg('<path d="m6 9 6 6 6-6"/>'),
  close: svg('<path d="M18 6 6 18"/><path d="m6 6 12 12"/>'),
  draw: svg('<path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/>'),
};
const mark = (name) => ({ harbor: '<span class="pmark" style="background-color:oklch(0.5 0.125 255);color:oklch(0.98 0.012 255)">ha</span>', slipway: '<span class="pmark" style="background-color:oklch(0.5 0.11 116);color:oklch(0.98 0.012 116)">sl</span>' })[name];
const ring = (share, extra = "") => `<svg class="self-ring ${extra}" viewBox="0 0 16 16"><circle class="all" cx="8" cy="8" r="6"/><circle class="gone-by" cx="8" cy="8" r="6" pathLength="1" stroke-dasharray="${share} 1"/>${extra ? '<circle class="in" cx="8" cy="8" r="2.6"/>' : ""}</svg>`;
const ringDone = `<svg class="self-ring state-of" viewBox="0 0 16 16"><circle class="gone-by" cx="8" cy="8" r="6.4"/><path d="M5.3 8.2 7.2 10l3.5-3.8" fill="none" stroke="oklch(0.83 0.1 292)" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
const line = (words, held = "") => `<p class="self-line ${held}">${icon.self}<span>${words}</span></p>`;
const lane = (words, n, right = "", sign = "") => `<p class="lane">${sign}${words} <span class="n">${n}</span>${right && `<span class="r">${right}</span>`}</p>`;

const words = "the search box finds a berth by its number but not by the name of the boat, my father types the name every time";
const brief = {
  title: "A boat's name finds its berth",
  changed: "The search finds a boat by its name, and shows the berth where it lies tonight. A part of the name is enough.",
  decisions: [
    ["A boat that left shows its last berth, in grey.", "it shows nothing"],
    ["Only the office finds boats by name.", "guests find them too"],
    ["Two boats of one name both show, with their length.", "only the one that is here now"],
  ],
  see: "In tonight's release, 1.8.3. Write “Alba” in the search box.",
  proof: "All 40 boats of the test harbor are found by name; before the change none was. PR #64 is merged and main is green.",
  gap: "Not tried on a real phone.",
  undo: "Takes back PR #64. No stored data changed.",
};
const decision = ([what, other], no) => `<div class="dec ${no ? "no" : ""}"><b>${what}</b><span class="alt">${no ? "You want: " : "Or: "}${other}</span><button type="button">${no ? "Changed" : "Change"}</button></div>`;
const decisions = brief.decisions.map((d) => decision(d)).join("");
const ways = `<div class="board-ways"><button class="btn primary">${icon.check}Accept</button><button class="btn">${icon.reply}Change</button><button class="btn">${icon.undo}Undo the work</button></div>`;

const card = (cls, body) => `<div class="board-card ${cls}">${body}</div>`;
const foot = (project, says, buttons = "") => `<div class="board-foot">${mark(project)}<span class="${buttons ? "board-age" : "board-start"}">${says}</span>${buttons}</div>`;
const doIt = (name, cls = "") => `<button class="board-do ${cls}">${name}</button>`;

const waiting = {
  map: { name: "The map opens at the harbor", goal: "Open the map at the zoom that shows every pier.", says: "Starts in 11 min", share: 0.27 },
  price: { name: "One unit for every price", goal: "Show each price per night, and none per metre.", says: "Held: two are in work in harbor", share: 1 },
};
const guided = [
  ["The list follows the summer hour", "Every tide of last June agrees with the table on the wall, in a test.", "slipway", "In line in “Which boat goes out first”"],
  ["A guest cancels without a call", "A test booking is cancelled from its mail.", "harbor", "Waits for “The booking page at night”"],
];
const guidedCards = (from) => guided.map(([name, more, project, says], i) => card("ready shaped", `<div class="board-top"><span class="board-turn">${from + i}</span><p class="board-name">${name}</p></div><p class="board-more">${more}</p>${foot(project, says)}`)).join("");
const ends = [
  { name: "Guests pay a deposit", kind: "stopped", word: "Stopped: a payment.", says: "The payment service costs 12 euro a month. Do I take it?", age: "20 min" },
  { name: brief.title, kind: "done", word: "Done, with 3 decisions.", says: "The search finds a boat by its name, and shows the berth where it lies tonight.", age: "1 h" },
  { name: "A note for the next shift", kind: "design", word: "Design ready.", says: "One field on top of the day list, in two pictures. Nothing is built.", age: "3 h" },
];
const endCard = (e, sign) => {
  const asks = e.kind === "stopped";
  const does = asks ? doIt("Answer", "asks") : e.kind === "design" ? doIt("Look", "main") : doIt("Change") + doIt("Accept", "main");
  return card(`you shaped ${asks ? "asks" : ""}`, `<div class="board-top">${sign(e)}<p class="board-name">${e.name}</p></div><p class="board-says"><span class="end-word">${e.word}</span> ${e.says}</p>${foot("harbor", e.age, does)}`);
};
const stateSign = (e) => (e.kind === "stopped" ? '<i class="state waiting"></i>' : e.kind === "design" ? icon.draw : icon.inbox);

const noteCard = (below) => `<div class="note-card"><input value="" placeholder="Title, if you have one"><p class="typed">${words}</p>${below}</div>`;
const project = `<button class="project-btn">${mark("harbor")}<span class="name">harbor</span>${icon.down}</button>`;
const island = (action, face) => `<div class="shade"></div><div class="island-layer"><div class="open-island on drawn" data-action="${action}"><div class="inside"><div class="face" data-action="${action}">${face}</div></div></div></div>`;
const inside = `<h4>Your words</h4><p class="said">${words}</p>`;

const boards = {
  a: {
    ready: `<header class="board-head"><h3>Ready<span class="n">4</span></h3><button class="icon-btn" title="Pause every start on this machine">${svg('<rect x="14" y="4" width="4" height="16" rx="1"/><rect x="6" y="4" width="4" height="16" rx="1"/>')}</button><span class="sub">2 start by themselves</span></header><div class="board-list">${Object.values(waiting).map((w, i) => card("ready shaped", `<div class="board-top"><span class="board-turn">${i + 1}</span><p class="board-name">${w.name}</p></div><p class="board-more">${w.goal}</p><div class="board-foot">${mark("harbor")}${line(w.says, i ? "held" : "")}</div>`)).join("")}${guidedCards(3)}</div>`,
    you: `<header class="board-head"><h3>For you<span class="n">3</span></h3><span class="sub">3 of 5, then no new one starts</span></header><div class="board-list">${ends.map((e) => endCard(e, stateSign).replace('<div class="board-foot">', `<div class="board-foot"><span class="on-self" style="display:grid;width:13px">${icon.self.replace('width="24" height="24"', 'width="13" height="13"')}</span>`)).join("")}</div>`,
    work: (el) => el.querySelector(".pmark").insertAdjacentHTML("beforebegin", `<span class="on-self" style="display:grid;flex:none;width:13px;margin-top:3px">${icon.self.replace('width="24" height="24"', 'width="13" height="13"')}</span>`),
  },
  b: {
    ready: `<header class="board-head"><h3>Ready<span class="n">4</span></h3><span class="sub">in your order</span></header><div class="board-list">${Object.values(waiting).map((w, i) => card("ready shaped", `<div class="board-top">${ring(w.share)}<p class="board-name">${w.name}</p></div><p class="board-more">${w.goal}</p>${foot("harbor", w.says)}`)).join("")}${guidedCards(1)}</div>`,
    you: `<header class="board-head"><h3>For you<span class="n">3</span></h3><span class="sub">1 question, 2 results</span></header><div class="board-list">${ends.map((e) => endCard(e, (x) => (x.kind === "stopped" ? stateSign(x) : x.kind === "done" ? ringDone : `<span class="on-self pen">${icon.draw}</span>`))).join("")}</div>`,
    work: (el) => (el.querySelector(".state").outerHTML = ring(1, "state-of")),
  },
  c: {
    ready: `<header class="board-head"><h3>Ready<span class="n">4</span></h3><span class="sub">in your order</span></header><div class="board-list">${lane("Start by themselves", 2, "", icon.self)}${Object.values(waiting).map((w) => card("ready shaped", `<div class="board-top"><p class="board-name">${w.name}</p></div><p class="board-more">${w.goal}</p>${foot("harbor", w.says)}`)).join("")}${lane("Given by you", 2)}${guidedCards(1)}</div>`,
    you: `<header class="board-head"><h3>For you<span class="n">3</span></h3><span class="sub">1 question, 2 results</span></header><div class="board-list">${lane("Briefs", 3, "at 5 no new one starts", icon.self)}${ends.map((e) => endCard(e, stateSign)).join("")}</div>`,
    work: null,
  },
};

window.selfForms = {
  a: {
    name: "A switch, and the brief in the card",
    says: "The mode is a switch in the note box, beside the Project. A card says it with a small arrow and a line of words. The brief opens beside the card, in the sheet that you know.",
    note: island("note", `<div class="note-face">${noteCard(`<div class="note-line">${project}<div class="ways"><button aria-pressed="false">${icon.hand}Guided</button><button aria-pressed="true" class="is-self">${icon.self}Autonomous</button></div></div>`)}<footer><span class="note-says">An agent starts it by itself, 15 minutes after it has a goal, and brings you a brief.</span><button class="act first">Keep the note<kbd>Cmd+Enter</kbd></button></footer></div>`),
    brief: `<article class="board-sheet on-glass of-glass brief"><header><span class="board-project">${mark("harbor")}<span>harbor</span></span><span class="board-topic dim">For you</span><span class="on-self" style="display:flex;gap:4px;align-items:center">${icon.self.replace('width="24" height="24"', 'width="13" height="13"')}Autonomous</span><button class="icon-btn">${icon.close}</button></header><h3>${brief.title}</h3><div class="board-body"><h4>What changed</h4><p class="big">${brief.changed}</p><h4>Decided for you</h4>${decisions}<h4>How to see it</h4><p>${brief.see}</p><h4>The proof</h4><p>${brief.proof} ${brief.gap}</p><h4>To undo it</h4><p>${brief.undo}</p>${inside}</div>${ways}</article>`,
  },
  b: {
    name: "Two ways to keep a note, and a page for the briefs",
    says: "The note box has a second button and key, so the yes is an act and no switch can stay on. A ring stands in place of the card's number and fills in the 15 minutes. The briefs have a page over the Board: what changed at the left, the decisions at the right, one after the other.",
    note: island("note", `<div class="note-face">${noteCard(`<div class="note-line">${project}</div>`)}<footer class="tall"><span class="note-says">An agent that does it starts by itself, 15 minutes after the note has a goal, and brings you a brief.</span><div class="two"><button class="act self-do">${ring(0.7)}Let an agent do it<kbd>Cmd+Shift+Enter</kbd></button><button class="act first">Keep the note<kbd>Cmd+Enter</kbd></button></div></footer></div>`),
    brief: `<section class="brief-page"><nav><h3>For you <span class="n">3</span></h3>${ends.map((e) => `<div class="at ${e.kind === "done" ? "on" : ""}"><b>${e.name}</b><small>${e.kind === "stopped" ? '<i class="state waiting"></i>' : mark("harbor")}${e.word.replace(/\.$/, "")}</small></div>`).join("")}<p class="foot-note">3 of 5 wait. At five no new card starts by itself.</p></nav><article class="brief"><header>${mark("harbor")}harbor · done today 20:51 · worked 34 min</header><h2>${brief.title}</h2><div class="cols"><div><h4>What changed</h4><p class="big">${brief.changed}</p><h4>How to see it</h4><p>${brief.see}</p><h4>The proof</h4><p>${brief.proof}</p><p>${brief.gap}</p><h4>To undo it</h4><p>${brief.undo}</p></div><div><h4>Decided for you</h4>${decision(brief.decisions[0])}${decision(brief.decisions[1], true)}${decision(brief.decisions[2])}${inside}<h4>The goal that the agent wrote</h4><p>The search knows only berths. Find a berth by the name of the boat in it.</p></div></div><div class="board-ways"><button class="btn primary">${icon.reply}Send 1 change</button><button class="btn">${icon.check}Accept as it is</button><button class="btn">${icon.undo}Undo the work</button></div></article></section>`,
  },
  c: {
    name: "Two ways out of the note, and the brief in the island",
    says: "The note stands beside the two places where it can go, with a line to the chosen one. On the Board the cards that run by themselves have a group of their own. The briefs come in the island as questions do, with a dot for each that waits.",
    note: island("note", `<div class="note-face with-ways"><div class="note-paths">${noteCard(`<div class="note-line">${project}</div>`)}<div class="to"><div class="taker"><b>${icon.inbox}Inbox<kbd>Cmd+Enter</kbd></b><p>It waits there until you move it to Ready.</p></div><div class="taker on"><b><span class="on-self" style="display:grid">${icon.self}</span>An agent<kbd>Cmd+Shift+Enter</kbd></b><p>It starts by itself, 15 minutes after the note has a goal, and brings you a brief.</p></div></div><svg viewBox="0 0 820 224" preserveAspectRatio="none"><path d="M446 112H464Q476 112 476 100V79Q476 67 488 67H518" stroke="color-mix(in oklab, white 24%, transparent)" stroke-width="1.5"/><path d="M446 112H464Q476 112 476 124V147Q476 159 488 159H518" stroke="oklch(0.83 0.1 292)" stroke-width="2"/></svg></div></div>`),
    brief: island("done", `<div class="brief-face brief"><header>${mark("harbor")}harbor · done today 20:51<span class="r">1 of 3 <i class="on"></i><i></i><i></i></span></header><h2>${brief.title}</h2><p class="big">${brief.changed}</p><h4>Decided for you</h4>${decisions}<div class="three"><div><h4>How to see it</h4><p>${brief.see}</p></div><div><h4>The proof</h4><p>40 of 40 boats are found by name. PR #64 is merged, main is green. ${brief.gap}</p></div><div><h4>To undo it</h4><p>${brief.undo}</p></div></div><div class="board-ways"><button class="act first">${icon.check.replace('width="24" height="24"', 'width="15" height="15"')}Accept<kbd>Enter</kbd></button><button class="act">Change</button><button class="act">Undo the work</button><button class="act" style="margin-left:auto">Next<kbd>Right</kbd></button></div></div>`),
  },
};

const readyInbox = { a: line("Needs from you: what counts as late?", "held"), b: '<p class="board-aside needs"><span>Needs from you: what counts as late?</span></p>', c: line("Needs from you: what counts as late?", "held") };

window.drawSelf = (v, state) => {
  const more = window.selfStates?.[state];
  const page = document.createElement("div");
  page.innerHTML = window.boardPage;
  const col = (name) => page.querySelector(`.board-col.${name}`);
  col("ready").innerHTML = boards[v].ready;
  col("you").innerHTML = boards[v].you;
  const agents = [...col("work").querySelectorAll(".board-card")];
  const own = boards[v].work;
  for (const [i, name] of [[0, "Smaller photos where the signal is weak"], [4, "The bookings of a day on paper"]]) {
    const el = agents[i];
    el.querySelector(".board-name").textContent = name;
    el.querySelector(".pmark").outerHTML = mark("harbor");
    own?.(el);
  }
  if (v === "c") {
    const list = col("work").querySelector(".board-list");
    list.innerHTML = lane("By themselves", 2, "", icon.self) + agents[0].outerHTML + agents[4].outerHTML + lane("Given by you", 5) + agents.filter((_, i) => i !== 0 && i !== 4).map((e) => e.outerHTML).join("");
  }
  const lone = [...col("inbox").querySelectorAll(".board-card")][0];
  lone.className = "board-card inbox shaped";
  lone.innerHTML = `<div class="board-top short">${v === "b" ? ring(0) : ""}<div class="board-text"><p class="board-name">Say when a boat is late</p>${readyInbox[v]}</div><span class="board-side">${mark("harbor")}<span class="board-age">1 h</span></span></div>`;
  const win = page.querySelector(".window");
  win.classList.add("self");
  win.style.cssText = "width:1440px;height:900px";
  const place = page.querySelector(".island-place");
  const room = { start: 165, closed: 165, note: v === "c" ? 330 : 165, brief: v === "c" ? 250 : 0 }[state] ?? 0;
  place.style.cssText = `--bead-shift: ${room}px; --sign-shift: ${room}px`;
  win.insertAdjacentHTML("beforeend", state === "note" ? window.selfForms[v].note : state === "brief" ? window.selfForms[v].brief : more?.over ?? "");
  more?.board?.(page);
  return page.innerHTML;
};

const arrow = `<span class="on-self" style="display:grid;width:13px">${icon.self.replace('width="24" height="24"', 'width="13" height="13"')}</span>`;
const small = (d) => d.replace('width="24" height="24"', 'width="14" height="14"');
const works = '<i class="state working"></i>';
const pair = (a, b) => `<span class="pair">${a}${b}</span>`;
window.selfMarks = {
  names: ["Needs you", "Starts soon", "Held", "In work", "Done", "Design ready"],
  a: [arrow, arrow, arrow, pair(works, arrow), pair(small(icon.inbox), arrow), pair(small(icon.draw), arrow)],
  b: [ring(0), ring(0.27), ring(1), ring(1, "state-of"), ringDone, `<span class="on-self pen">${icon.draw}</span>`],
  c: ["", "", "", works, small(icon.inbox), small(icon.draw)],
};
