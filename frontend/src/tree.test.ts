import { describe, expect, test } from "vitest";
import type { Session, TreeAgent } from "./core";
import { agent, node, orchestrator, over, overviewTask, past, project, session, thread, tree } from "./fixtures";
import { sessionState } from "./model";
import { ageOf, agentMoves, footOf, hangsFrom, headerState, lastMove, marksOfSessions, movedOf, nowOf, readDue, repositoryName, requestMark, rowOfSession, rowsOf, rowState, threadText, toolText, treeView, type TreeBranch, type TreeGroup, type TreeRow } from "./tree";

const now = new Date("2026-12-12T11:00:00Z");
const ids = (rows: TreeRow[]) => rows.map((r) => `${r.session.id}${r.end ? ` ${r.end}` : ""}`);

describe("treeView", () => {
  test("a group is its main session, what it started, the threads it received, then the Operator's sessions", () => {
    const live = ["m@infra:idle", "w@infra:working", "c@doma:idle", "q@infra:idle", "t@infra:working", "y@infra:idle"].map(session);
    const infra = agent("infra", {
      main: "m",
      workers: [node("w", { role: "worker", started: [node("c")] })],
      threads: [thread("r1", { session: "q", workers: [node("t", { role: "worker" })] }), thread("r2")],
      yours: [node("y")],
    });
    const [g] = treeView(tree([infra]), live).groups;
    expect(g.main?.session.id).toBe("m");
    expect(ids(g.line)).toEqual(["w", "c doma"]); // what a worker started follows it
    expect(g.branches.map((b) => [b.key, b.target?.id, ids(b.rows)])).toEqual([
      ["r1", "q", ["t"]],
      ["r2", "m", []], // no session took it: the main one
      ["yours", undefined, ["y"]],
    ]);
  });

  test("a row names the repository only outside the Agent's store, and a folder in no Project", () => {
    const live = ["a@infra:idle", "b@doma:idle", "c:idle"].map(session);
    const rows = [node("a"), node("b"), node("c")];
    expect(ids(treeView(tree([agent("infra", { yours: rows })]), live).groups[0].branches[0].rows)).toEqual(["a", "b doma", "c x"]);
    expect(ids(treeView(tree([], rows), live).loose)).toEqual(["a infra", "b doma", "c x"]);
  });

  test("a session that ended since the answer is left out, and what it started stays", () => {
    const g = treeView(tree([agent("infra", { main: "gone", workers: [node("w", { started: [node("c")] })] })]), [session("c@infra:idle")]).groups[0];
    expect(g.main).toBeUndefined();
    expect(ids(g.line)).toEqual(["c"]);
  });

  describe("an orchestrator", () => {
    const live = ["m@work:idle", "o@work:idle", "w@work:idle", "c@work:idle", "o2@work:idle", "r@work:idle", "i@infra:idle", "q@infra:idle"].map(session);
    const work = agent("work", {
      main: "m",
      orchestrators: [orchestrator("o", { started: [node("w", { role: "worker", started: [node("c")] })], sent: ["r2", "gone", "r1"] }), orchestrator("o2")],
      threads: [thread("in", { from: { agent: "infra" }, to: "work", session: "r" })],
      yours: [node("w2")],
    });
    const infra = agent("infra", { main: "i", threads: [thread("r1", { session: "q" }), thread("r2")] });
    const of = (sessions = live, a = work) => treeView(tree([a, infra]), sessions).groups;

    test("stands between the main session's workers and the requests, over its workers", () => {
      expect(of([...live, session("w2@work:idle")])[0].branches.map((b) => [b.key, b.lead?.session.id, ids(b.rows)])).toEqual([
        ["o", "o", ["w", "c"]],
        ["o2", "o2", []],
        ["in", "r", []],
        ["yours", undefined, ["w2"]],
      ]);
    });

    test("has no row for a request that it sent: the request is a row at the Agent that does the work, once a session works on it", () => {
      const [asks, asked] = of();
      expect(standing(asks)).toEqual(["o > w c", "o2 >", "r >"]);
      expect(standing(asked)).toEqual(["q >"]);
    });

    test("waits while its workers or the requests that it sent go on", () => {
      const atRest = (b: TreeBranch) => b.lead && rowState(b.lead, b, () => "idle");
      const [asks] = of(live.filter((s) => s.id !== "w" && s.id !== "c"));
      expect(asks.branches.filter((b) => b.lead).map((b) => [b.key, atRest(b)])).toEqual([["o", "waits"], ["o2", "idle"], ["in", "idle"]]);
      expect(atRest(treeView(tree([agent("work", { orchestrators: [orchestrator("o", { started: [node("w")] })] })]), live).groups[0].branches[0])).toBe("waits");
    });

    test("that ended leaves its workers in the main session's line", () => {
      const [g] = of(live.filter((s) => s.id !== "o"));
      expect(ids(g.line)).toEqual(["w", "c"]);
      expect(g.branches.map((b) => b.key)).toEqual(["o2", "in"]);
    });
  });
});

