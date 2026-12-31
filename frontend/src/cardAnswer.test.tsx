import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { guidedSays } from "./autonomous";
import { firstBoard, type BoardSource, type CardMode } from "./board";
import { BoardLayer } from "./BoardLayer";
import { answeredProjects, askOf, awaitsAnswer, changesOf, goOnText, mayGoOn, noAnswer, sendLabel, takesAnswer, turned, written, type CardAnswer } from "./cardAnswer";
import { cardKey, cardMenu, cardWays } from "./cardCommands";
import { draftOf } from "./cardDraft";
import { fixedWhy, mayGo, nameOf, startSays, workersOf } from "./cards";
import { CardGlance, CardSheet } from "./CardSheet";
import { CardTile, tileProps } from "./CardTile";
import type { AgentsTree, Card, CardEnd, TreeAgent } from "./core";
import { FieldKeys } from "./fieldKeys";
import { card, session } from "./fixtures";
import { stateCounts } from "./model";
import { oneEach } from "./oneEach";
import boardStyles from "./styles/board.css?raw";
import type { BoardWays, Word } from "./useBoard";

const now = new Date("2026-12-13T12:00:00Z");
const at = "2026-12-13T11:00:00Z";
const brief = { changed: "The map shows every pier.", decisions: [{ text: "All piers show.", alternative: "the nearest one" }, { text: "The zoom stays." }], see: "Open the map." };
const ended = (end: CardEnd, more: object = {}, of: Partial<Card> = {}) =>
  card("m1@harbor", { title: "The map", goal: "g", column: "you", mode: { at, changed: at }, task: { project: "harbor", id: "map-one" }, work: { session: "s", result: { verdict: end.is === "done" ? "holds" : "not met", at, end, brief: { ...brief, ...more } } }, ...of });
const done = ended({ is: "done" });
const stopped = ended({ is: "stopped", for: "payment" }, { why: "The service costs 12 euro. Do I take it? I recommend yes: it is cheaper." });
const open = ["harbor"];

const sourceOf = (c: Card, answered: readonly string[]) => ({ cards: [c], topics: [], answered }) as unknown as BoardSource;
const tile = (c: Card, answered: readonly string[] = open) => renderToStaticMarkup(<CardTile {...tileProps(c, { cards: [c], sessions: [], home: "", now, project: "", picked: [], open: null, landed: new Set(), at: null, answered, agentsSeen: "" }, 1)} />);
const sheet = (c: Card, { mode = "read", answer, answered = open }: { mode?: CardMode; answer?: CardAnswer; answered?: readonly string[] } = {}) => {
  const board = { replies: new Map(answer && [[c.id, answer]]), answers: new Map(), sheet: { current: null }, fieldKeys: new FieldKeys() } as unknown as BoardWays;
  return renderToStaticMarkup(<CardSheet card={c} board={board} mode={mode} source={sourceOf(c, answered)} cards={[c]} sessions={[]} home="" now={now} beside={() => null} onNext={() => {}} />);
};
const textOf = (html: string) => html.replace(/<svg.*?<\/svg>/g, "").replace(/<[^>]*>/g, "|").replace(/\|+/g, "|");
const waysOf = (html: string) => textOf(html.slice(html.lastIndexOf('class="board-ways"'))).split("|").slice(1).filter(Boolean);

describe("which cards take an answer", () => {
  const pilot = { name: "pilot", repositories: [{ key: "k", project: "harbor" }, { key: "x" }], autonomous: true };
  const tree = (...agents: Partial<TreeAgent>[]) => ({ agents }) as Pick<AgentsTree, "agents">;

  test("those of an open Project, with a kalfa that takes both answers", () => {
    expect(answeredProjects(null)).toEqual([]);
    expect(answeredProjects(tree(pilot))).toEqual([]);
    expect(answeredProjects(tree({ ...pilot, replies: ["go-on"] }))).toEqual([]);
    expect(answeredProjects(tree({ ...pilot, autonomous: false, replies: ["go-on", "undo"] }))).toEqual([]);
    expect(answeredProjects(tree({ ...pilot, replies: ["go-on", "undo"] }))).toEqual(["harbor"]);
  });

  test("a marked one that is done or stopped, and no design", () => {
    expect([done, stopped, ended({ is: "design" }), { ...done, mode: undefined }].map(awaitsAnswer)).toEqual([true, true, false, false]);
    expect([takesAnswer(done, open), takesAnswer(done, ["ledger"]), takesAnswer(done, [])]).toEqual([true, false, false]);
  });

  test("every other one has the ways of before", () => {
    for (const c of [done, stopped]) {
      expect(cardWays(c).map((w) => w.command)).toEqual(["accept", "sendBack", "session"]);
      expect(tile(c, [])).toContain('data-do="sendBack"');
      expect(textOf(sheet(c, { answered: [] }))).not.toMatch(/Change\||Undo the work|Make it guided/);
    }
    expect(cardWays(ended({ is: "design" }), open).map((w) => w.command)).toEqual(["accept", "sendBack", "session"]);
  });
});

