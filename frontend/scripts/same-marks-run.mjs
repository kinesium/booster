import { agentsScene } from "./agents-scene.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/same-marks-run.mjs <empty folder with a short path>");
const { base, key, alt, shift, header, isSeen, clicks, mainOf, opens, comesUp, startsMain, startsSession, sentBy, takenBy, readsRequests, evaluate, shot, until, isTrue, run } = await agentsScene(folder, "same-marks");

const inTree = (s) => (s.main ? header("harbor") : `document.querySelector('.atree .gr[data-session="${s.id}"]')`);
const onMap = (s) => `document.querySelector('.map.open .map-name[data-id="${s.box ?? `s:${s.id}`}"]')`;
const named = (rows, name, s) => `[...document.querySelectorAll("${rows}")].find((r) => r.querySelector("${name}")?.innerText === ${JSON.stringify(s.title)})`;
const inRecent = (s) => named(".way-back .row", ".name", s);
const drawn = (row) => `(() => {
  const mark = ${row}?.querySelector(".kind, .tile");
  if (!mark) return "no mark";
  const [sign, dot] = [mark.firstElementChild, mark.querySelector(".state")];
  return [mark.matches(".tile") ? sign.innerText : mark.classList[1] + " " + sign.querySelector("svg").getAttribute("class").split(" ").at(-1), sign.title, getComputedStyle(sign).backgroundColor, dot?.classList[1] ?? "no state"].join(" | ");
})()`;
const recentKey = () => (process.platform === "darwin" ? key("e", 4 | shift) : key("e", 2 | shift));

await run(async () => {
  await comesUp();
  await Promise.all(["harbor", "ledger"].map(startsMain));
  const [harbor, ledger] = [(await mainOf("harbor")).id, (await mainOf("ledger")).id];
  const starts = async (title, of) => ({ title, id: await startsSession(title, of) });
  const worker = await starts("A calmer arrivals board", { agent: "harbor", role: "worker", by: harbor, prompt: "work", state: "working" });
  const plan = await starts("Berths that wait", { agent: "harbor", role: "orchestrator", by: harbor, prompt: "wait", state: "idle" });
  const part = await starts("What holds a berth", { agent: "harbor", role: "worker", by: plan.id, prompt: "work", state: "working" });
  const tour = await starts("The guided tour", { agent: "harbor", prompt: "ask: Do you want a list of old tours?", state: "waiting" });
  const asked = await starts("The tides go by themselves", { agent: "harbor", role: "request", prompt: "wait", state: "idle" });
  const request = sentBy("ledger", ledger, "harbor")("tides", "Harbor sends the tides by itself", takenBy(asked.id));
  await readsRequests([request]);
  const sign = await starts("The tide sign", { agent: "harbor", role: "worker", by: asked.id, prompt: "ask: Is the sign blue or white?", state: "waiting" });
  await readsRequests([request, sentBy("ledger", ledger, "harbor")("lamp", "A lamp for the pier")]);

  await opens("harbor");
  const main = { title: await evaluate(`${header("harbor")}.querySelector(".gtopic .name").innerText`), id: harbor, main: true, box: "a:harbor" };
  const sessions = [worker, plan, part, { ...asked, box: "t:tides" }, sign, tour, main];
  for (const s of sessions) {
    await clicks(inTree(s));
    await until(`${s.title} is on the screen`, `${inTree(s)}.matches('[aria-current="true"]')`);
  }
  const marks = await Promise.all(sessions.map((s) => evaluate(drawn(inTree(s)))));
  console.log(marks.map((m, i) => `       ${m} | ${sessions[i].title}`).join("\n"));
  isTrue("only the two workers of the same Agent look alike in the tree", new Set(marks).size === 6 && marks[0] === marks[2] && !marks.includes("no mark"));
  const areThere = async (place, rowOf) => {
    for (const [i, s] of sessions.entries()) await isSeen(`${place}: ${s.title}`, `${drawn(rowOf(s))} === ${JSON.stringify(marks[i])}`);
  };
  await shot("1-the-tree");

  await clicks(`document.querySelector(".agents-tool .map-key")`);
  await until("the map is there", `!!document.querySelector(".map.open:not(.opens)")`);
  await areThere("the map has the same mark", onMap);
  isTrue("a request that nobody works on has its sign and no state", (await evaluate(drawn(onMap({ box: "t:lamp" })))).endsWith("| no state"));
  await shot("2-the-map");
  await key("Escape");
  await until("the map is gone", `!document.querySelector(".map")`);

  await recentKey();
  await until("Recent is there", `!!document.querySelector(".way-back .row .name")`);
  await areThere("Recent has the same mark", inRecent);
  await shot("3-recent");
});
