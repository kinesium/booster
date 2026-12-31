import { useCallback, useEffect, useRef, useState, type MouseEvent, type PointerEvent, type RefObject } from "react";
import { dragThreshold, dropAt } from "./railOrder";

interface Press {
  from: number;
  y: number;
  moved: boolean;
}

const edge = 32;
const pixelsPerFrame = 9;

export interface RowDrag {
  on: boolean;
  handlers(from: number): { onPointerDown(ev: PointerEvent<HTMLElement>): void; onPointerMove(ev: PointerEvent<HTMLElement>): void; onPointerUp(ev: PointerEvent<HTMLElement>): void; onPointerCancel(): void };
  /** The classes of a row: it is in the hand, or the drop line stands at it; none where the row would not move. */
  classAt(index: number): string;
  /** The click that ends a drag, which opens nothing; one by a key has no detail. */
  endsDrag(click: MouseEvent): boolean;
}

/** A list whose rows move by drag. rows gives them as they stand; near the edge of what scrolls, the list goes on under the pointer. */
export function useRowDrag(rows: () => readonly HTMLElement[], onDrop: (from: number, drop: { before: number; to: number }) => void, scrolls?: RefObject<HTMLElement>): RowDrag {
  const press = useRef<Press | null>(null);
  const dragged = useRef(false);
  const pointer = useRef(0);
  const frame = useRef(0);
  const [drag, setDrag] = useState<{ from: number; before: number; of: number } | null>(null);

  const middles = () =>
    rows().map((row) => {
      const r = row.getBoundingClientRect();
      return r.top + r.height / 2;
    });
  const follow = () => {
    const p = press.current;
    if (!p) return;
    const at = middles();
    setDrag({ from: p.from, before: dropAt(at, pointer.current, p.from).before, of: at.length });
  };
  const stop = useCallback(() => {
    cancelAnimationFrame(frame.current);
    frame.current = 0;
  }, []);
  useEffect(() => stop, [stop]);
  const scroll = () => {
    frame.current = 0;
    const list = scrolls?.current;
    if (!list || !press.current?.moved) return;
    const box = list.getBoundingClientRect();
    const step = pointer.current < box.top + edge ? -pixelsPerFrame : pointer.current > box.bottom - edge ? pixelsPerFrame : 0;
    const was = list.scrollTop;
    if (step === 0) return;
    list.scrollTop += step;
    if (list.scrollTop === was) return;
    follow();
    frame.current = requestAnimationFrame(scroll);
  };
  const end = () => {
    press.current = null;
    stop();
    setDrag(null);
  };

  return {
    on: drag !== null,
    handlers: (from) => ({
      onPointerDown(ev) {
        dragged.current = false;
        if (ev.button === 0) press.current = { from, y: ev.clientY, moved: false };
      },
      onPointerMove(ev) {
        const p = press.current;
        if (!p || (!p.moved && Math.abs(ev.clientY - p.y) < dragThreshold)) return;
        // Only a drag takes the pointer: a click must reach the row's button.
        if (!p.moved) ev.currentTarget.setPointerCapture(ev.pointerId);
        p.moved = true;
        pointer.current = ev.clientY;
        follow();
        if (frame.current === 0) scroll();
      },
      onPointerUp(ev) {
        const p = press.current;
        end();
        if (!p?.moved) return;
        dragged.current = true;
        const drop = dropAt(middles(), ev.clientY, p.from);
        if (drop.to !== p.from) onDrop(p.from, drop);
      },
      onPointerCancel: end,
    }),
    classAt(index) {
      if (!drag) return "";
      const line = drag.before === drag.from || drag.before === drag.from + 1 ? "" : drag.before === index ? "drop-before" : drag.before === drag.of && index === drag.of - 1 ? "drop-after" : "";
      return [drag.from === index ? "dragging" : "", line].filter(Boolean).join(" ");
    },
    endsDrag: (click) => dragged.current && click.detail > 0,
  };
}
