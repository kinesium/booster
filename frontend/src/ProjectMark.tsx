import type { LucideIcon } from "lucide-react";
import { createContext, useContext, type CSSProperties } from "react";
import type { Icon, Mark } from "./core";
import { colourOf, lettersOf, water } from "./marks";

/** The Projects' marks by name, for every part of the window. */
export const ProjectMarks = createContext<ReadonlyMap<string, Mark>>(new Map());

const whole: CSSProperties = { width: "100%", height: "100%", margin: 0, padding: 0 };

function Drawn({ icon }: { icon: Icon }) {
  return (
    <svg className="drawn" viewBox="0 0 16 16" style={whole} aria-hidden="true">
      {icon.shapes.map(({ tone, d }, i) => (
        <path key={i} className={tone} d={d} />
      ))}
      <path className="water" d={water} />
    </svg>
  );
}

/**
 * A Project's mark: its icon or its letters on its colour, the same wherever the Project
 * shows, with its name on hover. Where the name stands beside it, named keeps
 * a screen reader from saying it twice. What is no Project, as the Desk, has
 * none, or the first letters of plain without a colour, where a mark must stand.
 */
export function ProjectMark({ project, named, plain }: { project: string | undefined; named?: boolean; plain?: string }) {
  const mark = useContext(ProjectMarks).get(project ?? "");
  if (!mark) return plain ? <span className="pmark plain" aria-hidden="true">{plain.slice(0, 2)}</span> : null;
  const { ground, ink } = colourOf(mark);
  return (
    <span className="pmark" style={{ backgroundColor: ground, color: ink, ...(mark.icon && { "--ground": ground }) } as CSSProperties} title={project} {...(named ? { "aria-hidden": true } : { role: "img", "aria-label": project })}>
      {mark.icon ? <Drawn icon={mark.icon} /> : mark.letters}
    </span>
  );
}

/**
 * The mark of a name that stands beside it: its Project's, or for a repository
 * that is none yet the letters that it most likely gets, with no colour. With no
 * name yet it is a sign.
 */
export function MarkOf({ name, plain: Plain }: { name: string; plain: LucideIcon }) {
  const isProject = useContext(ProjectMarks).has(name);
  if (isProject) return <ProjectMark project={name} named />;
  if (!name) return <Plain />;
  return (
    <span className="pmark blank" aria-hidden="true">
      {lettersOf(name)}
    </span>
  );
}
