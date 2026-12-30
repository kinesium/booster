import { describe, expect, test } from "vitest";
import { excerpt, widthTo, wordIn } from "./codePane";
import { baseOf, begin, fold } from "./picture";
import { bestTip, needsOf, placesOf, wayBetween, type Rect } from "./places";
import { after, beatTimes, breath, clockText, codeAt, nextSentence, readingTime, sentenceAfter, sentenceBefore, sentenceOf, sentenceText } from "./tape";
import type { Beat, Move, Walk } from "./walk";

const beat = (say: string, moves: Move[] = [], more: Partial<Beat> = {}): Beat => ({ say, at: "core", do: moves, ...more });

const walk: Walk = {
  title: "The queue",
  end: "That was it.",
  scenes: [
    {
      id: "all",
      name: "The whole",
      beside: false,
      boxes: [
        { id: "page", name: "Page", kind: "window", at: [0, 0] },
        { id: "core", name: "Core", kind: "program", at: [1, 0] },
        { id: "queue", name: "Queue", kind: "queue", at: [0, 0], in: "core" },
        { id: "agent", name: "Agent", kind: "program", at: [2, 0], many: 3 },
      ],
    },
    { id: "core", name: "Core", beside: true, boxes: [{ id: "write", name: "write()", kind: "part", at: [0, 0] }] },
  ],
  parts: [
    {
      scene: "all",
      name: "The whole",
      breaks: false,
      beats: [
        beat("A page", [{ do: "show", what: ["page"] }]),
        beat("asks the core.", [{ do: "show", what: ["queue"] }, { do: "wire", what: ["page", "core"] }, { do: "send", what: ["page", "core"], text: "hello" }]),
        beat("The queue fills.", [{ do: "fill", what: ["queue"], n: 3, of: 4 }]),
      ],
    },
    { scene: "all", name: "The core stops", breaks: true, beats: [beat("The core stops.", [{ do: "mark", what: ["core"], as: "gone" }], { touch: "core" })] },
    {
      scene: "core",
      name: "Core",
      breaks: false,
      beats: [
        beat("Inside, one function writes.", [{ do: "show", what: ["write"] }, { do: "put", what: ["write"], lines: ["a", "b"] }], { code: { path: "after/a.go", from: 3, to: 4, word: "write" } }),
        beat("It does no more."),
      ],
    },
    { scene: "core", name: "It is slow", breaks: true, beats: [beat("Now it is slow.")] },
  ],
  files: { "after/a.go": "package a\n\nfunc a() {\n\twrite()\n}\n" },
};
const [all, core] = walk.scenes;
const [whole, stops, inside, slow] = walk.parts;

describe("the picture", () => {
  const p = fold(begin(all), whole.beats, all);
  test("a box comes with the ones that hold it", () => {
    expect(fold(begin(all), whole.beats.slice(0, 1), all).boxes.core.on).toBe(false);
    expect(p.boxes.core.on).toBe(true);
    expect(p.boxes.queue).toMatchObject({ on: true, fill: [3, 4] });
    expect(p.wires).toEqual(["page>core"]);
  });
  test("a box that goes takes the ones in it along", () => {
    const gone = fold(p, [beat("", [{ do: "hide", what: ["core"] }, { do: "cut", what: ["page", "core"] }])], all);
    expect([gone.boxes.core.on, gone.boxes.queue.on, gone.boxes.page.on]).toEqual([false, false, true]);
    expect(gone.wires).toEqual([]);
  });
  test("what breaks starts from the whole of its scene", () => {
    expect(baseOf(all, walk.parts, stops)).toEqual(p);
    expect(baseOf(all, walk.parts, whole)).toEqual(begin(all));
    expect(baseOf(core, walk.parts, slow).boxes.write.lines).toEqual(["a", "b"]);
  });
});

describe("the places", () => {
  const needs = needsOf(all, walk.parts);
  const p = fold(begin(all), whole.beats, all);
  const places = placesOf(all, p, needs);
  test("each box stands in its cell, and one that is held stands inside its holder", () => {
    expect(Object.keys(places).sort()).toEqual(["core", "page", "queue"]);
    expect(places.core.x).toBeGreaterThan(places.page.x + places.page.w);
    expect(places.core.holds).toBe(true);
    const [q, c] = [places.queue, places.core];
    expect(q.x >= c.x && q.y >= c.y && q.x + q.w <= c.x + c.w && q.y + q.h <= c.y + c.h).toBe(true);
  });
  test("a box has room from the start for the most that it ever holds", () => {
    expect(needsOf(core, walk.parts).write).toEqual({ rows: 2, chars: 1 });
    expect(placesOf(core, { boxes: { write: { on: true, mark: "on", lines: [], fill: null } }, wires: [] }, needsOf(core, walk.parts)).write.rows).toBe(2);
  });
  test("an arrow goes from side to side, or from foot to head", () => {
    const at = (x: number, y: number): Rect => ({ x, y, w: 100, h: 50 });
    expect(wayBetween(at(0, 0), at(200, 0))).toMatch(/^M100 25 .* 200 25$/);
    expect(wayBetween(at(200, 0), at(0, 0))).toMatch(/^M200 25 .* 100 25$/);
    expect(wayBetween(at(0, 0), at(0, 200))).toMatch(/^M50 50 .* 50 200$/);
  });
  test("the pointer's line takes the tip where it covers nothing", () => {
    const room = { x: 0, y: 0, w: 1000, h: 1000 };
    const tips = [
      { x: 500, y: 500, right: true, down: true },
      { x: 500, y: 500, right: false, down: false },
    ];
    expect(bestTip(tips, { w: 100, h: 50 }, [], room).tip).toBe(tips[0]);
    expect(bestTip(tips, { w: 100, h: 50 }, [{ x: 500, y: 500, w: 300, h: 300, weight: 2 }], room).tip).toBe(tips[1]);
  });
});

