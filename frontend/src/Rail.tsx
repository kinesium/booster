import { FolderInput, FolderPlus, GripVertical, SquareKanban } from "lucide-react";
import { useLayoutEffect, useRef, type KeyboardEvent } from "react";
import { keepFocus } from "./input";
import { isKey, keyOf } from "./keys";
import type { Group } from "./model";
import { OfferLine, type OfferLineProps } from "./OfferLine";
import { plural } from "./overview";
import { stepTo } from "./railOrder";
import { PlaceRows, type PlaceRowsProps } from "./PlaceRows";
import { ProjectMark } from "./ProjectMark";
import { Skeleton } from "./Skeleton";
import { ViewFrame, type FrameOf } from "./Slots";
import { StateMark } from "./StateMark";
import { useRowDrag } from "./useRowDrag";

interface Props extends PlaceRowsProps, OfferLineProps {
  frame: FrameOf;
  /** The Projects in the Operator's order, among the groups; none before the first feed. */
  groups: Group[] | null;
  /** The key of the group on the screen; null in a place of every Project. */
  current: string | null;
  /** The cards of each Project that are not done. */
  cards: Record<string, number>;
  onSelect(key: string): void;
  /** Puts a Project at a place in the list, 0 the first. */
  onMove(name: string, to: number): void;
  /** Opens Add a Project. */
  onAdd(): void;
  onImport(): void;
}

/**
 * The Project rail: the places of every Project, then the Projects in the Operator's own order,
 * each with its strongest agent state and its open cards. A row moves by drag, or by Alt+Shift+Up and Down when it has the focus.
 * A click leaves the keys where they are.
 */
export function Rail({ frame, groups, current, cards, place, forYou, onPlace, offers, onOffer, onSelect, onMove, onAdd, onImport }: Props) {
  const list = useRef<HTMLUListElement>(null);
  /** The row that moved by keys keeps the focus. */
  const refocus = useRef<string | null>(null);

  useLayoutEffect(() => {
    if (!refocus.current) return;
    list.current?.querySelector<HTMLElement>(`[data-name="${CSS.escape(refocus.current)}"]`)?.focus();
    refocus.current = null;
  });

  const projects = groups?.filter((g) => g.project) ?? [];

  const drag = useRowDrag(
    () => [...(list.current?.children ?? [])] as HTMLElement[],
    (from, { to }) => onMove(projects[from].key, to),
  );
  const keys = (ev: KeyboardEvent, i: number) => {
    const up = isKey(ev, "moveUp");
    if (!up && !isKey(ev, "moveDown")) return;
    ev.preventDefault();
    const to = stepTo(i, up ? -1 : 1, projects.length);
    if (to === i) return;
    refocus.current = projects[i].key;
    onMove(projects[i].key, to);
  };

  return (
    <ViewFrame
      view="projects"
      frame={frame}
      className="rail-tool"
      acts={
        <button className="icon-btn" type="button" title="Add a Project" onClick={onAdd}>
          <FolderPlus />
          <span className="visually-hidden">Add a Project</span>
        </button>
      }
    >
      <div className="scroll" onMouseDown={keepFocus}>
        <PlaceRows place={place} forYou={forYou} onPlace={onPlace} />
        {groups === null && <Skeleton />}
        {groups !== null && projects.length === 0 && (
          <div className="empty-state">
            <strong>No Projects yet.</strong>
            <span>Import adds the repositories of a folder that you tick.</span>
            <button className="btn primary" type="button" onClick={onImport}>
              <FolderInput />
              Import Projects
            </button>
            <button className="btn" type="button" onClick={onAdd}>
              <FolderPlus />
              Add one Project
            </button>
          </div>
        )}
        {projects.length > 0 && (
          <ul className={drag.on ? "rail dragging" : "rail"} ref={list}>
            {projects.map((g, i) => (
              <li key={g.key} className={drag.classAt(i) || undefined} {...drag.handlers(i)}>
                <button
                  className="row"
                  type="button"
                  data-name={g.key}
                  aria-current={current === g.key}
                  title={g.project?.error ?? g.project?.dir}
                  onClick={(ev) => !drag.endsDrag(ev) && onSelect(g.key)}
                  onKeyDown={(ev) => keys(ev, i)}
                >
                  <span className="grip" title={`Drag to move, or ${keyOf("moveUp")} and Down`}>
                    <GripVertical />
                  </span>
                  <StateMark state={g.state} />
                  <ProjectMark project={g.name} named />
                  <span className={g.project?.error ? "name broken" : "name"}>{g.name}</span>
                  {(cards[g.key] ?? 0) > 0 && (
                    <span className="end cards" title={plural(cards[g.key], "open card", "open cards")}>
                      <SquareKanban />
                      {cards[g.key]}
                    </span>
                  )}
                </button>
              </li>
            ))}
          </ul>
        )}
        <OfferLine offers={offers} onOffer={onOffer} />
      </div>
    </ViewFrame>
  );
}
