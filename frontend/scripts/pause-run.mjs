import { spawnSync } from "node:child_process";
import { limitUnderLoad, wait } from "./scratch.mjs";
import { pauseScene } from "./pause-scene.mjs";

const { terminal, type, stateOf, one, comes, start, made, trusted, evaluate, shot, until, click, key, says, isTrue, run, startCore, stopCore } = await pauseScene("Bash");

await run(async () => {
  const first = await trusted();

  const isAlive = () => spawnSync("pgrep", ["-f", "^sleep 97.31$"]).status === 0;

  const [wakes, runs, thinks, long] = await Promise.all([
    start("Is woken", "Run this Bash command with run_in_background true: sleep 45; echo bg > woken.txt . Then answer STARTED and nothing more. When it has ended, run in the foreground: echo seen > seen.txt"),
    start("Runs a command", "Run exactly this Bash command in the foreground: sleep 30; echo ended > command.txt . After it, in a second call, run: echo after > after.txt . Then answer DONE."),
    start("Thinks", "Write a story of 3000 words on a harbour. Use no tools."),
    start("Has a long command", "Run exactly this Bash command in the foreground: sleep 97.31; echo late > late.txt . Then answer DONE."),
  ]);
  await Promise.all([
    comes("one waits for its background task", async () => { const s = await one(wakes); return s.status.state === "idle" && s.status.background === 1; }),
    comes("one runs its command", async () => (await one(runs)).tool?.name === "Bash"),
    comes("one runs a long command", async () => (await one(long)).tool?.name === "Bash" && isAlive()),
    comes("one writes", async () => { const s = await one(thinks); return s.status.state === "working" && !s.tool; }),
  ]);

  await click("Pause all work");
  await until("the island says what will happen", says("stops at once", "[role=dialog]"));
  isTrue("it names the two that first end their command", await evaluate(says("2 first end the command that runs", "[role=dialog]")));
  await shot("1-ask");
  await key("Enter");
  await until("the island says Paused", says("Paused", ".island"));
  const paused = Date.now();
  await comes("the one that writes is stopped", async () => (await stateOf(thinks)) === "idle", 6_000);
  console.log(`     after ${((Date.now() - paused) / 1000).toFixed(1)} s`);
  isTrue("the command still runs", !made("command.txt") && (await stateOf(runs)) === "working");
  await shot("2-paused");
  await click("Paused");
  await click("Cut off the command of Has a long command now", { within: "[role=dialog]" });
  await comes("the long command is cut off, and its agent is stopped", async () => !isAlive() && (await stateOf(long)) === "idle", 8_000);
  isTrue("the other command still runs", !made("command.txt") && (await stateOf(runs)) === "working");
  await key("Escape");
  await comes("the command ended by itself, and then its agent was stopped", async () => made("command.txt") && (await stateOf(runs)) === "idle", 40_000);
  isTrue("it did not take its next step", !made("after.txt"));

  await type(first, "Answer with the one word HARBOUR.");
  await comes("the Operator's own word gets its answer", async () => (await terminal(first)).split("HARBOUR").length > 2 && (await stateOf(first)) === "idle");
  await comes("the background task ended", async () => made("woken.txt"), 50_000);
  await wait(limitUnderLoad(4_000));
  isTrue("the agent that it woke stands still and did nothing", (await stateOf(wakes)) === "idle" && !made("seen.txt"));

  await stopCore();
  await startCore();
  await until("the pause stands after a restart of the core", says("Paused", ".island"), 20_000);
  await comes("the sessions are back at rest", async () => (await Promise.all([thinks, runs, wakes, long].map(stateOf))).every((s) => s === "idle"), 30_000);
  isTrue("nothing went on by itself", !made("after.txt") && !made("seen.txt") && !made("late.txt"));
  await click("Paused");
  await until("the island says whom the pause stopped before the restart", says("4 are paused", "[role=dialog]"));
  for (const name of ["Thinks", "Runs a command", "Is woken", "Has a long command"]) isTrue(`it names “${name}”`, await evaluate(says(name, "[role=dialog]")));
  await shot("3-what-stands");
  await key("Escape");

  await click("Go on", { within: ".island" });
  await comes("the one with the command takes its next step", async () => made("after.txt"), 60_000);
  await comes("the one that was woken takes up what its task said", async () => made("seen.txt"), 60_000);
  await until("the island says no word of a pause", `!${says("Paused", ".island")}`);
  await shot("4-goes-on");
});
