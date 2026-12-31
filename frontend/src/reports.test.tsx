import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import type { AgentsTree, NextCard, Session, Stuck } from "./core";
import { agent, node, orchestrator, over, project, report, session, thread } from "./fixtures";
import { ForYou } from "./ForYou";
import { asksIn, countsIn, forYouList, rowsIn } from "./forYouList";
import { ProjectMarks } from "./ProjectMark";
import { ReportCard } from "./ReportCard";
import { ReportPlate } from "./ReportPlate";
import { atLastThread, factsOf, openedIn, reportLine, reportsOf, workerOf } from "./reports";
import { ThreadColumn } from "./ThreadColumn";
import { runsOf, type Run } from "./threadRuns";
import { treeView, type MarkOfSession } from "./tree";

const noop = () => {};
const now = new Date("2026-12-13T15:05:00Z");
const says = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);
const treeOf = (...agents: AgentsTree["agents"]): AgentsTree => ({ agents, folders: [], activity: [], readAt: "", problems: [], errors: [] });
const since = (s: Session, at: string): Session => ({ ...s, shown: { ...(s.shown ?? { state: s.status!.state }), since: at } });

test("a report in one line: what is there now, or why it is not done", () => {
  expect(reportLine(report("a"))).toBe("What a changed.");
  expect(reportLine(report("a", { says: undefined }))).toBe("PR of a");
  expect(reportLine(report("a", { says: undefined, proof: undefined }))).toBe("It is done.");
  expect(reportLine(report("a", { end: "not-done", proof: "no answer.\nMore of it." }))).toBe("Not done: no answer.");
  expect(reportLine(report("a", { end: "not-done", says: undefined, proof: undefined }))).toBe("Not done.");
  expect(reportLine(report("a", { end: undefined, says: undefined, proof: undefined }))).toBe("It ended.");
});

test("the facts say proof, why or answer, and the next step only where there is one", () => {
  expect(factsOf(report("a", { next: "The label" }))).toEqual([{ name: "Proof", text: "PR of a" }, { name: "Next step", text: "The label" }]);
  expect(factsOf(report("a", { end: "not-done" })).map((f) => f.name)).toEqual(["Why"]);
  expect(factsOf(report("a", { to: "post" })).map((f) => f.name)).toEqual(["Answer"]);
  expect(factsOf(report("a", { proof: undefined }))).toEqual([]);
});

test("the newest report of a session is open, until the Operator opens another one or shuts it", () => {
  const list = reportsOf([report("a"), report("x@other"), report("b")], session("m@infra"));
  expect(list.map((r) => r.id)).toEqual(["b", "a"]);
  expect(openedIn(list, undefined)).toBe("b");
  expect(openedIn(list, "a")).toBe("a");
  expect(openedIn(list, "gone")).toBe("b");
  expect(openedIn(list, null)).toBeUndefined();
  expect(openedIn([], undefined)).toBeUndefined();
});

test("a report of the Agent lies beside each of its threads, and a click on it in For you opens the last one on the screen", () => {
  const thread = (id: string, agent = "infra"): Session => ({ ...session(`${id}@infra:idle`), kalfaAgent: agent, kalfaRole: "main" });
  const worker: Session = { ...thread("w"), kalfaRole: "worker" };
  const all = [report("own", { session: "n" }), report("card", { session: "m", agent: "infra", ofAgent: true })];
  const beside = (s: Session) => reportsOf(all, s).map((r) => r.id);
  expect([thread("m"), thread("n"), worker, thread("x", "post")].map(beside)).toEqual([["card"], ["card", "own"], [], []]);
  const opens = (last: Record<string, string>) => atLastThread(all, last, [thread("m"), thread("n")]).map((r) => r.session);
  expect([opens({ infra: "n" }), opens({ infra: "gone" }), opens({})]).toEqual([["n", "n"], ["n", "m"], ["n", "m"]]);
});

