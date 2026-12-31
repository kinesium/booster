/** The Agents tree, worked out from the core's answer and the feed: what each group, row and card says. No DOM, no React. */

import { inTabOrder, isThreadOf } from "./desk";
import type { AgentsTree, PastSession, Project, Session, ToolNow, TreeAgent, TreeNode, TreeRepository, TreeTask, TreeThread } from "./core";
import { baseName, isOver, questionIn, sessionState, shortDir, shownOf } from "./model";

/** The type of the session in a row; yours is one that the Operator opened. */
export type RowKind = "worker" | "orchestrator" | "request" | "yours";

/** For whom a row's work is. */
export interface WorkFor {
  /** The Project whose colour stands for the Agent; none where booster does not have it. */
  project?: string;
  /** The Agent that asked for the work, when it is another one. */
  asker?: string;
}

/** One session, as a station on its Agent's line. */
export interface TreeRow {
  session: Session;
  node: TreeNode;
  kind: RowKind;
  for: WorkFor;
  /** Its one word at the end: the repository, when it is not the Agent's store. */
  end: string;
  /** Another machine has its work now. */
  moved?: TreeTask["moved"];
}

/** A request thread, under the Agent that received it. */
export interface ThreadLine {
  key: string;
  thread: TreeThread;
  /** The live session on the thread. */
  session?: Session;
  /** Where a click goes: that session, else the main one of the Agent that received the thread. */
  target?: Session;
}

/** An orchestrator or a request with the sessions that it started, or, with neither, the Operator's own sessions. */
export interface TreeBranch extends Partial<ThreadLine> {
  key: string;
  /** Whom the thread is for. */
  for?: WorkFor;
  /** The orchestrator, or the request session on the thread. */
  lead?: TreeRow;
  rows: TreeRow[];
  /** The past sessions that one of its sessions started, or that worked on its thread. */
  past: PastSession[];
  /** The ids of the live threads that the orchestrator sent. */
  sent: string[];
}

/** The sessions of a branch that have a row, the one at its head first. */
export const rowsOf = (b: TreeBranch): TreeRow[] => (b.lead ? [b.lead, ...b.rows] : b.rows);

/** The branch has a row at its head. A request has one while a session works on it, and while it waits for the Operator's release. */
export const hasHead = (b: TreeBranch): boolean => !!b.lead || isHeldIn(b);

export const isHeldIn = (b: TreeBranch): boolean => !!b.thread && isHeld(b.thread);

/** What hangs from the line of an Agent, in its order: the rows of a branch with no head stand on the line themselves. */
export const hangsFrom = (g: TreeGroup): (TreeRow | TreeBranch)[] => [...g.line, ...g.branches.flatMap((b): (TreeRow | TreeBranch)[] => (hasHead(b) ? [b] : b.rows))];

/** The one at the head gave work away that still goes on, so at rest it waits for that. */
export const gaveWork = (b: TreeBranch): boolean => b.rows.length + b.sent.length > 0;

/** The state of a session as its mark shows it. */
export type StateOf = (s: Session) => string;

/** The state in the mark of a row; heads is the branch that the row is the head of. */
export function rowState(r: TreeRow, heads: TreeBranch | undefined, stateOf: StateOf): string {
  if (heads && isHeldIn(heads)) return "waiting";
  const state = stateOf(r.session);
  return state === "idle" && !r.moved && heads && gaveWork(heads) ? "waits" : state;
}

/** The state in the mark of a request; "none" while no session works on it. */
export function requestState(b: TreeBranch, stateOf: StateOf): string {
  if (isHeldIn(b)) return "waiting";
  if (b.lead) return rowState(b.lead, b, stateOf);
  return b.session ? stateOf(b.session) : "none";
}

export const sessionsIn = (rows: readonly TreeRow[]): Session[] => rows.map((r) => r.session);

export interface TreeGroup {
  agent: TreeAgent;
  /** The thread that the header names and opens: the last one on the screen, else the first one. */
  main?: TreeRow;
  /** Every thread, in the order of their tabs: the header stands for all of them. */
  threads: TreeRow[];
  /** The sessions that a thread started, each with those that it started after it. */
  line: TreeRow[];
  branches: TreeBranch[];
  /** The past sessions that stand under nothing that is still there, and how many the Agent has in all; none while the tree does not show them. */
  past: { rows: PastSession[]; all: number } | null;
}

