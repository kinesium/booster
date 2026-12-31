import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { wait } from "./scratch.mjs";
import { threadScene } from "./thread-scene.mjs";

const rest = 12;
const { at, run, eventually, send, evaluate, shot, until, click, key, says, isTrue, steps, startsOwners, harbor, get, post, sessions, startsSession, promptsOf, runAs, kalfaAs, gives, closes, hasAgent, reportsIn } = await threadScene({ args: ["-rest-after", `${rest}s`, "-kalfa-places", "-sort-after", "1h"] });

const slow = 40_000;
const booster = readFileSync(at("bin/booster"), "utf8");
writeFileSync(at("bin/booster"), booster.replace("#!/bin/bash\n", `#!/bin/bash\n[ "$1" = close ] && echo "$*" >> "${at("home/closes")}"\n`));
const wordsOfKalfa = () => (existsSync(at("home/closes")) ? readFileSync(at("home/closes"), "utf8").trim().split("\n") : []);

const rowOf = (s) => `document.querySelector('.atree [data-session="${s.id}"]')`;
const now = async (s) => (await sessions()).find((o) => o.id === s.id);
const past = async (s) => (await get("/api/past")).sessions.find((o) => o.id === s.id);
const sees = async (what, expression) => isTrue(what, !!(await until(what, expression, slow)));
const hasRow = (what, s) => sees(what, `!!${rowOf(s)}`);
const hasNone = (what, s) => sees(what, `!${rowOf(s)}`);
async function isNow(state, s) {
  await eventually(`the agent is ${state}`, async () => {
    const { status, waiting } = (await now(s)) ?? {};
    return status?.state === state && !waiting;
  }, slow);
}
const hasKeys = async (what) => {
  await sees(what, `!!document.activeElement.closest(".stage .term")?.offsetParent`);
  await wait(500);
};
const report = (name) => `[...document.querySelectorAll(".thread-column .report-card")].find((c) => c.querySelector("b").innerText === ${JSON.stringify(name)})`;
const onHarbor = () => click("ha", { within: `[aria-label="The Agent harbor"]` });

async function answers(what, s, prompt) {
  run("booster", ["prompt", s.id, prompt]);
  await eventually(what, async () => promptsOf(s.id).at(-1) === prompt, slow);
  isTrue(what, true);
}
async function opens(name) {
  await until(`the report on ${name}`, `!!${report(name)}`, slow);
  await evaluate(`${report(name)}.querySelector(".head").getAttribute("aria-expanded") === "true" || ${report(name)}.querySelector(".head").click()`);
  await until("it is open", `!!${report(name)}.querySelector(".acts")`);
}
async function seen(name) {
  await opens(name);
  await evaluate(`${report(name)}.querySelector(".acts .act").click()`);
  await until(`Seen takes the report on ${name} away`, `!${report(name)}`, slow);
}
async function isInPast(what, s) {
  await eventually(what, async () => !(await now(s)) && !!(await past(s)), slow);
  isTrue(what, true);
}
const lets = (prompt, go) => {
  rmSync(at("home/turn-ends"), { force: true });
  run("booster", ["prompt", go.id, prompt]);
};
const refresh = () => get("/api/agents?refresh=1");

