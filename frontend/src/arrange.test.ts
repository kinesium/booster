import { describe, expect, test } from "vitest";
import { arranged, asksOf, beforeStep, hiddenAgent, markState, movedAgent, placeOfAgent } from "./arrange";
import type { AgentsTree, Session, TreeAgent } from "./core";
import { agent, node, over, session, thread, tree } from "./fixtures";
import { agentMenu, sessionMenu } from "./sessionMenu";
import { treeView } from "./tree";

const three = tree([agent("harbor"), agent("ledger", { hidden: true }), agent("tally")]);
const names = (t: AgentsTree) => t.agents.map((a) => (a.hidden ? `(${a.name})` : a.name)).join(" ");
const groups = (t: AgentsTree, live: Session[] = []) => treeView(t, live).groups;
const drawn = (t: AgentsTree, onScreen?: string) => {
  const { stand, foot } = arranged(groups(t), onScreen);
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
      const { stand, foot } = arranged(groups(t, live), undefined);
      expect([stand, foot].map((part) => part.map((g) => g.agent.name))).toEqual([["harbor", "tally"], ["ledger"]]);
    }
  });
});

describe("the hidden Agents", () => {
  test("each is at the foot, but the one on the screen stands in its own place", () => {
    expect(drawn(three)).toBe("harbor tally | ledger");
    expect(drawn(three, "harbor")).toBe("harbor tally | ledger");
    expect(drawn(three, "ledger")).toBe("harbor ledger tally | ");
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
  const menu = (name: string, onScreen?: string) => agentMenu(name, undefined, placeOfAgent(groups(three), onScreen, name)).map((e) => e.command);
  expect(menu("harbor")).toEqual(["open", "agentDown", "hideAgent", "removeAgent"]);
  expect(menu("tally")).toEqual(["open", "agentUp", "hideAgent", "removeAgent"]);
  expect(menu("ledger")).toEqual(["open", "showAgent", "removeAgent"]);
  expect(menu("ledger", "ledger")).toEqual(["open", "agentUp", "agentDown", "showAgent", "removeAgent"]);
  const main = { ...session("m:idle"), kalfaAgent: "ledger", kalfaRole: "main" as const };
  expect(sessionMenu(main, undefined, placeOfAgent(groups(three), undefined, "ledger")).map((e) => e.command)).toContain("showAgent");
  expect(sessionMenu({ ...main, kalfaRole: "worker" }, undefined, placeOfAgent(groups(three), undefined, "ledger")).some((e) => /Agent$/.test(e.command))).toBe(false);
});
