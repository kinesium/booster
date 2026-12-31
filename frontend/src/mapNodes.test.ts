import { describe, expect, test } from "vitest";
import type { Session, ToolNow } from "./core";
import { agent, node, orchestrator, over, project, session, thread, tree } from "./fixtures";
import { sessionState } from "./model";
import { boxesOf, kinOf, mapScene, sessionOf, shapeOf, wordsOf, type MapNode, type MapScene, type SessionNode, type ThreadNode } from "./mapNodes";
import { marksOfSessions, treeView } from "./tree";

const now = new Date("2026-12-12T10:26:00Z");

const quay = agent("quay", { main: "q", workers: [node("crates")], orchestrators: [orchestrator("night", { started: [node("ink")], sent: ["r1"] })], yours: [node("mine")] });
const infra = agent("infra", { main: "i", threads: [thread("r1", { from: { agent: "quay" }, session: "r", workers: [node("w")] }), thread("r2", { from: { agent: "quay" } }), thread("r3", { from: { agent: "nobody" } })] });
const live = ["q@quay:idle", "crates@quay:working", "night@quay:working", "ink@quay:waiting", "mine@quay:idle", "i@infra:idle", "r@infra:working", "w@infra:working", "alone@orchard:idle", "f:idle"].map(session);
const sceneOf = (sessions: Session[] = live): MapScene => mapScene(treeView(tree([quay, infra, agent("still")], [node("alone"), node("f")]), sessions, [project("orchard"), project("empty")]));

/** The boxes as "id(kids)". */
const drawn = (n: MapNode): string => (n.kids.length ? `${n.id}(${n.kids.map(drawn).join(" ")})` : n.id);

describe("what stands on the map", () => {
  test("each Agent is a tree of its sessions, with those of an orchestrator and of a thread one step further", () => {
    expect(sceneOf().trees.map(drawn)).toEqual(["a:quay(s:crates s:night(s:ink) s:mine)", "a:infra(t:r1(s:w) t:r2 t:r3)", "a:still", "g:orchard(s:alone)"]);
  });
  test("an Agent with no session is a name at the foot, and what has no Agent stands there with its sessions only", () => {
    expect(sceneOf().trees.filter((t) => t.quiet).map((t) => t.name)).toEqual(["still"]);
    expect(sceneOf([]).trees.map((t) => t.id)).toEqual(["a:quay", "a:infra", "a:still"]);
  });
  test("a thread goes from the orchestrator that sent it, else from the Agent that asks, and an Agent that is not there asks from nowhere", () => {
    expect(sceneOf().threads.map((t) => `${t.from} > ${t.to}`)).toEqual(["s:night > t:r1", "a:quay > t:r2"]);
  });
  test("a session is found where it stands, also the main one and the one on a thread", () => {
    const of = boxesOf(sceneOf());
    expect([of.get("q"), of.get("r"), of.get("ink"), of.get("nobody")]).toEqual(["a:quay", "t:r1", "s:ink", undefined]);
  });
  test("a thread that waits for the release has the state of what waits", () => {
    const held = mapScene(treeView(tree([agent("infra", { threads: [thread("r1", { waits: "operator" })] })]), []));
    expect(held.nodes.get("t:r1")!.state).toBe("waiting");
  });
});

test("each box has the state that the mark of its session has in every other place, also in a pause", () => {
  const stateOf = (s: Session) => (s.id === "crates" ? "paused" : sessionState(s));
  const view = treeView(tree([quay, infra]), live.map((s) => (s.id === "night" ? session("night@quay:idle") : s)));
  const { nodes } = mapScene(view, stateOf);
  const ofBoxes = [...nodes.values()].flatMap((n): [string, string][] => (n.kind !== "head" && sessionOf(n) ? [[sessionOf(n)!.id, n.state]] : []));
  const marks = marksOfSessions(view, stateOf);
  expect(ofBoxes).toEqual(ofBoxes.map(([id]) => [id, marks.get(id)!.state]));
  expect(ofBoxes).toEqual(expect.arrayContaining([["crates", "paused"], ["night", "waits"], ["r", "working"]]));
});

