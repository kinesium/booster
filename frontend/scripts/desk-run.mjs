import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, mkdirSync, realpathSync, rmSync, writeFileSync } from "node:fs";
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
writeFileSync(at("bin/kalfa"), `#!/bin/sh
case "$1" in planner | agents) echo "kalfa: unknown command '$1'" >&2; exit 2 ;; esac
case "$1" in
task) echo '{"schema":1,"tasks":[]}' ;;
plan) echo '{"schema":1,"plans":[],"problems":[]}' ;;
defer) echo '{"schema":1,"items":[],"problems":[]}' ;;
agent) echo '{"schema":1,"agents":[{"name":"harbour","store":"local/harbour","repositories":["local/harbour"],"systems":[]}],"problems":[]}' ;;
request) echo '{"schema":1,"requests":[],"problems":[]}' ;;
esac
`);
chmodSync(at("bin/kalfa"), 0o755);
for (const name of ["harbour", "ferry-web"]) {
  mkdirSync(at("home/code", name));
  execFileSync("git", ["init", "-q"], { cwd: at("home/code", name), env });
  execFileSync("git", ["commit", "-q", "--allow-empty", "-m", "start"], { cwd: at("home/code", name), env });
}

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

const post = (path, body) => fetch(`${base}${path}`, { method: "POST", body: JSON.stringify(body) });
const backTab = async () => {
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: "Tab", code: "Tab", modifiers: 8, windowsVirtualKeyCode: 9 });
};
const list = `document.activeElement?.matches(".desk-folders")`;
const picks = `[...document.querySelectorAll(".desk-folders .pick b")].map((b) => b.innerText).join(" | ")`;
const chip = `document.querySelector(".talk-bar .choice.folder")?.innerText.trim()`;
const pathField = `document.activeElement?.matches(".desk-folders input")`;
async function chooseByPath(rest) {
  await backTab();
  await until("Shift+Tab opens the folders", `${list} && ${picks} !== ""`);
  await key("ArrowUp");
  if ((await evaluate(`document.querySelector('.desk-folders .pick[aria-current="true"]').innerText`)) !== "Another folder…") await click("Another folder…");
  else await key("Enter");
  await until("the field of the path has the keys", pathField);
  await type(rest);
}
const newOnes = `[...document.querySelectorAll(".row-tab[data-new]")].map((t) => t.querySelector(".name").innerText + (t.getAttribute("aria-current") === "true" ? "*" : "")).join(" | ")`;
async function openOneMore() {
  const at = await evaluate(`(() => { const r = document.querySelector(".tab-row > .new-tab").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`);
  await mouse("mouseMoved", at, { button: "none" });
  await mouse("mousePressed", at);
  await mouse("mouseReleased", at);
}
async function nextTab() {
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: "Tab", code: "Tab", modifiers: 2, windowsVirtualKeyCode: 9 });
}
async function setPlace(text) {
  const there = `!!document.querySelector('[data-setting="desk.talks"] input')`;
  if (!(await evaluate(there))) await click("Settings");
  await until("the setting of the place", there);
  await evaluate(`(() => { const f = document.querySelector('[data-setting="desk.talks"] input'); f.scrollIntoView({ block: "center" }); f.focus(); f.select(); })()`);
  await type(text);
  await key("Enter");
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

  mkdirSync(at("home/notes"));
  await fetch(`${base}/api/sessions`, { method: "POST", body: JSON.stringify({ kind: "claude", dir: at("home/notes"), size: { cols: 100, rows: 30 } }) });
  await until("a session that something else started has a tab, with its folder", `document.querySelector(".row-tab .folder")?.innerText === "notes"`);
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

  for (const name of ["harbour", "ferry-web"]) await post("/api/projects", { dir: at("home/code", name) });
  await until("the bar has the keys again", field);
  await backTab();
  await until("Shift+Tab opens the folders, its own first and those used before", `${list} && ${picks} === "Its own | notes | Another folder…"`);
  await shot("folders");
  await key("Escape");
  await until("Esc leaves the choice", `${field} && ${chip} === "A folder of its own"`);
  await chooseByPath("gone");
  await key("Enter");
  await until("a folder that is not there says so", says("there is no", ".desk-folders .fault"));
  await key("Escape");
  await until("Esc goes back to the folders", list);
  await key("Escape");
  await until("and to the words", field);
  await chooseByPath("code/fer");
  await until("the path is completed", says("ferry-web", ".desk-folders .results"));
  await key("ArrowDown");
  await shot("path");
  await key("Enter");
  await until("the bar names the chosen folder", `${field} && ${chip} === "ferry-web"`);
  isTrue("and says where it works", await evaluate(says("It works in ~/code/ferry-web.", ".talk-bar")));
  await shot("chosen");
  await key("Enter");
  await until("the tab begins with its folder beside its name", `document.querySelector('.row-tab[aria-current="true"] .folder')?.innerText === "ferry-web" && ${inTerminal}`);
  const [work] = (await sessions()).filter((s) => s.desk);
  isTrue("in the folder, on the Desk, with no role", work.dir === realpathSync(at("home/code/ferry-web")) && !work.kalfaRole);
  await until("the bar says the folder", says("~/code/ferry-web", ".session-bar"));
  await shot("work");

  await chord("K");
  await until("the Agents", `${way} === "Agents" && ${sides} > 0`);
  isTrue("the tree has the Project and not the tab", (await evaluate(says("ferry-web", ".glass-side.left"))) && !(await evaluate(says("stand-in", ".glass-side.left"))) && !(await evaluate(`!!document.querySelector('.glass-side.left [data-session="${work.id}"]')`)));
  await stopCore();
  await startCore();
  await chord("K");
  await until("after a restart the tab is on the Desk still", `document.querySelector(".row-tab .folder")?.innerText === "ferry-web"`, 20_000);

  await until("a new tab begins with a folder of its own", `${field} && ${chip} === "A folder of its own"`);
  await type("Widen the pier");
  await chooseByPath("code/harbour");
  await key("Enter");
  await until("a folder that an Agent owns leads to it", says("The Agent harbour owns this repository", ".talk-bar"));
  await shot("owned");
  await key("Enter");
  await until("Enter opens its main session", `${way} === "Agents" && ${says("harbour stand-in", ".glass-side.left")} && ${inTerminal}`);
  isTrue("and no tab came", (await sessions()).filter((s) => s.kind !== "shell").every((s) => s.id === work.id || s.kalfaAgent === "harbour"));
  await chord("K");
  await until("the words stayed", `document.querySelector(".talk-bar textarea")?.value === "Widen the pier"`);
  await backTab();
  await until("the last folder stands after its own", `${picks} === "Its own | ferry-web | notes | Another folder…"`);
  await click("Its own", { within: ".desk-folders" });
  await until("a click chooses", `${field} && ${chip} === "A folder of its own"`);

  await openOneMore();
  await until("the + beside a tab that has not begun opens one more", `${field} && ${newOnes} === "Widen the pier | New tab*"`);
  await openOneMore();
  await until("and one more beside an empty one", `${field} && ${newOnes} === "Widen the pier | New tab | New tab*"`);
  await type("Paint the boats");
  await chooseByPath("code/ferry-web");
  await key("Enter");
  await until("each has its own folder", `${field} && ${chip} === "ferry-web"`);
  await shot("new-tabs");
  await click("Widen the pier", { within: ".tab-row" });
  await until("and its own words", `${field} && document.querySelector(".talk-bar textarea").value === "Widen the pier" && ${chip} === "A folder of its own"`);
  await nextTab();
  await until("the key of the next tab goes to it", `${field} && ${newOnes} === "Widen the pier | New tab* | Paint the boats"`);
  await chord("W");
  await until("the key of a close takes it away and shows the one in its place", `${field} && ${newOnes} === "Widen the pier | Paint the boats*"`);
  await click("Close Paint the boats", { within: ".tab-row" });
  await until("and so does its cross", `${field} && ${newOnes} === "Widen the pier*"`);

  await setPlace("~/code/ferry-web/talks");
  await until("a place in a repository is refused", says("git repository"));
  await shot("refused");
  await setPlace("~/Talks");
  await until("the setting is taken", `document.querySelector('[data-setting="desk.talks"] input')?.value === "~/Talks"`);
  await chord("K");
  await until("the bar says the new place", says("It gets a folder in ~/Talks.", ".talk-bar"));
  await until("the bar", field);
  await key("Enter");
  await until("a new talk begins", `document.querySelectorAll(".row-tab[data-session]").length === 2 && ${inTerminal}`);
  isTrue("its folder is in the new place", (await sessions()).some((s) => s.dir.startsWith(realpathSync(at("home/Talks")) + "/")));

  await key("Shift");
  await key("Shift");
  await until("Search Everywhere", `!!document.querySelector(".search-face input")`);
  await type("New session in a folder");
  await wait(500);
  isTrue("Search Everywhere has no New session in a folder", !(await evaluate(`[...document.querySelectorAll(".search-face .results .row")].some((r) => r.innerText.includes("New session in a folder"))`)));
  await key("Escape");

  await evaluate(`document.querySelector('.row-tab[data-session="${work.id}"] .open').click()`);
  await until("the tab in the chosen folder", `document.querySelector('.row-tab[aria-current="true"] .folder')?.innerText === "ferry-web" && ${inTerminal}`);
  await chord("W");
  await until("its close leaves the talk", `document.querySelectorAll(".row-tab[data-session]").length === 1`);
  await evaluate(`document.querySelector('.row-tab[aria-current="true"] .x').click()`);
  await until("the prompt bar", `document.querySelector(".talk-bar") !== null`);
  await setPlace("~/Conversations");
  await chord("K");
  await wait(300);
  if ((await evaluate(way)) === "Desk") await chord("K");
  await until("the Board", `document.querySelector(".glass-side.left") !== null`);
  isTrue("no word of Conversations is left but the folder's", !(await evaluate(`/Conversations/.test(document.body.innerText)`)));
});
