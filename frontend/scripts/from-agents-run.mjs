import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { openPage, root, scratchHome } from "./scratch.mjs";

const [folder, copy] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/from-agents-run.mjs <empty folder with a short path> [cards.json]");
const instance = "from-agents";
const { at, env } = scratchHome(resolve(folder), instance);

const ago = (hours) => new Date(Date.now() - hours * 3_600_000).toISOString();
const own = (id, project, hours, text, more = {}) => ({ id, project, column: "inbox", notes: [{ text, written: ago(hours) }], ...more });
const found = (id, project, hours, title, goal, more = {}) => ({ id, project, column: "inbox", title, goal, doneWhen: "A test shows it.", added: ago(hours), ...more });
const invented = [
  own("gate", "harbor", 1, "the mail should say which gate to use"),
  own("dark", "harbor", 30, "the page blinds me at night", { topic: "page" }),
  found("tide", "harbor", 2, "The tide table skips a day", "The list has no row for the 31st.", { topic: "page" }),
  found("lamp", "harbor", 5, "The lamp test fails at times", "It reads the clock twice."),
  found("rope", "orchard", 3, "Two trees have one number", "The import counts from zero again."),
  found("sail", "orchard", 9, "The print cuts long names", "A name of 30 letters loses its end."),
  found("buoy", "harbor", 50, "Smaller pictures of the buoys", "The page loads four large ones.", { later: true, condition: "the summer" }),
];
const cards = copy ? JSON.parse(readFileSync(copy, "utf8")).map(({ fresh: _f, shared: _s, agents: _a, ...c }) => ({ ...c, id: c.id.replaceAll("-", ""), project: (c.project ?? "").split("/").pop() })) : invented;
const put = (name, doc) => {
  const file = at(`home/.local/state/booster-${instance}/cards`, name);
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, JSON.stringify({ schema: 1, ...doc }));
};
if (!copy) put("topic-page.json", { id: "page", project: "harbor", name: "The page", about: "what guests see", made: ago(60) });
for (const { added, addedDay, ...c } of cards) put(`${c.id}.json`, { machine: "desk", made: added, madeDay: addedDay, ...c });

const { send, evaluate, shot, until, click, isTrue, run } = await openPage({ at, env });
const booster = (...args) => execFileSync(join(root, "bin/booster"), args, { env, encoding: "utf8" });
const list = async () => JSON.parse(booster("card", "list", "-json"));
const cardOf = async (id) => (await list()).find((c) => c.id === id);
const row = (id) => `document.querySelector('.board-place [data-group="${id}"]')`;
const tile = (id) => `document.querySelector('.board-place [data-card="${id}"]')`;
const button = (text, within = "document") => `[...${within}.querySelectorAll("button")].find((b) => b.offsetParent && b.innerText.trim() === ${JSON.stringify(text)})`;
const place = (element) => evaluate(`(() => { const e = ${element}; e.scrollIntoView({ block: "nearest" }); const r = e.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`);
const point = async (element) => send("Input.dispatchMouseEvent", { type: "mouseMoved", ...(await place(element)) });
const press = async (element) => {
  await until(element, `!!${element}`);
  await new Promise((done) => setTimeout(done, 250));
  await point(element);
  const p = await place(element);
  for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, ...p, button: "left", clickCount: 1 });
};
const pressOn = async (id, text) => {
  await until(id, `!!${tile(id)}`);
  for (let i = 0; i < 40 && !(await evaluate(`!!${button(text, tile(id))}`)); i++) {
    await point(tile(id));
    await new Promise((done) => setTimeout(done, 100));
  }
  await press(button(text, tile(id)));
};
const alt = 1, shift = 8;
const key = async (name, { code = name, modifiers = 0 } = {}) => {
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: name, code, modifiers, windowsVirtualKeyCode: { Enter: 13, ArrowDown: 40, ArrowRight: 39, " ": 32 }[name] ?? name.toUpperCase().charCodeAt(0) });
};
const eventually = async (what, holds) => {
  for (let i = 0; i < 80; i++) {
    if (await holds()) return isTrue(what, true);
    await new Promise((done) => setTimeout(done, 100));
  }
  isTrue(what, false);
};
const keysOn = (id) => evaluate(`${tile(id)}.focus()`);
const undo = () => press(button("Undo"));
const headCount = () => evaluate(`Number(document.querySelector(".board-col.inbox .n").innerText)`);

