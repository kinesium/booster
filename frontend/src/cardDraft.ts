import { isRaw, ownNotes } from "./cards";
import type { Card, CardEdit } from "./core";

export type FieldName = "title" | "text" | "goal" | "doneWhen";
export type CardWritten = Partial<Record<FieldName, string>>;

export interface CardDraft {
  readonly raw: boolean;
  readonly was: CardWritten;
  readonly typed: CardWritten;
}

export function draftOf(card: Card): CardDraft {
  const raw = isRaw(card);
  const title = card.title ?? "";
  const own = ownNotes(card);
  const was: CardWritten = !raw ? { title, goal: card.goal ?? "", doneWhen: card.doneWhen ?? "" } : own.length === 1 ? { title, text: own[0].text } : { title };
  return { raw, was, typed: was };
}

export const fieldNames = (draft: CardDraft) => Object.keys(draft.was) as FieldName[];

export const mayKeep = ({ typed }: CardDraft) => typed.text === undefined || typed.text.trim() !== "";

export function editOf(draft: CardDraft): CardEdit {
  const now = (name: FieldName) => (draft.typed[name] ?? "").trim();
  return Object.fromEntries(fieldNames(draft).filter((name) => now(name) !== draft.was[name]!.trim()).map((name) => [name, now(name)]));
}

export const isChanged = (draft: CardDraft) => Object.keys(editOf(draft)).length > 0;
