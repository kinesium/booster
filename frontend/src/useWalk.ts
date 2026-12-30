import { useCallback, useEffect, useRef, useState } from "react";
import type { Core } from "./core";
import type { Spot } from "./walk/tape";
import { chosenVoice } from "./walk/voice";
import type { KeptWalk, Walk, WalkState } from "./walk/walk";

/** A walk that plays. */
export interface Showing {
  commit: string;
  walk: Walk;
  voices: readonly string[];
  /** Where it was left; the view keeps it. */
  mark: Mark;
}

export interface Mark {
  spot: Spot;
  /** It plays as soon as it shows: a click started it. */
  plays: boolean;
}

export interface WalkUse {
  /** The last merged work of the checkout and its walk; null until the core said it. */
  state: WalkState | null;
  /** The walks through the repository's other merges, the newest merge first. */
  earlier: readonly KeptWalk[];
  showing: Showing | null;
  make(): void;
  stop(): void;
  play(commit: string): void;
  leave(): void;
}

/** How often the state is read: while an agent writes a walk, and else, for a merge that came. */
const whileMade = 1500;
const atRest = 60_000;

/** The walk of the last merged work of a checkout, and the earlier ones; they are read while watched says that they show. */
export function useWalk(core: Core, place: { project: string; dir: string } | null, watched: boolean, attempt: (what: Promise<unknown>) => void): WalkUse {
  const project = place?.project ?? "";
  const dir = place?.dir ?? "";
  const [known, setKnown] = useState<{ dir: string; state: WalkState } | null>(null);
  const [kept, setKept] = useState<{ dir: string; walks: readonly KeptWalk[] } | null>(null);
  const [showing, setShowing] = useState<(Showing & { dir: string }) | null>(null);
  const marks = useRef(new Map<string, Mark>());
  const state = known?.dir === dir ? known.state : null;
  const commit = state?.work?.commit ?? "";

  const read = useCallback(
    () =>
      core.walkState(project, dir).then(
        (next) => setKnown({ dir, state: next }),
        (e: unknown) => console.warn("the walk's state:", e), // the row stays as it is until the next look
      ),
    [core, project, dir],
  );
  const making = state?.state === "making";
  useEffect(() => {
    if (!watched || !dir) return;
    void read();
    const t = setInterval(() => void read(), making ? whileMade : atRest);
    return () => clearInterval(t);
  }, [watched, dir, making, read]);

  // The list changes when a walk was written, and when newer work takes the place of the last one.
  const isKnown = state !== null;
  const isReady = state?.state === "ready";
  useEffect(() => {
    if (!watched || !isKnown) return;
    let gone = false;
    core.walks(project, dir).then(
      (walks) => gone || setKept({ dir, walks }),
      (e: unknown) => console.warn("the earlier walks:", e),
    );
    return () => void (gone = true);
  }, [core, project, dir, watched, isKnown, commit, isReady]);

  const show = (commit: string, walk: Walk) => {
    const mark = { spot: marks.current.get(commit)?.spot ?? { part: 0, beat: 0 }, plays: true };
    marks.current.set(commit, mark);
    setShowing({ dir, commit, walk, voices: state?.voices ?? [], mark });
  };

  return {
    state,
    earlier: kept?.dir === dir ? kept.walks.filter((w) => w.commit !== commit) : [],
    showing: showing?.dir === dir ? showing : null,
    make: () => attempt(core.makeWalk(project, dir, commit, chosenVoice(state?.voices ?? [])).finally(read)),
    stop: () => attempt(core.stopWalk(commit).finally(read)),
    play: (of) => attempt(core.walk(of).then((walk) => show(of, walk))),
    leave: useCallback(() => setShowing(null), []),
  };
}
