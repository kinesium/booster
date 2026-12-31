import { describe, expect, test } from "vitest";
import type { Feed, Session, SyncBlock } from "./core";
import { over, report, session } from "./fixtures";
import { askKey, leaveNews, noNews, takeNews, type At, type News } from "./islandNews";

/** A session that waits since a moment. */
const waits = (text: string, since: string): Session => ({ ...session(text), status: { state: "waiting", since } });
const feed = (sessions: Session[]): Feed => ({ projects: [], sessions });
const at = (more: Partial<At> = {}): At => ({ shown: null, busy: false, ...more });
const take = (n: News, f: Feed, where: At, block?: SyncBlock): News => takeNews(n, f, block, where);
const opened = (f: Feed, block?: SyncBlock): News => take(noNews, f, at({ first: true }), block);
const asks = (n: News) => n.asks.map(askKey);
const words = (n: News) => n.words.map((w) => w.session.id);

describe("a question", () => {
  test("comes once, and what stood when the window opened does not come", () => {
    const start = opened(feed([waits("a@p", "1"), session("b@p:working")]));
    expect(asks(start)).toEqual([]);
    const both = feed([waits("a@p", "1"), waits("b@p", "2")]);
    const asked = take(start, both, at());
    expect(asks(asked)).toEqual(["b 2"]);
    expect(asks(take(leaveNews(asked), both, at()))).toEqual([]);
  });

  test("goes when it is answered or its session is on the screen, and another one of the same session comes anew", () => {
    const asked = take(opened(feed([])), feed([waits("a@p", "1")]), at());
    expect(asks(take(asked, feed([session("a@p:working")]), at()))).toEqual([]);
    expect(asks(take(asked, feed([waits("a@p", "1")]), at({ shown: "a" })))).toEqual([]);
    expect(asks(take(asked, feed([waits("a@p", "2")]), at()))).toEqual(["a 2"]);
  });

  test("waits behind the one before it, and through what the Operator has open", () => {
    const first = take(opened(feed([])), feed([waits("a@p", "1")]), at());
    const both = take(first, feed([waits("b@p", "2"), waits("a@p", "1")]), at({ busy: true }));
    expect(asks(both)).toEqual(["a 1", "b 2"]);
    expect(asks(leaveNews(both))).toEqual(["b 2"]);
  });

  test("of the session on the screen is seen already, so it does not come later", () => {
    const seen = take(opened(feed([])), feed([waits("a@p", "1")]), at({ shown: "a" }));
    expect(asks(take(seen, feed([waits("a@p", "1")]), at()))).toEqual([]);
  });
});

describe("what blocks the sync", () => {
  const blocks = (since: string, shown = false): SyncBlock => ({ kind: "merge", reason: "", since, files: [], shown });
  const nothing = feed([]);

  test("comes once, also when it stood before this window opened, and not again after a word with the core", () => {
    const start = opened(nothing, blocks("1"));
    expect(asks(start)).toEqual(["merge 1"]);
    expect(asks(take(start, nothing, at(), blocks("1", true)))).toEqual(["merge 1"]);
    expect(asks(take(leaveNews(start), nothing, at(), blocks("1", true)))).toEqual([]);
    expect(asks(take(leaveNews(start), nothing, at(), blocks("2")))).toEqual(["merge 2"]);
  });

  test("does not come where a window showed it before", () => {
    expect(asks(opened(nothing, blocks("1", true)))).toEqual([]);
  });

  test("waits behind a question that stands in the island, and through what the Operator has open", () => {
    const asked = take(opened(nothing), feed([waits("a@p", "1")]), at());
    const both = take(asked, feed([waits("a@p", "1")]), at({ busy: true }), blocks("2"));
    expect(asks(both)).toEqual(["a 1", "merge 2"]);
    expect(asks(leaveNews(both))).toEqual(["merge 2"]);
  });

  test("goes when it is repaired, and when the Operator looks at the sync", () => {
    const start = opened(nothing, blocks("1"));
    expect(asks(take(start, nothing, at()))).toEqual([]);
    const seen = take(start, nothing, at({ looksAtSync: true, busy: true }), blocks("1"));
    expect(asks(seen)).toEqual([]);
    expect(asks(take(seen, nothing, at(), blocks("1", true)))).toEqual([]);
  });

  test("comes before a word that work is done", () => {
    expect(words(take(opened(nothing), feed([over("a@p:idle")]), at(), blocks("1")))).toEqual([]);
  });
});

describe("a word that work ended", () => {
  test("comes once, and not for work that was over at the start", () => {
    const start = opened(feed([over("a@p:idle")]));
    const more = feed([over("a@p:idle"), over("b@p:idle")]);
    const said = take(start, more, at());
    expect(words(said)).toEqual(["b"]);
    expect(words(take(leaveNews(said), more, at()))).toEqual([]);
  });

  test("comes when the row goes: after the turn that closed the Task, and not again when the agent worked once more", () => {
    const works = take(opened(feed([])), feed([over("a@p:working")]), at());
    expect(words(works)).toEqual([]);
    const said = take(works, feed([over("a@p:idle")]), at());
    expect(words(said)).toEqual(["a"]);
    const again = take(leaveNews(said), feed([over("a@p:working")]), at());
    expect(words(take(again, feed([over("a@p:idle")]), at()))).toEqual([]);
  });

  test("has the end that the report says, and stays when its session ends before it left", () => {
    const f = { ...feed([over("a@p:idle")]), reports: [report("r", { by: "a", end: "not-done", says: undefined, proof: "no answer" })] };
    const said = take(opened(feed([])), f, at());
    expect(said.words.map((w) => [w.end, w.text])).toEqual([["not-done", "no answer"]]);
    expect(words(take(said, feed([]), at()))).toEqual(["a"]);
  });

  test("gets the end of the Task when the report has it later", () => {
    const f = feed([over("a@p:idle")]);
    const said = take(opened(feed([])), f, at());
    expect(said.words.map((w) => [w.end, w.text])).toEqual([[undefined, "result of a"]]);
    const known = take(said, { ...f, reports: [report("r", { by: "a", end: "done", says: "The gate is red." })] }, at());
    expect(known.words.map((w) => [w.end, w.text])).toEqual([["done", "The gate is red."]]);
  });

  test("is none for a request, whose report tells its end", () => {
    const asked: Session = { ...over("a@p:idle"), over: { at: "1", thread: "r1" } };
    expect(words(take(opened(feed([])), feed([asked]), at()))).toEqual([]);
  });

  test("gives way to a question and to what the Operator has open", () => {
    expect(words(take(opened(feed([])), feed([over("a@p:idle")]), at({ busy: true })))).toEqual([]);
    expect(words(take(opened(feed([])), feed([waits("b@p", "1"), over("a@p:idle")]), at()))).toEqual([]);
  });

  test("the last three wait for each other", () => {
    const four = ["a", "b", "c", "d"].map((id) => over(`${id}@p:idle`));
    expect(words(take(opened(feed([])), feed(four), at()))).toEqual(["b", "c", "d"]);
  });
});

test("nothing new gives the same news, so that nothing is drawn again", () => {
  const f = feed([waits("a@p", "1"), over("b@p:idle")]);
  const n = opened(f);
  expect(take(n, f, at())).toBe(n);
});
