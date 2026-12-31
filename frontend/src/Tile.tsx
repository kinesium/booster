import { ProjectMark } from "./ProjectMark";
import { StateMark } from "./StateMark";

/** The mark of an Agent or a Project, with the state of its main session in the corner that it leaves free. A small one is as large as the mark of a session. */
export function Tile({ name, project, state, small }: { name: string; project?: string; state?: string; small?: boolean }) {
  return (
    <span className={["tile", state && "lit", small && "small"].filter(Boolean).join(" ")}>
      <ProjectMark project={project} named={project === name} plain={name} />
      {state && <StateMark state={state} bare />}
    </span>
  );
}
