import { ArrowUp, Check, Files, TriangleAlert, type LucideIcon } from "lucide-react";
import { useRef, useState, type KeyboardEvent } from "react";
import type { HeldCode } from "./core";
import { keepFocus } from "./input";
import { Machines } from "./Machines";
import { baseName } from "./model";
import { useIslandLight } from "./OpenIsland";
import { KeyBox, moved, useSelectedInView } from "./popup";
import { ProjectMark } from "./ProjectMark";
import { shortFile, type SyncClick, type SyncWords } from "./sync";

/** What booster has of a checkout whose code stays here: its Project, and the way to it while it is there. */
export interface HeldAt {
  project?: string;
  onGo?(): void;
}

interface Props {
  words: SyncWords;
  /** The name of the other machine. */
  there: string;
  /** The Operator opened it, so it has the keys; else it came by itself. */
  own: boolean;
  placeOf(code: HeldCode): HeldAt;
  /** The title of what lies in a file of kalfa's memory; none for one that has none here. */
  titleOf(file: string): string | undefined;
  onClick(click: SyncClick): void;
  onLeave(): void;
}

export const knots: Record<NonNullable<SyncWords["knot"]>, LucideIcon> = { up: ArrowUp, texts: Files, fault: TriangleAlert, tick: Check };
export const lights: Record<SyncWords["light"], string> = { waits: "var(--color-waiting)", works: "var(--color-working)", done: "var(--color-ok)", rests: "var(--still)" };
export const clicks: Record<SyncClick, string> = { update: "Update kalfa", join: "Join them", settings: "Look at them" };
/** So many texts have their names; the others are a number. */
const maxFiles = 3;

/**
 * The memory sync in the island: the Operator's machines and the line between
 * them, whose light stops where the sync stops, what there is to say of it, and
 * the one click that lets it go on. In the Operator's own, Enter is that click,
 * or goes to the chosen checkout.
 */
export function SyncFace({ words, there, own, placeOf, titleOf, onClick, onLeave }: Props) {
  const { stop, knot, light, title, why, raw, isFault, files = [], held = [], click, stays } = words;
  useIslandLight(lights[light]);
  const [pointed, setPointed] = useState(0);
  const at = Math.min(pointed, held.length - 1);
  const onKey = (ev: KeyboardEvent) => {
    const next = moved(ev, at, held.length, "ArrowUp", "ArrowDown");
    if (next !== null) return setPointed(next);
    if (ev.key !== "Enter") return;
    if (click) onClick(click);
    else if (held[at]) placeOf(held[at]).onGo?.();
  };
  /** What lets it leave. The Operator's own goes with Esc and a click beside it, and a word that passes goes by itself. */
  const away = click || (stays === "ask" && !own) ? "Later" : light === "works" && !own ? "Close" : "";
  const inside = (
    <>
      <Machines there={there} stop={stop} knot={knot && knots[knot]} runs={light === "works"} />
      <div className="says">
        <div>
          <p className="asked">{title}</p>
          {why && (
            <p className={isFault ? "why not" : "why"} title={raw}>
              {why}
            </p>
          )}
          {files.slice(0, maxFiles).map((f) => {
            const name = titleOf(f);
            return name ? (
              <span key={f} className="text" title={shortFile(f)}>
                {name}
              </span>
            ) : (
              <code key={f}>{shortFile(f)}</code>
            );
          })}
          {files.length > maxFiles && <p className="why">and {files.length - maxFiles} more</p>}
        </div>
        {away && (
          <div className="take" onMouseDown={keepFocus}>
            <button className="act" type="button" onClick={onLeave}>
              {away}
            </button>
            {click && (
              <button className="act first" type="button" onClick={() => onClick(click)}>
                {clicks[click]}
              </button>
            )}
          </div>
        )}
      </div>
      {held.length > 0 && <HeldRows held={held} at={at} placeOf={placeOf} onPoint={setPointed} />}
    </>
  );
  return own ? (
    <KeyBox label="The memory sync" className="sync-face" onDismiss={onLeave} onKeyDown={onKey}>
      {inside}
    </KeyBox>
  ) : (
    <section className="sync-face" aria-label="The memory sync" onMouseDown={keepFocus}>
      {inside}
    </section>
  );
}

/** The checkouts whose code stays here, each with why; a click goes to it. */
function HeldRows({ held, at, placeOf, onPoint }: { held: readonly HeldCode[]; at: number; placeOf: Props["placeOf"]; onPoint(at: number): void }) {
  const list = useRef<HTMLDivElement>(null);
  useSelectedInView(list, at);
  return (
    <div className="results" ref={list} onMouseDown={keepFocus}>
      {held.map((code, i) => {
        const { project, onGo } = placeOf(code);
        return (
          <button key={code.path} type="button" tabIndex={-1} className="row" aria-current={i === at} aria-disabled={!onGo} title={`${code.path}\n${code.reason}`} onMouseMove={() => i !== at && onPoint(i)} onClick={onGo}>
            <ProjectMark project={project} plain={baseName(code.project)} named />
            <span className="name">{code.branch || baseName(code.path)}</span>
            <span className="end">{code.reason}</span>
          </button>
        );
      })}
    </div>
  );
}
