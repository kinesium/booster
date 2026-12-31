import { execFileSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { homedir, userInfo } from "node:os";
import { join, resolve } from "node:path";
import { limitUnderLoad, openPage, root, scratchHome, wait } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/pause-run.mjs <empty folder with a short path>. It asks the real Claude Code of this account, on its small model");
const { at, env } = scratchHome(scratch, "pause");
const real = execFileSync("/usr/bin/which", ["claude"], { encoding: "utf8" }).trim();
writeFileSync(at("bin/claude"), `#!/bin/bash\nexport HOME="${homedir()}" USER="${userInfo().username}" LOGNAME="${userInfo().username}"\nunset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME\nexec -a claude "${real}" --model haiku --setting-sources project --strict-mcp-config --allowedTools Bash "$@"\n`);
chmodSync(at("bin/claude"), 0o755);
const harbour = at("home/code/harbour");
mkdirSync(harbour);
execFileSync("git", ["init", "-q"], { cwd: harbour, env });
execFileSync("git", ["commit", "-q", "--allow-empty", "-m", "first"], { cwd: harbour, env });

const { base, evaluate, shot, until, click, key, says, isTrue, run, startCore, stopCore } = await openPage({ at, env });
const booster = (...args) => execFileSync(join(root, "bin/booster"), args, { env, encoding: "utf8" });
const api = async (method, path, body) => {
  const res = await fetch(`${base}${path}`, { method, body: body && JSON.stringify(body) });
  if (!res.ok) throw new Error(`${method} ${path}: ${await res.text()}`);
  return res.status === 204 ? null : res.json().catch(() => null);
};
const one = async (id) => (await api("GET", "/api/sessions")).find((s) => s.id === id);
const terminal = (id, does) =>
  new Promise((done, fail) => {
    const ws = new WebSocket(`${base.replace("http", "ws")}/api/sessions/${id}/attach?token=x`);
    ws.binaryType = "arraybuffer";
    ws.onmessage = async ({ data }) => {
      if (typeof data === "string") return;
      ws.onmessage = null;
      await does?.((keys) => ws.send(new TextEncoder().encode(keys)));
      done(new TextDecoder().decode(data));
      ws.close();
    };
    ws.onerror = () => fail(new Error(`no screen of ${id}`));
  });
const type = (id, text) => terminal(id, async (keys) => { keys(text); await wait(600); keys("\r"); await wait(300); });
const stateOf = async (id) => (await one(id))?.status?.state;
async function comes(what, holds, limit = 20_000) {
  const until = Date.now() + limitUnderLoad(limit);
  while (Date.now() < until) {
    if (await holds().catch(() => false)) return isTrue(what, true);
    await wait(150);
  }
  await shot("failed");
  throw new Error(`not seen: ${what}\n${booster("list")}`);
}
async function start(name, text) {
  const { id } = await api("POST", "/api/sessions", { kind: "claude", dir: harbour, prompt: text, size: { cols: 110, rows: 34 } });
  await api("POST", `/api/sessions/${id}/name`, { name });
  return id;
}
const made = (file) => existsSync(join(harbour, file));

await run(async () => {
  const first = await start("Trusts the folder", "Answer with the one word READY.");
  await comes("Claude Code asks for its folder, or knows it", async () => /trust this folder/i.test(await terminal(first)) || (await stateOf(first)) === "idle");
  const asksForTrust = async () => /trust this folder/i.test(await terminal(first));
  const isOnYes = async () => /❯ Yes, I trust/.test(await terminal(first));
  for (let i = 0; i < 8 && (await asksForTrust()) && !(await isOnYes()); i++) await terminal(first, async (keys) => { keys("\x1b[B"); await wait(700); });
  if (await asksForTrust()) {
    isTrue("the answer to its question is Yes", await isOnYes());
    await terminal(first, async (keys) => { keys("\r"); await wait(300); });
  }
  await comes("the first session is at rest", async () => (await stateOf(first)) === "idle");
  isTrue("Claude Code is logged in", !/not logged in/i.test(await terminal(first)));

  const [wakes, runs, thinks] = await Promise.all([
    start("Is woken", "Run this Bash command with run_in_background true: sleep 45; echo bg > woken.txt . Then answer STARTED and nothing more. When it has ended, run in the foreground: echo seen > seen.txt"),
    start("Runs a command", "Run exactly this Bash command in the foreground: sleep 30; echo ended > command.txt . After it, in a second call, run: echo after > after.txt . Then answer DONE."),
    start("Thinks", "Write a story of 3000 words on a harbour. Use no tools."),
  ]);
  await Promise.all([
    comes("one waits for its background task", async () => { const s = await one(wakes); return s.status.state === "idle" && s.status.background === 1; }),
    comes("one runs its command", async () => (await one(runs)).tool?.name === "Bash"),
    comes("one writes", async () => { const s = await one(thinks); return s.status.state === "working" && !s.tool; }),
  ]);

  await click("Pause all work");
  await until("the island says what will happen", says("stops at once", "[role=dialog]"));
  isTrue("it names the one that first ends its command", await evaluate(says("first ends the command that runs", "[role=dialog]")));
  await shot("1-ask");
  await key("Enter");
  await until("the island says Paused", says("Paused", ".island"));
  const paused = Date.now();
  await comes("the one that writes is stopped", async () => (await stateOf(thinks)) === "idle", 6_000);
  console.log(`     after ${((Date.now() - paused) / 1000).toFixed(1)} s`);
  isTrue("the command still runs", !made("command.txt") && (await stateOf(runs)) === "working");
  await shot("2-paused");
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
  await comes("the sessions are back at rest", async () => (await Promise.all([thinks, runs, wakes].map(stateOf))).every((s) => s === "idle"), 30_000);
  isTrue("nothing went on by itself", !made("after.txt") && !made("seen.txt"));
  await click("Paused");
  await until("the island says whom the pause stopped before the restart", says("3 are paused", "[role=dialog]"));
  for (const name of ["Thinks", "Runs a command", "Is woken"]) isTrue(`it names “${name}”`, await evaluate(says(name, "[role=dialog]")));
  await shot("3-what-stands");
  await key("Escape");

  await click("Go on", { within: ".island" });
  await comes("the one with the command takes its next step", async () => made("after.txt"), 60_000);
  await comes("the one that was woken takes up what its task said", async () => made("seen.txt"), 60_000);
  await until("the island says no word of a pause", `!${says("Paused", ".island")}`);
  await shot("4-goes-on");
});
