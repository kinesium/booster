import { useCallback, useLayoutEffect, useRef, type RefObject } from "react";
import type { Box } from "./islandPlace";
import type { Point } from "./popup";
import { growIn, isCalm, ringOut, runLight, shrinkAway, springIn } from "./motion";
import type { TreeView } from "./tree";
import { movesOf, stationsOf, type Move, type Stations } from "./treeMoves";
import { roundPath, wayUp, type Stop } from "./treeWay";

/** The lights on their way up from sessions whose work is over, by the session: what tells of one waits until its light has come. */
export type Rising = Map<string, Promise<void>>;

const colours = { start: "var(--color-accent)", works: "var(--color-working)", waits: "var(--color-waiting)", ends: "var(--color-ok)" };

/** How far a row has opened when the light of its session sets out, in ms. */
const opensFor = 160;
/** How round the corners of a light's way are, as those of the lines (styles/tree.css). */
const bend = 7;

/** The movement of one session. That of an end is over when its light has come up. */
type Play = () => void | Promise<void>;

/**
 * What moves in the tree when its sessions do. A light goes down the lines from
 * the session that started another one, whose row opens and whose mark springs
 * in when the light is there; from one whose work is over, a light goes up to the
 * session that is told of it, while its row closes. A mark that changes springs,
 * and one that waits for the Operator sends out a ring. What the tree shows at
 * first is no news, and under something that covers it nothing moves. It gives
 * what a row does when it goes.
 */
export function useTreeMotion(list: RefObject<HTMLElement>, lights: RefObject<SVGSVGElement>, view: TreeView | null, rising: Rising, covered: boolean): (session: string, row: HTMLElement) => void {
  const was = useRef<Stations | null>(null);
  const drawn = useRef({ view, covered });
  drawn.current = { view, covered };
  /** The lights of the rows that went with this drawing: each was measured while its row stood. */
  const gone = useRef(new Map<string, Play>());
  /** The sessions whose light is on its way down: their marks come with it, whatever their state does meanwhile. */
  const coming = useRef(new Set<string>());
  useLayoutEffect(() => {
    if (!view) return;
    const now = stationsOf(view);
    const moves = was.current ? movesOf(was.current, now) : [];
    was.current = now;
    if (!list.current || !lights.current || covered || isCalm()) return;
    const stage = new Stage(list.current, lights.current, coming.current, gone.current);
    // Each is measured before the first one moves.
    const plays = moves.map((move): [Move, Play | null] => [move, stage.playOf(move)]);
    for (const [{ id, kind }, play] of plays) {
      const over = play?.();
      if (!over || kind !== "end") continue;
      rising.set(id, over);
      void over.finally(() => rising.delete(id));
    }
  }, [view]);
  useLayoutEffect(() => gone.current.clear());
  return useCallback((session, row) => {
    const { view, covered } = drawn.current;
    const end = view?.over.find((o) => o.session.id === session);
    if (end && !covered && !isCalm() && list.current && lights.current) gone.current.set(session, new Stage(list.current, lights.current, coming.current, gone.current).lightFrom(row, end.to));
    shrinkAway(row);
  }, []);
}

/** The tree on the screen, with the place where its lights run. */
class Stage {
  constructor(
    private readonly list: HTMLElement,
    private readonly lights: SVGSVGElement,
    private readonly coming: Set<string>,
    private readonly gone: ReadonlyMap<string, Play>,
  ) {}

  /** None where the session has no place on the screen. */
  playOf({ kind, id, over, state }: Move): Play | null {
    if (kind === "end" && this.gone.has(id)) return this.gone.get(id)!;
    const row = this.placeOf(id);
    const [mark, dot] = [row?.querySelector(marks), row?.querySelector(".state")];
    if (!row || !mark || !dot || this.coming.has(id)) return null;
    if (kind === "end") return this.lightFrom(row, over);
    const above = over ? this.placeOf(over) : null;
    const corners = kind === "turn" ? null : above && this.wayTo(row, above);
    const ring = this.ringRound(row, state === "waiting" ? colours.waits : colours.works);
    if (kind === "turn") {
      return () => {
        springIn(dot);
        if (state === "waiting") ring();
      };
    }
    return () => {
      if (!row.matches(header)) growIn(row);
      const comes = springIn(row.matches(header) ? dot : mark);
      if (!corners) return ring();
      this.coming.add(id);
      comes.pause();
      const arrive = () => {
        this.coming.delete(id);
        comes.play();
        ring();
      };
      setTimeout(() => void this.run(corners.reverse(), colours.start).finally(arrive), opensFor);
    };
  }

