/** What the stage holds after some moves, with no page. */

import type { Beat, Mark, Move, WalkPart, WalkScene } from "./walk";

export interface Held {
  on: boolean;
  mark: Mark;
  lines: readonly string[];
  fill: readonly [number, number] | null;
}

export interface Picture {
  boxes: Readonly<Record<string, Held>>;
  /** The arrows that stand, as "from>to". */
  wires: readonly string[];
}

export const wireOf = (from: string, to: string): string => `${from}>${to}`;

export function begin(scene: WalkScene): Picture {
  return { boxes: Object.fromEntries(scene.boxes.map((b) => [b.id, { on: false, mark: "on", lines: [], fill: null }])), wires: [] };
}

/** The boxes that a move shows or hides: one that holds others comes with them and takes them along. */
function reached(scene: WalkScene, what: readonly string[], inward: boolean): Set<string> {
  const all = new Set<string>();
  const add = (id: string | undefined) => {
    if (!id || all.has(id)) return;
    all.add(id);
    if (inward) scene.boxes.filter((b) => b.in === id).forEach((b) => add(b.id));
    else add(scene.boxes.find((b) => b.id === id)?.in);
  };
  what.forEach(add);
  return all;
}

export function apply(p: Picture, m: Move, scene: WalkScene): Picture {
  const change = (ids: Iterable<string>, f: (h: Held) => Partial<Held>): Picture => {
    const boxes = { ...p.boxes };
    for (const id of ids) if (boxes[id]) boxes[id] = { ...boxes[id], ...f(boxes[id]) };
    return { ...p, boxes };
  };
  const wire = m.what.join(">");
  switch (m.do) {
    case "show":
      return change(reached(scene, m.what, false), () => ({ on: true }));
    case "hide":
      return change(reached(scene, m.what, true), () => ({ on: false }));
    case "wire":
      return p.wires.includes(wire) ? p : { ...p, wires: [...p.wires, wire] };
    case "cut":
      return { ...p, wires: p.wires.filter((w) => w !== wire) };
    case "put":
      return change(m.what, (h) => ({ lines: [...h.lines, ...(m.lines ?? [])] }));
    case "set":
      return change(m.what, () => ({ lines: m.lines ?? [] }));
    case "mark":
      return change(m.what, () => ({ mark: m.as ?? "on" }));
    case "fill":
      return change(m.what, () => ({ fill: [m.n ?? 0, m.of ?? 1] }));
    case "send":
      return p;
  }
}

export const fold = (p: Picture, beats: readonly Beat[], scene: WalkScene): Picture => beats.reduce((s, b) => b.do.reduce((t, m) => apply(t, m, scene), s), p);

/** The stage from which a part starts: empty, or as the first part of its scene leaves it. */
export function baseOf(scene: WalkScene, parts: readonly WalkPart[], part: WalkPart): Picture {
  const main = parts.find((p) => p.scene === scene.id && !p.breaks);
  return part.breaks && main ? fold(begin(scene), main.beats, scene) : begin(scene);
}
