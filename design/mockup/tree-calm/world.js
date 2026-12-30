/* One invented evening with twelve Agents and 24 sessions, as busy as a real one. `over` is work whose Task is closed. */
window.calmWorld = {
  hue: { harbor: ["ha", 255], ledger: ["le", 48], "tide-table": ["ti", 220], lighthouse: ["li", 300], tally: ["ta", 172], atlas: ["at", 140], pier: ["pi", 20], buoy: ["bu", 90], moor: ["mo", 330], signal: ["si", 195], "chart-room": ["ch", 275], "ferry-web": ["fe", 65] },
  agents: [
    { name: "harbor", here: true, main: { name: "Release 2.4", state: "waiting", now: "Shall 2.4 go out tonight?", age: "5 min" },
      line: [
        { name: "Night colours for the gate", id: "n4c7", state: "idle", over: true, age: "23 h" },
        { name: "Tabs over the berth list", id: "c5q2", state: "idle", over: true, age: "7 h" },
        { name: "A pier of your choice", id: "x2m8", state: "idle", over: true, age: "6 h" },
        { name: "The guided tour", id: "f6y3", state: "waiting", now: "Do you want a list of old tours?", age: "2 h" },
        { name: "A calmer arrivals board", id: "t3s8", state: "working", now: "draws three forms", age: "9 min" },
      ],
      branches: [
        { lead: { name: "Berths that wait", id: "b3k2", state: "idle", now: "waits for its part n7j4", age: "26 min", waits: true },
          rows: [{ name: "What holds a berth", id: "n7j4", state: "working", now: "writes the run script", age: "26 min" }] },
        { from: "ledger", asks: "Harbor sends the tides by itself", work: { name: "The tides go by themselves", id: "y4p6", state: "waiting", now: "Does the sign look right to you?", age: "8 h" }, rows: [] },
        { from: "ledger", asks: "Harbor takes the new release rules", work: { name: "The new release rules", id: "j2b7", state: "working", now: "reads the checks of 2.4", age: "1 min" },
          rows: [{ name: "Tests that stop a release", id: "a6s5", finished: "Both tests hold on a slow machine", age: "22:41" }] },
      ] },
    { name: "ledger", main: { name: "The newest builds", state: "waiting", now: "Shall I start both cards now?", age: "1 min" },
      line: [{ name: "CI takes the old form too", id: "j6k9", state: "working", now: "runs the tests", age: "2 min" }],
      branches: [
        { lead: { name: "The release gate", id: "g5z2", state: "working", now: "reviews change 61 of 74", age: "12 min" }, rows: [], sent: [["harbor", "Harbor takes the new release rules"]] },
        { lead: { name: "The tides inside harbor", id: "m7y3", state: "waiting", now: "May a worker install 0.3.1 here?", age: "5 h" }, rows: [], sent: [["harbor", "Harbor sends the tides by itself"]] },
        { lead: { name: "Books on two machines", id: "s8k4", state: "idle", needs: true, now: "Run the search on the other laptop", age: "32 h" }, rows: [] },
        { lead: { name: "Builds for a trial", id: "v3m6", state: "working", now: "writes the request to harbor", age: "3 min" }, rows: [] },
      ] },
    { name: "tide-table", main: { name: "The tables of the spring", state: "waiting", now: "Will you send the right heights?", age: "8 h" },
      line: [
        { name: "Compare the scanners", id: "w3t8", state: "waiting", now: "Which account pays for the runs?", age: "31 h" },
        { name: "A sheet for others", id: "x9a2", state: "idle", over: true, age: "34 h" },
      ],
      branches: [{ lead: { name: "The sheet goes to the shop", id: "p4r7", state: "idle", needs: true, now: "The shop needs your address", age: "7 h" },
        rows: [{ name: "The package for the shop", id: "y8p5", state: "waiting", now: "Are these pictures good?", age: "6 h" }] }] },
    { name: "tally", main: { name: "Tally, its first week", state: "waiting", now: "Shall I ask for a place to run?", age: "8 d", old: true }, line: [], branches: [] },
    { name: "lighthouse", main: { name: "The lamp and its hours", state: "idle", now: "waits for the drill in December", age: "7 h" }, line: [], branches: [{ from: "moor", asks: "The lamp for a boat at night", rows: [] }] },
    { name: "atlas", main: { name: "Tiles for the coast", state: "idle", now: "", age: "35 h" }, line: [], branches: [] },
    ...["pier", "buoy", "moor", "signal", "chart-room", "ferry-web"].map((name) => ({ name, line: [], branches: [] })),
  ],
  said: [
    ["you", "Is everything in that should go out with 2.4?"],
    ["say", "Yes. Four changes are on develop, and their checks passed. One test failed once on a slow machine, and Tests that stop a release (a6s5) has repaired it."],
    ["you", "Good. Who works on the arrivals board?"],
    ["say", "A calmer arrivals board (t3s8). It draws three forms now, and it asks you there."],
    ["say", "Shall 2.4 go out tonight?"],
  ],
};
