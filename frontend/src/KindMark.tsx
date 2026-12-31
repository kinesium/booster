import { ArrowDownLeft, Hammer, MessageSquare, Workflow, type LucideIcon } from "lucide-react";
import { useContext } from "react";
import { colourOf } from "./marks";
import { ProjectMarks } from "./ProjectMark";
import { StateMark } from "./StateMark";
import type { RowKind, WorkFor } from "./tree";

const kinds: Record<RowKind, { Sign: LucideIcon; name: string }> = {
  worker: { Sign: Hammer, name: "Worker" },
  orchestrator: { Sign: Workflow, name: "Orchestrator" },
  request: { Sign: ArrowDownLeft, name: "Request" },
  yours: { Sign: MessageSquare, name: "Your own session" },
};

export const kindText = (kind: RowKind, { asker }: WorkFor): string => (asker ? `${kinds[kind].name} for ${asker}` : kinds[kind].name);

/** The mark of a session: its sign is the type, its colour the Agent that the work is for, and the dot in its corner the state. A request that nobody works on yet has no dot. */
export function KindMark({ kind, of, state }: { kind: RowKind; of: WorkFor; state: string }) {
  const mark = useContext(ProjectMarks).get(of.project ?? "");
  const { ground, ink } = mark ? colourOf(mark) : {};
  const { Sign } = kinds[kind];
  const says = kindText(kind, of);
  return (
    <span className={`kind ${kind}`}>
      <i className={mark ? undefined : "plain"} style={mark && { backgroundColor: ground, color: ink }} role="img" aria-label={says} title={says}>
        <Sign />
      </i>
      {state !== "none" && <StateMark state={state} bare />}
    </span>
  );
}
