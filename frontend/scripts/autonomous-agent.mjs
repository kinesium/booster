import { spawnSync } from "node:child_process";
import { appendFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";

const home = process.env.HOME;
const note = (kind, text) => appendFileSync(`${home}/acts.log`, `${JSON.stringify({ kind, at: Date.now(), session: process.env.BOOSTER_SESSION_ID, ...text })}\n`);
const startsBefore = (card) => readFileSync(`${home}/acts.log`, "utf8").split("\n").filter((l) => l.startsWith('{"kind":"start"') && JSON.parse(l).card === card).length;
const taskOf = (card) => readFileSync(`${home}/acts.log`, "utf8").split("\n").filter((l) => l.startsWith('{"kind":"work"')).map((l) => JSON.parse(l)).findLast((l) => l.card === card).task;
const git = (...args) => spawnSync("git", args, { encoding: "utf8" }).stdout.trim();

async function waitsFor(name) {
  while (existsSync(`${home}/holds-${name}`)) await new Promise((done) => setTimeout(done, 50));
}

function kalfa(id, args, input, cwd) {
  const { status, stdout, stderr } = spawnSync("kalfa", args, { input, cwd, encoding: "utf8", env: { ...process.env, CLAUDECODE: "1", CLAUDE_CODE_SESSION_ID: id } });
  note("kalfa", { args, status, says: `${stdout}${stderr}`.trim() });
  return { status, says: `${stdout}${stderr}`.trim(), out: stdout };
}

const stopQuestion = "Do I take the payment service?";
const closes = {
  done: [[], "holds — the test of the search finds every boat by its name.", ["See", "Write “Alba” in the search box."], ["Undo", "Take back the one commit. No stored data changed."]],
  stopped: [["--end", "stopped", "--reason", "payment"], "not met — the payment service costs 12 euro a month. Do I take it? I recommend to take it: the free one takes a part of each deposit."],
  design: [["--end", "design", "--page", "docs/search.md"], "not met — the form needs a yes before it is built."],
};

function reachesMain() {
  for (let i = 0; i < 20; i++) {
    git("fetch", "-q", "origin");
    git("rebase", "-q", "origin/main");
    if (spawnSync("git", ["push", "-q", "origin", "HEAD:main"]).status === 0) return;
  }
}

function works(task, after, ends) {
  if (after?.reply === "undo") {
    git("revert", "--no-edit", git("log", "--format=%H", "-n1", "--diff-filter=A", "--", `berths/${after.task}.txt`));
    return reachesMain();
  }
  mkdirSync("berths", { recursive: true });
  writeFileSync(`berths/${task}.txt`, "Alba, berth 4\n");
  git("add", `berths/${task}.txt`);
  git("commit", "-qm", `The work of ${task}`);
  if (ends === "done") reachesMain();
}

export async function acts(prompt, id) {
  const card = /^The card (\S+), of the Project/m.exec(prompt)?.[1];
  if (card) {
    const turn = startsBefore(card) + 1;
    note("start", { card, prompt });
    await waitsFor("main");
    if (!prompt.includes(`kalfa agents worker --note ${card}`)) return;
    const { status, says } = kalfa(id, ["agents", "worker", "--note", card, "--branch", `feat/card-${card}${turn > 1 ? `-${turn}` : ""}`]);
    if (status !== 0) spawnSync("booster", ["card", "refused", "-reason", says.split("\n")[0], card]);
    return;
  }
  const woken = /^Go on with your Task: .*?^Your card is (\S+)\. /ms.exec(prompt)?.[1];
  if (woken) {
    note("woken", { card: woken, prompt });
    return finishes(taskOf(woken), woken, prompt, id);
  }
  const task = /^kalfa worker: .*?--task (\S+?)[.\s]/s.exec(prompt)?.[1];
  if (!task) return note("other", { prompt });
  const of = /kalfa planner note show (\w+)/.exec(prompt)?.[1] ?? /card-([^-]+)/.exec(task)?.[1];
  if (prompt.includes("From the session host:")) note("start", { card: of, prompt });
  note("work", { task, card: of, prompt });
  await waitsFor(of);
  const other = `${home}/waits-${of}`;
  if (existsSync(other)) {
    const { status, stdout, stderr } = spawnSync("booster", ["card", "wait", "-for", readFileSync(other, "utf8"), "-reason", "it needs what that one makes", of], { encoding: "utf8" });
    rmSync(other);
    return note("waits", { card: of, status, says: `${stdout}${stderr}`.trim() });
  }
  return finishes(task, of, prompt, id);
}

function writesFinds(task, id) {
  if (!existsSync(`${home}/finds`)) return;
  const repository = dirname(git("rev-parse", "--path-format=absolute", "--git-common-dir"));
  for (const { title, isTied } of JSON.parse(readFileSync(`${home}/finds`, "utf8"))) {
    kalfa(id, ["planner", "note", "add", "--title", title, ...(isTied ? ["--task", task] : [])], "Found on the way.", repository);
  }
}

function finishes(task, of, prompt, id) {
  const { after } = JSON.parse(kalfa(id, ["planner", "task", "show", "--task", task, "--json"]).out).task;
  const own = `${home}/ends-as-${of}`;
  const ends = after ? "done" : readFileSync(existsSync(own) ? own : `${home}/ends-as`, "utf8").trim();
  works(task, after, ends);
  writesFinds(task, id);
  const [flags, answer, ...more] = closes[ends];
  const said = /(?:wants|answers|They say): "([^]*?)"\. /.exec(prompt)?.[1] ?? "no words";
  const changed = after ? `${after.reply === "undo" ? "The search is as it was before" : "The search goes on after the answer"}: ${said}` : "The search finds a boat by its name, and shows the berth where it lies tonight.";
  const parts = [["Done when", answer], ["Done", changed], ["Found", "none"], ["Decisions", "- A boat that left shows its last berth, in grey. Alternative: it shows nothing\n- Only the office finds boats by name. Alternative: guests find them too"], ["Remember", "none"], ["Next", "none"], ...more];
  const close = (flags, parts) => kalfa(id, ["planner", "task", "close", "--task", task, ...flags], parts.map(([name, text]) => `**${name}:** ${text}\n`).join("\n"));
  const isGuidedNow = close(flags, parts).status !== 0;
  if (isGuidedNow) close([], parts.slice(0, parts.length - more.length));
  note("ended", { card: of });
  if (ends === "stopped") return `The Task is closed as stopped.\n\n${stopQuestion}`;
}

export function sorts(args, stdin) {
  const { fresh, others } = JSON.parse(stdin);
  const isAsked = args.some((a) => a.includes('"kind":{"enum":["small"'));
  const isAskedWait = args.some((a) => a.includes('"waitsFor":{"type":"object"'));
  note("sort", { fresh, isAsked });
  const waitOf = ({ autonomous, notes }) => {
    const first = autonomous && isAskedWait && /^after “(.+?)”/.exec(notes[0])?.[1];
    const other = first && [...fresh, ...(others ?? [])].find((c) => c.notes?.[0] === first);
    return other && { waitsFor: { of: other.id, reason: "The note says that the other one comes first." } };
  };
  const mayAsk = args.some((a) => a.includes('"asks":{"type":"string"'));
  const isUnclear = (c) => c.notes.length === 1 && c.notes[0].startsWith("unclear:");
  const cards = fresh.map((c) => (isUnclear(c) ? { id: c.id, title: "Mark the boats that are late", goal: "The office sees at once which boat is late.", ...(c.autonomous && mayAsk && { kind: "small", asks: "What counts as late?" }) } : { id: c.id, title: `Card: ${c.notes[0].split(" ").slice(0, 4).join(" ")}`, goal: "The search finds a berth by the name of its boat.", doneWhen: "A test finds every boat of the test harbor by its name.", ...(c.autonomous && isAsked && { kind: "small" }), ...waitOf(c) }));
  return JSON.stringify({ type: "result", subtype: "success", is_error: false, num_turns: 1, total_cost_usd: 0, result: "", structured_output: { cards, topics: [] } });
}