test("an open report has the way to the session that did the work, while that lives", () => {
  const w = over("w@infra:idle");
  expect(workerOf(report("r", { by: "w" }), [session("a@infra"), w])).toBe(w);
  for (const none of [report("r", { by: "gone" }), report("r")]) expect(workerOf(none, [w])).toBeUndefined();
  const acts = (open: boolean, by?: string) => says(renderToStaticMarkup(<ReportCard report={report("a", { by })} open={open} now={now} sessions={[w]} onSeen={noop} onStart={noop} onSession={noop} />)).filter((t) => ["Seen", "Ask it"].includes(t));
  expect([acts(true, "w"), acts(true, "gone"), acts(true), acts(false, "w")]).toEqual([["Seen", "Ask it"], ["Seen"], ["Seen"], []]);
});

test("an open card has the proof, the next step and Seen, and says that the agent does not know of it yet", () => {
  const card = (open: boolean, waits: boolean) => says(renderToStaticMarkup(<ReportCard report={report("a", { shortId: "r5t8", next: "The label", waits })} open={open} now={now} sessions={[]} onToggle={noop} onSeen={noop} onStart={noop} onSession={noop} />));
  expect(card(true, true)).toEqual(["Work a", "r5t8", "1 h", "What a changed.", "Proof", "PR of a", "Next step", "The label", "Seen", "Your next prompt tells the agent of it"]);
  expect(card(true, false).slice(-1)).toEqual(["Seen"]);
  expect(card(false, true)).toEqual(["Work a", "r5t8", "1 h", "What a changed."]);
});

test("the next step is its cards by their names, each with Start until it is the Operator's yes", () => {
  const nextCards: NextCard[] = [
    { id: "n1", name: "Paint the gate", state: "open" },
    { id: "n2", name: "Move the gate", state: "ready", start: { state: "starting", owner: true } },
    { id: "n3", name: "Oil the gate", state: "ready", start: { state: "failed", owner: true, reason: "the Project is closed" } },
    { id: "n4", name: "Name the gate", state: "begun" },
    { id: "n5", name: "n5", state: "gone" },
  ];
  const r = report("a", { next: "The words of it", notChecked: "The run on Linux.", nextCards });
  expect(factsOf(r).map((f) => f.name)).toEqual(["Proof", "Not checked"]);
  expect(factsOf({ ...r, nextCards: [] }).map((f) => f.name)).toEqual(["Proof", "Not checked", "Next step"]);
  const html = renderToStaticMarkup(<ReportCard report={r} open now={now} sessions={[]} onSeen={noop} onStart={noop} onSession={noop} />);
  expect(says(html).slice(3)).toEqual([
    "Proof", "PR of a", "Not checked", "The run on Linux.", "Next step",
    "Paint the gate", "Start", "Move the gate", "Its owner starts", "Oil the gate", "Not started: the Project is closed", "Name the gate", "Started", "n5", "Deleted", "Seen",
  ]);
});

test("the plate names the newest report and counts the others, and opens them all", () => {
  const plate = (open: boolean, ...ids: string[]) => says(renderToStaticMarkup(<ReportPlate reports={ids.map((id) => report(id))} chosen={undefined} now={now} open={open} sessions={[]} onOpen={noop} onChoose={noop} onSeen={noop} onStart={noop} onSession={noop} />));
  expect(plate(false)).toEqual([]);
  expect(plate(false, "b")).toEqual(["Work b", "is done"]);
  expect(plate(false, "b", "a", "c")).toEqual(["Work b", "is done", "+2"]);
  expect(plate(true, "b", "a").filter((w) => w.startsWith("Work"))).toEqual(["Work b", "Work b", "Work a"]);
});

test("the column says what runs and what ended, and that there is nothing", () => {
  const column = (runs: Run[], ...ids: string[]) => says(renderToStaticMarkup(<ThreadColumn runs={runs} reports={ids.map((id) => report(id))} chosen={undefined} now={now} sessions={[]} onChoose={noop} onSeen={noop} onStart={noop} onSession={noop} onFold={noop} />));
  expect(column([])).toEqual(["Runs for this thread", "Nothing runs.", "Reports", "No report waits."]);
  expect(column([{ key: "w", state: "waiting", name: "Open at 7", shortId: "k2m6", end: "asks", asks: true, session: "w" }], "a").slice(0, 6)).toEqual(["Runs for this thread", "Open at 7", "k2m6", "asks", "Reports", "Work a"]);
});

