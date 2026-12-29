/** The way of the prompt bar into the terminal: where its words stand there, and the movement. No React. */

import { isCalm } from "./motion";

/** Where words stand on a screen, in its cells. */
export interface Found {
  row: number;
  column: number;
  rows: number;
  /** How many characters the first row has of them. */
  width: number;
}

const enough = 24;
const bare = (text: string) => text.replace(/\s+/g, "");

/** The rows of a screen that hold the words, the last ones when they stand there twice; null when they do not. */
export function findWords(screen: readonly string[], words: string): Found | null {
  const start = words.trim().split("\n")[0].trim();
  for (let row = screen.length - 1; row >= 0; row--) {
    const text = screen[row];
    const head = longestStart(text, start);
    const column = text.indexOf(head);
    if (head.length < Math.min(enough, start.length) || column < 0) continue;
    const width = text.trimEnd().length - column;
    let rest = bare(words).slice(bare(text.slice(column)).length);
    let rows = 1;
    while (rest && row + rows < screen.length) {
      const next = bare(screen[row + rows]);
      if (!next || !rest.startsWith(next)) break;
      rest = rest.slice(next.length);
      rows++;
    }
    return { row, column, rows, width };
  }
  return null;
}

/** The longest start of the words that the text has. */
function longestStart(text: string, words: string): string {
  let end = 0;
  const at = text.indexOf(words.slice(0, Math.min(enough, words.length)));
  if (at < 0) return "";
  while (end < words.length && text[at + end] === words[end]) end++;
  return words.slice(0, end);
}

export interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

/** Where the words stand in the window, and on how many rows. */
export interface Line extends Box {
  rows: number;
}

const glide = "cubic-bezier(0.22, 1, 0.36, 1)";
const goes = 620;

/**
 * Brings the bar into the terminal: its ground shrinks to the line of the
 * words, which go along, and the terminal comes up round them. With no line to
 * go to, or with no movement wanted, the terminal only comes up. It ends when
 * all of it stands still. The caller then takes the bar away, and after that
 * calls what it got, which leaves the terminal to the styles again.
 */
export async function intoTerminal(bar: HTMLElement, terminal: HTMLElement, line: Line | null): Promise<() => void> {
  if (isCalm()) return () => {};
  const all: Animation[] = [];
  const move = (el: Element | null, frames: Keyframe[], options: KeyframeAnimationOptions) => el && all.push(el.animate(frames, { fill: "both", easing: "linear", ...options }));
  const fade = [{ opacity: 1 }, { opacity: 0 }];
  const ground = bar.querySelector<HTMLElement>(".begin")!;
  const words = bar.querySelector<HTMLElement>(".words");
  const home = bar.getBoundingClientRect();
  if (line && words) {
    const from = ground.getBoundingClientRect();
    const said = words.getBoundingClientRect();
    const box = (r: Box) => ({ left: `${r.x - home.x}px`, top: `${r.y - home.y}px`, width: `${r.width}px`, height: `${r.height}px` });
    const shrinks = document.createElement("i");
    shrinks.className = "bar-ground";
    bar.prepend(shrinks);
    bar.classList.add("goes");
    const high = parseFloat(getComputedStyle(words).lineHeight);
    const isOneLine = line.rows === 1 && said.height < 2 * high;
    const row = line.height / line.rows;
    const size = isOneLine ? line.width / said.width : row / high;
    const down = (row - high * size) / 2;
    move(shrinks, [{ ...box(from), borderRadius: "18px" }, { ...box(line), borderRadius: "2px" }], { duration: goes, easing: glide });
    move(shrinks, fade, { duration: 120, delay: 540 });
    move(words, [{ transform: "none" }, { transform: `translate(${line.x - said.x}px, ${line.y + down - said.y}px) scale(${size})` }], { duration: goes, easing: glide });
    move(words, fade, { duration: 160, delay: 420 });
    for (const part of [".with", ".under"]) move(bar.querySelector(part), fade, { duration: 160 });
    move(terminal, [{ opacity: 0 }, { opacity: 1 }], { duration: 240, delay: 300 });
  } else {
    move(bar, fade, { duration: 160 });
    move(terminal, [{ opacity: 0 }, { opacity: 1 }], { duration: 240 });
  }
  await Promise.allSettled(all.map((a) => a.finished));
  return () => all.forEach((a) => a.cancel());
}
