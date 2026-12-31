/** How the Operator arranges the Agents of the tree: their order, and those that stand at its foot. No DOM, no React. */

import type { AgentsTree } from "./core";
import { sessionsOf } from "./crew";
import { isOver, sessionState, strongest } from "./model";
import { isHeld, type TreeGroup } from "./tree";
import { heldOf } from "./waiting";

export interface Arranged {
  stand: TreeGroup[];
  foot: TreeGroup[];
}

/** An Agent on the screen stands in its place, also a hidden one. */
export const isAtFoot = ({ agent }: TreeGroup, onScreen: string | undefined): boolean => !!agent.hidden && agent.name !== onScreen;

export function arranged(groups: readonly TreeGroup[], onScreen: string | undefined): Arranged {
  return { stand: groups.filter((g) => !isAtFoot(g, onScreen)), foot: groups.filter((g) => isAtFoot(g, onScreen)) };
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

/** How many things of an Agent wait for the Operator: what its rows would say in amber. */
export function asksOf(g: TreeGroup): number {
  const asking = sessionsOf(g).filter((s) => !isOver(s) && (sessionState(s) === "waiting" || heldOf(s)?.yours));
  return asking.length + g.branches.filter((b) => b.thread && isHeld(b.thread)).length;
}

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

export function placeOfAgent(groups: readonly TreeGroup[], onScreen: string | undefined, name: string): AgentPlace | undefined {
  const { stand } = arranged(groups, onScreen);
  const group = groups.find((g) => g.agent.name === name);
  return group && { at: stand.indexOf(group), of: stand.length, hidden: !!group.agent.hidden };
}
