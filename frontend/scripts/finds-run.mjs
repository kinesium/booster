import { writeFileSync } from "node:fs";
import { autonomousScene } from "./autonomous-scene.mjs";
import { wait } from "./scratch.mjs";

const { at, run, steps, base, send, shot, until, click, isTrue, startCore, stopCore, lines, cards, eventually, inColumn, noteOf, opensHarbor, mark, keep } = await autonomousScene({ waits: 1_000 });

await steps(async () => {
  const finds = [{ title: "The buoy has no light", isTied: true }, { title: "The pier has no number" }];
  writeFileSync(at("home/finds"), JSON.stringify(finds));
  run("booster", ["project", "add", "-name", "harbor", at("home/code/harbor")]);
  await send("Page.reload");
  await click("Board");
  await opensHarbor();
  const words = "the search box finds a boat by its name";
  await mark(words);
  const own = await keep(words);

  const found = async () => (await cards()).filter((c) => finds.some((f) => f.title === c.title));
  const places = new Set();
  let looks = true;
  const looking = (async () => {
    for (; looks; await wait(100)) for (const c of await found().catch(() => [])) places.add(c.column);
  })();
  const result = await inColumn(words, "you");
  const both = await eventually("both finds are cards", async () => ((list) => list.length === 2 && list)(await found()));
  const [tied] = lines().filter((l) => l.kind === "kalfa" && l.args.includes("add"));
  isTrue("the worker named its own Task on one of them, and kalfa took it", tied.status === 0 && tied.args.at(-1) === result.task.id);
  await eventually("kalfa has neither tied to a Task", async () => both.every((c) => !noteOf(c.id).task));

  const stands = async (when) => {
    const now = await found();
    isTrue(`${when} both stand in Inbox, guided and with no Task`, now.length === 2 && now.every((c) => c.column === "inbox" && c.agents && !c.mode && !c.task && !c.work));
  };
  await stands("beside the result");
  const inForYou = (await cards()).filter((c) => c.column === "you").map((c) => c.id);
  isTrue("For you has one card for that Task", inForYou.join() === own.id && noteOf(own.id).task.id === result.task.id);
  await until("the row From agents", `document.body.innerText.includes("From agents")`);
  await shot("1-finds");
  looks = false;
  await looking;
  isTrue(`no look in between saw one elsewhere: ${[...places].join()}`, [...places].join() === "inbox");

  await stopCore();
  await startCore();
  await inColumn(words, "you");
  await stands("after another start of the core");
  const accepted = await fetch(`${base}/api/cards/${own.id}/close`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ how: "accepted" }) });
  isTrue("the result is accepted", accepted.ok);
  await stands("once the result is accepted");
});
process.exit();
