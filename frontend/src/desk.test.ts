import { describe, expect, test } from "vitest";
import { arranged, asksAfter, barStep, deskTabs, movedTab } from "./desk";
import type { Session } from "./core";
import { agent, node, session, tree } from "./fixtures";
import { treeView } from "./tree";

const ids = (list: readonly Session[]) => list.map((s) => s.id).join(" ");

describe("the tabs of the Desk", () => {
  const live = [session("bread:idle"), session("w@quay:idle"), { ...session("away:idle"), kalfaAgent: "quay" }, { ...session("lost:idle"), kalfaAgent: "gone" }, session("fan:working")];
  test("are the sessions of no Project and no Agent, a new one at the end", () => expect(ids(deskTabs(live, null))).toBe("bread fan"));
  test("have one of an Agent that the registry does not have, since no group of the tree does", () => {
    const view = treeView(tree([agent("quay", { yours: [node("away")] })], [node("bread"), node("lost"), node("fan")]), live);
    expect(ids(deskTabs(live, view))).toBe("bread lost fan");
  });
  test("stand as the Operator arranged them, before those that came since", () => {
    const [a, b, c, d] = ["a", "b", "c", "d"].map((id) => session(id));
    const placed = arranged([a, b, c, d], ["c", "a", "b"]);
    expect(ids(deskTabs(placed, null))).toBe("c a b d");
    expect(ids(placed)).toBe("a b c d");
  });
  test("one moves among the others and stays in the row", () => {
    expect(movedTab(["a", "b", "c"], "a", 2)).toEqual(["b", "c", "a"]);
    expect(movedTab(["a", "b", "c"], "c", 0)).toEqual(["c", "a", "b"]);
    expect(movedTab(["a", "b", "c"], "c", 9)).toEqual(["a", "b", "c"]);
    expect(movedTab(["a", "b", "c"], "gone", 0)).toEqual(["a", "b", "c"]);
  });
});

describe("the bar over the terminal", () => {
  const begun = (state: string, more: Partial<Session> = {}) => ({ ...session(`a:${state}`), first: "Why is the sea salt?", ...more });
  test("keeps the words while the program starts and has not taken them", () => {
    expect([barStep(begun("starting"), 0), barStep(begun("starting"), asksAfter - 1), barStep(begun("idle"), 5000)]).toEqual(["waits", "waits", "waits"]);
  });
  test("goes into the terminal once the program took them", () => {
    expect(["working", "idle", "asks", "waiting"].map((s) => barStep(begun(s, { first: undefined }), 0))).toEqual(["goes", "goes", "goes", "goes"]);
  });
  test("opens the terminal at once for a question of the program itself, and when the program ended", () => {
    expect(barStep(begun("starting"), asksAfter)).toBe("opens");
    expect(barStep(begun("waiting"), 0)).toBe("opens");
    expect(barStep(begun("waiting", { stopped: { at: "" } }), 0)).toBe("opens");
  });
});
