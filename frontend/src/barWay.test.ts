import { describe, expect, test } from "vitest";
import { findWords } from "./barWay";

const screen = (...rows: string[]) => ["✻ Claude Code", "", ...rows, "", "────────", "❯ ", "────────"];

describe("findWords", () => {
  test("finds the line of the first prompt, without the sign before it", () => {
    expect(findWords(screen("❯ Why does bread go dry?      ", "", "⏺ It loses its water."), "Why does bread go dry?")).toEqual({ row: 2, column: 2, rows: 1, width: 22 });
  });
  test("goes on over the rows that the terminal broke them into", () => {
    expect(findWords(screen("❯ How do I keep the bread from", "  going dry in a warm kitchen?", "⏺ In a box."), "How do I keep the bread from going dry in a warm kitchen?")).toEqual({ row: 2, column: 2, rows: 2, width: 28 });
  });
  test("goes on over the lines that the Operator wrote", () => {
    expect(findWords(screen("❯ Two things:", "  the fan", "  the heating", "✻ Thinking…"), "Two things:\nthe fan\nthe heating")).toMatchObject({ row: 2, rows: 3 });
  });
  test("takes the last place where they stand", () => {
    expect(findWords(["Why does bread go dry?", "❯ Why does bread go dry?"], "Why does bread go dry?")?.row).toBe(1);
  });
  test("finds nothing before the program has drawn them, or where only their first word stands", () => {
    expect(findWords(screen(), "Why does bread go dry?")).toBeNull();
    expect(findWords(screen("Why not?"), "Why does bread go dry?")).toBeNull();
  });
});
