/** The tabs of the Desk and of an Agent: which sessions they are, in which order, and how one begins. No DOM, no React. */

import type { Session } from "./core";
import { isEnded } from "./ended";
import { sessionState } from "./model";
import { moveItem } from "./railOrder";
import type { TreeView } from "./tree";

const afterThePlaced = Number.MAX_SAFE_INTEGER;

export const inTabOrder = (sessions: readonly Session[]): Session[] => [...sessions].sort((a, b) => (a.tab ?? afterThePlaced) - (b.tab ?? afterThePlaced));

export const isThreadOf = (s: Session, agent: string | undefined): boolean => !!agent && s.kalfaAgent === agent && s.kalfaRole === "main";

export function deskTabs(sessions: readonly Session[], view: TreeView | null): Session[] {
  const loose = new Set(view?.loose.map((r) => r.session.id));
  return inTabOrder(sessions.filter((s) => (!s.project && !s.kalfaAgent) || loose.has(s.id)));
}

export function movedTab(tabs: readonly string[], id: string, to: number): string[] {
  return moveItem(tabs, tabs.indexOf(id), to);
}

export function arranged(sessions: readonly Session[], tabs: readonly string[]): Session[] {
  return sessions.map((s) => (tabs.includes(s.id) ? { ...s, tab: tabs.indexOf(s.id) + 1 } : s));
}

/** What the prompt bar does with the words that it sent. */
export type BarStep =
  /** They stay: the program has not taken them. */
  | "waits"
  /** The program took them: the bar goes into the terminal. */
  | "goes"
  /** The program asks something by itself, or ended: the terminal shows at once. */
  | "opens";

/** How long the screen of a program that starts stands still, with words on it, before it counts as a question, in ms. */
export const asksAfter = 700;

/** still is how long the program's screen has not changed; 0 while nothing stands on it. */
export function barStep(s: Session, still: number): BarStep {
  const state = sessionState(s);
  if (isEnded(s) || (state === "waiting" && s.first)) return "opens";
  if (!s.first) return "goes";
  return state === "starting" && still >= asksAfter ? "opens" : "waits";
}
