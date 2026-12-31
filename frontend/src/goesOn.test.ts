import { describe, expect, test } from "vitest";
import type { Card, Session } from "./core";
import { agent, session, thread, tree } from "./fixtures";
import { fewWords, goesOn, type Around } from "./goesOn";
import { treeView, type TreeBranch } from "./tree";

const now = new Date("2026-12-31T12:00:00Z");
const ago = (minutes: number) => new Date(now.getTime() - minutes * 60_000).toISOString();
const around: Around = { view: null, live: [], cards: [], home: "/home/me", now };
const at = (state: string, more: Partial<Session> = {}, since = ago(30)): Session => ({ ...session(`s@quay:${state}`), status: { state: state as "idle", since }, ...more });
const brief = (words: string, minutes: number, state = "idle") => ({ task: "Draw a map", status: "The piers are drawn", now: words, state, at: ago(minutes) });
const does = (name: string, detail?: string) => goesOn({ session: at("working", { tool: { name, detail, since: ago(1) } }) }, undefined, around).says;
const branch = (rows: string[], sent: string[] = [], more: Partial<TreeBranch> = {}): TreeBranch => ({
  key: "o", rows: rows.map((id) => ({ session: { ...session(id), shortId: `${id}4` }, node: { id, started: [] }, kind: "worker", for: {}, end: "" })), past: [], sent, ...more,
});

describe("an agent that works", () => {
  test("the words of the model, while they are of this turn and young", () => {
    const says = (b: Session["brief"]) => goesOn({ session: at("working", { brief: b, tool: { name: "Bash", detail: "make check", since: ago(1) } }) }, undefined, around);
    expect(says(brief("draws the last piers", 6, "works"))).toEqual({ kind: "does", says: "draws the last piers" });
    expect(says(brief("draws the last piers", 11, "works")).says).toBe("runs make check");
    expect(says(brief("which of three colours?", 6, "waits")).says).toBe("runs make check");
    expect(says({ status: "The piers are drawn", at: ago(1) }).says).toBe("runs make check");
  });

  test("with none, the words of its program", () => {
    expect([
      does("Bash", "cd /p/quay && git fetch -q origin && git log"), does("Bash", "go test ./internal/brief -run TestRows -count 1"), does("Edit", "/p/quay/src/map/Piers.tsx"),
      does("Grep", "piers"), does("Agent", "look at the piers"), does("mcp__drive__search", "piers"), does("Bash"),
    ]).toEqual(["runs git fetch -q origin", "runs go test ./internal/brief -run…", "edits Piers.tsx", "searches for piers", "gives work to a subagent", "uses drive search", "uses Bash"]);
    expect(goesOn({ session: at("working") }, undefined, around).says).toBe("works");
  });
});

test("an agent that asks: the question in the model's words, else its own first words", () => {
  const asks = at("idle", { shown: { state: "waiting", since: ago(3), question: "Which of these three colours do you want for the piers?" } });
  expect(goesOn({ session: asks }, undefined, around)).toEqual({ kind: "asks", says: "Which of these three colours…" });
  expect(goesOn({ session: { ...asks, brief: brief("which of three colours?", 2, "waits") } }, undefined, around)).toEqual({ kind: "asks", says: "which of three colours?" });
  expect(goesOn({ session: { ...asks, brief: brief("which of two piers?", 4, "waits") } }, undefined, around).says).toBe("Which of these three colours…");
});

test("what else asks for the Operator", () => {
  expect(goesOn({ session: at("idle", { stopped: { at: "" } }) }, undefined, around)).toEqual({ kind: "asks", says: "its program ended" });
  expect(goesOn({ session: at("idle", { waiting: { count: 1, reason: "draft", first: "" } }) }, undefined, around)).toEqual({ kind: "asks", says: "a prompt waits for you" });
  expect(goesOn({ session: at("idle") }, branch([], [], { thread: thread("t", { waits: "operator" }) }), around)).toEqual({ kind: "asks", says: "waits for your release" });
});

describe("an agent at rest", () => {
  const card = (id: string, of: string, more: object = {}) => ({ id, work: { session: of, ...more } }) as unknown as Card;
  const waits = (over?: boolean) => [card("a", "s", { waits: { for: "b", reason: "", since: "", over } }), card("b", "other")];

  test("the card that it waits for, before its own words", () => {
    const rests = at("idle", { brief: brief("the piers are drawn", 1) });
    const other = { ...session("other"), shortId: "n5q9" };
    expect(goesOn({ session: rests }, undefined, { ...around, cards: waits(), live: [other] })).toEqual({ kind: "waits", says: "waits for n5q9" });
    expect(goesOn({ session: rests }, undefined, { ...around, cards: waits() }).says).toBe("waits for another card");
    expect(goesOn({ session: rests }, undefined, { ...around, cards: waits(true) })).toEqual({ kind: "rests", says: "the piers are drawn" });
  });

  test("a part that asks: the one that it asks, before its own words", () => {
    const part = at("idle", { owner: { session: "lead", question: "Brass or iron?" }, brief: brief("the lamps are drawn", 1) });
    const lead = { ...session("lead"), shortId: "b2n9" };
    expect(goesOn({ session: part }, undefined, { ...around, live: [lead] })).toEqual({ kind: "waits", says: "asks b2n9" });
    expect(goesOn({ session: part }, undefined, around).says).toBe("asks its owner");
    expect(goesOn({ session: { ...part, owner: { session: "lead" } } }, undefined, around)).toEqual({ kind: "rests", says: "the lamps are drawn" });
  });

  test("its parts, unless it names the wait itself", () => {
    const view = treeView(tree([agent("quay", { threads: [thread("t1", { to: "quay" })] })]), []);
    const says = (heads: TreeBranch, words = "the plan is drawn") => goesOn({ session: at("idle", { brief: brief(words, 1) }) }, heads, { ...around, view });
    expect(says(branch(["n7j"]))).toEqual({ kind: "waits", says: "waits for its part n7j4" });
    expect(says(branch(["n7j"], ["t1"])).says).toBe("waits for 2 parts");
    expect(says(branch([], ["t1"])).says).toBe("waits for quay");
    expect(says(branch([], ["gone"])).says).toBe("waits for another Agent");
    expect(says(branch(["n7j"]), "waits for the checks").says).toBe("waits for the checks");
    expect(says(branch([]))).toEqual({ kind: "rests", says: "the plan is drawn" });
  });

  test("its last words, also after the core set the moment of its state anew, and not those of its work", () => {
    const says = (b: Session["brief"]) => goesOn({ session: at("idle", { brief: b }, ago(0)) }, undefined, around).says;
    expect([says(brief("the piers are drawn", 50)), says(brief("draws the piers", 1, "works"))]).toEqual(["the piers are drawn", "its turn has ended"]);
  });

  test("a task in the background, another machine, and nothing", () => {
    expect(goesOn({ session: at("idle", { shown: { state: "working", since: ago(1), background: 2 } }) }, undefined, around)).toEqual({ kind: "waits", says: "2 tasks run on" });
    expect(goesOn({ session: at("idle"), moved: { to: "a5k1", session: { host: "booster", id: "x" } } }, undefined, around).says).toBe("its work is on a5k1");
    expect(goesOn({ session: at("idle") }, undefined, around)).toEqual({ kind: "rests", says: "its turn has ended" });
    expect(goesOn({ session: session("s") }, undefined, around).says).toBe("nothing reported yet");
  });
});

test("no more than five words", () => {
  expect([fewWords("one two  three\nfour five"), fewWords("one two three four five, six")]).toEqual(["one two three four five", "one two three four five…"]);
});
