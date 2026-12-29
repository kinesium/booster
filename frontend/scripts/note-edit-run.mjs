import { execFileSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/note-edit-run.mjs <empty folder with a short path>");
const { at, env } = scratchHome(scratch, "note-edit");
const { base, send, evaluate, shot, until, click, key, isTrue, run } = await openPage({ at, env });

const title = "Title, if you have one";
const words = "Your words";
const field = (label) => `[...document.querySelectorAll(".board-edit label")].find((l) => l.innerText.trim() === ${JSON.stringify(label)})?.querySelector("textarea")`;
const hasKeys = (label) => evaluate(`!!document.activeElement && document.activeElement === ${field(label)}`);
const valueOf = (label) => evaluate(`${field(label)}.value`);
const press = async (element, button = "left") => {
  const at = await evaluate(`(() => { const r = ${element}.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`);
  for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, ...at, button, clickCount: 1 });
};
const type = async (text) => {
  for (const letter of text) {
    await send("Input.dispatchKeyEvent", { type: "keyDown", key: letter, text: letter });
    await send("Input.dispatchKeyEvent", { type: "keyUp", key: letter });
  }
};
const cards = `[...document.querySelectorAll(".board-place [data-card]")]`;
const addNote = async (text) => {
  const res = await fetch(`${base}/api/cards`, { method: "POST", body: JSON.stringify({ project: "harbour", title: "", text, context: "", of: "harbour" }) });
  if (!res.ok) throw new Error(`no note: ${res.status} ${await res.text()}`);
  return res.json();
};
const booster = (...args) => execFileSync(join(root, "bin/booster"), args, { env, encoding: "utf8" });
const shape = (id, name) => booster("card", "shape", "-title", `${name} title`, "-goal", `${name} goal`, "-done-when", `${name} done`, id);
const cardIs = (id, want) => {
  const { title, goal, doneWhen, notes } = JSON.parse(booster("card", "list", "-json")).find((c) => c.id === id);
  return JSON.stringify([title, goal, doneWhen, notes[0].text]) === JSON.stringify(want);
};
const labels = () => evaluate(`[...document.querySelectorAll(".board-edit label")].map((l) => l.innerText.trim()).join(", ")`);
const headIs = (text) => `document.querySelector(".board-sheet h3")?.innerText === ${JSON.stringify(text)}`;
const openEdit = async (text) => {
  await press(`${cards}.find((e) => e.innerText.includes(${JSON.stringify(text)}))`);
  await click("Edit", { within: ".board-sheet" });
};
const saved = () => until("the saved card", `!document.querySelector(".board-edit")`);
const form = () => until("the form", `!!${field(words)}`);

await run(async () => {
  mkdirSync(at("home/code/harbour"));
  execFileSync("git", ["init", "-q", at("home/code/harbour")], { env });
  booster("project", "add", "-name", "harbour", at("home/code/harbour"));
  await addNote("The bell rings twice");
  await click("Board");
  await until("the group of the new notes", `!!document.querySelector(".board-place [data-group]")`);
  await press(`document.querySelector(".board-place [data-group]")`);
  await until("the card", `${cards}.length === 1`);

  await press(`${cards}[0]`);
  await click("Edit", { within: ".board-sheet" });
  await form();
  isTrue("the title has the keys when the form opens", await hasKeys(title));
  await press(field(words));
  await type(" at noon");
  isTrue("every letter goes to the words", (await hasKeys(words)) && (await valueOf(words)) === "The bell rings twice at noon" && (await valueOf(title)) === "");
  await addNote("The lamp is dark");
  await until("the second card", `${cards}.length === 2`);
  isTrue("the words keep the keys while another card comes", await hasKeys(words));
  await shot("1-words");

  await press(`document.querySelector(".board-sheet button.board-project")`);
  await until("the list of the Projects", `!!document.querySelector(".project-list input")`);
  await key("Escape");
  await until("the words have the keys again after the list", `document.activeElement === ${field(words)}`);

  await press(field(title));
  await type("Bel");
  await evaluate(`${field(title)}.setSelectionRange(0, 0)`);
  await type("My ");
  isTrue("the caret stays where the Operator writes", (await valueOf(title)) === "My Bel");
  await click("Save", { within: ".board-sheet" });
  await until("the saved title", `${cards}.some((e) => e.innerText.includes("My Bel"))`);
  await key("Escape");
  await until("no open card", `!document.querySelector(".board-sheet[role=dialog]")`);

  await press(`${cards}.find((e) => e.innerText.includes("lamp"))`, "right");
  await until("the menu", `!!document.querySelector("[role=menuitem]")`);
  await press(`[...document.querySelectorAll("[role=menuitem]")].find((e) => e.innerText.startsWith("Edit"))`);
  await form();
  await until("the title has the keys after Edit in the menu", `document.activeElement === ${field(title)}`);
  await type("Lamp");
  isTrue("every letter goes to the title", (await valueOf(title)) === "Lamp");
  await click("Cancel", { within: ".board-sheet" });
  await key("Escape");

  const rope = await addNote("The rope is wet");
  await until("the rope", `${cards}.some((e) => e.innerText.includes("rope"))`);
  await openEdit("rope");
  await form();
  await press(field(words));
  await type(" again");
  shape(rope.id, "Rope");
  await until("the agent's title over the form", headIs("Rope title"));
  isTrue("the form keeps its fields while an agent shapes the card", (await labels()) === `${title}, ${words}`);
  isTrue("what was typed stays in its field, with the keys", (await valueOf(words)) === "The rope is wet again" && (await hasKeys(words)));
  await type(" today");
  await shot("2-shaped");
  await click("Save", { within: ".board-sheet" });
  await saved();
  await until("the saved words", `document.querySelector(".board-sheet").innerText.includes("The rope is wet again today")`);
  isTrue("Save keeps the words and what the agent wrote", cardIs(rope.id, ["Rope title", "Rope goal", "Rope done", "The rope is wet again today"]));
  await key("Escape");

  const sail = await addNote("The sail is torn");
  await until("the sail", `${cards}.some((e) => e.innerText.includes("sail"))`);
  await openEdit("sail");
  await form();
  await type("My sail");
  await key("Escape");
  await until("the form closed", `!document.querySelector(".board-edit")`);
  await key("Escape");
  shape(sail.id, "Sail");
  await until("the agent's title on the card", `${cards}.some((e) => e.innerText.includes("Sail title"))`);
  await openEdit("Sail title");
  await form();
  isTrue("a title that was typed before the shape is there at the next Edit", (await valueOf(title)) === "My sail");
  await click("Save", { within: ".board-sheet" });
  await saved();
  await until("the Operator's title", headIs("My sail"));
  isTrue("the Operator's title stands, with the agent's goal and Done when", cardIs(sail.id, ["My sail", "Sail goal", "Sail done", "The sail is torn"]));
  await click("Edit", { within: ".board-sheet" });
  await until("the form of a shaped card", `!!${field("Goal")}`);
  isTrue("the next Edit has the goal and the Done when", (await labels()) === "Title, Goal, Done when" && (await valueOf("Goal")) === "Sail goal");
});
