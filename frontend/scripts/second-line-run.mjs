import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { agentsScene } from "./agents-scene.mjs";
import { root } from "./scratch.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/second-line-run.mjs <empty folder with a short path>");
const { base, at, boosterIn, post, header, isSeen, middleOf, mouse, mainOf, opens, comesUp, startsMain, send, evaluate, shot, until, isTrue, run } = await agentsScene(folder, "second-line", { args: ["-brief-sessions"], model: join(root, "frontend/scripts/second-line-model.mjs") });

const rowOf = (name) => `[...document.querySelectorAll(".atree .gr")].find((r) => r.querySelector(".name")?.innerText === ${JSON.stringify(name)})`;
const lineOf = (name) => `(() => { const l = ${rowOf(name)}?.querySelector(".now"); return l && [l.classList[1], l.lastChild.textContent].join(" | "); })()`;
const says = (what, name, line, within) => until(what, `${lineOf(name)} === ${JSON.stringify(line)}`, within).then((seen) => isTrue(`${what}: ${line}`, !!seen));
const colourOf = (expression) => evaluate(`getComputedStyle(${expression}).color`);
const runs = () => (existsSync(at("home/model-runs")) ? readFileSync(at("home/model-runs"), "utf8").trim().split("\n").map((l) => JSON.parse(l)) : []);
const setting = (name, value) => fetch(`${base}/api/settings/${name}`, { method: "PUT", body: JSON.stringify(value) });

async function starts(title, { by, role, prompt, state }) {
  const id = boosterIn(by, "new", "-kind", "claude", "-dir", at("home/code/harbor"), ...(role ? ["-agent", "harbor", "-role", role] : []), "-prompt", prompt).split(/\s/).at(-1);
  await post(`/api/sessions/${id}/name`, { name: title });
  await until(`${title} is ${state}`, `fetch("/api/sessions").then((r) => r.json()).then((all) => all.some((s) => s.id === ${JSON.stringify(id)} && (s.shown ?? s.status)?.state === ${JSON.stringify(state)}))`);
  return id;
}

await run(async () => {
  await comesUp();
  await evaluate(`(() => { const f = window.fetch; window.told = []; window.fetch = (url, o) => { if (String(url).endsWith("/api/briefs/rows")) window.told.push(JSON.parse(o.body).sessions); return f(url, o); }; })()`);
  await setting("sessions.briefs", false);
  await startsMain("harbor");
  const { id: harbor } = await mainOf("harbor");
  const works = await starts("The last piers", { by: harbor, role: "worker", prompt: "run: make charts -j 2 && make lamps", state: "working" });
  const plan = await starts("Berths that wait", { by: harbor, role: "orchestrator", prompt: "wait", state: "idle" });
  await starts("What holds a berth", { by: plan, role: "worker", prompt: "work", state: "working" });
  const tour = await starts("The guided tour", { prompt: "ask: Do you want a list of old tours below the new ones?", state: "waiting" });
  await opens("harbor");

  await says("with no run, the command of the program", "The last piers", "does | runs make charts -j 2");
  await says("one with no tool", "What holds a berth", "does | works");
  await says("the first words of the question", "The guided tour", "asks | Do you want a list…");
  await says("an orchestrator at rest says for what it waits", "Berths that wait", "waits | waits for its part");
  isTrue("no run of the model began", runs().length === 0);
  isTrue("each row has at most five words", await evaluate(`[...document.querySelectorAll(".atree .gr .now")].every((l) => l.lastChild.textContent.split(/\\s+/).length <= 5)`));
  isTrue("only the question is in amber", (await colourOf(`${rowOf("The guided tour")}.querySelector(".now")`)) !== (await colourOf(`${rowOf("The last piers")}.querySelector(".now")`)));
  const heights = `[...document.querySelectorAll(".atree .gr:not(.past)")].map((r) => r.offsetHeight).join()`;
  isTrue(`the rows are 39 px high: ${await evaluate(heights)}`, !!(await until("39 px for each row", `${heights} === "39,39,39,39"`)));
  await shot("1-no-run");

  await setting("sessions.briefs", true);
  await says("with a run, the words of the model", "The last piers", "does | draws the last two piers", 90_000);
  await says("the question in the model's words", "The guided tour", "asks | a list of old tours?");
  await starts("A calmer board", { by: harbor, role: "worker", prompt: "wait", state: "idle" });
  await starts("The night colours", { by: harbor, role: "worker", prompt: "wait", state: "idle" });
  await says("at rest, what is finished", "A calmer board", "rests | the arrivals fit a phone");
  await says("at rest, what the agent said that it waits for", "The night colours", "waits | waits for the checks");
  isTrue("the run reads the command", runs().some((r) => r.name === "The last piers" && r.does.includes("make charts")));
  isTrue("the page tells the core which rows are seen", await evaluate(`window.told.some((ids) => ids.includes(${JSON.stringify(works)}) && ids.includes(${JSON.stringify(tour)}))`));
  await shot("2-with-runs");

  await mouse("mouseMoved", await middleOf(rowOf("The last piers")), { button: "none" });
  await isSeen("its card has the two sentences", `document.querySelector(".tree-card")?.innerText.includes("The piers are drawn")`);
  await shot("3-its-card");
  await mouse("mouseMoved", await middleOf(header("harbor")), { button: "none" });
  await setting("theme", "frost");
  await until("the light theme is on", `document.documentElement.dataset.ground === "light"`);
  await shot("4-light");
  await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 420, deviceScaleFactor: 1, mobile: false });
  await evaluate(`document.querySelector(".agents-tool > .scroll").scrollTo(0, 0); window.told = []; document.dispatchEvent(new Event("visibilitychange"))`);
  isTrue("a row below the edge is not told", await evaluate(`(() => { const s = document.querySelector(".agents-tool > .scroll").getBoundingClientRect(); const seen = [...document.querySelectorAll(".atree .gr[data-session]")].filter((r) => r.getBoundingClientRect().top < s.bottom).map((r) => r.dataset.session); return window.told.length === 1 && String(window.told[0]) === String(seen); })()`));
});
