import { Play, RotateCw, Square } from "lucide-react";
import { useNow } from "./clock";
import { ago } from "./tree";
import type { WalkUse } from "./useWalk";
import type { WalkState } from "./walk/walk";

/** The last merged work, at the foot of the Changes view, with the walk through it. */
export function WalkRow({ walk }: { walk: WalkUse }) {
  const now = useNow(60_000);
  const { state } = walk;
  if (!state?.work) return null;
  const { work } = state;
  return (
    <section className="walk-row" aria-label="The last merged work">
      <p className="walk-work" title={work.branch ? `${work.title}\n${work.branch}` : work.title}>
        <span className="when">Merged {ago(work.when, now)}</span>
        <strong>{work.title}</strong>
      </p>
      {state.state === "ready" ? (
        <button className={walk.showing ? "btn sm" : "btn primary sm"} type="button" onClick={walk.play}>
          <Play />
          {walk.showing ? "Go on with the walk" : "Walk me through it"}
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
