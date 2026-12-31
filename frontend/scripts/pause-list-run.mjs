import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { agentsScene } from "./agents-scene.mjs";
import { wait } from "./scratch.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/pause-list-run.mjs <empty folder with a short path>");
const { at, env, get, post, comesUp, startsMain, mainOf, isSeen, evaluate, shot, click, key, isTrue, run, coreLog } = await agentsScene(folder, "pause-list");

const sessions = () => get("/api/sessions");
const one = async (id) => (await sessions()).find((s) => s.id === id);
async function comes(what, holds) {
  for (let i = 0; i < 200; i++) {
    if (await holds()) return isTrue(what, true);
    await wait(100);
  }
  throw new Error(`not seen: ${what}\n${JSON.stringify(await sessions(), null, 1)}`);
}
const is = (id, state) => comes(`${id} is ${state}`, async () => (await one(id))?.status?.state === state);
const asAnAgent = (path, body) =>
  new Promise((done, fail) => {
    request({ socketPath: at(`run/booster-${env.BOOSTER_INSTANCE}/core.sock`), path, method: "POST" }, (r) => done(r.statusCode)).on("error", fail).end(JSON.stringify(body));
  });
async function starts(agent, name, prompt) {
  const made = await fetch(`${await base()}/api/sessions`, { method: "POST", body: JSON.stringify({ kind: "claude", dir: at("home/code", agent), kalfaAgent: agent, kalfaRole: "worker", prompt, size: { cols: 90, rows: 30 } }) });
  const { id } = await made.json();
  await post(`/api/sessions/${id}/name`, { name });
  return id;
}
const base = async () => evaluate("location.origin");
const says = (id, text) => post(`/api/sessions/${id}/prompt`, { text, submit: true });
const part = (title) => `([...document.querySelectorAll(".pause-list section")].find((s) => s.querySelector("h3").innerText.includes(${JSON.stringify(title)}))?.innerText.replace(/\\s+/g, " ") ?? "")`;
const row = (id) => `document.querySelector('.atree [data-session="${id}"]')`;
const cutIn = (name) => `[...document.querySelectorAll(".pause-list li")].find((l) => l.innerText.includes(${JSON.stringify(name)}))?.querySelector(".cut")`;
const closed = () => isSeen("the island is closed", `!document.querySelector(".pause-face")`);

await run(async () => {
  await comesUp();
  for (const name of ["harbor", "ledger", "tally", "lighthouse"]) await startsMain(name);
  const mains = Object.fromEntries(await Promise.all(["harbor", "ledger", "tally", "lighthouse"].map(async (name) => [name, (await mainOf(name)).id])));
  const tests = await starts("harbor", "Open at 7", "run: npm test");
  const night = await starts("harbor", "Night colours", "think");
  const tables = await starts("tide-table", "Sheet at 7", "run: make tables");
  await says(mains.ledger, "ask: Do I close December with the two open bills?");
  await says(mains.tally, "think");
  await says(mains.lighthouse, "task");
  for (const id of [tests, night, tables, mains.tally]) await is(id, "working");
  await comes("one has a background task", async () => (await one(mains.lighthouse)).shown?.background === 1);
  await is(mains.ledger, "waiting");
  await wait(500);

  await click("Pause all work");
  await isSeen("two stop at once", `${part("stop at once")}.startsWith("2 stop at once") && ${part("stop at once")}.includes("Night colours")`);
  await isSeen("two first end their command", `${part("first end")}.includes("npm test") && ${part("first end")}.includes("make tables")`);
  await isSeen("one asks", `${part("asks you")}.includes("Do I close December with the two open bills?")`);
  isTrue("nothing can be cut before the pause", !(await evaluate(`!!document.querySelector(".pause-list .cut")`)));
  await shot("1-ask");
  await key("Enter");
  await closed();
  await is(night, "idle");
  await is(mains.tally, "idle");
  await wait(1500);
  isTrue("both commands run on", (await one(tests)).status.state === "working" && (await one(tables)).status.state === "working");
  await isSeen("a stopped worker has two bars", `!!${row(night)}?.querySelector(".state.paused")`);
  await isSeen("a worker names the command that it ends", `${row(tests)}?.innerText.includes("ends npm test")`);
  await isSeen("a stopped main session has the bars in its header", `!!document.querySelector('[aria-label="The Agent tally"] .tile .state.paused')`);
  isTrue("the one that asks has no bars", !(await evaluate(`!!document.querySelector('[aria-label="The Agent ledger"] .state.paused')`)));
  const told = await asAnAgent(`/api/sessions/${night}/prompt`, { text: "take the darker blue", submit: true });
  isTrue(`an agent's prompt is taken (${told})`, told === 200);
  isTrue("no agent cuts a command off", (await asAnAgent("/api/pause/cut", { session: tables })) === 403);
  await shot("2-paused");

  await click("Later");
  await click("Paused", { within: ".island" });
  await isSeen("two still end a command", `${part("still end")}.startsWith("2 still end a command")`);
  await isSeen("two are paused", `${part("are paused")}.startsWith("2 are paused")`);
  await isSeen("the background task runs on", `document.querySelector(".pause-list").innerText.includes("A background task of") && !document.querySelector('[aria-label="The Agent lighthouse"] .state.paused')`);
  await isSeen("the prompt waits for Go on", `${part("Waits for Go on")}.includes("1 prompt for Night colours")`);
  await shot("3-what-stands");
  await evaluate(`${cutIn("Sheet at 7")}.click()`);
  await is(tables, "idle");
  await isSeen("the one that was cut is paused now", `${part("are paused")}.includes("Sheet at 7")`);
  isTrue("the other command runs on", (await one(tests)).status.state === "working");
  await shot("4-cut");
  writeFileSync(at("home/ends npm test"), "");
  await is(tests, "idle");
  await isSeen("nothing ends a command any more", `!${part("still end")} && ${part("are paused")}.startsWith("4 are paused")`);
  await shot("5-all-stands");

  await key("Enter");
  await closed();
  await isSeen("the bars are gone", `!document.querySelector(".atree .state.paused")`);
  const talks = () => readdirSync(at("home/conversations")).map((f) => readFileSync(at("home/conversations", f), "utf8"));
  const toldToGoOn = (talk) => talk.includes("you: The Operator paused all work, and the pause is over.");
  await comes("each of the four was told to go on, and the one that asks was not", async () => talks().filter(toldToGoOn).length === 4 && !talks().some((t) => t.includes("December") && toldToGoOn(t)));
  await comes("the agent's prompt came after it", async () => talks().some((t) => t.indexOf("you: take the darker blue") > t.indexOf("you: The Operator paused all work") && toldToGoOn(t)));
  await shot("6-goes-on");
  isTrue("the core stopped each of them once", (coreLog().match(/the pause stopped its turn/g) ?? []).length === 4);
});
