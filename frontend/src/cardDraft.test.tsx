import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { BoardSource } from "./board";
import { draftOf, editOf, fieldNames, isChanged, mayKeep, type CardDraft, type CardWritten } from "./cardDraft";
import { CardSheet } from "./CardSheet";
import type { Card } from "./core";
import { FieldKeys } from "./fieldKeys";
import { card } from "./fixtures";
import type { BoardWays } from "./useBoard";

const note = { text: "The bell rings twice", written: "2026-12-13T09:00:00Z" };
const raw = card("1@p", { notes: [note] });
const shaped = card("1@p", { notes: [note], title: "Bell", goal: "One ring", doneWhen: "It rings once" });
const type = (draft: CardDraft, typed: CardWritten): CardDraft => ({ ...draft, typed: { ...draft.typed, ...typed } });

const formOf = (of: Card, draft?: CardDraft) => {
  const board = { edits: new Map(draft && [[of.id, draft]]), sheet: { current: null }, fieldKeys: new FieldKeys() } as unknown as BoardWays;
  const source: BoardSource = { cards: [of], topics: [] } as unknown as BoardSource;
  return renderToStaticMarkup(<CardSheet card={of} board={board} mode="edit" source={source} cards={[of]} sessions={[]} home="" now={new Date()} beside={() => null} onNext={() => {}} />);
};

describe("what the Operator writes on a card", () => {
  test("a raw card has a title and the words, a shaped one what the agent wrote", () => {
    expect(fieldNames(draftOf(raw))).toEqual(["title", "text"]);
    expect(fieldNames(draftOf(shaped))).toEqual(["title", "goal", "doneWhen"]);
    expect(fieldNames(draftOf(card("1@p", { notes: [note, note] })))).toEqual(["title"]);
  });

  test("Save sends only what was typed, so what an agent wrote meanwhile stays", () => {
    expect(editOf(type(draftOf(raw), { text: "The bell rings twice at noon " }))).toEqual({ text: "The bell rings twice at noon" });
    expect(editOf(type(draftOf(raw), { title: "Mine" }))).toEqual({ title: "Mine" });
    expect(editOf(type(draftOf(shaped), { goal: "" }))).toEqual({ goal: "" });
  });

  test("a draft with nothing typed is no change", () => {
    expect(isChanged(draftOf(raw))).toBe(false);
    expect(isChanged(type(draftOf(raw), { title: " " }))).toBe(false);
    expect(isChanged(type(draftOf(raw), { title: "Mine" }))).toBe(true);
  });

  test("the words cannot become empty", () => {
    expect(mayKeep(type(draftOf(raw), { text: " " }))).toBe(false);
    expect(mayKeep(draftOf(shaped))).toBe(true);
  });

  test("the form of a card that was shaped meanwhile has the fields and the text of the draft", () => {
    const form = formOf(shaped, type(draftOf(raw), { text: "The bell rings at noon" }));
    expect(form).toContain("The bell rings at noon</textarea>");
    expect(form).toContain("Your words");
    expect(form).not.toContain("Done when");
    expect(formOf(shaped)).toContain("One ring</textarea>");
  });
});
