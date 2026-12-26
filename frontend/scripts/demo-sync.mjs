/**
 * Stands in for `kalfa sync` in the demonstration (demo.mjs), where this machine is desk and macbook is the Operator's
 * other one. Each run takes a moment and comes to the next state of the story. One that asks for the Operator stays until
 * it is repaired: the stand-in npm does it at the end of an update of kalfa, the stand-in agent once the texts are joined.
 */
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkoutOf } from "./demo-session.mjs";
import { wait } from "./scratch.mjs";

const folder = process.env.BOOSTER_DEMO;
/** A state by its name; `is` is what kalfa calls it. */
const states = {
  step: {},
  held: {
    "code-held": [
      { agent: "harbor", branch: "feat/berth-photos", reason: "the secret scan stopped it: src/mail/key.ts:4 (github)" },
      { agent: "ledger", branch: "feat/year-report", reason: "a merge is not finished there" },
    ].map(({ agent, branch, reason }) => ({ project: `github.com/acme/${agent}`, path: checkoutOf(folder, { agent, branch }), branch, reason })),
  },
  far: { "old-kalfa-on": ["macbook"] },
  offline: { state: "offline", reason: "the remote did not answer in time", waiting: 1 },
  old: { state: "blocked", waiting: 1, block: { kind: "old-kalfa", reason: "its format 9 is newer than this kalfa knows (8): upgrade kalfa; until then a file in a newer format is left out" } },
  texts: { state: "blocked", waiting: 1, block: { kind: "merge", reason: "a merge waits for a person: projects/github.com/acme/harbor/tasks/night-colours.md (both changed one line)", "way-out": "kalfa sync now shows both texts and what to do", files: ["projects/github.com/acme/harbor/tasks/night-colours.md"] } },
  secret: { state: "blocked", waiting: 1, block: { kind: "secret", reason: "the secret scan found what must not leave this machine: projects/github.com/acme/harbor/notes/mail.md:7 (github)", "way-out": "Take the value out of the file, and the next sync goes on" } },
};
const story = ["step", "step", "old", "step", "texts", "held", "far", "offline", "offline", "step"];

const file = join(folder, "sync.json");
const now = () => new Date().toISOString();
const read = () => (existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : { story, since: now() });
const write = (change) => writeFileSync(file, JSON.stringify({ ...read(), ...change }));

const isBlock = (name) => states[name].state === "blocked";
const says = ({ story: [name], since, synced, tried }) => {
  const { block, ...more } = states[name];
  return { schema: 2, syncs: true, state: "in-step", busy: false, waiting: 0, "old-kalfa-on": [], "code-held": [], synced, tried, taken: synced, ...more, ...(block && { block: { files: [], ...block, since } }) };
};

/** The state that a run comes to: the next one, but for one that asks for the Operator and is not repaired yet, and for the last. */
function next({ story: [name, ...rest], repaired }) {
  if (isBlock(name) ? repaired !== name : rest.length === 0) return {};
  return { story: rest.length > 0 ? rest : ["step"], repaired: undefined, since: now() };
}

async function run() {
  write({ tried: now() });
  await wait(1200);
  write(next(read()));
  if (!states[read().story[0]].state) write({ synced: now() });
}

/** What blocks the sync now; undefined for nothing. */
export const blockNow = () => states[read().story[0]].block;

/** What a repair does; the next run tells it. */
export const repair = (name) => write({ repaired: name });

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [does, name] = process.argv.slice(2);
  if (does === "repair") repair(name);
  else if (does === "tell") write({ story: [name], since: now() }); // for a look at one state
  else {
    if (does === "run") await run();
    console.log(JSON.stringify(does === "machines" ? { schema: 2, syncs: true, machines: [{ name: "desk", here: true }, { name: "macbook", here: false }] } : says(read())));
  }
}