describe("the type of a row and the Agent that its work is for", () => {
  const live = ["m", "w", "c", "o", "ow", "q", "t", "y", "yw", "p"].map((id) => session(`${id}@infra:idle`));
  const marks = (a: Partial<TreeAgent>, sessions = live) =>
    treeView(tree([agent("infra", { main: "m", ...a }), agent("work", { store: "h/o/desk", repositories: [{ key: "h/o/desk", project: "desk", dir: "/p/desk" }] })], [node("p")]), sessions, [project("pier")]).groups[0].branches
      .flatMap(rowsOf)
      .map((r) => [r.session.id, r.kind, r.for.project, r.for.asker].filter(Boolean).join(" "));

  test("a request and its workers are in the colour of the Agent that asked, and all else in that of the Agent itself", () => {
    const a = {
      orchestrators: [orchestrator("o", { started: [node("ow", { role: "worker" })] })],
      threads: [thread("r", { session: "q", workers: [node("t", { role: "worker" })] })],
      yours: [node("y", { started: [node("yw")] })],
    };
    expect(marks(a)).toEqual(["o orchestrator infra", "ow worker infra", "q request desk work", "t worker desk work", "y yours infra", "yw worker infra"]);
  });

  test("a worker that leads its Task is an orchestrator, and one that no role names was given its work", () => {
    expect(marks({ orchestrators: [orchestrator("o", { role: "worker" })] })).toEqual(["o orchestrator infra"]);
    expect(treeView(tree([agent("infra", { workers: [node("w", { started: [node("c")] })] })]), live).groups[0].line.map((r) => r.kind)).toEqual(["worker", "worker"]);
  });

  test("an Agent that is not in the registry has its name and no colour", () => {
    expect(marks({ threads: [thread("r", { session: "q", from: { agent: "gone" } })] })).toEqual(["q request gone"]);
  });

  test("a session that has its place already is no second row of the request that it took, and has the colour of the Agent that asked", () => {
    expect(marks({ threads: [thread("r", { session: "m" })] })).toEqual([]);
    expect(marks({ orchestrators: [orchestrator("o")], threads: [thread("r", { session: "o" })] })).toEqual(["o orchestrator desk work"]);
  });

  test("a session of a Project that no Agent owns is the Operator's own, in the colour of the Project", () => {
    const [row] = treeView(tree([], [node("p")]), [session("p@pier:idle")], [project("pier")]).projects[0].rows;
    expect([row.kind, row.for]).toEqual(["yours", { project: "pier" }]);
  });
});

/** What hangs from an Agent's line: a row by its session, and a branch by its head with what is below it. */
const standing = (g: TreeGroup) => hangsFrom(g).map((h) => ("rows" in h ? `${h.lead?.session.id ?? h.key} > ${ids(h.rows).join(" ")}`.trim() : h.session.id));

describe("what hangs from the line of an Agent", () => {
  const live = ["m", "w", "q", "t", "y"].map((id) => session(`${id}@infra:idle`));
  const of = (a: Partial<TreeAgent>, sessions = live) => standing(treeView(tree([agent("infra", { main: "m", ...a })]), sessions).groups[0]);
  const worker = node("t", { role: "worker" });

  test("a request with a session on it, with its workers below it, and the Operator's own sessions last", () => {
    expect(of({ workers: [node("w")], threads: [thread("r", { session: "q", workers: [worker] })], yours: [node("y")] })).toEqual(["w", "q > t", "y"]);
  });

  test("no request on which no session works, unless it waits for the Operator's release", () => {
    expect(of({ threads: [thread("r")] })).toEqual([]);
    expect(of({ threads: [thread("r", { waits: "operator" })] })).toEqual(["r >"]);
  });

  test("the workers of a request with no row", () => {
    expect(of({ threads: [thread("r", { workers: [worker] })] })).toEqual(["t"]);
    expect(of({ threads: [thread("r", { session: "q", workers: [worker] })] }, [...live.filter((s) => s.id !== "q"), over("q@infra:idle")])).toEqual(["t"]);
  });
});

