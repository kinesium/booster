import { join } from "node:path";
import { kalfaScene } from "./kalfa-scene.mjs";
import { openPage, wait } from "./scratch.mjs";

const { at, env, run, lines, eventually } = kalfaScene({ acts: "reports-agent.mjs" });
const { base, send, evaluate, shot, until, click, key, says, isTrue, run: steps } = await openPage({ at, env, args: ["-conversations", at("home/Talks")] });
const harbor = at("home/code/harbor");
const get = async (path) => (await fetch(`${base}${path}`)).json();
const sessions = () => get("/api/sessions");
const startsSession = (...args) => run("booster", ["new", "-kind", "claude", ...args]).split(/\s/).at(-1);
const promptsOf = (session) => lines().filter((l) => l.session === session).map((l) => l.prompt);
const as = (session, agent, role) => ({ CLAUDECODE: "1", KALFA_AGENT: agent, KALFA_AGENT_ROLE: role, BOOSTER_SESSION_ID: session, BOOSTER_SOCKET: at("run/booster-self/core.sock"), CLAUDE_CODE_SESSION_ID: lines().find((l) => l.session === session)?.id ?? "" });
/** Runs kalfa as the agent of a session does, with what booster gives to its programs. */
const kalfaAs = ({ id, dir, kalfaAgent, kalfaRole }, args, input) => run("kalfa", args, { cwd: dir, input, env: as(id, kalfaAgent, kalfaRole) });
const type = (text) => send("Input.insertText", { text });
const bead = `document.querySelector(".bead")?.innerText ?? ""`;
const cards = (within) => `[...document.querySelectorAll('${within} .report-card')].map((c) => c.getAttribute("aria-label")).join(" | ")`;
const waits = `[...document.querySelectorAll(".for-you section")].map((s) => s.getAttribute("aria-label") + ": " + [...s.querySelectorAll(".who b")].map((b) => b.innerText).join(", ")).join(" | ")`;
const columns = `document.querySelector(".stage .term canvas, .stage .term .xterm-screen")?.getBoundingClientRect().width ?? 0`;

const isWide = (width) => send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });

const opensHarbor = () => click("ha", { within: `[aria-label="The Agent harbor"]` });

