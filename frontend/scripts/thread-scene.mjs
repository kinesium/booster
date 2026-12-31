import { join } from "node:path";
import { kalfaScene } from "./kalfa-scene.mjs";
import { openPage } from "./scratch.mjs";

export async function threadScene({ args = [] } = {}) {
  const { at, env, run, lines, eventually, ...scene } = kalfaScene({ acts: "reports-agent.mjs" });
  const page = await openPage({ at, env, args: ["-conversations", at("home/Talks"), ...args] });
  const get = async (path) => (await fetch(`${page.base}${path}`)).json();
  const sessions = () => get("/api/sessions");
  const startsSession = (...args) => run("booster", ["new", "-kind", "claude", ...args]).split(/\s/).at(-1);
  const promptsOf = (session) => lines().filter((l) => l.session === session).map((l) => l.prompt);
  const as = ({ id, kalfaAgent, kalfaRole }) => ({ CLAUDECODE: "1", KALFA_AGENT: kalfaAgent, KALFA_AGENT_ROLE: kalfaRole, BOOSTER_SESSION_ID: id, BOOSTER_SOCKET: at("run/booster-self/core.sock"), CLAUDE_CODE_SESSION_ID: lines().find((l) => l.session === id)?.id ?? "" });
  /** Runs a program as the agent of a session does, with what booster gives to its programs. */
  const runAs = (session, name, args, input) => run(name, args, { cwd: session.dir, input, env: as(session) });
  const kalfaAs = (session, args, input) => runAs(session, "kalfa", args, input);
  const gives = async (starter, branch, goal) => {
    kalfaAs(starter, ["agents", "worker", "--branch", branch, goal, "--done-when", "a test shows it"]);
    const dir = join("harbor.worktrees", branch.replace("/", "-"));
    return eventually(`the worker of ${branch} has its prompt`, async () => (await sessions()).find((s) => s.dir.endsWith(dir) && promptsOf(s.id).length === 1));
  };
  const closes = (worker, verdict, done, next, { parts = "", flags = [] } = {}) =>
    kalfaAs(worker, ["planner", "task", "close", ...flags], `**Done when:** ${verdict}\n\n**Done:** ${done}\n\n**Found:** none\n\n**Decisions:** none\n\n**Remember:** none\n\n**Next:** ${next}\n${parts}`);
  const post = async (path, body) => {
    const r = await fetch(`${page.base}${path}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`);
    return r.json();
  };
  const headerOf = (agent) => `[aria-label="The Agent ${agent}"]`;
  const hasAgent = (agent) => `!!document.querySelector('${headerOf(agent)}, .foot-mark[data-agent="${agent}"]')`;
  const opensAgent = (agent) => page.click(agent.slice(0, 2), { within: `:is(${headerOf(agent)}, .foot-marks)` });
  const reportsIn = (within) => `[...document.querySelectorAll('${within} .report-card')].map((c) => c.getAttribute("aria-label")).join(" | ")`;
  return { ...page, ...scene, steps: page.run, at, run, lines, eventually, harbor: at("home/code/harbor"), get, post, sessions, startsSession, promptsOf, runAs, kalfaAs, gives, closes, hasAgent, opensAgent, reportsIn };
}