describe("the header of an Agent with several threads", () => {
  const live = (states: Record<string, string> = {}) =>
    [["a", 2], ["b", 1], ["w", 0]].map(([id, tab]) => ({ ...session(`${id}@quay:${states[id] ?? "idle"}`), ...(tab ? { tab: tab as number } : { startedBy: "b" }) }));
  const quay = tree([agent("quay", { main: "a", mains: ["a", "b"], workers: [node("w")], threads: [thread("r")] })]);
  const of = (states?: Record<string, string>, lastShown?: Record<string, string>) => treeView(quay, live(states), [], lastShown).groups[0];

  test("names the one that was on the screen last, else the first one, and none of them is a row", () => {
    expect([of().main, of({}, { quay: "b" }).main, of({}, { quay: "gone" }).main].map((r) => r?.session.id)).toEqual(["a", "b", "a"]);
    expect(of().threads.map((r) => r.session.id)).toEqual(["b", "a"]);
    expect([...of().line, ...of().branches.flatMap(rowsOf)].map((r) => r.session.id)).toEqual(["w"]);
    expect(of({}, { quay: "b" }).branches[0].target?.id).toBe("b");
  });

  test("says that one of them asks or works, whichever it names", () => {
    expect([of(), of({ b: "working" }), of({ a: "working", b: "waiting" })].map((g) => headerState(g))).toEqual(["idle", "working", "waiting"]);
  });

  test("has a thread that just began before the core's answer has it", () => {
    const fresh: Session = { ...session("c@quay:starting"), kalfaAgent: "quay", kalfaRole: "main" };
    expect(treeView(quay, [...live(), fresh], [], { quay: "c" }).groups[0].main?.session.id).toBe("c");
  });

  test("goes on with the thread that lives when the first one ends", () => {
    const [g] = treeView(quay, live().filter((s) => s.id !== "a")).groups;
    expect([g.main?.session.id, g.threads.length]).toEqual(["b", 1]);
  });

  test("finds each thread, and tells the header of what ends under it", () => {
    const view = treeView(quay, [...live().slice(0, 2), over("w@quay:idle", { startedBy: "b" })]);
    expect(rowOfSession(view, "b")?.session.id).toBe("b");
    expect(view.over.map((o) => o.to)).toEqual(["a"]);
  });
});

test("a session whose Task another machine has now: its row says where, and one that has the branch since is no such session", () => {
  const moved = { to: "macbook", since: "2026-12-26T19:42:00Z", session: { host: "booster", id: "w" } };
  const task = overviewTask("feat-tides", { moved });
  const live = ["w", "n"].map((id) => ({ ...session(`${id}@harbor:idle`), kalfaRole: "worker" as const }));
  const view = treeView(tree([agent("harbor", { workers: [node("w", { role: "worker", task }), node("n", { role: "worker", task })] })]), live);
  expect(rowOfSession(view, "w")).toMatchObject({ end: "on macbook", moved });
  expect(rowOfSession(view, "n")?.moved).toBeUndefined();
  expect(rowOfSession(view, "gone")).toBeUndefined();
  expect(rowOfSession(null, "w")).toBeUndefined();
  expect(movedOf({ id: "w" }, undefined)).toBeUndefined();
});

describe("the recent past sessions", () => {
  const live = ["m@infra:idle", "o@infra:working", "w@infra:working", "q@infra:idle", "y@infra:idle"].map(session);
  const infra = (...under: [string, string?][]) =>
    agent("infra", {
      main: "m",
      orchestrators: [orchestrator("o", { started: [node("w", { role: "worker" })] })],
      threads: [thread("r1", { session: "q" }), thread("r2")],
      yours: [node("y")],
      past: { sessions: under.map(([id, under]) => ({ ...past(`${id}@infra`), ...(under && { under }) })), all: 40 },
    });
  const places = (a: TreeAgent) => {
    const [g] = treeView(tree([a]), live).groups;
    return [...g.branches.map((b) => `${b.key}: ${b.past.map((s) => s.id)}`), `alone: ${g.past?.rows.map((s) => s.id)}`];
  };
  test("stand under what started them while that has a row, else at the foot of their group", () => {
    expect(places(infra(["a", "o"], ["b", "w"], ["c", "r1"], ["d", "y"], ["e", "m"], ["f", "gone"], ["g"], ["h", "r2"]))).toEqual(["o: a,b", "r1: c", "r2: ", "yours: ", "alone: d,e,f,g,h"]);
  });
  test("never have one that lives", () => {
    expect(places(infra(["w", "o"], ["a"]))).toEqual(["o: ", "r1: ", "r2: ", "yours: ", "alone: a"]);
  });
  test("are not there until they are asked for", () => {
    const [on] = treeView(tree([infra(["a"])]), live).groups;
    const [off] = treeView(tree([{ ...infra(), past: undefined }]), live).groups;
    expect(on.past?.all).toBe(40);
    expect(off.past).toBeNull();
  });
});

