import { chmodSync, copyFileSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/desk-run.mjs <empty folder with a short path>");
const { at, env } = scratchHome(scratch, "desk");
writeFileSync(at("home/harness-version"), "1.0.0");
writeFileSync(at("home/asks-trust"), "");
const claude = at("bin/claude");
copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), `${claude}.mjs`);
writeFileSync(claude, `#!/bin/bash\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "${claude}"); await import("${claude}.mjs")' -- "$@"\n`);
chmodSync(claude, 0o755);

const { base, send, evaluate, shot, until, click, key, says, isTrue, run, startCore, stopCore } = await openPage({ at, env, args: ["-conversations", at("home/Conversations")] });
const sessions = async () => (await fetch(`${base}/api/sessions`)).json();
const type = (text) => send("Input.insertText", { text });
const chord = async (letter) => {
  const modifiers = (process.platform === "darwin" ? 4 : 2) | 8;
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: letter, code: `Key${letter}`, modifiers, windowsVirtualKeyCode: letter.charCodeAt(0) });
};
const field = `document.activeElement?.matches(".talk-bar textarea")`;
const inTerminal = `!document.querySelector(".talk-bar") && !!document.activeElement?.closest(".xterm")`;
const names = `[...document.querySelectorAll(".row-tab[data-session] .name")].map((n) => n.innerText).join(" | ")`;
const current = `document.querySelector('.row-tab[data-session][aria-current="true"] .name')?.innerText`;
const way = `document.querySelector('.ways [aria-pressed="true"]').innerText.trim()`;
const sides = `document.querySelectorAll(".glass-side").length`;
const middleOf = (name) => evaluate(`(() => { const r = [...document.querySelectorAll(".row-tab[data-session]")].find((t) => t.innerText.includes(${JSON.stringify(name)})).getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2, width: r.width }; })()`);
const mouse = (type, at, more = {}) => send("Input.dispatchMouseEvent", { type, x: at.x, y: at.y, button: "left", clickCount: 1, ...more });
async function still(ms) {
  await evaluate(`document.getAnimations().filter((a) => a.effect.target?.closest(".stage")).forEach((a) => { a.pause(); a.currentTime = ${ms}; })`);
  await shot(`way-${ms}`);
}

