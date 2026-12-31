/** What the window shows, worked out from the feed. No DOM, no React. */

import type { AgentKind, AgentShown, AgentStatus, Feed, Kind, Project, Session } from "./core";
import { matchItems, type Matched } from "./match";

/** The key of the Desk: the group of the sessions in no Project. */
export const desk = "";

/** A Project, or the Desk, with its sessions. */
export interface Group {
  key: string;
  name: string;
  project: Project | null;
  sessions: Session[];
  state: GroupState;
}

/** The strongest state of a group's agents, or that it has none. */
export type GroupState = "waiting" | "working" | "background" | "idle" | "none";

export const kindNames: Record<Kind, string> = { claude: "Claude Code", pi: "pi", castro: "castro", shell: "shell" };

/** What the Operator can start, in the order of their digits. */
export const agentKinds: readonly AgentKind[] = ["claude", "pi", "castro"];

/** The Projects in the Operator's order, then the Desk. */
export function groupsOf(feed: Feed): Group[] {
  const groups = feed.projects.map((p) => group(p.name, p.name, p, feed.sessions));
  return [...groups, group(desk, "Desk", null, feed.sessions)];
}

function group(key: string, name: string, project: Project | null, all: Session[]): Group {
  const sessions = all.filter((s) => (s.project ?? desk) === key);
  return { key, name, project, sessions, state: strongest(sessions) };
}

/** What the Operator is shown of a session's agent; a core from before it sends only the status. */
export const shownOf = (s: Session): AgentShown | undefined => s.shown ?? s.status;

/** What the agent's last text asks; none where its program asks something itself. */
export const questionIn = (s: Session): string | undefined => (s.status?.state === "waiting" ? undefined : s.shown?.question);

/** The strongest state of the sessions' agents: waiting, then working, then background tasks alone, then idle. */
export function strongest(sessions: Session[]): GroupState {
  const states = sessions.map(sessionState);
  for (const state of ["waiting", "working", "background"] as const) if (states.includes(state)) return state;
  return sessions.some(shownOf) ? "idle" : "none";
}

/**
 * A session's name: the Operator's, else that of its work, else the first
 * words of a conversation that its agent has not taken yet, else what the
 * program calls itself. Of the title that a shell's prompt sets
 * ("user@host: folder") the folder's name counts.
 */
export function tabTitle(s: Session): string {
  const prompt = s.kind === "shell" ? /^[^\s@]+@[^\s:]+: ?(\S.*)$/.exec(s.title) : null;
  return s.name || s.workName || s.first || (prompt ? baseName(prompt[1]) : s.title) || kindNames[s.kind];
}

export function statusText(s: Session): string {
  const shown = shownOf(s);
  if (!shown) return "";
  const asks = questionIn(s);
  if (asks) return `${shown.state}, it asks: ${asks}`;
  if (shown.detail) return `${shown.state}: ${shown.detail}`;
  if (shown.background) return `${shown.state}, ${shown.background} in the background`;
  return shown.state;
}

/**
 * The mark of a session: its agent's state, "background" where only background
 * tasks work, a ring for a shell, none for an agent that has not reported yet.
 * One that sleeps says so, but for a question that it left open, and so does one
 * whose program ended after its work.
 */
export function sessionState(s: Session): AgentStatus["state"] | "background" | "shell" | "asleep" | "none" {
  const shown = shownOf(s);
  if (s.stopped && (s.stopped.asleep ? shown?.state !== "waiting" : s.over)) return "asleep";
  if (!shown) return s.kind === "shell" ? "shell" : "none";
  return shown.state === "working" && shown.background ? "background" : shown.state;
}

/** The work of the session is over, and nothing goes on in it or waits there: it has no row in the Agents tree and no box on the map. */
export function isOver(s: Session): boolean {
  return !!s.over && !s.over.holds && !s.waiting && !["working", "background", "waiting"].includes(sessionState(s));
}

/** How many agents work, how many of those only in the background, and how many wait. */
export function stateCounts(sessions: Session[]): { working: number; background: number; waiting: number } {
  const count = (state: string) => sessions.filter((s) => sessionState(s) === state).length;
  const background = count("background");
  return { working: count("working") + background, background, waiting: count("waiting") };
}

/** "3 working", with how many of them only in the background. */
export function workingText({ working, background }: { working: number; background: number }): string {
  if (background === 0) return `${working} working`;
  return background === working ? `${working} working in the background` : `${working} working, ${background} in the background`;
}

/**
 * The branch and folder that the window names for a group: those of the
 * session on the screen, else of the Project's main checkout. The Desk has
 * no branch, and no folder of its own.
 */
export function placeOf(group: Group, shown: Session | null): { branch: string; dir: string } {
  if (!group.project) return { branch: "", dir: shown?.dir ?? "" };
  if (shown?.worktree) return { branch: shown.branch ?? "", dir: shown.worktree };
  return placeAt(group.project, group.project.dir);
}

/**
 * The next session that waits for the Operator, in the order of the groups
 * and from the current one on; null when no other one waits.
 */
export function nextWaiting(groups: Group[], current: string | null): string | null {
  const all = groups.flatMap((g) => g.sessions);
  const from = all.findIndex((s) => s.id === current);
  const after = [...all.slice(from + 1), ...all.slice(0, Math.max(from, 0))];
  return after.find((s) => sessionState(s) === "waiting")?.id ?? null;
}