/** A Project that no Agent owns, with its sessions. */
export interface ProjectGroup {
  project: Project;
  rows: TreeRow[];
}

/** A session whose work is over: it lives, and has no row. */
export interface Rowless extends Pick<TreeRow, "session" | "kind" | "for"> {
  /** The session with a row that its end is told to: the one that started it, else the one in the header of its Agent. */
  to?: string;
}

export interface TreeView {
  groups: TreeGroup[];
  over: Rowless[];
  projects: ProjectGroup[];
  /** The sessions that no group has: those of no Project and no Agent, or of an Agent that is not in the registry. They stand on the Desk. */
  loose: TreeRow[];
  /** Reads of kalfa that failed, and the registry and thread files it left out. */
  faults: string[];
}

/** The key of a Project's group; an Agent's is its name, which has no space. */
export const projectGroup = (project: string): string => `project ${project}`;

/** What the agents have done, as their programs' states with their starts: it stays the same while all rest. A background task writes nothing of kalfa's. */
export function agentMoves(live: readonly Session[]): string {
  return live.map((s) => `${s.id} ${s.status?.state} ${s.status?.since}`).join("\n");
}

/** How long a tree of agents at rest is good, in ms: the Operator can still change kalfa's records by hand. */
const restingFor = 10 * 60_000;

/** What a read may take, in ms: a move in that time may have come too late for it. */
const readTakes = 10_000;

/** kalfa may say something new since it was read: an agent works, or changed its state since, or the read is old. */
export function readDue(live: readonly Session[], { readAt, movedAt }: { readAt: number; movedAt: number }, now: number): boolean {
  return live.some((s) => s.status?.state === "working") || movedAt > readAt - readTakes || now - readAt >= restingFor;
}

/**
 * The tree with what the feed says of each session. A session that ended since
 * the core's answer is left out, and so is one whose work is over; what they
 * started stays. lastShown has the thread of each Agent that was on the screen last.
 */
