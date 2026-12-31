import { agentsScene } from "./agents-scene.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/same-marks-run.mjs <empty folder with a short path>");
const { base, post, booster, key, shift, header, isSeen, clicks, mainOf, opens, comesUp, startsMain, startsSession, sentBy, takenBy, readsRequests, evaluate, shot, until, isTrue, run } = await agentsScene(folder, "same-marks");

const inTree = (s) => (s.main ? header(s.main) : `document.querySelector('.atree .gr${s.held ? `[data-card="${s.box}"]` : `[data-session="${s.id}"]`}')`);
const onMap = (s) => `document.querySelector('.map.open .map-name[data-id="${s.box ?? `s:${s.id}`}"]')`;
const named = (rows, name, title) => `[...document.querySelectorAll("${rows}")].find((r) => r.querySelector("${name}")?.innerText === ${JSON.stringify(title)})`;
const inRecent = (s) => named(".way-back .row", ".name", s.title);
const inForYou = (s) => (s.held ? `[...document.querySelectorAll(".for-you .wait")].find((r) => r.innerText.includes(${JSON.stringify(s.title)}))` : named(".for-you .wait", ".who b", s.title));
const drawn = (row) => `(() => {
  const mark = ${row}?.querySelector(".kind, .tile");
  if (!mark) return "no mark";
  const [sign, dot] = [mark.firstElementChild, mark.querySelector(".state")];
  return [mark.matches(".tile") ? sign.innerText : mark.classList[1] + " " + sign.querySelector("svg").getAttribute("class").split(" ").at(-1), sign.title, getComputedStyle(sign).backgroundColor, dot?.classList[1] ?? "no state"].join(" | ");
})()`;
const lineOf = (row) => `${row}?.querySelector(".now")?.lastChild.textContent ?? "no line"`;
const lineOnMap = (s) => `document.querySelector('.map.open .map-now[data-id="${s.box ?? `s:${s.id}`}"]')?.innerText ?? "no line"`;
const recentKey = () => (process.platform === "darwin" ? key("e", 4 | shift) : key("e", 2 | shift));

await run(async () => {
  await comesUp();
  await Promise.all(["harbor", "ledger"].map(startsMain));
  const [harbor, ledger] = [(await mainOf("harbor")).id, (await mainOf("ledger")).id];
  const starts = async (title, prompt, state, of) => ({ title, id: await startsSession(title, { agent: "harbor", prompt, state, ...of }), asks: state === "waiting" });
  const plan = await starts("Berths that wait", "wait", "idle", { role: "orchestrator", by: harbor });
  const asked = { ...(await starts("The tides by hand", "wait", "idle", { role: "request" })), box: "t:tides" };
  const lamp = { ...(await starts("A lamp at the pier", "ask: Is the lamp red or white?", "waiting", { role: "request" })), box: "t:lamp" };
  const others = await Promise.all([
    starts("A calm board", "run: make charts -j 2 && make lamps", "working", { role: "worker", by: harbor }),
    starts("What holds a berth", "work", "working", { role: "worker", by: plan.id }),
    starts("The new pier", "ask: May it be longer?", "waiting", { role: "worker", by: harbor }),
    starts("The harbour plan", "ask: Which part comes first?", "waiting", { role: "orchestrator", by: harbor }),
    starts("The guided tour", "ask: Do you want a list of old tours?", "waiting"),
  ]);
  const asks = sentBy("ledger", ledger, "harbor");
  const requests = [asks("tides", "Harbor sends the tides by itself", takenBy(asked.id)), asks("lamp", "A lamp for the pier", takenBy(lamp.id))];
  await readsRequests(requests);
  const part = await starts("The tide sign", "work", "working", { role: "worker", by: asked.id });
  const held = { title: "Harbor takes the new release rules", box: "t:rules", held: true, asks: true };
  await readsRequests([...requests, asks("rules", held.title, { waits: "operator" }), asks("buoy", "A buoy for the pier")]);
  booster("prompt", ledger, "ask: Shall the books close today?");
  await until("the main session of ledger asks", `!!${header("ledger")}.querySelector(".state.waiting")`);

  const mains = [{ title: "The books this week", id: ledger, main: "ledger", box: "a:ledger", asks: true }, { title: "The port this week", id: harbor, main: "harbor", box: "a:harbor" }];
  for (const { id, title } of mains) await post(`/api/sessions/${id}/name`, { name: title });
  const sessions = [plan, asked, lamp, ...others, part, held, ...mains];
  for (const s of [...mains, ...sessions.filter((s) => !s.held && !s.main)]) {
    await clicks(inTree(s));
    await until(`${s.title} is on the screen`, `${inTree(s)}.matches('[aria-current="true"]')`);
  }
  const marks = await Promise.all(sessions.map((s) => evaluate(drawn(inTree(s)))));
  console.log(marks.map((m, i) => `       ${m} | ${sessions[i].title}`).join("\n"));
  isTrue("the tree has a mark for each of them, and only what is of one type, for one Agent and in one state looks alike", !marks.includes("no mark") && new Set(marks).size === 10);
  const areThere = async (place, rowOf, which) => {
    for (const [i, s] of sessions.entries()) if (which(s)) await isSeen(`${place}: ${s.title}`, `${drawn(rowOf(s))} === ${JSON.stringify(marks[i])}`);
  };
  const under = sessions.filter((s) => !s.main);
  const lines = await Promise.all(under.map((s) => evaluate(lineOf(inTree(s)))));
  console.log(lines.map((l, i) => `       ${l} | ${under[i].title}`).join("\n"));
  isTrue("in the tree an orchestrator and a request at rest wait for their part", [plan, asked].every((s) => lines[under.indexOf(s)] === "waits for its part"));
  isTrue("one that works says what it runs", lines[under.indexOf(others[0])] === "runs make charts -j 2");
  await shot("1-the-tree");

  await clicks(`document.querySelector(".agents-tool .map-key")`);
  await until("the map is there", `!!document.querySelector(".map.open:not(.opens)")`);
  await areThere("the map has the same mark", onMap, () => true);
  for (const [i, s] of under.entries()) await isSeen(`the map has the same line: ${s.title}`, `(${lineOnMap(s)}) === ${JSON.stringify(lines[i])}`);
  isTrue("a request that nobody works on says what happened last", (await evaluate(lineOnMap({ box: "t:buoy" }))).startsWith("ledger asked"));
  isTrue("a request that nobody works on has its sign and no state", (await evaluate(drawn(onMap({ box: "t:buoy" })))).endsWith("| no state"));
  await shot("2-the-map");
  await key("Escape");
  await until("the map is gone", `!document.querySelector(".map")`);

  await recentKey();
  await until("Recent is there", `!!document.querySelector(".way-back .row .name")`);
  await areThere("Recent has the same mark", inRecent, (s) => !s.held);
  await shot("3-recent");
  await key("Escape");

  await clicks(`document.querySelector(".window-strip .bead")`);
  await until("For you is there", `!!document.querySelector(".for-you .wait")`);
  await areThere("For you has the same mark", inForYou, (s) => s.asks);
  await shot("4-for-you");
  await key("Escape");

  await fetch(`${base}/api/settings/theme`, { method: "PUT", body: JSON.stringify("frost") });
  await until("the light theme is on", `document.documentElement.dataset.ground === "light"`);
  await clicks(`document.querySelector(".agents-tool .map-key")`);
  await until("the map is there again", `!!document.querySelector(".map.open:not(.opens)")`);
  await shot("5-the-map-in-light");
});
