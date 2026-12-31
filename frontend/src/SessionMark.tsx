import type { Session } from "./core";
import { KindMark } from "./KindMark";
import { sessionState } from "./model";
import { StateMark } from "./StateMark";
import { Tile } from "./Tile";
import type { MarkOfSession } from "./tree";

/** The mark that a session has in the Agents tree, for what shows it elsewhere: that of its row, or that of its Agent for a main one. A session that the tree does not have shows its state alone. */
export function SessionMark({ session, marks }: { session: Session; marks: ReadonlyMap<string, MarkOfSession> }) {
  const mark = marks.get(session.id);
  if (!mark) return <StateMark state={sessionState(session)} bare />;
  if (mark.kind === "main") return <Tile name={mark.agent} project={mark.project} state={mark.state} small />;
  return <KindMark kind={mark.kind} of={mark.for} state={mark.state} />;
}