await run(async () => {
  for (const project of new Set(cards.map((c) => c.project).filter(Boolean))) {
    const dir = at("home/code", project.replaceAll("/", "-"));
    execFileSync("git", ["init", "-q", dir], { env });
    booster("project", "add", "-name", project, dir);
  }
  await click("Board");
  await until("the row From agents", `!!${row("agents")}`);
  const all = (await list()).filter((c) => c.column === "inbox");
  const agents = all.filter((c) => c.agents && !c.mark);
  isTrue(`Inbox counts the Operator's ${all.length - agents.length} cards alone, not the ${agents.length} of agents`, (await headCount()) === all.length - agents.length);
  isTrue("the row stands directly under New", await evaluate(`(() => { const rows = [...document.querySelectorAll(".board-col.inbox [data-group]")].map((e) => e.dataset.group); return rows.indexOf("agents") === (rows[0] === "new" ? 1 : 0); })()`));
  await shot("1-closed");
  await press(row("agents"));
  const shown = agents.filter((c) => !c.later);
  await until("the open row", `!!${tile(shown[0].id)}`);
  await shot("2-open");
  isTrue("what agents put off stands at the foot of the open row", (await evaluate(`!!${row("agents:later")}`)) === agents.some((c) => c.later));
  await point(tile(shown[0].id));
  await until("the three ways under the pointer", `["Start", "Take", "Close"].every((t) => ${button("Start", tile(shown[0].id))} && [...${tile(shown[0].id)}.querySelectorAll("button")].some((b) => b.offsetParent && b.innerText.trim() === t))`);
  await shot("3-pointer");

  const [first, second] = shown.map((c) => c.id);
  await pressOn(first, "Take");
  await eventually("a click on Take makes the card the Operator's, in Inbox", async () => { const c = await cardOf(first); return !c.agents && c.column === "inbox"; });
  await undo();
  await eventually("Undo gives it back", async () => (await cardOf(first)).agents);
  await until("the row is open again", `!!${tile(first)}`);
  await pressOn(first, "Close");
  await eventually("a click on Close closes it as not to be done", async () => (await cardOf(first)).closed?.how === "dropped");
  await undo();
  await eventually("Undo brings it back to the agents' cards", async () => { const c = await cardOf(first); return c.column === "inbox" && c.agents; });

  await until("the second card", `!!${tile(second)}`);
  await keysOn(second);
  await key("m", { code: "KeyM" });
  await eventually("the key M takes a card", async () => !(await cardOf(second)).agents);
  await undo();
  await eventually("Undo gives it back too", async () => (await cardOf(second)).agents);
  await until("the second card again", `!!${tile(second)}`);
  await keysOn(second);
  await key("ArrowRight", { modifiers: alt | shift });
  await eventually("Alt+Shift+Right starts it: it is in Ready", async () => (await cardOf(second)).column === "ready");
  await undo();
  await eventually("Undo of a start brings it back to the agents' cards", async () => { const c = await cardOf(second); return c.column === "inbox" && c.agents; });

  const project = shown[0].project;
  const ofProject = shown.filter((c) => c.project === project);
  await press(button(`Pick all ${ofProject.length}`));
  await until("the bar of the picked cards", `!!document.querySelector(".board-bar, .pick-bar, [class*=pick]")`);
  await shot("4-picked");
  await press(`[...document.querySelectorAll("button.btn")].find((b) => b.offsetParent && b.innerText.trim() === "Take")`);
  await eventually(`all ${ofProject.length} of a Project are taken in one go`, async () => (await list()).filter((c) => ofProject.some((o) => o.id === c.id)).every((c) => !c.agents));
  await undo();
  await eventually("one Undo gives them all back", async () => (await list()).filter((c) => ofProject.some((o) => o.id === c.id)).every((c) => c.agents));
  isTrue("the card that came back is not behind the head of its row", await evaluate(`(() => { const top = ${tile(first)}.getBoundingClientRect().top; return top >= ${row("agents")}.getBoundingClientRect().bottom - 1; })()`));
  isTrue("the number of Inbox is as it was", (await headCount()) === all.length - agents.length);
});
