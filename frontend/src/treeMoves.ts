/** What changed in the Agents tree from one drawing to the next, for the motion that tells it. No DOM, no React. */

import type { Session } from "./core";
import { isOver, sessionState } from "./model";
import { headerState, rowsOf, type TreeRow, type TreeView } from "./tree";

/** A session as the tree shows it: its state, and the session over it, which started it or, once its work is over, is told of the end. */
export interface Station {
  state: string;
  over?: string;
}

export type Stations = ReadonlyMap<string, Station>;

/** A session that started, one whose work is over, or one that changed its state. */
export interface Move extends Station {
  kind: "start" | "end" | "turn";
  id: string;
}

/** The state of a session whose work is over: it has no row. */
const over = "over";

/** More starts than this at once are no news: the tree was read again after a fault. */
const mostStarts = 6;

/** Every session that has a place in the tree, by its id, also one in a folded group and one whose work is over. The threads of an Agent have one place, its header. */
export function stationsOf(view: TreeView): Stations {
  const headers = new Map(view.groups.flatMap((g) => g.threads.map((r): [string, string] => [r.session.id, g.main!.session.id])));
  const stationOf = (s: Session): Station => ({ state: isOver(s) ? over : sessionState(s), over: headers.get(s.startedBy ?? "") ?? s.startedBy });
  const ofRow = (r: TreeRow): [string, Station] => [r.session.id, stationOf(r.session)];
  const ofGroups = view.groups.flatMap((g) => [
    ...g.threads.map((r): [string, Station] => [r.session.id, { ...stationOf(r.session), state: headerState(g)! }]),
    ...g.line.map(ofRow),
    ...g.branches.flatMap((b) => [...rowsOf(b).map(ofRow), ...(b.session ? [[b.session.id, stationOf(b.session)] as [string, Station]] : [])]),
  ]);
  return new Map([...ofGroups, ...view.projects.flatMap((p) => p.rows).map(ofRow), ...view.over.map(({ session, to }): [string, Station] => [session.id, { state: over, over: to }])]);
}

/** What happened between two drawings; one that is gone tells nothing here. */
export function movesOf(was: Stations, now: Stations): Move[] {
  const moves = [...now].flatMap(([id, s]): Move[] => {
    const before = was.get(id);
    if (!before) return s.state === over ? [] : [{ kind: "start", id, ...s }];
    if (before.state === s.state) return [];
    return [{ kind: s.state === over ? "end" : "turn", id, ...s }];
  });
  const starts = moves.filter((m) => m.kind === "start").length;
  return starts > mostStarts ? moves.filter((m) => m.kind !== "start") : moves;
}
