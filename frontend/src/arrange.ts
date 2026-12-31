/** How the Agents tree stands: which group is open, which are at its foot, and the Operator's order of the Agents. No DOM, no React. */

import type { AgentsTree, Session } from "./core";
import { sessionsOf } from "./crew";
import { isEnded } from "./ended";
import { isOver, sessionState, shownOf, strongest } from "./model";
import { isHeld, projectGroup, rowsOf, sessionsIn, type ProjectGroup, type TreeGroup, type TreeView } from "./tree";
import { heldOf } from "./waiting";

/** A group goes by its key: an Agent's name, or projectGroup of a Project that no Agent owns. */
export interface TreeLook {
  lastOnScreen?: string;
  turnedByHand: ReadonlySet<string>;
  agentOnScreen?: string;
  resting: ReadonlySet<string>;
  footOpen?: boolean;
}

export const isOpenIn = ({ lastOnScreen, turnedByHand }: TreeLook, group: string): boolean => (group === lastOnScreen) !== turnedByHand.has(group);

const rests = ({ lastOnScreen, resting }: TreeLook, group: string): boolean => resting.has(group) && group !== lastOnScreen;

export const isAtFoot = ({ agent }: TreeGroup, look: TreeLook): boolean => (agent.hidden ? agent.name !== look.agentOnScreen : rests(look, agent.name));

export const isProjectAtFoot = ({ project }: ProjectGroup, look: TreeLook): boolean => rests(look, projectGroup(project.name));

export interface Arranged {
  stand: TreeGroup[];
  foot: TreeGroup[];
}

export function arranged(groups: readonly TreeGroup[], look: TreeLook): Arranged {
  return { stand: groups.filter((g) => !isAtFoot(g, look)), foot: groups.filter((g) => isAtFoot(g, look)) };
}

const hour = 60 * 60_000;
const busyStates = ["starting", "working", "background"];
const isBusy = (s: Session): boolean => busyStates.includes(sessionState(s));

/** From when each group is at rest; one where something goes on is left out. With no Agents the tree is the list of the Projects, and none of them rests. */
export function restsFrom(tree: AgentsTree, { groups, projects, over }: TreeView, opening: ReadonlySet<string>): ReadonlyMap<string, number> {
  if (groups.length === 0) return new Map();
  const hourAfter = (times: (string | undefined)[]) => Math.max(0, ...times.flatMap((t) => (t ? [Date.parse(t) + hour] : [])));
  const timesOf = (s: Session) => [s.started, shownOf(s)?.since, s.over?.at];
  const timesOfOver = (isOfGroup: (s: Session) => boolean) => over.map((o) => o.session).filter(isOfGroup).flatMap(timesOf);
  const ofAgent = ({ agent: { name, activity }, threads }: TreeGroup) =>
    hourAfter([...sessionsIn(threads).flatMap(timesOf), ...timesOfOver((s) => s.kalfaAgent === name), ...activity.map((e) => e.at)]);
  const ofProject = (name: string) => hourAfter([...timesOfOver((s) => !s.kalfaAgent && s.project === name), ...tree.activity.filter((e) => e.project === name).map((e) => e.at)]);
  const quietAgents = groups.filter((g) => g.line.length + g.branches.length === 0 && !opening.has(g.agent.name) && !sessionsIn(g.threads).some((s) => wantsYou(s) || isBusy(s)));
  const quietProjects = projects.filter((p) => p.rows.length === 0).map((p) => p.project.name);
  return new Map([...quietAgents.map((g): [string, number] => [g.agent.name, ofAgent(g)]), ...quietProjects.map((name): [string, number] => [projectGroup(name), ofProject(name)])]);
}

/** What a group did leaves no trace once its last session is closed, and a new one has done nothing: seen has when this window last saw either. */
export function restsUnseen(rests: ReadonlyMap<string, number>, { groups, projects }: TreeView, seen: Map<string, number>, now: number): ReadonlyMap<string, number> {
  const isFirstLook = seen.size === 0;
  for (const key of [...groups.map((g) => g.agent.name), ...projects.map((p) => projectGroup(p.project.name))]) {
    if (!rests.has(key)) seen.set(key, now);
    else if (!seen.has(key)) seen.set(key, isFirstLook ? 0 : now);
  }
  return new Map([...rests].map(([key, at]) => [key, Math.max(at, seen.get(key)! + hour)]));
}

/** The Agent before which one stands after a step up or down among names, "" for the end; null where there is no step. */
export function beforeStep(names: readonly string[], name: string, step: -1 | 1): string | null {
  const at = names.indexOf(name);
  if (at < 0 || at + step < 0 || at + step >= names.length) return null;
  return step < 0 ? names[at - 1] : (names[at + 2] ?? "");
}

export function movedAgent(tree: AgentsTree, name: string, before: string): AgentsTree {
  const moved = tree.agents.find((a) => a.name === name);
  if (!moved || name === before) return tree;
  const rest = tree.agents.filter((a) => a !== moved);
  const at = rest.findIndex((a) => a.name === before);
  return { ...tree, agents: at < 0 ? [...rest, moved] : [...rest.slice(0, at), moved, ...rest.slice(at)] };
}

export function hiddenAgent(tree: AgentsTree, name: string, hidden: boolean): AgentsTree {
  return { ...tree, agents: tree.agents.map((a) => (a.name === name ? { ...a, hidden } : a)) };
}

export const holdsPrompt = (s: Session): boolean => !!heldOf(s)?.yours;

export const wantsYou = (s: Session): boolean => isEnded(s) || holdsPrompt(s) || sessionState(s) === "waiting";

export interface Counts {
  asks: number;
  works: number;
}

function countsOf(sessions: readonly Session[], heldThreads = 0): Counts {
  const asking = sessions.filter(wantsYou);
  return { asks: heldThreads + asking.length, works: sessions.filter((s) => !asking.includes(s) && isBusy(s)).length };
}

export function rowCounts({ threads, line, branches }: TreeGroup): Counts {
  const requests = branches.filter((b) => b.thread);
  const held = requests.filter((b) => isHeld(b.thread!));
  const inHeader = new Set(threads.map((r) => r.session.id));
  const onRequests = requests.flatMap((b) => (b.session && !isOver(b.session) && !inHeader.has(b.session.id) && !held.includes(b) ? [b.session] : []));
  return countsOf([...sessionsIn(line), ...onRequests, ...sessionsIn(branches.flatMap(rowsOf))], held.length);
}

export const projectCounts = ({ rows }: ProjectGroup): Counts => countsOf(sessionsIn(rows));

export const asksOf = (g: TreeGroup): number => sessionsIn(g.threads).filter(wantsYou).length + rowCounts(g).asks;

/** The strongest state among an Agent's sessions, for its mark at the foot; none where nothing runs. */
export function markState(g: TreeGroup): string | undefined {
  if (asksOf(g) > 0) return "waiting";
  const sessions = sessionsOf(g).filter((s) => !isOver(s));
  return sessions.length > 0 ? strongest(sessions) : undefined;
}

/** Where an Agent stands among those with a place, for its menu; at is -1 for one at the foot. */
export interface AgentPlace {
  at: number;
  of: number;
  hidden: boolean;
}

export function placeOfAgent(groups: readonly TreeGroup[], look: TreeLook, name: string): AgentPlace | undefined {
  const { stand } = arranged(groups, look);
  const group = groups.find((g) => g.agent.name === name);
  return group && { at: stand.indexOf(group), of: stand.length, hidden: !!group.agent.hidden };
}
