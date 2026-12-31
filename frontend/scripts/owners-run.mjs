import { join } from "node:path";
import { wait } from "./scratch.mjs";
import { threadScene } from "./thread-scene.mjs";

const { at, run, eventually, send, evaluate, shot, until, click, says, isTrue, steps, startCore, stopCore, holdsNewSessions, isHeld, startsOwners, harbor, get, post, sessions, startsSession, promptsOf, runAs, kalfaAs, gives, closes, hasAgent, reportsIn } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h"] });

const writes = (text) => post("/api/cards", { project: "harbor", text });
const toReady = (card) => post(`/api/cards/${card.id}/place`, { column: "ready" });
const cardNow = (card) => get(`/api/cards/${card.id}`);
const shapes = (session, card, ...flags) => runAs(session, "booster", ["card", "shape", ...flags, card.id]);
const tasks = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: harbor })).tasks;
const tasksOf = (branch) => tasks().filter((t) => t.id.startsWith(branch.replace("/", "-")));
const sessionsOf = async (task) => (await sessions()).filter((s) => s.dir.endsWith(join("harbor.worktrees", task)) || s.id === tasks().find((t) => t.id === task)?.session?.id);

const ownerOf = (card, what) =>
  eventually(`${what} has an owner at work`, async () => {
    const now = await cardNow(card);
    const owner = now.column === "work" && now.work.session && (await sessions()).find((s) => s.id === now.work.session);
    return owner && promptsOf(owner.id).length > 0 && { ...owner, task: now.task.id };
  }, 40_000);

const longName = "Print a larger label that can still be read from a boat which lies at the far end of the pier";
const showsEachStart = (within) => `(() => {
  const card = document.querySelector("${within} .report-card"), next = card.querySelector(".next"), twin = next.cloneNode(true);
  next.after(twin);
  const { right } = card.getBoundingClientRect();
  const shown = [next, twin].every((n) => n.querySelector(".act").getBoundingClientRect().right <= right && n.querySelector("span").getBoundingClientRect().width > 90);
  twin.remove();
  return shown;
})()`;

async function startsNext(name) {
  await click("ha", { within: `[aria-label="The Agent harbor"]` });
  await until(`a report offers “${name}”`, says(`${name} Start`, ".thread-column .next"), 15_000);
  await click("Start", { within: ".thread-column .next" });
}

