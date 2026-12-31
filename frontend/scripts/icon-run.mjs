import { execFileSync, spawnSync } from "node:child_process";
import { chmodSync, copyFileSync, mkdirSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome } from "./scratch.mjs";

const [folder, real] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/icon-run.mjs <empty folder with a short path> [the real claude, whose runs then draw]");
const { at, env } = scratchHome(resolve(folder), "icons");
const patience = real ? 200_000 : 15_000;

const agents = {
  harbor: "Harbor keeps the berths of a small harbour: which ship lies where, when the next one arrives, and which crane is free.",
  ledger: "Bookkeeping for a small shop. Each sale and each bill becomes a line, and at the end of the month Ledger closes the books.",
  kiln: "Firing plans for a pottery. Kiln reads the thermometer of the oven and calls the potter when a firing goes wrong.",
  sprout: "Nothing is here yet.",
};
const isNew = (name) => name === "sprout";
const svg = (title, inside) => `<svg viewBox="0 0 16 16"><title>${title}</title>${inside}</svg>`;
const lighthouse = svg("a lighthouse", `<path fill="ink" d="M6 6 L10 6 L12 16 L4 16 Z"/><path fill="ink" d="M4.8 5.4 L8 1.5 L11.2 5.4 Z"/><path fill="deep" d="M5.5 8 L10.5 8 L11 10 L5 10 Z"/>`);
const jar = svg("a jar", `<path fill="ink" d="M5 1.6 L11 1.6 L10.5 4 C14.5 7 14.5 12 12 16 L4 16 C1.5 12 1.5 7 5.5 4 Z"/><path fill="deep" d="M3 7.2 L13 7.2 L13.4 9.2 L2.6 9.2 Z"/>`);
const book = svg("an open book", `<path fill="ink" d="M1.5 3 L7.4 4.4 L7.4 16 L1.5 16 Z"/><path fill="light" d="M14.5 3 L8.6 4.4 L8.6 16 L14.5 16 Z"/>`);

const harness = at("bin/harness.mjs");
copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), harness);
writeFileSync(at("home/harness-version"), "1.0.0");
writeFileSync(at("bin/draws.mjs"), `import { basename } from "node:path";
import { createInterface } from "node:readline";
const say = (o) => console.log(JSON.stringify(o));
for await (const line of createInterface({ input: process.stdin })) {
  const text = line.includes("icon.png") ? "good" : basename(process.cwd()) === "kiln" ? ${JSON.stringify(jar)} : ${JSON.stringify(lighthouse)};
  await new Promise((done) => setTimeout(done, 1500));
  say({ type: "stream_event", parent_tool_use_id: null, event: { type: "content_block_delta", delta: { type: "text_delta", text } } });
  say({ type: "result", subtype: "success" });
}
`);
const draws = real ? `HOME="${homedir()}" USER="${process.env.USER}" PATH="${process.env.PATH}" exec "${resolve(real)}" "$@"` : `exec "${at("bin/node")}" "${at("bin/draws.mjs")}"`;
writeFileSync(at("bin/claude"), `#!/bin/bash
if [ "$1" = -p ]; then ${draws}; fi
exec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "${at("bin/claude")}"); await import("${harness}")' -- "$@"
`);
chmodSync(at("bin/claude"), 0o755);
const registry = { schema: 1, agents: Object.keys(agents).map((name) => ({ name, store: `local/${name}`, repositories: [`local/${name}`], systems: [] })), problems: [] };
writeFileSync(at("bin/kalfa"), `#!/bin/sh
case "$1" in planner | agents) echo "kalfa: unknown command '$1'" >&2; exit 2 ;; esac
case "$1" in
task) echo '{"schema":1,"tasks":[]}' ;;
plan) echo '{"schema":1,"plans":[],"problems":[]}' ;;
defer) echo '{"schema":1,"items":[],"problems":[]}' ;;
agent) echo '${JSON.stringify(registry)}' ;;
request) echo '{"schema":1,"requests":[],"problems":[]}' ;;
esac
`);
chmodSync(at("bin/kalfa"), 0o755);

const repository = (name) => at("home/code", name);
for (const [name, readme] of Object.entries(agents)) {
  mkdirSync(repository(name));
  const git = (args, day = 1) => execFileSync("git", args, { cwd: repository(name), env: { ...env, GIT_AUTHOR_DATE: `2026-03-0${day}T12:00:00Z` } });
  git(["init", "-q"]);
  writeFileSync(join(repository(name), "README.md"), `# ${name}\n\n${readme}\n`);
  git(["add", "README.md"]);
  git(["commit", "-q", "-m", "start"]);
  for (let n = 0; !isNew(name) && n < 24; n++) git(["commit", "-q", "--allow-empty", "-m", "more"], 1 + (n % 6));
}

