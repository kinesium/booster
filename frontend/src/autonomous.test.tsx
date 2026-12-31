import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { endWord, mayChooseMode, modeOf, needsText, projectsWith, startsIn } from "./autonomous";
import { aboutColumn, type BoardSource } from "./board";
import { cardMenu, cardWays } from "./cardCommands";
import { mayGiveAgain, mayGo, startSays, startText } from "./cards";
import { CardGlance } from "./CardSheet";
import { CardTile, tileProps } from "./CardTile";
import { startsIn as startsAgain, stepsBack, undoStarts } from "./cardUndo";
import type { AgentsTree, Card, CardEnd, TreeAgent } from "./core";
import { card } from "./fixtures";

const now = new Date("2026-12-13T12:00:00Z");
const inMinutes = (n: number) => new Date(now.getTime() + n * 60_000).toISOString();
const source = (cards: Card[] = []): BoardSource => ({ cards, topics: [], projects: ["harbor"], current: "", sort: {}, problems: [], answered: [] }) as unknown as BoardSource;
const mode = { at: inMinutes(-4), changed: inMinutes(-4) };
const whole = { title: "The map opens at the harbor", goal: "Show every pier.", doneWhen: "A test shows them.", kind: "small", mode };
const timed = card("m1@harbor", { ...whole, column: "ready", start: { state: "timed", starts: inMinutes(11), hold: "time" } });
const guided = card("g1@harbor", { title: "The tides", goal: "g", column: "ready", start: { state: "line" } });

const tile = (c: Card) => renderToStaticMarkup(<CardTile {...tileProps(c, { cards: [c], sessions: [], home: "", now, project: "", picked: [], open: null, landed: new Set(), at: null, answered: [], agentsSeen: "" }, 1)} />);
const sheet = (c: Card) => renderToStaticMarkup(<CardGlance card={c} source={source([c])} cards={[c]} sessions={[]} home="" now={now} beside={() => null} sheet={{ current: null }} />);
const textOf = (html: string) => html.replace(/<[^>]*>/g, "|").replace(/\|+/g, "|");

describe("the mode of a Project", () => {
  const tree = (...agents: Partial<TreeAgent>[]) => ({ agents }) as Pick<AgentsTree, "agents">;
  const pilot = { name: "pilot", repositories: [{ key: "k", project: "harbor" }] };
  const clerk = { name: "clerk", repositories: [{ key: "l", project: "ledger" }] };

  test("is none before the Agents are read, and with a kalfa that has no such cards", () => {
    expect(modeOf("harbor", null)).toBe("none");
    expect(modeOf("harbor", tree(pilot, clerk))).toBe("none");
  });

  test("is that of its Agent, also while every Project is closed, and a Project with no Agent has none to open", () => {
    const one = tree({ ...pilot, autonomous: true }, { ...clerk, autonomous: false });
    expect(["harbor", "ledger", "scratch"].map((p) => modeOf(p, one))).toEqual(["open", "closed", "unowned"]);
    expect(modeOf("harbor", tree({ ...pilot, autonomous: false }, { ...clerk, autonomous: false }))).toBe("closed");
  });

  test("goes for each Project of the Agent", () => {
    const both = { name: "clerk", repositories: [{ key: "l", project: "ledger" }, { key: "x" }, { key: "o", project: "orchard" }] };
    expect([projectsWith("ledger", tree(pilot, both)), projectsWith("scratch", tree(pilot, both))]).toEqual([["ledger", "orchard"], []]);
  });
});