export function treeView(tree: AgentsTree, live: readonly Session[], projects: readonly Project[] = [], lastShown: Readonly<Record<string, string>> = {}): TreeView {
  const byId = new Map(live.map((s) => [s.id, s]));
  const hasRow = (id: string | undefined): id is string => !!id && byId.has(id) && !isOver(byId.get(id)!);
  // One that just began is in the feed before the core's answer has it.
  const threadsOf = (a: TreeAgent) => [...new Set([...(a.mains ?? [a.main]), ...live.filter((s) => isThreadOf(s, a.name)).map((s) => s.id)])].filter(hasRow);
  const headerOf = (a: TreeAgent) => threadsOf(a).find((id) => id === lastShown[a.name]) ?? threadsOf(a)[0];
  const headers = new Map(tree.agents.flatMap((a) => threadsOf(a).map((id): [string, string] => [id, headerOf(a)])));
  const over: Rowless[] = [];
  const rowOf = (node: TreeNode, { store, main, ...own }: RowPlace): TreeRow[] => {
    const session = byId.get(node.id);
    const kind = kindOf(node) ?? own.kind;
    const row: TreeRow[] = session && hasRow(node.id) ? [{ session, node, kind, for: own.for, ...endOf(session, node, store) }] : [];
    if (session && row.length === 0) over.push({ session, kind, for: own.for, to: [headers.get(session.startedBy ?? "") ?? session.startedBy, main].find(hasRow) });
    return [...row, ...node.started.flatMap((n) => rowOf(n, { store, main, for: own.for, kind: "worker" }))];
  };
  const groups = tree.agents.map((agent): TreeGroup => {
    const store = projectOfAgent(agent);
    const header = headerOf(agent);
    const place: RowPlace = { store, main: header, for: { project: store }, kind: "worker" };
    const askedBy = ({ from }: TreeThread): WorkFor => {
      const asker = tree.agents.find((a) => a.name === from.agent);
      return { project: asker && projectOfAgent(asker), ...(from.agent !== agent.name && { asker: from.agent }) };
    };
    const forOf = (id: string): WorkFor => {
      const thread = agent.threads.find((t) => t.session === id);
      return thread ? askedBy(thread) : place.for;
    };
    const rows = (nodes: TreeNode[], more: Partial<RowPlace> = {}) => nodes.flatMap((n) => rowOf(n, { ...place, for: forOf(n.id), ...more }));
    const threadRows = inTabOrder(threadsOf(agent).map((id) => byId.get(id)!)).flatMap((s) => rowOf({ id: s.id, role: "main", started: [] }, { ...place, main: undefined }));
    const main = threadRows.find((r) => r.session.id === header);
    const orchestrators = agent.orchestrators ?? [];
    // With its orchestrator gone a worker is one like the others.
    const line = rows([...agent.workers, ...orchestrators.filter((o) => !hasRow(o.id))]);
    const led = orchestrators
      .filter((o) => hasRow(o.id))
      .map((o): TreeBranch => {
        const [lead, ...own] = rows([o]);
        return { key: o.id, lead: { ...lead, kind: "orchestrator" }, rows: own, past: [], sent: o.sent };
      });
    const placed = new Set([...threadsOf(agent), ...idsIn([...agent.workers, ...orchestrators, ...agent.threads.flatMap((t) => t.workers), ...agent.yours])]);
    const threads = agent.threads.map((thread): TreeBranch => {
      const session = byId.get(thread.session ?? "");
      const work = askedBy(thread);
      const [lead] = session && !placed.has(session.id) ? rowOf({ id: session.id, role: "request", started: [] }, { ...place, for: work }) : [];
      return { key: thread.id, thread, session, target: session ?? byId.get(header ?? ""), for: work, lead, rows: rows(thread.workers, { for: work }), past: [], sent: [] };
    });
    const yours = rows(agent.yours, { kind: "yours" });
    const branches = [...led, ...threads, ...(yours.length > 0 ? [{ key: "yours", rows: yours, past: [], sent: [] }] : [])];
    // One that runs again is not past here.
    const past = (agent.past?.sessions ?? []).filter((s) => !byId.has(s.id));
    const under = (b: TreeBranch) => past.filter((s) => s.under && (s.under === b.thread?.id || rowsOf(b).some((r) => r.session.id === s.under)));
    for (const b of branches.filter(hasHead)) b.past = under(b);
    const alone = past.filter((s) => !branches.some((b) => b.past.includes(s)));
    return { agent, main, threads: threadRows, line, branches, past: agent.past ? { rows: alone, all: agent.past.all } : null };
  });
  const unowned = tree.folders.flatMap((n) => rowOf(n, { for: { project: byId.get(n.id)?.project }, kind: "yours" }));
  const lone = projects.filter((p) => !isOwned(tree, p));
  const ofProjects = lone.map((project): ProjectGroup => ({ project, rows: unowned.filter((r) => r.session.project === project.name).map((r) => (r.moved ? r : { ...r, end: "" })) }));
  const loose = unowned.filter((r) => !lone.some((p) => p.name === r.session.project));
  return { groups, over, projects: ofProjects, loose, faults: [...tree.errors, ...tree.problems] };
}

/** Where a row stands, and what it is unless its role says more. */
interface RowPlace {
  store?: string;
  /** The session in the header of its Agent. */
  main?: string;
  for: WorkFor;
  kind: RowKind;
}

function kindOf({ role }: TreeNode): RowKind | undefined {
  return role === "worker" || role === "orchestrator" || role === "request" ? role : undefined;
}

const idsIn = (nodes: readonly TreeNode[]): string[] => nodes.flatMap((n) => [n.id, ...idsIn(n.started)]);

const isOwned = (tree: AgentsTree, project: Project): boolean => ownerOf(tree, project) !== undefined;

export function ownerOf(tree: AgentsTree, project: Project): TreeAgent | undefined {
  const key = project.worktrees?.[0]?.key;
  return tree.agents.find((a) => a.repositories.some((r) => r.project === project.name || (key !== undefined && r.key === key)));
}

/** The Project of an Agent: its store, when booster has it. */
export const projectOfAgent = (agent: TreeAgent): string | undefined => agent.repositories.find((r) => r.key === agent.store)?.project;

/** The Project of a session outside the Agent's store, or its folder's name in no Project. */
function placeName(s: Session, store: string | undefined): string {
  if (s.project) return s.project === store ? "" : s.project;
  return baseName(s.dir);
}

/** Where its work went says more than where the session is. */
function endOf(s: Session, node: TreeNode, store: string | undefined): Pick<TreeRow, "end" | "moved"> {
  const moved = movedOf(s, node.task);
  return moved ? { end: `on ${moved.to}`, moved } : { end: placeName(s, store) };
}

