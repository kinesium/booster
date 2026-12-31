/* The Agents that the Operator hid, at the foot of the tree: three forms in the tree as it was. The second was picked, and calmFootLater has it in the calm tree. */
(() => {
  const I = window.talkIcons, { mark, agents, asks, oldGroup, groups, isAtRest, liveOf, picked } = window.calmParts;
  const hidden = ["tally", "atlas", "pier", "buoy", "moor", "signal", "ferry-web"];
  const isHidden = (a) => hidden.includes(a.name);
  const [away, shown] = [agents.filter(isHidden), agents.filter((a) => !isHidden(a))];
  const stateOf = (a) => { const all = [a.main, ...liveOf(a).flatMap(({ s, rows = [] }) => [s, ...rows])].filter(Boolean); return all.some(asks) ? "waiting" : all.some((s) => s.state === "working") ? "working" : a.main && "idle"; };
  const face = (a) => { const state = stateOf(a); return `<button class="foot-mark ${state === "waiting" ? "asks" : ""} ${a.main ? "" : "quiet"}" title="${a.name}"><span class="tile ${state ? "lit" : ""}">${mark(a.name)}${state ? `<span class="state ${state}"></span>` : ""}</span></button>`; };
  const head = (says, list, open = false) => { const n = list.filter((a) => stateOf(a) === "waiting").length; return `<button class="foot-head">${open ? I.ChevronDown : I.ChevronRight}<span>${says}</span>${n ? `<span class="gwaits">${n} asks</span>` : ""}</button>`; };
  const one = (a) => `<div class="gh single quiet"><button class="to-main"><span class="tile">${mark(a.name)}</span><span class="gname">${a.name}</span>${stateOf(a) === "waiting" ? `<span class="gside"><span class="gwaits">1 waits</span></span>` : ""}</button></div>`;
  const today = groups(shown.map(oldGroup).join(""));
  const marks = (list) => `<div class="foot-marks">${list.map(face).join("")}</div>`;
  const foot = (html) => `<div class="tree-foot">${html}</div>`;

  window.calmFoot = {
    f1: { name: "1 · One line", says: "The foot says how many are hidden and how many of them ask. A click opens the list. It is the shortest, but you do not see which Agent asks, and each one is two clicks away.",
      draw: () => today + foot(head("7 hidden", away)) },
    f2: { name: "2 · Marks on a line", says: "Under the count stands the mark of each hidden Agent, with its state in the corner. You see which one asks, and one click opens it. A click on the count opens them as headers, to bring one back.",
      draw: () => today + foot(head("7 hidden", away) + marks(away)) },
    f3: { name: "3 · A list of names", says: "Each hidden Agent keeps a line with its name, in grey, under one heading. You read the names with no pointer, but seven hidden Agents still take seven lines, so the tree is hardly shorter.",
      draw: () => today + foot(head("7 hidden", away, true) + `<div class="ag-group">${away.map(one).join("")}</div>`) },
  };
  const stays = (a) => !isHidden(a) && !isAtRest(a);
  window.calmFootLater = { name: "The picked foot in the calm tree", says: "",
    draw: () => picked(agents.filter(stays), foot(head(`${agents.filter((a) => isAtRest(a) && !isHidden(a)).length} at rest, 7 hidden`, away) + marks(agents.filter((a) => !stays(a))))) };
})();
