import { expect, test } from "vitest";
import { isSame, leftOver, write, type AnswerDrafts } from "./answerDraft";
import type { Asked } from "./core";
import type { ForYouList, Wait } from "./forYouList";

const merge: Asked = { text: "Merge it?", asked: "2026-12-31T10:00:00Z" };
const remove: Asked = { text: "Delete the branch?", asked: "2026-12-31T10:05:00Z" };
const row = (asks?: Asked): Wait => ({ key: "session a", name: "Mail", says: asks?.text ?? "May it run this?", asks });
const listOf = (...questions: Wait[]): ForYouList => ({ questions, stuck: [], reports: [] });

test("words answer the question that stood there at their first letter", () => {
  const drafts: AnswerDrafts = new Map();
  write(drafts, row(merge), "y");
  write(drafts, row(remove), "yes");
  expect(drafts.get("session a")).toEqual({ asks: merge, text: "yes", name: "Mail" });
  write(drafts, row(remove), "");
  expect(drafts.size).toBe(0);
  write(drafts, row(remove), "no");
  expect(drafts.get("session a")!.asks).toEqual(remove);
});

test("the same words asked again are another question", () => {
  expect(isSame(merge, { ...merge })).toBe(true);
  expect(isSame(merge, { ...merge, asked: remove.asked })).toBe(false);
});

test("words whose question went away are not lost", () => {
  const drafts: AnswerDrafts = new Map();
  write(drafts, row(merge), "yes");
  expect(leftOver(drafts, listOf(row(remove)))).toEqual([]);
  expect(leftOver(drafts, listOf()).map(([key, d]) => [key, d.text])).toEqual([["session a", "yes"]]);
  expect(leftOver(drafts, listOf(row(undefined)))).toHaveLength(1);
});
