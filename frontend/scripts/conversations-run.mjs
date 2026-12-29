import { chmodSync, copyFileSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/conversations-run.mjs <empty folder with a short path>");
const { at, env } = scratchHome(scratch, "talks");
writeFileSync(at("home/harness-version"), "1.0.0");
writeFileSync(at("home/asks-trust"), "");
const claude = at("bin/claude");
copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), `${claude}.mjs`);
writeFileSync(claude, `#!/bin/bash\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "${claude}"); await import("${claude}.mjs")' -- "$@"\n`);
chmodSync(claude, 0o755);

const { base, send, evaluate, shot, until, click, key, says, isTrue, run } = await openPage({ at, env, args: ["-conversations", at("home/Conversations")] });
const sessions = async () => (await fetch(`${base}/api/sessions`)).json();
const type = (text) => send("Input.insertText", { text });
const chord = async (letter) => {
  const modifiers = (process.platform === "darwin" ? 4 : 2) | 8;
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: letter, code: `Key${letter}`, modifiers, windowsVirtualKeyCode: letter.charCodeAt(0) });
};
const field = `document.activeElement?.matches(".talk-bar textarea")`;
const inTerminal = `!document.querySelector(".talk-bar") && !!document.activeElement?.closest(".xterm")`;
const lines = () => evaluate(`[...document.querySelectorAll(".talk-row .name")].map((n) => n.innerText)`);
const current = `document.querySelector('.talk-row[aria-current="true"] .name')?.innerText`;
/** Holds the movement at a moment for a picture, and lets it go on. */
async function still(ms) {
  await evaluate(`document.getAnimations().filter((a) => a.effect.target?.closest(".stage")).forEach((a) => { a.pause(); a.currentTime = ${ms}; })`);
  await shot(`way-${ms}`);
}

await run(async () => {
  await until("the setup of a new home", says("Set up booster"));
  await chord("K");
  await until("the key opens the prompt bar, which has the keys", field);
  await shot("bar");
  isTrue("the bar says where the folder goes", await evaluate(says("It gets a folder in ~/Conversations.", ".talk-bar")));

  await key("Enter");
  await wait(300);
  isTrue("with no words nothing begins", (await sessions()).every((s) => s.kind === "shell"));

  await type("Why does the fan run at night?");
  await key("Enter");
  await until("the words stay in the bar while the program starts", `document.querySelector(".talk-bar .words")?.innerText === "Why does the fan run at night?"`);
  await until("the question of the program shows the terminal at once", inTerminal);
  isTrue("the line has the first words as its name", (await lines()).join() === "Why does the fan run at night?");
  await shot("trust");
  await key("Enter");
  await until("the yes begins the first turn", `document.querySelector(".talk-row.idle, .talk-row.waiting") !== null`);
  const [fan] = (await sessions()).filter((s) => s.kalfaRole === "conversation");
  isTrue("the core has no first prompt left", !fan.first);

  rmSync(at("home/asks-trust"));
  await chord("K");
  await until("the bar is empty again", `${field} && document.activeElement.value === ""`);
  await type("How do I keep the bread from going dry?");
  await key("Enter");
  await until("the bar goes into the terminal", `document.querySelector(".talk-bar.goes") !== null`);
  for (const ms of [120, 260, 470]) await still(ms);
  await evaluate(`document.getAnimations().filter((a) => a.effect.target?.closest(".stage")).forEach((a) => a.play())`);
  await until("the terminal has the keys", inTerminal);
  isTrue("the movement leaves the terminal in sight", (await evaluate(`getComputedStyle(document.querySelector(".stage .term")).opacity`)) === "1");
  isTrue("the one that began last is on top", (await lines()).length === 2 && (await evaluate(`document.querySelectorAll(".talk-row")[0].getAttribute("aria-current")`)) === "true");
  await shot("two");

  await chord("K");
  await until("the bar", field);
  await type("Words that wait");
  await click("Board", { within: ".rail" });
  await until("the Board", `document.querySelector(".board-place") !== null`);
  await click("Conversations", { within: ".rail" });
  await until("the words that were not sent are there again", `document.querySelector(".talk-bar textarea")?.value === "Words that wait"`);

  const [top] = await evaluate(`[...document.querySelectorAll(".talk-row")].map((r) => r.dataset.session)`);
  await evaluate(`document.querySelector('.talk-row[data-session="${top}"]').click()`);
  await until("a click on a line shows it", `${current} !== undefined && ${inTerminal}`);
  await chord("R");
  await until("the rename is a field in the line", `document.activeElement?.matches(".talk-row .name-field")`);
  await type("Bread");
  await key("Enter");
  await until("the new name", `${current} === "Bread"`);

  await chord("W");
  await until("a close shows the one that takes its place", `document.querySelectorAll(".talk-row").length === 1 && ${current} !== "Bread"`);
  await until("the closed one counts at the foot", `document.querySelector(".closed-row .end")?.innerText === "1"`);
  await click("Closed", { within: ".talk-list" });
  await until("the closed one is found", says("Bread", ".main-area"));
  await shot("closed");
  await chord("K");
  await until("the bar", field);
  await evaluate(`document.querySelector(".talk-row").click()`);
  await until("the last one", inTerminal);
  await chord("W");
  await until("after the last one the bar shows", `${field} && document.querySelectorAll(".talk-row").length === 0`);
  isTrue("no word of Folders is left", !(await evaluate(`/\\bFolders\\b/.test(document.body.innerText)`)));
});