await run(async () => {
  await until("the setup of a new home", says("Set up booster"));
  await chord("B");
  await until("the Board", `document.querySelector(".board-place") !== null && ${way} === "Agents"`);
  isTrue("the tree has no row of Conversations", !(await evaluate(says("Conversations", ".glass-side.left"))));
  await chord("K");
  await until("the key opens the Desk at the prompt bar, which has the keys", field);
  isTrue("the switch says Desk, and both sides are away", (await evaluate(way)) === "Desk" && (await evaluate(sides)) === 0);
  await shot("new");
  await chord("K");
  await until("the key leads back to the Board", `document.querySelector(".board-place") !== null && ${sides} > 0`);
  await click("Desk", { within: ".ways" });
  await until("the switch opens it too", field);
  isTrue("the bar says where the folder goes", await evaluate(says("It gets a folder in ~/Conversations.", ".talk-bar")));

  await key("Enter");
  await wait(300);
  isTrue("with no words nothing begins", (await sessions()).every((s) => s.kind === "shell"));

  await type("Why does the fan run at night?");
  await key("Enter");
  await until("the words stay in the bar while the program starts", `document.querySelector(".talk-bar .words")?.innerText === "Why does the fan run at night?"`);
  await until("the question of the program shows the terminal at once", inTerminal);
  isTrue("the tab has the first words as its name", (await evaluate(names)) === "Why does the fan run at night?");
  await shot("trust");
  await key("Enter");
  await until("the yes begins the first turn", `document.querySelector(".row-tab.idle, .row-tab.waiting") !== null`);
  for (let left = 50; left > 0 && (await sessions()).some((s) => s.first); left--) await wait(100);
  isTrue("the core has no first prompt left", (await sessions()).every((s) => !s.first));

  rmSync(at("home/asks-trust"));
  await chord("T");
  await until("the key of a new session begins a new tab", `${field} && document.activeElement.value === ""`);
  await type("How do I keep the bread from going dry?");
  await key("Enter");
  await until("the bar goes into the terminal", `document.querySelector(".talk-bar.goes") !== null`);
  for (const ms of [120, 260, 470]) await still(ms);
  await evaluate(`document.getAnimations().filter((a) => a.effect.target?.closest(".stage")).forEach((a) => a.play())`);
  await until("the terminal has the keys", inTerminal);
  isTrue("the movement leaves the terminal in sight", (await evaluate(`getComputedStyle(document.querySelector(".stage .term")).opacity`)) === "1");
  isTrue("a new tab stands at the end", (await evaluate(`[...document.querySelectorAll(".row-tab")].findIndex((t) => t.getAttribute("aria-current") === "true")`)) === 1);
  await evaluate(`document.querySelector(".row-tab .open").dispatchEvent(new MouseEvent("dblclick", { bubbles: true }))`);
  await until("a double click on a tab names it", `document.activeElement?.matches(".row-tab .name-field")`);
  await type("The fan");
  await key("Enter");
  await until("the name of the tab", `${names}.startsWith("The fan | ")`);

  mkdirSync(at("home/ferry-web"));
  await fetch(`${base}/api/sessions`, { method: "POST", body: JSON.stringify({ kind: "claude", dir: at("home/ferry-web"), size: { cols: 100, rows: 30 } }) });
  await until("a session that something else started has a tab, with its folder", `document.querySelector(".row-tab .folder")?.innerText === "ferry-web"`);
  const shownTab = `[...document.querySelectorAll(".row-tab")].findIndex((t) => t.getAttribute("aria-current") === "true")`;
  isTrue("and the one on the screen stays", (await evaluate(shownTab)) === 1);

  await chord("R");
  await until("the rename is a field in the tab", `document.activeElement?.matches(".row-tab .name-field")`);
  await type("Bread");
  await key("Enter");
  await until("the new name", `${current} === "Bread"`);
  await shot("tabs");

  const [from, to] = [await middleOf("Bread"), await middleOf("The fan")];
  await mouse("mouseMoved", from, { button: "none" });
  await mouse("mousePressed", from);
  for (const part of [0.3, 0.6, 1]) await mouse("mouseMoved", { x: from.x + (to.x - to.width / 4 - from.x) * part, y: from.y }, { buttons: 1 });
  await until("the drag shows where the tab lands", `document.querySelector(".row-tab.drop-before")?.innerText.includes("fan")`);
  await shot("drag");
  await mouse("mouseReleased", { x: to.x - to.width / 4, y: from.y });
  await until("the drag moves the tab", `${names}.startsWith("Bread | The fan")`);
  isTrue("and shows no other one", (await evaluate(current)) === "Bread");

  await click("The fan", { within: ".tab-row", button: "right" });
  await click("Move right");
  await until("the menu moves one too", `/^Bread .* The fan$/.test(${names})`);
  const order = await evaluate(names);

  await chord("T");
  await until("the bar", field);
  await type("Words that wait");
  await click("Agents", { within: ".ways" });
  await until("the Agents", `document.querySelector(".board-place") !== null`);
  await click("Desk", { within: ".ways" });
  await until("the words that were not sent are there again", `document.querySelector(".talk-bar textarea")?.value === "Words that wait"`);

  await stopCore();
  await startCore();
  await until("the tabs come back in their order after a restart of the core", `${names} === ${JSON.stringify(order)}`, 20_000);

  await click("Bread", { within: ".tab-row" });
  await until("a click on a tab shows it", `${current} === "Bread" && ${inTerminal}`);
  await click("Shells");
  await until("Shells folds", `document.querySelector(".shells-tool") === null`);
  await click("Shells");
  await until("Shells opens below, in the folder of the tab", `document.querySelector(".slot-box.bottom .shells-tool") !== null && ${says("how-do-i-keep", ".shells-tool")}`);
  await shot("shells");

  await click("Bread", { within: ".tab-row" });
  await until("the terminal has the keys", inTerminal);
  await chord("W");
  await until("a close shows the tab that takes its place", `document.querySelectorAll(".row-tab[data-session]").length === 2 && !!${current}`);
  for (const left of [1, 0]) {
    await evaluate(`document.querySelector('.row-tab[aria-current="true"] .x').click()`);
    await until(`the cross of a tab closes it, and ${left} stay`, `document.querySelectorAll(".row-tab[data-session]").length === ${left}`);
  }
  await until("after the last one the prompt bar shows", `document.querySelector(".talk-bar") !== null`);
  await chord("K");
  await until("the Board", `document.querySelector(".board-place") !== null`);
  isTrue("no word of Conversations is left but the folder's", !(await evaluate(`/Conversations/.test(document.body.innerText)`)));
});
