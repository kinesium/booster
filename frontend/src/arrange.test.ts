import { describe, expect, test } from "vitest";
import { arranged, asksOf, beforeStep, hiddenAgent, isOpenIn, isProjectAtFoot, markState, movedAgent, placeOfAgent, projectCounts, restsFrom, restsUnseen, rowCounts, type TreeLook } from "./arrange";
import type { ActivityEvent, AgentsTree, Session, TreeAgent } from "./core";
import { agent, node, orchestrator, over, project, session, thread, tree } from "./fixtures";
import { agentMenu, sessionMenu } from "./sessionMenu";
import { treeView } from "./tree";

const three = tree([agent("harbor"), agent("ledger", { hidden: true }), agent("tally")]);
const names = (t: AgentsTree) => t.agents.map((a) => (a.hidden ? `(${a.name})` : a.name)).join(" ");
const groups = (t: AgentsTree, live: Session[] = []) => treeView(t, live).groups;
const look = (more: Partial<TreeLook> = {}): TreeLook => ({ turnedByHand: new Set(), resting: new Set(), ...more });
const onScreen = (name?: string, more: Partial<TreeLook> = {}) => look({ lastOnScreen: name, agentOnScreen: name, ...more });
const drawn = (t: AgentsTree, at: TreeLook = look()) => {
  const { stand, foot } = arranged(groups(t), at);
  return [stand, foot].map((part) => part.map((g) => g.agent.name).join(" ")).join(" | ");
};

describe("the order of the Agents", () => {
  test("one goes before another, or after all; the others keep their order", () => {
    expect(names(movedAgent(three, "tally", "harbor"))).toBe("tally harbor (ledger)");
    expect(names(movedAgent(three, "harbor", ""))).toBe("(ledger) tally harbor");
    expect(names(movedAgent(three, "harbor", "harbor"))).toBe("harbor (ledger) tally");
    expect(names(movedAgent(three, "nobody", "harbor"))).toBe("harbor (ledger) tally");
  });

  test("a step of the keys passes one that is on the screen's list, and ends at both ends", () => {
    const list = ["a", "b", "c"];
    expect([beforeStep(list, "b", -1), beforeStep(list, "b", 1), beforeStep(list, "a", 1)]).toEqual(["a", "", "c"]);
    expect([beforeStep(list, "a", -1), beforeStep(list, "c", 1), beforeStep(list, "x", 1)]).toEqual([null, null, null]);
  });

  test("no change of a state moves an Agent, nor takes one to the foot or back", () => {
    const t = tree(["harbor", "ledger", "tally"].map((name) => agent(name, { main: name, hidden: name === "ledger" })));
    for (const state of ["working", "waiting", "idle", "asks", "background", "starting"]) {
      const live = ["harbor", "ledger", "tally"].map((id, i) => session(`${id}:${i === 0 ? "idle" : state}`));
      const { stand, foot } = arranged(groups(t, live), look());
      expect([stand, foot].map((part) => part.map((g) => g.agent.name))).toEqual([["harbor", "tally"], ["ledger"]]);
    }
  });
});

test("the group on the screen is open and each other one is shut, and an arrow turns one of them", () => {
  const open = (at: TreeLook) => ["harbor", "ledger", "tally"].filter((name) => isOpenIn(at, name)).join(" ");
  expect(open(look())).toBe("");
  expect(open(onScreen("harbor"))).toBe("harbor");
  expect(open(onScreen("harbor", { turnedByHand: new Set(["tally"]) }))).toBe("harbor tally");
  expect(open(onScreen("harbor", { turnedByHand: new Set(["harbor"]) }))).toBe("");
});

