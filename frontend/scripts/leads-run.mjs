import { mkdirSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { threadScene } from "./thread-scene.mjs";

if (/^(\/private)?(\/var)?\/tmp\//.test(resolve(process.argv[2] ?? ""))) throw new Error("kalfa's guard leaves the temporary folders free: take a folder outside them");

const { at, run, eventually, send, evaluate, shot, until, click, isTrue, steps, harbor, get, sessions, startsSession, promptsOf, kalfaAs, gives, closes, reportsIn } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h"] });

const slow = 40_000;
const atOnce = 10_000;
const column = reportsIn(".thread-column");
const branchOf = (s) => `document.querySelector('.atree [data-session="${s.id}"]')?.closest(".gbranch.led")`;
const now = async (s) => (await sessions()).find((o) => o.id === s.id);
const isPast = async (s) => !(await now(s)) && (await get("/api/past")).sessions.some((o) => o.id === s.id);
const taskOf = (id) => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: harbor })).tasks.find((t) => t.id === id);
const refused = (act) => {
  try {
    act();
  } catch (e) {
    return e.message;
  }
  return "";
};

/** What kalfa's hook says to a tool of Claude Code before it runs: the reason of a refusal, or "". */
function toolIn(session, event, tool, input) {
  const said = kalfaAs(session, ["setup", "hook", "claude", event], JSON.stringify({ hook_event_name: "PreToolUse", session_id: "s", cwd: session.dir, tool_name: tool, tool_input: input }));
  const { permissionDecision, permissionDecisionReason } = (said && JSON.parse(said).hookSpecificOutput) || {};
  return permissionDecision === "deny" ? permissionDecisionReason : "";
}
const writes = (session, path) => toolIn(session, "file.before", "Write", { file_path: path, content: "x" });
const shell = (session, command) => toolIn(session, "command.before", "Bash", { command });

function guard(main, worker) {
  const file = join(harbor, "pier.md");
  for (const [what, reason] of [
    ["a file change", writes(main, file)],
    ["a commit", shell(main, "git commit -m pier")],
    ["a merge", shell(main, "gh pr merge 12 --merge")],
    ["a push", shell(main, "git push origin main")],
  ]) {
    isTrue(`${what} is refused in a thread, with the way to a worker`, reason.includes("kalfa agents worker"));
  }
  isTrue("the same is free in a worker", [writes(worker, join(worker.dir, "pier.md")), shell(worker, "git commit -m pier"), shell(worker, "gh pr merge 12 --merge")].every((r) => r === ""));
  mkdirSync(at("home/.claude/plans"), { recursive: true });
  isTrue("a plan draft is free in a thread", writes(main, at("home/.claude/plans/pier.md")) === "");
  isTrue("so is what only reads", ["git log --grep merge", "git fetch origin", "git diff"].every((c) => shell(main, c) === ""));
  const note = `kalfa planner note add --title "Paint the pier" --goal "The pier is green." --done-when "A picture shows it." --kind small`;
  isTrue("and a card", shell(main, note) === "" && /[0-9a-f]{8}/.test(kalfaAs(main, ["planner", "note", "add", "--title", "Paint the pier", "--goal", "The pier is green.", "--done-when", "A picture shows it.", "--kind", "small"])));
  const fact = ["memory", "add", "--type", "fact", "--layer", "project", "--summary", "The pier is green", "--id", "pier-is-green"];
  isTrue("and a Memory record", shell(main, `kalfa ${fact.slice(0, 6).join(" ")} --summary "The pier is green" --id pier-is-green`) === "" && kalfaAs(main, fact, "").includes("pier-is-green"));
}

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", `!!document.querySelector('[aria-label="The Agent harbor"]')`);
  const id = startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning");
  const main = { id, dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the thread has its first words", async () => promptsOf(id).length === 1);
  await click("ha", { within: `[aria-label="The Agent harbor"]` });

  const lead = await gives(main, "feat/new-pier", "The new pier");
  guard(main, lead);
  const turns = promptsOf(id).length;
  await until("the worker has its row", `!!document.querySelector('.atree [data-session="${lead.id}"]')`, slow);
  isTrue("a worker with no part is one row among the others", !(await evaluate(`!!${branchOf(lead)}`)));

  run("booster", ["prompt", lead.id, `does: printf 'What: the cost.' | kalfa agents request new --to ledger --summary "What does the pier cost"`]);
  await eventually("the worker sent a request", async () => taskOf("feat-new-pier").parts?.some((p) => p.kind === "thread"), slow);
  const sentAt = Date.now();
  const sinceSent = () => `${((Date.now() - sentAt) / 1000).toFixed(1)} s after the request`;
  await until("the worker leads at once, while its turn goes on", `!!${branchOf(lead)}?.querySelector(".gr.lead .kind.orchestrator")`, atOnce);
  isTrue(`its row leads, ${sinceSent()}`, (await now(lead)).status.state === "working");
  writeFileSync(at("home/turn-ends"), "");
  await until("the row of the sender says for whom it waits", `${branchOf(lead)}?.innerText.includes("waits for ledger")`, atOnce);
  isTrue(`it waits for ledger, ${sinceSent()}`, true);
  await shot("0-sent");

  const part = await gives(lead, "feat/pier-lamps", "The lamps of the pier");
  isTrue("its Task names both parts", taskOf("feat-new-pier").parts?.map((p) => p.kind).join() === "thread,task");
  await until("the worker leads: its part stands below it, and its mark is that of an orchestrator", `!!${branchOf(lead)}?.querySelector('[data-session="${part.id}"]') && !!${branchOf(lead)}.querySelector(".gr.lead .kind.orchestrator")`, slow);
  isTrue("the request that it sent has no line there", !(await evaluate(`${branchOf(lead)}.innerText`)).includes("What does the pier cost"));
  isTrue("it is the session that it was", (await now(lead)).kalfaRole === "worker" && (await now(lead)).dir === lead.dir);
  await shot("1-leads");
  isTrue("a part starts no part", refused(() => kalfaAs(part, ["agents", "worker", "--branch", "feat/lamp-glass", "The glass", "--done-when", "it is there"])) !== "");

  closes(part, "holds — 14 lamps.", "The pier has 14 lamps.", "none");
  await eventually("the result of the part is a prompt of the worker that leads", async () => promptsOf(lead.id).some((p) => p.includes("feat-pier-lamps")), slow);
  isTrue("the thread got no turn and no report from it", promptsOf(id).length === turns && !(await evaluate(column)).includes("lamps"));
  isTrue("the part lives while the whole goes on", !!(await now(part)));

  closes(lead, "holds — the pier is there.", "The pier has its lamps.", "none");
  await until("the report of the whole lies beside the thread, and no other", `(${column}) === "New pier is done"`, slow);
  isTrue("it started no turn there", promptsOf(id).length === turns);
  await shot("2-one-report");
  await click("Seen", { within: ".thread-column .report-card" });
  await eventually("Seen ends the whole and its part, and both are in Past", async () => (await isPast(lead)) && (await isPast(part)), slow);
});
process.exit();
