import { spawnSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";

const note = (kind, text) => appendFileSync(`${process.env.HOME}/acts.log`, `${JSON.stringify({ kind, session: process.env.BOOSTER_SESSION_ID, ...text })}\n`);

function kalfa(id, args, input) {
  const { status, stdout, stderr } = spawnSync("kalfa", args, { input, encoding: "utf8", env: { ...process.env, CLAUDECODE: "1", CLAUDE_CODE_SESSION_ID: id } });
  note("kalfa", { args, status, says: `${stdout}${stderr}`.trim() });
  return { status, says: `${stdout}${stderr}`.trim() };
}

const closes = {
  done: [[], "holds — the test of the search finds every boat by its name.", ["See", "Write “Alba” in the search box."], ["Undo", "Take back the one commit. No stored data changed."]],
  stopped: [["--end", "stopped", "--reason", "payment"], "not met — the payment service costs 12 euro a month, and I recommend to take it."],
  design: [["--end", "design", "--page", "docs/search.md"], "not met — the form needs a yes before it is built."],
};

export function acts(prompt, id) {
  const card = /kalfa agents worker --note (\S+) --branch/.exec(prompt)?.[1];
  if (card) {
    note("start", { card });
    const { status, says } = kalfa(id, ["agents", "worker", "--note", card, "--branch", `feat/card-${card}`]);
    if (status !== 0) spawnSync("booster", ["card", "refused", "-reason", says.split("\n")[0], card]);
    return;
  }
  const task = /^kalfa worker: .*?--task (\S+?)[.\s]/s.exec(prompt)?.[1];
  if (!task) return note("other", { prompt });
  note("work", { task, prompt });
  const ends = readFileSync(`${process.env.HOME}/ends-as`, "utf8").trim();
  const [flags, answer, ...more] = closes[ends];
  const parts = [["Done when", answer], ["Done", "The search finds a boat by its name, and shows the berth where it lies tonight."], ["Found", "none"], ["Decisions", "- A boat that left shows its last berth, in grey. Alternative: it shows nothing\n- Only the office finds boats by name. Alternative: guests find them too"], ["Remember", "none"], ["Next", "none"], ...more];
  kalfa(id, ["planner", "task", "close", "--task", task, ...flags], parts.map(([name, text]) => `**${name}:** ${text}\n`).join("\n"));
}

export function sorts(args, stdin) {
  const { fresh } = JSON.parse(stdin);
  const isAsked = args.some((a) => a.includes('"kind":{"enum":["small"'));
  note("sort", { fresh, isAsked });
  const cards = fresh.map((c) => ({ id: c.id, title: `Card: ${c.notes[0].split(" ").slice(0, 4).join(" ")}`, goal: "The search finds a berth by the name of its boat.", doneWhen: "A test finds every boat of the test harbor by its name.", ...(c.autonomous && isAsked && { kind: "small" }) }));
  return JSON.stringify({ type: "result", subtype: "success", is_error: false, num_turns: 1, total_cost_usd: 0, result: "", structured_output: { cards, topics: [] } });
}
