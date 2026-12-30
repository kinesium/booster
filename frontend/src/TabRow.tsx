import { Plus, X } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type MouseEvent, type PointerEvent, type WheelEvent } from "react";
import type { Session } from "./core";
import { movedTab } from "./desk";
import { isEnded } from "./ended";
import { keepFocus, takeKey } from "./input";
import { isKey } from "./keys";
import { kindNames, sessionState, statusText, tabTitle } from "./model";
import { SessionNameField } from "./NameField";
import type { Point } from "./popup";
import { dragThreshold, dropAt, stepTo } from "./railOrder";
import { StateMark } from "./StateMark";
import { titled } from "./views";

interface Props {
  label: string;
  tabs: readonly Session[];
  current: string | null;
  /** Those whose agent has not begun. */
  news: readonly { key: string; name: string; folder: string }[];
  /** How a new one opens. */
  start: { name: string; keys: string };
  renaming: string | null;
  folderOf(tab: Session): string;
  onOpen(id: string): void;
  onNew(): void;
  onShowNew(key: string): void;
  onCloseNew(key: string): void;
  onRename(id: string): void;
  onRenamed(id: string, name: string | null): void;
  onArrange(tabs: string[]): void;
  onMenu(id: string, at: Point): void;
  onClose(tab: Session): void;
  onLeave(): void;
}

interface Press {
  from: number;
  x: number;
  moved: boolean;
}

const middleButton = 1;

