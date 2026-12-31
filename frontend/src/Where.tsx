import type { ReactNode } from "react";
import { ProjectMark } from "./ProjectMark";

/** Where it is: the mark of its Project, and the words. */
export function Where({ project, children }: { project?: string; children: ReactNode }) {
  return (
    <span className="where">
      <ProjectMark project={project} named />
      {children}
    </span>
  );
}
