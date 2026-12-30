/** What runs for a thread: the work that a session of an Agent gave away, and where each stands. No DOM, no React. */

import type { AgentsTree, Session } from "./core";
import { sessionState, shownOf, tabTitle } from "./model";
import { ageText } from "./overview";
import type { TreeGroup } from "./tree";

export interface Run {
  key: string;
  /** The state of its session; "off" for a request on which none lives here. */
  state: string;
  name: string;
  shortId?: string;
  /** Where it stands, in a word or two. */
  end: string;
  /** It waits for the Operator. */
  asks: boolean;
  /** The live session that a click opens. */
  session?: string;
}

function endOf(s: Session, now: Date): string {
  const state = sessionState(s);
  if (state === "waiting") return "asks";
  if (state === "working") return "works";
  if (state === "background") return "in the background";
  const age = shownOf(s)?.since && ageText(shownOf(s)!.since, now);
  return age && age !== "now" ? `idle ${age}` : "idle";
}

/**
 * The workers and the orchestrators that the session started, then the requests
 * that it sent. One whose starter ended counts too, since its report comes here.
 */
export function runsOf(group: TreeGroup | undefined, tree: AgentsTree | null, of: Session, live: readonly Session[], now: Date): Run[] {
  if (!group) return [];
  const rows = [...group.line, ...group.branches.flatMap((b) => (b.lead ? [b.lead] : []))];
  const isIts = (s: Session) => s.startedBy === of.id || !live.some((other) => other.id === s.startedBy);
  const owners = rows.filter((r) => !r.finished && !r.done && !r.moved && isIts(r.session));
  const sent = (tree?.agents ?? []).flatMap((a) => a.threads).filter((t) => t.from.session?.id === of.id);
  return [
    ...owners.map(({ session: s }): Run => ({ key: s.id, state: sessionState(s), name: tabTitle(s), shortId: s.shortId, end: endOf(s, now), asks: sessionState(s) === "waiting", session: s.id })),
    ...sent.map((t): Run => {
      const on = live.find((s) => s.id === t.session);
      return { key: `sent ${t.id}`, state: on ? sessionState(on) : "off", name: t.summary, shortId: on?.shortId, end: `with ${t.to}`, asks: false, session: on?.id };
    }),
  ];
}
