/* The invented conversations of the mockup, and the few Agents beside them. */
window.talkWorld = (() => {
  const hue = { harbor: ["ha", 255], ledger: ["le", 48], tally: ["ta", 172], lighthouse: ["li", 300], "tide-table": ["ti", 220], atlas: ["at", 250] };
  /* state: waiting, working, idle or asleep. `task` is what it is for, `says` where it stands, `to` the Agents that have work from it. */
  const talks = [
    { id: "hours", name: "The harbor opens at 7", state: "idle", when: "now", day: "Today", task: "Open the harbor at 7 from April on", says: "harbor is done, tide-table works", folder: "~/Conversations/2026-12-28 The harbor opens at 7",
      to: [{ agent: "harbor", state: "done", says: "The page and the mail say 7" }, { agent: "tide-table", state: "working", says: "The sheet at the gate" }] },
    { id: "heat", name: "Two offers for the heating", state: "waiting", when: "12 min", day: "Today", task: "Choose who puts in the heat pump", says: "Do you want the longer warranty?", files: 2, to: [] },
    { id: "fan", name: "The laptop's fan at night", state: "working", when: "4 min", day: "Today", task: "Find what wakes the fan at night", says: "It reads last night's log", to: [] },
    { id: "letter", name: "A letter to the harbour office", state: "idle", when: "40 min", day: "Today", task: "Ask for a second berth", says: "The letter is ready to print", files: 1, to: [] },
    { id: "crew", name: "An app for the crew list", state: "asleep", when: "yesterday", day: "Earlier", task: "See if the crew list is worth an app", says: "Worth it once two boats use it", to: [] },
    { id: "photos", name: "Where old photos go", state: "asleep", when: "Friday", day: "Earlier", task: "Keep the photos safe for years", says: "Two disks, one of them elsewhere", to: [{ agent: "atlas", state: "done", says: "" }] },
    { id: "downloads", name: "What fills Downloads", state: "asleep", when: "Friday", day: "Earlier", task: "Clear the folder Downloads", says: "9 GB can go; nothing was deleted", folder: "~/Downloads", to: [] },
    { id: "knots", name: "Six knots worth knowing", state: "asleep", when: "21 Dec", day: "Earlier", task: "Learn the knots for a small boat", says: "Four of six are done", to: [] },
  ];
  const you = (t) => ["you", t], say = (t) => ["say", t], item = (t) => ["item", t], tool = (name, arg, out) => ["tool", name, arg, out], came = (t) => ["came", t];
  const said = [
    you("The harbor opens at 7 and not at 8 from the first of April. What has to change?"),
    tool("Bash", 'rg -n "08:00" ~/code', "4 hits in harbor and tide-table"),
    say("The hour stands in two places, and each has its own Agent:"),
    item("1. harbor: the booking page and the first mail to a guest."),
    item("2. tide-table: the sheet that hangs at the gate."),
    item("I can send each of them a request. Do I send both?"),
    you("Yes, send both. The sheet can wait until March."),
    tool("Bash", "kalfa agents request new --to harbor", "harbor took the request"),
    tool("Bash", "kalfa agents request new --to tide-table", "tide-table took the request"),
    say("Both have it. Their answers come here."),
    came("harbor is done: The page and the mail say 7. PR #52 is merged."),
    say("harbor is done: guests see 7 from the first of April on. tide-table still works on the sheet."),
  ];
  return { hue, talks, said };
})();
