import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const [scratch, kalfa] = process.argv.slice(2, 4).map((p) => resolve(p));
/** With "timer" nobody comes to a window, so only the timer of each core brings what the other machine sent. "both" is a run of its own: both machines go on with the branch, and the Operator joins the two. "code" is one too: files that were edited by hand on main, with no Task. */
const part = process.argv[4];
const isTimerAlone = part === "timer";
if (!scratch || !kalfa) throw new Error("usage, after make build: node frontend/scripts/continue-here-run.mjs <empty folder with a short path> <kalfa.mjs> [timer | both | code]");
const hub = join(scratch, "hub");
const memory = join(hub, "pier/memory.git");
const cut = join(scratch, "offline");
mkdirSync(join(hub, "pier"), { recursive: true });
for (const folder of [memory, join(hub, "pier/harbor.git")]) execFileSync("git", ["init", "-q", "--bare", "-b", "main", folder]);

/** A machine: a home of its own, with a clone of harbor and kalfa's Shared home over one remote. */
function machine(name) {
  const { at, env } = scratchHome(join(scratch, name), name);
  Object.assign(env, { XDG_DATA_HOME: at("data"), TMPDIR: at("tmp") }); // a core that is not main syncs only beside a data folder of its own
  for (const dir of ["tmp", "somewhere", "home/.config/kalfa"]) mkdirSync(at(dir), { recursive: true });
  const program = (file, text) => (writeFileSync(at("bin", file), text), chmodSync(at("bin", file), 0o755));
  program("ssh", `#!/bin/sh\nfor last; do :; done\n[ -e '${cut}' ] && { echo "ssh: connect to host github.com port 22: Network is unreachable" >&2; exit 255; }\nPATH="$(git --exec-path):$PATH"\ncd '${hub}' && eval "$last"\n`);
  program("claude", `#!/bin/bash\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "claude"); await import("${at("bin/claude")}.mjs")' -- "$@"\n`);
  copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), at("bin/claude.mjs"));
  writeFileSync(at("home/harness-version"), "1.0.0");
  symlinkSync(kalfa, at("bin/kalfa"));
  writeFileSync(at("home/.config/kalfa/config.yaml"), `schema: 1\nmachine: ${name}\nmodules: [planner, agents, sync]\n`);
  const run = (program, args, { cwd = at("somewhere"), as, input } = {}) => {
    const session = as && { BOOSTER_SESSION_ID: as.id, BOOSTER_SOCKET: at(`run/booster-${name}/core.sock`), KALFA_AGENT: "harbor", KALFA_AGENT_ROLE: as.role };
    try {
      return execFileSync(program, args, { cwd, env: { ...env, ...session }, input, encoding: "utf8", stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"] }).trim();
    } catch (e) {
      throw new Error(`${name}: ${program} ${args.join(" ")}\n${e.stdout}${e.stderr}`);
    }
  };
  const harbor = at("home/code/harbor");
  const tree = (branch) => at("home/code/harbor.worktrees", branch.replace("/", "-"));
  return { name, at, env, run, harbor, tree, git: (dir, ...args) => run("git", args, { cwd: dir }) };
}

const macbook = machine("macbook");
const desk = machine("desk");
const branch = "feat/tide-table";

mkdirSync(macbook.harbor);
macbook.git(macbook.harbor, "init", "-q");
writeFileSync(join(macbook.harbor, "tides.md"), "low\nhigh\n");
writeFileSync(join(macbook.harbor, "hours.md"), "day\nnight\n");
writeFileSync(join(macbook.harbor, ".gitignore"), ".kalfa/\n");
macbook.git(macbook.harbor, "add", ".");
macbook.git(macbook.harbor, "commit", "-qm", "first");
macbook.git(macbook.harbor, "remote", "add", "origin", "git@github.com:pier/harbor.git");
macbook.git(macbook.harbor, "push", "-qu", "origin", "main");
desk.git(desk.at("home/code"), "clone", "-q", "git@github.com:pier/harbor.git");
for (const m of [macbook, desk]) {
  m.run("kalfa", ["sync", "init", "--remote", memory, "--share", "github.com/pier/harbor", "--yes"], { cwd: m.harbor });
  if (m === macbook) m.run("kalfa", ["agents", "add", m.harbor, "--name", "harbor"]);
  if (m === macbook) m.run("kalfa", ["sync", "run", "--json"]);
}
for (const m of [macbook, desk]) symlinkSync(join(root, "bin/booster"), m.at("bin/booster")); // kalfa asks it for the checkouts, so only once a core runs

for (const m of [macbook, desk]) {
  m.page = await openPage({ at: m.at, env: m.env, args: ["-syncs"] });
  m.api = (path, more) => fetch(`${m.page.base}/api/${path}`, more).then((r) => r.json());
  m.sessions = () => m.api("sessions");
  m.starts = (role) => ({ role, id: m.run("booster", ["new", "-kind", "claude", "-dir", m.harbor, "-agent", "harbor", "-role", role]).split(/\s/).at(-1) });
  m.edit = (file, text) => writeFileSync(join(m.tree(branch), file), text);
  m.section = (title, next, as) => m.run("kalfa", ["planner", "section", "close", title, "--task", "feat-tide-table"], { cwd: m.tree(branch), as, input: `**Done:** ${title}.\n\n**Found:** none\n\n**Decisions:** none\n\n**Remember:** none\n\n**Next:** ${next}\n` });
  /** What the core does by itself after some time. A Section close starts a sync of its own, and one that runs already takes this one's place. */
  m.sync = () =>
    eventually(`${m.name} is in step`, () => {
      const { state, busy } = JSON.parse(m.run("kalfa", ["sync", "run", "--json", "--code"]));
      return state === "in-step" && !busy;
    });
  m.works = async () => (await m.api("elsewhere?refresh=1")).works;
}
async function eventually(what, asks, limit = 20_000) {
  for (const end = Date.now() + limit; ; await wait(200)) {
    const got = await asks();
    if (got) return got;
    if (Date.now() > end) throw new Error(`not so in ${limit / 1000} s: ${what}`);
  }
}
const idle = (m, id) => eventually(`${m.name}'s session ${id} is idle`, async () => (await m.sessions()).find((s) => s.id === id)?.status?.state === "idle");
const list = ".work-list";
/** Opens the list at the sign of the two machines. */
async function open({ page: { click, until } }) {
  await click("The memory sync", { within: ".island-place" });
  await until("the list", `!!document.querySelector("${list}")`);
}
async function openFromSearch({ page: { click, until, key, says, send } }) {
  await click("Search Everywhere");
  await until("the search", `!!document.querySelector(".search-face input")`);
  await send("Input.insertText", { text: "continue here" });
  await until("the action", says("Continue here with the work", ".search-face"));
  await key("Enter");
  await until("the list", `!!document.querySelector("${list}")`);
}

const { isTrue } = desk.page;
const read = (m, file) => readFileSync(join(m.tree(branch), file), "utf8");
/** What the stand-ins of a machine were told, all of them. */
const told = (m) => readdirSync(m.at("home/conversations")).map((f) => readFileSync(m.at("home/conversations", f), "utf8")).join("");
/** Clicks the button of the list, and gives how long the core took. */
async function goesOn(m, text = "Continue here") {
  const from = Date.now();
  await m.page.click(text, { within: list });
  await eventually(`the click on ${m.name} has its end`, async () => (await m.api("elsewhere")).clicks.every((c) => c.came || c.refused), 60_000);
  return `${((Date.now() - from) / 1000).toFixed(1)} s`;
}
const looks = (m) => !isTimerAlone && m.page.evaluate(`void window.dispatchEvent(new Event("focus"))`);
/** The Operator comes to the window again and again, and the core syncs once its last run is 20 s old. */
async function comesBack(m, what, asks) {
  const from = Date.now();
  await eventually(what, async () => (await looks(m), asks()), isTimerAlone ? 150_000 : 40_000);
  console.log(`     ${what}: after ${((Date.now() - from) / 1000).toFixed(1)} s`);
}
/** When the core's last run asked the remote; undefined while one goes on. */
const lastRun = async (m) => {
  const { sync } = await m.api("sync");
  return sync && !sync.busy ? sync.tried : undefined;
};
/** The row of a session in the Agents tree; only an open Agent has its rows. */
async function hasRow(m, name) {
  const row = `[...document.querySelectorAll(".atree .gr")].find((e) => e.innerText.includes(${JSON.stringify(name)}))`;
  await m.page.until("the Agent harbor", m.page.says("harbor", ".atree"));
  if (!(await m.page.evaluate(`!!${row}`))) await m.page.evaluate(`document.querySelector(".atree .ag-group .gname").click()`);
  await m.page.until(`the row ${name} on ${m.name}`, `!!${row}`);
  return row;
}
async function onScreen(m, name) {
  const row = await hasRow(m, name);
  await m.page.evaluate(`${row}.click()`);
}

/** What the button of the list says, and whether it is off. */
const button = (m) => m.page.evaluate(`(() => { const b = document.querySelector("${list} .begins .act.first"); return b.innerText + (b.disabled ? ", off" : ""); })()`);
const commits = (m, message, ...files) => (m.git(m.tree(branch), "add", ...files), m.git(m.tree(branch), "commit", "-qm", message));

async function haveHarbor() {
  for (const m of [macbook, desk]) {
    m.run("booster", ["project", "add", "-name", "harbor", m.harbor]);
    await m.page.evaluate("void (window.isOld = true)");
    await m.page.send("Page.reload"); // past the setup of a first start
    await m.page.until("the new page", `!window.isOld && !!document.querySelector(".ways")`);
    await m.page.click("Agents", { within: ".ways" }); // the window opens on the Desk
    await m.page.until("the Agent harbor", `${m.page.says("harbor", ".atree")} || ${m.page.says("1 at rest", ".atree")}`); // a quiet Agent folds away
  }
}

/** The Operator edits files on macbook by hand, and no Task has them. */
async function editedByHand() {
  const { page } = desk;
  await haveHarbor();
  writeFileSync(join(macbook.harbor, "tides.md"), "low, by hand\nhigh\n");
  writeFileSync(join(macbook.harbor, "mine.txt"), "a word to myself\n");
  await macbook.sync();
  await desk.sync();
  const { command } = await eventually("the code is in desk's list", async () => (await desk.api("elsewhere?refresh=1")).code[0]);
  isTrue("no work is there", (await desk.works()).length === 0);
  await open(desk);
  for (const text of ["macbook", "main", "Unfinished code of harbor", "1 changed file is on macbook and not here", "1 file that git does not track stays on macbook", command]) isTrue(`the list says: ${text}`, await page.until(text, page.says(text, list)));
  isTrue(`the button is "${await button(desk)}"`, (await button(desk)) === "Copy the command");
  await page.shot("c1-by-hand");
  desk.run("sh", ["-c", await page.evaluate(`document.querySelector("${list} .facts code").innerText`)]);
  isTrue("the command brought it from a folder outside of the project", readFileSync(join(desk.harbor, "tides.md"), "utf8").includes("by hand") && !existsSync(join(desk.harbor, "mine.txt")));
  await eventually("it is in the list no more", async () => (await desk.api("elsewhere?refresh=1")).code.length === 0);
  await page.until("the list closed itself", `!document.querySelector("${list}")`);
}

/** A worker on macbook with a branch that origin has. */
async function begins() {
  await haveHarbor();
  const main = macbook.starts("main");
  await idle(macbook, main.id);
  await idle(desk, desk.starts("main").id);
  macbook.run("kalfa", ["agents", "worker", "--branch", branch, "A tide table that fits a phone", "--done-when", "The table fits a phone."], { cwd: macbook.harbor, as: main });
  const worker = await eventually("the worker on macbook", async () => (await macbook.sessions()).find((s) => s.kalfaRole === "worker"));
  await idle(macbook, worker.id);
  macbook.edit("table.md", "the table\n");
  commits(macbook, "The table", "table.md");
  macbook.git(macbook.tree(branch), "push", "-qu", "origin", branch); // so the code needs origin too
  return worker;
}

async function bothWentOn() {
  const { page } = macbook;
  const worker = await begins();
  const [there, here] = [{ role: "worker" }, { role: "worker", id: worker.id }];
  macbook.edit("now.md", "the hour of now\n");
  commits(macbook, "The hour of now", "now.md"); // origin does not have it, so kalfa brings it and can say later that the two are the same
  macbook.section("The table", "The hours", here);
  await macbook.sync();
  await desk.sync();
  await eventually("the work is in desk's list", async () => (await desk.works()).length === 1);
  await open(desk);
  await goesOn(desk);
  there.id = (await desk.api("elsewhere")).clicks.at(-1).came.session.id;
  await idle(desk, there.id);
  desk.section("The start on desk", "The hours", there);
  /** Each machine sends what it has, and macbook takes in what desk sent. */
  const meet = async () => {
    for (const m of [desk, macbook, desk, macbook]) await m.sync();
  };
  const item = async () => (await macbook.works())[0];
  const seen = (text) => page.until(text, page.says(text, list));

  await meet();
  await eventually("macbook knows that the code is the same", async () => (await item())?.code?.same);
  await open(macbook);
  isTrue("the list says that the code there is the same", await seen("desk has the same code as this machine, so none has to come"));
  await page.shot("b1-same");
  await page.key("Escape");

  // Each commits on the branch. The button gives git's command for the two.
  macbook.edit("on-macbook.md", "made on macbook\n");
  commits(macbook, "On macbook", "on-macbook.md");
  desk.edit("on-desk.md", "made on desk\n");
  commits(desk, "On desk", "on-desk.md");
  desk.section("On desk", "The night", there);
  await meet();
  const last = ({ refused }) => refused.message.split("\n").at(-1);
  const before = await eventually("macbook's list says that both went on", async () => (({ refused } = {}) => refused?.reason === "both-went-on" && { refused })(await item()));
  isTrue(`before the click kalfa's message ends with its own command: ${last(before)}`, last(before).startsWith("kalfa agents continue"));
  await open(macbook);
  await seen("Both machines went on with");
  isTrue(`the button is "${await button(macbook)}", and no command stands there`, (await button(macbook)) === "Show how to join them" && !(await page.evaluate(`document.querySelector("${list}").innerText.includes("kalfa agents")`)));
  await page.shot("b2-before");
  const shown = () => page.evaluate(`document.querySelector("${list} .facts .whole code")?.innerText`);
  const took = await goesOn(macbook, "Show how to join them");
  await page.until("git's command", `!!document.querySelector("${list} .facts .whole code")`);
  isTrue(`one click gives git's command, in ${took}: ${await shown()}`, (await shown()).startsWith("git ") && (await button(macbook)) === "Continue here, off");
  const given = await shown();
  await eventually("the list has the same words from then on", async () => last(await item()) === given);
  isTrue("nothing here changed, and no red stands there", !existsSync(join(macbook.tree(branch), "on-desk.md")) && !(await page.evaluate(`!!document.querySelector("${list} .facts .no")`)));
  await page.shot("b3-command");

  // desk sends more, so that command is an old one, and the button is on again. The list is closed during the click.
  desk.edit("later.md", "made on desk later\n");
  commits(desk, "Later on desk", "later.md");
  desk.section("Later", "The night", there);
  await meet();
  await eventually("the list has kalfa's command again", async () => last(await item()).startsWith("kalfa agents continue"));
  await page.until("the button is on again", `document.querySelector("${list} .begins .act.first").innerText === "Show how to join them"`);
  const ends = goesOn(macbook, "Show how to join them");
  await page.until("the click goes on", page.says("What desk has comes here now", list));
  await page.key("Escape");
  await ends;
  await page.until("the word", page.says("can be joined now", ".over-word"));
  await page.shot("b4-word");
  await page.click("Look at it", { within: ".over-word" });
  await page.until("git's command", `!!document.querySelector("${list} .facts .whole code")`);

  // The command as it stands, in a shell that is anywhere.
  macbook.run("sh", ["-c", await shown()]);
  isTrue("the command joined the two", ["on-macbook.md", "on-desk.md", "later.md"].every((f) => existsSync(join(macbook.tree(branch), f))) && macbook.git(macbook.tree(branch), "status", "--porcelain") === "");
  await eventually("the list has no reason any more", async () => !(await item()).refused);
  await page.until("the button goes on", `document.querySelector("${list} .begins .act.first").innerText === "Continue here"`);
  isTrue("and the button is on", (await button(macbook)) === "Continue here");
  await page.shot("b5-joined");
  await idle(macbook, worker.id);
  await goesOn(macbook);
  const { came } = (await macbook.api("elsewhere")).clicks.at(-1);
  isTrue("the next click goes on, in the session of before", came?.how === "went-on" && came.session.id === worker.id);
  await page.until("the word", page.says("goes on here", ".over-word"));
  await page.shot("b6-went-on");
}

async function trial() {
  const worker = await begins();
  macbook.edit("now.md", "the hour of now\n");
  commits(macbook, "The hour of now", "now.md");
  macbook.edit("tides.md", "low, edited\nhigh\n");
  macbook.edit("mine.txt", "a word to myself\n");
  macbook.section("The table", "The hour of now", { id: worker.id, role: "worker" });
  await macbook.sync();
  await comesBack(desk, "the work is in desk's list", async () => (await desk.api("elsewhere")).works.length === 1);

  // The other machine sends something right after a sync here. The Operator comes to the window many times, all of them too early: they share one run, once the last one is 20 s old.
  macbook.section("The hour of now", "The hour of now stays in view", { id: worker.id, role: "worker" });
  await macbook.sync();
  const run = await eventually("no run goes on", () => lastRun(desk));
  const came = Date.now();
  for (let i = 0; i < 5; i++) await looks(desk);
  await eventually("desk's list has what macbook sent", async () => (await desk.api("elsewhere")).works[0].next === "The hour of now stays in view", 150_000);
  const wrong = (Date.now() - came) / 1000;
  const made = await eventually("the run that brought it is over", async () => ((at) => at !== run && at)(await lastRun(desk)));
  await wait(2500);
  isTrue(`${isTimerAlone ? "with nobody there" : "after looks that came too early"} the list was wrong for ${wrong.toFixed(1)} s, until one run`, isTimerAlone || (wrong > 5 && wrong < 25 && (await lastRun(desk)) === made));

  // Without the network the click is refused, and the same click goes on once it is there again.
  await open(desk);
  for (const text of ["macbook", "Next: The hour of now stays in view", "1 commit and 1 changed file come", "1 file that git does not track stays on macbook", "In step with macbook"]) isTrue(`the list says: ${text}`, await desk.page.until(text, desk.page.says(text, list)));
  await desk.page.shot("1-list");
  writeFileSync(cut, "");
  let took = await goesOn(desk);
  await desk.page.until("the reason", `!!document.querySelector("${list} .facts .no")`);
  isTrue(`without the network it is refused, in ${took}: ${await desk.page.evaluate(`document.querySelector("${list} .facts .no").innerText`)}`, (await desk.api("elsewhere")).clicks.at(-1).refused.reason === "offline");
  isTrue("nothing is here yet", !existsSync(desk.tree(branch)));
  await desk.page.shot("2-refused");
  rmSync(cut);
  took = await goesOn(desk);
  await desk.page.until("the word", desk.page.says("goes on here", ".over-word"));
  await desk.page.shot("3-came");
  const started = (await desk.api("elsewhere")).clicks.at(-1).came;
  isTrue(`the same click started a session, in ${took}`, started.how === "started" && (await desk.sessions()).some((s) => s.id === started.session.id && s.kalfaRole === "worker"));
  isTrue("the commits and the edits are here, and what git does not know is not", read(desk, "table.md") === "the table\n" && existsSync(join(desk.tree(branch), "now.md")) && read(desk, "tides.md").includes("edited") && !existsSync(join(desk.tree(branch), "mine.txt")));
  await eventually("the new session has its prompt", () => told(desk).includes("goes on with Task feat-tide-table"));
  isTrue("the new session has its prompt, and nothing is in the list any more", (await desk.works()).length === 0);
  await hasRow(desk, "Tide table");
  await wait(6500); // the word goes by itself
  await desk.page.shot("4-row");

  // The session on macbook keeps its row, and says where its work is.
  await idle(desk, started.session.id);
  desk.edit("hours.md", "day\nnight, in the dark\n");
  commits(desk, "The hours", "hours.md");
  desk.section("The hours", "The last tide of a day", { id: started.session.id, role: "worker" });
  await desk.sync();
  await onScreen(macbook, "Tide table");
  await comesBack(macbook, "the strip is on macbook", () => macbook.page.evaluate(`!!document.querySelector(".moved-strip")`));
  isTrue(`the session on macbook says: ${await macbook.page.evaluate(`document.querySelector(".moved-strip .says").innerText.replace("\\n", ". ")`)}`, await macbook.page.evaluate(macbook.page.says("on desk", ".atree")));
  await macbook.page.shot("5-moved");

  // While it asks, the button leads to it; after the answer the same click goes on in it.
  macbook.run("booster", ["prompt", "-now", worker.id, "ask"]);
  await eventually("it asks", async () => (await macbook.sessions()).find((s) => s.id === worker.id).status.state === "waiting");
  await macbook.page.click("Continue here", { within: ".moved-strip" });
  await macbook.page.until("the button leads to it", macbook.page.says("Go to it", list));
  await macbook.page.shot("6-asks");
  await macbook.page.click("Go to it", { within: list });
  await macbook.page.until("the session is on the screen", `!document.querySelector("${list}") && document.activeElement?.closest(".term, .xterm") !== null`);
  await macbook.page.key("Enter");
  await idle(macbook, worker.id);
  await macbook.page.click("Continue here", { within: ".moved-strip" });
  await macbook.page.until("the button goes on", macbook.page.says("Continue here", `${list} .act.first`));
  took = await goesOn(macbook);
  await macbook.page.until("the word", macbook.page.says("goes on here", ".over-word"));
  await macbook.page.shot("7-went-on");
  const back = (await macbook.api("elsewhere")).clicks.at(-1).came;
  isTrue(`the open session of before went on, in ${took}`, back.how === "went-on" && back.session.id === worker.id && (await macbook.sessions()).length === 2);
  isTrue("what desk made is here, and the file that git does not know is still here", read(macbook, "hours.md").includes("in the dark") && read(macbook, "mine.txt") === "a word to myself\n");
  await eventually("it has the prompt", () => told(macbook).includes("is back in this session"));
  await macbook.page.until("the strip is gone", `!document.querySelector(".moved-strip")`);

  // Changes of its own in the checkout here are never lost: the click is refused.
  await idle(macbook, worker.id);
  macbook.edit("tides.md", "low\nhigh, edited\n");
  macbook.section("The tides", "The night", { id: worker.id, role: "worker" });
  await macbook.sync();
  desk.edit("table.md", "a table of desk's own\n");
  await desk.sync();
  await eventually("the work in desk's list again", async () => (await desk.works()).length === 1);
  await openFromSearch(desk);
  took = await goesOn(desk);
  await desk.page.until("the reason", `!!document.querySelector("${list} .facts .no")`);
  isTrue(`changes of its own here refuse it, in ${took}: ${await desk.page.evaluate(`document.querySelector("${list} .facts .no").innerText`)}`, (await desk.api("elsewhere")).clicks.at(-1).refused.reason === "changes-here");
  isTrue("and they are still here", read(desk, "table.md") === "a table of desk's own\n");
  await desk.page.shot("8-changes-here");

  // A kalfa that the memory has outgrown takes nothing in: one line says it above the list, with the click that updates it. The list that is opened asks the remote, so no look at the window is needed.
  const newer = join(scratch, "newer");
  desk.git(scratch, "clone", "-qb", "memory", memory, newer);
  writeFileSync(join(newer, "format.yaml"), "format: 99\n");
  desk.git(newer, "commit", "-qam", "a newer form");
  desk.git(newer, "push", "-q");
  await desk.page.key("Escape");
  await open(desk);
  await desk.page.until("the line above the list", desk.page.says("no work can come over", `${list} > .shut`), 40_000);
  isTrue(`nothing can come: ${await desk.page.evaluate(`document.querySelector("${list} > .shut > p").innerText`)}`, (await desk.works()).every((w) => w.refused?.reason === "old-kalfa"));
  isTrue("and the button is off", await desk.page.evaluate(`document.querySelector("${list} .begins .act.first").disabled`));
  await desk.page.shot("9-old-kalfa");
}
await desk.page.run(() => macbook.page.run({ both: bothWentOn, code: editedByHand }[part] ?? trial));
