import { autonomousScene } from "./autonomous-scene.mjs";

const waits = 8_000;
const { at, run, steps, base, send, evaluate, shot, until, click, key, says, isTrue, startsOf, cards, cardWith, eventually, inColumn, column, noteOf } = await autonomousScene({ waits });

const isPressed = (name) => `[...document.querySelectorAll(".mode-line .ways button")].find((b) => b.innerText.trim() === "${name}")?.getAttribute("aria-pressed") === "true"`;
const opens = (card) => evaluate(`document.querySelector('[data-card="${card.id}"] .board-name').click()`);
const adds = (project, text) => fetch(`${base}/api/cards`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ project, text }) }).then((r) => r.json());
const isOpen = (name) => JSON.parse(run("kalfa", ["agents", "list", "--json"])).agents.find((a) => a.name === name).autonomous === true;

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  const words = { first: "the search box finds a berth by its number but not by the name of the boat", unclear: "unclear: a boat that is late should stand out", ledger: "the sums of the year" };
  for (const [name, text] of Object.entries(words)) await adds(name === "ledger" ? "ledger" : "harbor", text);
  const sorted = (text) => eventually(`the sort has read “${text}”`, async () => ((c) => c?.goal && !c.fresh && c)(await cardWith(text)));
  const [first, unclear, ledger] = await Promise.all(Object.values(words).map(sorted));
  isTrue("the cards are guided, and the sort gave them no kind of work", [first, unclear, ledger].every((c) => !c.mode && !c.kind && !c.asks));
  await click("Board");

  await opens(first);
  await until("the open card of a closed Project says so", says("harbor is closed for autonomous cards.", ".mode-line"));
  isTrue("its switch stands at Guided and cannot be turned on", await evaluate(`${isPressed("Guided")} && document.querySelector(".mode-line .is-self").disabled`));
  await shot("1-closed");
  await click("Open harbor", { within: ".mode-line" });
  await until("it asks once", says("Open harbor? A card that you mark there then starts by itself, on all your machines.", ".mode-line"));
  isTrue("the question alone opens nothing", !isOpen("harbor"));
  await until("its ways stay in the window", `document.querySelector(".board-sheet").getBoundingClientRect().bottom <= window.innerHeight`);
  await shot("2-asks");
  await click("Yes, open it", { within: ".mode-line" });
  await until("the switch can be turned on", `document.querySelector(".mode-line .is-self")?.disabled === false`);
  isTrue("kalfa has harbor open, and ledger is as it was", isOpen("harbor") && !isOpen("ledger"));

  await click("Autonomous", { within: ".mode-line" });
  await until("the switch stands at Autonomous", isPressed("Autonomous"));
  const ready = await inColumn(words.first, "ready");
  isTrue("the sort wrote its kind, and it starts by itself after the wait", ready.kind === "small" && ready.goal === first.goal && ready.start.state === "timed" && Date.parse(ready.start.starts) - Date.parse(ready.mode.changed) === waits);
  await until("the open card says when", says("It starts by itself in 1 min.", ".mode-line"));
  await shot("3-timed");
  await key("Escape");

  await opens(unclear);
  await click("Autonomous", { within: ".mode-line" });
  await until("the sort asks", says("It needs one answer from you: what counts as late?", ".board-sheet"));
  isTrue("kalfa keeps the question for the other machines", JSON.stringify(noteOf(unclear.id)).includes("What counts as late?"));
  isTrue("an empty answer cannot go", await evaluate(`document.querySelector(".board-ways .primary").innerText.trim() === "Answer" && document.querySelector(".board-ways .primary").disabled`));
  await shot("4-asked");
  await key("Escape");
  await until("the tile says it too", says("Needs from you: what counts as late?", column("inbox")));
  await shot("5-tile");
  await opens(unclear);
  await evaluate(`document.querySelector(".board-sheet .answer-field").focus()`);
  await send("Input.insertText", { text: "One hour after its time." });
  await click("Answer", { within: ".board-ways" });
  const answered = await inColumn(words.unclear, "ready");
  isTrue("the answer stands on the card with its question, and the sort wrote the rest", !answered.asks && answered.doneWhen && answered.notes[0].text === "One hour after its time." && answered.notes[0].context.includes("What counts as late?"));
  await until("the field is gone", `!document.querySelector(".board-sheet .answer-field")`);
  await click("Guided", { within: ".mode-line" });
  const back = await inColumn(words.unclear, "inbox");
  isTrue("Guided takes the mark back before the start", !back.mode && !back.start);
  await eventually("kalfa has no mark on it either", async () => !noteOf(unclear.id).mode);
  await key("Escape");

  await opens(ledger);
  await until("ledger is still closed", says("ledger is closed for autonomous cards.", ".mode-line"));
  await click("Open ledger", { within: ".mode-line" });
  await click("Leave it closed", { within: ".mode-line" });
  isTrue("a no leaves it closed", !isOpen("ledger"));
  await key("Escape");

  await click("Write a note");
  await until("the note box", `!!document.querySelector(".note-face textarea")`);
  await evaluate(`document.querySelector(".note-face .project-btn").click()`);
  await send("Input.insertText", { text: "ledger" });
  await key("Enter");
  await until("the note box has the same way", says("ledger is closed for autonomous cards. Open ledger", ".note-face"));
  await shot("6-note");
  await click("Open ledger", { within: ".note-face" });
  await click("Yes, open it", { within: ".note-face" });
  await until("its mark can be chosen", `document.querySelector(".note-face .is-self")?.disabled === false`);
  isTrue("kalfa has ledger open", isOpen("ledger"));
  await key("Escape");

  const you = await inColumn(words.first, "you");
  isTrue("the card that was there started by itself, once, and brings its brief", startsOf(first.id) === 1 && you.work.result.end.is === "done" && !!you.work.result.brief);
  isTrue("nothing else started", (await cards()).filter((c) => c.id !== first.id).every((c) => startsOf(c.id) === 0));
});
process.exit();