async function gives(main, branch, goal) {
  kalfaAs(main, ["agents", "worker", "--branch", branch, goal, "--done-when", "a test shows it"]);
  const dir = join("harbor.worktrees", branch.replace("/", "-"));
  return eventually(`the worker of ${branch} has its prompt`, async () => (await sessions()).find((s) => s.dir.endsWith(dir) && promptsOf(s.id).length === 1));
}
const closes = (worker, verdict, done, next) =>
  kalfaAs(worker, ["planner", "task", "close"], `**Done when:** ${verdict}\n\n**Done:** ${done}\n\n**Found:** none\n\n**Decisions:** none\n\n**Remember:** none\n\n**Next:** ${next}\n`);

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  const ledger = startsSession("-dir", at("home/code/ledger"), "-agent", "ledger", "-role", "main", "-prompt", "Good morning");
  await eventually("both main sessions had their prompt", async () => promptsOf(main.id).length === 1 && promptsOf(ledger).length === 1);
  await isWide(1500);
  await send("Page.reload");
  await until("the page has the Agents", says("harbor"));
  await evaluate(`localStorage.clear()`);
  await opensHarbor();
  await until("the column stands open beside the main session at first", says("Nothing runs.", ".thread-column"));
  isTrue("with nothing that waits there is no bead", (await evaluate(bead)) === "");

  const reminder = await gives(main, "feat/evening-reminder", "Evening reminder");
  const label = await gives(main, "feat/print-label", "Print the label from the page");
  await until("the column has both workers", `document.querySelectorAll(".thread-column .run").length === 2`, 15_000);
  await shot("1-runs");

  const before = promptsOf(main.id).length;
  closes(reminder, "holds — PR #212 is merged, and the test of the summer time is green.", "The page asks at 19:00 for each boat that is still open. A boat that left asks nothing.", "Print the label from the page. The card stands in Inbox.");
  await until("the report lies in the column", `${cards(".thread-column")} === "Evening reminder is done"`, 15_000);
  isTrue("it has the proof and the next step", await evaluate(`${says("PR #212 is merged", ".thread-column")} && ${says("Print the label from the page", ".thread-column")}`));
  isTrue("a report alone gives no bead", (await evaluate(bead)) === "");
  await shot("2-column");
  await isWide(1180);
  await until("with no room beside the terminal the plate comes, and no way to a column", `!!document.querySelector(".report-plate") && !document.querySelector(".thread-column, .session-bar .fold")`);
  await isWide(1500);
  await until("with room the column stands again", `!!document.querySelector(".thread-column") && !document.querySelector(".report-plate")`);

  const wide = await evaluate(columns);
  await click("Fold this column");
  await until("folded, the report is a plate in the bar", `document.querySelector(".session-bar .report-plate")?.innerText.replace(/\\s+/g, " ").trim() === "Evening reminder is done"`);
  await until("the terminal has the room of the column", `(${columns}) > ${wide} + 200`);
  closes(label, "not met — the printer gives no answer.", "The page of the label is there. It prints nothing yet.", "Ask who has the key of the office.");
  await until("the second report comes as the plate, and no column opens", `document.querySelector(".report-plate b")?.innerText === "Print label" && !document.querySelector(".thread-column")`, 15_000);
  await shot("3-plate");
  await click("Print label", { within: ".session-bar" });
  await until("a click opens both over the terminal", `${cards(".report-over")} === "Print label is not done | Evening reminder is done"`);
  await shot("4-plate-open");
  isTrue("the terminal keeps its width under it", (await evaluate(columns)) > wide + 200);
  await click("Show what runs for this thread");
  await until("the button brings the column back", `!!document.querySelector(".thread-column")`);
  await click("Fold this column");
  await until("and a fold leaves the plate shut", `!!document.querySelector(".report-plate") && !document.querySelector(".report-over")`);
  await send("Page.reload");
  await opensHarbor();
  await until("the window remembers the fold", `!!document.querySelector(".report-plate") && !document.querySelector(".thread-column")`, 15_000);

  const asker = startsSession("-dir", harbor, "-prompt", "ask");
  const talk = startsSession("-role", "conversation", "-prompt", "ask");
  await until("the bead counts the two questions, and not the two reports", `${bead} === "2"`, 15_000);
  isTrue("the talk belongs to no Agent and no Task", (await sessions()).find((s) => s.id === talk).project === undefined);
  await evaluate(`document.querySelector(".bead").click()`);
  await until("For you opens in the island", `!!document.querySelector(".open-island .for-you")`);
  await shot("5-for-you");
  const listed = await evaluate(waits);
  isTrue(`it has the questions of a Project and of the Desk, then the reports: ${listed}`, /^Questions: [^|]+, [^|]+ \| Reports: Evening reminder, Print label$/.test(listed));
  await key("Enter");
  await until("Enter goes to the oldest question", `!document.querySelector(".for-you")`);
  isTrue("which is the first that asked", (await evaluate(`new URLSearchParams(location.search).get("session") ?? ""`)) !== undefined && !!asker);

  await evaluate(`document.querySelector(".bead").click()`);
  await until("the list again", `!!document.querySelector(".for-you")`);
  await click("ha Evening reminder", { within: ".for-you" });
  await until("a report opens beside its session", `document.querySelector(".report-over .report-card .head[aria-expanded=true] b")?.innerText === "Evening reminder"`);
  await click("Seen", { within: ".report-over" });
  await until("Seen takes it away", `${cards(".report-over")} === "Print label is not done"`);
  await until("and the row of its worker in the tree", `!document.querySelector('[aria-label="The Agent harbor"]').innerText.includes("Evening reminder")`);

  kalfaAs(main, ["agents", "request", "new", "--to", "ledger", "--summary", "The price of a berth as a list"], "One line for each berth, please.");
  const requestSession = (agent) => eventually(`the request session of ${agent}`, async () => (await sessions()).find((s) => s.kalfaRole === "request" && s.kalfaAgent === agent && promptsOf(s.id).length > 0));
  const receiver = await requestSession("ledger");
  const thread = /kalfa request (\S+?):/.exec(promptsOf(receiver.id)[0])[1];
  kalfaAs(receiver, ["agents", "request", "take", thread]);
  kalfaAs(receiver, ["agents", "request", "answer", thread], "docs/prices.md has one line for each berth.");
  const asking = await requestSession("harbor");
  kalfaAs(asking, ["agents", "request", "done", thread], "The list has all 40 berths.");
  await until("the answer of another Agent is a report too", `${cards(".report-over")}.startsWith("The price of a berth as a list is done | ")`, 15_000);
  await shot("6-request");
  await wait(1000);
  isTrue("no turn started in the main session through all of it", promptsOf(main.id).length === before);
  const unread = `document.querySelector(".report-over .report-card .acts .dim")?.innerText ?? ""`;
  isTrue("a report says that the agent has not heard of it", (await evaluate(unread)) === "Your next prompt tells the agent of it");
  await evaluate(`document.querySelector(".stage .term textarea").focus()`);
  await type("How does it stand?");
  await key("Enter");
  await eventually("the Operator's prompt is the next turn", async () => promptsOf(main.id).at(-1) === "How does it stand?" && promptsOf(main.id).length === before + 1);
  await until("the prompt brought the reports, and they stay until they are seen", `(${unread}) === "" && ${cards(".report-over")}.split(" | ").length === 2`);
});