describe("what is at rest", () => {
  const now = Date.parse("2026-12-31T12:00:00Z");
  const ago = (minutes: number) => new Date(now - minutes * 60_000).toISOString();
  const main = (state: string, minutes: number, more: Partial<Session> = {}): Session => {
    const s = session(`m@ledger:${state}`);
    return { ...s, kalfaAgent: "ledger", kalfaRole: "main", started: ago(300), status: { ...s.status!, since: ago(minutes) }, ...(s.shown && { shown: { ...s.shown, since: ago(minutes) } }), ...more };
  };
  const event = (minutes: number, more: Partial<ActivityEvent> = {}): ActivityEvent => ({ kind: "task", at: ago(minutes), ...more });
  const rests = (more: Partial<TreeAgent>, live: Session[] = [], opening: string[] = []) => {
    const t = tree([agent("ledger", more)]);
    const at = restsFrom(t, treeView(t, live), new Set(opening)).get("ledger");
    return at !== undefined && at <= now;
  };

  test("an Agent with no row whose main session did nothing for an hour, or that has none", () => {
    expect(rests({})).toBe(true);
    expect([59, 61].map((minutes) => rests({ main: "m" }, [main("idle", minutes)]))).toEqual([false, true]);
    expect(rests({ main: "m" }, [main("idle", 300, { started: ago(5) })])).toBe(false);
    expect(rests({ main: "m" }, [main("idle", 300, { stopped: { at: ago(200), asleep: true } })])).toBe(true);
  });

  test("not one whose main session works, asks, starts, ended or holds a prompt", () => {
    for (const state of ["working", "background", "waiting", "asks", "starting"]) expect(rests({ main: "m" }, [main(state, 300)])).toBe(false);
    expect(rests({ main: "m" }, [main("idle", 300, { stopped: { at: ago(200) } })])).toBe(false);
    expect(rests({ main: "m" }, [main("idle", 300, { waiting: { count: 1, reason: "draft", first: "look" } })])).toBe(false);
    expect(rests({}, [], ["ledger"])).toBe(false);
    const second = { ...main("working", 300), id: "n" };
    expect(rests({ main: "m", mains: ["m", "n"] }, [main("idle", 300), second])).toBe(false);
  });

  test("not one with a row, also when that is idle, nor in the hour after the last one went", () => {
    expect(rests({ workers: [node("w")] }, [session("w@ledger:idle")])).toBe(false);
    expect(rests({ yours: [node("w")] }, [session("w@ledger:idle")])).toBe(false);
    expect(rests({ threads: [thread("t", { waits: "operator" })] })).toBe(false);
    expect(rests({ threads: [thread("t")] })).toBe(true);
    const done = (minutes: number) => over("w@ledger:idle", { kalfaAgent: "ledger", over: { at: ago(minutes), task: "t" } });
    expect([30, 90].map((minutes) => rests({ workers: [node("w")] }, [done(minutes)]))).toEqual([false, true]);
    expect([30, 90].map((minutes) => rests({ activity: [event(minutes)] }))).toEqual([false, true]);
    expect(rests({ activity: [{ kind: "task", day: "2026-12-30" }] })).toBe(true);
  });

  test("not in the hour after this window saw a row go that left no trace, or saw a new Project come", () => {
    const t = tree([agent("ledger", { yours: [node("w")] })]);
    const seen = new Map<string, number>();
    const at = (minutes: number, live: Session[], ...names: string[]) => {
      const view = treeView(t, live, names.map((name) => project(name)));
      return [...restsUnseen(restsFrom(t, view, new Set()), view, seen, now + minutes * 60_000)].filter(([, from]) => from <= now + minutes * 60_000).map(([key]) => key);
    };
    expect(at(0, [session("w@ledger:idle")], "pier")).toEqual(["project pier"]);
    expect(at(1, [], "pier", "crane")).toEqual(["project pier"]);
    expect(at(59, [], "pier", "crane")).toEqual(["project pier"]);
    expect(at(61, [], "pier", "crane")).toEqual(["ledger", "project pier", "project crane"]);
  });

  test("stands at the foot in the order of the Agents, but never the one that was on the screen last", () => {
    const t = tree([agent("harbor"), agent("ledger", { hidden: true }), agent("tally"), agent("atlas")]);
    const resting = new Set(["harbor", "ledger", "tally"]);
    expect(drawn(t, look({ resting }))).toBe("atlas | harbor ledger tally");
    expect(drawn(t, onScreen("tally", { resting }))).toBe("tally atlas | harbor ledger");
    expect(drawn(t, look({ lastOnScreen: "tally", resting }))).toBe("tally atlas | harbor ledger");
  });

  test("a Project that no Agent owns follows the same rule, but with no Agents the tree lists them all", () => {
    const of = (agents: TreeAgent[], activity: ActivityEvent[] = []) => {
      const t = tree(agents, [node("p")], { activity });
      const view = treeView(t, [session("p@pier:idle")], [project("pier"), project("crane"), project("reef")]);
      const resting = new Set([...restsFrom(t, view, new Set())].filter(([, at]) => at <= now).map(([key]) => key));
      const atFoot = (at: Partial<TreeLook> = {}) => view.projects.filter((g) => isProjectAtFoot(g, look({ resting, ...at }))).map((g) => g.project.name).join(" ");
      return [atFoot(), atFoot({ lastOnScreen: "project reef" })];
    };
    expect(of([agent("ledger")])).toEqual(["crane reef", "crane"]);
    expect(of([agent("ledger")], [event(30, { project: "crane" })])).toEqual(["reef", ""]);
    expect(of([])).toEqual(["", ""]);
  });
});