/** The one that is step places after the current one, around the end; by their ids. */
export function neighbor(ids: string[], current: string | null, step: number): string | null {
  if (ids.length === 0) return null;
  const i = ids.indexOf(current ?? "");
  if (i < 0) return ids[0];
  return ids[(i + step + ids.length) % ids.length];
}

/**
 * What to show once the chosen session is gone: the one that took its place in
 * the list, or the one before it at the end.
 */
export function afterClose(before: string[], now: string[], chosen: string | undefined): string | undefined {
  if (chosen !== undefined && now.includes(chosen)) return chosen;
  const i = before.indexOf(chosen ?? "");
  return now[Math.min(Math.max(i, 0), now.length - 1)];
}

/** The groups whose name matches a query, the best first; the Desk stays last. */
export function matchGroups(groups: Group[], query: string): Matched<Group>[] {
  const found = matchItems(groups, query, (g) => ({ label: g.name }));
  return [...found.filter((m) => m.item.project), ...found.filter((m) => !m.item.project)];
}

/** A checkout of a Project by its name: "booster" for the main one, "booster · feat/shells" for another. */
export function checkoutName(project: Project, dir: string, branch: string | undefined): string {
  return dir === project.dir ? project.name : `${project.name} · ${branch || baseName(dir)}`;
}

/** The branch and folder of one checkout of a Project. */
export function placeAt(project: Project, dir: string): { branch: string; dir: string } {
  return { branch: project.worktrees?.find((w) => w.dir === dir)?.branch ?? "", dir };
}

/** The checkout is there: it is the main one, or git lists it with its folder. A list that git did not give says nothing. */
export function hasCheckout(project: Project, dir: string): boolean {
  return dir === project.dir || !project.worktrees || project.worktrees.some((w) => w.dir === dir && !w.bare && !w.prunable);
}

/** The checkout that a folder is in, the innermost one, or the folder itself in no Project. */
export function checkoutAround(dir: string, projects: readonly Project[]): string {
  const around = projects.flatMap((p) => (p.worktrees ?? []).filter((w) => !w.bare).map((w) => w.dir)).filter((root) => dir === root || dir.startsWith(`${root}/`));
  return around.reduce((inner, root) => (root.length > inner.length ? root : inner), "") || dir;
}

/** A place where a new session may start. */
export interface Place {
  dir: string;
  label: string;
  /** Its Project, where the places are of several and it is not the Agent's own. */
  repository?: string;
}

/** A Project's checkouts, the preferred folder's one first. */
export function placesOf(project: Project, preferred: string | undefined): Place[] {
  const places = (project.worktrees ?? [])
    .filter((w) => !w.bare && !w.prunable)
    .map((w) => ({ dir: w.dir, label: w.branch || baseName(w.dir) }));
  if (places.length === 0) return [{ dir: project.dir, label: baseName(project.dir) }];
  return [...places.filter((p) => p.dir === preferred), ...places.filter((p) => p.dir !== preferred)];
}

export function baseName(dir: string): string {
  return dir.split("/").filter(Boolean).pop() ?? dir;
}

/** A folder with the home folder as "~". */
export function shortDir(dir: string, home: string): string {
  if (!home || home === "/") return dir;
  if (dir === home) return "~";
  return dir.startsWith(home + "/") ? "~" + dir.slice(home.length) : dir;
}

/** An absolute folder from what the Operator typed; "~" is the home folder. */
export function fullDir(text: string, home: string): string {
  const dir = text.trim();
  if (dir === "~") return home;
  return dir.startsWith("~/") ? home + dir.slice(1) : dir;
}

/**
 * How the code room reaches a checkout of a group: as it is ({}), through a
 * session in that checkout, which the agents' room then shows, as a checkout
 * with none, or not at all (null) for one that is gone. now is the folder of
 * the checkout it shows.
 */
export function reachOf(group: Group, now: string, dir: string): { session?: string; dir?: string } | null {
  if (!group.project) return null;
  if (now === dir) return {};
  const there = group.sessions.find((s) => s.worktree === dir);
  if (there) return { session: there.id };
  return hasCheckout(group.project, dir) ? { dir } : null;
}

const countIn = ({ project, sessions: { length: n } }: Group): string => `${n} ${project ? (n === 1 ? "session" : "sessions") : n === 1 ? "tab" : "tabs"}`;

/** The whole of what a group holds, as "10 sessions: 3 wait for you, 5 work". */
export function groupSays(g: Group): string {
  const { waiting, working } = stateCounts(g.sessions);
  const what = [waiting && `${waiting} ${waiting === 1 ? "waits" : "wait"} for you`, working && `${working} ${working === 1 ? "works" : "work"}`].filter(Boolean).join(", ");
  const n = g.sessions.length;
  if (n === 0) return g.project ? "No session runs in it." : "Talks of no Project. None is open.";
  return `${countIn(g)}${what && `: ${what}`}`;
}

/** What a group holds, as "3 sessions, 1 waits". */
export function groupSummary(g: Group): string {
  if (g.sessions.length === 0) return g.project ? "no sessions" : "none is open";
  const waiting = stateCounts(g.sessions).waiting;
  return [countIn(g), waiting ? `${waiting} ${waiting === 1 ? "waits" : "wait"}` : ""].filter(Boolean).join(", ");
}