  /** The light from a row up to the session that is told of its end. */
  lightFrom(row: HTMLElement, to: string | undefined): Play {
    const above = to ? this.placeOf(to) : null;
    const corners = above && this.wayTo(row, above);
    const ring = above && this.ringRound(above, colours.ends);
    return async () => {
      if (!corners) return;
      await this.run(corners, colours.ends);
      ring?.();
    };
  }

  private placeOf(session: string): HTMLElement | null {
    return this.list.querySelector<HTMLElement>(`[data-session="${CSS.escape(session)}"]`);
  }

  private boxOf(el: Element): Box {
    const [of, r] = [this.lights.getBoundingClientRect(), el.getBoundingClientRect()];
    return { x: r.x - of.x, y: r.y - of.y, width: r.width, height: r.height };
  }

  private ringRound(row: HTMLElement, colour: string): () => void {
    const mark = row.querySelector(marks) ?? row;
    const box = this.boxOf(mark);
    const radius = mark.matches(".tile") ? 8.5 : mark.matches(".orchestrator, .request") ? 6 : box.width / 2;
    return () => ringOut(this.lights, { ...box, radius }, colour);
  }

  private async run(corners: readonly Point[], colour: string): Promise<void> {
    return runLight(this.lights, roundPath(corners, bend), { ...paceOf(corners), colour });
  }

  /** The corners of the way from a row up to one over it; null where no line joins the two. */
  private wayTo(row: HTMLElement, above: HTMLElement): Point[] | null {
    const stops = stopsTo(row, above)?.map((el): Stop => ({ mark: this.boxOf(el.querySelector(marks) ?? el), line: this.lineOf(el) }));
    return stops?.slice(0, -1).every((s) => Number.isFinite(s.line)) ? wayUp(stops) : null;
  }

  /** The x of the line that a row hangs from, as the styles place it; a header hangs from none. */
  private lineOf(row: HTMLElement): number | undefined {
    return row.matches(header) ? undefined : this.boxOf(row).x + parseFloat(getComputedStyle(row, "::before").left) + 0.5;
  }
}

const header = ".gh";
/** What stands for a session in its row, or for an Agent in its header, with the state in its corner. */
const marks = ".tile, .kind";

/** What a row's line begins at: the heading of its branch, else the header of its group; a header has nothing over it. */
function headOf(row: HTMLElement): HTMLElement | null {
  if (row.matches(header)) return null;
  const heading = row.closest(".gbranch")?.firstElementChild;
  return heading && heading !== row ? (heading as HTMLElement) : (row.closest(".ag-group")?.querySelector<HTMLElement>(header) ?? null);
}

/** From a row up to one over it, by the headings between them; one beside it on the same line is reached at once. */
function stopsTo(row: HTMLElement, above: HTMLElement): HTMLElement[] | null {
  const stops = [row];
  for (let head = headOf(row); head; head = headOf(head)) {
    if (head !== above && headOf(above) === head) return [...stops, above];
    stops.push(head);
    if (head === above) return stops;
  }
  return null;
}

/** How long a light takes with its tail, in ms, and how long that is: on a short way both are short, and it can still be followed. */
function paceOf(corners: readonly Point[]): { duration: number; tail: number } {
  const long = corners.slice(1).reduce((sum, p, i) => sum + Math.hypot(p.x - corners[i].x, p.y - corners[i].y), 0);
  return { duration: Math.min(1200, 740 + long * 1.4), tail: Math.max(44, Math.min(96, long * 0.7)) };
}
