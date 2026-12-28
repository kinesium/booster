import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test, vi } from "vitest";
import type { SyncWords } from "./sync";
import { SyncFace } from "./SyncFace";
import { SyncSign, type SyncAtRest } from "./SyncSign";

const nothing = () => {};
const held = [
  { project: "github.com/pier/harbor", path: "/p/harbor.worktrees/night", branch: "feat/night", reason: "a merge is not finished there" },
  { project: "github.com/pier/boats", path: "/p/boats", reason: "the secret scan stopped it: a.ts:4 (github)" },
];
const asks: SyncWords = { stop: "here", knot: "up", light: "waits", title: "Update it?", why: "It is too old.", click: "update", stays: "ask" };
const face = (words: Partial<SyncWords>, more: Partial<Parameters<typeof SyncFace>[0]> = {}) =>
  renderToStaticMarkup(<SyncFace words={{ ...asks, ...words }} there="macbook" own={false} placeOf={() => ({})} titleOf={() => undefined} onClick={nothing} onLeave={nothing} {...more} />);
const buttons = (html: string) => [...html.matchAll(/<button class="act[^"]*"[^>]*>([^<]*)</g)].map((m) => m[1]);

describe("the sync in the island", () => {
  test("offers one click, and does nothing by itself", () => {
    const onClick = vi.fn();
    expect(buttons(face({}, { onClick }))).toEqual(["Later", "Update kalfa"]);
    expect(buttons(face({ click: "join" }))).toEqual(["Later", "Join them"]);
    expect(buttons(face({ click: "settings" }))).toEqual(["Later", "Look at them"]);
    expect(onClick).not.toHaveBeenCalled();
  });

  test("has a way out as long as it does not go by itself", () => {
    expect(buttons(face({ click: undefined }))).toEqual(["Later"]);
    expect(buttons(face({ click: undefined, light: "works", stays: undefined }))).toEqual(["Close"]);
    expect(buttons(face({ click: undefined, light: "done", stays: "word" }))).toEqual([]);
  });

  test("has the keys only where the Operator opened it, and then Esc is the way out", () => {
    expect(face({})).not.toContain('role="dialog"');
    const own = face({ click: undefined, light: "rests", stays: undefined }, { own: true });
    expect(own).toContain('role="dialog"');
    expect(buttons(own)).toEqual([]);
    expect(buttons(face({}, { own: true }))).toEqual(["Later", "Update kalfa"]);
  });

  test("shows where the light stops, and what went wrong in red", () => {
    expect(face({})).toContain('data-stop="here"');
    expect(face({})).toContain("lucide-arrow-up");
    expect(face({ stop: "middle", knot: "texts" })).toContain("lucide-files");
    expect(face({ stop: "all", knot: undefined })).not.toContain('class="knot"');
    expect(face({ isFault: true, why: "It is on the branch night." })).toContain('<p class="why not">It is on the branch night.</p>');
  });

  test("names three texts and counts the others", () => {
    const html = face({ files: ["a.md", "b.md", "c.md", "d.md", "e.md"] });
    expect(html.match(/<code>/g)).toHaveLength(3);
    expect(html).toContain("and 2 more");
  });

  test("a card has its title, with the file on the pointer, and any other text its file", () => {
    const [note, task] = ["projects/github.com/pier/harbor/notes/bell.json", "projects/github.com/pier/harbor/tasks/night.md"];
    const html = face({ files: [note, task] }, { titleOf: (file) => (file === note ? "The bell rings too early" : undefined) });
    expect(html).toContain('<span class="text" title="harbor/notes/bell.json">The bell rings too early</span><code>harbor/tasks/night.md</code>');
  });

  test("has what ssh said only on the pointer", () => {
    expect(face({ why: "The remote does not answer.", raw: "ssh: connect to host" })).toContain('<p class="why" title="ssh: connect to host">The remote does not answer.</p>');
  });

  test("lists the checkouts whose code stays here, with the way to those that booster has", () => {
    const html = face({ click: undefined, light: "rests", held }, { own: true, placeOf: (code) => (code === held[0] ? { project: "harbor", onGo: nothing } : {}) });
    const rows = [...html.matchAll(/<button type="button" tabindex="-1" class="row" aria-current="(\w+)" aria-disabled="(\w+)"/gi)].map((m) => m.slice(1));
    expect(rows).toEqual([["true", "false"], ["false", "true"]]);
    expect(html).toContain('<span class="name">feat/night</span><span class="end">a merge is not finished there</span>');
    expect(html).toContain('<span class="name">boats</span>'); // on no branch it has the name of its folder
  });
});

describe("the sign beside the island", () => {
  const sign = (s: Partial<SyncAtRest["sign"]>) => renderToStaticMarkup(<SyncSign sign={{ there: "lit", thread: "whole", held: 0, work: false, ...s }} tip="In step with macbook" onOpen={nothing} />);

  test("is two lights on a thread, and says the rest on the pointer", () => {
    expect(sign({})).toContain('title="In step with macbook"');
    expect(sign({}).match(/class="pearl"/g)).toHaveLength(2);
    expect(sign({})).not.toMatch(/class="(knot|light|count|ring)/);
  });

  test("has a light on its way, dots or a cut with amber", () => {
    expect(sign({ thread: "light" })).toContain('class="light"');
    expect(sign({ thread: "dots", there: "dark" })).toMatch(/class="arm dots".*class="ring dark"/);
    expect(sign({ thread: "cut", there: "dim" })).toContain('class="knot"');
    expect(sign({ there: "old" })).toContain('class="ring old"');
  });

  test("has the other light in blue while work there can go on here, and its ring too", () => {
    expect(sign({})).not.toContain('class="work"');
    expect(sign({ work: true })).toMatch(/class="work"[^>]*><\/circle><circle class="pearl"/);
    expect(sign({ work: true }).match(/class="pearl"/g)).toHaveLength(2);
    expect(sign({ work: true, there: "old" })).toMatch(/class="work"[^>]*><\/circle><circle class="ring old"/);
    expect(sign({ work: true, there: "dark", thread: "dots" })).toMatch(/class="work"[^>]*><\/circle><circle class="ring dark"/);
  });

  test("has a number in place of this machine's light", () => {
    expect(sign({ held: 2 })).toMatch(/class="number"[^>]*>2</);
    expect(sign({ held: 2 }).match(/class="pearl"/g)).toHaveLength(1);
    expect(sign({ held: 12 })).toContain('class="number small"');
  });
});