/** Where the work of a session went; undefined for one that has its work still, or had none. */
export function movedOf(session: Pick<Session, "id">, task: TreeTask | undefined): TreeTask["moved"] {
  return task?.moved?.session.id === session.id ? task.moved : undefined;
}

/** The row of a session, wherever it stands in the tree. */
export function rowOfSession(view: TreeView | null, id: string): TreeRow | undefined {
  const rows = view ? [...view.groups.flatMap((g) => [...g.threads, ...g.line, ...g.branches.flatMap(rowsOf)]), ...view.projects.flatMap((g) => g.rows), ...view.loose] : [];
  return rows.find((r) => r.session.id === id);
}

/** The branch that a session is the head of. */
export const branchLedBy = (view: TreeView | null, id: string): TreeBranch | undefined => view?.groups.flatMap((g) => g.branches).find((b) => b.lead?.session.id === id);

/** The state of an Agent's header: one thread that asks comes before one that works, and both before the thread that it names. */
export function headerState({ main, threads }: TreeGroup, stateOf: StateOf = sessionState): string | undefined {
  const states: string[] = threads.map((r) => sessionState(r.session));
  return ["waiting", "working"].find((s) => states.includes(s)) ?? (main && stateOf(main.session));
}

/** What the mark of a session shows. A main session has no sign of its own, but the mark of its Agent. */
export type MarkOfSession = { state: string } & ({ kind: RowKind; for: WorkFor } | { kind: "main"; agent: string; project?: string });

/** The key of a request among the marks; that of a session is its id. */
export const requestMark = (id: string): string => `request ${id}`;

/** The marks of the sessions and the requests that the tree knows: every place that shows one takes its mark from here. */
export function marksOfSessions(view: TreeView | null, stateOf: StateOf): ReadonlyMap<string, MarkOfSession> {
  const marks = new Map<string, MarkOfSession>();
  if (!view) return marks;
  const { groups, over, projects, loose } = view;
  const add = (r: TreeRow, heads?: TreeBranch) => marks.set(r.session.id, { kind: r.kind, for: r.for, state: rowState(r, heads, stateOf) });
  for (const { session, kind, for: work } of over) marks.set(session.id, { kind, for: work, state: stateOf(session) });
  for (const r of [...projects.flatMap((g) => g.rows), ...loose]) add(r);
  for (const { agent, threads, line, branches } of groups) {
    line.forEach((r) => add(r));
    for (const b of branches) {
      if (b.lead) add(b.lead, b);
      if (b.thread) marks.set(requestMark(b.thread.id), { kind: "request", for: b.for!, state: requestState(b, stateOf) });
      b.rows.forEach((r) => add(r));
    }
    for (const { session } of threads) marks.set(session.id, { kind: "main", agent: agent.name, project: projectOfAgent(agent), state: stateOf(session) });
  }
  return marks;
}

/** What an Agent says in the place of the main session that it has not. */
export interface NoMain {
  /** In full, as the header with sessions under it and the card say it. */
  says: string;
  /** At the end of a header that is one line; "" where nothing is out of the ordinary. */
  word: string;
  /** What a click on the header does about it. */
  click?: string;
}

/** offered: its repository is not on this machine; starts: the session is on its way. */
export function noMain(agent: TreeAgent, { offered, starts }: { offered: boolean; starts: boolean }): NoMain {
  if (!agent.store) return { says: "no store, so no main session", word: "no store" };
  if (offered) return { says: "its repository is not here", word: "clone or add", click: "a click clones or adds it" };
  if (starts) return { says: "its main session starts", word: "starts" };
  return { says: "no main session runs", word: "", click: "a click starts one" };
}

/** The thread waits for the Operator's release. */
export const isHeld = (t: TreeThread) => t.waits === "operator";

/** What a session does now: words, then what they are about, as code or as text, and since when. */
export interface Now {
  words: string;
  code?: string;
  text?: string;
  /** "3 min", once it is a minute. */
  age: string;
}