async function closedTasks(main) {
  const [holds, unmet] = [await gives(main, "feat/evening-reminder", "Evening reminder"), await gives(main, "feat/print-label", "Print the label")];
  await hasRow("the worker of a Task has a row", holds);
  await hasRow("and the other one too", unmet);
  await shot("1-rows");

  closes(holds, "holds — the test of the summer time is green.", "The page asks at 19:00.", "none");
  await hasNone("a Task that holds takes its row away at the close", holds);
  closes(unmet, "not met — the printer gives no answer.", "The page of the label is there.", "none");
  await sees("the island says that the other one is not done", says("is not done", ".told"));
  await hasNone("a Task that is not met takes its row away too", unmet);
  await until("both have a report", `${reportsIn(".thread-column")} === "Print label is not done | Evening reminder is done"`, slow);
  isTrue("the sessions live, and booster knows that their work is over", (await Promise.all([holds, unmet].map(now))).every((s) => s?.over?.task));
  const signOf = (goal) => `[...document.querySelectorAll(".activity-tool .happening")].find((l) => l.dataset.key.startsWith("task ") && l.querySelector("b").innerText === ${JSON.stringify(goal)})?.dataset.sign`;
  await sees("Activity has the check for the Task that holds", `${signOf("Evening reminder")} === "done"`);
  await sees("and the cross for the one that is not met", `${signOf("Print the label")} === "unmet"`);
  await shot("2-no-rows");
  await answers("the session of a Task that holds answers a prompt before Seen", holds, "Which test is it?");
  await answers("and so does that of a Task that is not met", unmet, "Which printer is it?");
  await hasNone("a turn that ended leaves no row", unmet);

  lets("work", unmet);
  await isNow("working", unmet);
  await hasRow("a session whose agent works again has its row again", unmet);
  await shot("3-works-again");
  writeFileSync(at("home/turn-ends"), "");
  await hasNone("and loses it with the end of the turn", unmet);
  lets("ask", unmet);
  await isNow("waiting", unmet);
  await hasRow("one whose agent asks has its row again", unmet);
  await opens("Print label");
  await until("the report has the way to its session", `!!${report("Print label")}.querySelector(".act.quiet")`);
  await evaluate(`${report("Print label")}.querySelector(".act.quiet").focus()`);
  await key("Enter");
  await sees("the way in the report shows the session, by the keys", `${rowOf(unmet)}?.getAttribute("aria-current") === "true"`);
  await hasKeys("which has the keys");
  await key("Enter");
  await hasNone("once it has its answer the row goes", unmet);

  await send("Input.insertText", { text: "Ask the office" });
  await wait(1000);
  await onHarbor();
  await until("the main session is on the screen again", `!!document.querySelector(".thread-column")`, slow);
  await seen("Print label");
  await eventually("an unsent text holds the end", async () => !!(await now(unmet))?.over?.holds, slow);
  await hasRow("and the session has its row, since that needs the Operator", unmet);
  await wait(3000);
  isTrue("it still lives after its report is gone", !!(await now(unmet)));
  await shot("4-unsent-text");
  await evaluate(`${rowOf(unmet)}.click()`);
  await until("the session is on the screen", `${rowOf(unmet)}?.getAttribute("aria-current") === "true"`);
  await hasKeys("which has the keys");
  await key("Enter");
  await eventually("the unsent text was not lost", async () => promptsOf(unmet.id).at(-1) === "Ask the office", slow);
  await onHarbor();
  await isInPast("with the text sent, and the Operator gone from it, the session ends and is in Past", unmet);

  await seen("Evening reminder");
  await isInPast("Seen ends the session of a Task that holds, which is in Past", holds);
  isTrue("its worktree is still there", existsSync(holds.dir) && existsSync(unmet.dir));
  await evaluate(`document.querySelector('[title^="Show the recent past sessions"]').click()`);
  await until("it is under its Agent as a past session", `!!document.querySelector('[data-card="p:${holds.id}"]')`, slow);
  await evaluate(`document.querySelector('[data-card="p:${holds.id}"]').click()`);
  await click("Bring it back", { within: ".past-session" });
  await eventually("Bring it back starts it", async () => (await now(holds))?.kalfaRole === "worker", slow);
  isTrue("Bring it back starts it, as the worker that it was", (await now(holds)).startedBy === main.id);
  await onHarbor();
  await evaluate(`document.querySelector('[title^="Hide the recent past sessions"]')?.click()`);
}

async function wholeWithParts(main) {
  kalfaAs(main, ["agents", "orchestrator", "--name", "new-pier", "The new pier", "--done-when", "all parts are there"]);
  const whole = await eventually("the orchestrator has its prompt", async () => (await sessions()).find((s) => s.kalfaRole === "orchestrator" && promptsOf(s.id).length > 0), slow);
  const [part, open] = [await gives(whole, "feat/pier-planks", "The planks"), await gives(whole, "feat/pier-rail", "The rail")];
  await hasRow("a part of an orchestrator has its row", part);
  closes(part, "holds — the planks are there.", "40 planks.", "none");
  await hasNone("a part loses its row at its close", part);
  await eventually("its result is a prompt of the orchestrator", async () => promptsOf(whole.id).some((p) => p.includes("feat-pier-planks")), slow);
  await answers("the part answers while the whole goes on", part, "Which wood is it?");
  closes(whole, "not met — the rail is not there.", "The planks are there.", "none");
  await hasNone("the orchestrator loses its row at its close", whole);
  isTrue("the part lives until the whole ends", !!(await now(part)) && !!(await now(whole)));
  await seen("New pier");
  await isInPast("the orchestrator ends with its report", whole);
  await isInPast("and the part with it", part);
  isTrue("a part whose own Task is open goes on", !!(await now(open)));
  await hasRow("with its row", open);
}

async function asleep(main) {
  const s = await gives(main, "feat/count-boats", "Count the boats");
  closes(s, "holds — 12 boats.", "The page counts them.", "none");
  const { over } = await eventually("a session whose work is over sleeps after its rest", async () => ((await now(s))?.stopped?.asleep ? now(s) : undefined), slow);
  await hasNone("one that sleeps has no row", s);
  await answers("a prompt wakes it", s, "And the canoes?");
  const awake = await now(s);
  isTrue("with its Agent, its role and its Task", awake.kalfaAgent === "harbor" && awake.kalfaRole === "worker" && awake.over?.task === over.task && !awake.stopped);
  await seen("Count boats");
  await isInPast("it ends with its report", s);
}

async function noReport(main) {
  const s = await gives(main, "feat/no-report", "Paint the fence");
  run("kalfa", ["planner", "task", "close"], { cwd: s.dir, input: "**Done when:** holds — it is green.\n\n**Done:** The fence is green.\n\n**Found:** none\n\n**Decisions:** none\n\n**Remember:** none\n\n**Next:** none\n" });
  await refresh();
  await hasNone("a close that booster hears of from kalfa's list alone takes the row away", s);
  isTrue("there is no report on it", !(await evaluate(`!!${report("No report")}`)));
  await isInPast("with no report the session ends after its rest", s);
}

