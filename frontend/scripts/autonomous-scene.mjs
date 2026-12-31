import { writeFileSync } from "node:fs";
import { request } from "node:http";
import { kalfaScene } from "./kalfa-scene.mjs";
import { openPage } from "./scratch.mjs";

export async function autonomousScene({ waits }) {
  const { at, env, run, lines, eventually, ...scene } = kalfaScene({ acts: "autonomous-agent.mjs" });
  writeFileSync(at("bin/sorts.mjs"), `import { readFileSync } from "node:fs";\nimport { sorts } from "${at("home/acts.mjs")}";\nconsole.log(sorts(process.argv.slice(2), readFileSync(0, "utf8")));\n`);
  writeFileSync(at("home/ends-as"), "done");

  const page = await openPage({ at, env, args: ["-kalfa-places", "-sort-after", "1s", "-autonomous-after", `${waits}ms`] });
  const { base, send, until, click, says } = page;
  const startsOf = (id) => lines().filter((l) => l.kind === "start" && l.card === id).length;
  const tasksOf = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: at("home/code/harbor") })).tasks;
  const cards = async () => (await fetch(`${base}/api/cards`)).json();
  const cardWith = async (words) => (await cards()).find((c) => c.notes?.some((n) => n.text === words));
  const inColumn = (words, column) => eventually(`“${words}” stands in ${column}`, async () => ((c) => c?.column === column && c)(await cardWith(words)), waits + 30_000);
  const column = (id) => `.board-col.${id}`;
  const noteOf = (id) => JSON.parse(run("kalfa", ["planner", "note", "list", "--json", "--folder", at("home/code/harbor")])).notes.find((n) => n.id === id);
  const opensHarbor = async () => {
    run("kalfa", ["agents", "change", "harbor", "--autonomous", "open"]);
    await eventually("the core knows the open Project", async () => (await (await fetch(`${base}/api/agents?refresh=1`)).json()).agents.some((a) => a.autonomous));
  };
  const pressed = (name) => `[...document.querySelectorAll(".note-face .ways button")].find((b) => b.innerText.trim() === "${name}")?.getAttribute("aria-pressed") === "true"`;
  const onSocket = (path, body) =>
    new Promise((done, fail) => {
      const r = request({ socketPath: at("run/booster-self/core.sock"), path, method: "POST", headers: { "Content-Type": "application/json" } }, (res) => (res.resume(), done(res.statusCode)));
      r.on("error", fail);
      r.end(JSON.stringify(body));
    });
  const mark = async (words) => {
    await click("Write a note");
    await until("the switch of the note box", pressed("Guided"));
    await send("Input.insertText", { text: words });
    await click("Autonomous", { within: ".note-face" });
    await until("the mark is chosen", pressed("Autonomous"));
    await until("the words keep the keys", `document.activeElement?.matches(".note-face textarea")`);
  };
  const keep = (words) => click("Keep the note", { within: ".note-face" }).then(() => eventually("the note is a card", () => cardWith(words)));
  return { ...page, ...scene, steps: page.run, at, run, lines, startsOf, tasksOf, cards, cardWith, eventually, inColumn, column, noteOf, opensHarbor, pressed, onSocket, mark, keep };
}
