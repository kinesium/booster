import { rmSync, writeFileSync } from "node:fs";
import { autonomousScene } from "./autonomous-scene.mjs";

const waits = 4_000;
const { at, run, steps, base, send, evaluate, shot, until, click, key, says, isTrue, startCore, stopCore, lines, startsOf, cards, eventually, inColumn, column, noteOf, opensHarbor, onSocket } = await autonomousScene({ waits });
const asWindow = async (path, body) => {
  const r = await fetch(`${base}${path}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`);
  return r.json();
};
const holds = (name, ends) => (ends ? writeFileSync(at(`home/holds-${name}`), "") : rmSync(at(`home/holds-${name}`)));
const add = (text, autonomous) => asWindow("/api/cards", { project: "harbor", text, autonomous });
const cardOf = async (id) => (await cards()).find((c) => c.id === id);
const open = (id) => evaluate(`document.querySelector('[data-card="${id}"] .board-name').click()`);
const buttons = (within) => evaluate(`[...document.querySelectorAll('${within}')].map((b) => b.innerText.trim()).join()`);
const git = (...args) => run("git", ["--git-dir", at("home/harbor.git"), ...args]);
const files = () => git("ls-tree", "-r", "--name-only", "main").split("\n");
const type = (text) => send("Input.insertText", { text });

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  await opensHarbor();
  await send("Page.reload");
  await click("Board");

  const words = { change: "the search box finds a berth by its number but not by the name of the boat", stop: "can they pay when they book? half of them never come and i lose the night", undo: "the map starts with the whole country, i have to zoom every time" };
  const change = await add(words.change, true);
  const stop = await add(words.stop, true);
  const undo = await add(words.undo, true);
  writeFileSync(at(`home/ends-as-${stop.id}`), "stopped");
  const first = { change: await inColumn(words.change, "you"), stop: await inColumn(words.stop, "you"), undo: await inColumn(words.undo, "you") };
  isTrue("three marked cards came back, one of them stopped", first.stop.work.result.end.is === "stopped" && first.change.work.result.end.is === "done" && files().includes(`berths/${first.undo.task.id}.txt`));

  await until("the buttons of the picture", `!!document.querySelector('[data-card="${change.id}"] [data-do="change"]')`, 15_000);
  isTrue("a done card has Change and Accept, a stopped one Answer", (await buttons(`[data-card="${change.id}"] .board-do`)) === "Change,Accept" && (await buttons(`[data-card="${stop.id}"] .board-do`)) === "Answer");
  await shot("1-for-you");
  const asked = await Promise.all([["reply", { is: "go-on", text: "Mine." }], ["reply", { is: "undo" }], ["guided"], ["leave"]].map(([way, body]) => onSocket(`/api/cards/${change.id}/${way}`, body ?? {})));
  isTrue("an agent on the socket is refused each answer, and the card stays", asked.every((code) => code === 403) && (await cardOf(change.id)).column === "you");

  holds("main", true);
  const busy = await add("the sums of the year should have a line for each month", false);
  await asWindow(`/api/cards/${busy.id}/place`, { column: "ready" });
  await eventually("the main session has a card in hand", async () => startsOf(busy.id) === 1);
  const ready = await add("print the tide of each day", false);
  await asWindow(`/api/cards/${ready.id}/place`, { column: "ready" });
  const marked = await add("a boat that is late should show it, so that we keep its berth", true);
  holds(marked.id, true);
  await eventually("a new card of each kind is due", async () => ["queued", "line"].includes((await cardOf(ready.id)).start?.state) && ["queued", "line"].includes((await cardOf(marked.id)).start?.state), 25_000);

  await open(change.id);
  await until("the brief", says("Decided for you", ".board-sheet"));
  await click("Change", { within: ".decided" });
  await until("the refused decision", says("You want: it shows nothing", ".board-sheet"));
  await type("but keep the boats of the owner");
  await until("its field has the words", `document.querySelector(".decided textarea")?.value === "but keep the boats of the owner"`);
  await shot("2-refused");
  isTrue("the ways count the change", (await buttons(".board-sheet .board-ways button")) === "Send 1 change,Accept as it is,Undo the work");
  await click("Send 1 change", { within: ".board-sheet" });
  await eventually("the changed card is In work", async () => (await cardOf(change.id)).column === "work");
  await until("it left For you", `!document.querySelector('${column("you")} [data-card="${change.id}"]')`);

  await open(stop.id);
  await until("the reason and the question lead", says("Stopped: a payment. The payment service costs 12 euro a month. Do I take it?", ".board-sheet .board-lead"));
  await shot("3-stopped");
  await key("Escape");
  await click("Answer", { within: `[data-card="${stop.id}"]` });
  await until("the field has the keys", `document.activeElement?.matches(".board-sheet .answer-field")`);
  await type("Yes, take it.");
  await click("Answer", { within: ".board-sheet .board-ways" });
  await eventually("the answered card is In work", async () => (await cardOf(stop.id)).column === "work");

  await open(undo.id);
  await click("Undo the work", { within: ".board-sheet" });
  await until("the reason of the undo", `document.activeElement?.matches(".board-edit textarea")`);
  await type("It broke the print.");
  await click("Undo the work", { within: ".board-sheet" });
  await eventually("the undone card is In work", async () => (await cardOf(undo.id)).column === "work");
  const inWork = await cards();
  isTrue("the three wait for their next Task, and none has started", [change, stop, undo].every(({ id }) => inWork.find((c) => c.id === id).reply && startsOf(id) === 1) && startsOf(ready.id) === 0 && startsOf(marked.id) === 0);
  await shot("4-answered");

  await stopCore();
  await startCore();
  holds("main", false);
  const again = { change: await inColumn(words.change, "you"), stop: await inColumn(words.stop, "you"), undo: await inColumn(words.undo, "inbox") };
  await eventually("the new cards start too", async () => startsOf(ready.id) === 1 && startsOf(marked.id) === 1, 25_000);
  const order = lines().filter((l) => l.kind === "start").map((l) => l.card).slice(4);
  isTrue("each answer went to the main session before both new cards, in its order, and once, over a stop of the core", order.join() === [change, stop, undo, marked, ready].map((c) => c.id).join());
  for (const [k, text] of [["change", "In place of “A boat that left shows its last berth, in grey.”: it shows nothing. but keep the boats of the owner"], ["stop", "Yes, take it."]]) {
    const { task, work } = again[k];
    const { end, brief, before } = work.result;
    isTrue(`the card with ${k === "stop" ? "an answer" : "a change"} has a new Task, and a new brief with the Operator's words`, task.id !== first[k].task.id && end.is === "done" && brief.changed.includes(text));
    isTrue("its brief covers the Task before it", before?.[0].id === first[k].task.id && !!before[0].brief.changed);
  }
  isTrue("the answer to a stop goes on from its branch", run("git", ["log", "--format=%s", again.stop.work.branch], { cwd: at("home/code/harbor") }).includes(`The work of ${first.stop.task.id}`));
  const note = noteOf(undo.id);
  isTrue("the undone card is guided in Inbox, with no Task, in kalfa too", !again.undo.mode && !again.undo.task && !again.undo.reply && note.state === "inbox" && !note.mode && !note.task);
  isTrue("its work is taken back, and the other's stays", !files().includes(`berths/${first.undo.task.id}.txt`) && files().includes(`berths/${first.change.task.id}.txt`));
  isTrue("no line that marks an answer is seen", !(await evaluate(says("[go-on"))) && !(await evaluate(says("[undo"))) && !run("booster", ["card", "show", undo.id]).includes("[undo"));

  await open(change.id);
  await until("the second brief covers the first", says("The Task before it", ".board-sheet"));
  await shot("5-second-brief");
  await key("Escape");

  await eventually("the marked card is in work", async () => (await cardOf(marked.id)).column === "work" && lines().some((l) => l.kind === "work" && l.task.includes(marked.id)));
  isTrue("a card is made guided in work", (await onSocket(`/api/cards/${marked.id}/shape`, { mode: "guided" })) === 200 && !noteOf(marked.id).mode);
  const { session } = lines().find((l) => l.kind === "work" && l.task.includes(marked.id));
  await eventually("the host has what kalfa tells", async () => (await cardOf(marked.id)).work?.session === session);
  holds(marked.id, false);
  const told = await eventually("its session is told", async () => lines().find((l) => l.kind === "other" && l.session === session), 20_000);
  isTrue("the session of a card that is made guided in work hears it", /guided/.test(told.prompt));
});
process.exit();
