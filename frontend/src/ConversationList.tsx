import { Archive, Plus } from "lucide-react";
import { useRef, type KeyboardEvent, type MouseEvent } from "react";
import { talksByDay } from "./conversations";
import type { Session } from "./core";
import { keepFocus, takeKey } from "./input";
import { keyOf } from "./keys";
import { Leaves } from "./Leaves";
import { sessionState, tabTitle } from "./model";
import { SessionNameField } from "./NameField";
import type { Point } from "./popup";
import { StateMark } from "./StateMark";

interface Props {
  /** The open conversations, the last started first. */
  list: readonly Session[];
  /** The one on the screen; null at the prompt bar. */
  current: string | null;
  /** How many closed ones there are; undefined until the core said it. */
  closed: number | undefined;
  now: Date;
  /** The one whose name is a field in its line. */
  renaming: string | null;
  onRenamed(id: string, name: string | null): void;
  onNew(): void;
  onOpen(id: string): void;
  onMenu(id: string, at: Point): void;
  /** Opens the closed ones. */
  onClosed(): void;
  /** Esc gives the keys back. */
  onLeave(): void;
}

/**
 * The open conversations as a column beside the terminal: the way to a new one,
 * a line for each, today's over the earlier ones, and at the foot the way to
 * the closed ones. A click leaves the keys where they are.
 */
export function ConversationList({ list, current, closed, now, renaming, onRenamed, onNew, onOpen, onMenu, onClosed, onLeave }: Props) {
  const root = useRef<HTMLElement>(null);
  const keys = (ev: KeyboardEvent) => {
    if (ev.ctrlKey || ev.altKey || ev.metaKey || ev.shiftKey) return;
    const all = [...(root.current?.querySelectorAll<HTMLElement>("[data-nav]") ?? [])];
    const at = all.indexOf(ev.target as HTMLElement);
    if (at < 0) return;
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: all.length - 1 }[ev.key];
    if (to !== undefined) all[Math.max(0, Math.min(to, all.length - 1))].focus();
    else if (ev.key === "Escape") onLeave();
    else return;
    takeKey(ev);
  };
  const line = (session: Session, end: string, asks: boolean) => {
    const state = sessionState(session);
    const place = ["talk-row", state, asks && "asks"].filter(Boolean).join(" ");
    if (session.id === renaming) {
      return (
        <div className={place} data-session={session.id}>
          <StateMark state={state} bare />
          <SessionNameField session={session} onEnd={(name) => onRenamed(session.id, name)} />
        </div>
      );
    }
    const menu = (ev: MouseEvent) => {
      ev.preventDefault();
      onMenu(session.id, { x: ev.clientX, y: ev.clientY });
    };
    return (
      <button className={place} type="button" data-nav data-session={session.id} aria-current={session.id === current} title={tabTitle(session)} onClick={() => onOpen(session.id)} onContextMenu={menu}>
        <StateMark state={state} bare />
        <span className="name">{tabTitle(session)}</span>
        <span className="end">{end}</span>
      </button>
    );
  };
  return (
    <section className="talk-list" aria-label="Conversations" ref={root} onMouseDown={keepFocus} onKeyDown={keys}>
      <button className="new-row" type="button" data-nav title="New conversation" aria-current={current === null} onClick={onNew}>
        <Plus />
        <span className="name">New conversation</span>
        <kbd>{keyOf("conversations")}</kbd>
      </button>
      <div className="scroll">
        {talksByDay(list, now).map(({ title, talks }) => (
          <div key={title} role="group" aria-label={title}>
            <h3>{title}</h3>
            {talks.map(({ session, end, asks }) => (
              <Leaves key={session.id}>{line(session, end, asks)}</Leaves>
            ))}
          </div>
        ))}
      </div>
      <button className="closed-row" type="button" data-nav title="Closed conversations" onClick={onClosed}>
        <Archive />
        <span className="name">Closed</span>
        {!!closed && <span className="end">{closed}</span>}
      </button>
    </section>
  );
}
