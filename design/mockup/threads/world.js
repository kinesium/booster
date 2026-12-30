/* The invented Agent of the mockup, its threads, and what waits for the Operator. */
window.threadWorld = {
  hue: { harbor: ["ha", 255], ledger: ["le", 48], tally: ["ta", 172], lighthouse: ["li", 300], "tide-table": ["ti", 220], atlas: ["at", 250] },
  threads: [
    { name: "Bookings open at 7", state: "idle", here: true, owners: [{ name: "Open at 7", id: "k2m6", state: "background", end: "waits for CI" }] },
    { name: "What guests ask most", state: "working", owners: [] },
    { name: "The berth map", state: "idle", owners: [{ name: "Night colours", id: "n4c7", state: "waiting", end: "asks", parts: [["Colours of the gate", "working"], ["Colours of the map", "working"]] }] },
    { name: "Prices for next year", state: "asleep", owners: [] },
  ],
  report: {
    name: "Evening reminder", id: "r5t8", when: "now", done: true,
    says: "Guests get the reminder at 18:00, the evening before.",
    proof: "PR #61 is on main, and its checks passed.",
    left: "Nobody tried a phone with no network.",
    next: "The reminder in German",
  },
  said: [
    ["you", "Boats from the north arrive at 6:30. Can the bookings open at 7?"],
    ["say", "Yes. The hour stands in one place, and the first mail names it. That is one part, so one worker can own it."],
    ["you", "Good, start it. And what do the guests do from 6:30 to 7?"],
    ["tool", "Bash", "kalfa agents worker --branch feat/open-at-7", "k2m6 has the Task"],
    ["say", "Open at 7 (k2m6) has the work, and it asks you there. For the half hour I see two ways:"],
    ["item", "1. A waiting berth at the outer pier, free until 7."],
    ["item", "2. A call to the office, which somebody must then answer at 6:30."],
    ["you", "The first mail must also say it in German."],
    ["say", "That is for Open at 7 (k2m6). It has your words, and its answer comes there."],
  ],
  typing: "The waiting berth sounds right, but who tells the",
  forYou: {
    Questions: [
      { agent: "ledger", name: "The books of this year", says: "Do I close December with the two open bills?", when: "8 days", state: "waiting", act: "Answer" },
      { agent: "harbor", name: "Night colours", id: "n4c7", says: "Which of the two blues do you want for the gate?", when: "2 h", state: "waiting", act: "Answer" },
    ],
    Stuck: [{ agent: "tally", name: "Perf first second", id: "w8d2", says: "It stopped and does not say what it waits for.", when: "3 h", state: "stuck", act: "Look" }],
    Reports: [
      { agent: "tide-table", name: "Sheet at 7", id: "g6h3", says: "Not done: the printer at the gate gives no answer.", when: "1 h", state: "not-done", act: "Open" },
      { agent: "harbor", name: "Evening reminder", id: "r5t8", says: "Guests get the reminder at 18:00, the evening before.", when: "now", state: "done", act: "Open" },
    ],
  },
};
