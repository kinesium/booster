import { beforeEach, describe, expect, test } from "vitest";
import { FieldKeys } from "./fieldKeys";

let keys: FieldKeys;
let focused: string;
let caret: number;

const field = (name: string, value = "") =>
  ({
    value,
    focus() {
      focused = name;
      keys.went(this as unknown as HTMLTextAreaElement);
    },
    setSelectionRange: (at: number) => (caret = at),
  }) as unknown as HTMLTextAreaElement;
const sheetOf = (...fields: HTMLTextAreaElement[]) => ({ contains: (el: HTMLTextAreaElement) => fields.includes(el) }) as unknown as HTMLElement;

beforeEach(() => {
  keys = new FieldKeys();
  focused = "";
  caret = -1;
});

describe("the fields of the open card", () => {
  test("the first one takes the keys at its end when the form opens", () => {
    keys.begin(field("title", "Tides"));
    expect([focused, caret]).toEqual(["title", 5]);
  });

  test("a redraw leaves the keys and the caret where the Operator writes", () => {
    const title = field("title", "Tides");
    keys.begin(title);
    field("words").focus();
    caret = 2;
    keys.begin(null);
    keys.begin(title);
    expect([focused, caret]).toEqual(["words", 2]);
  });

  test("a form that opens again begins again", () => {
    keys.begin(field("title"));
    keys.begin(null);
    keys.begin(field("title of the next form"));
    expect(focused).toBe("title of the next form");
  });

  test("the sheet gives the keys back to the field that had them last, while that is there", () => {
    const [title, words] = [field("title"), field("words")];
    expect(keys.lastIn(sheetOf(title, words))).toBeNull();
    keys.begin(title);
    words.focus();
    expect(keys.lastIn(sheetOf(title, words))).toBe(words);
    expect(keys.lastIn(sheetOf())).toBeNull();
    expect(keys.lastIn(null)).toBeNull();
  });
});
