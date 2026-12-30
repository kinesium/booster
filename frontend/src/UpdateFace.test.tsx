import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { UpdateView } from "./core";
import { fellWords, updatedWord, updateWords } from "./update";
import { UpdatedFace, UpdateFace } from "./UpdateFace";
import { UpdateRows } from "./UpdateRows";

const nothing = () => {};
const page = "https://github.com/pier/booster/releases/tag/v0.4.2";
const view: UpdateView = { number: "0.4.1", looks: true, looking: false, follows: "release", new: { number: "0.4.2", page, left: false, byItself: true }, before: { number: "0.4.0" } };
const buttons = (html: string) => [...html.matchAll(/<button class="act[^"]*"[^>]*>([^<]*)</g)].map((m) => m[1]);
const face = (words = updateWords(view, null, 19)!, own = false) => renderToStaticMarkup(<UpdateFace words={words} own={own} onClick={nothing} onPage={nothing} onLeave={nothing} />);

describe("an update in the island", () => {
  test("has both versions with three sessions that rest between them, and its click", () => {
    const html = face(undefined, true);
    expect(html).toContain('role="dialog"');
    expect(html).toContain('data-lit="there"');
    expect(html.match(/class="session"/g)).toHaveLength(3);
    expect(html).toContain("0.4.1, this one");
    expect(html).toContain(`title="${page}">What is new`);
    expect(buttons(html)).toEqual(["Later", "Update now"]);
  });

  test("has the way to what is new also with no other line", () => expect(face({ ...updateWords(view, null, 0)!, why: [] })).toContain("What is new"));

  test("has the sessions on their way while it goes on, and takes no keys", () => {
    const html = face(updateWords(view, { way: "new" }, 19)!);
    expect(html.match(/class="session runs"/g)).toHaveLength(3);
    expect(html).not.toContain('role="dialog"');
    expect(buttons(html)).toEqual(["Close"]);
  });

  test("a version that fell is dim, with the reason", () => {
    const html = face(fellWords(view, { is: "fell", number: "0.4.2", why: "no files", at: "" }));
    expect(html).toContain('data-lit="here"');
    expect(html).toContain('<p class="why not">no files</p>');
    expect(buttons(html)).toEqual(["Close"]);
  });

  test("the word after it has no button but the way to what is new", () => {
    const html = renderToStaticMarkup(<UpdatedFace word={updatedWord({ ...view, page }, { is: "came", at: "" }, 19)} onPage={nothing} />);
    expect(html).toContain("<strong>booster is 0.4.1 now</strong>");
    expect(html).toContain("lucide-check");
    expect(html.match(/<button/g)).toHaveLength(1);
  });
});

test("Settings have a row for each version, and no click while one takes over", () => {
  const rows = (v: UpdateView) => renderToStaticMarkup(<UpdateRows view={v} now={new Date()} onDo={nothing} onPage={nothing} />);
  expect(rows(view).match(/data-version="\w+"/g)).toEqual(['data-version="this"', 'data-version="new"', 'data-version="before"']);
  expect(rows(view)).not.toContain("disabled");
  expect(rows({ ...view, goes: "new" }).match(/disabled=""/g)).toHaveLength(2);
  expect(rows({ looks: false, looking: false, follows: "release" })).not.toContain("<button");
});
