import { describe, expect, test } from "vitest";
import type { Card, Session } from "./core";
import { agent, node, orchestrator, over, project, session, thread, tree } from "./fixtures";
import { goesOn, type Around } from "./goesOn";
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
  test("a session whose work is over has no box", () => {
    expect([...sceneOf([...live.filter((s) => s.id !== "crates"), over("crates@quay:idle")]).nodes.keys()]).not.toContain("s:crates");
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

describe("the second line of a box", () => {
  const tide = agent("tide", { workers: [node("w")], orchestrators: [orchestrator("o", { started: [node("p")] })], threads: [thread("r1", { session: "r", workers: [node("rw")] }), thread("r2", { session: "o" }), thread("r3"), thread("r4", { waits: "operator" })] });
  const sessions = ["o@tide:idle", "p@tide:working", "r@tide:idle", "rw@tide:working", "alone@orchard:asks"].map((s) => ({ ...session(s), shortId: `${session(s).id}4` }));
  const works = { ...session("w@tide:working"), tool: { name: "Edit", detail: "/p/tide/src/crane.ts", since: "2026-12-12T10:20:00Z" } };
  const live = [...sessions, works];
  const view = treeView(tree([tide], [node("alone")]), live, [project("orchard")]);
  const around: Around = { view, live, cards: [], home: "/home/me", now };
  const { nodes } = mapScene(view);
  const says = (id: string, more: Partial<Around> = {}) => wordsOf(nodes.get(id) as SessionNode | ThreadNode, { ...around, ...more });

  test("is that of its row in the tree", () => {
    const [{ line, branches }] = view.groups;
    const lines = new Map([...line, ...branches.flatMap((b) => b.rows), ...view.projects[0].rows].map((r) => [r.session.id, goesOn(r, undefined, around)]));
    for (const b of branches) if (b.lead) lines.set(b.lead.session.id, goesOn(b.lead, b, around));
    const boxes = { o: "s:o", p: "s:p", r: "t:r1", rw: "s:rw", alone: "s:alone", w: "s:w" };
    expect(Object.entries(boxes).map(([id, box]) => [id, says(box)])).toEqual(live.map((s) => [s.id, lines.get(s.id)]));
  });
  test("of an orchestrator at rest whose worker goes on: that it waits for its part", () => {
    expect(says("s:o")).toEqual({ kind: "waits", says: "waits for its part p4" });
    expect(says("t:r1")).toEqual({ kind: "waits", says: "waits for its part rw4" });
  });
  test("of one that waits for another card: which one", () => {
    const cards = [{ id: "a", work: { session: "p", waits: { for: "b", reason: "", since: "" } } }, { id: "b", work: { session: "r" } }] as unknown as Card[];
    const rests = mapScene(treeView(tree([tide]), live.map((s) => (s.id === "p" ? session("p@tide:idle") : s)))).nodes.get("s:p") as SessionNode;
    expect(wordsOf(rests, { ...around, cards }).says).toBe("waits for r4");
  });
  test("of a request that an orchestrator took itself: what the orchestrator says", () => {
    expect(says("t:r2")).toEqual(says("s:o"));
  });
  test("of a request that nobody works on: what happened last, or that it waits for the release", () => {
    expect(says("t:r3")).toEqual({ kind: "rests", says: "infra took it", age: "6 min" });
    expect(says("t:r3", { now: new Date("2026-12-12T10:20:10Z") })).toEqual({ kind: "rests", says: "infra took it" });
    expect(says("t:r4")).toEqual({ kind: "asks", says: "waits for your release" });
  });
});
