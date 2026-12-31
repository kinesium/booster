import { wait } from "./scratch.mjs";
import { threadScene } from "./thread-scene.mjs";

const { at, run, eventually, send, evaluate, shot, until, click, key, says, isTrue, steps, startCore, stopCore, startsOwners, harbor, get, post, sessions, startsSession, promptsOf, runAs, kalfaAs, gives, closes, reportsIn } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h"] });
/** The kalfa is from before it knew several threads. */
const isOlder = process.argv[4] === "older";
const type = (text) => send("Input.insertText", { text });
const chord = async (letter) => {
  const modifiers = (process.platform === "darwin" ? 4 : 2) | 8;
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: letter, code: `Key${letter}`, modifiers, windowsVirtualKeyCode: letter.charCodeAt(0) });
};
const row = `[...document.querySelectorAll(".tab-row .row-tab")].map((t) => t.querySelector(".name").innerText + (t.getAttribute("aria-current") === "true" ? "*" : "")).join(" | ")`;
const field = `document.activeElement?.matches(".talk-bar textarea")`;
const inTerminal = `!document.querySelector(".talk-bar") && !!document.activeElement?.closest(".xterm")`;
const column = `${reportsIn(".thread-column")}`;
const runs = `[...document.querySelectorAll(".thread-column .run")].map((r) => r.innerText.split("\\n")[0]).join(" | ")`;
const unread = `document.querySelector(".thread-column .report-card .acts .dim")?.innerText ?? ""`;
const header = `document.querySelector('[aria-label="The Agent harbor"] .ghead, [aria-label="The Agent harbor"] [data-session]')`;
const forYou = `[...document.querySelectorAll('.for-you section[aria-label="Reports"] .who b')].map((b) => b.innerText).join(" | ")`;
const threadsOf = async (agent) => (await sessions()).filter((s) => s.kalfaAgent === agent && s.kalfaRole === "main").sort((a, b) => (a.tab ?? 99) - (b.tab ?? 99));
const asThread = (s) => ({ id: s.id, dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" });
const opens = (agent) => click(agent.slice(0, 2), { within: `[aria-label="The Agent ${agent}"]` });
const tab = (name) => click(name, { within: ".tab-row" });
const named = (id, name) => run("booster", ["rename", id, name]);
const verdict = "holds — the test is green.";
const untilItTakesKeys = 300;

async function saysInTerminal(text) {
  await until("the terminal has the keys", inTerminal);
  const current = await evaluate(`document.querySelector('[aria-label="The Agent harbor"] [data-session]').dataset.session`);
  await eventually("its terminal is connected, and the agent waits for words", async () => {
    const { clients, status } = (await sessions()).find((s) => s.id === current);
    return clients > 0 && status?.state === "idle";
  });
  await wait(untilItTakesKeys);
  await type(text);
  await key("Enter");
}

async function begins(words) {
  await until("the prompt bar has the keys", field);
  const before = (await threadsOf("harbor")).map((s) => s.id);
  await type(words);
  await key("Enter");
  const made = await eventually(`the thread “${words}” has its first words`, async () => (await threadsOf("harbor")).find((s) => !before.includes(s.id) && promptsOf(s.id)[0] === words));
  await until("the bar went into its terminal", inTerminal, 25_000);
  return asThread(made);
}

/** A report of no live thread: beside each of them, once in For you, and gone from all with one Seen. */
async function liesAtTheAgent(what, name, tabs) {
  for (const t of tabs) {
    await tab(t);
    await until(`${what} lies beside “${t}”`, `(${column}).includes(${JSON.stringify(`${name} is done`)})`, 20_000);
  }
  await shot(`agent-report-${name.split(" ")[0].toLowerCase()}`);
  await click("Search Everywhere");
  await until("Search Everywhere", `document.activeElement?.matches(".search-face input")`);
  await type("all that waits for you");
  await until("it finds the list", says("For you: all that waits for you", ".search-face .results"));
  await key("Enter");
  await until("For you", `!!document.querySelector(".for-you")`);
  isTrue(`${what} is once in For you`, (await evaluate(forYou)).split(" | ").filter((n) => n === name).length === 1);
  await shot(`for-you-${name.split(" ")[0].toLowerCase()}`);
  await key("Escape");
  await until("For you is shut", `!document.querySelector(".for-you")`);
}

const isSeen = async (what, name, tabs) => {
  await evaluate(`(() => { const head = document.querySelector(${JSON.stringify(`.thread-column .report-card[aria-label="${name} is done"] .head`)}); if (head.getAttribute("aria-expanded") !== "true") head.click(); })()`);
  await click("Seen", { within: `.thread-column .report-card[aria-label="${name} is done"]` });
  for (const t of tabs) {
    await tab(t);
    await until(`one Seen took ${what} from “${t}”`, `!(${column}).includes(${JSON.stringify(name)})`);
  }
};

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", says("harbor"));
  await opens("harbor");
  const first = asThread(await eventually("a click on the Agent starts its first thread at once", async () => (await threadsOf("harbor"))[0]));
  await until("with one thread there is no row of tabs, and the bar over the terminal has the button", `!document.querySelector(".tab-row, .talk-bar") && document.querySelector(".session-bar .thread")?.innerText.trim() === "New thread"`, 15_000);
  await saysInTerminal("Good morning");
  await eventually("it has the words", async () => promptsOf(first.id).length === 1);
  named(first.id, "The reminder");
  await shot("1-one-thread");

  await chord("T");
  await until("the key of a new tab begins a thread in the prompt bar, beside the first one", `${field} && (${row}) === "The reminder | New thread*"`);
  isTrue("the bar has no folder to choose", !(await evaluate(`!!document.querySelector(".talk-bar .choice.folder")`)));
  await shot("2-bar");
  const second = await begins("How many lamps has the pier?");
  named(second.id, "The lamps");
  await until("the row has both threads", `(${row}) === "The reminder | The lamps*"`, 15_000);
  await evaluate(`document.querySelector('.tab-row [data-session="${second.id}"] > .open').dispatchEvent(new MouseEvent("dblclick", { bubbles: true }))`);
  await until("a name changes in its tab, and in no second place", `document.querySelectorAll(".name-field").length === 1 && document.activeElement?.closest(".tab-row") !== null`);
  await key("Escape");
  await until("Escape keeps the name", `!document.querySelector(".name-field") && (${row}) === "The reminder | The lamps*"`);
  isTrue("the second one runs in the store of the Agent, in the role main", (await threadsOf("harbor")).length === 2 && (await sessions()).find((s) => s.id === second.id).dir === (await sessions()).find((s) => s.id === first.id).dir);

  const reminder = await gives(first, "feat/evening-reminder", "Evening reminder");
  const lamps = await gives(second, "feat/count-the-lamps", "Count the lamps");
  await until("the column has what runs for the thread on the screen", `(${runs}).includes("ount") && document.querySelectorAll(".thread-column .run").length === 1`, 20_000);
  isTrue("both workers stand at the Agent, and no thread is a row there", await evaluate(`(() => { const ids = [...document.querySelectorAll('[aria-label="The Agent harbor"] [data-session]')].map((e) => e.dataset.session); return ids.includes("${reminder.id}") && ids.includes("${lamps.id}") && !ids.includes("${first.id}"); })()`));
  await shot("3-two-threads");
  closes(reminder, verdict, "The page asks at 19:00.", "none");
  closes(lamps, verdict, "The pier has 14 lamps.", "none");
  await until("the report of the second thread's worker lies beside it alone", `(${column}) === "Count the lamps is done"`, 20_000);
  await tab("The reminder");
  await until("and that of the first one's beside the first", `(${column}) === "Evening reminder is done"`, 15_000);
  await shot("4-its-own-report");
  const reads = (of, by) => runAs(by, "booster", ["transcript", of.id]);
  isTrue("the agent of one thread can read the end of the other's talk", ["How many lamps has the pier?", "The agent, "].every((t) => reads(second, first).includes(t)));
  if (!isOlder) {
    const start = kalfaAs(second, ["setup", "hook", "claude", "session.start"], JSON.stringify({ hook_event_name: "SessionStart", session_id: "s", cwd: harbor, source: "startup" }));
    isTrue("the start of the second thread names the first one with the command that reads it, and not itself", start.includes(`The reminder (booster transcript ${first.id})`) && !start.includes(second.id));
    isTrue("and that command prints its talk", reads(first, second).includes("Good morning"));
  }
  await isSeen("the report of the first thread", "Evening reminder", ["The reminder"]);

  const both = ["The reminder", "The lamps"];
  const card = await post("/api/cards", { project: "harbor", text: "paint the gate" });
  runAs(first, "booster", ["card", "shape", "-title", "Paint the gate", "-goal", "The gate is green.", "-done-when", "A picture shows it.", "-kind", "small", card.id]);
  const turns = async () => [promptsOf(first.id).length, promptsOf(second.id).length];
  const [ofFirst, ofSecond] = await turns();
  await post(`/api/cards/${card.id}/place`, { column: "ready" });
  if (startsOwners) {
    const owner = await eventually("the card that was moved to Ready has an owner at work", async () => {
      const now = await get(`/api/cards/${card.id}`);
      const s = now.column === "work" && (await sessions()).find((s) => s.id === now.work.session);
      return s && promptsOf(s.id).length > 0 && { ...s, task: now.task.id };
    }, 40_000);
    const { starter } = JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: harbor })).tasks.find((t) => t.id === owner.task);
    isTrue("the Task of the card names no thread as its starter", starter?.id === "main");
    closes(owner, verdict, "The gate is green.", "none");
    await liesAtTheAgent("the report of the card", "Paint the gate", both);
    await until("the agent has not heard of it", `(${unread}) !== ""`);
    isTrue("no turn began in a thread by itself", (await turns()).join() === [ofFirst, ofSecond].join());
    await tab("The lamps");
    await saysInTerminal("And at night?");
    await until("a prompt in one thread ends its wait there", `(${column}).startsWith("Paint the gate") && (${unread}) === ""`, 15_000);
    await tab("The reminder");
    await until("and at the other", `(${column}).includes("Paint the gate") && (${unread}) === ""`);
    await isSeen("the report of the card", "Paint the gate", both);
  } else {
    await eventually("a kalfa with no direct start: the thread that lived longest gets the card as a prompt", async () => promptsOf(first.id).at(-1).includes(card.id) && promptsOf(second.id).length === ofSecond);
  }

  await click("New thread", { within: ".tab-row" });
  const third = await begins("Who has the key of the office?");
  named(third.id, "The key");
  await until("the row has three", `(${row}) === "The reminder | The lamps | The key*"`, 15_000);
  const finds = await gives(third, "feat/find-the-key", "Find the key");
  await click("Close The key", { within: ".tab-row" });
  await until("a closed thread gives way to the tab beside it", `(${row}) === "The reminder | The lamps*"`, 15_000);
  closes(finds, verdict, "It hangs in the shed.", "none");
  await liesAtTheAgent("the report of a closed thread", "Find the key", both);

  await post(`/api/sessions/${third.id}/back`, { size: { cols: 90, rows: 24 } });
  await until("a closed thread comes back beside the others, with its own report", `(${row}).includes("The key") && !(${column}).includes("Find the key")`, 20_000);
  await tab("The key");
  await until("which lies beside it alone", `(${column}) === "Find the key is done"`, 15_000);
  await evaluate(`document.querySelector('.tab-row [data-session="${third.id}"] > .open').focus()`);
  for (const t of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type: t, key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37, modifiers: 1 | 8 });
  await until("a tab moves as on the Desk", `(${row}) === "The reminder | The key* | The lamps"`);

  const before = (await threadsOf("harbor")).map((s) => s.id).join();
  await wait(1200);
  await stopCore();
  await startCore();
  await send("Page.reload");
  await eventually("the threads and their order live over a restart of the core", async () => (await threadsOf("harbor")).map((s) => s.id).join() === before && before.split(",").length === 3, 30_000);
  await opens("harbor");
  await until("the header opens the thread that was on the screen last", `(${row}) === "The reminder | The key* | The lamps"`, 20_000);
  await until("its report is there again", `(${column}) === "Find the key is done"`, 15_000);

  await tab("The lamps");
  await saysInTerminal("ask");
  await until("the tab of a thread that asks is amber", `!!document.querySelector('.tab-row [data-session="${second.id}"].waits')`, 15_000);
  await tab("The reminder");
  await until("so is the header of its Agent, which names the thread on the screen", `(${says("The reminder", '[aria-label="The Agent harbor"]')}) && (${says("asks", '[aria-label="The Agent harbor"]')}) && !!document.querySelector('[aria-label="The Agent harbor"] [data-session="${first.id}"]')`, 15_000);
  await shot("5-one-asks");
  for (const id of [second.id, third.id]) run("booster", ["close", id]);
  await until("with one thread left the row goes and the button comes back", `!document.querySelector(".tab-row") && !!document.querySelector(".session-bar .thread")`, 15_000);

  const ledger = startsSession("-dir", at("home/code/ledger"), "-agent", "ledger", "-role", "main", "-prompt", "Good morning");
  await eventually("another Agent has one thread", async () => promptsOf(ledger).length === 1);
  await opens("ledger");
  await until("which stands as before", `!document.querySelector(".tab-row") && document.querySelectorAll(".session-bar .thread").length === 1`, 15_000);
});
process.exit();
