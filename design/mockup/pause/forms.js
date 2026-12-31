(() => {
  const svg = (inner) => `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide">${inner}</svg>`;
  const I = { ...window.talkIcons,
    Pause: svg(`<rect x="14" y="3" width="5" height="18" rx="1"/><rect x="5" y="3" width="5" height="18" rx="1"/>`),
    Play: svg(`<path d="M5 5a2 2 0 0 1 3.008-1.728l11.997 6.998a2 2 0 0 1 .003 3.458l-12 7A2 2 0 0 1 5 19z"/>`),
    Globe: svg(`<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`) };
  const { hue, agents, talk, global, offered } = window.pauseWorld;
  const all = agents.flatMap((a) => a.rows.map((r) => ({ ...r, agent: a.agent })));
  const ending = all.filter((r) => r.does), standing = all.filter((r) => !r.does), asking = agents.filter((a) => a.asks);

  const mark = (a) => `<span class="pmark" style="background-color:oklch(0.5 0.125 ${hue[a][1]});color:oklch(0.98 0.012 ${hue[a][1]})">${hue[a][0]}</span>`;
  const state = (s) => (s === "paused" ? `<span class="pz-bars">${I.Pause}</span>` : `<span class="state ${s}"></span>`);
  const key = (icon, on, cls = "") => `<span class="glass-key ${cls}" aria-pressed="${!!on}">${I[icon]}</span>`;
  const stateOf = (r, paused) => (!paused ? "working" : r.does ? "background" : "paused");

  const strip = (who, pill, end = "", bead = "1") => `<header class="window-strip"><div class="start on-glass"><span class="home"><i class="mark"></i><span>booster</span></span></div>
    <div class="island-place"><div class="island"><span class="who">${who}</span>${pill}</div><span class="bead">${bead}</span></div>
    <div class="end on-glass">${end}${key("Search")}${key("NotebookPen")}${key("Plus")}${key("Settings")}</div></header>`;
  const atHarbor = `${state("idle")}<strong>harbor</strong><span class="what">Bookings open at 7</span>`;
  const atGlobal = `<span class="pz-globe">${I.Globe}</span><strong>Global</strong><span class="what">all Agents</span>`;
  const pill = (text) => `<span class="pz-pill">${I.Pause}<b>Paused</b>${text ? `<span>${text}</span>` : ""}</span><button class="pz-on">${I.Play}Go on</button>`;

  const row = (r, paused) => `<button class="gr"><span class="pz-dot">${state(stateOf(r, paused))}</span><span class="name">${r.name}</span>${paused && r.does ? `<span class="end">ends ${r.does}</span>` : ""}</button>`;
  const group = (a, paused, isHere) => `<section class="ag-group open"><div class="gh leads ${isHere ? "here chosen-here" : ""}"><button class="to-main"><span class="tile lit">${mark(a.agent)}<span class="state ${a.state}"></span></span><span class="gname">${a.agent}</span><span class="gtopic"><span class="name">${a.topic}</span></span></button></div>${a.rows.length ? `<div class="grows">${a.rows.map((r) => row(r, paused)).join("")}</div>` : ""}</section>`;
  const dock = `<footer class="dock"><div class="view-keys">${key("Network", true)}${key("Layers")}</div><div class="view-keys">${key("SquareTerminal")}</div><span class="fill"></span></footer>`;
  const tree = ({ paused = false, head = "", band = "", rail = "", isHere = true }) => `<aside class="glass-side on-glass left" style="width:276px"><div class="slot-boxes"><div class="slot-box"><section class="slot-view agents-tool"><header><h2>Agents</h2>${head}<button class="map-key">${I.Maximize2}Map</button></header>${band}
    <div class="scroll atree"><ul class="rail">${rail}<li><button class="row">${I.SquareKanban}<span class="name">Board</span></button></li><li><button class="row">${I.ChartGantt}<span class="name">Overview</span></button></li></ul>
    <div class="ag-groups">${agents.map((a) => group(a, paused, isHere && a.here)).join("")}</div></div></section></div></div>${dock}</aside>`;

  const line = ([kind, a, b, c]) => (kind === "tool" ? `<p class="tool"><b>${a}</b>(${b})</p><p class="out">${c}</p>` : `<p class="${kind}">${a}</p>`);
  const terminal = (said, typing = "") => `<div class="talk-term">${said.map(line).join("")}<div class="prompt">${typing}<i></i></div><p class="foot">? for shortcuts</p></div>`;
  const harbor = `<div class="well"><main class="main-area"><div class="session-bar"><span class="branch">${I.Folder}<span>~/code/harbor</span></span><span class="fill"></span></div>${terminal(talk)}</main></div>`;

  const names = (list) => `<p class="pz-names">${list.map((r) => `<span>${mark(r.agent)}${r.name}</span>`).join("")}</p>`;
  const work = (r, act) => `<div class="pz-row">${mark(r.agent)}<b>${r.name}</b><span class="thr-id">${r.id}</span><code>${r.does}</code><span class="end">${r.since}</span>${act ? `<button>Cut off now</button>` : ""}</div>`;
  const question = asking.map((a) => `<div class="pz-row asks">${mark(a.agent)}<b>${a.topic}</b><span class="says">${a.asks}</span></div>`).join("");
  const before = `<h2>${I.Pause}Pause all work<span>on this machine</span></h2>
    <h3>${standing.length} stop at once</h3>${names(standing)}
    <h3>${ending.length} first end the command that runs</h3>${ending.map((r) => work(r)).join("")}
    <h3>1 asks you, and its question stays open</h3>${question}
    <p class="pz-foot">Until you say Go on, no card starts, and results wait. What you type yourself still gets its answer.</p>
    <div class="thr-acts"><button class="thr-go">Pause all</button><button>Only the starts of cards</button></div>`;
  const during = `<h2>${I.Pause}Paused<span>since 14:20, on this machine</span></h2>
    <h3>${ending.length} still end a command</h3>${ending.map((r) => work(r, true)).join("")}
    <h3>${standing.length} are paused</h3>${names(standing)}<p class="pz-foot">The server of Soft dusk runs on.</p>
    <h3>1 asks you</h3>${question}
    <h3>Waits for Go on</h3><p class="pz-foot">3 cards in Ready, 1 result for Night colours</p>
    <div class="thr-acts"><button class="thr-go">Go on</button></div>`;
  const island = (inner) => `<div class="scrim-here"></div><div class="pz-island pz-sheet">${inner}</div>`;

  const globalRow = (end, on) => `<li><button class="row" aria-current="${!!on}">${on ? `<i class="plate"></i>` : ""}${I.Globe}<span class="name">Global</span>${end}</button></li>`;
  const globalRoom = (said, side) => `<div class="well"><main class="main-area pz-split"><section><div class="session-bar"><span class="branch">${I.Globe}<span>All Agents on this machine</span></span><span class="fill"></span></div>${terminal(said)}</section><aside class="pz-side pz-sheet">${side}</aside></main></div>`;

  window.pauseMoments = { ask: "1. You ask for the pause", rest: "2. In the pause: another Agent is on the screen, and two agents still end a command", look: "3. You look at what stands, and say Go on" };
  window.pauseForms = {
    a: { name: "In the island", says: "Two bars stand at the top right on every screen. They open the island, which says what will happen. In the pause the island itself says it, with Go on in it.",
      draw: { ask: () => strip(atHarbor, "", key("Pause", true)) + tree({}) + harbor + island(before),
        rest: () => strip(atHarbor, pill("2 end a command")) + tree({ paused: true }) + harbor,
        look: () => strip(atHarbor, pill("2 end a command")) + tree({ paused: true }) + harbor + island(during) } },
    b: { name: "At the head of the Agents tree", says: "The bars stand beside Map, over the sessions that they stop. In the pause a band stands there. When the left side is closed or shows another view, you do not see the pause.",
      draw: { ask: () => strip(atHarbor, "") + tree({ head: key("Pause", true, "pz-key") }) + harbor + `<div class="pz-card pz-sheet">${before}</div>`,
        rest: () => strip(atHarbor, "") + tree({ paused: true, band: `<div class="pz-band">${I.Pause}<span><b>Paused</b><br>2 end a command</span><button class="pz-on">${I.Play}Go on</button></div>` }) + harbor,
        look: () => strip(atHarbor, "") + tree({ paused: true, band: `<div class="pz-band open">${I.Pause}<span><b>Paused</b><br>2 end a command</span><button class="pz-on">${I.Play}Go on</button></div>` }) + harbor + `<div class="pz-card low pz-sheet">${during}</div>` } },
    c: { name: "In the global session", says: "You ask for it in the talk, or click it in the column beside. The column shows all work. In another Agent only the row Global says that work is paused. It must wait until the global session is built.",
      draw: { ask: () => strip(atGlobal, "") + tree({ rail: globalRow("", true), isHere: false }) + globalRoom([...global, offered], before),
        rest: () => strip(atHarbor, "") + tree({ paused: true, rail: globalRow(`<span class="end pz-word">paused</span>`) }) + harbor,
        look: () => strip(atGlobal, "") + tree({ paused: true, rail: globalRow(`<span class="end pz-word">paused</span>`, true), isHere: false }) + globalRoom([...global, offered], during) } },
  };
})();
