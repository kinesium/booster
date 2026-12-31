/**
 * Stands in for `kalfa agents continue` in the demonstration (demo.mjs): the work of the Operator's other machine, and
 * the click that goes on with it here. A click takes some seconds. One work starts a session, one goes on in the
 * session that had it before, one comes only at the second click, one cannot come, and one has commits on both machines:
 * a click gives the command that joins them. Below them stands code with no Task, with the command that brings it. The words "run" to the session that had it before make it ask first. While the sync (demo-sync.mjs) is blocked for what the others sent, nothing comes.
 */
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { changeTasks, checkoutOf, codeOf, startWorker } from "./demo-session.mjs";
import { blockNow } from "./demo-sync.mjs";
import { ago, nameOf, sessions } from "./demo-world.mjs";
import { wait } from "./scratch.mjs";

const { BOOSTER_DEMO: folder, BOOSTER_INSTANCE: instance } = process.env;
const machine = "macbook";
const booster = (...args) => execFileSync(join(folder, "bin/booster"), args, { encoding: "utf8" });

const comes = (commits, files, untracked = 0) => ({ state: "comes", commits, edits: files > 0, files, untracked, leftOut: 0 });
const tools = (file) => [["Bash", "kalfa planner task show --handoff"], ["Read", file], ["Edit", file], ["Bash", "npm test"]];
/** The last written first. `before` is the session here that had it, by its name in demo-world.mjs, and `there` is what the one on macbook did when that machine was last heard of. */
const works = [
  { agent: "tide-table", branch: "feat/tides-on-a-phone", title: "The tide table on a phone", next: "The hour of now stays in view", said: 4, there: "idle", code: comes(3, 4, 2) },
  { agent: "slipway", branch: "feat/launch-list", title: "The list of the launches", next: "Boats that wait for the tide", said: 4, there: "working", code: comes(1, 2) },
  { agent: "harbor", role: "orchestrator", title: "Bookings in winter", next: "The colours first", said: 4 },
  { agent: "harbor", branch: "feat/snow-colours", title: "Colours for the snow", partOf: "bookings-in-winter", said: 4, there: "asking", code: comes(5, 2) },
  { agent: "harbor", branch: "feat/winter-prices", title: "Prices of the winter", partOf: "bookings-in-winter", said: 4, code: comes(4, 4, 1) },
  { agent: "ropewalk", branch: "feat/rope-by-metre", title: "Lengths of rope by the metre", before: "rope", next: "The price of a cut", said: 4, code: { state: "none", same: true } },
  { agent: "atlas", branch: "feat/old-charts", title: "The old charts beside the new", next: "A slider between the two", said: 4, code: comes(2, 0), first: { reason: "changes-here", message: "the branch feat/old-charts has a commit here that macbook does not have. Push it or take it back, then the same click goes on" } },
  { agent: "lighthouse", branch: "fix/lamp-at-noon", title: "The lamp at noon", next: "It stays dark in summer", said: 4, code: comes(1, 1), refused: { reason: "checkout-in-use", message: "another session works in the checkout that takes this code. When it is done, the work can go on here" } },
  { agent: "fieldnotes", branch: "feat/walks-by-month", title: "The walks by month", next: "The birds of each walk", said: 4, code: comes(2, 0), refused: { reason: "both-went-on", message: "both machines went on with feat/walks-by-month: here it has 1 commit, which macbook does not have. This keeps what macbook has beside it, changes nothing else, and says how to join the two:\nkalfa agents continue feat-walks-by-month" }, afterClick: { reason: "both-went-on", message: `both machines went on with feat/walks-by-month: here it has 1 commit, which macbook does not have, and macbook has 2 commits that are not here.\nWhat macbook has is kept in this repository under refs/kalfa/there/feat/walks-by-month/macbook, for 30 days or until it is joined. This joins the two:\ngit -C ${codeOf(folder, "fieldnotes")} merge --no-ff --no-edit refs/kalfa/there/feat/walks-by-month/macbook` } },
].map((work) => ({ role: "worker", id: nameOf(work), ...work }));

/** What was edited by hand on macbook, with no Task: files on main, some commits, and a checkout whose code did not go out. */
const loose = [
  { agent: "harbor", branch: "main", minutes: 140, code: comes(0, 3, 1) },
  { agent: "atlas", branch: "try/coast-in-blue", minutes: 9 * 1440, code: comes(2, 0) },
  { agent: "slipway", branch: "main", code: { state: "held", why: "the secret scan stopped it: notes.md:3 (github)" } },
].map(({ agent, branch, minutes, code }) => ({ project: `github.com/acme/${agent}`, branch, folder: codeOf(folder, agent), from: { machine, synced: ago(4), said: ago(4) }, code: { ...code, ...(minutes && { made: ago(minutes) }) }, ...(minutes && { command: `kalfa sync pickup ${branch} --project github.com/acme/${agent}` }) }));

