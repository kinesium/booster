import { spawn } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

const inHarbor = "two are in work in harbor";
const parts = { ends, waits, pause, place };
const [folder, kalfa, part] = process.argv.slice(2);
if (!folder || !kalfa) throw new Error("usage, after make build: node frontend/scripts/holds-run.mjs <empty folder with a short path> <kalfa.mjs>");
if (part) await parts[part]();
else process.exitCode = await sideBySide(Object.keys(parts));

async function sideBySide(names) {
  const began = Date.now();
  mkdirSync(folder, { recursive: true });
  const runs = names.map(
    (name) =>
      new Promise((done) => {
        const child = spawn(process.execPath, [fileURLToPath(import.meta.url), resolve(folder, name), kalfa, name], { stdio: ["ignore", "pipe", "pipe"] });
        let text = "";
        for (const s of [child.stdout, child.stderr]) s.on("data", (d) => (text += d));
        child.once("exit", (code) => (console.log(`\n${name}\n${text.trimEnd()}`), done(code ?? 1)));
      }),
  );
  const isWhole = (await Promise.all(runs)).every((code) => code === 0);
  console.log(`\n${isWhole ? "all parts hold" : "NOT ALL HOLDS"}, in ${Math.round((Date.now() - began) / 1000)} s`);
  return isWhole ? 0 : 1;
}

async function scene() {
  const [{ autonomousScene }, { wait }] = await Promise.all([import("./autonomous-scene.mjs"), import("./scratch.mjs")]);
  const s = await autonomousScene({ waits: 2_000 });
  const { at, run, base, evaluate, until, cards, eventually, says } = s;
  const asWindow = async (path, body = {}) => {
    const r = await fetch(`${base}${path}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`);
    const text = await r.text();
    return text ? JSON.parse(text) : undefined;
  };
  const cardOf = async (id) => (await cards()).find((c) => c.id === id);
  const holds = (id, yes) => (yes ? writeFileSync(at(`home/holds-${id}`), "") : rmSync(at(`home/holds-${id}`)));
  const marks = async (text, { project = "harbor", works = false } = {}) => {
    const { id } = await asWindow("/api/cards", { project, text, autonomous: true });
    if (works) holds(id, true);
    return id;
  };
  const guided = async (text) => {
    const { id } = await asWindow("/api/cards", { project: "harbor", text });
    await asWindow(`/api/cards/${id}/place`, { column: "ready" });
    return id;
  };
  const become = (what, ids, isSo) =>
    eventually(`${ids} ${what}`, async () => {
      const list = (await cards()).filter((c) => ids.includes(c.id));
      return (list.length === ids.length && isSo(list) && list) || void (await wait(250));
    }, 90_000);
  const isIn = (column, ...ids) => become(`in ${column}`, ids, (list) => list.every((c) => c.column === column && !c.start));
  const heldBy = (hold, ...ids) => become(`held by ${hold}`, ids, (list) => list.every((c) => c.start?.hold === hold));
  const listed = () => run("booster", ["card", "list", "-column", "ready"]);
  const shown = (id) => ({ text: run("booster", ["card", "show", id]), start: JSON.parse(run("booster", ["card", "show", "-json", id])).start });
  const tileSays = (id, text) => until(`the tile says “${text}”`, says(text, `[data-card="${id}"]`), 15_000);
  const open = async (id) => {
    await until("the card is on the Board", `!!document.querySelector('[data-card="${id}"] .board-name')`);
    await evaluate(`document.querySelector('[data-card="${id}"] .board-name').click()`);
    await until("the open card", `!!document.querySelector(".board-sheet")`);
  };
  const mostAtWork = (ids) => {
    const second = (at) => Math.floor(at / 1000);
    const steps = s.coreLog().split("\n").flatMap((l) => {
      const [, day, time, id] = /^(\S+) (\S+) cards: the (?:owner of the )?card (\S+) (?:starts|goes to session .*)$/.exec(l) ?? [];
      return ids.includes(id) ? [{ at: second(new Date(`${day.replaceAll("/", "-")}T${time}`)), by: 1 }] : [];
    });
    const does = { ended: -1, waits: -1, woken: 1 };
    for (const l of s.lines()) if (does[l.kind] && ids.includes(l.card)) steps.push({ at: second(l.at), by: does[l.kind] });
    let now = 0;
    return Math.max(...steps.sort((a, b) => a.at - b.at || a.by - b.by).map(({ by }) => (now += by)));
  };
  const accepts = (...ids) => Promise.all(ids.map((id) => asWindow(`/api/cards/${id}/close`, { how: "accepted" })));
  const firstStart = (id) => s.lines().findIndex((l) => l.kind === "start" && l.card === id);
  const lastStart = (id) => s.lines().findLastIndex((l) => l.kind === "start" && l.card === id);
  await s.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
  for (const name of ["harbor", "ledger"]) run("booster", ["project", "add", "-name", name, at("home/code", name)]);
  return { ...s, asWindow, cardOf, holds, marks, guided, become, isIn, heldBy, listed, shown, tileSays, open, accepts, firstStart, lastStart, mostAtWork };
}

