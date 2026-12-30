const svg = (d) => `<svg class="lucide" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
const chevron = svg('<path d="m9 18 6-6-6-6"/>');
const cross = svg('<path d="M18 6 6 18"/><path d="m6 6 12 12"/>');
const hues = { harbor: ["ha", 255, 0.125], ledger: ["le", 48, 0.12], tally: ["ta", 180, 0.088], fieldnotes: ["fi", 320, 0.14] };
const mark = (project) => {
  const [letters, hue, chroma] = hues[project];
  return `<span class="pmark" style="background-color:oklch(0.5 ${chroma} ${hue});color:oklch(0.98 0.012 ${hue})">${letters}</span>`;
};
const act = (name, cls = "") => `<button class="board-do ${cls}">${name}</button>`;

const found = [
  { project: "harbor", title: "A booking at midnight gets yesterday's date", wrong: "A guest who books after midnight reads the wrong day in the mail.", fresh: true },
  { project: "harbor", title: "Two taps on Pay make two bookings", wrong: "On a slow phone one guest can take the same berth twice.", fresh: true },
  { project: "harbor", title: "The map shows a closed pier as free", wrong: "A guest can choose a berth where no boat may lie." },
  { project: "ledger", title: "A refund counts as income in March", wrong: "The sum of the month is too high after each refund.", fresh: true },
  { project: "ledger", title: "The PDF cuts off its last line", wrong: "A year with 40 entries prints 39 of them." },
  { project: "tally", title: "An empty category stays in the list", wrong: "You scroll past names that hold nothing." },
];
const counts = { harbor: 9, ledger: 5, tally: 3 };
const total = Object.values(counts).reduce((a, b) => a + b);
const news = found.filter((f) => f.fresh).length;

const tile = (f, at) => `<div class="board-card shaped found ${at ? "at" : ""}"><p class="board-name">${f.fresh ? '<i class="fresh"></i>' : ""}${f.title}</p><p class="wrong">${f.wrong}</p>${at ? `<div class="do">${act("Start", "main")}${act("Take")}${act("Close")}</div>` : ""}</div>`;
const byProject = (at) => Object.keys(counts).map((p) => {
  const own = found.filter((f) => f.project === p);
  return `<p class="of-project">${mark(p)}<span>${p}</span><span class="n">${counts[p]}</span>${act(`Start all ${counts[p]}`)}</p>`
    + own.map((f) => tile(f, at && f === found[1])).join("")
    + `<p class="more-found">${counts[p] - own.length} more</p>`;
}).join("") + `<section class="board-group later"><div class="board-row">${chevron}<div class="board-text"><p class="board-gname"><b>Deferred</b><span class="n">6</span></p><p class="board-about">4 wait for something that they name</p></div></div></section>`;

const row = (open) => `<section class="board-group agents ${open ? "open" : ""}"><div class="board-row">${chevron}<div class="board-text"><p class="board-gname"><b>From agents</b><span class="n">${total}</span></p><p class="board-about"><span class="new">${news} new</span>, faults that they found and did not start</p></div><span class="board-side"><span class="board-marks">${Object.keys(counts).map(mark).join("")}</span></span></div>${open ? byProject(true) : ""}</section>`;
const sides = (agents) => `<div class="sides"><button aria-pressed="${!agents}">Yours<span class="n">26</span></button><button aria-pressed="${!!agents}">From agents<span class="n">${total}</span><i class="fresh"></i></button></div>`;

const sheet = (left, top) => `<article class="board-sheet drawn on-glass" style="left:${left}px;top:${top}px"><header><span class="board-project">${mark("harbor")}<span>harbor</span></span><span class="board-topic dim">From agents</span><button class="icon-btn">${cross}</button></header><h3>${found[1].title}</h3><div class="board-body"><h4>What is wrong</h4><p>${found[1].wrong}</p><h4>Done when</h4><p>Two quick taps in a test make one booking, and the change is merged.</p><p class="folded">${chevron}For the agent: the proof, and 3 places in the code</p></div><div class="board-ways"><button class="btn primary">Start</button><button class="btn">Take</button><button class="btn">Close</button></div></article>`;

const stopped = `<div class="board-card you shaped asks"><div class="board-top"><span class="state waiting"></span><p class="board-name">Guests pay a deposit</p></div><p class="board-says">Step 3 of 5 stopped at a payment. The service costs 12 euro a month. Do I take it?</p><div class="board-foot">${mark("harbor")}<span class="board-age">20 min</span>${act("Answer", "asks")}</div></div>`;

window.apartForms = {
  a: { name: "A. One row in Inbox", says: "From agents is a group as the others are. Closed it is one line with what is new, and it opens in place by Project. Your cards keep their places." },
  b: { name: "B. Two sides of Inbox", says: "The form that was picked. A switch under the name shows your cards or those of agents, one of the two at a time. Each side has the whole height, and the switch says what is new on the other." },
  c: { name: "C. Two halves", says: "Your cards stand above and the agents' cards always below them. You see both without a click, and each has half of the height." },
};

window.drawApart = (form, open) => {
  const page = document.createElement("div");
  page.innerHTML = window.boardPage;
  const inbox = page.querySelector(".board-col.inbox"), list = inbox.querySelector(".board-list"), head = inbox.querySelector(".board-head");
  const close = list.querySelector(".board-group.close");
  if (form === "a") {
    head.querySelector(".n").textContent = 26 + total;
    close.insertAdjacentHTML("beforebegin", row(open));
    if (open) list.querySelectorAll(".board-group.topic, .board-group.new").forEach((g) => g.classList.remove("open"));
  }
  if (form === "b") {
    head.insertAdjacentHTML("beforeend", sides(open));
    if (open) {
      list.innerHTML = byProject(true);
      head.querySelector(".n").textContent = total;
      head.querySelector(".sub").textContent = `${news} new since you looked`;
    }
  }
  if (form === "c") {
    inbox.classList.add("halves");
    list.insertAdjacentHTML("afterend", `<section class="lower"><header class="board-head"><h3>From agents<span class="n">${total}</span></h3><span class="sub">${news} new</span></header><div class="board-list">${byProject(open)}</div></section>`);
  }
  const plan = [...page.querySelectorAll(".board-col.work .board-card")].find((c) => c.textContent.includes("2 of 5"));
  plan.querySelector(".board-line").textContent = "Step 3: the colours of the calendar";
  const you = page.querySelector(".board-col.you .board-list");
  you.firstElementChild.outerHTML = stopped;
  const win = page.querySelector(".window");
  win.style.cssText = "width:1440px;height:900px";
  if (open === "sheet") win.insertAdjacentHTML("beforeend", sheet(form === "b" ? 548 : 640, form === "b" ? 262 : 330));
  return page.innerHTML;
};
