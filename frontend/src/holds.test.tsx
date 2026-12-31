import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { aboutColumn, noFilter, type BoardSource } from "./board";
import { PlainColumn, type BoardOf } from "./BoardParts";
import { cardMenu, cardWays } from "./cardCommands";
import { answeredOf, readyText, startSays, startText } from "./cards";
import { CardGlance } from "./CardSheet";
import type { Card, CardStart } from "./core";
import { card } from "./fixtures";
import { boardSource } from "./ui";

const now = new Date("2026-12-13T12:00:00");
const inHours = (n: number) => new Date(now.getTime() + n * 3_600_000).toISOString();
const mode = { at: inHours(-1), changed: inHours(-1) };
const source = (cards: Card[] = [], paused = false): BoardSource => ({ ...boardSource(null, "harbor"), cards, projects: ["harbor", "ledger"], paused });
const marked = (id: string, start: CardStart, more: Partial<Card> = {}) => card(`${id}@harbor`, { title: id, goal: "g", doneWhen: "d", kind: "small", mode, column: "ready", start, ...more });
const guided = (id: string, start: CardStart, more: Partial<Card> = {}) => card(`${id}@harbor`, { title: id, column: "ready", start, ...more });

const byPause: CardStart = { state: "held", hold: "pause", reason: "starts are paused" };
const byEnds: CardStart = { state: "held", hold: "ends", reason: "five results wait" };
const byWork: CardStart = { state: "held", hold: "work", reason: "two are in work in harbor" };
const byLimit = (hours: number): CardStart => ({ state: "held", hold: "limit", reason: "the limit of the plan is nearly used", until: inHours(hours) });
const byCard: CardStart = { state: "waits", hold: "card", for: "x", forName: "The gate", since: inHours(-1), reason: "both change it" };

const column = (id: "ready" | "you" | "work", src: BoardSource) =>
  renderToStaticMarkup(<PlainColumn id={id} of={{ board: { state: { ...noFilter }, source: src, pause: () => {} }, cards: src.cards, sessions: [], home: "", now, project: "", picked: [], open: null, landed: new Set(), at: null, answered: [] } as unknown as BoardOf} />);
const sheet = (c: Card) => renderToStaticMarkup(<CardGlance card={c} source={source([c])} cards={[c]} sessions={[]} home="" now={now} beside={() => null} sheet={{ current: null }} />);
const textOf = (html: string) => html.replace(/<[^>]*>/g, "|").replace(/\|+/g, "|");

describe("a held card", () => {
  test("names the one thing that holds it", () => {
    const words = (start: CardStart) => startText({ start }, [], now);
    expect([byPause, byEnds, byWork, byCard].map(words)).toEqual(["Held: starts are paused", "Held: five results wait", "Held: two are in work in harbor", "Waits for “The gate”"]);
    expect([byLimit(3), byLimit(72)].map(words)).toEqual(["Held: the limit of the plan is nearly used, until 15:00", "Held: the limit of the plan is nearly used, until 16 Dec 12:00"]);
  });

  test("says on its tile and in its sheet what comes next", () => {
    const html = column("ready", source([marked("a", byEnds), marked("b", byCard), guided("c", byPause)]));
    expect(textOf(html)).toContain("|Held: five results wait|");
    expect(html.match(/class="self-line held"/g)).toHaveLength(2);
    expect(html).toContain('class="board-start held" title="Held: starts are paused"');
    expect(textOf(sheet(marked("a", byWork)))).toContain("|Held: two are in work in harbor. |It starts by itself once one of them has its result. |");
    expect(startSays(marked("a", byLimit(3)), [], now)?.next).toBe("It goes on by itself then.");
  });

  test("starts now by one way, in the accent", () => {
    for (const c of [marked("a", byWork), marked("a", byCard), marked("a", byEnds), marked("a", byLimit(1)), guided("a", byPause)]) {
      expect(cardWays(c)[0]).toMatchObject({ command: "now", label: "Start now", primary: true });
      expect(cardWays(c).filter((w) => w.primary)).toHaveLength(1);
      expect(cardMenu(c).map((o) => o.command)).toContain("now");
      expect(cardMenu(c).map((o) => o.command)).not.toContain("again");
    }
  });

  test("keeps Give again where a guided one waits for another card, and has nothing where nothing holds it", () => {
    const waits = guided("a", byCard);
    expect(cardWays(waits).map((w) => w.command)).toEqual(["inbox", "edit", "again"]);
    expect(cardMenu(waits).map((o) => o.command)).not.toContain("now");
    expect(cardWays(guided("a", { state: "line" })).map((w) => w.command)).toEqual(["inbox", "edit"]);
  });

  test("that is answered says it in In work", () => {
    const answered = marked("a", byWork, { column: "work", reply: { is: "go-on", task: "t", text: "Go on." } });
    expect(answeredOf(answered, [], now).words).toBe("Held: two are in work in harbor");
    expect(column("work", source([answered]))).toContain('class="self-line held"');
    expect(cardWays(answered).map((w) => w.command)).toEqual(["now", "guided"]);
    expect(startSays(answered, [], now)?.next).toContain("It goes before every new autonomous card.");
  });
});

describe("the pause", () => {
  test("is a button beside Ready, also with nothing marked, and Go on in its place", () => {
    const runs = column("ready", source([]));
    expect(runs).toContain('title="Pause every start on this machine"');
    const paused = column("ready", source([guided("a", byPause)], true));
    expect(textOf(paused)).toContain("|Go on|Paused, no card starts here|");
    expect(paused).not.toContain('title="Pause every start');
    expect(column("you", source([], true))).not.toContain("Go on");
  });

  test("changes what the move to Ready says", () => {
    const list = [guided("a", byPause)];
    expect([readyText(list, false, true), readyText(list, true, true)]).toEqual(["“a” is Ready, and held: starts are paused.", "“a” is Ready again, and held: starts are paused."]);
  });

  test("comes from the feed", () => {
    expect(boardSource(null, "").paused).toBe(false);
    expect(boardSource({ projects: [], sessions: [], startsPaused: inHours(0) }, "").paused).toBe(true);
  });
});

describe("the head of For you", () => {
  const end = (n: number, more: Partial<Card> = {}) => card(`e${n}@harbor`, { column: "you", mode, task: { project: "harbor", id: `t${n}` }, work: { result: { verdict: "holds", at: inHours(-1), counted: true } }, ...more });
  const ends = (n: number) => Array.from({ length: n }, (_, i) => end(i));
  const about = (list: Card[], all = list) => aboutColumn(source(all), "you", list, 0, now);

  test("counts the results of autonomous cards up to five, over all Projects", () => {
    expect(about(ends(3))).toBe("3 of 5, then no new one starts");
    expect(about(ends(5))).toBe("5 of 5, so no new one starts");
    expect(about(ends(2), ends(6))).toBe("6 of 5, so no new one starts");
    expect(about([...ends(4), end(3)])).toBe("4 of 5, then no new one starts");
  });

  test("is as before with guided ones alone, and with both", () => {
    const own = end(9, { mode: undefined, work: { result: { verdict: "holds", at: inHours(-1) } } });
    expect(about([own])).toBe("1 result");
    expect(about([own, ...ends(2)])).toBe("3 results");
  });

  test("counts one that an agent made guided", () => {
    expect(about([...ends(4), end(4, { mode: undefined })])).toBe("5 of 5, so no new one starts");
  });
});