describe("a session whose work is over", () => {
  const live = ["m@infra:idle", "o@infra:idle", "a@infra:idle", "c@infra:idle"].map(session);
  const line = tree([agent("infra", { main: "m", workers: [node("a"), node("w", { started: [node("c")] })] })]);
  const of = (w: Session) => treeView(line, [...live, w]);

  test("has no row, and what it started stays", () => {
    const [before, after] = [of(session("w@infra:working")).groups[0], of(over("w@infra:idle")).groups[0]];
    expect([ids(before.line), ids(after.line)]).toEqual([["a", "w", "c"], ["a", "c"]]);
    expect(rowOfSession(of(over("w@infra:idle")), "w")).toBeUndefined();
  });

  test("has its row while its agent works, asks or has work in the background, and while something of the Operator's keeps it", () => {
    const w = over("w@infra:idle");
    for (const state of ["working", "waiting", "asks", "background"]) expect(ids(of(over(`w@infra:${state}`)).groups[0].line)).toEqual(["a", "w", "c"]);
    expect(ids(of({ ...w, over: { ...w.over!, holds: "an unsent text" } }).groups[0].line)).toContain("w");
    expect(ids(of({ ...w, waiting: { count: 1 } as Session["waiting"] }).groups[0].line)).toContain("w");
    for (const stopped of [{ at: "", asleep: true }, { at: "" }]) expect(ids(of({ ...over("w@infra:waiting"), shown: undefined, status: undefined, stopped }).groups[0].line)).toEqual(["a", "c"]);
  });

  test("tells its end to the session that started it, else to the main one", () => {
    const t = tree([agent("infra", { main: "m", orchestrators: [orchestrator("o", { started: [node("w")] })], threads: [thread("r1", { session: "a", workers: [node("q", { role: "worker" })] })] })]);
    const told = (...sessions: Session[]) => treeView(t, sessions).over.map((r) => [r.session.id, r.to]);
    expect(told(...live, over("w@infra:idle", { startedBy: "o" }), over("q@infra:idle", { startedBy: "gone" }))).toEqual([["w", "o"], ["q", "m"]]);
    expect(told(live[0], over("o@infra:idle", { startedBy: "m" }), over("w@infra:idle", { startedBy: "o" }))).toEqual([["o", "m"], ["w", "m"]]);
  });

  test("as an orchestrator leaves the parts that go on in the main session's line", () => {
    const t = tree([agent("infra", { main: "m", orchestrators: [orchestrator("o", { started: [node("c")] })] })]);
    const [g] = treeView(t, [live[0], over("o@infra:idle"), session("c@infra:working")]).groups;
    expect([ids(g.line), g.branches]).toEqual([["c"], []]);
  });
});

describe("a Project that no Agent owns", () => {
  const live = ["a@pier:idle", "b@quay:working", "f:idle", "g@gone:idle"].map(session);
  const split = (agents = [agent("quay")], projects = [project("quay"), project("pier")]) => treeView(tree(agents, [node("a", { started: [node("b"), node("f")] }), node("g")]), live, projects);
  const ids = (v: ReturnType<typeof split>) => [v.projects.map((g) => `${g.project.name}: ${g.rows.map((r) => r.session.id + r.end)}`), v.loose.map((r) => r.session.id)];

  test("takes each session in it, whoever started it", () => {
    expect(ids(split([]))).toEqual([["quay: b", "pier: a"], ["f", "g"]]);
  });

  test("is known by its repository's key before the core reads kalfa again", () => {
    const fresh = { ...project("harbour"), worktrees: [{ dir: "/p/harbour", key: "h/o/harbour" }] };
    const away = agent("harbour", { repositories: [{ key: "h/o/harbour" }] });
    expect(split([away], [fresh, project("pier")]).projects.map((g) => g.project.name)).toEqual(["pier"]);
  });
});

