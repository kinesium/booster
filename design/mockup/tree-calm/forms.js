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
    ...a.line.filter(isLive).map((s) => ({ s, kind: "worker" })),
    ...a.branches.flatMap((b) => { const lead = b.lead ?? b.work; return lead ? [{ s: lead, kind: b.lead ? "orchestrator" : "request", from: b.from, leads: true, rows: b.rows.filter(isLive) }] : []; }),
  ];
  const isAtRest = (a) => !a.main || (a.main.state === "idle" && liveOf(a).length === 0);
  const plain = { lead: (s) => dot(s), word: () => "" };
  const row = (s, where = "", end = false, kind = "worker", from = "", ways = plain) => `<button class="gr two ${where} ${end ? "last" : ""} ${asks(s) ? "asks" : s.state}">${ways.lead(s, kind, from)}<span class="lines"><span class="top"><span class="name">${s.name}</span>${id(s)}<span class="end">${s.age}</span></span><span class="now">${ways.word(kind, from)}${s.now}</span></span></button>`;
  const rowsOf = (a, ways = plain, live = liveOf(a)) => last(live).map(([{ s, kind, from, leads, rows = [] }, end]) => leads
    ? `<div class="gbranch led ${end ? "last" : ""}">${row(s, "lead", rows.length === 0, kind, from, ways)}${last(rows).map(([r, l]) => row(r, "d1", l, "worker", from, ways)).join("")}</div>` : row(s, "", end, kind, from, ways)).join("");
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

  /* The type of a session, in three ways, inside form C. The request has one more worker here, since that is a case of its own. */
  const stateOf = (s) => (asks(s) ? "waiting" : s.waits ? "waits" : s.state);
  const corner = (s) => `<span class="state ${stateOf(s)}"></span>`;
  const marks = (draw) => ({ word: () => "", lead: (s, kind, from) => `<span class="kind ${kind} is-${stateOf(s)}">${draw(s, kind, from)}</span>` });
  const byMark = marks((s, kind, from) => (kind === "request" ? mark(from) : `<i>${kind === "worker" ? I.Hammer : I.Workflow}</i>`) + corner(s));
  const byWord = { lead: (s) => dot(s), word: (kind, from) => `<b class="kind-word">${{ worker: "Worker", orchestrator: "Orchestrator", request: `For ${from}` }[kind]}</b>` };
  const withMore = (a) => ({ ...a, branches: a.branches.map((b) => (b.work?.id === "j2b7" ? { ...b, rows: [{ name: "The page on releases", id: "u7d4", state: "working", now: "corrects the steps", age: "4 min" }] } : b)) });
  const byHeading = (a) => { const live = liveOf(a);
    const under = (name, kind) => { const some = live.filter((one) => one.kind === kind); return some.length ? `<h4 class="kind-head">${name}</h4><div class="grows">${rowsOf(a, plain, some)}</div>` : ""; };
    return under("Orchestrators", "orchestrator") + under("Workers", "worker") + `<h4 class="kind-head">Asked by ${mark("ledger")} ledger</h4><div class="grows">${rowsOf(a, plain, live.filter((one) => one.kind === "request"))}</div>`; };
  const openOne = (inside, cls) => () => `<div class="${cls}">${groups(agents.filter((a) => !isAtRest(a)).map((a) => (a.here ? `<section class="ag-group open">${header(a, second(a))}${inside(withMore(a))}</section>` : `<section class="ag-group shut">${shut(a)}</section>`)).join("")) + rest(agents.filter(isAtRest))}</div>`;
  window.calmTypes = {
    c1: { name: "1 · A mark for each type", says: "A worker has a hammer, an orchestrator a small plan. Work for another Agent has the mark of that Agent. The state is the dot in the corner, as at an Agent. It adds no row, but a long name loses a few letters.",
      draw: openOne((a) => `<div class="grows">${rowsOf(a, byMark)}</div>`, "by-mark") },
    c2: { name: "2 · A heading for each type", says: "The rows are sorted by type under small headings. You read the type in words, with no sign to learn. It has three more lines, and work that began last is not always at one place.",
      draw: openOne(byHeading, "by-heading") },
    c3: { name: "3 · A word on the second line", says: "The type is the first word of the second line. There is no new sign and no new line, but the word takes room from what goes on, so this is cut more.",
      draw: openOne((a) => `<div class="grows">${rowsOf(a, byWord)}</div>`, "by-word") },
  };

  /* Six sets of marks for way 1. */
  const icon = { worker: I.Hammer, orchestrator: I.Workflow, request: I.ArrowDownLeft };
  const tinted = (s, kind, from) => `<i style="background-color:oklch(0.5 0.125 ${hue[from || "harbor"][1]});color:oklch(0.98 0.012 ${hue[from || "harbor"][1]})">${icon[kind]}</i>`;
  const sets = {
    m1: ["Tools", "A hammer in a circle, a plan in a light square, and the letters of the Agent that asked. This is the set of the picture before.", byMark],
    m2: ["Tools, and the colour says for whom", "The sign is the type, and the colour is the Agent that the work is for: blue for harbor itself, brown for ledger. A worker of a request has the hammer in brown.", marks((s, kind, from) => tinted(s, kind, from) + corner(s))],
    m3: ["Robots", "A robot for a worker, a net of points for an orchestrator, and the letters of the Agent that asked. The robot says who works, and not what kind of work it is.", marks((s, kind, from) => (kind === "request" ? mark(from) : `<i>${kind === "worker" ? I.Bot : I.Waypoints}</i>`) + corner(s))],
    m4: ["Signs in the colour of the state", "The sign has the colour of the state, so there is no dot and no ground. It is light and quiet. An arrow is work that came from another Agent, but the row does not say which one.", marks((s, kind) => icon[kind])],
    m5: ["Shapes", "A circle is a worker, a diamond an orchestrator, a square work for another Agent. The colour is the state, as today. It is the calmest, but you must learn the shapes.", marks(() => "<u></u>")],
    m6: ["Letters", "W for a worker, O for an orchestrator, and the letters of the Agent that asked. All marks are of one kind, so the types differ less at a glance.", marks((s, kind, from) => (kind === "request" ? mark(from) : `<i>${kind === "worker" ? "W" : "O"}</i>`) + corner(s))],
  };
  const inside = (ways) => (a) => `<div class="grows">${rowsOf(a, ways)}</div>`;
  const harbor = withMore(agents[0]);
  window.calmMarks = Object.fromEntries(Object.entries(sets).map(([k, [name, says, ways]], i) => [k, {
    name: `${i + 1} · ${name}`, says, draw: openOne(inside(ways), `by-mark ${k}`),
    short: `<section class="slot-view agents-tool"><div class="scroll atree"><div class="by-mark ${k}">${groups(`<section class="ag-group open">${header(harbor, second(harbor))}${inside(ways)(harbor)}</section>`)}</div></div></section>`,
  }]));

  window.calmParts = { mark, agents, asks, oldGroup, groups, isAtRest, liveOf, picked: (shown, foot) => `<div class="by-mark m2">${groups(shown.map((a) => (a.here ? `<section class="ag-group open">${header(a, second(a))}${inside(sets.m2[2])(withMore(a))}</section>` : `<section class="ag-group shut">${shut(a)}</section>`)).join("")) + foot}</div>` };

  const line = ([kind, text]) => `<p class="${kind}">${text}</p>`;
  const key = (icon, on) => `<span class="glass-key" aria-pressed="${!!on}">${I[icon]}</span>`;
  window.calmTree = (form) => `<section class="slot-view agents-tool"><header><h2>Agents</h2><button class="map-key">${I.Maximize2}Map</button></header><div class="scroll atree">${places}${form.draw()}</div></section>`;
  window.calmWindow = (form) => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span></div>
    <div class="island-place"><div class="island"><span class="who"><span class="state waiting"></span><strong>harbor</strong><span class="what">Release 2.4</span></span></div><span class="bead">11</span></div>
    <div class="end on-glass">${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>
    <aside class="glass-side on-glass left" style="width:300px"><div class="slot-boxes"><div class="slot-box">${window.calmTree(form)}</div></div><footer class="dock"><div class="view-keys">${key("Network", true)}${key("Layers")}</div><div class="view-keys">${key("SquareTerminal")}</div><span class="fill"></span></footer></aside>
    <div class="well"><main class="main-area"><div class="session-bar"><span class="branch">${I.Folder}<span>~/code/harbor</span></span><span class="fill"></span></div><div class="talk-term">${said.map(line).join("")}<div class="prompt"><i></i></div><p class="foot">? for shortcuts</p></div></main></div>`;
})();