const { base, send, evaluate, shot, until, click, key, says, isTrue, run } = await openPage({ at, env });
const booster = (args, cwd) => spawnSync(join(root, "bin/booster"), args, { cwd, env, encoding: "utf8" });
const marks = (name) => `[...document.querySelectorAll('.pmark[title="${name}"]')]`;
const isDrawn = (name) => `${marks(name)}.length > 0 && ${marks(name)}.every((m) => m.querySelector(".drawn") && !m.innerText.trim())`;
const hasLetters = (name) => `${marks(name)}.length > 0 && ${marks(name)}.every((m) => !m.querySelector(".drawn") && m.innerText.trim().length === 2)`;
const iconOf = async (name) => (await fetch(`${base}/api/projects/${name}/icon`)).json();
const dialog = `[role=dialog]`;
const headerOf = (name) => evaluate(`(() => { const r = [...document.querySelectorAll(".atree .gh")].find((h) => h.innerText.includes("${name}")).getBoundingClientRect(); return { x: r.x + 90, y: r.y + r.height / 2 }; })()`);
async function press(letter) {
  const modifiers = (process.platform === "darwin" ? 4 : 2) | 8;
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: letter, code: `Key${letter.toUpperCase()}`, modifiers, windowsVirtualKeyCode: letter.toUpperCase().charCodeAt(0) });
}
async function openIcon(name) {
  const p = await headerOf(name);
  for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, ...p, button: "right", clickCount: 1 });
  await click("Icon…");
  await until("the dialog says how the icon stands", `document.querySelector("${dialog} [role=status][aria-busy=false]")?.innerText.length > 20`);
}
async function closeByKey() {
  await key("Escape");
  await until("Escape closes the dialog", `!document.querySelector("${dialog}")`);
}
async function set(name, value) {
  const { status } = await fetch(`${base}/api/settings/${name}`, { method: "PUT", body: JSON.stringify(value) });
  if (status >= 300) throw new Error(`the setting ${name} is not taken: ${status}`);
}
const button = (name) => `[...document.querySelectorAll("${dialog} button")].find((b) => b.innerText.startsWith("${name}"))`;

await run(async () => {
  for (const name of Object.keys(agents)) booster(["project", "add", repository(name)]);
  await until("every Project has its letters", Object.keys(agents).map(hasLetters).join(" && "));
  await until("the Agents tree is there", `document.querySelectorAll(".atree .gh").length >= 4`);

  writeFileSync(at("bad.svg"), book.replace("<path", `<path onclick="x()"`));
  writeFileSync(at("book.svg"), book);
  const refused = booster(["icon", "set", at("bad.svg")], repository("ledger"));
  isTrue(`an icon with a handler is refused: ${refused.stderr.trim()}`, refused.status === 1 && refused.stderr.includes("takes no onclick"));
  isTrue("and the letters stay", await evaluate(hasLetters("ledger")));
  const early = booster(["icon", "set", at("book.svg")], repository("sprout"));
  isTrue(`a new Project takes none: ${early.stderr.trim()}`, early.status === 1 && early.stderr.includes("keeps its letters"));

  await openIcon("sprout");
  isTrue("the dialog of a new Project says when an icon comes", (await evaluate(says("A new Project keeps its letters", dialog))) && (await evaluate(`${button("Draw an icon")}.disabled`)));
  await shot("1-new-project");
  await closeByKey();

  await openIcon("harbor");
  await shot("2-before");
  await click("Draw an icon", { within: dialog });
  await until("the agent draws", `${button("Draws,")}?.disabled`);
  await until("the icon stands wherever the mark stands", isDrawn("harbor"), patience);
  await until("the dialog says what it shows", says("It shows", dialog));
  await shot("3-drawn");
  console.log(`     harbor shows ${(await iconOf("harbor")).icon.shows}`);

  await click("Back to the letters", { within: dialog });
  await until("the letters are back", hasLetters("harbor"));
  const after = booster(["icon", "set", at("book.svg")], repository("harbor"));
  isTrue(`an agent cannot undo that: ${after.stderr.trim()}`, after.status === 1 && after.stderr.includes("only they can ask"));
  await shot("4-letters");
  await click("Show the icon", { within: dialog });
  await until("the icon is back", isDrawn("harbor"));
  await closeByKey();

  const handed = booster(["icon", "set", at("book.svg")], repository("ledger"));
  isTrue("an agent in a session hands one in", handed.status === 0);
  await until("it is shown", isDrawn("ledger"));

  const off = await evaluate(hasLetters("kiln"));
  await set("agents.icons", true);
  isTrue("with the setting off no icon came by itself", off);
  await until("with it on, the established Agent draws its own", isDrawn("kiln"), patience);
  isTrue("and the new one keeps its letters", await evaluate(hasLetters("sprout")));
  console.log(`     kiln shows ${(await iconOf("kiln")).icon.shows}`);

  await fetch(`${base}/api/cards`, { method: "POST", body: JSON.stringify({ project: "ledger", text: "The month does not close when a bill has no date" }) });
  const drawnIn = (place, name) => `[...document.querySelectorAll('${place} .pmark[title="${name}"]:not(.atree *)')].some((m) => m.querySelector(".drawn"))`;
  await until("a card on the Board has the icon", drawnIn("body", "ledger"));
  await shot("5-board");
  await press("p");
  await until("Switch Project has the icons, and the letters of the new one", `${drawnIn(dialog, "kiln")} && ${hasLetters("sprout")}`);
  await shot("6-switch");
  await key("Escape");
  await click("Map");
  await until("the Map has them", ["harbor", "ledger", "kiln"].map((name) => drawnIn(".map-names", name)).join(" && "));
  await shot("7-map");
  await key("Escape");
  await set("theme", "frost");
  await until("the light theme is on", `document.documentElement.dataset.ground === "light"`);
  await shot("8-light");
  await set("theme", "deep-water");
  const p = await headerOf("harbor");
  for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, ...p, button: "left", clickCount: 1 });
  await until("the state of its main session stands on the icon", `!!document.querySelector('.tile.lit .pmark[title="harbor"] .drawn')`, 20_000);
  await shot("9-state");
});