test("the tree is read again while an agent works, after one did, and rarely at rest", () => {
  const rest = ["a@p:idle", "b@p:waiting"].map(session);
  const at = (readAt: number, movedAt: number) => ({ readAt, movedAt });
  expect(readDue(rest, at(100_000, 80_000), 160_000)).toBe(false);
  expect(readDue(rest, at(100_000, 95_000), 160_000)).toBe(true); // while kalfa was read
  expect(readDue(rest, at(100_000, 130_000), 160_000)).toBe(true);
  expect(readDue(rest, at(100_000, 80_000), 700_000)).toBe(true);
  expect(readDue(["a@p:working"].map(session), at(100_000, 80_000), 160_000)).toBe(true);
  expect(readDue(["a@p:background", "b@p:asks"].map(session), at(100_000, 80_000), 160_000)).toBe(false); // a read costs, and a server can run for days
  expect(agentMoves(rest)).not.toBe(agentMoves(["a@p:idle", "b@p:idle"].map(session)));
});

describe("what a session does now", () => {
  const at = (state: string, more: Partial<Session> = {}, status = {}) => nowOf({ ...session(`a@infra:${state}`), ...more, status: { state: state as "idle", since: "2026-12-12T10:35:00Z", ...status } }, "/home/me", now);

  test("the tool it runs, since the tool began; with none it works", () => {
    expect(at("working", { tool: { name: "Bash", detail: "make check", since: "2026-12-12T10:57:00Z" } })).toEqual({ words: "Bash", code: "make check", age: "3 min" });
    expect(at("working", { tool: { name: "Edit", detail: "/p/infra/src/a.go", since: "2026-12-12T10:59:30Z" } })).toEqual({ words: "Edit", code: "src/a.go", age: "" });
    expect(at("working")).toEqual({ words: "works", age: "25 min" }); // pi says no more
  });

  test("what it waits for: the tool it asks about, or what the agent named", () => {
    const tool = { name: "Bash", detail: "npm test", since: "" };
    expect(at("waiting", { tool }, { detail: "Bash" })).toEqual({ words: "waits for you: Bash", code: "npm test", age: "25 min" });
    expect(at("waiting", { tool: { name: "AskUserQuestion", detail: "Which one?", since: "" } }, { detail: "AskUserQuestion" })).toEqual({ words: "waits for you: a question", text: "Which one?", age: "25 min" });
    expect(at("waiting", { tool }, { detail: "drive" }).words).toBe("waits for you: drive");
    expect(at("waiting").words).toBe("waits for you");
  });

  test("what its last text asks, since then, also while it works on something else", () => {
    const shown = { state: "waiting" as const, since: "2026-12-12T10:55:00Z", question: "Merge it?" };
    const asks = { words: "asks:", text: "Merge it?", age: "5 min" };
    expect(at("idle", { shown })).toEqual(asks);
    expect(at("working", { shown, tool: { name: "Bash", detail: "make check", since: "2026-12-12T10:57:00Z" } })).toEqual(asks);
    expect(at("waiting", { shown: { ...shown, detail: "drive" } }, { detail: "drive" }).words).toBe("waits for you: drive"); // what its program asks holds its turn
  });

  test("what runs on in the background, since its turn ended", () => {
    const shown = { state: "working" as const, since: "2026-12-12T10:35:00Z", background: 2 };
    expect(at("idle", { shown }, { background: 3 })).toEqual({ words: "works, 2 in background", age: "25 min" });
  });

  test("idle, or not there yet", () => {
    expect(at("idle")).toEqual({ words: "idle", age: "25 min" });
    expect(at("starting").words).toBe("starts");
    expect(nowOf({ ...session("a@infra"), kind: "claude" }, "/home/me", now).words).toBe("nothing reported yet");
  });

  test("a tool's words", () => {
    const say = (name: string, detail?: string) => toolText({ name, detail, since: "" }, "/p/infra", "/home/me");
    expect(say("mcp__drive__search", "x")).toEqual({ words: "drive", code: "search" });
    expect(say("Agent", "reads the styles")).toEqual({ words: "a subagent", text: "reads the styles" });
    expect(say("Write", "/home/me/.zshrc")).toEqual({ words: "Write", code: "~/.zshrc" });
    expect(say("Bash", "/p/infra/run.sh")).toEqual({ words: "Bash", code: "/p/infra/run.sh" }); // a command stays as it is
    expect(say("WebFetch", "https://go.dev")).toEqual({ words: "WebFetch", code: "https://go.dev" });
    expect(say("Edit")).toEqual({ words: "Edit" });
  });
});

