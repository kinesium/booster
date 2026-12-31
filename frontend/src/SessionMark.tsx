import type { ReactNode } from "react";
import { KindMark } from "./KindMark";
import { Tile } from "./Tile";
import type { MarkOfSession } from "./tree";

/** The mark that a session has in the Agents tree, for what shows it elsewhere: that of its row, or that of its Agent for a main one. none stands there for one that the tree does not have. */
export function SessionMark({ of: mark, none }: { of: MarkOfSession | undefined; none: ReactNode }) {
  if (!mark) return none;
  if (mark.kind === "main") return <Tile name={mark.agent} project={mark.project} state={mark.state} small />;
  return <KindMark kind={mark.kind} of={mark.for} state={mark.state} />;
}
