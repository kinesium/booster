import { describe, expect, test } from "vitest";
import type { AgentsTree, Session } from "./core";
import { agent, node, orchestrator, over, session, thread, tree } from "./fixtures";
import { treeView } from "./tree";
import { movesOf, stationsOf } from "./treeMoves";

const main: Session = { ...session("m@quay:idle"), kalfaRole: "main" };
const worker = (id: string, state = "working", by = "m"): Session => ({ ...session(`${id}@quay:${state}`), kalfaRole: "worker", startedBy: by });
const quay = (more: Parameters<typeof agent>[1]): AgentsTree => tree([agent("quay", { main: "m", ...more })]);
const at = (t: AgentsTree, live: Session[]) => stationsOf(treeView(t, live));
const workers = (...ids: string[]) => quay({ workers: ids.map((id) => node(id, { role: "worker" })) });

describe("what changed in the tree", () => {
  test("a worker that starts, under the session that started it", () => {
    expect(movesOf(at(workers(), [main]), at(workers("w"), [main, worker("w")]))).toEqual([{ kind: "start", id: "w", state: "working", over: "m" }]);
  });

  test("a worker whose work is over, up to the session that started it, and no word when it ends later", () => {
    const [works, closed] = [at(workers("w"), [main, worker("w")]), at(workers("w"), [main, over("w@quay:idle", { startedBy: "m" })])];
    expect(movesOf(works, closed)).toEqual([{ kind: "end", id: "w", state: "over", over: "m" }]);
    expect(movesOf(closed, at(workers(), [main]))).toEqual([]);
    expect(movesOf(at(workers(), [main]), closed)).toEqual([]); // it ended before the tree showed it
  });

  test("a session that works again after its end is a turn", () => {
    const [closed, again] = ["idle", "working"].map((state) => at(workers("w"), [main, over(`w@quay:${state}`, { startedBy: "m" })]));
    expect(movesOf(closed, again)).toEqual([{ kind: "turn", id: "w", state: "working", over: "m" }]);
  });

  test("a session that changes its state, and none for one that goes on", () => {
    const now = at(workers("w", "v"), [{ ...main, status: { state: "working", since: "" } }, worker("w", "waiting"), worker("v")]);
    expect(movesOf(at(workers("w", "v"), [main, worker("w"), worker("v")]), now)).toEqual([
      { kind: "turn", id: "m", state: "working", over: undefined },
      { kind: "turn", id: "w", state: "waiting", over: "m" },
    ]);
  });

  test("sees the sessions of an orchestrator, on a thread, and of a Project", () => {
    const all = [main, worker("o"), worker("ow", "working", "o"), { ...session("r@quay:idle") }, session("y@quay:idle")];
    const t = quay({ orchestrators: [orchestrator("o", { started: [node("ow")] })], threads: [thread("t", { to: "quay", session: "r" })], yours: [node("y")] });
    expect([...at(t, all).keys()].sort()).toEqual(["m", "o", "ow", "r", "y"]);
  });

  test("a tree that comes back after a fault tells no starts", () => {
    const ids = ["a", "b", "c", "d", "e", "f", "g"];
    const full = at(workers(...ids), [{ ...main, status: { state: "working", since: "" } }, ...ids.map((id) => worker(id))]);
    expect(movesOf(at(workers(), [main]), full).map((m) => m.id)).toEqual(["m"]);
  });
});