test("what runs for a thread: the work that it gave away, and that of a starter that ended", () => {
  const main: Session = { ...session("m@infra:idle"), kalfaAgent: "infra", kalfaRole: "main" };
  const of = (text: string, startedBy: string, more: Partial<Session> = {}): Session => ({ ...session(text), title: text.split("@")[0], startedBy, ...more });
  const live = [main, since(of("w@infra:idle", "m"), "2026-12-13T12:05:00Z"), of("left@infra:working", "gone"), of("o@infra:asks", "m", { shortId: "o1o1" }), of("part@infra:working", "o"), of("own@infra:working", ""), over("done@infra:idle", { startedBy: "m" })];
  const tree = treeOf(
    agent("infra", { main: "m", workers: [node("w"), node("left"), node("done", { role: "worker" })], orchestrators: [orchestrator("o", { started: [node("part")] })], yours: [node("own")] }),
    agent("post", { threads: [thread("label", { from: { agent: "infra", session: { host: "booster", id: "m" } }, to: "post" }), thread("other", { from: { agent: "infra", session: { host: "booster", id: "o" } }, to: "post" })] }),
  );
  const view = treeView(tree, live, [project("infra")]);
  const runs = runsOf(view.groups[0], tree, main, live, now);
  expect(runs.map((r) => [r.name, r.state, r.end, r.asks])).toEqual([
    ["w", "idle", "idle 3 h", false],
    ["left", "working", "works", false],
    ["o", "waiting", "asks", true],
    ["summary label", "off", "with post", false],
  ]);
  expect(runsOf(undefined, tree, main, live, now)).toEqual([]);
});

test("For you has every question, also of a session with no Task, then what is stuck, then the reports, each the oldest first", () => {
  const ended: Session = { ...session("e@infra"), title: "Night build", shown: { state: "waiting", since: "2026-12-13T09:00:00Z" }, status: { state: "waiting", since: "2026-12-13T09:00:00Z" }, stopped: { at: "2026-12-13T09:00:00Z" } };
  const sessions = [since({ ...session("a@infra:asks"), title: "Mail" }, "2026-12-13T14:00:00Z"), session("b@infra:working"), since({ ...session("c:asks"), title: "A fan" }, "2026-12-05T14:00:00Z"), ended];
  const tree = treeOf(agent("work", { repositories: [{ key: "o/work", project: "work" }], main: "a" }), agent("infra", { threads: [thread("dns", { waits: "operator", last: { verb: "request", by: "work", at: "2026-12-10T10:00:00Z" } })] }));
  const list = forYouList(sessions, tree, [report("new", { at: "2026-12-13T15:00:00Z" }), report("old", { at: "2026-12-13T13:00:00Z", session: undefined, by: "b" })], "/home");
  expect(list.questions.map((w) => [w.name, w.says, w.session])).toEqual([["A fan", "Merge it?", "c"], ["work", "May it ask infra: summary dns", "a"], ["Mail", "Merge it?", "a"]]);
  expect(list.stuck.map((w) => w.name)).toEqual(["Night build"]);
  expect(list.reports.map((w) => [w.name, w.session])).toEqual([["Work old", undefined], ["Work new", "m"]]);
  expect(asksIn(list)).toBe(4);
  expect(countsIn(list)).toBe("3 questions, 1 stuck, 2 reports");
  expect(rowsIn(list).map((w) => w.mark)).toEqual(["c", "request dns", "a", "e", "b", undefined]);
});