describe("the words of an answer", () => {
  test("name each refused decision, the other way and what the Operator adds", () => {
    const both = written(turned(written(turned(noAnswer, 0), 0, " but not at night "), 1), 1, "It zooms out.");
    expect(goOnText({ ...both, words: "Smaller, too." }, brief)).toBe("In place of “All piers show.”: the nearest one. but not at night\n\nIn place of “The zoom stays.”: It zooms out.\n\nSmaller, too.");
    expect([changesOf(both), changesOf({ ...both, words: " " }), changesOf({ ...both, words: "x" })]).toEqual([2, 2, 3]);
    expect([sendLabel(turned(noAnswer, 0)), sendLabel(both)]).toEqual(["Send 1 change", "Send 2 changes"]);
    expect(turned(turned(noAnswer, 0), 0)).toEqual(noAnswer);
  });

  test("a decision with no other way needs the Operator's own", () => {
    expect([mayGoOn(noAnswer, brief), mayGoOn(turned(noAnswer, 0), brief), mayGoOn(turned(noAnswer, 1), brief), mayGoOn(written(noAnswer, 1, "Out."), brief), mayGoOn({ changes: {}, words: "x" }, brief)]).toEqual([false, true, false, true, true]);
  });

  test("a reason is the question first, then what the agent recommends", () => {
    expect(askOf("It costs 12 euro. Do I take it? I recommend yes.")).toEqual({ question: "It costs 12 euro. Do I take it?", advice: "I recommend yes." });
    expect(askOf("The key is missing.")).toEqual({ question: "The key is missing.", advice: "" });
  });
});

describe("a done card", () => {
  test("has Change beside each decision, and the ways of the picture", () => {
    const html = sheet(done);
    expect(textOf(html)).toContain("|Decided for you|All piers show.|Or: the nearest one|Change|The zoom stays.|Change|How to see it|");
    expect(waysOf(html)).toEqual(["Accept", "Change", "Undo the work"]);
    expect(textOf(tile(done))).toContain("|Change|Accept|");
    expect(cardMenu(done, open).map((o) => o.command)).toEqual(["open", "accept", "change", "undoWork", "session"]);
  });

  test("a refused decision says what the Operator wants, and one Send takes all of it", () => {
    const html = sheet(done, { mode: "answer", answer: written(turned(noAnswer, 0), 0, "but not at night") });
    expect(textOf(html)).toContain("|All piers show.|You want: the nearest one|Changed|but not at night|The zoom stays.|Change|");
    expect(waysOf(html)).toEqual(["Send 1 change", "Accept as it is", "Undo the work"]);
    expect(html).not.toContain("disabled");
    expect(sheet(done, { mode: "answer", answer: turned(noAnswer, 1) })).toContain("disabled");
  });

  test("takes words about more than its decisions", () => {
    const html = sheet(done, { mode: "answer", answer: { changes: {}, words: "" } });
    expect(html).toContain('placeholder="What else should change?"');
    expect(waysOf(html)[0]).toBe("Send the change");
    expect(sheet(done, { answer: { changes: {}, words: "" } })).not.toContain("<textarea");
  });

  test("an undo asks why, and needs no words", () => {
    const html = sheet(done, { mode: "undo" });
    expect(waysOf(html)).toEqual(["Undo the work", "Cancel"]);
    expect(html).not.toContain("disabled");
  });
});

test("the form of an undo goes with the card, once it is sent", () => {
  const sent = { ...done, column: "work", work: {}, reply: { is: "undo", task: "map-one" }, start: { state: "line" } } satisfies Card;
  const html = sheet(sent, { mode: "undo" });
  expect(html).not.toContain("<textarea");
  expect(waysOf(html)).toEqual(["Make it guided"]);
});

