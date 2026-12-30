/** Starts a session of the demonstration: demo.mjs those that are there at first, and a stand-in agent (demo-agent.mjs) a worker of its own. */
import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { closedFor, talkOf, taskOf } from "./demo-world.mjs";

export const codeOf = (folder, project) => join(folder, "home/code", project);
export const checkoutOf = (folder, { agent, branch }) => (branch ? join(codeOf(folder, `${agent}.worktrees`), branch.replace("/", "-")) : codeOf(folder, agent));

/** Starts it as the session that env names would, gives its stand-in the talk that it shows, and answers with its id. */
export function startSession(folder, session, env) {
  const isTalk = session.role === "conversation";
  const place = isTalk ? ["-prompt", talkOf(session)[0].text] : ["-dir", checkoutOf(folder, session)];
  const agent = session.role ? [...(isTalk ? [] : ["-agent", session.agent]), "-role", session.role] : [];
  const said = execFileSync(join(folder, "bin/booster"), ["new", "-kind", "claude", ...place, ...agent], { env, encoding: "utf8", stdio: ["ignore", "pipe", "inherit"] });
  const id = said.trim().split(/\s/).at(-1);
  mkdirSync(join(folder, "talks"), { recursive: true });
  writeFileSync(join(folder, "talks", id), JSON.stringify({ title: session.title, state: session.state, does: session.does, tools: session.tools, later: session.later, lines: talkOf(session) }));
  return id;
}

/** Changes what kalfa says of an Agent's Tasks from now on. */
export function changeTasks(folder, agent, change) {
  const file = join(folder, "kalfa", agent, "planner-task-list.json");
  const answer = JSON.parse(readFileSync(file, "utf8"));
  change(answer.tasks);
  writeFileSync(file, JSON.stringify(answer));
}

/** Starts a worker as `kalfa agents worker` does: with a checkout of its own, and with a Task that kalfa names from then on. An orchestrator has no branch, and its Task names its session. */
export function startWorker(folder, worker, parent, env = process.env) {
  const names = (id) => changeTasks(folder, worker.agent, (tasks) => tasks.push(taskOf({ ...worker, id, parent }, (id) => ({ host: "booster", id }))));
  if (worker.branch) {
    execFileSync("git", ["worktree", "add", "-q", "-b", worker.branch, checkoutOf(folder, worker)], { cwd: codeOf(folder, worker.agent), stdio: "ignore" });
    names();
  }
  const id = startSession(folder, worker, env);
  if (!worker.branch) names(id);
  return id;
}

/** Says that the result of a Task waits for the main session of its Agent, as kalfa does. */
export const resultWaits = (folder, agent, task, line, env = process.env) => execFileSync(join(folder, "bin/booster"), ["result", "-agent", agent, `Task ${task} closed, ${line}`], { env, stdio: "ignore" });

/** Closes the Task of the worker in that checkout with what came of it, as `kalfa planner task close` does. */
export function closeTask(folder, checkout, text) {
  const [, agent, id] = /([^/]+)\.worktrees\/([^/]+)$/.exec(checkout) ?? [];
  if (!agent) return;
  const [done, proof] = text.split(/(?=PR #)/);
  const close = [{ name: "Done", text: done.trim() }, { name: "Done when", text: `holds — ${proof ?? "a test shows it"}` }];
  writeFileSync(join(folder, "kalfa", `planner-task-show-${id}.json`), JSON.stringify({ schema: 1, task: { close } }));
  let goal = "";
  changeTasks(folder, agent, (tasks) => (goal = Object.assign(tasks.find((t) => t.id === id) ?? {}, closedFor(0)).goal));
  resultWaits(folder, agent, id, `Done when holds: ${goal}`);
}
