/** A walk through merged work, as the core gives it (internal/walk). */

export type BoxKind = "window" | "screen" | "program" | "part" | "file" | "list" | "queue";
export type Mark = "gone" | "broken" | "good" | "old" | "idea" | "on";

export interface WalkBox {
  id: string;
  name: string;
  kind: BoxKind;
  /** Its column and row, in the grid of the scene or of the box that holds it. */
  at: [number, number];
  in?: string;
  many?: number;
}

export interface WalkScene {
  id: string;
  name: string;
  boxes: WalkBox[];
  /** The code stands beside the stage. */
  beside: boolean;
}

export interface Move {
  do: "show" | "hide" | "wire" | "cut" | "send" | "put" | "set" | "mark" | "fill";
  what: string[];
  text?: string;
  lines?: string[];
  as?: Mark;
  n?: number;
  of?: number;
}

export interface WalkLines {
  path: string;
  from: number;
  to: number;
  word?: string;
  /** It shows under the picture, where no code stands beside it. */
  show?: boolean;
}

export interface Beat {
  say: string;
  at: string;
  do: Move[];
  code?: WalkLines;
  /** What the agent's own cursor presses at the end: a box, or the button "<box>.x" of a window. */
  touch?: string;
}

export interface WalkPart {
  scene: string;
  name: string;
  breaks: boolean;
  beats: Beat[];
}

export interface Walk {
  title: string;
  end: string;
  scenes: WalkScene[];
  parts: WalkPart[];
  files: Record<string, string>;
}

/** Merged work, by the commit that brought it in. */
export interface MergedWork {
  commit: string;
  title: string;
  branch?: string;
  when: string;
  files: number;
  added: number;
  removed: number;
}

/** A walk that was written, by the commit of its merge. */
export interface KeptWalk {
  commit: string;
  title: string;
  /** What the merge is called. */
  work: string;
  when: string;
}

export interface WalkState {
  work: MergedWork | null;
  state: "none" | "making" | "ready" | "failed";
  doing?: "reading" | "writing" | "hearing" | "correcting" | "saying";
  beats?: number;
  seconds?: number;
  error?: string;
  voices: string[];
}
