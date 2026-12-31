import { ChevronDown, ChevronRight } from "lucide-react";
import type { MouseEvent, ReactNode } from "react";
import { asksOf, markState } from "./arrange";
import type { TreeAgent } from "./core";
import { plural } from "./overview";
import { stateText } from "./StateMark";
import { Tile } from "./Tile";
import { projectGroup, projectOfAgent, type ProjectGroup, type TreeGroup } from "./tree";

interface Props {
  agents: readonly TreeGroup[];
  projects: readonly ProjectGroup[];
  open: boolean;
  onOpen(open: boolean): void;
  whyNoMain(agent: TreeAgent): string;
  onAgent(g: TreeGroup): void;
  onProject(name: string): void;
  onMenu(g: TreeGroup, ev: MouseEvent): void;
  /** What stands there in place of the marks once it is open. */
  children: ReactNode;
}

/** The foot of the Agents tree: the Agents that the Operator hid, and the Agents and Projects at rest, each as its mark, or opened as the groups that they are. */
export function TreeFoot({ agents, projects, open, onOpen, whyNoMain, onAgent, onProject, onMenu, children }: Props) {
  const hidden = agents.filter((g) => g.agent.hidden).length;
  const resting = agents.length - hidden + projects.length;
  if (hidden + resting === 0) return null;
  const asks = agents.reduce((sum, g) => sum + asksOf(g), 0);
  return (
    <section className="tree-foot" aria-label="Agents and Projects at rest or hidden">
      <button type="button" className="foot-head" data-nav data-foot aria-expanded={open} onClick={() => onOpen(!open)}>
        {open ? <ChevronDown /> : <ChevronRight />}
        <span>{[resting > 0 && `${resting} at rest`, hidden > 0 && `${hidden} hidden`].filter(Boolean).join(", ")}</span>
        {asks > 0 && <span className="gwaits">{plural(asks, "asks", "ask")}</span>}
      </button>
      {open ? (
        children
      ) : (
        <div className="foot-marks">
          {agents.map((g) => {
            const { name, hidden } = g.agent;
            const state = markState(g);
            const says = `${name}, ${hidden ? "hidden" : "at rest"}: ${state || hidden ? stateText(state ?? "off") : whyNoMain(g.agent)}`;
            return (
              <button key={name} type="button" className={state === "waiting" ? "foot-mark asks" : "foot-mark"} data-nav data-group={name} data-agent={name} title={says} aria-label={says} onClick={() => onAgent(g)} onContextMenu={(ev) => onMenu(g, ev)}>
                <Tile name={name} project={projectOfAgent(g.agent)} state={state} />
              </button>
            );
          })}
          {projects.map(({ project: { name } }) => {
            const says = `${name}, at rest: a Project with no Agent`;
            return (
              <button key={projectGroup(name)} type="button" className="foot-mark" data-nav data-group={projectGroup(name)} title={says} aria-label={says} onClick={() => onProject(name)}>
                <Tile name={name} project={name} />
              </button>
            );
          })}
        </div>
      )}
    </section>
  );
}
