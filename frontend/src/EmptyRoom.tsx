import { Plus } from "lucide-react";
import { keepFocus } from "./input";
import { keyOf } from "./keys";

/** A Project's room with no session. In that of an Agent the key begins a thread. */
export function EmptyRoom({ project, agent, onNew }: { project: string; agent?: string; onNew(): void }) {
  return (
    <div className="empty-state whole">
      <strong>No sessions in {project}.</strong>
      <span>{agent ? `${keyOf("new")} begins a thread of ${agent}.` : `${keyOf("new")} starts an agent in one of its checkouts.`}</span>
      <button className="btn primary" type="button" onMouseDown={keepFocus} onClick={onNew}>
        <Plus />
        New session
      </button>
    </div>
  );
}
