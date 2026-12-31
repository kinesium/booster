import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { autonomousScene } from "./autonomous-scene.mjs";

const waits = 4_000;
const { at, run, steps, base, send, evaluate, shot, until, click, key, says, isTrue, startCore, stopCore, lines, startsOf, tasksOf, cards, eventually, inColumn, column, noteOf, opensHarbor, onSocket, holdsNewSessions, startsOwners } = await autonomousScene({ waits });
const asWindow = async (path, body) => {
  const r = await fetch(`${base}${path}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`);
  return r.json();
};
const holds = (name, ends) => (ends ? writeFileSync(at(`home/holds-${name}`), "") : rmSync(at(`home/holds-${name}`)));
const holdsStarts = (yes) => (startsOwners ? holdsNewSessions(yes) : holds("main", yes));
const isUnderWay = async (id) => (startsOwners ? !!(await cardOf(id)).work?.starting : startsOf(id) === 1);
const inLine = startsOwners ? "line" : "queued";
const add = (text, autonomous) => asWindow("/api/cards", { project: "harbor", text, autonomous });
const toReady = async (text) => {
  const card = await add(text, false);
  await asWindow(`/api/cards/${card.id}/place`, { column: "ready" });
  return card;
};
const cardOf = async (id) => (await cards()).find((c) => c.id === id);
const startOf = async (id) => (await cardOf(id)).start ?? {};
const isIn = (where, id) => eventually(`${id} stands in ${where}`, async () => (await cardOf(id)).column === where, 45_000);
const shape = (id, body) => onSocket(`/api/cards/${id}/shape`, body);
const tile = (id) => `[data-card="${id}"]`;
const open = async (id) => {
  await until("the card is on the Board", `!!document.querySelector('${tile(id)} .board-name')`);
  await evaluate(`document.querySelector('${tile(id)} .board-name').click()`);
  await until("the open card", `!!document.querySelector(".board-sheet")`);
};
const buttons = (within) => evaluate(`[...document.querySelectorAll('${within}')].map((b) => b.innerText.trim()).join()`);
const textOf = (selector) => evaluate(`(document.querySelector('${selector}')?.innerText ?? "").replace(/\\s+/g, " ").trim()`);
const git = (...args) => run("git", ["--git-dir", at("home/harbor.git"), ...args]);
const files = () => git("ls-tree", "-r", "--name-only", "main").split("\n");
const type = (text) => send("Input.insertText", { text });
const sessionOf = (task) => lines().find((l) => l.kind === "work" && l.task === task).session;
const lives = async (task) => (await (await fetch(`${base}/api/sessions`)).json()).some((s) => s.id === sessionOf(task));
const hasReport = (task) => JSON.parse(readFileSync(at("home/.local/state/booster-self/results.json"), "utf8")).reports.some((r) => r.text.startsWith(`Task ${task} `));
const isLeft = async (task) => hasReport(task) && (await lives(task));
const goes = (what, task) => eventually(`${what} takes the report on that work away, and ends its session`, async () => !hasReport(task) && !(await lives(task)), 30_000);
const shownOf = async (task) => (await (await fetch(`${base}/api/sessions`)).json()).find((s) => s.id === sessionOf(task))?.shown;
const hasRow = (task) => evaluate(`!!document.querySelector('.atree [data-session="${sessionOf(task)}"]')`);
const asksInTree = async (task) => (await shownOf(task))?.state === "waiting" && (await hasRow(task));
const standsOver = (text) => `(() => { const word = document.querySelector(".board-word"); if (!word?.innerText.includes(${JSON.stringify(text)}) || !document.querySelector(".board-sheet")) return false; const r = word.getBoundingClientRect(); return [0.1, 0.5, 0.9].every((x) => word.contains(document.elementFromPoint(r.left + r.width * x, r.top + r.height / 2))); })()`;
const doubleClick = async (name) => {
  const p = await evaluate(`(() => { const r = [...document.querySelectorAll(".board-sheet button")].find((b) => b.innerText.trim() === "${name}").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`);
  for (const clickCount of [1, 2]) for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, ...p, button: "left", clickCount });
};
const moveRight = async () => {
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39, modifiers: 1 | 8 });
};

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  await opensHarbor();
  await send("Page.reload");
  await click("Board");
  await evaluate(`window.said = []; new MutationObserver(() => { const text = document.querySelector(".board-word")?.innerText; if (text && window.said.at(-1) !== text) window.said.push(text); }).observe(document.body, { childList: true, subtree: true, characterData: true })`);

  const words = { change: "the search box finds a berth by its number but not by the name of the boat", stop: "can they pay when they book? half of them never come and i lose the night", undo: "the map starts with the whole country, i have to zoom every time", guide: "the guests ask for the price of a night, and we send it by hand", leave: "the guests want to book a berth for next year" };
  const change = await add(words.change, true);
  const stop = await add(words.stop, true);
  const undo = await add(words.undo, true);
  const guide = await add(words.guide, true);
  for (const { id } of [stop, guide]) writeFileSync(at(`home/ends-as-${id}`), "stopped");
  const first = { change: await inColumn(words.change, "you"), stop: await inColumn(words.stop, "you"), undo: await inColumn(words.undo, "you"), guide: await inColumn(words.guide, "you") };
  isTrue("four marked cards came back, two of them stopped", [first.stop, first.guide].every((c) => c.work.result.end.is === "stopped") && first.change.work.result.end.is === "done" && files().includes(`berths/${first.undo.task.id}.txt`));

  await until("the buttons of the picture", `!!document.querySelector('${tile(change.id)} [data-do="change"]')`, 15_000);
  isTrue("a done card has Change and Accept, a stopped one Answer", (await buttons(`${tile(change.id)} .board-do`)) === "Change,Accept" && (await buttons(`${tile(stop.id)} .board-do`)) === "Answer");
  await shot("1-for-you");
  const asked = await Promise.all([["reply", { is: "go-on", text: "Mine." }], ["reply", { is: "undo" }], ["guided"], ["leave"]].map(([way, body]) => onSocket(`/api/cards/${change.id}/${way}`, body ?? {})));
  isTrue("an agent on the socket is refused each answer, and the card stays", asked.every((code) => code === 403) && (await cardOf(change.id)).column === "you");

  await open(stop.id);
  await until("the reason and the question lead", says("Stopped: a payment. The payment service costs 12 euro a month. Do I take it?", ".board-sheet .board-lead"));
  await shot("3-stopped");
  await moveRight();
  await until("the key says why, over the open card", standsOver("does not move by hand. It stopped, and it goes on with your answer."));
  isTrue("the key that accepts leaves a stopped card, which offers no Accept", (await cardOf(stop.id)).column === "you");
  await key("Escape");
  await open(guide.id);
  await until("the mark of the open card", says("Autonomous", ".board-sheet header"));
  await click("Make it guided", { within: ".board-sheet" });
  await until("it says so over the open card", standsOver("is guided now"));
  await until("the open card has the ways of a guided one", says("Accept Send back", ".board-sheet .board-ways"));
  isTrue("a stopped card that is made guided says Autonomous nowhere", !(await evaluate(says("Autonomous", ".board-sheet header"))) && !(await evaluate(`!!document.querySelector('${tile(guide.id)} .on-self')`)) && !noteOf(guide.id).mode);
  await shot("6-made-guided");
  await key("Escape");

  holdsStarts(true);
  const busy = await toReady("the sums of the year should have a line for each month");
  await eventually("the start of a card is under way", () => isUnderWay(busy.id));
  const ready = await toReady("print the tide of each day");
  const marked = await add("a boat that is late should show it, so that we keep its berth", true);
  holds(marked.id, true);
  await eventually("a new card of each kind is due", async () => ["queued", "line"].includes((await startOf(ready.id)).state) && ["queued", "line"].includes((await startOf(marked.id)).state), 25_000);

  await open(change.id);
  await until("the brief", says("Decided for you", ".board-sheet"));
  await click("Change", { within: ".decided" });
  await until("the refused decision", says("You want: it shows nothing", ".board-sheet"));
  await type("but keep the boats of the owner");
  await until("its field has the words", `document.querySelector(".decided textarea")?.value === "but keep the boats of the owner"`);
  await shot("2-refused");
  isTrue("the ways count the change", (await buttons(".board-sheet .board-ways button")) === "Send 1 change,Accept as it is,Undo the work");
  await doubleClick("Send 1 change");
  await isIn("work", change.id);
  await until("it left For you", `!document.querySelector('${column("you")} ${tile(change.id)}')`);
  await goes("a change", first.change.task.id);

  const [answered, unanswered] = [first.stop.task.id, first.guide.task.id];
  await eventually("the sessions of both stopped cards ask, each in its row", async () => (await asksInTree(answered)) && (await asksInTree(unanswered)));
  await click("Answer", { within: tile(stop.id) });
  await until("the field has the keys", `document.activeElement?.matches(".board-sheet .answer-field")`);
  await type("Yes, take it.");
  await click("Answer", { within: ".board-sheet .board-ways" });
  await isIn("work", stop.id);
  await eventually("the old session of the answered card has no row", async () => !(await hasRow(answered)));
  await goes("an answer", answered);
  isTrue("a card that was only made guided keeps its report, and its session asks on", (await isLeft(unanswered)) && (await asksInTree(unanswered)));
  await eventually("the first answer waits for its turn", async () => (await startOf(change.id)).state === inLine);
  isTrue("both wait for their next Task, and no new card has started", [change, stop].every(({ id }) => startsOf(id) === 1) && startsOf(ready.id) === 0 && startsOf(marked.id) === 0);
  isTrue("In work counts no agent for a card that waits in line", (await textOf(`${column("work")} .n`)) === (startsOwners ? "3" : "2") && (await textOf(`${column("work")} .sub`)) === "");
  const { title, goal, doneWhen } = noteOf(change.id);
  const written = await Promise.all([{ title: "Mine" }, { goal: "Mine." }, { doneWhen: "Mine." }, { goal: "Mine.", mode: "guided" }].map((body) => shape(change.id, body)));
  const kept = noteOf(change.id);
  isTrue("an agent on the socket is refused the title and the goal of an answered card", written.every((code) => code === 409) && kept.title === title && kept.goal === goal && kept.doneWhen === doneWhen && !!kept.mode);
  await shot("4-answered");
  const said = await evaluate("window.said");
  isTrue("a double click on Send stores one answer, and nothing says that the card stays as it was", kept.words.filter((w) => w.text.startsWith("[go-on")).length === 1 && said.some((t) => t.includes("goes on with your answer")) && !said.some((t) => t.includes("stays as it was")));

  await open(undo.id);
  await click("Undo the work", { within: ".board-sheet" });
  await until("the reason of the undo", `document.activeElement?.matches(".board-edit textarea")`);
  await type("It broke the print.");
  await stopCore();
  await click("Undo the work", { within: ".board-sheet" });
  await until("the open card does not hide why an answer was not sent", standsOver("stays as it was"));
  const isFree = (selector) => evaluate(`(() => { const e = document.querySelector('${selector}'); const r = e.getBoundingClientRect(); return [0.1, 0.5, 0.9].every((y) => e.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height * y))); })()`);
  isTrue("the fault of a Send stands over the open card, and hides neither the words nor the way to send them again", (await evaluate(`document.querySelector(".board-edit textarea").value`)) === "It broke the print." && (await isFree(".board-edit textarea")) && (await isFree(".board-sheet .board-ways .primary")));
  await shot("7-not-sent");
  await startCore();
  if (!startsOwners) await eventually("the first answer is in the hand of the next main session", async () => startsOf(change.id) === 2);
  await isIn("you", undo.id);
  await until("the window has the core again", `!document.body.innerText.includes("Core lost") && !!document.querySelector('${column("you")} ${tile(undo.id)}')`, 15_000);
  isTrue("the work has its report and its session until the undo", await isLeft(first.undo.task.id));
  await click("Undo the work", { within: ".board-sheet" });
  await eventually("the same Send stores the undo", async () => noteOf(undo.id).words[0].text.startsWith("[undo"));
  await isIn("work", undo.id);
  await goes("the undo", first.undo.task.id);
  isTrue("the report and the session of a card that got no answer stay", await isLeft(first.guide.task.id));
  isTrue("the undone card waits too, and still no new card has started", startsOf(undo.id) === 1 && startsOf(ready.id) === 0 && startsOf(marked.id) === 0);

  holdsStarts(false);
  const again = { change: await inColumn(words.change, "you"), stop: await inColumn(words.stop, "you"), undo: await inColumn(words.undo, "inbox") };
  await eventually("the new cards start too", async () => startsOf(ready.id) === 1 && startsOf(marked.id) === 1, 25_000);
  const order = lines().filter((l) => l.kind === "start").map((l) => l.card).slice(5);
  const inTurn = [change, stop, undo, marked].map((c) => order.indexOf(c.id));
  isTrue("each answer started before the new marked card, in its order, and once, over a stop of the core", order.length === 5 && inTurn.every((at, i) => at > (inTurn[i - 1] ?? -1)));
  isTrue("the two answers that nothing held started before both new cards, the guided one too", order.slice(0, 2).join() === [change, stop].map((c) => c.id).join());
  for (const [k, text] of [["change", "In place of “A boat that left shows its last berth, in grey.”: it shows nothing. but keep the boats of the owner"], ["stop", "Yes, take it."]]) {
    const { task, work } = again[k];
    const { end, brief, before } = work.result;
    isTrue(`the card with ${k === "stop" ? "an answer" : "a change"} has a new Task, and a new brief with the Operator's words`, task.id !== first[k].task.id && end.is === "done" && brief.changed.includes(text));
    isTrue("its brief covers the Task before it", before?.[0].id === first[k].task.id && !!before[0].brief.changed);
    isTrue("the new Task alone has a report and a session, until Seen", (await isLeft(task.id)) && !hasReport(first[k].task.id));
  }
  isTrue("the answer to a stop goes on from its branch", run("git", ["log", "--format=%s", again.stop.work.branch], { cwd: at("home/code/harbor") }).includes(`The work of ${first.stop.task.id}`));
  const undoing = lines().findLast((l) => l.kind === "work" && l.card === undo.id).task;
  isTrue("the Task that took the work back has its own report and session, until Seen", undoing !== first.undo.task.id && (await isLeft(undoing)) && !hasReport(first.undo.task.id));
  const note = noteOf(undo.id);
  isTrue("the undone card is guided in Inbox, with no Task, in kalfa too", !again.undo.mode && !again.undo.task && !again.undo.reply && note.state === "inbox" && !note.mode && !note.task);
  isTrue("its work is taken back, and the other's stays", !files().includes(`berths/${first.undo.task.id}.txt`) && files().includes(`berths/${first.change.task.id}.txt`));

  for (const [card, mark, own] of [[change, "[go-on", "but keep the boats of the owner"], [stop, "[go-on", "Yes, take it."], [undo, "[undo", "It broke the print."]]) {
    await open(card.id);
    await until("the open card has the Operator's words", says(own, ".board-sheet .board-words"));
    if (card === change) {
      await until("the second brief covers the first", says("The Task before it", ".board-sheet"));
      await shot("5-second-brief");
    }
    const shown = `${await textOf(".board-sheet")}${await textOf("body")}${run("booster", ["card", "show", card.id])}`;
    isTrue(`the line that marks an answer is in kalfa's Note, and not on the open card, the Board and in booster card show: ${mark}`, noteOf(card.id).words[0].text.startsWith(mark) && shown.includes(own) && !/\[(go-on|undo)/.test(shown));
    await key("Escape");
  }

  await eventually("the marked card is in work", async () => (await cardOf(marked.id)).column === "work" && lines().some((l) => l.kind === "work" && l.card === marked.id));
  const { session, task } = lines().find((l) => l.kind === "work" && l.card === marked.id);
  await eventually("the host has the session of its Task", async () => (await cardOf(marked.id)).work?.session === session);
  isTrue("a card is made guided in work", (await shape(marked.id, { mode: "guided" })) === 200 && !noteOf(marked.id).mode);
  const told = await eventually("its session is told", async () => lines().find((l) => l.kind === "other" && l.session === session), 20_000);
  const hasClosed = () => lines().some((l) => l.kind === "kalfa" && l.session === session && l.args.includes("close"));
  isTrue("the session of a card that is made guided hears it while it works", /guided/.test(told.prompt) && !hasClosed() && tasksOf().some((t) => t.id === task && t.status === "open"));
  holds(marked.id, false);
  await isIn("you", marked.id);
  await until("its result", says("The search finds a boat by its name", tile(marked.id)));
  isTrue("its Task ends as a guided one, whose result is accepted or sent back", hasClosed() && !(await cardOf(marked.id)).work.result.end && !(await evaluate(`!!document.querySelector('${tile(marked.id)} .on-self')`)) && (await buttons(`${tile(marked.id)} .board-do`)) === "Send back,Accept");

  const leave = await add(words.leave, true);
  writeFileSync(at(`home/ends-as-${leave.id}`), "stopped");
  const { task: leftTask } = await inColumn(words.leave, "you");
  await eventually("a second stopped card has its report and its session", () => isLeft(leftTask.id));
  await open(leave.id);
  await click("Put it back", { within: ".board-sheet" });
  await isIn("inbox", leave.id);
  await goes("the way back to Inbox", leftTask.id);
  await key("Escape");

  await asWindow(`/api/cards/${guide.id}/sendback`, { words: "Look for a free one first." });
  await eventually("a card that is sent back goes on in the session of its Task", async () => lines().some((l) => l.kind === "other" && l.session === sessionOf(unanswered) && l.prompt.includes("Look for a free one first.")));
  isTrue("so that session lives, and the report stays until Seen", await isLeft(unanswered));

  holdsStarts(true);
  const inHand = await toReady("the lamp of the jetty should say when it was last looked at");
  await eventually("the start of a card is under way again", () => isUnderWay(inHand.id));
  const late = await toReady("a page with the ferry times of the day");
  const { session: living } = await eventually("a new card waits behind it", async () => ((s) => s.state === inLine && s)(await startOf(late.id)));
  await asWindow(`/api/cards/${change.id}/reply`, { is: "go-on", text: "Smaller." });
  await eventually("the new card steps back, and the answer takes its place", async () => {
    const [answered, stepped] = [await startOf(change.id), await startOf(late.id)];
    return answered.state === inLine && answered.session?.id === living?.id && stepped.state === "line" && stepped.before === (answered.before ?? 0) + 1;
  });
  holdsStarts(false);
  await eventually("the new card starts after it", async () => startsOf(late.id) === 1, 60_000);
  isTrue("a new card steps back behind an answer, and starts after it", lines().filter((l) => l.kind === "start" && (startsOwners || l.session === living.id)).map((l) => l.card).slice(-3).join() === [inHand, change, late].map((c) => c.id).join());
});
process.exit();
