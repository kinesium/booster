/** Where each box of a scene stands, and the way of an arrow between two of them. */

import type { Beat, WalkBox, WalkPart, WalkScene } from "./walk";
import { apply, baseOf, type Picture } from "./picture";

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Place extends Rect {
  /** How many lines it has room for. */
  rows: number;
  /** It holds other boxes. */
  holds: boolean;
}

export type Places = Record<string, Place>;

/** The most lines and the longest line that a box ever holds: it never changes its size. */
export type Needs = Record<string, { rows: number; chars: number }>;

export const clamp = (n: number, least: number, most: number): number => Math.max(least, Math.min(most, n));

const charWidth = 8.45;
const rowHeight = 22;
const mostRows = 7;

export function needsOf(scene: WalkScene, parts: readonly WalkPart[]): Needs {
  const needs: Needs = Object.fromEntries(scene.boxes.map((b) => [b.id, { rows: 0, chars: 0 }]));
  const look = (p: Picture) => {
    for (const [id, held] of Object.entries(p.boxes)) {
      needs[id].rows = Math.max(needs[id].rows, held.lines.length);
      needs[id].chars = Math.max(needs[id].chars, ...held.lines.map((l) => l.length));
    }
    return p;
  };
  const through = (p: Picture, beats: readonly Beat[]) => beats.forEach((b) => b.do.forEach((m) => (p = look(apply(p, m, scene)))));
  for (const part of parts) if (part.scene === scene.id) through(look(baseOf(scene, parts, part)), part.beats);
  return needs;
}

const leastWidth: Record<WalkBox["kind"], number> = { window: 280, screen: 240, program: 140, part: 120, file: 190, list: 190, queue: 260 };

function sizeOf(b: WalkBox, need: Needs[string]) {
  const name = b.name.length * 9.4 + 34 + (b.kind === "program" ? 19 : 0) + (b.many ? 56 : 0) + (b.kind === "window" ? 40 : 0);
  const rows = Math.min(mostRows, Math.max(need.rows, b.kind === "window" || b.kind === "screen" ? 4 : 0));
  const w = Math.round(clamp(Math.max(name, need.chars * charWidth + 32), leastWidth[b.kind], 400));
  const h = b.kind === "queue" ? 96 : rows > 0 ? (b.kind === "window" ? 46 : 42) + rows * rowHeight + 12 : 58;
  return { w, h, rows };
}

interface Grid {
  w: number;
  h: number;
  put(x: number, y: number): void;
}

/** The places of the boxes that show; one that holds others has a grid of its own. */
export function placesOf(scene: WalkScene, picture: Picture, needs: Needs): Places {
  const on = scene.boxes.filter((b) => picture.boxes[b.id]?.on);
  const places: Places = {};
  const gridOf = (holder: string | undefined): Grid => {
    const [gapX, gapY] = holder ? [84, 60] : [132, 92];
    const cells = on
      .filter((b) => (b.in || undefined) === holder)
      .map((b) => {
        const inner = on.some((o) => o.in === b.id) ? gridOf(b.id) : null;
        const own = sizeOf(b, needs[b.id]);
        return { b, inner, rows: own.rows, w: inner ? Math.max(inner.w + 52, b.name.length * 9.4 + 60) : own.w, h: inner ? inner.h + 78 : own.h };
      });
    const along = (axis: 0 | 1, size: "w" | "h", gap: number) => {
      const most = new Map<number, number>();
      for (const c of cells) most.set(c.b.at[axis], Math.max(most.get(c.b.at[axis]) ?? 0, c[size]));
      const start = new Map<number, number>();
      let at = 0;
      for (const k of [...most.keys()].sort((a, b) => a - b)) {
        start.set(k, at);
        at += most.get(k)! + gap;
      }
      return { whole: Math.max(0, at - gap), middle: (k: number, own: number) => start.get(k)! + (most.get(k)! - own) / 2 };
    };
    const columns = along(0, "w", gapX);
    const rows = along(1, "h", gapY);
    return {
      w: columns.whole,
      h: rows.whole,
      put(x, y) {
        for (const c of cells) {
          const at = { x: x + columns.middle(c.b.at[0], c.w), y: y + rows.middle(c.b.at[1], c.h) };
          places[c.b.id] = { ...at, w: c.w, h: c.h, rows: c.rows, holds: c.inner !== null };
          c.inner?.put(at.x + (c.w - c.inner.w) / 2, at.y + 50);
        }
      },
    };
  };
  gridOf(undefined).put(0, 0);
  return places;
}

/** The way of an arrow: from side to side, else from foot to head. shift moves it beside the one that comes back. */
export function wayBetween(a: Rect, b: Rect, shift = 0): string {
  const gapX = Math.max(b.x - a.x - a.w, a.x - b.x - b.w);
  const gapY = Math.max(b.y - a.y - a.h, a.y - b.y - b.h);
  if (gapX >= gapY) {
    const right = b.x > a.x;
    const [x1, x2] = [right ? a.x + a.w : a.x, right ? b.x : b.x + b.w];
    const across = (r: Rect, o: Rect) => (r.h > o.h ? clamp(o.y + o.h / 2, r.y + 14, r.y + r.h - 14) : r.y + r.h / 2) + shift;
    const [y1, y2, m] = [across(a, b), across(b, a), (x2 - x1) / 2];
    return `M${x1} ${y1} C${x1 + m} ${y1} ${x2 - m} ${y2} ${x2} ${y2}`;
  }
  const down = b.y > a.y;
  const [y1, y2] = [down ? a.y + a.h : a.y, down ? b.y : b.y + b.h];
  const across = (r: Rect, o: Rect) => (r.w > o.w ? clamp(o.x + o.w / 2, r.x + 18, r.x + r.w - 18) : r.x + r.w / 2) + shift;
  const [x1, x2, m] = [across(a, b), across(b, a), (y2 - y1) / 2];
  return `M${x1} ${y1} C${x1} ${y1 + m} ${x2} ${y2 - m} ${x2} ${y2}`;
}

const overlap = (a: Rect, b: Rect): number => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));

/** A place for the tip of the pointer, with the side to which its line goes. */
export interface Tip {
  x: number;
  y: number;
  right: boolean;
  down: boolean;
}

/** What the pointer's line is not to cover, and how much that matters. */
export interface Block extends Rect {
  weight: number;
}

/** The best of the tips: its line stays in the room, covers little and is not moved far for that. The first ones win where two are alike. */
export function bestTip(tips: readonly Tip[], size: { w: number; h: number }, blocks: readonly Block[], room: Rect): { tip: Tip; line: Rect } {
  const all = tips.map((tip, i) => {
    const free = { x: tip.right ? tip.x + 20 : tip.x - 20 - size.w, y: tip.down ? tip.y + 24 : tip.y - 24 - size.h };
    const line = { x: clamp(free.x, room.x, Math.max(room.x, room.x + room.w - size.w)), y: clamp(free.y, room.y, Math.max(room.y, room.y + room.h - size.h)), ...size };
    const moved = Math.abs(line.x - free.x) + Math.abs(line.y - free.y) * 4;
    const onTip = overlap(line, { x: tip.x - 16, y: tip.y - 16, w: 32, h: 32 }) * 40;
    return { tip, line, cost: moved * 30 + onTip + blocks.reduce((n, b) => n + overlap(line, b) * b.weight, 0) + i * 60 };
  });
  const { tip, line } = all.reduce((best, one) => (one.cost < best.cost ? one : best));
  return { tip, line };
}