test("what happened last on a thread and whose move it is, or that it waits for the Operator", () => {
  expect(threadText(thread("r"), now)).toBe("infra took it 40 min ago; infra's move");
  expect(threadText(thread("r", { status: "question", hops: 2, last: { verb: "ask", by: "infra", at: "2026-12-12T10:59:50Z" } }), now)).toBe("infra asked back; work's move");
  expect(threadText(thread("r", { waits: "operator", release: "kalfa request release r", hops: 4 }), now)).toBe("waits for your release: kalfa request release r");
});

test("the foot names three repositories and counts the rest, but never only one", () => {
  const list = ["a", "b", "c", "d", "e"].map((n) => ({ key: `h/o/${n}` }));
  const foot = (n: number, all = false) => {
    const { named, more } = footOf(list.slice(0, n), all);
    return `${named.map(repositoryName).join(" ")} +${more}`;
  };
  expect([foot(2), foot(4), foot(5), foot(5, true)]).toEqual(["a b +0", "a b c d +0", "a b c +2", "a b c d e +0"]);
  expect(repositoryName({ key: "h/o/hetzner-cloud-infra", project: "cloud-infra" })).toBe("cloud-infra");
});

test("lastMove names the Operator as you", () => {
  expect(lastMove(thread("t", { last: { verb: "release", by: "operator", at: "" } }))).toBe("you released it");
  expect(lastMove(thread("t", { last: { verb: "drop", by: "kalfa", at: "" } }))).toBe("kalfa drop");
});

test("ageOf", () => {
  expect(["2026-12-12T10:59:30Z", "2026-12-12T10:54:00Z", "2026-12-12T08:00:00Z", "2026-12-09T11:00:00Z", "2026-12-12T11:00:05Z"].map((t) => ageOf(t, now))).toEqual(["now", "6 min", "3 h", "3 d", "now"]);
  expect(ageOf("", now)).toBe("");
});

describe("the marks of the sessions", () => {
  const harbor = agent("harbor", {
    main: "m", mains: ["m", "m2"], workers: [node("w"), node("done")], orchestrators: [orchestrator("o", { started: [node("ow")] })], yours: [node("y")],
    threads: [thread("t", { from: { agent: "ledger" }, session: "q", workers: [node("qw")] })],
  });
  const live = [...["m@harbor:idle", "m2@harbor:working", "w@harbor:working", "o@harbor:idle", "ow@harbor:waiting", "y@harbor:waiting", "q@harbor:idle", "qw@harbor:working", "alone@orchard:idle", "desk:working"].map(session), over("done@harbor:idle")];
  const owned = [harbor, agent("ledger")].map((a) => ({ ...a, repositories: a.repositories.map((r) => ({ ...r, project: a.name })), store: a.repositories[0].key }));
  const marks = marksOfSessions(treeView(tree(owned, [node("alone"), node("desk")]), live, [project("orchard")]), (s) => (s.id === "w" ? "paused" : sessionState(s)));

  test("each has the sign of its type, the Agent that the work is for, and the state of its row", () => {
    const says = [...marks].map(([id, m]) => [id, m.kind, m.kind === "main" ? m.agent : (m.for.asker ?? m.for.project), m.state].join(" "));
    expect(says.sort()).toEqual([
      "alone yours orchard idle", "desk yours  working", "done worker harbor idle", "m main harbor idle", "m2 main harbor working", "o orchestrator harbor waits", "ow worker harbor waiting",
      "q request ledger waits", "qw worker ledger working", "request t request ledger waits", "w worker harbor paused", "y yours harbor waiting",
    ]);
  });
  test("a request has one before a session works on it, and in amber while it waits for the release", () => {
    const asks = (id: string, more = {}) => thread(id, { from: { agent: "ledger" }, ...more });
    const of = marksOfSessions(treeView(tree([agent("harbor", { threads: [asks("new"), asks("held", { waits: "operator" })] }), agent("ledger")]), []), sessionState);
    expect(["new", "held"].map((id) => of.get(requestMark(id))?.state)).toEqual(["none", "waiting"]);
  });
  test("none before kalfa's answer is there", () => expect(marksOfSessions(null, sessionState).size).toBe(0));
});
