/* The three forms of the screen Conversations, each in two states, with the markup and the classes of the real page. */
(() => {
  const I = window.talkIcons, { hue, talks, said } = window.talkWorld;
  const open = talks[0], word = { waiting: "asks", working: "works", idle: "", asleep: "asleep" };
  const mark = (a) => `<span class="pmark" style="background-color:oklch(0.5 0.125 ${hue[a][1]});color:oklch(0.98 0.012 ${hue[a][1]})">${hue[a][0]}</span>`;
  const state = (s) => (s === "asleep" ? `<span class="state asleep">${I.Moon}</span>` : `<span class="state ${s}"></span>`);
  const key = (icon, on) => `<span class="glass-key" aria-pressed="${!!on}">${I[icon]}</span>`;

  const strip = (what, s) => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span></div>
    <div class="island-place"><div class="island"><span class="who">${s ? state(s) : ""}<strong>Conversations</strong>${what ? `<span class="what">${what}</span>` : ""}</span></div><span class="bead">3</span></div>
    <div class="end on-glass">${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>`;
  const dock = (on) => `<footer class="dock"><div class="view-keys">${on === "own" ? "" : key("Network", on === "agents")}${on === "talks" ? key("MessagesSquare", true) : ""}${on === "own" ? key("Network") : ""}${key("Layers")}</div><div class="view-keys">${key("SquareTerminal")}</div><span class="fill"></span>
    <span class="rings"><svg viewBox="0 0 28 28"><g class="hours"><circle cx="14" cy="14" r="12"/><circle class="use" cx="14" cy="14" r="12" pathLength="100" stroke-dasharray="42 100"/></g><g class="days"><circle cx="14" cy="14" r="7.5"/><circle class="use" cx="14" cy="14" r="7.5" pathLength="100" stroke-dasharray="61 100"/></g></svg></span></footer>`;

  const line = ([kind, a, b, c]) => ({
    you: () => `<p class="you">${a}</p>`, say: () => `<p class="say">${a}</p>`, item: () => `<p class="item">${a}</p>`, came: () => `<p class="came">${a}</p>`,
    tool: () => `<p class="tool"><b>${a}</b>(${b})</p><p class="out">${c}</p>`,
  })[kind]();
  const terminal = (lines = said) => `<div class="talk-term">${lines.map(line).join("")}<div class="prompt"><i></i></div><p class="foot">? for shortcuts</p></div>`;

  /* What left the conversation, and how far it is: one plate for each request. */
  const request = ({ agent, state: s, says }) => `<span class="left-it ${s}">${mark(agent)}${s === "done" ? I.Check : state(s)}<span>${says}</span></span>`;
  const bar = (t, requests = true) => `<div class="session-bar"><span class="branch">${I.Folder}<span>${t.folder}</span></span><span class="fill"></span>${requests ? t.to.map(request).join("") : ""}</div>`;
  const begins = (typed = "") => `<div class="begin"><p class="ask ${typed ? "typed" : ""}">${typed || "What do you want to talk about?"}<i></i></p>
    <div class="with"><span class="choice on">Claude Code</span><span class="choice">pi</span><span class="choice folder">${I.Folder}A folder of its own${I.ChevronDown}</span><span class="fill"></span><kbd>Enter</kbd></div></div>`;
  const typed = "How do I keep the bread from going dry?";
  const chosen = (t, st) => (st === "open" && t === open ? "true" : "false");

  /* A: the list stands where the Agents tree stands, as a view of its own. */
  const rowA = (st) => (t) => `<button class="talk-row ${t.state}" aria-current="${chosen(t, st)}">${state(t.state)}<span class="name">${t.name}</span><span class="end">${t.state === "waiting" ? "asks" : t.when}</span><span class="says">${t.says}</span></button>`;
  const byDay = (row) => ["Today", "Earlier"].map((d) => `<h3>${d}</h3>${talks.filter((t) => t.day === d).map(row).join("")}`).join("");
  const island = `<div class="scrim-here"></div><div class="talk-island" data-action="session"><h2>${I.MessageCircle}A new conversation</h2>${begins(typed)}</div>`;
  const a = (st) => `${strip(st === "open" ? open.name : "", st === "open" && open.state)}
    <aside class="glass-side on-glass left" style="width:292px"><div class="slot-boxes"><div class="slot-box"><section class="slot-view talk-list"><header><h2>Conversations <span class="of">8</span></h2><span class="acts always"><span class="icon-btn">${I.Search}</span><span class="icon-btn">${I.Plus}</span></span></header>
      <div class="scroll">${byDay(rowA("open"))}<button class="closed-row">${I.Archive}<span>Closed</span><span class="end">14</span></button></div></section></div></div>${dock("talks")}</aside>
    <div class="well"><main class="main-area">${bar(open)}${terminal()}</main></div>${st === "new" ? island : ""}`;

  /* B: the Agents tree stays, and the list is a column in the well. */
  const row = (s, name, more = "", cls = "") => `<button class="gr ${cls}"><span class="state ${s}"></span><span class="name">${name}</span>${more}</button>`;
  const group = (agent, s, topic, rows = "", here = false) => `<section class="ag-group open"><div class="gh leads ${here ? "here chosen-here" : ""}"><button class="to-main"><span class="tile lit">${mark(agent)}<span class="state ${s}"></span></span><span class="gname">${agent}</span><span class="gtopic"><span class="name">${topic}</span></span></button></div>${rows && `<div class="grows">${rows}</div>`}</section>`;
  const thread = (title, inner) => `<div class="gbranch last"><button class="gsub thread">${I.MessagesSquare.replace('class="', 'class="sign ')}<span class="t"><b>You</b> ${title}</span></button>${inner}</div>`;
  const tree = (place, main) => `<div class="scroll atree"><ul class="rail"><li><button class="row">${I.SquareKanban}<span class="name">Board</span><span class="end">3 for you</span></button></li><li><button class="row">${I.ChartGantt}<span class="name">Overview</span></button></li>
    <li><button class="row" aria-current="${place === "talks"}">${place === "talks" ? `<i class="plate"></i>` : ""}${I.MessagesSquare}<span class="name">Conversations</span><span class="end asks">1 asks</span></button></li></ul><div class="ag-groups">
    ${group("harbor", "working", "What the harbor needs this week", row("waiting", "Reminders", '<span class="end held">asks</span>') + row("working", "Sign out") + row("working", "Night colours", "", "last"))}
    ${group("tide-table", "idle", "The tables of the spring", thread("The sheet at the gate", row("working", "Sheet at 7", "", "d1 last")))}
    ${group("ledger", "idle", "The books of this year", row("working", "Year report", "", "last"))}${group("tally", "idle", "Tally, its next week", row("waiting", "Perf first second", '<span class="end held">asks</span>', "last"))}${group("lighthouse", main ?? "idle", main === "working" ? "The lamp in the winter" : main ? "No words yet" : "The lamp and its hours", main ? "" : row("working", "Soft dusk", "", "last"), place === "main")}${group("atlas", "idle", "Tiles for the coast")}</div></div>`;
  const rowB = (st) => (t) => `<button class="talk-row plain ${t.state}" aria-current="${chosen(t, st)}">${state(t.state)}<span class="name">${t.name}</span><span class="end">${t.state === "waiting" ? "asks" : t.when}</span></button>`;
  const b = (st) => `${strip(st === "open" ? open.name : "", st === "open" && open.state)}
    <aside class="glass-side on-glass left" style="width:276px"><div class="slot-boxes"><div class="slot-box"><section class="slot-view agents-tool"><header><h2>Agents</h2><button class="map-key">${I.Maximize2}Map</button></header>${tree("talks")}</section></div></div>${dock("agents")}</aside>
    <div class="well"><main class="main-area page talk-split"><section class="talk-col"><button class="new-row" aria-current="${st === "new"}">${I.Plus}<span>New conversation</span><kbd>Ctrl+Shift+K</kbd></button>${byDay(rowB(st))}<button class="closed-row">${I.Archive}<span>Closed</span><span class="end">14</span></button></section>
    <section class="talk-open">${st === "open" ? bar(open) + terminal() : `<div class="talk-empty">${begins(typed)}<p>It gets a folder in ~/Conversations, or choose one that you used: <span>~/Downloads</span><span>~/Scans</span></p></div>`}</section></main></div>`;

  /* C: a place of its own over the whole window, where each conversation is a sheet that says what it is about. */
  const sheet = (st) => (t) => `<button class="talk-sheet ${t.state}" aria-current="${chosen(t, st)}">${state(t.state)}<span class="name">${t.name}</span><span class="end">${t.when}</span><span class="task">${t.task}</span><span class="says">${t.says}</span>
    ${t.to.length || t.files ? `<span class="left">${t.to.map((r) => `<span class="gave">${mark(r.agent)}${r.state === "done" ? I.Check : state(r.state)}</span>`).join("")}${t.files ? `<span class="made">${I.FileText}${t.files} ${t.files === 1 ? "file" : "files"}</span>` : ""}</span>` : ""}</button>`;
  const awake = talks.filter((t) => t.state !== "asleep"), asleep = talks.filter((t) => t.state === "asleep");
  const c = (st) => `${strip(open.name, open.state)}
    <aside class="glass-side on-glass left talk-place" style="width:404px"><div class="talk-write ${st === "new" ? "lit" : ""}">${begins(st === "new" ? typed : "")}</div>
      <div class="scroll">${awake.map(sheet("open")).join("")}<h3>Asleep</h3>${asleep.map(rowB("open")).join("")}<button class="closed-row">${I.Archive}<span>Closed</span><span class="end">14</span></button></div>${dock("own")}</aside>
    <div class="well"><main class="main-area">${bar(open, false)}<div class="talk-ways">${open.to.map((r) => `<span class="way ${r.state}">${mark(r.agent)}<b>${r.agent}</b><span>${r.says}</span>${r.state === "done" ? I.Check : state(r.state)}</span>`).join("")}</div>${terminal()}</main></div>`;

  /* The prompt bar: it stands in the middle of the empty well, and after the first prompt it goes into the terminal. `at` is a state
     of that way: bar, goes (half of it) or begun. A conversation and an Agent's main session begin in the same bar. */
  const first = { talk: typed, main: "The lamp should shine longer in the winter. What do we need for that?", folder: "What can I delete here?" };
  const banner = (where) => `<p class="banner"><b>✻ Claude Code</b>  Opus 5.6 · ${where}</p>`;
  const barOf = (kind) => kind === "main"
    ? `<div class="begin"><p class="ask typed"><span class="words">${first.main}</span><i></i></p><div class="with"><span class="choice on here-is">${mark("lighthouse")}lighthouse</span><span class="fill"></span><kbd>Enter</kbd></div></div>`
    : kind === "folder" ? begins(`<span class="words">${first.folder}</span>`).replace("A folder of its own", "~/Downloads").replace('<span class="fill">', '<span class="shares"><i></i>Shared</span><span class="fill">')
    : begins(`<span class="words">${first.talk}</span>`);
  const under = (kind) => (kind === "folder" ? "Local: what it remembers stays on this machine, and it sends no requests to your Agents." : kind === "main" ? "Esc shows the terminal, for the commands of Claude Code." : "It gets a folder in ~/Conversations, or choose one that you used: <span>~/Downloads</span><span>~/Scans</span>");
  const way = (kind, at) => `<div class="bar-way ${at}"><div class="talk-term begun">${banner(kind === "main" ? "~/code/lighthouse" : "~/Conversations/2026-12-28 …")}<p class="you"><span class="words">${first[kind]}</span></p><p class="think">✶ Thinking… <span>(2s · esc to interrupt)</span></p><div class="prompt"><i></i></div><p class="foot">? for shortcuts</p></div>
    <div class="talk-empty">${barOf(kind)}<p class="under">${under(kind)}</p></div></div>`;
  const side = (place, main) => `<aside class="glass-side on-glass left" style="width:276px"><div class="slot-boxes"><div class="slot-box"><section class="slot-view agents-tool"><header><h2>Agents</h2><button class="map-key">${I.Maximize2}Map</button></header>${tree(place, main)}</section></div></div>${dock("agents")}</aside>`;
  const fresh = { id: "bread", name: "Bread that stays fresh", state: "working", when: "now", day: "Today", task: "Keep bread fresh for a week", says: "It thinks about your question", to: [] };
  const listed = (at, rowOf, begun) => {
    const all = at === "begun" ? [fresh, ...talks] : talks;
    return ["Today", "Earlier"].map((d) => `<h3>${d}</h3>${all.filter((t) => t.day === d).map(rowOf).join("")}`).join("").replace(at === "begun" ? begun : /$^/, (row) => row.replace('aria-current="false"', 'aria-current="true"'));
  };
  const over = (at) => `<div class="session-bar">${at === "begun" ? `<span class="branch">${I.Folder}<span>~/Conversations/2026-12-28 Bread that stays fresh</span></span>` : ""}</div>`;
  const barTalk = (at) => `${strip(at === "begun" ? fresh.name : "", at === "begun" && "working")}${side("talks")}
    <div class="well"><main class="main-area page talk-split"><section class="talk-col"><button class="new-row" aria-current="${at !== "begun"}">${I.Plus}<span>New conversation</span><kbd>Ctrl+Shift+K</kbd></button>${listed(at, rowB("new"), /<button class="talk-row plain working" aria-current="false">/)}<button class="closed-row">${I.Archive}<span>Closed</span><span class="end">14</span></button></section>
    <section class="talk-open">${over(at)}${way(at === "folder" ? "folder" : "talk", at === "folder" ? "bar" : at)}</section></main></div>`;
  const barMain = (at) => `${strip("", "").replace("<strong>Conversations</strong>", `${state(at === "begun" ? "working" : "idle")}<strong>lighthouse</strong><span class="what">${at === "begun" ? "The lamp in the winter" : "No words yet"}</span>`)}${side("main", at === "begun" ? "working" : "idle")}
    <div class="well"><main class="main-area"><div class="session-bar"><span class="branch">${I.Folder}<span>main</span></span><span class="dir">~/code/lighthouse</span></div>${way("main", at)}</main></div>`;
  const barSheets = (at) => `${strip(at === "begun" ? fresh.name : "", at === "begun" && "working")}
    <aside class="glass-side on-glass left talk-place" style="width:404px"><button class="new-row on-top" aria-current="${at !== "begun"}">${I.Plus}<span>New conversation</span><kbd>Ctrl+Shift+K</kbd></button>
      <div class="scroll">${(at === "begun" ? [fresh, ...awake] : awake).map((t) => sheet("new")(t).replace(t === fresh ? 'aria-current="false"' : /$^/, 'aria-current="true"')).join("")}<h3>Asleep</h3>${asleep.map(rowB("new")).join("")}<button class="closed-row">${I.Archive}<span>Closed</span><span class="end">14</span></button></div>${dock("own")}</aside>
    <div class="well"><main class="main-area">${over(at)}${way("talk", at)}</main></div>`;
  window.talkBars = { talk: barTalk, main: barMain, sheets: barSheets };

  window.talkForms = {
    a: { name: "In the tree's place", says: "Conversations is a view at the left, as Agents and Projects are. One key changes between them. The terminal has the most room; the Agents are out of sight while you talk. A new one opens in the island.", draw: a },
    b: { name: "Beside the tree", says: "Conversations is a place under Board and Overview. The Agents stay in sight, and you see your request arrive at one of them. The list takes its room from the terminal.", draw: b },
    c: { name: "A place of its own", says: "The tree goes away. Each conversation is a sheet that says what it is for, where it stands and which Agents have work from it. You can write a new one at any time. Fewer of them fit on the screen.", draw: c },
  };
})();