test("a change of a state moves no box, one more session does", () => {
  const was = shapeOf(sceneOf());
  expect(shapeOf(sceneOf(live.map((s) => (s.id === "crates" ? session("crates@quay:waiting") : s))))).toBe(was);
  expect(shapeOf(sceneOf(live.filter((s) => s.id !== "crates")))).not.toBe(was);
});

test("to a box belong its own branch, the way to its Agent, and the other ends of their threads", () => {
  const kin = (id: string) => [...kinOf(sceneOf(), id)].sort();
  expect(kin("s:crates")).toEqual(["a:infra", "a:quay", "s:crates", "s:night", "t:r1", "t:r2"].filter((id) => !["s:night", "t:r1"].includes(id)));
  expect(kin("s:night")).toEqual(["a:infra", "a:quay", "s:ink", "s:night", "t:r1", "t:r2"]);
  expect(kin("s:alone")).toEqual(["g:orchard", "s:alone"]);
});

describe("the words under a name", () => {
  const tool = (name: string, detail?: string): { tool: ToolNow } => ({ tool: { name, detail, since: "2026-12-12T10:20:00Z" } });
  const says = (s: Session) => {
    const n = [...mapScene(treeView(tree([agent("quay", { workers: [node(s.id)] })]), [s])).nodes.values()].find((n) => n.id === `s:${s.id}`)!;
    return wordsOf(n as SessionNode, "/home/me", now);
  };
  test("of one that works: its tool and what it works on, and nothing new while it thinks", () => {
    expect(says({ ...session("a@quay:working"), ...tool("Edit", "/p/quay/src/crane.ts") })).toEqual({ text: "Edit", code: "src/crane.ts" });
    expect(says(session("a@quay:working"))).toBeNull();
    expect(says(session("a@quay:background"))).toEqual({ text: "1 task in the background" });
  });
  test("of one that waits: that it asks, and what", () => {
    expect(says(session("a@quay:asks"))).toEqual({ asks: "asks", text: "Merge it?", code: undefined });
    const wants: Session = { ...session("a@quay"), status: { state: "waiting", since: "", detail: "Bash" }, ...tool("Bash", "npm install") };
    expect(says(wants)).toEqual({ asks: "asks to run", text: undefined, code: "npm install" });
    expect(says({ ...session("a@quay:idle"), stopped: { why: "" } } as unknown as Session)).not.toBeNull();
  });
  test("of one at rest: since when", () => {
    const rests: Session = { ...session("a@quay"), status: { state: "idle", since: "2026-12-12T10:14:00Z" } };
    expect(says(rests)).toEqual({ text: "idle", age: "12 min" });
    expect(says(session("a@quay"))).toEqual({ text: "nothing reported yet" });
  });
  test("none for a session whose work is over: it has no box", () => {
    expect([...sceneOf([...live.filter((s) => s.id !== "crates"), over("crates@quay:idle")]).nodes.keys()]).not.toContain("s:crates");
  });
  test("of a thread: what its session does, else what happened last, or that it waits for the release", () => {
    const of = (more: Parameters<typeof thread>[1], sessions: Session[] = []) => wordsOf(mapScene(treeView(tree([agent("infra", { threads: [thread("r1", more)] })]), sessions)).nodes.get("t:r1") as ThreadNode, "/home/me", now);
    expect(of({ session: "r" }, [{ ...session("r@infra:working"), ...tool("Bash", "make plan") }])).toEqual({ text: "Bash", code: "make plan" });
    expect(of({})).toEqual({ text: "infra took it", age: "6 min" });
    expect(of({ waits: "operator" })).toEqual({ asks: "waits for your release" });
  });
});