describe("the counts of a shut group", () => {
  const count = (states: string[], more: Partial<TreeAgent> = {}) => {
    const live = states.map((s, i) => session(`s${i}@infra:${s}`));
    const { asks, works } = rowCounts(groups(tree([agent("infra", { main: "s0", workers: states.slice(1).map((_, i) => node(`s${i + 1}`)), ...more })]), live)[0]);
    return `${asks} ${works}`;
  };
  test("are the rows that ask and those that work, and not the main session, which the header is", () => {
    expect(count(["working", "waiting", "working"])).toBe("1 1");
    expect(count(["waiting", "asks", "waiting"])).toBe("2 0");
    expect(count(["idle", "background", "idle", "starting"])).toBe("0 2");
    expect(count(["waiting"])).toBe("0 0");
  });
  test("have an orchestrator with its workers and each request once", () => {
    expect(count(["idle", "waiting", "working"], { workers: [], orchestrators: [orchestrator("s1", { started: [node("s2")] })] })).toBe("1 1");
    expect(count(["idle", "waiting"], { workers: [], threads: [thread("r", { session: "s1" })] })).toBe("1 0");
    expect(count(["idle", "waiting"], { workers: [], threads: [thread("r", { session: "s1", waits: "operator" })] })).toBe("1 0");
    expect(count(["waiting"], { threads: [thread("r", { session: "s0" })] })).toBe("0 0");
    expect(count(["idle"], { threads: [thread("r", { waits: "operator" })] })).toBe("1 0");
  });
  test("have nothing of a request that the Agent sent", () => {
    const sent = thread("r", { from: { agent: "work" }, waits: "operator" });
    const all = groups(tree([agent("work", { orchestrators: [orchestrator("o", { sent: ["r"] })] }), agent("infra", { threads: [sent] })]), [session("o@work:idle")]);
    expect(all.map(rowCounts)).toEqual([{ asks: 0, works: 0 }, { asks: 1, works: 0 }]);
  });
  test("have no session whose work is over, and take a held prompt and an ended program for a question", () => {
    const of = (s: Session) => rowCounts(groups(tree([agent("infra", { workers: [node("w")] })]), [s])[0]);
    expect(of(over("w@infra:idle"))).toEqual({ asks: 0, works: 0 });
    expect(of(over("w@infra:asks"))).toEqual({ asks: 1, works: 0 });
    expect(of({ ...session("w@infra:working"), waiting: { count: 1, reason: "draft", first: "x" } })).toEqual({ asks: 1, works: 0 });
    expect(of({ ...session("w@infra:idle"), stopped: { at: "2026-12-31T09:00:00Z" } })).toEqual({ asks: 1, works: 0 });
  });
  test("are those of its sessions for a Project that no Agent owns", () => {
    const view = treeView(tree([], [node("a"), node("b")]), [session("a@pier:waiting"), session("b@pier:working")], [project("pier")]);
    expect(projectCounts(view.projects[0])).toEqual({ asks: 1, works: 1 });
  });
});

