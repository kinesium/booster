import { writeFileSync } from "node:fs";
import { threadScene } from "./thread-scene.mjs";

const { at, run, eventually, send, evaluate, shot, until, click, isTrue, steps, harbor, get, sessions, startsSession, promptsOf, kalfaAs, gives, closes, hasAgent } = await threadScene({ args: ["-name-sessions", "-kalfa-places", "-sort-after", "1h"] });

const slow = 40_000;
const answers = { "Lamps on the rail": "Lamps on the rail of the pier\nLamps on every rail\nLamps", Reminder: "Reminder for evening\nReminder\nBell" };
writeFileSync(at("bin/sorts.mjs"), `import { readFileSync } from "node:fs";
const { title = "" } = JSON.parse(readFileSync(0, "utf8"));
const short = Object.entries(${JSON.stringify(answers)}).find(([begins]) => title.startsWith(begins))?.[1];
console.log(JSON.stringify({ type: "result", subtype: "success", result: short ?? "=" }));
`);

const now = async (s) => (await sessions()).find((o) => o.id === s.id);
const closesSection = (s, title) => kalfaAs(s, ["planner", "section", "close", title], "**Done:** It is there.\n\n**Found:** none\n\n**Next:** none\n");
const lines = (width) => `(() => {
  const view = document.querySelector(".activity-tool");
  view.style.width = "${width}px";
  const isWhole = (e) => e.scrollWidth <= e.clientWidth && e.getBoundingClientRect().right <= view.querySelector("time").getBoundingClientRect().left;
  return [...view.querySelectorAll(".happening:not(.waits)")].map((l) => {
    const [what, by] = [l.querySelector("b"), l.querySelector(".by")];
    const who = ["sent", "got"].includes(l.dataset.sign) ? what : by;
    return { what: what.innerText, who: who?.innerText ?? "", isWhole: !!who && isWhole(who), room: Math.round(what.clientWidth) };
  });
})()`;

await steps(async () => {
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  const main = { id: startsSession("-dir", harbor, "-agent", "harbor", "-role", "main", "-prompt", "Good morning"), dir: harbor, kalfaAgent: "harbor", kalfaRole: "main" };
  await eventually("the main session had its prompt", async () => promptsOf(main.id).length === 1, slow);
  await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 900, deviceScaleFactor: 1, mobile: false });
  await send("Page.reload");
  await until("the page has the Agents", hasAgent("harbor"), slow);
  await click("ha", { within: `[aria-label="The Agent harbor"]` });

  const lamps = await gives(main, "feat/lamps-on-the-rail-that-show-the-way-at-night", "Lamps on the rail that show the way when a boat comes in at night");
  const bell = await gives(main, "feat/reminder-of-the-evening-tide-for-each-boat", "A reminder of the evening tide for each boat that is still out");
  for (const [s, name, title] of [[lamps, "Lamps on every rail", "Lamps on the rail"], [bell, "Reminder for evening", "Reminder of the"]]) {
    const { workName, workTitle } = await eventually(`the short name ${name}`, async () => ((await now(s)).workName === name ? now(s) : undefined), slow);
    isTrue(`“${workTitle}” goes by “${workName}”`, workTitle.startsWith(title));
    isTrue("the tree has that name", !!(await until("its row", `[...document.querySelectorAll('.atree [data-session="${s.id}"] .name')].some((n) => n.innerText === ${JSON.stringify(name)})`, slow)));
  }
  closesSection(lamps, "The lamps stand on both sides of the pier and burn all night");
  closesSection(bell, "The bell");
  kalfaAs(main, ["agents", "request", "new", "--to", "ledger", "--summary", "The price of a lamp for the whole year"], "One line, please.");
  closes(bell, "holds — it rings.", "The bell rings.", "none");
  await get("/api/agents?refresh=1");
  await until("the closed Task is in Activity", `document.querySelectorAll('.activity-tool [data-sign="done"]').length === 1 && document.querySelectorAll('.activity-tool [data-sign="section"]').length === 2`, slow);

  for (const width of [340, 276]) {
    const all = await evaluate(lines(width));
    for (const l of all) console.log(`     ${width} px  ${l.what.slice(0, 44).padEnd(44)}  ${l.who}  (${l.room} px for what happened)`);
    isTrue(`at ${width} px each of the ${all.length} lines says whole who did it`, all.length >= 6 && all.every((l) => l.isWhole));
    await shot(`activity-${width}`);
  }
});
process.exit();
