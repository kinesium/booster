import { describe, expect, test } from "vitest";
import { askingIn, asksAfter, barStep, conversationsOf, sinceText, talksByDay } from "./conversations";
import type { Session } from "./core";
import { agent, node, session, tree } from "./fixtures";
import { treeView } from "./tree";

const now = new Date(2026, 11, 29, 15, 0);
const at = (day: number, hour: number, minute = 0) => new Date(2026, 11, day, hour, minute).toISOString();
const talk = (text: string, since: string, more: Partial<Session> = {}): Session => {
  const s = session(text);
  return { ...s, started: since, ...(s.status && { status: { ...s.status, since } }), ...(s.shown && { shown: { ...s.shown, since } }), ...more };
};
const ids = (list: readonly Session[]) => list.map((s) => s.id).join(" ");

describe("conversationsOf", () => {
  const live = [session("bread:idle"), session("w@quay:idle"), { ...session("away:idle"), kalfaAgent: "quay" }, { ...session("lost:idle"), kalfaAgent: "gone" }, session("fan:working")];
  test("has the sessions of no Project and no Agent, the last started first", () => expect(ids(conversationsOf(live, null))).toBe("fan bread"));
  test("has one of an Agent that the registry does not have, since no group of the tree does", () => {
    const view = treeView(tree([agent("quay", { yours: [node("away")] })], [node("bread"), node("lost"), node("fan")]), live);
    expect(ids(conversationsOf(live, view))).toBe("fan lost bread");
  });
});

test("the list has today's over the earlier ones, with when each moved, and what the Operator is wanted for in its place", () => {
  const asleep = { stopped: { at: at(27, 11), asleep: true } };
  const list = [
    talk("fan:working", at(29, 14, 56)), talk("heat:asks", at(29, 14, 48)), talk("bread:idle", at(29, 9)), talk("gone:waiting", at(29, 8), { stopped: { at: at(29, 8) } }),
    talk("crew:idle", at(28, 20), asleep), talk("photos:idle", at(25, 11), asleep), talk("knots:idle", at(12, 11), asleep), talk("warranty:asks", at(27, 11), asleep),
  ];
  const said = talksByDay(list, now).map((d) => [d.title, ...d.talks.map((t) => `${t.session.id} ${t.end}${t.asks ? "!" : ""}`)]);
  expect(said).toEqual([
    ["Today", "fan 4 min", "heat asks!", "bread 6 h", "gone ended!"],
    ["Earlier", "crew yesterday", "photos Friday", "knots 12 Dec", "warranty asks!"],
  ]);
  expect(askingIn(list)).toBe(3);
  expect(talksByDay([], now)).toEqual([]);
});

test("a day of the week names only the last days", () => {
  expect([at(29, 14, 59), at(28, 1), at(27, 1), at(24, 9), at(22, 15)].map((t) => sinceText(t, now))).toEqual(["1 min", "yesterday", "Sunday", "Thursday", "22 Dec"]);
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
