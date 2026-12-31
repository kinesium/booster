import { threadScene } from "./thread-scene.mjs";

const { run, eventually, send, evaluate, shot, until, click, isTrue, steps, harbor, sessions, startsSession, promptsOf, runAs, gives, closes, hasAgent } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h", "-stuck-after", "4s"] });

const slow = 40_000;
const rows = (part) => `[...document.querySelectorAll('.for-you .${part} .wait')].map((w) => w.querySelector("b").innerText + ": " + w.querySelector(".says").innerText.trim()).join(" | ")`;
const now = async (s) => (await sessions()).find((o) => o.id === s.id);
const prompt = (s, text) => run("booster", ["prompt", s.id, text]);
const told = (s, what, part) => promptsOf(s.id).filter((p) => p.startsWith(`booster part ${part.id} ${what}: `));
const opens = () =>
  until("the bead opens For you, once the island's own question is put away", `(() => {
    if (document.querySelector(".for-you")) return true;
    ([...document.querySelectorAll(".island-place button")].find((b) => b.innerText === "Later") ?? document.querySelector(".island-place .bead"))?.click();
    return false;
  })()`, slow);

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, `${harbor}/../${name}`]);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", hasAgent("harbor"));
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the thread has its first words", async () => promptsOf(main.id).length === 1);

  const lead = await gives(main, "feat/new-pier", "The new pier");
  await opens();
  await until("a worker that stopped and names nothing is stuck", `(${rows("stuck")}).endsWith("It stopped and does not say what it waits for.")`, slow);
  await shot("1-stuck");
  prompt(lead, "task");
  await until("one with a background task is not", `(${rows("stuck")}) === ""`, slow);
  prompt(lead, "says: The pier has a plan.");
  await until("and is stuck again after its next stop", `(${rows("stuck")}).includes("does not say what it waits for")`, slow);

  const part = await gives(lead, "feat/pier-lamps", "The lamps of the pier");
  await eventually("the owner is told once that its part stopped", async () => told(lead, "stopped", part).length === 1, slow);
  await until("then the whole is stuck, in one row that names the part", `(${rows("stuck")}).split(" | ").length === 1 && /Its part .* stopped, and nothing else goes on/.test(${rows("stuck")})`, slow);
  await shot("2-the-whole");
  await click("Leave it", { within: ".for-you" });
  await until("Leave it takes the row away", `(${rows("stuck")}) === ""`);

  prompt(part, "says: I looked at both.\n\nShall the lamps be brass or iron?");
  await eventually("the owner gets the question of its part", async () => told(lead, "asks", part)[0]?.includes("Shall the lamps be brass or iron?"), slow);
  isTrue("the Operator does not see it", !(await evaluate(rows("questions"))).includes("brass or iron") && (await now(part)).shown.state !== "waiting");
  isTrue("the list says whom the part asks", (await now(part)).owner?.session === lead.id && (await now(part)).owner.question === "Shall the lamps be brass or iron?");
  await until("the row of the part says whom it asks", `document.querySelector('.atree [data-session="${part.id}"]')?.innerText.includes("asks ${(await now(lead)).shortId}")`, slow);
  await until("an owner that gives no answer is stuck, once", `(${rows("stuck")}).split(" | ").length === 1 && (${rows("stuck")}).includes("It gave no answer to its part")`, slow);

  prompt(lead, "says: Brass costs twice as much. Do you want brass?");
  await until("the question reaches the Operator from the owner alone", `(${rows("questions")}).endsWith("Do you want brass?") && (${rows("questions")}).split(" | ").length === 1 && (${rows("stuck")}) === ""`, slow);
  await shot("3-one-question");
  runAs(lead, "booster", ["prompt", part.id, "says: The lamps are iron now."]);
  await eventually("the answer ends the question of the part", async () => !(await now(part)).owner?.question, slow);
  isTrue("the owner heard of each stop once", told(lead, "asks", part).length === 1);

  prompt(part, "ask: May I buy a ladder?");
  await until("what the program of a part asks by itself stays the Operator's", `(${rows("questions")}).includes("May I buy a ladder?")`, slow);
  isTrue("and the owner is not told of it", told(lead, "asks", part).length === 1);
  await shot("4-of-the-program");

  const alone = await gives(main, "feat/pier-bench", "A bench");
  closes(alone, "holds — there is a bench.", "The pier has a bench.", "none");
  await until("work that is over is not stuck", `!(${rows("stuck")}).includes("ench") && (${rows("reports")}).includes("ench")`, slow);
});
process.exit();