async function ends() {
  const { steps, asWindow, send, until, shot, click, says, isTrue, eventually, opensHarbor, run, startsOf, column, holds, marks, guided, become, isIn, heldBy, listed, shown, tileSays, accepts, firstStart, lastStart, mostAtWork } = await scene();
  await steps(async () => {
    await opensHarbor();
    run("kalfa", ["agents", "change", "ledger", "--autonomous", "open"]);
    await send("Page.reload");
    await click("Board");

    const six = [];
    for (const berth of ["first", "second", "third", "fourth", "fifth", "sixth"]) six.push(await marks(`the ${berth} berth has no number`, { works: true }));
    const isHeld = (c) => c.start?.hold === "work";
    const held = (await become("in work or held", six, (list) => list.filter((c) => c.column === "work" && !c.start).length === 2 && list.filter(isHeld).length === 4)).filter(isHeld).map((c) => c.id);
    isTrue("of six cards marked at once two are in work, and each other one says why it waits", listed().split(inHarbor).length === 5 && shown(held[3]).text.includes(`held: ${inHarbor}`) && shown(held[3]).start.reason === inHarbor);
    await tileSays(held[0], `Held: ${inHarbor}`);
    await shot("1-two-in-work");
    for (const id of six) holds(id, false);
    await isIn("you", ...six);
    isTrue("all six went through, each once, with never more than two in work", mostAtWork(six) === 2 && six.every((id) => startsOf(id) === 1));

    await accepts(six[5]);
    const [seventh, sums] = [await marks("the seventh berth has no number", { works: true }), await marks("the sums of the year have no month", { project: "ledger", works: true })];
    await heldBy("ends", seventh, sums);
    isTrue("while five results wait no new card starts, in no Project", shown(seventh).text.includes("held: five results wait") && listed().split("five results wait").length === 3);
    await tileSays(seventh, "Held: five results wait");
    await until("For you counts them", says("5 of 5, so no new one starts", column("you")));
    await shot("2-five-results");
    const own = await guided("paint the gate of the old pier");
    await eventually("a guided card starts all the same", async () => startsOf(own) === 1, 30_000);
    isTrue("a guided card starts all the same, and the new ones still wait", startsOf(seventh) === 0 && startsOf(sums) === 0);

    holds(six[0], true);
    await asWindow(`/api/cards/${six[0]}/reply`, { is: "go-on", text: "Show the number in the dark too." });
    await isIn("work", six[0], seventh);
    isTrue("an answered card goes before every new one, and four results hold nothing", startsOf(six[0]) === 2 && lastStart(six[0]) < firstStart(seventh) && mostAtWork([...six, seventh]) === 2);
  });
  process.exit();
}