const file = join(folder, "elsewhere.json");
/** Which works are here by now, and which were refused once. */
const state = existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : { here: [], refused: [] };
const keep = () => writeFileSync(file, JSON.stringify(state));
const partsOf = (work) => works.filter((w) => w.partOf === work.id && !state.here.includes(w.id));

/** The session here that had a work before, and why it cannot take it back now. */
function sessionBefore({ before }) {
  if (!before) return {};
  const dir = checkoutOf(folder, sessions.find((s) => s.id === before));
  const live = JSON.parse(booster("list", "-json")).find((s) => s.dir === dir);
  if (!live) return {};
  const doing = { waiting: "asking", idle: "idle" }[live.status?.state] ?? "working";
  const session = { host: "booster", id: live.id, state: doing };
  if (doing === "idle") return { session };
  return { session, refused: doing === "asking" ? { reason: "asks", message: "the session here that had it asks you something" } : { reason: "at-work", message: "the session here that had it is at work. When its turn has ended, the work can go on in it" } };
}

/** Why nothing comes to this machine now. A secret here stops only what goes out. */
function shut() {
  const block = blockNow();
  if (!block || block.kind === "secret") return {};
  return { refused: { reason: block.kind === "old-kalfa" ? "old-kalfa" : "sync-blocked", message: `this machine does not take in what the others sent: ${block.reason}` } };
}

function itemOf(work) {
  const { id, agent, role, title, branch, next, partOf, said, there, code } = work;
  const refused = state.refused.includes(id) && work.afterClick ? work.afterClick : work.refused;
  return {
    id, project: `github.com/acme/${agent}`, agent, role, goal: title, doneWhen: "it works, and a test shows it", ...(code && { branch, code }), ...(next && { next }), ...(partOf && { partOf }), updated: ago(said), folder: codeOf(folder, agent),
    from: { machine, synced: ago(said), said: ago(said), inWork: !!there, ...(there && { session: { host: "booster", id: "there", machine, state: there } }) }, ...(refused && { refused }), ...sessionBefore(work), ...shut(),
  };
}

/** Starts the session of a work that came, with its Task. */
function starts(work, parent) {
  const { agent, role, title, branch, next } = work;
  state.here.push(work.id);
  const env = { ...process.env, ...(parent && { BOOSTER_SESSION_ID: parent, BOOSTER_SOCKET: join(folder, `run/booster-${instance}/core.sock`) }) };
  return startWorker(folder, { agent, role, title, branch, next, state: "working", does: "Reading the Task", tools: tools("docs/plan.md"), minutes: 0 }, parent, env);
}

const say = (doc) => console.log(JSON.stringify({ schema: 2, ...doc }));

async function goesOn(id) {
  const work = works.find((w) => w.id === id && !state.here.includes(id));
  await wait(work ? 4500 : 300);
  const refuse = (refused) => (say({ action: "continue", refused }), 1);
  if (!work) return refuse({ reason: "not-elsewhere", message: "nothing of this Task is on another machine" });
  const shown = shut().refused;
  const first = work.first ?? work.afterClick;
  if (!shown && first && !state.refused.includes(id)) {
    state.refused.push(id);
    keep();
    return refuse(first);
  }
  const { session, refused } = itemOf(work);
  if (refused) return refuse(refused);
  const { state: _, ...code } = work.code ?? {};
  const done = { action: "continue", task: id, project: `github.com/acme/${work.agent}`, agent: work.agent, role: work.role, from: machine, ...(work.code && { branch: work.branch }), ...(work.code?.state === "comes" && { code }), notes: [] };
  if (session) {
    state.here.push(id);
    changeTasks(folder, work.agent, (tasks) => delete tasks.find((t) => t.id === id).moved);
    booster("prompt", session.id, `kalfa worker: Task ${id} is back in this session, in this checkout: ${machine} had it since you last worked on it.`);
    keep();
    say({ ...done, how: "went-on", session });
    return 0;
  }
  const parts = partsOf(work);
  const started = starts(work);
  for (const part of parts) starts(part, started);
  keep();
  say({ ...done, how: "started", session: { host: "booster", id: started } });
  return 0;
}

const [id] = process.argv.slice(4).filter((arg, i, args) => !arg.startsWith("--") && args[i - 1] !== "--project");
if (id) process.exitCode = await goesOn(id);
else say({ syncs: true, machine: "desk", tasks: works.filter((w) => !state.here.includes(w.id)).map(itemOf), code: loose, problems: [] });
