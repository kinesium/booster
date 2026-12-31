import { ChevronDown, ChevronRight } from "lucide-react";
import type { MouseEvent, ReactNode } from "react";
import { asksOf, markState } from "./arrange";
import { plural } from "./overview";
import { stateText } from "./StateMark";
import { Tile } from "./Tile";
import { projectOfAgent, type TreeGroup } from "./tree";

interface Props {
  groups: readonly TreeGroup[];
  open: boolean;
  onOpen(open: boolean): void;
  onAgent(g: TreeGroup): void;
  onMenu(g: TreeGroup, ev: MouseEvent): void;
  children(g: TreeGroup): ReactNode;
}

/** The foot of the Agents tree: the Agents that the Operator hid, each as its mark with its strongest state, and opened as the groups that they are. */
export function TreeFoot({ groups, open, onOpen, onAgent, onMenu, children }: Props) {
  if (groups.length === 0) return null;
  const asks = groups.reduce((sum, g) => sum + asksOf(g), 0);
  return (
    <section className="tree-foot" aria-label="Hidden Agents">
      <button type="button" className="foot-head" data-nav data-foot aria-expanded={open} onClick={() => onOpen(!open)}>
        {open ? <ChevronDown /> : <ChevronRight />}
        <span>{groups.length} hidden</span>
        {asks > 0 && <span className="gwaits">{plural(asks, "asks", "ask")}</span>}
      </button>
      {open ? groups.map(children) : <div className="foot-marks">{groups.map((g) => <FootMark key={g.agent.name} of={g} onAgent={onAgent} onMenu={onMenu} />)}</div>}
    </section>
  );
}

function FootMark({ of, onAgent, onMenu }: { of: TreeGroup } & Pick<Props, "onAgent" | "onMenu">) {
  const { name } = of.agent;
  const state = markState(of);
  const says = `${name}, hidden: ${stateText(state ?? "off")}`;
  return (
    <button type="button" className={state === "waiting" ? "foot-mark asks" : "foot-mark"} data-nav data-agent={name} title={says} aria-label={says} onClick={() => onAgent(of)} onContextMenu={(ev) => onMenu(of, ev)}>
      <Tile name={name} project={projectOfAgent(of.agent)} state={state} />
    </button>
  );
}