async function requests(main) {
  kalfaAs(main, ["agents", "request", "new", "--to", "ledger", "--summary", "The price of a berth"], "One line for each berth.");
  const onThread = (agent, but = "") => eventually(`the request session of ${agent}`, async () => (await sessions()).find((s) => s.id !== but && s.kalfaRole === "request" && s.kalfaAgent === agent && promptsOf(s.id).length > 0), slow);
  const receiver = await onThread("ledger");
  const thread = /kalfa request (\S+?):/.exec(promptsOf(receiver.id)[0])[1];
  kalfaAs(receiver, ["agents", "request", "take", thread]);
  kalfaAs(receiver, ["agents", "request", "answer", thread], "docs/prices.md has one line for each berth.");
  const asker = await onThread("harbor");
  kalfaAs(asker, ["agents", "request", "done", thread], "The list has all 40 berths.");
  await until("the end of the request is a report", `!!${report("The price of a berth")}`, slow);
  const endedByKalfa = (s) => wordsOfKalfa().includes(`close -idle ${s.id}`);
  for (const s of [receiver, asker]) await eventually("the work of both request sessions is over", async () => ((await now(s)) ?? s).over?.thread === thread || endedByKalfa(s), slow);
  await hasNone("the request session has no row", asker);
  await seen("The price of a berth");
  await isInPast("the request session of the one that asked ends with the report", asker);
  await isInPast("and so does that of the other Agent", receiver);

  kalfaAs(main, ["agents", "request", "new", "--to", "ledger", "--summary", "The price of a rope"], "One line, please.");
  const left = await onThread("ledger", receiver.id);
  const dropped = /kalfa request (\S+?):/.exec(promptsOf(left.id)[0])[1];
  kalfaAs(main, ["agents", "request", "drop", dropped, "not", "needed"]);
  await refresh();
  await isInPast("the session on a thread that was dropped ends after its rest", left);
}

async function cards(main) {
  const writes = (text) => post("/api/cards", { project: "harbor", text });
  const cardNow = (card) => get(`/api/cards/${card.id}`);
  const ownerOf = (card) =>
    eventually("the card has an owner at work", async () => {
      const at = await cardNow(card);
      const owner = at.column === "work" && at.work.session && (await now({ id: at.work.session }));
      return owner && promptsOf(owner.id).length > 0 && owner;
    }, slow);
  const shaped = async (title, goal) => {
    const card = await writes(goal);
    runAs(main, "booster", ["card", "shape", "-title", title, "-goal", goal, "-done-when", "A test shows it.", "-kind", "small", card.id]);
    return card;
  };
  const lamp = await shaped("A lamp for the pier", "The pier has light at night.");
  await post(`/api/cards/${lamp.id}/place`, { column: "ready" });
  const owner = await ownerOf(lamp);
  closes(owner, "holds — the lamp is on.", "The pier has a lamp.", "none");
  await hasNone("the owner of a card loses its row at the close", owner);
  await until("its report", `!!${report("A lamp for the pier")}`, slow);
  await eventually("the card asks for the Operator's yes", async () => (await cardNow(lamp)).work?.result ?? (await cardNow(lamp)).result, slow);
  await post(`/api/cards/${lamp.id}/close`, { how: "accepted" });
  await sees("a yes on the Board takes the report away", `!${report("A lamp for the pier")}`);
  await isInPast("and ends the session", owner);

  const next = await shaped("Oil the gate", "The gate makes no noise.");
  const s = await gives(main, "feat/look-at-gate", "Look at the gate");
  closes(s, "holds — it squeaks.", "The gate squeaks.", "Oil the gate.", { flags: ["--next-card", next.id] });
  await until("the report offers its next card", `!!${report("Look at gate")}`, slow);
  await click("Start", { within: ".thread-column .next" });
  await ownerOf(next);
  await sees("the report goes once its last next card has begun", `!${report("Look at gate")}`);
  await isInPast("and its session ends", s);
}

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the main session had its prompt", async () => promptsOf(main.id).length === 1, slow);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", hasAgent("harbor"), slow);
  await onHarbor();
  const faults = [];
  for (const part of [closedTasks, wholeWithParts, asleep, noReport, requests, ...(startsOwners ? [cards] : [])]) {
    console.log(`\n${part.name}`);
    await onHarbor();
    await part(main).catch((e) => faults.push(`${part.name}: ${e.message}`));
  }
  if (faults.length) throw new Error(faults.join("\n\n"));
  const words = wordsOfKalfa();
  const knows = words.some((l) => l.includes("-until-seen"));
  isTrue(knows ? "kalfa said the end of each Task and request in the new form" : `this kalfa has not the new form, and booster worked the ends out: ${words.length} calls of the old one`, !knows || ["feat-evening-reminder", "feat-print-label", "new-pier", "feat-pier-planks"].every((t) => words.some((l) => l.startsWith(`close -idle -until-seen -finished ${t} `))) && words.some((l) => l.startsWith("close -idle -until-seen -request ")));
});
process.exit();