async function waits() {
  const { at, steps, asWindow, send, shot, click, isTrue, eventually, opensHarbor, lines, startsOf, cardOf, holds, marks, isIn, heldBy, shown, tileSays, accepts, firstStart, mostAtWork } = await scene();
  await steps(async () => {
    await opensHarbor();
    await send("Page.reload");
    await click("Board");

    const [first, second] = [await marks("the first mast has no light"), await marks("the second mast has no light", { works: true })];
    await isIn("you", first);
    const third = await marks("the third mast has no light", { works: true });
    await isIn("work", second, third);
    holds(first, true);
    await asWindow(`/api/cards/${first}/reply`, { is: "go-on", text: "A green one." });
    const fourth = await marks("the fourth mast has no light", { works: true });
    await heldBy("work", first, fourth);
    isTrue("while two are in work an answered card waits too, and says so in In work", (await cardOf(first)).column === "work" && shown(first).text.includes(`held: ${inHarbor}`));
    await tileSays(first, `Held: ${inHarbor}`);
    await shot("3-an-answered-card");
    holds(second, false);
    await isIn("work", first);
    await eventually("the answered card has its second start", async () => startsOf(first) === 2);
    await heldBy("work", fourth);
    isTrue("the place that comes free is the answered card's, and it makes no third in work", startsOf(first) === 2 && startsOf(fourth) === 0 && mostAtWork([first, second, third]) === 2);

    await accepts(second);
    const fifth = await marks("the fifth mast has no light", { works: true });
    await heldBy("work", fourth, fifth);
    for (const [owner, other] of [[first, fourth], [third, fifth]]) {
      writeFileSync(at(`home/waits-${owner}`), other);
      holds(owner, false);
    }
    await isIn("work", fourth, fifth);
    const [one, two] = [await cardOf(first), await cardOf(third)];
    isTrue("two owners wait for cards that two in work held, and those start in their place", one.work.waits?.for === fourth && two.work.waits?.for === fifth);
    await tileSays(first, "Waits for “Card: the fourth mast has”");
    await shot("4-two-that-wait");
    const last = await marks("the last mast has no light");
    await heldBy("work", last);
    for (const id of [fourth, fifth]) holds(id, false);
    await isIn("you", first, third, fourth, fifth);
    await eventually("the last one starts", async () => startsOf(last) === 1, 30_000);
    isTrue("each of the two goes on once the other card has its result, and what nobody waits for starts last", [first, third].every((id) => lines().filter((l) => l.kind === "woken" && l.card === id).length === 1) && firstStart(last) > Math.max(firstStart(fourth), firstStart(fifth)) && mostAtWork([first, second, third, fourth, fifth, last]) === 2);
  });
  process.exit();
}

async function pause() {
  const { at, run, steps, send, until, shot, click, key, says, isTrue, eventually, opensHarbor, onSocket, startCore, stopCore, column, cardOf, holds, marks, guided, isIn, heldBy, listed, shown, tileSays, open, firstStart, startsOf, asWindow } = await scene();
  const pausesIt = "Pause every start on this machine";
  const started = (id) => eventually(`the agent has ${id}`, async () => startsOf(id) === 1, 40_000);
  await steps(async () => {
    await send("Page.reload");
    await click("Board");
    await click(pausesIt, { within: column("ready") });
    await until("Ready says it", says("Paused, no card starts here", column("ready")));
    const bare = await guided("paint the gate of the old pier");
    await heldBy("pause", bare);
    isTrue("with every Project closed the pause holds a guided card", startsOf(bare) === 0 && listed().includes("held: starts are paused"));
    await click("Go on", { within: column("ready") });
    await started(bare);
    isTrue("and Go on starts it", startsOf(bare) === 1);

    await opensHarbor();
    const gate = await marks("the gate of the old pier sticks", { works: true });
    const paint = await marks("after “the gate of the old pier sticks” its hinges get new paint");
    await isIn("work", gate);
    await heldBy("card", paint);
    isTrue("a card that depends on another one names it and says why", shown(paint).text.includes(`waits for ${gate} (Card: the gate of the): The note says that the other one comes first.`) && listed().includes(`waits for ${gate}`));
    await tileSays(paint, "Waits for “Card: the gate of the”");
    await shot("1-another-card");
    holds(gate, false);
    await isIn("you", gate, paint);
    isTrue("it starts by itself once that one has its result", firstStart(gate) < firstStart(paint));

    await click(pausesIt, { within: column("ready") });
    await until("the Board is paused", says("Paused, no card starts here", column("ready")));
    const [lamp, bell, rope] = [await marks("the lamp of the pier is dark"), await guided("ring the bell at noon"), await marks("the ropes of the boats are old")];
    await asWindow(`/api/cards/${gate}/reply`, { is: "go-on", text: "Oil it too." });
    await heldBy("pause", lamp, bell, rope, gate);
    await stopCore();
    await startCore();
    await heldBy("pause", lamp, bell, rope, gate);
    isTrue("the pause holds a marked, a guided and an answered card, also after another start of the core", [lamp, bell, rope].every((id) => startsOf(id) === 0) && startsOf(gate) === 1 && shown(bell).text.includes("held: starts are paused"));
    await until("the page has the core again", `!${says("Core lost")}`, 20_000);
    await isIn("you", paint);
    await tileSays(bell, "Held: starts are paused");
    await tileSays(lamp, "Held: starts are paused");
    await shot("2-paused");
    const refused = await Promise.all([[`/api/cards/${lamp}/now`, {}], ["/api/cards/pause", { paused: false }]].map(([path, body]) => onSocket(path, body)));
    isTrue("the socket refuses Start now and the end of the pause to an agent", refused.every((code) => code === 403) && (await cardOf(lamp)).start.hold === "pause");
    await open(lamp);
    await until("the open card says what holds it", says("Held: starts are paused.", ".board-sheet"));
    await shot("3-start-now");
    await click("Start now", { within: ".board-sheet" });
    await started(lamp);
    await key("Escape");
    await open(bell);
    await shot("4-start-now-guided");
    await click("Start now", { within: ".board-sheet" });
    await started(bell);
    await key("Escape");
    isTrue("Start now starts a marked and a guided card in the pause, and no other one", startsOf(lamp) === 1 && startsOf(bell) === 1 && startsOf(rope) === 0 && startsOf(gate) === 1);
    await click("Go on", { within: column("ready") });
    await isIn("you", rope, gate);
    isTrue("Go on starts the others, the answered one first", startsOf(gate) === 2 && startsOf(rope) === 1);

    const session = run("booster", ["new", "-kind", "claude", "-dir", at("home/code/ledger"), "-prompt", "Good morning"]).split(/\s/).at(-1);
    const reset = Math.ceil(Date.now() / 1000) + 10;
    const status = { model: { id: "stand-in", display_name: "Stand-in" }, rate_limits: { five_hour: { used_percentage: 97, resets_at: reset }, seven_day: { used_percentage: 20, resets_at: reset + 90_000 } } };
    run("booster", ["statusline", "claude"], { input: JSON.stringify(status), env: { BOOSTER_SESSION_ID: session, BOOSTER_SOCKET: at("run/booster-self/core.sock") } });
    const buoy = await marks("the buoy has lost its colour");
    await heldBy("limit", buoy);
    const words = "the limit of the plan is nearly used, until ";
    isTrue("a card names the limit of the plan and the time of its reset", shown(buoy).text.includes(`held: ${words}`) && Date.parse(shown(buoy).start.until) === reset * 1000);
    await tileSays(buoy, `Held: ${words}`);
    await shot("5-the-limit");
    await started(buoy);
    isTrue("it starts by itself after the reset, and not before", Date.now() >= reset * 1000 && startsOf(buoy) === 1);
  });
  process.exit();
}

