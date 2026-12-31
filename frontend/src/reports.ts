/** What came of the work that a session gave away, in words. No DOM, no React. */

import { startText } from "./cards";
import type { NextCard, Report, Session } from "./core";
import { isThreadOf } from "./desk";

/** "Evening reminder is done", as the name and what follows it. */
export function endWords(r: Pick<Report, "end">): string {
  switch (r.end) {
    case "done":
      return "is done";
    case "not-done":
      return "is not done";
    case "asks":
      return "asks back";
    default:
      return "ended";
  }
}

/** One line under the name in a list: what is there now, or why it is not done. */
export function reportLine(r: Report): string {
  if (r.end === "not-done") return `Not done${r.proof || r.says ? `: ${firstLine(r.proof || r.says!)}` : "."}`;
  return firstLine(r.says || r.proof || "") || `It ${endWords(r)}.`;
}

const firstLine = (text: string) => text.trim().split("\n", 1)[0];

export interface Fact {
  name: string;
  text: string;
}

/** What a report has under its first sentence. */
export function factsOf(r: Report): Fact[] {
  const proof = r.to ? "Answer" : r.end === "not-done" ? "Why" : "Proof";
  return [
    ...(r.proof ? [{ name: proof, text: r.proof }] : []),
    ...(r.notChecked ? [{ name: "Not checked", text: r.notChecked }] : []),
    ...(r.next && !r.nextCards?.length ? [{ name: "Next step", text: r.next }] : []),
  ];
}

export function nextText(c: NextCard, sessions: readonly Session[], now: Date): string {
  switch (c.state) {
    case "open":
      return "";
    case "ready":
      return startText(c, sessions, now) || "In Ready";
    case "begun":
      return "Started";
    default:
      return "Deleted";
  }
}

/** The session that did the work of a report, while it lives: it has no row, so the report is the way to it. */
export const workerOf = (r: Report, sessions: readonly Session[]): Session | undefined => sessions.find((s) => s.id === r.by);

/** The reports beside a session, the newest first: one of the Agent lies beside each of its threads. */
export const reportsOf = (all: readonly Report[], s: Session): Report[] => all.filter((r) => (r.ofAgent ? isThreadOf(s, r.agent) : r.session === s.id)).reverse();

/** The reports with those of an Agent at its thread that was on the screen last, where a click on one leads. */
export const atLastThread = (all: readonly Report[], last: Readonly<Record<string, string>>, sessions: readonly Session[]): Report[] =>
  all.map((r) => (r.ofAgent && sessions.some((s) => s.id === last[r.agent!]) ? { ...r, session: last[r.agent!] } : r));

/** Which report is open: the one that the Operator opened, or the newest while they chose none. */
export function openedIn(list: readonly Report[], chosen: string | null | undefined): string | undefined {
  if (chosen === null) return undefined;
  return (list.find((r) => r.id === chosen) ?? list[0])?.id;
}
