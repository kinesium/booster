import { writeFileSync } from "node:fs";
import { agents, agentsScene } from "./agents-scene.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/one-open-run.mjs <empty folder with a short path>");
const { at, booster, get, post, marks, mark, header, isSeen, stands, focused, key, focuses, middleOf, mouse, clicks, mainOf, openingEnds, opens, comesUp, startsMain, send, evaluate, shot, until, click, isTrue, run } = await agentsScene(folder, "one-open", { lone: ["dock", "reef"] });

const minute = 60_000;
const clockThatMoves = `(() => {
  const RealDate = Date, realTimeout = window.setTimeout.bind(window), late = [];
  let ahead = 0;
  window.Date = class extends RealDate {
    constructor(...of) { of.length ? super(...of) : super(RealDate.now() + ahead); }
    static now() { return RealDate.now() + ahead; }
  };
  window.setTimeout = (does, ms = 0, ...of) => {
    const timer = realTimeout(does, ms, ...of);
    if (ms > ${minute}) late.push({ timer, does, at: Date.now() + ms });
    return timer;
  };
  window.goesOn = (ms) => {
    ahead += ms;
    for (const one of late.splice(0)) one.at <= Date.now() ? (clearTimeout(one.timer), one.does()) : late.push(one);
  };
})()`;
const passes = (minutes) => evaluate(`goesOn(${minutes * minute})`);

const openGroups = `[...document.querySelectorAll(".atree .ag-group.open .gname")].map((n) => n.innerText).join(" ")`;
const areOpen = (what, names) => isSeen(what, `${openGroups} === ${JSON.stringify(names)}`);
const groupOf = (name) => `${header(name)}.closest(".gh")`;
const arrow = (name) => `${groupOf(name)}.querySelector(".gfold")`;
const topic = (name) => `${groupOf(name)}.querySelector(".gtopic")`;
const rowsIn = (name) => `[...document.querySelectorAll('[aria-label="The Agent ${name}"] .gr .name')].map((n) => n.innerText).join(" | ")`;
const place = (name) => `[...document.querySelectorAll(".atree .ag-group .gname")].findIndex((n) => n.innerText === "${name}")`;
const tree = `[...document.querySelectorAll(".atree :is(.ag-group .gname, .gr .name, .foot-mark)")].map((e) => e.innerText || e.dataset.group).join(" | ")`;

const isIn = (name) => (s) => s.dir.endsWith(`/code/${name}`) && s.kalfaRole !== "main";
const stateOf = (s) => (s.shown ?? s.status)?.state;
async function truthOf(name) {
  const rows = (await get("/api/sessions")).filter(isIn(name));
  const [asks, works] = ["waiting", "working"].map((state) => rows.filter((s) => stateOf(s) === state).length);
  return [asks && `${asks} ask${asks === 1 ? "s" : ""}`, works && `${works} work${works === 1 ? "s" : ""}`].filter(Boolean).join(", ");
}
async function countsRight(what, name) {
  await isSeen(`${what}: ${await truthOf(name)}`, `(${groupOf(name)}.querySelector(".counts")?.getAttribute("aria-label") ?? "") === ${JSON.stringify(await truthOf(name))}`);
}
const reaches = (id, state) => until(`${id} is ${state}`, `fetch("/api/sessions").then((r) => r.json()).then((all) => all.some((s) => s.id === ${JSON.stringify(id)} && (s.shown ?? s.status)?.state === ${JSON.stringify(state)}))`);
async function row(name, title, prompt, state) {
  const before = new Set((await get("/api/sessions")).map((s) => s.id));
  booster("new", "-kind", "claude", "-dir", at("home/code", name), "-prompt", prompt);
  const { id } = (await get("/api/sessions")).filter(isIn(name)).find((s) => !before.has(s.id));
  await post(`/api/sessions/${id}/name`, { name: title });
  await reaches(id, state);
  return id;
}

