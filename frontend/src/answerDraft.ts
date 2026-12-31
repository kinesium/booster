/** What the Operator types under a question in For you. No DOM, no React. */

import type { Asked } from "./core";
import { rowsIn, type ForYouList, type Wait } from "./forYouList";

/** Words with the question that stood there at their first letter: they answer that one and no other. */
export interface AnswerDraft {
  asks: Asked;
  text: string;
  /** Whose question it is. */
  name: string;
}

/** By the key of the row. */
export type AnswerDrafts = Map<string, AnswerDraft>;

export function write(drafts: AnswerDrafts, row: Wait, text: string): void {
  if (text) drafts.set(row.key, { asks: drafts.get(row.key)?.asks ?? row.asks!, text, name: row.name });
  else drafts.delete(row.key);
}

export const isSame = (a: Asked, b: Asked): boolean => a.text === b.text && a.asked === b.asked;

/** The words whose question went away before they were sent. */
export function leftOver(drafts: AnswerDrafts, list: ForYouList): [string, AnswerDraft][] {
  const asked = new Set(rowsIn(list).filter((w) => w.asks).map((w) => w.key));
  return [...drafts].filter(([key]) => !asked.has(key));
}
