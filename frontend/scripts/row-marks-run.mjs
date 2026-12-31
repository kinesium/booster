import { agentsScene } from "./agents-scene.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/row-marks-run.mjs <empty folder with a short path>");
const { base, at, boosterIn, writesRequests, get, post, header, isSeen, middleOf, mouse, clicks, mainOf, openingEnds, opens, comesUp, startsMain, send, evaluate, shot, until, isTrue, run } = await agentsScene(folder, "row-marks");

const groupOf = (name) => `document.querySelector('[aria-label="The Agent ${name}"]')`;
const colourOf = (name) => `getComputedStyle(${header(name)}.querySelector(".pmark")).backgroundColor`;
const rowOf = (name) => `[...document.querySelectorAll(".atree .gr")].find((r) => r.querySelector(".name").innerText === ${JSON.stringify(name)})`;
const drawn = (agent) => `(() => {
  const agents = Object.fromEntries(["harbor", "ledger"].map((name) => [getComputedStyle(document.querySelector('.to-main[data-agent="' + name + '"] .pmark')).backgroundColor, name]));
  return [...${groupOf(agent)}.querySelectorAll(".gr")].map((r) => {
    const [kind, sign, state] = [".kind", ".kind > i", ".kind > .state"].map((s) => r.querySelector(s));
    const word = r.querySelector(".end")?.innerText;
    return (r.matches(".d1") ? "  " : "") + [kind.classList[1], agents[getComputedStyle(sign).backgroundColor], state.classList[1], r.querySelector(".name").innerText + (word ? ": " + word : "")].join(" | ");
  }).join("\\n");
})()`;
const stands = async (what, agent, rows) => isSeen(`${what}\n${rows.map((r) => `       ${r}`).join("\n")}`, `${drawn(agent)} === ${JSON.stringify(rows.join("\n"))}`);
const counts = (name) => `(${groupOf(name)}.querySelector(".counts")?.getAttribute("aria-label") ?? "")`;

async function starts(title, { agent, role, by, prompt, state }) {
  const id = boosterIn(by, "new", "-kind", "claude", "-dir", at("home/code", agent), ...(role ? ["-agent", agent, "-role", role] : []), "-prompt", prompt).split(/\s/).at(-1);
  await post(`/api/sessions/${id}/name`, { name: title });
  await until(`${title} is ${state}`, `fetch("/api/sessions").then((r) => r.json()).then((all) => all.some((s) => s.id === ${JSON.stringify(id)} && (s.shown ?? s.status)?.state === ${JSON.stringify(state)}))`);
  return id;
}

const sentBy = (session) => (id, summary, more = {}) => ({
  id, summary, from: { agent: "ledger", session: { host: "booster", id: session } }, to: "harbor", status: "open", hops: 1, created: "2026-12-31T09:00:00Z", last: { verb: "request", by: "ledger", at: "2026-12-31T09:00:00Z" }, ...more,
});
const on = (session) => ({ status: "taken", sessions: { receiver: { host: "booster", id: session } } });
const reads = async (requests) => {
  writesRequests(requests);
  await get("/api/agents?refresh=1");
  await evaluate("window.isOld = true");
  await send("Page.reload");
  await until("the page is there again", `!window.isOld && !!${header("harbor")}`);
  await openingEnds();
};

await run(async () => {
  await comesUp();
  await Promise.all(["harbor", "ledger"].map(startsMain));
  const [harbor, ledger] = [(await mainOf("harbor")).id, (await mainOf("ledger")).id];
  await starts("A calmer arrivals board", { agent: "harbor", role: "worker", by: harbor, prompt: "work", state: "working" });
  const plan = await starts("Berths that wait", { agent: "harbor", role: "orchestrator", by: harbor, prompt: "wait", state: "idle" });
  await starts("What holds a berth", { agent: "harbor", role: "worker", by: plan, prompt: "work", state: "working" });
  await starts("The guided tour", { agent: "harbor", prompt: "ask: Do you want a list of old tours?", state: "waiting" });
  const tides = await starts("The tides inside harbor", { agent: "ledger", role: "orchestrator", by: ledger, prompt: "wait", state: "idle" });
  const asked = await starts("The tides go by themselves", { agent: "harbor", role: "request", prompt: "wait", state: "idle" });
  const request = sentBy(tides);
  const taken = request("tides", "Harbor sends the tides by itself", on(asked));
  const rules = "Harbor takes the new release rules";
  await reads([taken]);
  await starts("The tide sign", { agent: "harbor", role: "worker", by: asked, prompt: "work", state: "working" });
  await reads([taken, request("rules", rules, { waits: "operator" }), request("lamp", "A lamp for the pier")]);

  await opens("harbor");
  const harborsOwn = ["worker | harbor | working | A calmer arrivals board", "orchestrator | harbor | waits | Berths that wait", "  worker | harbor | working | What holds a berth"];
  const ofRequest = ["request | ledger | waits | The tides go by themselves", "  worker | ledger | working | The tide sign"];
  const tour = "yours | harbor | waiting | The guided tour: asks";
  await stands("each row says its type, the Agent that the work is for, and its state; one that waits for a release is there, and one that nobody works on is not", "harbor", [...harborsOwn, ...ofRequest, `request | ledger | waiting | ${rules}: waits`, tour]);
  isTrue("the two Agents have two colours", await evaluate(`${colourOf("harbor")} !== ${colourOf("ledger")}`));
  isTrue("a mark says the same in words", (await evaluate(`[...${groupOf("harbor")}.querySelectorAll(".kind > i")].map((i) => i.title).join()`)) === "Worker,Orchestrator,Worker,Request for ledger,Worker for ledger,Request for ledger,Your own session");
  await shot("1-the-types");

  await opens("ledger");
  await stands("the Agent that sent the requests has its own row alone, which waits", "ledger", ["orchestrator | ledger | waits | The tides inside harbor"]);
  await isSeen("a shut header counts the one that waits for the release, and each row once", `${counts("harbor")} === "2 ask, 3 work"`);
  await shot("2-the-sender");
  await opens("harbor");
  isTrue("the sender counts nothing of them", (await evaluate(counts("ledger"))) === "");

  await mouse("mouseMoved", await middleOf(rowOf(rules)), { button: "none" });
  await isSeen("the card of the one that waits says so", `document.querySelector(".tree-card.waiting")?.innerText.includes("Waits for your release")`);
  await shot("3-its-card");
  await clicks(rowOf("The tides go by themselves"));
  await isSeen("a click on a request opens the session that works on it", `${rowOf("The tides go by themselves")}.getAttribute("aria-current") === "true"`);

  const released = await starts("The new release rules", { agent: "harbor", role: "request", prompt: "work", state: "working" });
  await reads([taken, request("rules", rules, on(released))]);
  await opens("harbor");
  await stands("released, it is the row of the session that works on it, in its place", "harbor", [...harborsOwn, ...ofRequest, "request | ledger | working | The new release rules", tour]);
  await shot("4-released");

  await fetch(`${base}/api/settings/theme`, { method: "PUT", body: JSON.stringify("frost") });
  await until("the light theme is on", `document.documentElement.dataset.ground === "light"`);
  await shot("5-light");
});
