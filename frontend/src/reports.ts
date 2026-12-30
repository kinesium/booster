/** What came of the work that a session gave away, in words. No DOM, no React. */

import { startText } from "./cards";
import type { FinishedSession, NextCard, Report, Session } from "./core";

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

/** What became of a next card; "" for one that the Operator can start. */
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

/** The worker of a report that ended and still waits in the tree for the same look. */
export const workerOf = (r: Report, finished: readonly FinishedSession[]) => finished.find((f) => !!r.task && f.finished.task === r.task && (f.kalfaAgent ?? f.project) === r.agent);

/** The reports beside a session, the newest first. */
export const reportsOf = (all: readonly Report[], session: string): Report[] => all.filter((r) => r.session === session).reverse();

/** Which report is open: the one that the Operator opened, or the newest while they chose none. */
export function openedIn(list: readonly Report[], chosen: string | null | undefined): string | undefined {
  if (chosen === null) return undefined;
  return (list.find((r) => r.id === chosen) ?? list[0])?.id;
}