describe("the tape", () => {
  test("a sentence can run over several beats", () => {
    expect(sentenceOf(whole.beats, 1)).toBe(0);
    expect(sentenceOf(whole.beats, 2)).toBe(2);
    expect(sentenceText(whole.beats, 0)).toBe("A page asks the core.");
    expect(sentenceText(whole.beats, 1)).toBe("A page asks the core.");
  });
  test("forth goes by sentences, into the next part and past the last one", () => {
    expect(nextSentence(walk.parts, { part: 0, beat: 0 })).toEqual({ part: 0, beat: 2 });
    expect(nextSentence(walk.parts, { part: 0, beat: 2 })).toEqual({ part: 1, beat: 0 });
    expect(nextSentence(walk.parts, { part: 3, beat: 0 })).toBeNull();
    expect(after(walk.parts, { part: 0, beat: 0 })).toEqual({ part: 0, beat: 1 });
  });
  test("back says the sentence again once it was said for a while, else the one before", () => {
    expect(sentenceBefore(walk.parts, { part: 0, beat: 1 }, 200)).toEqual({ part: 0, beat: 0 });
    expect(sentenceBefore(walk.parts, { part: 0, beat: 2 }, 200)).toEqual({ part: 0, beat: 0 });
    expect(sentenceBefore(walk.parts, { part: 0, beat: 2 }, 2000)).toEqual({ part: 0, beat: 2 });
    expect(sentenceBefore(walk.parts, { part: 1, beat: 0 }, 0)).toEqual({ part: 0, beat: 2 });
    expect(sentenceBefore(walk.parts, { part: 0, beat: 0 }, 0)).toEqual({ part: 0, beat: 0 });
  });
  test("a beat stays as long as its sound, and as long as one reads with no voice", () => {
    expect(beatTimes(whole, false, { begins: [100, 900, 2000, 3500] })).toEqual([800, 1100, 1500 + breath]);
    expect(beatTimes(whole, false, null)[0]).toBe(readingTime(whole.beats[0], false));
    expect(beatTimes(stops, false, null)[0]).toBe(readingTime(stops.beats[0], false) + 700);
  });
  test("a click in the bar goes to the sentence that is said there", () => {
    expect(sentenceAfter(whole, [800, 1100, 1500], 1000)).toBe(0);
    expect(sentenceAfter(whole, [800, 1100, 1500], 2500)).toBe(2);
  });
  test("the code stays where it was until a beat has its own", () => {
    expect(codeAt(walk, { part: 0, beat: 0 })).toBeNull();
    expect(codeAt(walk, { part: 2, beat: 0 })).toEqual({ lines: inside.beats[0].code, own: true });
    expect(codeAt(walk, { part: 2, beat: 1 })).toEqual({ lines: inside.beats[0].code, own: false });
    expect(codeAt(walk, { part: 3, beat: 0 })).toEqual({ lines: inside.beats[0].code, own: false });
  });
  test("a time reads as minutes and seconds", () => {
    expect(clockText(65_400)).toBe("1:05");
  });
});

describe("the light in the code", () => {
  const text = walk.files["after/a.go"].split("\n");
  test("the word is found in its lines only", () => {
    expect(wordIn({ path: "after/a.go", from: 3, to: 4, word: "write" }, text)).toEqual({ line: 4, column: 2, length: 5 });
    expect(wordIn({ path: "after/a.go", from: 1, to: 3, word: "write" }, text)).toBeNull();
    expect(wordIn({ path: "after/a.go", from: 3, to: 99, word: "none" }, text)).toBeNull();
  });
  test("a tab is as wide as the next stop", () => {
    expect(widthTo("\twrite()", 2, 4)).toBe(4);
    expect(widthTo("ab\tc", 4, 4)).toBe(4);
  });
  test("a few lines stand without the indent that all of them have", () => {
    expect(excerpt({ path: "a", from: 2, to: 4 }, ["x", "\t\ta", "", "\t\t\tb"])).toEqual({ text: "a\n\n\tb", lines: { path: "a", from: 1, to: 3 } });
  });
});