async function place() {
  const { at, steps, send, until, shot, click, key, says, isTrue, eventually, opensHarbor, run, startsOf, cardOf, holds, marks, become, isIn, heldBy, open } = await scene();
  const offers = (name) => `[...document.querySelectorAll(".board-sheet .board-ways button")].some((b) => b.innerText.trim() === "${name}")`;
  const free = async (id, name, words, picture) => {
    await open(id);
    await until(`the open card has ${name}`, offers(name));
    await shot(picture);
    await click(name, { within: ".board-sheet" });
    await until(`${name} goes with the click`, `!${offers(name)}`);
    await until("the window says it", says(words));
    await key("Escape");
  };
  await steps(async () => {
    await opensHarbor();
    await send("Page.reload");
    await click("Board");

    const [first, second] = [await marks("the first rope is old", { works: true }), await marks("the second rope is old", { works: true })];
    await isIn("work", first, second);
    const third = await marks("the third rope is old", { works: true });
    await heldBy("work", third);
    const { task } = await cardOf(first);
    await free(first, "Make it guided", "is guided now. Its agent goes on and can ask you", "1-in-work");
    await isIn("work", third);
    const now = await cardOf(first);
    isTrue("a card made guided in work goes on with its Task, and its place is the next one's", !now.mode && now.column === "work" && now.task.id === task.id && startsOf(first) === 1 && startsOf(third) === 1);

    const fourth = await marks("the fourth rope is old", { works: true });
    await heldBy("work", fourth);
    run("kalfa", ["planner", "note", "change", second, "--mode", "guided"], { cwd: at("home/code/harbor") });
    await become("guided with kalfa", [second], ([c]) => !c.mode && c.work?.counted);
    isTrue("a card that kalfa makes guided keeps its place", (await cardOf(fourth)).start?.hold === "work" && startsOf(fourth) === 0);
    await free(second, "Free its place", "takes no place among the two in work any more", "2-guided-and-counted");
    await isIn("work", fourth);
    isTrue("and the window frees it", startsOf(fourth) === 1 && startsOf(second) === 1);

    for (const id of [first, second, third, fourth]) holds(id, false);
    await isIn("you", first, second, third, fourth);
    await eventually("the results of the two guided cards count no more", async () => {
      const counted = await Promise.all([first, second, third, fourth].map(async (id) => !!(await cardOf(id)).work.result.counted));
      return counted.join() === "false,false,true,true";
    });
    isTrue("all four come to For you, and only the two autonomous ones count there", true);
  });
  process.exit();
}
