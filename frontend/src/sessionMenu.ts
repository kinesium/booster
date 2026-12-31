/** The menus of a session in the Agents tree. No DOM, no React. */

import type { Session } from "./core";
import { isEnded } from "./ended";
import { keyOf } from "./keys";

export type SessionCommand = "bringBack" | "copyId" | "rename" | "moveLeft" | "moveRight" | "close" | "new" | "icon" | "removeAgent";

export interface TabPlace {
  at: number;
  of: number;
}

export type AgentCommand = "open" | "icon" | "removeAgent";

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
    ...(session.kalfaRole === "conversation" ? [] : [{ command: "new" as const, label: session.project ? "New session in this checkout" : "New tab in this folder", ruleAbove: true }]),
    ...(session.kalfaAgent && session.kalfaRole === "main" ? [...icon(session.project, true), removal(session.kalfaAgent)] : []),
  ];
}

const copyId = ({ shortId }: Session) => (shortId ? [{ command: "copyId" as const, label: `Copy ${shortId}` }] : []);

const icon = (project: string | undefined, ruleAbove: boolean) => (project ? [{ command: "icon" as const, label: "Icon…", ruleAbove }] : []);

const removal = (agent: string) => ({ command: "removeAgent" as const, label: `Remove the Agent ${agent}…`, ruleAbove: true });

export const agentMenu = (agent: string, project?: string): SessionMenuEntry<AgentCommand>[] => [{ command: "open", label: "Start its main session" }, ...icon(project, false), removal(agent)];