export function TabRow({ label, tabs, current, news, start, renaming, folderOf, onOpen, onNew, onShowNew, onCloseNew, onRename, onRenamed, onArrange, onMenu, onClose, onLeave }: Props) {
  const row = useRef<HTMLDivElement>(null);
  const press = useRef<Press | null>(null);
  const justDragged = useRef(false);
  const keepsFocus = useRef<string | null>(null);
  const [drag, setDrag] = useState<{ from: number; before: number } | null>(null);
  const ids = tabs.map((t) => t.id);
  const order = ids.join();
  const alone = tabs.length + news.length === 1;

  useLayoutEffect(() => {
    if (!keepsFocus.current) return;
    row.current?.querySelector<HTMLElement>(`[data-session="${CSS.escape(keepsFocus.current)}"] > .open`)?.focus();
    keepsFocus.current = null;
  });
  useEffect(() => {
    row.current?.querySelector(renaming ? ".row-tab:has(.name-field)" : '[aria-current="true"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }, [current, renaming, order, news.length]);

  const middles = () =>
    [...(row.current?.querySelectorAll("[data-session]") ?? [])].map((tab) => {
      const box = tab.getBoundingClientRect();
      return box.left + box.width / 2;
    });
  const down = (ev: PointerEvent, from: number) => {
    justDragged.current = false;
    if (ev.button === 0 && !renaming) press.current = { from, x: ev.clientX, moved: false };
  };
  const move = (ev: PointerEvent<HTMLElement>) => {
    const p = press.current;
    if (!p || (!p.moved && Math.abs(ev.clientX - p.x) < dragThreshold)) return;
    if (!p.moved) ev.currentTarget.setPointerCapture(ev.pointerId);
    p.moved = true;
    setDrag({ from: p.from, before: dropAt(middles(), ev.clientX, p.from).before });
  };
  const letGo = () => {
    press.current = null;
    setDrag(null);
  };
  const up = (ev: PointerEvent) => {
    const p = press.current;
    letGo();
    if (!p?.moved) return;
    justDragged.current = true;
    const { to } = dropAt(middles(), ev.clientX, p.from);
    if (to !== p.from) onArrange(movedTab(ids, ids[p.from], to));
  };
  const dropSide = (i: number) => {
    if (!drag || drag.before === drag.from || drag.before === drag.from + 1) return "";
    if (drag.before === i) return "drop-before";
    return drag.before === tabs.length && i === tabs.length - 1 ? "drop-after" : "";
  };

  const keys = (ev: KeyboardEvent) => {
    const tab = (ev.target as HTMLElement).closest(".open")?.parentElement?.dataset.session;
    const at = tab === undefined ? -1 : ids.indexOf(tab);
    if (at >= 0 && (isKey(ev, "moveLeft") || isKey(ev, "moveRight"))) {
      takeKey(ev);
      const to = stepTo(at, isKey(ev, "moveLeft") ? -1 : 1, ids.length);
      if (to === at) return;
      keepsFocus.current = ids[at];
      return onArrange(movedTab(ids, ids[at], to));
    }
    if (ev.ctrlKey || ev.altKey || ev.metaKey || ev.shiftKey) return;
    const stops = [...(row.current?.querySelectorAll<HTMLElement>("[data-nav]") ?? [])];
    const stop = stops.indexOf(ev.target as HTMLElement);
    if (stop < 0) return;
    const to = { ArrowRight: stop + 1, ArrowLeft: stop - 1, Home: 0, End: stops.length - 1 }[ev.key];
    if (to !== undefined) stops[Math.max(0, Math.min(to, stops.length - 1))].focus();
    else if (ev.key === "Escape") onLeave();
    else return;
    takeKey(ev);
  };
  const wheel = (ev: WheelEvent) => {
    if (row.current && ev.deltaX === 0) row.current.scrollLeft += ev.deltaY;
  };

  const tabOf = (session: Session, i: number) => {
    const state = sessionState(session);
    const name = tabTitle(session);
    const folder = folderOf(session);
    const waits = state === "waiting" || isEnded(session);
    const openMenu = (ev: MouseEvent) => {
      ev.preventDefault();
      onMenu(session.id, { x: ev.clientX, y: ev.clientY });
    };
    return (
      <div
        key={session.id}
        className={["row-tab", state, waits && "waits", drag?.from === i && "dragging", dropSide(i)].filter(Boolean).join(" ")}
        data-session={session.id}
        aria-current={session.id === current}
        title={[name, kindNames[session.kind], session.dir, statusText(session)].filter(Boolean).join("\n")}
        onPointerDown={(ev) => down(ev, i)}
        onPointerMove={move}
        onPointerUp={up}
        onPointerCancel={letGo}
        onContextMenu={openMenu}
        onAuxClick={(ev) => ev.button === middleButton && onClose(session)}
      >
        {session.id === renaming ? (
          <>
            <StateMark state={state} bare />
            <SessionNameField session={session} onEnd={(next) => onRenamed(session.id, next)} />
          </>
        ) : (
          <button className="open" type="button" data-nav onClick={() => !justDragged.current && onOpen(session.id)} onDoubleClick={() => onRename(session.id)}>
            <StateMark state={state} bare />
            <span className="name">{name}</span>
            {folder && <span className="folder">{folder}</span>}
          </button>
        )}
        <button className="x" type="button" tabIndex={-1} title="Close" onPointerDown={(ev) => ev.stopPropagation()} onClick={() => onClose(session)}>
          <X />
          <span className="visually-hidden">Close {name}</span>
        </button>
      </div>
    );
  };

  return (
    <nav className={drag ? "tab-row dragging" : "tab-row"} aria-label={label} onMouseDown={keepFocus} onKeyDown={keys}>
      <div className="scroll" ref={row} onWheel={wheel}>
        {tabs.map(tabOf)}
        {news.map(({ key, name, folder }) => (
          <div key={key} className="row-tab" data-new={key} aria-current={key === current} onAuxClick={(ev) => ev.button === middleButton && !alone && onCloseNew(key)}>
            <button className="open" type="button" data-nav onClick={() => onShowNew(key)}>
              <span className="name">{name}</span>
              {folder && <span className="folder">{folder}</span>}
            </button>
            {!alone && (
              <button className="x" type="button" tabIndex={-1} title="Close" onClick={() => onCloseNew(key)}>
                <X />
                <span className="visually-hidden">Close {name}</span>
              </button>
            )}
          </div>
        ))}
      </div>
      <button className="new-tab" type="button" data-nav title={titled(start.name, start.keys)} onClick={onNew}>
        <Plus />
        <span className="visually-hidden">{start.name}</span>
      </button>
    </nav>
  );
}