describe("a card in work", () => {
  const work = (more: Partial<Card> = {}, of: Partial<Card["work"]> = {}) => card("m1@harbor", { title: "The map", goal: "g", column: "work", mode: { at, changed: at }, task: { project: "harbor", id: "map-one" }, work: { status: "open", session: "s", counted: true, ...of }, ...more });

  test("can be made guided, beside the way to its session", () => {
    expect(waysOf(sheet(work()))).toEqual(["Go to its session", "Make it guided"]);
    expect(cardMenu(work()).map((o) => o.command)).toEqual(["open", "session", "guided"]);
    expect(cardWays(work()).map((w) => !!w.primary)).toEqual([true, false]);
    const asks = work({ column: "you" }, { question: { words: "Which pier?", since: at } });
    expect(waysOf(sheet(asks))).toEqual(["Answer in its session", "Make it guided"]);
    expect(guidedSays(work()).done).toContain("takes no place among the two in work");
  });

  test("that is guided already and still counts gives its place free", () => {
    const counts = work({ mode: undefined });
    expect(waysOf(sheet(counts))).toEqual(["Go to its session", "Free its place"]);
    expect(cardWays(counts)[1].command).toBe("guided");
    expect(guidedSays(counts)).toEqual({ done: "takes no place among the two in work any more.", failed: "keeps its place among the two in work" });
  });

  test("that is guided and does not count has its session alone", () => {
    expect(waysOf(sheet(work({ mode: undefined }, { counted: undefined })))).toEqual(["Go to its session"]);
  });
});

describe("a stopped card", () => {
  test("begins with the reason and the question, and has the field open", () => {
    const html = sheet(stopped);
    expect(textOf(html)).toContain("|Stopped: a payment. The service costs 12 euro. Do I take it?|I recommend yes: it is cheaper.|");
    expect(html).toContain('placeholder="Your answer"');
    expect(waysOf(html)).toEqual(["Answer", "Make it guided", "Put it back"]);
    expect(html).toContain("disabled");
    expect(sheet(stopped, { answer: { changes: {}, words: "Yes." } })).not.toContain("disabled");
    expect(tile(stopped)).toContain('data-do="answer"');
    expect(tile(stopped)).not.toContain('data-do="accept"');
  });

  test("a decision is refused with the answer, which the question still needs", () => {
    const brief = { ...stopped.work!.result!.brief!, decisions: [{ text: "The deposit is 20 euro.", alternative: "a part of the price" }] };
    const decided = { ...stopped, work: { ...stopped.work, result: { ...stopped.work!.result!, brief } } } satisfies Card;
    expect(textOf(sheet(decided))).toContain("|The deposit is 20 euro.|Or: a part of the price|Change|");
    const refused = { changes: { 0: "" } };
    expect(waysOf(sheet(decided, { answer: refused }))).toEqual(["Answer", "Make it guided", "Put it back"]);
    expect(mayGoOn(refused, brief)).toBe(false);
    expect(mayGoOn({ ...refused, words: "Yes." }, brief)).toBe(true);
    expect(goOnText({ ...refused, words: "Yes." }, brief)).toBe("Yes.\n\nIn place of “The deposit is 20 euro.”: a part of the price.");
  });

  test("takes no key and no drag to Done, where it offers no Accept", () => {
    const right = { key: "ArrowRight", code: "ArrowRight", ctrlKey: false, altKey: true, shiftKey: true, metaKey: false };
    const accepts = (c: Card, answered: readonly string[]) => [cardKey(right, c, answered), mayGo(c, answered).join(), cardWays(c, answered).some((w) => w.command === "accept")];
    expect(accepts(stopped, open)).toEqual([null, "", false]);
    expect(fixedWhy(stopped, open)).toBe("It stopped, and it goes on with your answer.");
    for (const [c, answered] of [[stopped, []], [done, open], [ended({ is: "design" }), open], [{ ...stopped, mode: undefined }, open]] as const) {
      expect(accepts(c, answered)).toEqual(["accept", "done", true]);
      expect(fixedWhy(c, answered)).toBe("");
    }
  });

  test("that was made guided says so, and keeps its brief", () => {
    const guided = { ...stopped, mode: undefined } satisfies Card;
    expect([tile(stopped), sheet(stopped)].map((html) => html.includes("Autonomous"))).toEqual([true, true]);
    expect([tile(guided), sheet(guided)].map((html) => html.includes("Autonomous"))).toEqual([false, false]);
    expect(textOf(sheet(guided))).toContain("|Stopped: a payment.|");
    expect(waysOf(sheet(guided))).toEqual(["Accept", "Send back", "Go to its session"]);
  });

  test("the glance says the same and has no field", () => {
    const html = renderToStaticMarkup(<CardGlance card={stopped} source={sourceOf(stopped, open)} cards={[stopped]} sessions={[]} home="" now={now} beside={() => null} sheet={{ current: null }} />);
    expect(textOf(html)).toContain("|Stopped: a payment. The service costs 12 euro. Do I take it?|");
    expect(html).not.toMatch(/<textarea|<button/);
  });
});

