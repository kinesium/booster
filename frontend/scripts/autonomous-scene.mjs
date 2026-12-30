import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readFileSync, symlinkSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { join, relative, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const [scratch, kalfa] = process.argv.slice(2, 4).map((p) => resolve(p));
if (!scratch || !kalfa) throw new Error(`usage, after make build: node ${relative(process.cwd(), process.argv[1])} <empty folder with a short path> <kalfa.mjs>`);

export async function autonomousScene({ waits }) {
  const { at, env } = scratchHome(scratch, "self");
  env.XDG_DATA_HOME = at("data"); // a core that is not main keeps cards at kalfa's places only beside a data folder of its own
  const program = (name, text) => (writeFileSync(at("bin", name), text), chmodSync(at("bin", name), 0o755));
  copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), at("bin/claude.mjs"));
  copyFileSync(join(root, "frontend/scripts/autonomous-agent.mjs"), at("home/acts.mjs"));
  writeFileSync(at("bin/sorts.mjs"), `import { readFileSync } from "node:fs";\nimport { sorts } from "${at("home/acts.mjs")}";\nconsole.log(sorts(process.argv.slice(2), readFileSync(0, "utf8")));\n`);
  program("claude", `#!/bin/bash\nfor a; do [ "$a" = -p ] && exec "${at("bin/node")}" "${at("bin/sorts.mjs")}" "$@"; done\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "claude"); await import("${at("bin/claude.mjs")}")' -- "$@"\n`);
  writeFileSync(at("home/harness-version"), "1.0.0");
  writeFileSync(at("home/ends-as"), "done");
  symlinkSync(kalfa, at("bin/kalfa"));
  symlinkSync(join(root, "bin/booster"), at("bin/booster"));
  mkdirSync(at("home/.config/kalfa"), { recursive: true });
  writeFileSync(at("home/.config/kalfa/config.yaml"), "schema: 1\nmachine: desk\nmodules: [planner, agents]\n");
  const run = (name, args, { cwd = at("home"), input } = {}) => {
    try {
      return execFileSync(name, args, { cwd, env, input, encoding: "utf8", stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"] }).trim();
    } catch (e) {
      throw new Error(`${name} ${args.join(" ")}\n${e.stdout}${e.stderr}`);
    }
  };
  for (const name of ["harbor", "ledger"]) {
    const dir = at("home/code", name);
    mkdirSync(dir);
    execFileSync("git", ["init", "-q", "--bare", at("home", `${name}.git`)], { env });
    run("git", ["init", "-q"], { cwd: dir });
    writeFileSync(join(dir, ".gitignore"), ".kalfa/\n");
    run("git", ["add", ".gitignore"], { cwd: dir });
    run("git", ["commit", "-qm", "first"], { cwd: dir });
    run("git", ["remote", "add", "origin", at("home", `${name}.git`)], { cwd: dir });
    run("git", ["push", "-qu", "origin", "main"], { cwd: dir });
    run("kalfa", ["agents", "add", dir, "--name", name]);
  }

  const page = await openPage({ at, env, args: ["-kalfa-places", "-sort-after", "1s", "-autonomous-after", `${waits}ms`] });
  const { base, send, until, click, says } = page;
  const lines = () => (existsSync(at("home/acts.log")) ? readFileSync(at("home/acts.log"), "utf8").trim().split("\n").map((l) => JSON.parse(l)) : []);
  const startsOf = (id) => lines().filter((l) => l.kind === "start" && l.card === id).length;
  const tasksOf = () => JSON.parse(run("kalfa", ["planner", "task", "list", "--json"], { cwd: at("home/code/harbor") })).tasks;
  const cards = async () => (await fetch(`${base}/api/cards`)).json();
  const cardWith = async (words) => (await cards()).find((c) => c.notes?.some((n) => n.text === words));
  const eventually = async (what, asks, limit = 15_000) => {
    for (const end = Date.now() + limit; ; await wait(150)) {
      const got = await asks().catch(() => undefined);
      if (got) return got;
      if (Date.now() > end) throw new Error(`not so in ${limit / 1000} s: ${what}\n${lines().slice(-4).map((l) => JSON.stringify(l).slice(0, 600)).join("\n")}`);
    }
  };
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
  return { ...page, steps: page.run, at, run, lines, startsOf, tasksOf, cards, cardWith, eventually, inColumn, column, noteOf, opensHarbor, pressed, onSocket, mark, keep };
}