await run(async () => {
  await send("Page.addScriptToEvaluateOnNewDocument", { source: clockThatMoves });
  await comesUp();
  const awake = ["harbor", "ledger", "tide-table", "lighthouse", "tally"];
  await Promise.all(awake.map(startsMain));
  await send("Page.reload");
  await until("the page is there again", `!!window.goesOn && !!document.querySelector(".foot-mark")`);
  await openingEnds();
  await stands("the Agents where something went on stand in their order", awake.join(" "));
  const quiet = agents.filter((a) => !awake.includes(a));
  isTrue("each other one is a mark at the foot, in the same order, and so are the Projects with no Agent", (await evaluate(`[...document.querySelectorAll(".foot-mark")].map((m) => m.dataset.group).join()`)) === [...quiet, "project dock", "project reef"].join());
  isTrue("the line over them counts them", (await evaluate(`document.querySelector(".foot-head").innerText.trim()`)) === "9 at rest");
  isTrue("a mark has the name on hover", (await evaluate(`${mark("atlas")}.title`)) === "atlas, at rest: no main session runs");

  const board = await row("harbor", "The arrivals board", "work", "working");
  await row("harbor", "The tide sign", "ask: Does the sign look right?", "waiting");
  const rope = await row("ledger", "The rope", "work", "working");
  await row("ledger", "The berths", "work", "working");
  await row("ledger", "The invoice", "ask", "waiting");
  await row("tide-table", "The heights", "wait", "idle");
  booster("prompt", (await mainOf("tide-table")).id, "ask: Will you send the right heights?");

  await opens("harbor");
  await areOpen("by mouse: only the Agent on the screen is open", "harbor");
  isTrue("with its rows in the order in which they began", (await evaluate(rowsIn("harbor"))) === "The arrivals board | The tide sign");
  isTrue("an open one counts nothing, since its rows say it", await evaluate(`!${groupOf("harbor")}.querySelector(".counts")`));
  await countsRight("a shut header counts its rows", "ledger");
  await isSeen("and has the question of its main session, in amber", `${topic("tide-table")}.innerText.includes("Will you send the right heights?") && ${topic("tide-table")}.matches(".asks") && getComputedStyle(${topic("tide-table")}).color !== getComputedStyle(${topic("lighthouse")}).color`);
  isTrue("a row that is idle is in no count", await evaluate(`!${groupOf("tide-table")}.querySelector(".counts")`));
  await shot("1-one-open");

  await clicks(arrow("ledger"));
  await areOpen("by mouse: the arrow of another one opens one more", "harbor ledger");
  await shot("2-one-more");
  await opens("lighthouse");
  await areOpen("until another Agent comes on the screen: one with no row leaves none open", "");
  await opens("ledger");
  await areOpen("and one with rows is the only one", "ledger");

  await focuses("harbor");
  await key("ArrowRight");
  await areOpen("by keys: Right opens one more", "harbor ledger");
  await key("ArrowLeft");
  await areOpen("Left shuts it", "ledger");
  await key("Enter");
  await areOpen("Enter brings it on the screen, and it alone is open", "harbor");

  const still = async (what, act) => {
    const before = await evaluate(tree);
    await act();
    isTrue(what, (await evaluate(tree)) === before);
  };
  await click("Board", { within: ".atree" });
  await until("the Board", `!!document.querySelector(".board-area")`);
  await still("under the Board the last Agent stays open, and a row that ends its turn moves nothing", async () => {
    writeFileSync(at("home/turn-ends"), "");
    await reaches(board, "idle");
    await reaches(rope, "idle");
    await until("the mark is idle", `!!document.querySelector('.gr[data-session="${board}"] .state.idle')`);
  });
  await countsRight("the shut header follows", "ledger");
  await still("a row that asks moves nothing", async () => {
    booster("prompt", board, "ask");
    await reaches(board, "waiting");
    await until("the row is amber", `!!document.querySelector('.gr[data-session="${board}"] .state.waiting')`);
  });
  await still("a main session that asks moves no Agent", async () => {
    booster("prompt", (await mainOf("lighthouse")).id, "ask: Shall the lamp burn all night?");
    await until("its question", `${topic("lighthouse")}.innerText.includes("Shall the lamp burn all night?")`);
  });
  await still("and neither does one that asks in a shut group", async () => {
    booster("prompt", rope, "ask");
    await reaches(rope, "waiting");
  });
  await countsRight("which counts it", "ledger");

  await opens("tally");
  await opens("harbor");
  await focuses("tally");
  await passes(50);
  await stands("after 50 minutes nothing went to the foot", awake.join(" "));
  await passes(15);
  await stands("after an hour the Agent with no row and no question is at rest", "harbor ledger tide-table lighthouse");
  isTrue("at its own place in the line", (await evaluate(marks)).startsWith("tally atlas pier"));
  isTrue("and the keys that were on its header are on its mark", (await evaluate(focused)) === "tally");
  await shot("3-at-rest");

  await clicks(mark("tally"));
  await isSeen("by mouse: a click on its mark opens it, in its place", `!!${header("tally")}?.closest(".gh.here") && ${place("tally")} === 4 && !${mark("tally")}`);
  await passes(180);
  await isSeen("the Agent on the screen is never at rest", `!!${header("tally")} && !${mark("tally")}`);
  await click("Overview", { within: ".atree" });
  await isSeen("also while the Overview covers it", `!!${header("tally")} && !!document.querySelector(".overview")`);

  await focuses("harbor");
  await key("End");
  for (let i = 0; i < 20 && (await evaluate(focused)) !== "atlas"; i++) await key("ArrowUp");
  await key("Enter");
  await isSeen("by keys: Enter on a mark starts the main session of an Agent that has none, and it is on the screen", `!!${header("atlas")}?.closest(".gh.here")`);
  await isSeen("and tally, with nothing done for hours, is a mark again", `!!${mark("tally")} && !${header("tally")}`);

  await focuses("the foot");
  await key("ArrowRight");
  await isSeen("by keys: Right on the line opens the foot as headers with their names", `document.querySelectorAll(".tree-foot .gh").length === 9 && !document.querySelector(".foot-mark")`);
  isTrue("where a Project with no Agent has its ways", await evaluate(`!!document.querySelector('.tree-foot [aria-label="Make dock an Agent"]')`));
  await shot("4-the-foot-open");
  await key("ArrowLeft");
  await isSeen("Left shuts it", `document.querySelectorAll(".foot-mark").length === 9`);

  await clicks(`document.querySelector('.agents-tool [title="Open every group"]')`);
  await areOpen("one button opens every group that has rows", "harbor ledger tide-table");
  const fits = await evaluate(`(() => { const list = document.querySelector(".atree"); return [list.scrollHeight, list.clientHeight]; })()`);
  await clicks(`document.querySelector('.agents-tool [title="Shut every group but the one on the screen"]')`);
  await areOpen("and shuts all but the one on the screen", "");
  await opens("ledger");
  const [needs, has] = await evaluate(`(() => { const list = document.querySelector(".atree"); const last = list.querySelector(".tree-foot").getBoundingClientRect(); return [Math.round(last.bottom - list.getBoundingClientRect().top + list.scrollTop), list.clientHeight]; })()`);
  isTrue(`in a window of 900 px the twelve Agents need ${needs} of ${has} px, with every group open ${fits[0]}`, needs <= has);

  const tip = await middleOf(mark("moor"));
  await mouse("mouseMoved", tip, { button: "none" });
  isTrue("under the pointer is the mark, whose tip is its name", (await evaluate(`document.elementFromPoint(${tip.x}, ${tip.y}).closest("[title]").title`)).startsWith("moor"));
  await shot("5-the-foot");
});