describe("the hidden Agents", () => {
  test("each is at the foot, but the one on the screen stands in its own place", () => {
    expect(drawn(three)).toBe("harbor tally | ledger");
    expect(drawn(three, onScreen("harbor"))).toBe("harbor tally | ledger");
    expect(drawn(three, onScreen("ledger"))).toBe("harbor ledger tally | ");
    expect(drawn(three, look({ lastOnScreen: "ledger" }))).toBe("harbor tally | ledger");
    expect(drawn(hiddenAgent(three, "ledger", false))).toBe("harbor ledger tally | ");
    expect(drawn(hiddenAgent(three, "tally", true))).toBe("harbor | ledger tally");
  });

  const at = (more: Partial<TreeAgent>, ...live: Session[]) => {
    const [g] = groups(tree([agent("ledger", { hidden: true, ...more })]), live);
    return [asksOf(g), markState(g)];
  };
  test("its mark has the strongest state of all its sessions, and the count says what waits for the Operator", () => {
    expect(at({})).toEqual([0, undefined]);
    expect(at({ main: "m" }, session("m:idle"))).toEqual([0, "idle"]);
    expect(at({ main: "m", workers: [node("w")] }, session("m:idle"), session("w:working"))).toEqual([0, "working"]);
    expect(at({ main: "m", workers: [node("w")], yours: [node("y")] }, session("m:working"), session("w:waiting"), session("y:asks"))).toEqual([2, "waiting"]);
    expect(at({ threads: [thread("t", { session: "q" })] }, session("q:waiting"))).toEqual([1, "waiting"]);
    expect(at({ threads: [thread("t", { waits: "operator" })] })).toEqual([1, "waiting"]);
    expect(at({ main: "m" }, { ...session("m:idle"), waiting: { count: 1, first: "x", reason: "draft" } as Session["waiting"] })).toEqual([1, "waiting"]);
    expect(at({ workers: [node("w")] }, over("w:idle"))).toEqual([0, undefined]);
    const several = { main: "a", mains: ["a", "b"] };
    expect(at(several, session("a:idle"), session("b:working"))).toEqual([0, "working"]);
    expect(at(several, session("a:working"), session("b:waiting"))).toEqual([1, "waiting"]);
  });
});

test("the menu of an Agent moves it, hides it and brings it back, in the ways that are open to it", () => {
  const menu = (name: string, at = look()) => agentMenu(name, undefined, placeOfAgent(groups(three), at, name)).map((e) => e.command);
  expect(menu("harbor")).toEqual(["open", "agentDown", "hideAgent", "removeAgent"]);
  expect(menu("tally")).toEqual(["open", "agentUp", "hideAgent", "removeAgent"]);
  expect(menu("ledger")).toEqual(["open", "showAgent", "removeAgent"]);
  expect(menu("ledger", onScreen("ledger"))).toEqual(["open", "agentUp", "agentDown", "showAgent", "removeAgent"]);
  const main = { ...session("m:idle"), kalfaAgent: "ledger", kalfaRole: "main" as const };
  expect(sessionMenu(main, undefined, placeOfAgent(groups(three), look(), "ledger")).map((e) => e.command)).toContain("showAgent");
  expect(sessionMenu({ ...main, kalfaRole: "worker" }, undefined, placeOfAgent(groups(three), look(), "ledger")).some((e) => /Agent$/.test(e.command))).toBe(false);
});
