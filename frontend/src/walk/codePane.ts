/** The code of a walk as its player sees it; editor/WalkCode.ts draws it with Monaco. */

import type { WalkLines } from "./walk";

/** Where the light is in the pane: the end of the word or of the last line, that line, and all the lit lines. */
export interface Lit {
  x: number;
  top: number;
  bottom: number;
  lines: { top: number; bottom: number };
}

export interface CodePane {
  /** Shows a file with the light on those lines; without own, they are only the place where it stands. */
  show(lines: WalkLines, text: string, own: boolean, quick: boolean): Lit | null;
  dispose(): void;
}

/** The first line that has the words, with the column at which they begin, from 1. */
export function wordIn(lines: WalkLines, text: readonly string[]): { line: number; column: number; length: number } | null {
  if (!lines.word) return null;
  for (let line = lines.from; line <= Math.min(lines.to, text.length); line++) {
    const at = text[line - 1].indexOf(lines.word);
    if (at >= 0) return { line, column: at + 1, length: lines.word.length };
  }
  return null;
}

/** How many characters wide a line is up to a column, with its tabs. */
export function widthTo(line: string, column: number, tabSize: number): number {
  let width = 0;
  for (const c of line.slice(0, column - 1)) width += c === "\t" ? tabSize - (width % tabSize) : 1;
  return width;
}

/** A few lines of a file as a text of their own, without the indent that all of them have. */
export function excerpt(lines: WalkLines, text: readonly string[]): { text: string; lines: WalkLines } {
  const taken = text.slice(lines.from - 1, lines.to);
  const indents = taken.filter((l) => l.trim()).map((l) => l.length - l.trimStart().length);
  const indent = indents.length > 0 ? Math.min(...indents) : 0;
  return { text: taken.map((l) => l.slice(indent)).join("\n"), lines: { ...lines, from: 1, to: taken.length } };
}