describe("an answered card", () => {
  const notes = [{ first: "[go-on map-one]\n", text: "The nearest one.", written: at }, { first: "[undo map-zero]", text: "", written: at }, { text: "the map is slow", written: "2026-12-12T09:00:00Z" }];
  const reply = { is: "go-on", task: "map-one", text: "The nearest one.", written: at } as const;
  const waits = card("m1@harbor", { goal: "g", column: "work", mode: { at, changed: at }, reply, notes, work: {}, start: { state: "line" } });

  test("says in In work how its next Task starts", () => {
    expect(textOf(tile(waits))).toContain("|Goes to its agent now|");
    expect(tile(waits)).not.toContain('data-do="session"');
    expect(startSays(waits, [], now)?.next).toBe("It goes before every new card.");
    expect(fixedWhy(waits)).toContain("You answered it");
    expect(cardWays(waits, open).map((w) => w.command)).toEqual(["guided"]);
    const refused = { ...waits, start: { state: "failed", reason: "the work is on den", session: { id: "s", title: "" } } } satisfies Card;
    expect(cardWays(refused, open).map((w) => w.command)).toEqual(["again", "session", "guided"]);
    expect(textOf(tile(refused))).toContain("|Not given: the work is on den|");
  });

  test("has its name and its fields from the words that are no answer", () => {
    const undone = { ...waits, column: "inbox", mode: undefined, reply: undefined, start: undefined, goal: undefined } satisfies Card;
    expect(nameOf(undone)).toBe("the map is slow");
    expect(draftOf(undone).was.text).toBe("the map is slow");
    const text = textOf(sheet(undone));
    expect(text).toContain("|Your words, 2 notes|The nearest one.|Your answer, ");
    expect(text).not.toMatch(/\[go-on|\[undo/);
  });
});

test("In work counts no agent for an answered card, whose next Task has not started", () => {
  const main = session("s@harbor:working");
  const works = card("w1@harbor", { column: "work", work: { session: "s" } });
  const answered = { ...works, reply: { is: "go-on", task: "map-one" } } satisfies Card;
  const working = (...cards: Card[]) => stateCounts(workersOf(cards, [main])).working;
  expect([working(answered), working(works), working(answered, works)]).toEqual([0, 1, 1]);
});

describe("an answer that is sent", () => {
  test("goes once for a double click, and again after it failed", async () => {
    const alone = oneEach();
    const calls: string[] = [];
    const settle: (() => void)[] = [];
    const send = (card: string) => alone(card, () => new Promise<void>((resolve) => (calls.push(card), settle.push(resolve))));
    const first = send("m1");
    await send("m1");
    void send("m2");
    expect(calls).toEqual(["m1", "m2"]);
    settle[0]();
    await first;
    await expect(alone("m1", () => Promise.reject(new Error("the core is gone")))).rejects.toThrow("the core is gone");
    void send("m1");
    expect(calls).toEqual(["m1", "m2", "m1"]);
  });

  test("and failed says why over the open card, and every other word stays where it was", () => {
    const layer = (word: Word, isOpen = true) => {
      const board = { state: { ...firstBoard, open: isOpen ? stopped.id : null }, source: sourceOf(stopped, open), find: (id: string | null) => (id ? stopped : undefined), archive: null, word, replies: new Map(), answers: new Map(), sheet: { current: null }, root: { current: null }, takeKeys: { current: false }, fieldKeys: new FieldKeys(), at: null } as unknown as BoardWays;
      return /class="(foot-island[^"]*)"/.exec(renderToStaticMarkup(<BoardLayer board={board} sessions={[]} home="" projects={[]} dialog={null} onDismiss={() => {}} onLeave={() => {}} />))?.[1];
    };
    const failed = { text: "It stays as it was: the core is gone", undo: false, over: true };
    expect([layer(failed), layer(failed, false), layer({ ...failed, over: false })]).toEqual(["foot-island board-word over", "foot-island board-word", "foot-island board-word"]);
    const layerOf = (rule: RegExp) => rule.exec(boardStyles)?.[1];
    expect([layerOf(/\.board-sheet \{[^}]*z-index: ([^;]+);/), layerOf(/\.board-word\.over \{[^}]*z-index: ([^;]+);/)]).toEqual(["var(--z-dropdown)", "calc(var(--z-dropdown) + 1)"]);
  });
});

test("a brief covers the earlier Tasks, whose decisions take no change", () => {
  const again = { ...done, work: { result: { ...done.work!.result!, before: [{ id: "map-one", brief: { changed: "The first map.", decisions: [{ text: "It is grey.", alternative: "blue" }] } }, { id: "map-zero" }] } } } satisfies Card;
  const text = textOf(sheet(again));
  expect(text).toContain("|The Task before it|The first map.|It is grey.|Or: blue|Your words|");
  expect(textOf(sheet(again, { answered: [] }))).toContain("|The first map.|");
});
