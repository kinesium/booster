import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { root, wait } from "./scratch.mjs";
import { pauseScene } from "./pause-scene.mjs";

const { harbour, env, one, terminal, stateOf, comes, start, made, trusted, shot, until, click, key, says, isTrue, run, coreLog } = await pauseScene("Bash,Agent,CronCreate,SendMessage");
const lines = (file) => (made(file) ? readFileSync(join(harbour, file), "utf8").trim().split("\n").length : 0);

await run(async () => {
  const first = await trusted();
  const asAgent = (...args) => execFileSync(join(root, "bin/booster"), args, { env: { ...env, BOOSTER_SESSION_ID: first, BOOSTER_SOCKET: coreLog().match(/listening: unix ([^,]+),/)[1] }, encoding: "utf8" });
  const [sub, wakes] = await Promise.all([
    start("Has a subagent", "Start one subagent with the Agent tool, run_in_background true, type general-purpose, and this task: 'Run this Bash command fourteen times, each in its own call, one after the other: echo b >> begun.txt; sleep 5; echo e >> ended.txt . Then answer FINISHED.' Then answer STARTED and nothing more."),
    start("Wakes itself", "Look at the clock with date. Then use CronCreate to plan one single, not recurring, run at the next full minute that is at least 70 seconds from now. Its prompt is: Run the Bash command: echo fired > fired.txt . Then answer PLANNED and nothing more."),
  ]);
  await comes("a background subagent works, and the turn of its agent is over", async () => (await one(sub)).status.rests && lines("ended.txt") >= 1, 60_000);
  await comes("one planned its wakeup", async () => (await stateOf(wakes)) === "idle" && /PLANNED/.test((await terminal(wakes)).split("PLANNED and nothing more").pop()), 60_000);

  const running = lines("begun.txt");
  await click("Pause all work");
  await until("the island asks", says("Pause all", "[role=dialog]"));
  await key("Enter");
  await until("the island says Paused", says("Paused", ".island"));
  await comes("the subagent is stopped", async () => (await one(sub)).subagents.every((a) => a.ended) && (await stateOf(sub)) === "idle", 30_000);
  const begun = lines("begun.txt");
  isTrue(`its command from before the pause ended by itself (${running} begun before, ${begun} in all, ${lines("ended.txt")} ended)`, lines("ended.txt") >= running);

  asAgent("prompt", first, "Run the Bash command: echo told > told.txt");
  asAgent("new", "-kind", "claude", "-dir", harbour, "-prompt", "Run the Bash command: echo built > built.txt");
  await comes("the wakeup came", async () => coreLog().includes(`session ${wakes}: the pause stopped its turn`), 130_000);
  await wait(6_000);
  isTrue("the agent that woke itself did nothing", !made("fired.txt") && (await stateOf(wakes)) === "idle");
  isTrue("what an agent sent waits for the pause", (await one(first)).waiting?.reason === "pause" && !made("told.txt"));
  isTrue("the worker that an agent started did nothing", !made("built.txt"));
  isTrue("the subagent did not go on", lines("begun.txt") === begun);
  await shot("1-all-stands-still");

  await click("Go on", { within: ".island" });
  await comes("the prompt from an agent is done", async () => made("told.txt"), 60_000);
  await comes("the worker begins", async () => made("built.txt"), 60_000);
  await comes("the wakeup is taken up", async () => made("fired.txt"), 60_000);
  await comes("the subagent's work goes on", async () => lines("begun.txt") > begun, 90_000);
  await shot("2-goes-on");
});
