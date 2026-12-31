import { execFileSync, spawnSync } from "node:child_process";
import { chmodSync, copyFileSync, mkdirSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

export const agents = ["harbor", "ledger", "tide-table", "lighthouse", "tally", "atlas", "pier", "buoy", "moor", "signal", "chart-room", "ferry-web"];

export async function agentsScene(folder, instance, { lone = [], args = [], model } = {}) {
  const { at, env } = scratchHome(resolve(folder), instance);

  const harness = at("bin/harness.mjs");
  copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), harness);
  writeFileSync(at("home/harness-version"), "1.0.0");
  if (model) copyFileSync(model, at("bin/model.mjs"));
  writeFileSync(at("bin/claude"), `#!/bin/bash
[ "$1" = -p ] && { ${model ? `exec "${at("bin/node")}" "${at("bin/model.mjs")}"` : "exit 1"}; }
exec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "${at("bin/claude")}"); await import("${harness}")' -- "$@"
`);
  const writesRequests = (requests) => writeFileSync(at("home/requests.json"), JSON.stringify({ schema: 1, requests, problems: [] }));
  writesRequests([]);
  const registry = { schema: 1, agents: agents.map((name) => ({ name, store: `local/${name}`, repositories: [`local/${name}`], systems: [] })), problems: [] };
  writeFileSync(at("bin/kalfa"), `#!/bin/sh
case "$1" in planner | agents) echo "kalfa: unknown command '$1'" >&2; exit 2 ;; esac
case "$1" in
task) echo '{"schema":1,"tasks":[]}' ;;
plan) echo '{"schema":1,"plans":[],"problems":[]}' ;;
defer) echo '{"schema":1,"items":[],"problems":[]}' ;;
agent) echo '${JSON.stringify(registry)}' ;;
request) cat "${at("home/requests.json")}" ;;
esac
`);
  for (const program of ["claude", "kalfa"]) chmodSync(at("bin", program), 0o755);
  for (const name of [...agents, ...lone]) {
    const dir = at("home/code", name);
    mkdirSync(dir);
    execFileSync("git", ["init", "-q"], { cwd: dir, env });
    execFileSync("git", ["commit", "-q", "--allow-empty", "-m", "start"], { cwd: dir, env });
  }

  const page = await openPage({ at, env, args });
  const { base, send, evaluate, shot, until, isTrue } = page;
  const boosterIn = (session, ...args) => {
    const { status, stdout, stderr } = spawnSync(join(root, "bin/booster"), args, { cwd: at("home"), env: { ...env, ...(session && { BOOSTER_SESSION_ID: session, BOOSTER_SOCKET: at(`run/booster-${instance}/core.sock`) }) }, encoding: "utf8" });
    if (status !== 0) throw new Error(`booster ${args.join(" ")}: ${stderr}`);
    return stdout.trim();
  };
  const booster = (...args) => boosterIn("", ...args);
  const get = async (path) => (await fetch(`${base}${path}`)).json();
  const post = async (path, body) => (await fetch(`${base}${path}`, { method: "POST", body: JSON.stringify(body) })).status;
  const drawn = `[...document.querySelectorAll(".atree .ag-group[data-stands] .gname")].map((n) => n.innerText).join(" ")`;
  const marks = `[...document.querySelectorAll(".foot-mark")].map((m) => m.dataset.agent).join(" ")`;
  const mark = (name) => `document.querySelector('.foot-mark[data-agent="${name}"]')`;
  const header = (name) => `document.querySelector('.to-main[data-agent="${name}"]')`;
  const isSeen = async (what, expression) => isTrue(what, !!(await until(what, expression)));
  const stands = (what, order) => isSeen(what, `${drawn} === ${JSON.stringify(order)}`);
  const focused = `document.activeElement.dataset.agent ?? (document.activeElement.matches("[data-foot]") ? "the foot" : "")`;

  const codes = { ArrowDown: 40, ArrowUp: 38, ArrowLeft: 37, ArrowRight: 39, Home: 36, End: 35, Enter: 13 };
  async function key(name, modifiers = 0) {
    const code = name in codes ? name : /\d/.test(name) ? `Digit${name}` : `Key${name.toUpperCase()}`;
    const about = { key: name, code, modifiers, windowsVirtualKeyCode: codes[name] ?? name.toUpperCase().charCodeAt(0) };
    await send("Input.dispatchKeyEvent", { type: "keyDown", ...about, ...(name === "Enter" && { text: "\r" }) });
    await send("Input.dispatchKeyEvent", { type: "keyUp", ...about });
    await wait(60);
  }
  const alt = 1, shift = 8;
  const toTree = () => (process.platform === "darwin" ? key("1", 4 | alt) : key("1", 2 | shift));
  async function focuses(name) {
    if (!(await evaluate(`!!document.activeElement.closest(".atree")`))) await toTree();
    await until("the tree has the keys", `!!document.activeElement.closest(".atree")`);
    await key("Home");
    for (let i = 0; i < 60 && (await evaluate(focused)) !== name; i++) await key("ArrowDown");
    isTrue(`the arrows reach ${name}`, (await evaluate(focused)) === name);
  }
  const middleOf = (expression) => evaluate(`(() => { const e = ${expression}; e.scrollIntoView({ block: "nearest" }); const r = e.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 }; })()`);
  const mouse = (type, p, more = {}) => send("Input.dispatchMouseEvent", { type, ...p, button: "left", clickCount: 1, ...more });
  async function drags(name, to, picture) {
    const from = await middleOf(header(name));
    const over = await evaluate(`(() => { const r = ${header(to)}.closest("section").getBoundingClientRect(); return { x: r.x + 60, y: r.y + 4 }; })()`);
    await mouse("mouseMoved", from, { button: "none" });
    await mouse("mousePressed", from);
    for (let i = 1; i <= 8; i++) await mouse("mouseMoved", { x: from.x, y: from.y + ((over.y - from.y) * i) / 8 }, { buttons: 1 });
    await until("the drop line stands there", `!!document.querySelector(".atree .drop-before, .atree .drop-after")`);
    if (picture) await shot(picture);
    await mouse("mouseReleased", { x: from.x, y: over.y });
  }
  async function rightClicks(expression) {
    const p = await middleOf(expression);
    for (const type of ["mousePressed", "mouseReleased"]) await mouse(type, p, { button: "right" });
  }
  async function clicks(expression) {
    const p = await middleOf(expression);
    await mouse("mouseMoved", p, { button: "none" });
    for (const type of ["mousePressed", "mouseReleased"]) await mouse(type, p);
  }
  const mainOf = async (name) => (await get("/api/sessions")).find((s) => s.kalfaAgent === name && s.kalfaRole === "main");
  const openingEnds = () => until("the opening, which takes the first press, is over", `!document.getElementById("opening")`);
  async function opens(name) {
    await clicks(header(name));
    await until(`${name} is on the screen`, `!!${header(name)}?.closest(".gh.here")`);
  }
  const bead = `document.querySelector(".window-strip .bead")?.innerText.trim()`;
  async function comesUp() {
    await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
    for (const name of [...agents, ...lone]) booster("project", "add", at("home/code", name));
    await post("/api/setup/end", { how: "away" });
    await openingEnds();
  }
  const startsMain = (name) => post(`/api/agents/${name}/main`, { cols: 80, rows: 24 });
  async function startsSession(title, { agent, role, by, prompt, state }) {
    const id = boosterIn(by, "new", "-kind", "claude", "-dir", at("home/code", agent), ...(role ? ["-agent", agent, "-role", role] : []), "-prompt", prompt).split(/\s/).at(-1);
    await post(`/api/sessions/${id}/name`, { name: title });
    await until(`${title} is ${state}`, `fetch("/api/sessions").then((r) => r.json()).then((all) => all.some((s) => s.id === ${JSON.stringify(id)} && (s.shown ?? s.status)?.state === ${JSON.stringify(state)}))`);
    return id;
  }
  const sentBy = (agent, session, to) => (id, summary, more = {}) => ({
    id, summary, from: { agent, session: { host: "booster", id: session } }, to, status: "open", hops: 1, created: "2026-12-31T09:00:00Z", last: { verb: "request", by: agent, at: "2026-12-31T09:00:00Z" }, ...more,
  });
  const takenBy = (session) => ({ status: "taken", sessions: { receiver: { host: "booster", id: session } } });
  async function readsRequests(requests) {
    writesRequests(requests);
    await get("/api/agents?refresh=1");
    await evaluate("window.isOld = true");
    await send("Page.reload");
    await until("the page is there again", `!window.isOld && !!${header(requests[0].to)}`);
    await openingEnds();
  }
  return { ...page, at, env, booster, boosterIn, writesRequests, get, post, drawn, marks, mark, header, isSeen, stands, focused, key, alt, shift, focuses, middleOf, mouse, drags, rightClicks, clicks, mainOf, openingEnds, opens, bead, comesUp, startsMain, startsSession, sentBy, takenBy, readsRequests };
}
