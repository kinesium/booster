window.pauseWorld = {
  hue: { harbor: ["ha", 255], ledger: ["le", 48], tally: ["ta", 172], lighthouse: ["li", 300], "tide-table": ["ti", 220], atlas: ["at", 250] },
  agents: [
    { agent: "harbor", topic: "Bookings open at 7", state: "idle", here: true, rows: [
      { name: "Open at 7", id: "k2m6", does: "npm test", since: "3 min" },
      { name: "Night colours", id: "n4c7", does: "" }] },
    { agent: "tide-table", topic: "The tables of the spring", state: "idle", rows: [{ name: "Sheet at 7", id: "g6h3", does: "make tables", since: "40 s" }] },
    { agent: "ledger", topic: "The books of this year", state: "waiting", asks: "Do I close December with the two open bills?", rows: [] },
    { agent: "tally", topic: "Tally, its next week", state: "idle", rows: [{ name: "Perf first second", id: "w8d2", does: "" }] },
    { agent: "lighthouse", topic: "The lamp and its hours", state: "idle", rows: [{ name: "Soft dusk", id: "p3v9", does: "", left: "its server runs on" }] },
    { agent: "atlas", topic: "Tiles for the coast", state: "idle", rows: [{ name: "Smaller tiles", id: "h7d4", does: "" }] },
  ],
  talk: [
    ["you", "Boats from the north arrive at 6:30. Can the bookings open at 7?"],
    ["say", "Yes. The hour stands in one place, and the first mail names it. That is one part, so one worker can own it."],
    ["you", "Good, start it."],
    ["tool", "Bash", "kalfa agents worker --branch feat/open-at-7", "k2m6 has the Task"],
    ["say", "Open at 7 (k2m6) has the work."],
  ],
  global: [
    ["you", "What goes on now?"],
    ["say", "Six agents work, and one asks you: ledger wants to know if December can be closed with the two open bills."],
    ["you", "Tell Night colours to take the darker blue."],
    ["say", "Night colours (n4c7) has your words."],
    ["you", "Pause everything, I have to leave."],
  ],
  offered: ["say", "The pause is beside this talk. It needs your click, since no agent can pause the work."],
};
