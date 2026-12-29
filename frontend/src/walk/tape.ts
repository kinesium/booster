/** The walk as one tape: its sentences, how long each beat stays, and the way from one place to another. */

import type { Beat, Move, Walk, WalkLines, WalkPart } from "./walk";

/** A beat of a part. */
export interface Spot {
  part: number;
  beat: number;
}

export const sameSpot = (a: Spot, b: Spot): boolean => a.part === b.part && a.beat === b.beat;

const endsSentence = (b: Beat): boolean => /[.?!…][”"')]*$/.test(b.say.trim());

/** The beat with which the sentence begins that is said at this one: a sentence can run over several. */
export function sentenceOf(beats: readonly Beat[], beat: number): number {
  let i = beat;
  while (i > 0 && !endsSentence(beats[i - 1])) i--;
  return i;
}

/** The whole sentence that is said at a beat. */
export function sentenceText(beats: readonly Beat[], beat: number): string {
  const said: string[] = [];
  for (let i = sentenceOf(beats, beat); i < beats.length; i++) {
    said.push(beats[i].say.trim());
    if (i >= beat && endsSentence(beats[i])) break;
  }
  return said.join(" ");
}

/** The beat after this one, null after the last. */
export function after(parts: readonly WalkPart[], { part, beat }: Spot): Spot | null {
  if (beat + 1 < parts[part].beats.length) return { part, beat: beat + 1 };
  return part + 1 < parts.length ? { part: part + 1, beat: 0 } : null;
}

/** The next sentence, null after the last one. */
export function nextSentence(parts: readonly WalkPart[], at: Spot): Spot | null {
  const { beats } = parts[at.part];
  let i = at.beat;
  while (i < beats.length - 1 && !endsSentence(beats[i])) i++;
  return after(parts, { part: at.part, beat: i });
}

/** The sentence before; the same one again when it has been said for a while. */
export function sentenceBefore(parts: readonly WalkPart[], at: Spot, saidFor: number): Spot {
  const begin = sentenceOf(parts[at.part].beats, at.beat);
  if (at.beat > begin || saidFor > 1500 || (begin === 0 && at.part === 0)) return { part: at.part, beat: begin };
  if (begin > 0) return { part: at.part, beat: sentenceOf(parts[at.part].beats, begin - 1) };
  const { beats } = parts[at.part - 1];
  return { part: at.part - 1, beat: sentenceOf(beats, beats.length - 1) };
}

const moveTimes: Record<Move["do"], (m: Move) => number> = {
  send: (m) => (m.what.length - 1) * 850,
  fill: () => 1100,
  put: (m) => Math.max(1, m.lines?.length ?? 1) * 190,
  show: () => 260,
  mark: () => 260,
  hide: () => 260,
  set: () => 60,
  wire: () => 60,
  cut: () => 60,
};

/** How long the moves of a beat take, in ms. */
export const movesTake = (b: Beat): number => b.do.reduce((n, m) => n + moveTimes[m.do](m), 0);

/** How long a beat stays with no voice: until what moves has moved, and until one has read it and its lines of code. */
export function readingTime(b: Beat, beside: boolean): number {
  const code = beside && b.code ? Math.min(2400, 500 + 250 * (b.code.to - b.code.from + 1)) : 0;
  return Math.max(movesTake(b) + 1380, 1000 + b.say.trim().split(/\s+/).length * 330 + code) + (b.touch ? 900 : 0);
}

/** How long a voice takes for a character, about, in ms. */
const perCharacter = 52;

/** The breath between two parts, in ms. */
export const breath = 260;

/** How long each beat of a part stays: by its sound, by a guess until that is there, or by reading. */
export function beatTimes(part: WalkPart, beside: boolean, voice: { begins: readonly number[] } | "coming" | null): number[] {
  return part.beats.map((b, i) => {
    if (voice === null) return readingTime(b, beside) + (i === 0 && part.breaks ? 700 : 0);
    if (voice === "coming") return b.say.length * perCharacter;
    return voice.begins[i + 1] - voice.begins[i] + (i === part.beats.length - 1 ? breath : 0);
  });
}

export const sum = (list: readonly number[]): number => list.reduce((n, x) => n + x, 0);

/** The sentence that is said after so many ms of a part. */
export function sentenceAfter(part: WalkPart, times: readonly number[], ms: number): number {
  let beat = 0;
  for (let left = ms; beat < part.beats.length - 1 && left > times[beat]; beat++) left -= times[beat];
  return sentenceOf(part.beats, beat);
}

/** The code that stands beside the stage at a spot: the beat's own, else the last one before it in the scene. */
export function codeAt(walk: Walk, { part, beat }: Spot): { lines: WalkLines; own: boolean } | null {
  const here = walk.parts[part];
  const own = here.beats[beat].code;
  if (own) return { lines: own, own: true };
  const last = (beats: readonly Beat[]) => beats.reduce<WalkLines | undefined>((had, b) => b.code ?? had, undefined);
  const main = walk.parts.find((p) => p.scene === here.scene && !p.breaks);
  const lines = last(here.beats.slice(0, beat)) ?? (here.breaks && main ? last(main.beats) : undefined);
  return lines ? { lines, own: false } : null;
}

export const clockText = (ms: number): string => `${Math.floor(ms / 60000)}:${String(Math.floor(ms / 1000) % 60).padStart(2, "0")}`;