export function nowOf(s: Session, home: string, now: Date): Now {
  const status = shownOf(s);
  if (!status) return { words: "nothing reported yet", age: "" };
  const age = (since: string) => {
    const text = ageOf(since, now);
    return text === "now" ? "" : text;
  };
  const tool = s.tool && toolText(s.tool, s.worktree ?? s.dir, home);
  const asks = questionIn(s);
  if (asks) return { words: "asks:", text: asks, age: age(status.since) };
  if (status.background) return { words: `works, ${status.background} in background`, age: age(status.since) };
  switch (status.state) {
    case "waiting":
      // The tool it asks about is the one that the question names.
      if (tool && status.detail === s.tool!.name) return { ...tool, words: `waits for you: ${tool.words}`, age: age(status.since) };
      return { words: status.detail ? `waits for you: ${status.detail}` : "waits for you", age: age(status.since) };
    case "working":
      return tool ? { ...tool, age: age(s.tool!.since) } : { words: "works", age: age(status.since) };
    case "starting":
      return { words: "starts", age: age(status.since) };
    case "idle":
      return { words: "idle", age: age(status.since) };
  }
}

/** A tool with what it works on: a file as its path in the checkout, a command as it is, a question as text. */
export function toolText(t: ToolNow, dir: string, home: string): { words: string; code?: string; text?: string } {
  const mcp = /^mcp__(.+?)__(.+)$/.exec(t.name);
  if (mcp) return { words: mcp[1], code: mcp[2] };
  if (t.name === "AskUserQuestion") return { words: "a question", text: t.detail };
  if (!t.detail) return { words: t.name };
  if (t.name === "Agent") return { words: "a subagent", text: t.detail };
  if (t.name === "Bash") return { words: t.name, code: t.detail };
  return { words: t.name, code: t.detail.startsWith(`${dir}/`) ? t.detail.slice(dir.length + 1) : shortDir(t.detail, home) };
}

/** What happened last on a thread and whose move it is, or that it waits for the Operator's release. */
export function threadText(t: TreeThread, now: Date): string {
  if (isHeld(t)) return ["waits for your release", t.release].filter(Boolean).join(": ");
  const mover = t.status === "question" || t.status === "answered" ? t.from.agent : t.to;
  const age = ageOf(t.last.at, now);
  return `${lastMove(t)}${age && age !== "now" ? ` ${age} ago` : ""}; ${mover}'s move`;
}

const moves: Record<string, string> = {
  request: "asked",
  take: "took it",
  ask: "asked back",
  reply: "replied",
  note: "wrote a note",
  answer: "answered",
  release: "released it",
};

/** What happened last on a thread, in words: "infra took it", "you released it". */
export function lastMove(t: Pick<TreeThread, "last">): string {
  const who = t.last.by === "operator" ? "you" : t.last.by;
  return `${who} ${moves[t.last.verb] ?? t.last.verb}`;
}

/** How long ago a time was, short: "now" under a minute, then "6 min", "2 h", "3 d". */
export function ageOf(iso: string, now = new Date()): string {
  const s = Math.max(0, Math.round((now.getTime() - Date.parse(iso)) / 1000));
  if (Number.isNaN(s)) return "";
  if (s < 60) return "now";
  if (s < 3600) return `${Math.floor(s / 60)} min`;
  if (s < 86400) return `${Math.floor(s / 3600)} h`;
  return `${Math.floor(s / 86400)} d`;
}

/** The same in a sentence: "just now", "6 min ago"; "" for no time. */
export function ago(iso: string, now: Date): string {
  const age = ageOf(iso, now);
  return age === "now" ? "just now" : age && `${age} ago`;
}

/** A repository's name: its Project in booster, else the last part of its key. */
export function repositoryName(r: TreeRepository): string {
  return r.project ?? r.key.slice(r.key.lastIndexOf("/") + 1);
}

/** The repository of an Agent that has one only: its place is in the header, and a group with more ends with a line of them. */
export const onlyRepository = (agent: TreeAgent): TreeRepository | undefined => (agent.repositories.length === 1 ? agent.repositories[0] : undefined);

/** How many repositories a group names before it counts the rest. */
const repositoriesShown = 3;

/** The repositories that a group's foot names, and how many it leaves to a click: never only one. */
export function footOf(list: readonly TreeRepository[], all: boolean): { named: readonly TreeRepository[]; more: number } {
  const fits = all || list.length <= repositoriesShown + 1;
  return { named: fits ? list : list.slice(0, repositoriesShown), more: fits ? 0 : list.length - repositoriesShown };
}
