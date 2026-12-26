import { ChevronRight, TriangleAlert } from "lucide-react";
import type { CSSProperties } from "react";
import { keepFocus } from "./input";
import type { SyncLine } from "./sync";
import { clicks, knots, lights } from "./SyncFace";

interface Props {
  line: SyncLine;
  /** The way out above the list, or from its foot to all that there is to say of the sync. */
  onClick(): void;
}

/** The sync in one line of the list of the other machine's work: above it with the way out, or at its foot with the way to the rest. */
export function SyncLineOf({ line: { text, more, above, light, knot, click }, onClick }: Props) {
  if (!above)
    return (
      <button className="sync-line" type="button" tabIndex={-1} title={more} onMouseDown={keepFocus} onClick={onClick}>
        {light === "works" && <span className="state working" />}
        <b>{text}</b>
        <span className="more">{more}</span>
        <ChevronRight />
      </button>
    );
  const Knot = knot ? knots[knot] : TriangleAlert;
  return (
    <div className="shut" role="alert" style={{ "--of-line": lights[light] } as CSSProperties} onMouseDown={keepFocus}>
      <i className="knot">
        <Knot />
      </i>
      <p title={more}>{text}</p>
      {click && (
        <button className="act first" type="button" tabIndex={-1} onClick={onClick}>
          {click === "look" ? "Look at it" : clicks[click]}
        </button>
      )}
    </div>
  );
}
