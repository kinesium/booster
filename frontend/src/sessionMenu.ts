/** The menus of a session in the Agents tree, live or finished. No DOM, no React. */

import type { FinishedSession, Session } from "./core";
import { isEnded } from "./ended";
import { keyOf } from "./keys";
import { desk } from "./model";

export type SessionCommand = "bringBack" | "copyId" | "rename" | "moveLeft" | "moveRight" | "close" | "new" | "removeAgent";

export interface TabPlace {
  at: number;
  of: number;
}

export type AgentCommand = "open" | "removeAgent";

export type FinishedCommand = "open" | "copyId" | "takeAway";

export interface SessionMenuEntry<C extends string = SessionCommand> {
  command: C;
  label: string;
  keys?: string;
  ruleAbove?: boolean;
}

export function sessionMenu(session: Session, tab?: TabPlace): SessionMenuEntry[] {
  return [
    ...(isEnded(session) ? [{ command: "bringBack" as const, label: "Bring it back" }] : []),
    ...copyId(session),
    { command: "rename", label: "Rename", keys: keyOf("rename") },
    ...(tab && tab.at > 0 ? [{ command: "moveLeft" as const, label: "Move left" }] : []),
    ...(tab && tab.at < tab.of - 1 ? [{ command: "moveRight" as const, label: "Move right" }] : []),
    { command: "close", label: "Close", keys: keyOf("close"), ruleAbove: true },
    { command: "new", label: session.project ? "New session in this checkout" : "New session in this folder", ruleAbove: true },
    ...(session.kalfaAgent && session.kalfaRole === "main" ? [removal(session.kalfaAgent)] : []),
  ];
}

const copyId = ({ shortId }: Session) => (shortId ? [{ command: "copyId" as const, label: `Copy ${shortId}` }] : []);

const removal = (agent: string) => ({ command: "removeAgent" as const, label: `Remove the Agent ${agent}…`, ruleAbove: true });

export const agentMenu = (agent: string): SessionMenuEntry<AgentCommand>[] => [{ command: "open", label: "Start its main session" }, removal(agent)];

/** The menu of a finished session: there is no session to act on, only its result and its row. */
export function finishedMenu(f: FinishedSession): SessionMenuEntry<FinishedCommand>[] {
  const open = f.for ? "Open the session that got its result" : f.kalfaAgent ? `Start ${f.kalfaAgent}'s main session` : "";
  return [...(open ? [{ command: "open" as const, label: open }] : []), ...copyId(f), { command: "takeAway", label: "Take away", keys: "Delete", ruleAbove: open !== "" || !!f.shortId }];
}

/** Where a new session beside this one starts: its group, and its checkout, or in no Project its folder. */
export function beside(session: Session): { group: string; dir?: string } {
  return session.project ? { group: session.project, dir: session.worktree } : { group: desk, dir: session.dir };
}
