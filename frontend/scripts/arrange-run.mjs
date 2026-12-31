import { readFileSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { agents, agentsScene } from "./agents-scene.mjs";
import { wait } from "./scratch.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/arrange-run.mjs <empty folder with a short path>");
const { at, env, booster, get, post, drawn, marks, mark, header, isSeen, stands, focused, key, alt, shift, focuses, drags, rightClicks, clicks, mainOf, openingEnds, opens, bead, comesUp, startsMain, send, evaluate, shot, until, click, isTrue, run, startCore, stopCore } = await agentsScene(folder, "arrange");
const asAnAgent = (path, body) =>
  new Promise((done, fail) => {
    request({ socketPath: at(`run/booster-${env.BOOSTER_INSTANCE}/core.sock`), path, method: "POST" }, (r) => done(r.statusCode)).on("error", fail).end(JSON.stringify(body));
  });
const kept = async () => (await get("/api/agents")).agents.map((a) => (a.hidden ? `(${a.name})` : a.name)).join(" ");

await run(async () => {
  await comesUp();
  await Promise.all(agents.map(startsMain));
  await stands("twelve Agents stand in the order of the registry", agents.join(" "));
  for (const name of ["tally", "atlas", "ledger", "harbor"]) await opens(name);
  await shot("1-before");

  await drags("tally", "harbor", "2-a-drag");
  let order = "tally harbor ledger tide-table lighthouse atlas pier buoy moor signal chart-room ferry-web";
  await stands("by mouse: tally goes before harbor", order);
  isTrue("the core keeps it", (await kept()) === order);
  isTrue("the drag opened nothing", await evaluate(`!!${header("harbor")}.closest(".gh.here")`));

  await focuses("ledger");
  await key("ArrowDown", alt | shift);
  await key("ArrowDown", alt | shift);
  await key("ArrowDown", alt | shift);
  await key("ArrowUp", alt | shift);
  order = "tally harbor tide-table lighthouse ledger atlas pier buoy moor signal chart-room ferry-web";
  await stands("by keys: ledger goes three down and one up", order);
  isTrue("the focus goes with it", (await evaluate(focused)) === "ledger");

  await clicks(`${header("pier")}.closest(".gh").querySelector(".ghide")`);
  await isSeen("by mouse: the button in its header hides pier", `${marks} === "pier"`);
  await rightClicks(header("tally"));
  await click("Hide tally", { within: "[role=menu]" });
  await isSeen("by mouse: its menu hides tally", `${marks} === "tally pier"`);
  for (const name of ["ledger", "buoy", "moor", "signal"]) {
    await focuses(name);
    await key("h");
    await isSeen(`by keys: H hides ${name}`, `!!${mark(name)} && !${header(name)}`);
  }
  isTrue("the focus stays in the tree, at the next Agent", (await evaluate(focused)) === "chart-room");
  const shown = "harbor tide-table lighthouse atlas chart-room ferry-web";
  const foot = "tally ledger pier buoy moor signal";
  await stands("the others keep their order", shown);
  isTrue("and so do the hidden ones", (await evaluate(marks)) === foot);
  const arranged = "(tally) harbor tide-table lighthouse (ledger) atlas (pier) (buoy) (moor) (signal) chart-room ferry-web";
  isTrue("the core keeps both", (await kept()) === arranged);
  await shot("3-hidden");

  const ledger = await mainOf("ledger");
  const atlas = await mainOf("atlas");
  const same = async (what) => isTrue(what, (await evaluate(drawn)) === shown && (await evaluate(marks)) === foot && (await kept()) === arranged);
  booster("prompt", ledger.id, "work");
  await isSeen("a hidden Agent works on, and its mark says so", `!!${mark("ledger")}.querySelector(".state.working")`);
  await same("its work moves no Agent");
  writeFileSync(at("home/turn-ends"), "");
  await isSeen("its turn ends", `!${mark("ledger")}.querySelector(".state.working")`);
  await same("the end of its turn moves no Agent");
  booster("prompt", ledger.id, "ask");
  await isSeen("a hidden Agent asks: its mark is amber", `${mark("ledger")}.matches(".asks") && !!${mark("ledger")}.querySelector(".state.waiting")`);
  await isSeen("the foot says it", `document.querySelector(".foot-head").innerText.replace(/\\s+/g, " ").trim() === "6 hidden 1 asks"`);
  await isSeen("the bead counts it", `${bead} === "1"`);
  await same("its question moves no Agent");
  booster("prompt", atlas.id, "ask");
  await isSeen("an Agent that is shown asks too", `!!${header("atlas")}.querySelector(".state.waiting") && ${bead} === "2"`);
  await same("and that moves none");
  await shot("4-a-hidden-one-asks");

  await until("the bead opens For you, once the island's own question is put away", `(() => {
    if (document.querySelector(".for-you")) return true;
    ([...document.querySelectorAll(".island-place button")].find((b) => b.innerText === "Later") ?? document.querySelector(".island-place .bead"))?.click();
    return false;
  })()`);
  const question = `[...document.querySelectorAll(".for-you .questions .wait")].find((w) => w.querySelector('[title="ledger"]'))`;
  await isSeen("For you has the hidden Agent's question, beside the other one", `!!${question} && document.querySelectorAll(".for-you .questions .wait").length === 2`);
  await shot("5-for-you");
  await clicks(question);
  await isSeen("a hidden Agent on the screen stands in its own place and says that it is hidden", `${drawn} === "harbor tide-table lighthouse ledger atlas chart-room ferry-web" && ${header("ledger")}.innerText.includes("hidden") && !${mark("ledger")}`);
  await shot("6-a-hidden-one-on-the-screen");
  await opens("harbor");
  await same("once another one is on the screen, it is at the foot again");

  await click("Map", { within: ".agents-tool" });
  await isSeen("the map shows the hidden ones too", `["harbor", "tally", "ledger", "pier"].every((name) => [...document.querySelectorAll(".map *")].some((e) => e.innerText?.trim() === name))`);
  await shot("8-the-map");

  await stopCore();
  await startCore();
  await evaluate("localStorage.clear()");
  await send("Page.reload");
  await wait(500);
  await stands("a new core and a new window have the same order", shown);
  await openingEnds();
  isTrue("and the same hidden Agents", (await evaluate(marks)) === foot && (await kept()) === arranged);

  await clicks(`document.querySelector(".foot-head")`);
  await isSeen("a click on the foot opens the hidden Agents as headers", `document.querySelectorAll(".tree-foot .gh").length === 6`);
  await shot("7-the-foot-open");
  await clicks(`${header("pier")}.closest(".gh").querySelector(".ghide")`);
  await stands("by mouse: pier is back in its place", "harbor tide-table lighthouse atlas pier chart-room ferry-web");
  await focuses("the foot");
  await key("ArrowLeft");
  await isSeen("by keys: the foot shuts", `${marks} === "tally ledger buoy moor signal"`);
  await focuses("tally");
  await key("h");
  await stands("by keys: H on its mark brings tally back to its place", "tally harbor tide-table lighthouse atlas pier chart-room ferry-web");
  isTrue("and the focus goes with it", (await evaluate(focused)) === "tally");

  const file = () => readFileSync(at(`home/.local/state/booster-${env.BOOSTER_INSTANCE}/agents-tree.json`), "utf8");
  const before = file();
  isTrue("the core refuses an unknown Agent", (await post("/api/agents/nobody/move", { before: "harbor" })) === 404 && (await post("/api/agents/harbor/move", { before: "../ledger" })) === 404);
  isTrue("and one before itself", (await post("/api/agents/harbor/move", { before: "harbor" })) === 400);
  isTrue("and each change by an agent", (await asAnAgent("/api/agents/harbor/hidden", { hidden: true })) === 403 && (await asAnAgent("/api/agents/harbor/move", { before: "" })) === 403);
  isTrue("and the file stays as it was", file() === before);
});
