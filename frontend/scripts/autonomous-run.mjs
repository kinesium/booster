import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readFileSync, symlinkSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const [scratch, kalfa] = process.argv.slice(2, 4).map((p) => resolve(p));
if (!scratch || !kalfa) throw new Error("usage, after make build: node frontend/scripts/autonomous-run.mjs <empty folder with a short path> <kalfa.mjs>");
const waits = 8_000;
const { at, env } = scratchHome(scratch, "self");
env.XDG_DATA_HOME = at("data"); // a core that is not main keeps cards at kalfa's places only beside a data folder of its own
const program = (name, text) => (writeFileSync(at("bin", name), text), chmodSync(at("bin", name), 0o755));
copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), at("bin/claude.mjs"));
copyFileSync(join(root, "frontend/scripts/autonomous-agent.mjs"), at("home/acts.mjs"));
writeFileSync(at("bin/sorts.mjs"), `import { readFileSync } from "node:fs";\nimport { sorts } from "${at("home/acts.mjs")}";\nconsole.log(sorts(process.argv.slice(2), readFileSync(0, "utf8")));\n`);
program("claude", `#!/bin/bash\nfor a; do [ "$a" = -p ] && exec "${at("bin/node")}" "${at("bin/sorts.mjs")}" "$@"; done\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "claude"); await import("${at("bin/claude.mjs")}")' -- "$@"\n`);
writeFileSync(at("home/harness-version"), "1.0.0");
writeFileSync(at("home/ends-as"), "done");
symlinkSync(kalfa, at("bin/kalfa"));
symlinkSync(join(root, "bin/booster"), at("bin/booster"));
mkdirSync(at("home/.config/kalfa"), { recursive: true });
writeFileSync(at("home/.config/kalfa/config.yaml"), "schema: 1\nmachine: desk\nmodules: [planner, agents]\n");
const run = (name, args, { cwd = at("home"), input } = {}) => {
  try {
    return execFileSync(name, args, { cwd, env, input, encoding: "utf8", stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"] }).trim();
  } catch (e) {
    throw new Error(`${name} ${args.join(" ")}\n${e.stdout}${e.stderr}`);
  }
};
for (const name of ["harbor", "ledger"]) {
  const dir = at("home/code", name);
  mkdirSync(dir);
  execFileSync("git", ["init", "-q", "--bare", at("home", `${name}.git`)], { env });
  run("git", ["init", "-q"], { cwd: dir });
  writeFileSync(join(dir, ".gitignore"), ".kalfa/\n");
  run("git", ["add", ".gitignore"], { cwd: dir });
  run("git", ["commit", "-qm", "first"], { cwd: dir });
  run("git", ["remote", "add", "origin", at("home", `${name}.git`)], { cwd: dir });
  run("git", ["push", "-qu", "origin", "main"], { cwd: dir });
  run("kalfa", ["agents", "add", dir, "--name", name]);
}

const { base, send, evaluate, shot, until, click, key, says, isTrue, run: steps, startCore, stopCore } = await openPage({ at, env, args: ["-kalfa-places", "-sort-after", "1s", "-autonomous-after", `${waits}ms`] });
const lines = () => (existsSync(at("home/acts.log")) ? readFileSync(at("home/acts.log"), "utf8").trim().split("\n").map((l) => JSON.parse(l)) : []);
const startsOf = (id) => lines().filter((l) => l.kind === "start" && l.card === id).length;
const tasksOf = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: at("home/code/harbor") })).tasks;
const cards = async () => (await fetch(`${base}/api/cards`)).json();
const cardWith = async (words) => (await cards()).find((c) => c.notes?.[0]?.text === words);
const eventually = async (what, asks, limit = 15_000) => {
  for (const end = Date.now() + limit; ; await wait(150)) {
    const got = await asks().catch(() => undefined);
    if (got) return got;
    if (Date.now() > end) throw new Error(`not so in ${limit / 1000} s: ${what}\n${lines().slice(-4).map((l) => JSON.stringify(l).slice(0, 600)).join("\n")}`);
  }
};
const inColumn = (words, column) => eventually(`“${words}” stands in ${column}`, async () => ((c) => c?.column === column && c)(await cardWith(words)), waits + 30_000);
const column = (id) => `.board-col.${id}`;
const pressed = (name) => `[...document.querySelectorAll(".note-face .ways button")].find((b) => b.innerText.trim() === "${name}")?.getAttribute("aria-pressed") === "true"`;
const onSocket = (path, body) =>
  new Promise((done, fail) => {
    const r = request({ socketPath: at("run/booster-self/core.sock"), path, method: "POST", headers: { "Content-Type": "application/json" } }, (res) => (res.resume(), done(res.statusCode)));
    r.on("error", fail);
    r.end(JSON.stringify(body));
  });