test("For you has a field under what an agent asks in words, and none under a dialog, a request or an ended session", () => {
  const permission: Session = { ...session("p@infra:asks"), title: "Pier", status: { state: "waiting", since: "2026-12-13T13:00:00Z", detail: "Bash" } };
  const ended: Session = { ...session("e@infra:asks"), title: "Night build", stopped: { at: "2026-12-13T09:00:00Z" } };
  const tree = treeOf(agent("work"), agent("infra", { threads: [thread("dns", { waits: "operator", last: { verb: "request", by: "work", at: "2026-12-10T10:00:00Z" } })] }));
  const mail = since({ ...session("a@infra:asks"), title: "Mail" }, "2026-12-13T14:00:00Z");
  const list = forYouList([mail, permission, ended], tree, [], "/home");
  expect(rowsIn(list).filter((w) => w.asks).map((w) => [w.name, w.asks])).toEqual([["Mail", { text: "Merge it?", asked: "2026-12-13T14:00:00Z" }]]);
  const html = renderToStaticMarkup(<ForYou list={list} now={now} sessions={[]} marks={new Map()} onSession={noop} drafts={new Map([["session gone", { asks: { text: "Go on?", asked: "" }, text: "yes", name: "Rope" }]])} onAnswer={async () => ({ queued: false })} onReport={noop} onSeen={noop} onStart={noop} onDismiss={noop} />);
  expect(html.match(/<textarea[^>]*aria-label="([^"]*)"/g)).toHaveLength(1);
  expect(html).toContain('aria-label="Your answer to Mail"');
  expect(says(html).join(" ")).toContain("Rope does not ask that any more, and did not get “yes”.");
});

test("a row of For you has the mark of its session, with its Project beside the name, and else the mark of that Project", () => {
  const marks = new Map<string, MarkOfSession>([["a", { kind: "worker", for: { project: "post", asker: "post" }, state: "waiting" }]]);
  const list = forYouList([{ ...session("a@infra:asks"), title: "Mail" }, { ...session("d:asks"), title: "A fan" }], null, [report("a", { project: "infra" })], "/home");
  const html = renderToStaticMarkup(<ProjectMarks.Provider value={new Map([["infra", { letters: "in", colour: 1 }]])}><ForYou list={list} now={now} sessions={[]} marks={marks} onSession={noop} drafts={new Map()} onAnswer={async () => ({ queued: false })} onReport={noop} onSeen={noop} onStart={noop} onDismiss={noop} /></ProjectMarks.Provider>);
  const rows = html.split('class="wait"').slice(1).map((r) => /<\w+[^>]*? class="([^"]*)"/.exec(r)![1]);
  expect(rows).toEqual(["kind worker", expect.stringContaining("lucide-bot"), "pmark"]);
  expect(html.match(/class="where"/g)).toHaveLength(2);
});

test("For you takes the stuck Tasks that it is given, and reports alone ask nothing", () => {
  const silent = "It stopped and does not say what it waits for.";
  const live = [{ ...session("w@infra:idle"), title: "Perf", shortId: "p3r4" }];
  const stuck: Stuck[] = [
    { key: "w", session: "w", says: silent, since: "2026-12-13T12:00:00Z" },
    { key: "gone", session: "gone", says: silent, since: "2026-12-13T12:00:00Z" },
    { key: "request r", agent: "post", says: "No session works on the request of infra: A label", since: "2026-12-13T11:00:00Z" },
  ];
  const tree = treeOf(agent("post", { repositories: [{ key: "o/post", project: "post" }] }));
  expect(forYouList(live, tree, [], "/home", stuck).stuck.map((w) => [w.name, w.project, w.session, w.leaves, w.mark])).toEqual([["post", "post", undefined, "request r", "request r"], ["Perf", "infra", "w", "w", "w"]]);
  const list = forYouList(live, null, [report("a")], "/home", stuck.slice(0, 1));
  expect(asksIn(list)).toBe(1);
  expect(asksIn(forYouList([], null, [report("a")], "/home"))).toBe(0);
  const html = renderToStaticMarkup(<ForYou list={list} now={now} sessions={[]} marks={new Map()} onSession={noop} drafts={new Map()} onAnswer={async () => ({ queued: false })} onReport={noop} onSeen={noop} onStart={noop} onLeave={noop} onDismiss={noop} />);
  expect(says(html)).toEqual(["For you ", "1 stuck, 1 report", "Stuck", "Perf", "p3r4", "infra", "3 h", "It stopped and does not say what it waits for. ", "Look", "Leave it", "Reports", "Work a", "1 h", "What a changed. ", "Open"]);
  expect(says(renderToStaticMarkup(<ForYou list={forYouList([], null, [], "/home")} now={now} sessions={[]} marks={new Map()} onSession={noop} drafts={new Map()} onAnswer={async () => ({ queued: false })} onReport={noop} onSeen={noop} onStart={noop} onDismiss={noop} />))).toEqual(["For you ", "Nothing waits."]);
});
