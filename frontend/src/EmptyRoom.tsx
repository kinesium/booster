import { Plus } from "lucide-react";
import { keepFocus } from "./input";
import { keyOf } from "./keys";

/** A Project's room with no session. */
export function EmptyRoom({ project, onNew }: { project: string; onNew(): void }) {
  return (
    <div className="empty-state whole">
      <strong>No sessions in {project}.</strong>
      <span>{keyOf("new")} starts an agent in one of its checkouts.</span>
      <button className="btn primary" type="button" onMouseDown={keepFocus} onClick={onNew}>
        <Plus />
        New session
      </button>
    </div>
  );
}
