/* Three places for the threads of an Agent and for a report, with the markup and the classes of the real page. */
(() => {
  const I = window.talkIcons, { hue, threads, report, said, typing, forYou } = window.threadWorld;
  const mark = (a) => `<span class="pmark" style="background-color:oklch(0.5 0.125 ${hue[a][1]});color:oklch(0.98 0.012 ${hue[a][1]})">${hue[a][0]}</span>`;
  const state = (s) => (s === "asleep" ? `<span class="state asleep">${I.Moon}</span>` : s === "done" ? `<span class="thr-check">${I.Check}</span>` : s === "not-done" ? `<span class="thr-check not">${I.X}</span>` : `<span class="state ${s === "stuck" ? "waiting" : s}"></span>`);
  const key = (icon, on) => `<span class="glass-key" aria-pressed="${!!on}">${I[icon]}</span>`;
  const id = (one) => (one.id ? `<span class="thr-id">${one.id}</span>` : "");
  const here = threads.find((t) => t.here);

  const strip = (what) => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span></div>
    <div class="island-place"><div class="island"><span class="who">${state("idle")}<strong>harbor</strong><span class="what">${what}</span></span></div><span class="bead">3</span></div>
    <div class="end on-glass">${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>`;
  const dock = `<footer class="dock"><div class="view-keys">${key("Network", true)}${key("Layers")}</div><div class="view-keys">${key("SquareTerminal")}</div><span class="fill"></span></footer>`;

  const line = ([kind, a, b, c]) => (kind === "tool" ? `<p class="tool"><b>${a}</b>(${b})</p><p class="out">${c}</p>` : `<p class="${kind}">${a}</p>`);
  const terminal = `<div class="talk-term">${said.map(line).join("")}<div class="prompt">${typing}<i></i></div><p class="foot">? for shortcuts</p></div>`;

  const row0 = (end = "") => `<nav class="thr-tabs">${threads.map((t) => `<button class="thr-tab ${t.state}" aria-current="${!!t.here}">${state(t.state)}<span>${t.name}</span></button>`).join("")}<span class="thr-new">${I.Plus}</span>${end}</nav>`;
  const tabs = row0();
  const facts = `<p>${report.says}</p><dl><dt>Proof</dt><dd>${report.proof}</dd><dt>Not checked</dt><dd>${report.left}</dd><dt>Next step</dt><dd>${report.next}</dd></dl><div class="thr-acts"><button class="thr-go">Start the next step</button><button>Seen</button></div>`;
  const card = (cls) => `<section class="thr-card ${cls}"><h3>${state("done")}<b>${report.name}</b>${id(report)}<span class="end">${report.when}</span></h3>${facts}</section>`;

  /* The tree: today's rows, and in form B the threads with the work that each one started. */
  const row = (s, name, end = "", cls = "") => `<button class="gr ${cls}">${state(s)}<span class="name">${name}</span>${end && `<span class="end ${s === "waiting" ? "held" : ""}">${end}</span>`}</button>`;
  const group = (agent, s, topic, rows, on) => `<section class="ag-group open"><div class="gh leads ${on ? "here chosen-here" : ""}"><button class="to-main"><span class="tile lit">${mark(agent)}<span class="state ${s}"></span></span><span class="gname">${agent}</span><span class="gtopic"><span class="name">${topic}</span></span></button></div>${rows && `<div class="grows">${rows}</div>`}</section>`;
  const owners = threads.flatMap((t) => t.owners);
  const flat = owners.map((o) => row(o.state, o.name, o.end)).join("") + row("done", report.name, "report", "last");
  const nested = threads.map((t) => `<button class="thr-row ${t.state}" aria-current="${!!t.here}">${state(t.state)}<span class="name">${t.name}</span></button>${t.owners.map((o) => `<div class="thr-own">${row(o.state, o.name, o.end)}</div>`).join("")}${t.here ? `<div class="thr-own new">${row("done", report.name, "report")}</div>` : ""}`).join("") + `<button class="thr-row new">${I.Plus}<span class="name">New thread</span></button>`;
  const tree = (b, page) => `<aside class="glass-side on-glass left" style="width:276px"><div class="slot-boxes"><div class="slot-box"><section class="slot-view agents-tool"><header><h2>Agents</h2><button class="map-key">${I.Maximize2}Map</button></header>
    <div class="scroll atree"><ul class="rail">${b ? `<li><button class="row" aria-current="${page}">${page ? `<i class="plate"></i>` : ""}${I.MessageCircle}<span class="name">For you</span><span class="end asks">3 wait</span></button></li>` : ""}<li><button class="row">${I.SquareKanban}<span class="name">Board</span></button></li><li><button class="row">${I.ChartGantt}<span class="name">Overview</span></button></li></ul>
    <div class="ag-groups">${b ? `<section class="ag-group open"><div class="gh leads"><button class="to-main"><span class="tile lit">${mark("harbor")}</span><span class="gname">harbor</span><span class="gtopic"><span class="name">4 threads</span></span></button></div><div class="thr-tree">${nested}</div></section>` : group("harbor", "idle", here.name, flat, true)}
    ${group("tide-table", "idle", "The tables of the spring", row("not-done", "Sheet at 7", "report", "last"))}${group("ledger", "waiting", "The books of this year", "")}${group("tally", "idle", "Tally, its next week", row("waiting", "Perf first second", "stuck", "last"))}${b ? "" : group("lighthouse", "idle", "The lamp and its hours", row("working", "Soft dusk", "", "last")) + group("atlas", "idle", "Tiles for the coast", "")}</div></div></section></div></div>${dock}</aside>`;

  const list = Object.entries(forYou).map(([name, rows]) => `<h3>${name}</h3>${rows.map((r) => `<div class="thr-wait ${r.state}">${mark(r.agent)}<span class="t"><b>${r.name}</b>${id(r)}</span><span class="end">${r.when}</span><button>${r.act}</button><span class="says">${r.says}</span></div>`).join("")}`).join("");
  const inIsland = `<div class="scrim-here"></div><div class="thr-island"><h2>For you<span>2 questions, 1 stuck, 2 reports</span></h2>${list}</div>`;

  const branch = `<span class="branch">${I.Folder}<span>~/code/harbor</span></span><span class="fill"></span>`;
  const plate = (open) => `<button class="thr-plate ${open ? "open" : ""}">${state("done")}<b>${report.name}</b><span>is done</span></button>`;
  const side = (open, fold = "") => `<aside class="thr-side">${fold}<h4>Runs for this thread</h4>${here.owners.map((o) => `<div class="thr-run">${state(o.state)}<b>${o.name}</b>${id(o)}<span class="end">${o.end}</span></div>`).join("")}<h4>Reports</h4>${open ? card("in-side") : `<section class="thr-card in-side short"><h3>${state("done")}<b>${report.name}</b>${id(report)}<span class="end">${report.when}</span></h3><p>${report.says}</p></section>`}</aside>`;

  /* The picked form: the column of C, which folds; folded, a report is the plate of A. */
  const folds = (icon) => `<button class="thr-fold">${I[icon]}</button>`;
  window.threadPicked = {
    column: { name: "1. The column is open", says: "It shows what runs for this thread and its reports. The button at its top right folds it.",
      draw: () => `${strip(here.name)}${tree(false)}<div class="well"><main class="main-area thr-split"><section>${tabs}<div class="session-bar">${branch}</div>${terminal}</section>${side(true, folds("PanelRightClose"))}</main></div>` },
    folded: { name: "2. You folded it, and a report comes", says: "The terminal has its full width. The report is a plate in the bar. The column never opens by itself, so the text does not move while you write.",
      draw: () => `${strip(here.name)}${tree(false)}<div class="well"><main class="main-area">${row0(folds("PanelRightOpen"))}<div class="session-bar">${branch}${plate(false)}</div>${terminal}</main></div>` },
    plate: { name: "3. You click the plate", says: "The report opens over the terminal, and the column stays folded. The button at the top right opens the column again.",
      draw: () => `${strip(here.name)}${tree(false)}<div class="well"><main class="main-area">${row0(folds("PanelRightOpen"))}<div class="session-bar">${branch}${plate(true)}</div>${terminal}${card("over")}</main></div>` },
  };

  window.threadForms = {
    a: { name: "Tabs, and a report is a plate in the bar", says: "The threads are a row of tabs over the terminal, as on the Desk. The plate comes into the bar that is there today, so the terminal does not move. A click opens the report.",
      draw: (s) => `${strip(here.name)}${tree(false)}<div class="well"><main class="main-area">${tabs}<div class="session-bar">${branch}${plate(s === "report")}</div>${terminal}${s === "report" ? card("over") : ""}</main></div>${s === "foryou" ? inIsland : ""}` },
    b: { name: "Rows in the tree, and a report is a row", says: "The tree shows each thread with the work that it started. A report is a row below its thread. There is nothing new over the terminal, but the tree gets longer. For you is a page.",
      draw: (s) => `${strip(s === "foryou" ? "For you" : here.name)}${tree(true, s === "foryou")}<div class="well"><main class="main-area ${s === "foryou" ? "page" : ""}">${s === "foryou" ? `<div class="thr-page"><h2>For you<span>2 questions, 1 stuck, 2 reports</span></h2>${list}</div>` : `<div class="session-bar">${branch}</div>${terminal}`}</main></div>${s === "report" ? card("at-row") : ""}` },
    c: { name: "Tabs, and a column for the thread", says: "The column at the right always shows what runs for this thread and its reports. You read most without a click, but the terminal loses 300 pixels, a quarter of its width.",
      draw: (s) => `${strip(here.name)}${tree(false)}<div class="well"><main class="main-area thr-split"><section>${tabs}<div class="session-bar">${branch}</div>${terminal}</section>${side(s === "report")}</main></div>${s === "foryou" ? inIsland : ""}` },
  };
})();
