import { copyFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { wait } from "./scratch.mjs";
import { threadScene } from "./thread-scene.mjs";

const rest = 8;
const { at, run, eventually, send, evaluate, shot, until, click, key, says, isTrue, steps, startCore, stopCore, lines, sessions, promptsOf } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h", "-name-sessions", "-rest-after", `${rest}s`] });
copyFileSync(fileURLToPath(new URL("subjects-agent.mjs", import.meta.url)), at("bin/sorts.mjs"));
const type = (text) => send("Input.insertText", { text });
const row = `[...document.querySelectorAll(".tab-row .row-tab")].map((t) => t.querySelector(".name").innerText + (t.getAttribute("aria-current") === "true" ? "*" : "")).join(" | ")`;
const inBar = `document.activeElement?.matches(".talk-bar textarea")`;
const inTerminal = `!document.querySelector(".talk-bar, .sleep-strip") && !!document.activeElement?.closest(".xterm")`;
const inSleepField = `document.activeElement?.matches(".sleep-strip textarea")`;
const offer = `document.querySelector(".session-bar .offer")?.innerText.split("\\n")[0] ?? ""`;
const threads = async () => (await sessions()).filter((s) => s.kalfaAgent === "harbor" && s.kalfaRole === "main").sort((a, b) => (a.tab ?? 99) - (b.tab ?? 99));
const now = async (s) => (await sessions()).find((x) => x.id === s.id);
const tab = (name) => click(name, { within: ".tab-row" });
const named = (s, name) => run("booster", ["rename", s.id, name]);
const conversationOf = (s) => lines().filter((l) => l.session === s.id).map((l) => l.id);
const boats = "Another thing, Count the boats: we have to know how many boats lie in the harbor at night, by size and by owner";
const gate = "Another thing, Paint the gate: the gate at the east side has no colour any more, so think of a way to paint it";

async function saysInTerminal(s, text) {
  await until("the terminal has the keys", inTerminal);
  await eventually("the agent waits for words", async () => {
    const { clients, status } = await now(s);
    return clients > 0 && status?.state === "idle";
  });
  await wait(300);
  await type(text);
  await key("Enter");
}

const sleeps = (what, s) => eventually(what, async () => (await now(s))?.stopped?.asleep, (rest + 20) * 1000);

await steps(async () => {
  run("booster", ["project", "add", "-name", "harbor", at("home/code/harbor")]);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", says("harbor"));
  await click("ha", { within: '[aria-label="The Agent harbor"]' });
  const lamps = await eventually("the first thread starts", async () => (await threads())[0]);
  await saysInTerminal(lamps, "How many lamps has the pier, and which of them are dark?");
  await eventually("it has the words", async () => promptsOf(lamps.id).length === 1);
  named(lamps, "The lamps");

  await saysInTerminal(lamps, "And who has the key of the lamp room?");
  await eventually("it has the next words", async () => promptsOf(lamps.id).length === 2);
  await wait(1500);
  isTrue("words on the same subject bring no offer", (await evaluate(offer)) === "");

  await saysInTerminal(lamps, boats);
  await until("words on another subject bring one", `(${offer}) === "Another subject: Count the boats"`, 15_000);
  isTrue("the words are with the agent of the first thread, which nothing moved", promptsOf(lamps.id).at(-1) === boats && (await threads()).length === 1);
  await shot("1-offer");
  await click("New thread", { within: ".offer" });
  const second = await eventually("a click begins the new thread with the same words", async () => (await threads()).find((s) => s.id !== lamps.id && promptsOf(s.id)[0] === boats), 20_000);
  await until("which is on the screen, and the offer is gone", `document.querySelector('.tab-row [data-session="${second.id}"]')?.getAttribute("aria-current") === "true" && (${offer}) === ""`, 15_000);

  await saysInTerminal(second, gate);
  await until("the second thread, which has no name yet, gets an offer too", `(${offer}) === "Another subject: Paint the gate"`, 15_000);
  named(second, "The boats");
  await click("Stay here", { within: ".offer" });
  await until("Stay here takes it away", `(${offer}) === ""`);
  isTrue("and begins nothing", (await threads()).length === 2);
  await saysInTerminal(second, `${gate} soon`);
  await until("the words that say it again bring one more", `(${offer}) !== ""`, 15_000);
  await click("New thread", { within: ".offer" });
  const third = await eventually("the third thread begins", async () => (await threads()).find((s) => ![lamps.id, second.id].includes(s.id) && promptsOf(s.id).length === 1), 20_000);
  named(third, "The gate");
  await until("the row has three", `(${row}) === "The lamps | The boats | The gate*"`, 15_000);

  for (const [s, name] of [[lamps, "The lamps"], [second, "The boats"]]) await sleeps(`${name} sleeps after its rest`, s);
  await wait((rest + 2) * 1000);
  isTrue("the one on the screen stays awake", !(await now(third)).stopped);
  await until("a tab says that its thread sleeps", `document.querySelectorAll(".tab-row .state.asleep").length === 2`);
  await shot("2-two-sleep");

  await tab("The lamps");
  await until("a thread that sleeps has a field, which has the keys", inSleepField, 15_000);
  await type("Which lamp is dark?");
  await shot("3-field");
  await tab("The boats");
  await until("the other one has a field of its own", `${inSleepField} && document.activeElement.value === ""`);
  await tab("The lamps");
  await until("words that were not sent are kept", `${inSleepField} && document.activeElement.value === "Which lamp is dark?"`);
  isTrue("and woke nothing", (await now(lamps)).stopped?.asleep === true);
  await key("Enter");
  await eventually("Enter wakes it with these words, once", async () => promptsOf(lamps.id).filter((p) => p === "Which lamp is dark?").length === 1, 20_000);
  isTrue("in its talk", new Set(conversationOf(lamps)).size === 1);
  await until("the terminal has the keys again", inTerminal, 15_000);
  await shot("4-awake");

  await sleeps("the third one sleeps too once it is left", third);
  await stopCore();
  await startCore();
  await send("Page.reload");
  await eventually("the threads that slept sleep on after a restart of the core", async () => (await now(second))?.stopped?.asleep && (await now(third))?.stopped?.asleep, 20_000);
  isTrue("in their order", (await threads()).map((s) => s.id).join() === [lamps, second, third].map((s) => s.id).join());
  run("booster", ["prompt", third.id, "a program says so"]);
  await eventually("a prompt of a program wakes one as well", async () => promptsOf(third.id).at(-1).startsWith("a program says so"), 20_000);
  isTrue("every thread kept its one conversation", [lamps, second, third].every((s) => new Set(conversationOf(s)).size === 1));
});
process.exit();
