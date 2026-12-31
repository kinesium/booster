import { execFileSync, spawnSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { limitUnderLoad, openPage, scratchHome, wait } from "./scratch.mjs";

const [folder, name = "pi"] = process.argv.slice(2);
if (!folder || !["pi", "castro"].includes(name)) throw new Error("usage, after make build: node frontend/scripts/pause-pi-run.mjs <empty folder with a short path> [pi|castro]. It runs the installed program with a scripted model, which costs nothing");
const program = execFileSync("/usr/bin/which", [name], { encoding: "utf8" }).trim();
const { at, env } = scratchHome(resolve(folder), `pause-${name}`);
const model = at("home/model.ts");
writeFileSync(model, `
import { writeFileSync } from "node:fs";
import { fauxAssistantMessage, fauxProvider, fauxText, fauxToolCall } from "@earendil-works/pi-ai";
const wordsOf = (content) => (typeof content === "string" ? content : content.map((part) => part.text ?? "").join(""));
const says = (text) => fauxAssistantMessage([fauxText(text)]);
const runs = (command) => fauxAssistantMessage([fauxToolCall("bash", { command })]);
const thinks = (signal) => new Promise((done) => { if (signal?.aborted) return done(); const t = setTimeout(done, 120_000); signal?.addEventListener("abort", () => { clearTimeout(t); done(); }); });
async function answerTo(context, options) {
  await new Promise((done) => setTimeout(done, 1000));
  const last = context.messages.at(-1);
  const asked = context.messages.filter((m) => m.role === "user").map((m) => wordsOf(m.content));
  if (asked.at(-1) === "read a lot" && context.messages.filter((m) => m.role === "toolResult").length < 4) return runs("yes 'The harbour has a long pier, and the lamp at its end is lit in every night of the year.' | head -c 48000");
  if (last.role === "toolResult") return asked.at(-1).startsWith("run: ") && context.messages.at(-2).content.some((part) => part.arguments?.command?.startsWith("sleep")) ? runs("echo after > after.txt") : says("It is done.");
  const words = asked.at(-1);
  if (words.startsWith("The user asked to hand off now")) return says("## What I was doing\\n\\nI thought.\\n\\n## What comes next\\n\\nI think on.");
  if (words.includes("hand off now")) { writeFileSync("handoff.txt", words); await thinks(options?.signal); return says("## What I was doing\\n\\nNothing."); }
  if (words === "think") { await thinks(options?.signal); return says("Thought."); }
  if (words.startsWith("run: ")) return runs(words.slice(5));
  if (words.startsWith("The Operator paused all work")) return runs(asked.includes("think") ? "echo thought > thought.txt" : "echo went-on >> went-on.txt");
  return says("Heard: " + words.slice(0, 200));
}
export default function (pi) {
  const faux = fauxProvider({ provider: "booster-test", models: [{ id: "scripted", name: "Scripted" }] });
  pi.registerProvider({ ...faux.provider, name: "Scripted", auth: { apiKey: { name: "key", login: async () => ({ type: "api_key", key: "scripted" }), resolve: async ({ credential }) => (credential?.key ? { auth: { apiKey: credential.key } } : undefined) } } });
  faux.setResponses(Array.from({ length: 50 }, () => answerTo));
}
`);
mkdirSync(at(`home/.${name}/agent`), { recursive: true });
writeFileSync(at(`home/.${name}/agent/auth.json`), '{"booster-test":{"type":"api_key","key":"scripted"}}');
writeFileSync(at("bin", name), `#!/bin/bash\nexport PI_OFFLINE=1 PI_TELEMETRY=0 CASTRO_RELEASES_URL=http://127.0.0.1:1\nexec "${program}" -e "${model}" --model booster-test/scripted "$@"\n`);
chmodSync(at("bin", name), 0o755);
if (name === "castro") {
  writeFileSync(at("home/.castro/kalfa.json"), '{"use":"off"}');
  writeFileSync(at("home/.castro/config.toml"), "[handoff]\nthreshold = 30_000\n");
}
const harbour = at("home/code/harbour");
mkdirSync(harbour);
execFileSync("git", ["init", "-q"], { cwd: harbour, env });

const { base, evaluate, shot, until, click, key, says, isTrue, run } = await openPage({ at, env });
const sessions = async () => (await fetch(`${base}/api/sessions`)).json();
const one = async (id) => (await sessions()).find((s) => s.id === id);
const made = (file) => existsSync(join(harbour, file));
const isAlive = (command) => spawnSync("pgrep", ["-f", `^${command}$`]).status === 0;
async function comes(what, holds, limit = 20_000) {
  const end = Date.now() + limitUnderLoad(limit);
  while (Date.now() < end) {
    if (await holds()) return isTrue(what, true);
    await wait(100);
  }
  await shot("failed");
  throw new Error(`not seen: ${what}\n${JSON.stringify(await sessions(), null, 1)}`);
}
async function starts(called, prompt) {
  const res = await fetch(`${base}/api/sessions`, { method: "POST", body: JSON.stringify({ kind: name, dir: harbour, prompt, size: { cols: 100, rows: 30 } }) });
  const { id } = await res.json();
  await fetch(`${base}/api/sessions/${id}/name`, { method: "POST", body: JSON.stringify({ name: called }) });
  return id;
}

await run(async () => {
  const state = async (id) => (await one(id)).status?.state;
  const thinks = await starts("Thinks", "think");
  await comes("one thinks", async () => (await state(thinks)) === "working");
  const rests = name === "castro" ? await starts("Rests", "run: echo rested > rested.txt") : undefined;
  if (rests) await comes("one is at rest", async () => made("rested.txt") && (await state(rests)) === "idle");
  const ends = await starts("Ends a command", "run: sleep 14; echo ended > ended.txt");
  const long = await starts("Has a long command", "run: sleep 98.41; echo late > late.txt");
  for (const id of [ends, long]) await comes("one runs a command, and says which", async () => (await one(id)).tool?.detail?.startsWith("sleep"));
  await click("Pause all work");
  await until("the island tells them apart", says("2 first end the command that runs", "[role=dialog]"));
  await key("Enter");
  await until("the island says Paused", says("Paused", ".island"));
  await comes("the one that thinks is stopped", async () => (await state(thinks)) === "idle", 6_000);
  isTrue("the commands still run", !made("ended.txt") && isAlive("sleep 98.41"));
  await click("Paused");
  await click("Cut off the command of Has a long command now", { within: "[role=dialog]" });
  await comes("the long command is cut off, and its agent is stopped", async () => !isAlive("sleep 98.41") && (await state(long)) === "idle", 8_000);
  await comes("the other command ended by itself, and then its agent was stopped", async () => made("ended.txt") && (await state(ends)) === "idle", 25_000);
  await wait(2_000);
  isTrue("nobody took a next step", !made("after.txt") && !made("late.txt") && !made("thought.txt"));
  await until("the island says who is paused", says("3 are paused", "[role=dialog]"));
  isTrue("nothing ends a command any more", !(await evaluate(says("Cut off now", "[role=dialog]"))));
  await shot("1-paused");
  if (name === "castro") {
    const before = (await one(thinks)).agent;
    await fetch(`${base}/api/sessions/${thinks}/prompt`, { method: "POST", body: JSON.stringify({ text: "/handoff", submit: true }) });
    await comes("the Operator's /handoff moves a paused session to a new conversation", async () => (await one(thinks)).agent !== before && (await state(thinks)) === "idle");
    await wait(2_000);
    isTrue("the moved session took no next step", !made("thought.txt"));
    await until("the moved session is still paused", says("3 are paused", "[role=dialog]"));
    await shot("1-paused-handed-off");
    const atRest = (await one(rests)).agent;
    await fetch(`${base}/api/sessions/${rests}/prompt`, { method: "POST", body: JSON.stringify({ text: "read a lot", submit: true }) });
    await comes("castro begins a handoff by itself after the Operator's prompt", () => made("handoff.txt"), 30_000);
    await comes("that handoff is stopped", async () => (await state(rests)) === "idle", 6_000);
    await wait(2_000);
    isTrue("it goes on in its conversation", (await one(rests)).agent === atRest && (await state(rests)) === "idle");
    await until("an agent whose handoff was stopped is not paused, since it had no work", says("3 are paused", "[role=dialog]"));
    await shot("1-paused-handoff-stopped");
  }
  await key("Enter");
  await comes("each goes on", async () => made("thought.txt") && made("went-on.txt") && readFileSync(join(harbour, "went-on.txt"), "utf8").trim().split("\n").length === 2, 30_000);
  await comes("all are at rest", async () => (await Promise.all([thinks, ends, long].map(state))).every((s) => s === "idle"));
  if (rests) {
    await wait(3_000);
    isTrue("the one at rest was not told to go on", readFileSync(join(harbour, "went-on.txt"), "utf8").trim().split("\n").length === 2 && (await state(rests)) === "idle");
  }
  await shot("2-goes-on");
});
