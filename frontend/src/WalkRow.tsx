import { Play, RotateCw, Square } from "lucide-react";
import { useNow } from "./clock";
import { ago, ageOf } from "./tree";
import type { WalkUse } from "./useWalk";
import type { WalkState } from "./walk/walk";

/** The last merged work, at the foot of the Changes view, with the walk through it. */
export function WalkRow({ walk }: { walk: WalkUse }) {
  const now = useNow(60_000);
  const { state } = walk;
  if (!state?.work) return null;
  const { work } = state;
  const isShowing = walk.showing?.commit === work.commit;
  return (
    <section className="walk-row" aria-label="The last merged work">
      <p className="walk-work" title={work.branch ? `${work.title}\n${work.branch}` : work.title}>
        <span className="when">Merged {ago(work.when, now)}</span>
        <strong>{work.title}</strong>
      </p>
      {state.state === "ready" ? (
        <button className={isShowing ? "btn sm" : "btn primary sm"} type="button" onClick={() => walk.play(work.commit)}>
          <Play />
          {isShowing ? "Go on with the walk" : "Walk me through it"}
        </button>
      ) : state.state === "making" ? (
        <div className="walk-making" role="status">
          <span>{doingText(state)}</span>
          <button className="btn sm" type="button" onClick={walk.stop}>
            <Square />
            Stop
          </button>
        </div>
      ) : (
        <>
          {state.state === "failed" && <p className="walk-fault">The walk was not written: {state.error}</p>}
          <button className="btn sm" type="button" title="An agent reads the change and writes a walk through it; it changes nothing" onClick={walk.make}>
            {state.state === "failed" ? <RotateCw /> : <Play />}
            {state.state === "failed" ? "Try again" : "Prepare a walk"}
            {state.state === "none" && <span className="takes">about 3 min</span>}
          </button>
        </>
      )}
    </section>
  );
}

/** The walks through the repository's other merges: a click plays one again. */
export function EarlierWalks({ walk }: { walk: Pick<WalkUse, "earlier" | "showing" | "play"> }) {
  const now = useNow(60_000);
  if (walk.earlier.length === 0) return null;
  return (
    <section className="earlier-walks" aria-label="Earlier walks">
      <h3>Earlier walks</h3>
      <ul>
        {walk.earlier.map(({ commit, title, work, when }) => (
          <li key={commit}>
            <button className="row" type="button" aria-current={commit === walk.showing?.commit} title={`${title}\nThrough: ${work}\nMerged ${ago(when, now)}`} onClick={() => walk.play(commit)}>
              <span className="name">{title}</span>
              <span className="end">{ageOf(when, now)}</span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

export function doingText({ doing, beats }: Pick<WalkState, "doing" | "beats">): string {
  switch (doing) {
    case "writing":
      return `An agent writes the walk: ${beats} ${beats === 1 ? "beat" : "beats"}`;
    case "hearing":
      return "It hears the walk once as a stranger";
    case "correcting":
      return "It corrects what a check found";
    case "saying":
      return "The voice gets ready";
    default:
      return "An agent reads the change";
  }
}
