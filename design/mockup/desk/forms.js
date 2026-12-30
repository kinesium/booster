/* Three forms of the Desk in three states each, with the markup and the classes of the real page and the tabs of the threads. */
(() => {
  const I = window.talkIcons, { talks, said, asks, folders } = window.deskWorld;
  const state = (s) => `<span class="state ${s}"></span>`;
  const key = (icon, on) => `<span class="glass-key" aria-pressed="${!!on}">${I[icon]}</span>`;
  const shownIn = { talk: "heat", work: "login", new: null };
  /* In the third state the agent at work asks, so its tab waits. */
  const all = { talk: talks, new: talks, work: talks.map((t) => (t.id === "login" ? { ...t, state: "waiting" } : t)) };
  const here = (at) => all[at].find((t) => t.id === shownIn[at]);

  const ways = `<span class="desk-ways"><span>${I.Network}Agents</span><span class="on">${I.MessagesSquare}Desk</span></span>`;
  const strip = (at, start = "", views = "") => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span>${start}</div>
    <div class="island-place"><div class="island"><span class="who">${here(at) ? state(here(at).state) : ""}<strong>Desk</strong><span class="what">${here(at)?.name ?? "A new tab"}</span></span></div><span class="bead">3</span></div>
    <div class="end on-glass">${views}${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>`;

  const shells = (at) => `${key("SquareTerminal", at === "work")}<i class="desk-line"></i>`;
  const tab = (at) => (t) => `<button class="thr-tab ${t.state}" aria-current="${t === here(at)}">${state(t.state)}<span class="name">${t.name}</span>${t.folder ? `<span class="desk-in">${t.folder}</span>` : ""}</button>`;
  const fresh = `<button class="thr-tab" aria-current="true"><span class="name">New tab</span></button>`;
  const tabs = (at, end = "") => `<nav class="thr-tabs">${all[at].map(tab(at)).join("")}${at === "new" ? fresh : ""}<span class="thr-new">${I.Plus}</span>${end}</nav>`;
  const where = (at) => (here(at)?.folder ? `~/work/${here(at).folder}` : "~/Conversations/2026-12-30-which-heat-pump-fits-an-old-house");
  const bar = (at) => `<div class="session-bar">${at === "new" ? "" : `<span class="branch">${I.Folder}<span>${where(at)}</span></span>`}<span class="fill"></span></div>`;

  const line = ([kind, a, b, c]) => (kind === "tool" ? `<p class="tool"><b>${a}</b>(${b})</p><p class="out">${c}</p>` : `<p class="${kind}">${a}</p>`);
  const asked = `<div class="desk-asks"><p><b>Bash command</b></p><p class="cmd">npm test -- login/form</p><p>Do you want to proceed?</p><p class="pick">❯ 1. Yes</p><p>&nbsp;&nbsp;2. Yes, and do not ask again for npm test</p><p>&nbsp;&nbsp;3. No, and tell Claude what to do differently</p></div>`;
  const terminal = (at) => `<div class="talk-term">${said[shownIn[at]].map(line).join("")}${at === "work" ? asked : `<div class="prompt"><i></i></div><p class="foot">? for shortcuts</p>`}</div>`;
  const begins = `<div class="desk-empty"><div class="talk-new"><div class="begin"><p class="ask"><span class="words">${asks}</span><i class="caret"></i></p>
    <div class="with"><span class="choice" aria-pressed="true">Claude Code</span><span class="choice">pi</span><span class="choice folder open">${I.Folder}Downloads${I.ChevronDown}</span><span class="fill"></span><kbd>Enter</kbd></div></div>
    <ul class="desk-folders">${folders.map(([name, path]) => `<li class="${name === "Downloads" ? "on" : ""}"><b>${name}</b><span>${path}</span></li>`).join("")}</ul></div></div>`;
  const shell = `<section class="desk-shell"><header><h2>Shells</h2><span class="thr-tab" aria-current="true">${I.SquareTerminal}ferry-web</span><span class="fill"></span>${key("X")}</header><pre>~/work/ferry-web $ npm run dev
  ready on http://localhost:5173
<span>10:41:07</span> page reload src/login/form.ts
</pre></section>`;
  const body = (at) => (at === "new" ? begins : terminal(at)) + (at === "work" ? shell : "");

  const rail = `<aside class="glass-side on-glass left desk-rail"><nav>${[["SquareKanban", "Board"], ["ChartGantt", "Overview"], ["Network", "Agents"], ["MessagesSquare", "Desk"]].map(([icon, name]) => `<span class="${name === "Desk" ? "on" : ""}">${I[icon]}<small>${name}</small></span>`).join("")}</nav><span class="fill"></span>${key("SquareTerminal")}</aside>`;

  window.deskForms = {
    a: { name: "Only the tabs", says: "The left side goes away, and the terminal has the whole window. A switch at the top left, Agents or Desk, shows where you are and brings you back.",
      draw: (at) => `${strip(at, ways, shells(at))}<div class="well desk-wide"><main class="main-area">${tabs(at)}${bar(at)}${body(at)}</main></div>` },
    b: { name: "A narrow column of places", says: "The left side becomes 68 pixels with four places: Board, Overview, Agents, Desk. Each place is one click away, but one more thing stands on the screen.",
      draw: (at) => `${strip(at)}${rail}<div class="well"><main class="main-area">${tabs(at)}${bar(at)}${body(at)}</main></div>` },
    c: { name: "A sheet in the middle", says: "As A, but the terminal is 110 characters wide and stands in the middle, so long texts are easy to read. The folder stands at the end of the tabs. Wide output of your work code wraps earlier.",
      draw: (at) => `${strip(at, ways, shells(at))}<div class="well desk-wide desk-sheet"><main class="main-area">${tabs(at, at === "new" ? "" : `<span class="desk-at">${I.Folder}${here(at).folder ?? "its own folder"}</span>`)}${body(at)}</main></div>` },
  };
})();
