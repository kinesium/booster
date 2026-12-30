import { threadScene } from "./thread-scene.mjs";

const { run, eventually, coreLog, isTrue, steps, holdsNewSessions, isHeld, startsOwners, harbor, get, post, sessions, startsSession, promptsOf, runAs } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h"] });
const [when = "after", role = "worker"] = process.argv.slice(4);
if (!["before", "after"].includes(when) || !["worker", "orchestrator"].includes(role)) throw new Error("after the kalfa: before or after, which says where booster new is held, then worker or orchestrator");
if (!startsOwners) throw new Error("this kalfa starts no owner");

const limit = 120_000;
const name = role === "worker" ? "feat-a-lamp-for-the-pier" : "a-lamp-for-the-pier";
const tasksNow = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: harbor })).tasks.filter((t) => t.id.startsWith(name));
const ownersNow = async () => (await sessions()).filter((s) => s.kalfaRole === role);

await steps(async () => {
  run("booster", ["project", "add", "-name", "harbor", harbor]);
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the main session had its prompt", async () => promptsOf(main.id).length === 1);
  await get("/api/agents?refresh=1");
  const card = await post("/api/cards", { project: "harbor", text: "a lamp for the pier" });
  runAs(main, "booster", ["card", "shape", "-title", "A lamp for the pier", "-owner", role, card.id]);
  const workNow = async () => {
    const { column, work } = await get(`/api/cards/${card.id}`);
    return column === "work" && work;
  };
  const answered = () => /session (\S+) is the owner of the card/.exec(coreLog())?.[1];

  holdsNewSessions(true, when);
  const began = Date.now();
  await post(`/api/cards/${card.id}/place`, { column: "ready" });
  await eventually(`the start is held ${when} booster made the session`, async () => isHeld() && tasksNow().length === 1, 30_000);
  const early = await ownersNow();
  isTrue(`held ${when} booster made the session: ${early.length} there, and no answer of kalfa`, early.length === (when === "after" ? 1 : 0) && !answered());
  await eventually("the card says that its owner starts, or shows the session that is there already", async () => {
    const work = await workNow();
    return work.starting || (early.length === 1 && work.session === early[0].id);
  });
  await eventually("the core ends the start at its limit", async () => coreLog().includes("did not answer within 2m0s"), limit + 20_000);
  const lasted = Date.now() - began;
  isTrue(`the core ended it after ${Math.round(lasted / 1000)} s`, lasted >= limit);
  holdsNewSessions(false);
  const id = await eventually("the start goes on by itself, and kalfa names the session", async () => answered(), 40_000);
  await eventually("the card has that session", async () => (await workNow()).session === id);
  await eventually("its owner had its prompt", async () => promptsOf(id).length > 0);
  isTrue("there is one Task and one session, with one prompt", tasksNow().length === 1 && (await ownersNow()).map((s) => s.id).join() === id && promptsOf(id).length === 1);
  isTrue("a session that was there already is the one that goes on", early.every((s) => s.id === id));
  isTrue("the main session began no turn", promptsOf(main.id).length === 1);
});
process.exit();