const mark = async (words) => {
  await click("Write a note");
  await until("the switch of the note box", pressed("Guided"));
  await send("Input.insertText", { text: words });
  await click("Autonomous", { within: ".note-face" });
  await until("the mark is chosen", pressed("Autonomous"));
  await until("the words keep the keys", `document.activeElement?.matches(".note-face textarea")`);
};
const keep = (words) => click("Keep the note", { within: ".note-face" }).then(() => eventually("the note is a card", () => cardWith(words)));

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  await send("Page.reload");
  await click("Board");
  await click("Write a note");
  await until("the note box", `!!document.querySelector(".note-face textarea")`);
  await wait(2_500);
  isTrue("while every Project is closed the note box has no switch", !(await evaluate(`!!document.querySelector(".note-face .ways")`)) && (await evaluate(says("It goes to Inbox. Esc keeps the draft.", ".note-face"))));
  await key("Escape");
  run("kalfa", ["agents", "change", "harbor", "--autonomous", "open"]);
  await eventually("the core knows the open Project", async () => (await (await fetch(`${base}/api/agents?refresh=1`)).json()).agents.some((a) => a.autonomous));

  const first = "the search box finds a berth by its number but not by the name of the boat";
  await mark(first);
  await shot("1-note");
  await click("ha harbor", { within: ".note-face" });
  await send("Input.insertText", { text: "ledger" });
  await key("Enter");
  await until("a closed Project says so", says("ledger is closed for autonomous cards.", ".note-face"));
  isTrue("the mark cannot be chosen for a closed Project", await evaluate(`document.querySelector(".note-face .is-self").disabled && ${pressed("Guided")}`));
  await shot("2-closed");
  await click("le ledger", { within: ".note-face" });
  await send("Input.insertText", { text: "harbor" });
  await key("Enter");
  await until("the choice is there again for the open one", pressed("Autonomous"));
  const card = await keep(first);
  isTrue("the card says what it needs", (await until("its line in Inbox", `document.querySelector(".self-line.needs")?.innerText`)).startsWith("Needs a goal, a Done when and a kind of work"));
  isTrue("an agent is refused the mark, for a new card and for one that is there", (await onSocket("/api/cards", { project: "harbor", text: "mine", autonomous: true })) === 403 && (await onSocket(`/api/cards/${card.id}/shape`, { mode: "autonomous" })) === 403);
  await shot("3-inbox");

  const ready = await inColumn(first, "ready");
  isTrue("with its goal, Done when and kind it stands in Ready with the time of its start", ready.kind === "small" && ready.start.state === "timed" && Date.parse(ready.start.starts) - Date.parse(ready.mode.changed) === waits);
  const stored = JSON.parse(run("kalfa", ["planner", "note", "list", "--json", "--folder", at("home/code/harbor")])).notes.find((n) => n.id === card.id);
  isTrue("nothing of Ready is written: kalfa has it in its inbox", stored.state === "inbox" && stored.mode.is === "autonomous");
  await until("the arrow and the time", says("Starts in 1 min", column("ready")));
  isTrue("Ready counts it", await evaluate(says("1 starts by itself", column("ready"))));
  await shot("4-ready");
  const you = await inColumn(first, "you");
  isTrue("it started by itself, once, and has one Task", startsOf(card.id) === 1 && tasksOf().map((t) => t.id).join() === you.task.id);
  isTrue("it comes back with its end and its brief", you.work.result.end.is === "done" && you.work.result.brief.decisions.length === 2 && !!you.work.result.brief.undo);
  await until("its end in a word", says("Done, with 2 decisions.", column("you")));
  isTrue("its buttons stand whole in the card", await evaluate(`(() => { const card = document.querySelector('[data-card="${card.id}"]').getBoundingClientRect(); return [...document.querySelectorAll('[data-card="${card.id}"] .board-do')].every((b) => b.getBoundingClientRect().right <= card.right); })()`));
  await shot("5-for-you");
  await evaluate(`document.querySelector('[data-card="${card.id}"] .board-name').click()`);
  for (const part of ["Autonomous", "What changed", "Decided for you", "Or: it shows nothing", "How to see it", "The proof", "To undo it", "Your words"]) await until(`the brief has ${part}`, says(part, ".board-sheet"));
  await shot("6-brief");
  await key("Escape");

  const second = "the map starts with the whole country, i have to zoom every time";
  await mark(second);
  const taken = await keep(second);
  await inColumn(second, "ready");
  await evaluate(`document.querySelector('[data-card="${taken.id}"] .board-name').click()`);
  await until("the time in the open card", says("It starts by itself in 1 min.", ".board-sheet"));
  await shot("7-timed");
  await click("Back to Inbox", { within: ".board-sheet" });
  const back = await inColumn(second, "inbox");
  isTrue("one move takes it back, and the mark goes", !back.mode && !back.start);

  const third = "a boat that is late should show it, so that we keep its berth";
  await mark(third);
  const over = await keep(third);
  await inColumn(third, "ready");
  await stopCore();
  await wait(1_000);
  isTrue("the core stops within the wait, and nothing has started", startsOf(over.id) === 0);
  writeFileSync(at("home/ends-as"), "stopped");
  await startCore();
  const stopped = await inColumn(third, "you");
  isTrue("after another start of the core it starts once", startsOf(over.id) === 1 && lines().filter((l) => l.kind === "work" && l.task === stopped.task.id).length === 1);
  await until("a stopped card says why", says("Stopped: a payment.", column("you")), 20_000);
  isTrue("only the stopped one is amber", (await evaluate(`[...document.querySelectorAll(".board-col.you .board-card.asks")].map((e) => e.dataset.card).join()`)) === over.id);
  await evaluate(`document.querySelector('[data-card="${over.id}"] .board-name').click()`);
  await until("its reason leads the sheet", says("I recommend to take it.", ".board-sheet"));
  await shot("8-stopped");
  await key("Escape");

  await stopCore();
  await startCore();
  await wait(waits);
  const all = await cards();
  isTrue("the card that was taken back never started, and nothing started twice", startsOf(taken.id) === 0 && startsOf(card.id) === 1 && startsOf(over.id) === 1 && tasksOf().length === 2);
  isTrue("the two ends wait with their briefs", all.filter((c) => c.column === "you" && c.work.result.brief).length === 2);
});
process.exit();
