/* The Agents tree of today and three calmer forms of it, with the markup and the classes of the real page. */
(() => {
  const I = window.talkIcons, { hue, agents, said } = window.calmWorld;
  const mark = (a) => `<span class="pmark" style="background-color:oklch(0.5 0.125 ${hue[a][1]});color:oklch(0.98 0.012 ${hue[a][1]})">${hue[a][0]}</span>`;
  const asks = (s) => s.state === "waiting" || s.needs;
  const dot = (s) => `<span class="state ${asks(s) ? "waiting" : s.waits ? "waits" : s.state}"></span>`;
  const id = (s) => (s.id ? `<span class="cid">${s.id}</span>` : "");
  const last = (list) => list.map((one, i) => [one, i === list.length - 1]);

  const places = `<ul class="rail"><li><button class="row">${I.SquareKanban}<span class="name">Board</span></button></li><li><button class="row">${I.ChartGantt}<span class="name">Overview</span></button></li></ul>`;
  const header = (a, second, cls = "") => `<div class="gh ${a.here ? "here chosen-here" : ""} ${cls}"><button class="to-main"><span class="tile lit">${mark(a.name)}<span class="state ${a.main.state}"></span></span><span class="gname">${a.name}</span>${second}</button></div>`;
  const topic = (text, cls = "") => `<span class="gtopic ${cls}"><span class="name">${text}</span></span>`;

  /* Today */
  const oldRow = (s, where, end) => s.finished
    ? `<button class="gr finished ${where} ${end ? "last" : ""}"><span class="gdone">${I.Check}</span><span class="name">${s.name}</span>${id(s)}<span class="end">${s.age}</span></button>`
    : `<button class="gr ${where} ${end ? "last" : ""} ${s.over ? "done" : ""}"><span class="state ${s.state}"></span><span class="name">${s.name}</span>${id(s)}${s.state === "waiting" ? `<span class="end held">asks</span>` : ""}</button>`;
  const oldBranch = (b, end) => {
    const sent = b.sent ?? [], under = b.rows.length + sent.length;
    const head = b.lead ? oldRow(b.lead, "lead", under === 0) : `<button class="gsub thread ${under ? "" : "alone"}"><span class="sign">${I.CornerDownRight}</span><span class="t"><b>${b.from}</b> ${b.asks}</span>${b.work ? id(b.work) : ""}${b.work?.state === "waiting" ? `<span class="end held">asks</span>` : ""}</button>`;
    return `<div class="gbranch ${b.lead ? "led" : ""} ${end ? "last" : ""}">${head}${last(b.rows).map(([s, l]) => oldRow(s, "d1", l && !sent.length)).join("")}${last(sent).map(([[to, what], l]) => `<button class="gsent ${l ? "last" : ""}"><span class="sign">${I.ArrowUpRight}</span><span class="t"><b>${to}</b> ${what}</span></button>`).join("")}</div>`;
  };
  const oldGroup = (a) => !a.main
    ? `<section class="ag-group"><div class="gh single quiet"><button class="to-main"><span class="tile">${mark(a.name)}</span><span class="gname">${a.name}</span></button></div></section>`
    : `<section class="ag-group open">${header(a, topic(a.main.name))}<div class="grows">${last(a.line).map(([s, l]) => oldRow(s, "", l && !a.branches.length)).join("")}${last(a.branches).map(([b, l]) => oldBranch(b, l)).join("")}</div></section>`;

  /* The rule of all three forms: work that is over has no row, and a row says what goes on. */
  const isLive = (s) => !s.over && !s.finished;
  const liveOf = (a) => [
    ...a.line.filter(isLive).map((s) => ({ s, depth: 0 })),
    ...a.branches.flatMap((b) => { const lead = b.lead ?? b.work; return lead ? [{ s: lead, depth: 0, leads: true, asker: b.from, rows: b.rows.filter(isLive) }] : []; }),
  ];
  const isAtRest = (a) => !a.main || (a.main.state === "idle" && liveOf(a).length === 0);
  const row = (s, where = "", end = false) => `<button class="gr two ${where} ${end ? "last" : ""} ${asks(s) ? "asks" : s.state}">${dot(s)}<span class="lines"><span class="top"><span class="name">${s.name}</span>${id(s)}<span class="end">${s.age}</span></span><span class="now">${s.now}</span></span></button>`;
  const rowsOf = (a) => last(liveOf(a)).map(([{ s, leads, rows = [] }, end]) => leads
    ? `<div class="gbranch led ${end ? "last" : ""}">${row(s, "lead", rows.length === 0)}${last(rows).map(([r, l]) => row(r, "d1", l)).join("")}</div>` : row(s, "", end)).join("");
  const second = (a) => topic(a.main.state === "waiting" ? a.main.now : a.main.name, a.main.state === "waiting" ? "asks" : "");
  const rest = (list) => `<h3 class="calm-part">Nothing goes on</h3><div class="calm-rest">${list.map((a) => mark(a.name)).join("")}</div>`;

  const everything = agents.filter((a) => a.main).flatMap((a) => [{ s: { ...a.main, main: true }, a }, ...liveOf(a).flatMap(({ s, rows = [] }) => [{ s, a }, ...rows.map((r) => ({ s: r, a }))])]);
  const flat = ({ s, a }) => `<button class="gr two ${asks(s) ? "asks" : s.state}"><span class="tile lit">${mark(a.name)}<span class="state ${asks(s) ? "waiting" : s.waits ? "waits" : s.state}"></span></span><span class="lines"><span class="top"><span class="name">${s.name}</span>${id(s)}<span class="end">${s.age}</span></span><span class="now">${s.now}</span></span></button>`;
  const minutes = ({ s }) => { const [n, unit] = s.age.split(" "); return n * { min: 1, h: 60, d: 1440 }[unit]; };
  const part = (name, n, end = "") => `<h3 class="calm-part">${name}<b>${n}</b>${end && `<span class="end">${end}</span>`}</h3>`;

  const counts = (a) => {
    const all = liveOf(a).flatMap(({ s, rows = [] }) => [s, ...rows]);
    const [work, ask] = [all.filter((s) => s.state === "working").length, all.filter(asks).length];
    return `<span class="gside"><span class="counts">${ask ? `<span><i class="state waiting"></i>${ask}</span>` : ""}${work ? `<span><i class="state working"></i>${work}</span>` : ""}</span></span>`;
  };
  const shut = (a) => header(a, `${counts(a)}${second(a)}`);

  const groups = (html) => `<div class="ag-groups">${html}</div>`;
  window.calmForms = {
    today: { name: "Today", says: "Each session has a row until something ends it. Four rows are grey for hours, since their Task is closed but their session lives. No row says what goes on.",
      draw: () => groups(agents.map(oldGroup).join("")) },
    a: { name: "A · The same tree, only live work", says: "Each Agent keeps its place, with all of its live work. You see every worker of every Agent without a click. It is the longest of the three.",
      draw: () => groups(agents.filter((a) => !isAtRest(a)).map((a) => `<section class="ag-group open">${header(a, second(a))}<div class="grows">${rowsOf(a)}</div></section>`).join("")) + rest(agents.filter(isAtRest)) },
    b: { name: "B · By what goes on", says: "What works stands on top, then the newest questions. The Agents are marks at the foot. You see the work first, but a row jumps when its state changes, and who started it is not seen.",
      draw: () => { const work = everything.filter(({ s }) => s.state === "working"), ask = everything.filter(({ s }) => asks(s)).sort((x, y) => minutes(x) - minutes(y));
        return `${part("At work", work.length)}<div class="ag-group flat">${work.map(flat).join("")}</div>${part("Asks you", ask.length, "newest first")}<div class="ag-group flat">${ask.slice(0, 4).map(flat).join("")}<button class="calm-more">${ask.length - 4} older ones, in For you</button></div>${part("Agents", agents.length)}<div class="calm-faces">${agents.map((a) => `<span class="tile ${a.main ? "lit" : ""} ${isAtRest(a) ? "rest" : ""} ${a.here ? "on" : ""}">${mark(a.name)}${a.main ? `<span class="state ${a.main.state}"></span>` : ""}</span>`).join("")}</div>`; } },
    c: { name: "C · One Agent open", says: "The Agent on the screen shows its live work. Each other Agent is its header, with how many ask and work. It is the shortest, but you see the workers of another Agent only after a click.",
      draw: () => groups(agents.filter((a) => !isAtRest(a)).map((a) => (a.here ? `<section class="ag-group open">${header(a, second(a))}<div class="grows">${rowsOf(a)}</div></section>` : `<section class="ag-group shut">${shut(a)}</section>`)).join("")) + rest(agents.filter(isAtRest)) },
  };

  const line = ([kind, text]) => `<p class="${kind}">${text}</p>`;
  const key = (icon, on) => `<span class="glass-key" aria-pressed="${!!on}">${I[icon]}</span>`;
  window.calmTree = (form) => `<section class="slot-view agents-tool"><header><h2>Agents</h2><button class="map-key">${I.Maximize2}Map</button></header><div class="scroll atree">${places}${form.draw()}</div></section>`;
  window.calmWindow = (form) => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span></div>
    <div class="island-place"><div class="island"><span class="who"><span class="state waiting"></span><strong>harbor</strong><span class="what">Release 2.4</span></span></div><span class="bead">11</span></div>
    <div class="end on-glass">${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>
    <aside class="glass-side on-glass left" style="width:300px"><div class="slot-boxes"><div class="slot-box">${window.calmTree(form)}</div></div><footer class="dock"><div class="view-keys">${key("Network", true)}${key("Layers")}</div><div class="view-keys">${key("SquareTerminal")}</div><span class="fill"></span></footer></aside>
    <div class="well"><main class="main-area"><div class="session-bar"><span class="branch">${I.Folder}<span>~/code/harbor</span></span><span class="fill"></span></div><div class="talk-term">${said.map(line).join("")}<div class="prompt"><i></i></div><p class="foot">? for shortcuts</p></div></main></div>`;
})();
