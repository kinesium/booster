import { useEffect, useState, type CSSProperties } from "react";
import type { Sign } from "./sync";

export interface SyncAtRest {
  sign: Sign;
  tip: string;
  /** Opens what there is to say of the sync, in the island. */
  onOpen(): void;
}

/** The thread from this machine, low at the left, to the other one. The dots begin and end off the two lights. */
const whole = "M7 12.5C18 12.5 26 5.5 37 5.5";
const dots = "M12 12.2C20 11 27 5.5 34 5.5";
/** How long the light takes there and back, in ms. */
const wayTakes = 2200;

/**
 * How the Operator's machines stand to each other, in one small sign beside
 * the island: two lights on a thread, in the manner of the arms of booster's
 * jellyfish. While a sync runs a light goes along the thread. Amber on it asks
 * for the Operator, and a number at this machine counts the checkouts whose
 * code stays here. The other light is blue while work of that machine can go on
 * here.
 */
export function SyncSign({ sign: { there, thread, held, work }, tip, onOpen }: SyncAtRest) {
  const isCut = thread === "cut";
  const runs = useWholeWays(thread === "light") && !isCut;
  const dim = isCut || there === "dim" ? "pearl dim" : "pearl";
  const isOut = there === "old" || there === "dark";
  return (
    <button className="sync-sign" type="button" title={tip} style={{ "--way": `path("${whole}")`, "--way-takes": `${wayTakes}ms` } as CSSProperties} onClick={onOpen}>
      <svg width="44" height="18" viewBox="0 0 44 18" aria-hidden="true">
        <defs>
          <radialGradient id="sync-pearl" cx=".36" cy=".3" r=".8">
            <stop offset="0" stopColor="#fff" />
            <stop offset=".45" stopColor="#cdd9df" />
            <stop offset="1" stopColor="#6f8691" />
          </radialGradient>
          <radialGradient id="sync-work" cx=".36" cy=".3" r=".8">
            <stop offset="0" />
            <stop offset=".4" />
            <stop offset="1" />
          </radialGradient>
          <radialGradient id="sync-glow">
            <stop offset="0" stopColor="#7fd6ff" stopOpacity=".95" />
            <stop offset=".3" stopColor="#5cc8fb" stopOpacity=".5" />
            <stop offset="1" stopColor="#4fc3fa" stopOpacity="0" />
          </radialGradient>
        </defs>
        {thread === "dots" && !runs ? <path className="arm dots" d={dots} /> : <path className={runs || isCut ? "arm low" : "arm"} d={whole} />}
        {held > 0 ? (
          <>
            <circle className="count" cx="7" cy="11" r="8" />
            <text className={held > 9 ? "number small" : "number"} x="7" y="14.75">
              {held}
            </text>
          </>
        ) : (
          <circle className={dim} cx="6" cy="12.5" r="5" />
        )}
        {work && <circle className="work" cx="38" cy="5.5" r={isOut ? 6.5 : 7.5} />}
        {isOut ? <circle className={`ring ${there}`} cx="38" cy="5.5" r="3.5" /> : <circle className={dim} cx="38" cy="5.5" r="4" />}
        {runs && (
          <g className="light">
            <circle className="glow" r="9" />
            <circle className="core" r="2" />
          </g>
        )}
        {isCut && (
          <g className="knot">
            <circle className="gap" cx="22" cy="9" r="8.5" />
            <circle className="halo" cx="22" cy="9" r="7.5" />
            <circle cx="22" cy="9" r="4" />
          </g>
        )}
      </svg>
      <span className="visually-hidden">The memory sync</span>
    </button>
  );
}

/** Whether the light is on its way: for as long as something goes on, and then to the end of its way, so that a short sync is no flicker. */
function useWholeWays(goesOn: boolean): boolean {
  const [since, setSince] = useState<number | null>(null);
  useEffect(() => {
    if (goesOn) return setSince((s) => s ?? performance.now());
    if (since === null) return;
    const rest = wayTakes - ((performance.now() - since) % wayTakes);
    const t = setTimeout(() => setSince(null), rest);
    return () => clearTimeout(t);
  }, [goesOn, since]);
  return goesOn || since !== null;
}