async function goesToTheMainSession(main) {
  const card = await writes("paint the gate of the old pier");
  const before = promptsOf(main.id).length;
  await toReady(card);
  await eventually("a kalfa with no direct start: the main session gets the card as a prompt", async () => promptsOf(main.id).length === before + 1 && promptsOf(main.id).at(-1).includes(card.id));
  isTrue("the card is given to the main session, as before", await eventually("the core knows that the session took it", async () => (await cardNow(card)).start?.state === "given"));
  const report = await gives(main, "feat/evening-reminder", "Evening reminder");
  closes(report, "holds — the test is green.", "The page asks at 19:00.", "Paint the fence.");
  await until("a report shows its next step as text, with no Start", `${says("Paint the fence.", ".thread-column")} && !document.querySelector(".report-card .next")`, 15_000);
}

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the main session had its prompt", async () => promptsOf(main.id).length === 1);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", hasAgent("harbor"));
  await click("ha", { within: `[aria-label="The Agent harbor"]` });
  await get("/api/agents?refresh=1");
  if (!startsOwners) return goesToTheMainSession(main);

  const next = await writes("the label of a berth is too small");
  shapes(main, next, "-title", "Print a larger label", "-goal", "The label can be read from a boat.", "-done-when", "A test measures it.", "-kind", "small");
  const reminder = await gives(main, "feat/evening-reminder", "Evening reminder");
  const turns = promptsOf(main.id).length;
  closes(reminder, "holds — the test of the summer time is green.", "The page asks at 19:00 for each boat that is still open.", "Print a larger label.", { parts: "\n**Not checked:** The change of the clock on a real phone.\n", flags: ["--next-card", next.id] });
  const report = `${reportsIn(".thread-column")} === "Evening reminder is done"`;
  await until("the report lies in the column", report, 15_000);
  await until("it says what nobody checked, and its next card by its name with Start", `${says("The change of the clock on a real phone.", ".thread-column")} && ${says("Print a larger label Start", ".thread-column .next")}`);
  isTrue("nothing started by itself", (await cardNow(next)).column === "inbox");
  shapes(main, next, "-title", longName);
  await until("the report has the new name of its next card", says(longName, ".thread-column .next"), 15_000);
  isTrue("a long name leaves Start in view, also with two next cards", await evaluate(showsEachStart(".thread-column")));
  await send("Emulation.setDeviceMetricsOverride", { width: 1180, height: 900, deviceScaleFactor: 1, mobile: false });
  await until("the report is a plate", `!!document.querySelector(".report-plate")`);
  await evaluate(`document.querySelector(".report-over") || document.querySelector(".report-plate").click()`);
  await until("the plate is open", says(longName, ".report-over .next"));
  isTrue("and so it does in the plate", await evaluate(showsEachStart(".report-over")));
  await shot("0-long-name");
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  shapes(main, next, "-title", "Print a larger label");
  await until("the report has the first name again", says("Print a larger label Start", ".thread-column .next"), 15_000);
  await shot("1-report");
  holdsNewSessions(true);
  await click("Start", { within: ".thread-column .next" });
  await until("the report says that its owner starts", says("Its owner starts", ".thread-column .next"), 15_000);
  await shot("2-starts");
  holdsNewSessions(false);
  const label = await ownerOf(next, "the card of the report");
  isTrue("its owner is a worker on a branch with the words of the title, tied to its Task", label.kalfaRole === "worker" && label.task === "fix-print-a-larger-label" && label.id !== main.id);
  await until("the report goes once its next card has begun", `!(${report})`, 15_000);
  const starterOf = (task) => tasks().find((t) => t.id === task).starter?.id;
  isTrue("its own report comes back to the session of the report", starterOf(label.task) === main.id);

  const raw = await writes("maria from the office says the gate squeaks");
  await click("Board");
  await until("the group of the new cards", `!!document.querySelector('.board-group[aria-label="New"] [data-key]')`);
  await evaluate(`document.querySelector('.board-group.open[aria-label="New"]') || document.querySelector('.board-group[aria-label="New"] [data-key]').click()`);
  await until("the raw card on the Board", `!!document.querySelector('[data-card="${raw.id}"]')`);
  await evaluate(`document.querySelector('[data-card="${raw.id}"] .board-name').click()`);
  await click("Move to Ready", { within: ".board-sheet" });
  const gate = await ownerOf(raw, "the card that was moved to Ready");
  isTrue("a raw card starts too, and its branch has no word of the Operator", gate.task === `feat-card-${raw.id}`);
  isTrue("its first prompt says how it waits for other work", promptsOf(gate.id)[0].includes("booster card wait -for"));
  isTrue("and asks for a title, which the owner of a card with one is not asked for", promptsOf(gate.id)[0].includes('booster card shape -title "<what it is>"') && !promptsOf(label.id)[0].includes("-title"));
  isTrue("its report is for the Agent's main session", starterOf(gate.task) === "main" || starterOf(gate.task) === main.id);

  const second = await writes("the gate opens to the wrong side");
  shapes(main, second, "-title", "Turn the gate around");
  await toReady(second);
  const turner = await ownerOf(second, "the second card of the gate");
  runAs(turner, "booster", ["card", "wait", "-for", raw.id, "-reason", "both change the gate", second.id]);
  let refusal = "";
  try {
    runAs(gate, "booster", ["card", "wait", "-for", second.id, "-reason", "both change the gate", raw.id]);
  } catch (e) {
    refusal = e.message;
  }
  isTrue("two owners never wait for each other", refusal.includes("waits for"));
  const waiting = await cardNow(second);
  isTrue("the card stands in In work and names the other one and why", waiting.column === "work" && waiting.work.waits.for === raw.id && waiting.work.waits.reason === "both change the gate");
  await until("the Board says it too", says("Waits for “maria from the office", `[data-card="${second.id}"]`));
  await shot("3-waits");
  const told = promptsOf(turner.id).length;
  await wait(1500);
  isTrue("its session is left alone meanwhile", promptsOf(turner.id).length === told);
  shapes(gate, raw, "-title", "Oil the hinge of the gate", "-goal", "The gate makes no noise.", "-done-when", "Nobody hears it from the office.");
  await until("the tree calls its work by the title", `document.querySelector('.atree [data-session="${gate.id}"]')?.innerText.includes("Oil the hinge")`, 15_000);
  kalfaAs(gate, ["planner", "task", "update", "--task", gate.task, "--goal", "The gate makes no noise.", "--done-when", "Nobody hears it from the office."]);
  closes(gate, "holds — the gate is quiet.", "The gate has oil.", "none");
  await eventually("the owner that waits is woken with a prompt", async () => promptsOf(turner.id).length === told + 1 && promptsOf(turner.id).at(-1).includes(raw.id), 30_000);
  await eventually("and its card waits no more", async () => !(await cardNow(second)).work.waits);
  await click("ha", { within: `[aria-label="The Agent harbor"]` });
  await until("its report has the title too", `${reportsIn(".thread-column")}.includes("Oil the hinge of the gate is done")`, 15_000);

  const several = await writes("a list of the berths, on the page and in the mail");
  shapes(main, several, "-title", "A list of the berths", "-owner", "orchestrator");
  await toReady(several);
  const holder = await ownerOf(several, "the card with several parts");
  isTrue("a card with several parts gets an orchestrator", holder.kalfaRole === "orchestrator" && holder.task === "a-list-of-the-berths");

  const cut = await writes("a lamp for the pier");
  shapes(main, cut, "-title", "A lamp for the pier", "-goal", "The pier has light at night.", "-done-when", "A test turns it on.", "-kind", "screen");
  const lights = await gives(main, "feat/count-the-lamps", "Count the lamps");
  closes(lights, "holds — there are none.", "The pier has no lamp.", "A lamp for the pier.", { flags: ["--next-card", cut.id] });
  holdsNewSessions(true);
  await startsNext("A lamp for the pier");
  await eventually("the start stands in its middle: the Task is there, and no session", async () => isHeld() && tasksOf("feat/a-lamp-for-the-pier").length === 1, 30_000);
  await click("Board");
  await until("the Board says that its owner starts", says("Its owner starts", `[data-card="${cut.id}"]`), 15_000);
  await stopCore();
  holdsNewSessions(false);
  await startCore();
  const lamp = await ownerOf(cut, "the card whose start was cut off");
  await wait(2000);
  isTrue("a core that stops in the middle of a start gives one Task and one session", tasksOf("feat/a-lamp-for-the-pier").length === 1 && (await sessionsOf(lamp.task)).length === 1 && promptsOf(lamp.id).length === 1);
  isTrue("its report still comes back to the session of the report", starterOf(lamp.task) === main.id);

  isTrue("no turn began in the main session through all of it, and no second one was opened", promptsOf(main.id).length === turns && (await sessions()).filter((s) => s.kalfaRole === "main").length <= 1);
});
process.exit();
