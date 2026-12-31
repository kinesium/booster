import { wait } from "./scratch.mjs";
import { threadScene } from "./thread-scene.mjs";

const { run, eventually, coreLog, shot, evaluate, until, click, key, says, isTrue, steps, holdsNewSessions, isHeld, startsOwners, harbor, get, post, sessions, promptsOf } = await threadScene({ args: ["-kalfa-places", "-sort-after", "1h"] });
if (!startsOwners) throw new Error("this kalfa starts no owner");

const tasksNow = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: harbor })).tasks;
const labelsIn = (within) => `[...document.querySelectorAll('${within}')].map((b) => b.innerText.split("\\n")[0].trim())`;
const waysNow = () => evaluate(labelsIn(".board-sheet .board-ways button"));

await steps(async () => {
  run("booster", ["project", "add", "-name", "harbor", harbor]);
  await get("/api/agents?refresh=1");
  const card = await post("/api/cards", { project: "harbor", text: "a lamp for the pier" });
  const tile = `[data-card="${card.id}"]`;
  const workNow = async () => {
    const { column, work } = await get(`/api/cards/${card.id}`);
    return column === "work" && work;
  };
  const menuNow = async () => {
    await evaluate(`(() => { const e = document.querySelector('${tile}'), r = e.getBoundingClientRect(); e.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true, clientX: r.x + 20, clientY: r.y + 10 })); })()`);
    await until("the menu of the card", `document.querySelectorAll('[role="menuitem"]').length > 0`);
    const labels = await evaluate(labelsIn('[role="menuitem"]'));
    await key("Escape");
    await until("the menu goes", `document.querySelectorAll('[role="menuitem"]').length === 0`);
    return labels;
  };

  const lastTry = async () => {
    const before = coreLog();
    await wait(2000);
    return coreLog() === before && (await workNow()).lacksOwner && workNow();
  };

  holdsNewSessions(true, "fails");
  await post(`/api/cards/${card.id}/place`, { column: "ready" });
  const failed = await eventually("the start failed after the card had its Task, and is not tried again by itself", lastTry, 30_000);
  isTrue(`the card says why: ${failed.problem}`, failed.problem && !failed.starting && !failed.session && tasksNow().length === 1);
  await click("Board");
  await until("the card stands on the Board", `!!document.querySelector('${tile} .board-name')`);
  isTrue("its menu has Give again before Start a session", /Give again.*Start a session/.test((await menuNow()).join()));
  await evaluate(`document.querySelector('${tile} .board-name').click()`);
  await until("the open card says why", says(failed.problem, ".board-sheet"));
  isTrue("the open card has both too, Give again first", (await waysNow()).join() === "Give again,Start a session");
  await shot("1-did-not-start");

  holdsNewSessions(true, "before");
  await click("Give again", { within: ".board-sheet" });
  await eventually("the owner starts", async () => isHeld() && (await workNow()).starting, 30_000);
  await until("the open card says it", says("Its owner starts", ".board-sheet"));
  isTrue("a card whose owner starts has no such way, open", (await waysNow()).length === 0);
  isTrue("and none in its menu", !(await menuNow()).includes("Give again"));
  await shot("2-starts");

  holdsNewSessions(false);
  const owner = await eventually("the owner works", async () => (await workNow()).session, 30_000);
  await eventually("the owner had its prompt", async () => promptsOf(owner).length === 1);
  await until("the menu leads to its session", `!(${says("Its owner starts", tile)})`);
  isTrue("a card whose owner works has none in its menu", (await menuNow()).includes("Go to its session") && !(await menuNow()).includes("Give again"));
  isTrue("and none open", !(await waysNow()).includes("Give again"));
  isTrue("one Task and one session did it", tasksNow().length === 1 && (await sessions()).filter((s) => s.kalfaRole === "worker").length === 1);
  await shot("3-works");
});
process.exit();
