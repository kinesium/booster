/** The place Conversations: which sessions its list has, in which order, and what each line says. No DOM, no React. */

import type { Session } from "./core";
import { isEnded } from "./ended";
import { sessionState, shownOf } from "./model";
import { ageOf, type TreeView } from "./tree";
import { dayOf } from "./overview";

/** One line of the list. */
export interface Talk {
  session: Session;
  /** At its end: when it last moved, or what it wants of the Operator. */
  end: string;
  /** The end is a word for the Operator, in amber. */
  asks: boolean;
}

export interface TalkDay {
  title: "Today" | "Earlier";
  talks: Talk[];
}

/** The agents' sessions of no Project and no Agent, and those that no group of the tree holds, the last started first: a line stays in its place while its agent works. */
export function conversationsOf(sessions: readonly Session[], view: TreeView | null): Session[] {
  const loose = new Set(view?.loose.map((r) => r.session.id));
  return sessions.filter((s) => (!s.project && !s.kalfaAgent) || loose.has(s.id)).reverse();
}

const movedAt = (s: Session): string => shownOf(s)?.since || s.started;

const weekdays = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

/** How long ago in a word or two: "6 min" today, then "yesterday", "Friday", "21 Dec". */
export function sinceText(iso: string, now: Date): string {
  const t = new Date(iso);
  const day = dayOf(t, now);
  if (day === "today") return ageOf(iso, now);
  const days = (now.getTime() - t.getTime()) / 86_400_000;
  return day !== "yesterday" && days < 6 ? weekdays[t.getDay()] : day;
}

/** The list under its days; one with no line is left out. */
export function talksByDay(list: readonly Session[], now: Date): TalkDay[] {
  const today = (s: Session) => dayOf(new Date(movedAt(s)), now) === "today";
  const lineOf = (session: Session): Talk => {
    const word = isEnded(session) ? "ended" : sessionState(session) === "waiting" ? "asks" : "";
    return { session, end: word || sinceText(movedAt(session), now), asks: word !== "" };
  };
  const days: TalkDay[] = [
    { title: "Today", talks: list.filter(today).map(lineOf) },
    { title: "Earlier", talks: list.filter((s) => !today(s)).map(lineOf) },
  ];
  return days.filter((d) => d.talks.length > 0);
}

/** How many of them wait for the Operator. */
export const askingIn = (list: readonly Session[]): number => list.filter((s) => isEnded(s) || sessionState(s) === "waiting").length;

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