describe("an autonomous card before its start", () => {
  test("says in Inbox what it needs", () => {
    const raw = card("m2@harbor", { mode, needs: ["goal", "doneWhen", "kind"] });
    expect(textOf(tile(raw))).toContain("Needs a goal, a Done when and a kind of work");
    expect(textOf(sheet(raw))).toContain("It starts by itself once it has a goal, a Done when and a kind of work.");
    expect(textOf(sheet(raw))).toContain("|Autonomous|");
  });

  test("says the question of the sort, and what it did not find", () => {
    const asks = card("m3@harbor", { mode, needs: ["doneWhen"], asks: "What counts as late?" });
    expect(needsText(asks)).toBe("Needs from you: what counts as late?");
    expect(needsText({ ...asks, asks: "Alba or Berta?" })).toBe("Needs from you: Alba or Berta?");
    expect(textOf(tile(asks))).toContain("Needs from you: what counts as late?");
    expect(textOf(sheet(asks))).toContain("It needs one answer from you: what counts as late?|Without it no check can prove that the work is done.");
    expect(textOf(sheet({ ...asks, asks: undefined, fresh: true }))).toContain("The agent that sorts Inbox writes what it can.");
    expect(textOf(sheet({ ...asks, asks: undefined }))).toContain("The agent that sorts Inbox did not find it in your words.");
    expect(needsText({ ...asks, needs: [] })).toBe("");
  });

  test("has the ways of an answer and of an edit in Inbox, and no move to Ready", () => {
    const asks = card("m3@harbor", { mode, needs: ["doneWhen"], asks: "What counts as late?" });
    expect(cardWays(asks).map((w) => [w.command, !!w.primary])).toEqual([["answer", true], ["edit", false], ["later", false], ["hand", false]]);
    expect(cardWays({ ...asks, asks: undefined }).map((w) => [w.command, !!w.primary])).toEqual([["edit", true], ["later", false], ["hand", false]]);
    expect(cardWays({ ...asks, asks: undefined, mode: undefined }).map((w) => w.command)).toEqual(["ready", "edit", "later", "hand"]);
  });

  test("can get the mark in Inbox and in Ready, and nowhere else", () => {
    const raw = card("r1@harbor", {});
    expect([raw, guided, timed].map(mayChooseMode)).toEqual([true, true, true]);
    const others: Partial<Card>[] = [{ later: true }, { mark: { kind: "built", reason: "r" } }, { column: "done" }, { column: "work" }, { task: { project: "harbor", id: "t" } }, { project: "" }, { personal: true }, { column: "ready", start: { state: "given" } }, { column: "ready", start: { state: "starting" } }];
    expect(others.map((o) => mayChooseMode({ ...raw, ...o }))).toEqual(others.map(() => false));
  });

  test("says in Ready when it starts", () => {
    expect(startText(timed, [], now)).toBe("Starts in 11 min");
    expect(textOf(tile(timed))).toContain("|Starts in 11 min|");
    expect(textOf(sheet(timed))).toContain("It starts by itself in 11 min.");
    expect([startsIn(inMinutes(0.2), now), startsIn(inMinutes(-1), now), startsIn(undefined, now)]).toEqual(["in 1 min", "now", ""]);
    expect(startSays(card("m@p", { ...whole, column: "ready", start: { state: "timed" } }), [], now)?.text).toBe("It starts by itself.");
  });

  test("stands before the guided ones, and has no turn among them", () => {
    expect(aboutColumn(source(), "ready", [timed, guided], 0, now)).toBe("1 starts by itself");
    expect(aboutColumn(source(), "ready", [guided, guided], 0, now)).toBe("in your order");
    expect(mayGo(timed)).toEqual(["inbox", "done"]);
    expect(cardMenu(timed).map((o) => o.command)).not.toContain("up");
    expect(cardMenu(guided).map((o) => o.command)).toContain("up");
    expect(cardWays(timed).map((w) => w.command)).toEqual(["now", "inbox", "edit"]);
  });

  test("that kalfa refused can be given again, and one of another machine cannot", () => {
    const refused = { ...timed, start: { state: "failed", reason: "harbor is closed", session: { id: "s", title: "" } } } satisfies Card;
    expect(cardWays(refused).map((w) => w.command)).toEqual(["again", "inbox", "edit", "session"]);
    expect(textOf(tile(refused))).toContain("Not given: harbor is closed");
    const elsewhere = { ...timed, start: { state: "elsewhere", machine: "den" } } satisfies Card;
    expect([mayGiveAgain(elsewhere), mayGiveAgain({ ...elsewhere, mode: undefined })]).toEqual([false, true]);
    expect(cardWays(elsewhere).map((w) => w.command)).toEqual(["inbox", "edit"]);
  });

  test("that was taken back starts nothing by an Undo", () => {
    const back = { ...timed, column: "inbox", mode: undefined, start: undefined } satisfies Card;
    const steps = stepsBack([timed], [back], [timed.id, guided.id]);
    expect(steps).toEqual([]);
    expect(undoStarts(startsAgain(steps), 1)).toBe("");
    expect(stepsBack([guided], [{ ...guided, column: "inbox" }], [guided.id])).toEqual([{ card: guided.id, place: { column: "ready", before: "" } }]);
  });
});

describe("an autonomous card at its end", () => {
  const brief = { changed: "The map shows every pier.", decisions: [{ text: "All piers show.", alternative: "the nearest one" }, { text: "The zoom stays." }], see: "Open the map.", proof: "PR #4 is merged.", undo: "Take back PR #4." };
  const ended = (end: CardEnd, more: object = {}) => card("m1@harbor", { ...whole, column: "you", work: { result: { verdict: end.is === "done" ? "holds" : "not met", at: inMinutes(-60), end, brief: { ...brief, ...more } } } });

  test("says it in a word, and only a stopped one is amber", () => {
    expect([endWord({ is: "done" }, 3), endWord({ is: "done" }, 1), endWord({ is: "done" }, 0)]).toEqual(["Done, with 3 decisions.", "Done, with 1 decision.", "Done, no decision."]);
    expect([endWord({ is: "design" }, 0), endWord({ is: "stopped", for: "payment" }, 0), endWord({ is: "stopped", for: "weather" }, 0)]).toEqual(["Design ready.", "Stopped: a payment.", "Stopped: weather."]);
    const amber = (c: Card) => / asks[ "]/.test(/class="board-card[^"]*"/.exec(tile(c))![0]);
    expect([amber(ended({ is: "done" })), amber(ended({ is: "design" })), amber(ended({ is: "stopped", for: "payment" }))]).toEqual([false, false, true]);
    expect(textOf(tile(ended({ is: "done" })))).toContain("|Done, with 2 decisions.| The map shows every pier.|");
    expect(textOf(tile(ended({ is: "stopped", for: "payment" }, { proof: undefined, why: "It costs 12 euro." })))).toContain("|Stopped: a payment.| It costs 12 euro.|");
    expect(tile(ended({ is: "design" }))).not.toContain("does not hold");
  });

  test("has the brief in its sheet", () => {
    const text = textOf(sheet(ended({ is: "done" })));
    expect(text).toContain("|What changed|The map shows every pier.|Decided for you|All piers show.|Or: the nearest one|The zoom stays.|How to see it|Open the map.|The proof|PR #4 is merged.|To undo it|Take back PR #4.|Your words|");
  });

  test("a design has its page and a stopped one its reason", () => {
    expect(textOf(sheet(ended({ is: "design", page: "docs/map.md" }, { why: "The form needs a yes.", proof: undefined })))).toContain("|The design is ready. Nothing is built yet.|docs/map.md|The form needs a yes.|What it will be|");
    const stopped = textOf(sheet(ended({ is: "stopped", for: "secret" }, { why: "The key is missing.", proof: undefined, see: undefined, undo: undefined })));
    expect(stopped).toContain("|Stopped: a secret.|The key is missing.|Done so far|");
    expect(stopped).not.toContain("To undo it");
  });
});
